package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/qtorb/9xadn/detect"
	"github.com/qtorb/9xadn/projectes"
)

// Pantalla is everything the page shows, as data. The texts are written by
// the page, in the language of the person, from detectors, numbers and days.
// The only text of the source in it is the title of a node and a path of a
// file, both cleaned here and written by the page with textContent.
type Pantalla struct {
	Estat   string `json:"estat"`             // buit | fet
	Error   string `json:"error,omitempty"`   // a code, never a message
	Reprova int64  `json:"reprova,omitempty"` // limit: epoch seconds when GitHub lets ask again
	Repo    string `json:"repo,omitempty"`    // owner/name
	Recorda bool   `json:"recorda"`           // the browser keeps the register
	Nou     bool   `json:"nou,omitempty"`     // the cycle of today was made now
	Avui    string `json:"avui"`              // AAAA-MM-DD, UTC
	Dies    []Dia  `json:"dies"`              // newest first
}

// Dia is one cycle.
type Dia struct {
	Data        string     `json:"data"` // AAAA-MM-DD, UTC
	Cicle       int        `json:"cicle"`
	Propostes   []Proposta `json:"propostes"`
	Mirat       Mirat      `json:"mirat"`
	SensePermis bool       `json:"sense_permis"` // the dependency alerts were not asked
	Fallades    int        `json:"fallades"`     // reads of the repository that failed
	Pressupost  bool       `json:"pressupost"`   // the budget of requests ended the reads
}

// Proposta is one proposal: the detector and its fields, with the links to
// its proof.
type Proposta struct {
	Tipus    string   `json:"tipus"`            // ci | dependencia | issue | pr | altre
	Dies     int      `json:"dies"`             // the days of the detector
	Numero   int      `json:"numero,omitempty"` // issue, PR or workflow
	Des      string   `json:"des,omitempty"`    // AAAA-MM-DD
	Fitxer   string   `json:"fitxer,omitempty"` // issue: the path it cites (text of the source)
	Enllacos []Enllac `json:"enllacos"`
}

// Enllac points to a page of the repository at github.com. The address is
// built here from the validated repository and a number or a hash; an
// address that comes in an answer is never used.
type Enllac struct {
	Tipus string `json:"tipus"` // issue | pr | execucio | commit
	Ref   string `json:"ref"`   // number, or the first characters of the hash
	Titol string `json:"titol,omitempty"`
	URL   string `json:"url"`
}

// Mirat is what a cycle read.
type Mirat struct {
	Issues     int      `json:"issues"`
	PRs        int      `json:"prs"`
	Execucions int      `json:"execucions"`
	Commits    int      `json:"commits"`
	Llista     []Enllac `json:"llista"`
}

const date = "2006-01-02"

func dia(d int) string { return projectes.Date(d)[:len(date)] }

func number(id string) int {
	n, _ := strconv.Atoi(id[strings.LastIndex(id, "/")+1:])
	return n
}

// enllac builds the link of a node, or ok false for a kind with no page.
func enllac(id, title string) (Enllac, bool) {
	repo := strings.TrimPrefix(projectes.RepoOf(id), "gh:")
	if repo == "" {
		return Enllac{}, false
	}
	base, ref := "https://github.com/"+repo, id[strings.LastIndex(id, "/")+1:]
	e := Enllac{Ref: ref, Titol: neteja(title)}
	switch projectes.KindOf(id) {
	case projectes.NodeIssue:
		e.Tipus, e.URL = "issue", base+"/issues/"+ref
	case projectes.NodePR:
		e.Tipus, e.URL = "pr", base+"/pull/"+ref
	case projectes.NodeRun:
		e.Tipus, e.URL = "execucio", base+"/actions/runs/"+ref
	case projectes.NodeCommit:
		e.Tipus, e.URL = "commit", base+"/commit/"+ref
	default:
		return Enllac{}, false
	}
	return e, true
}

func (b *Beta) pantalla(estat string) Pantalla {
	p := Pantalla{Estat: estat, Recorda: b.M != nil, Avui: dia(b.Clock.Today()), Dies: []Dia{}}
	if b.j == nil || !b.j.te {
		p.Estat = "buit"
		return p
	}
	t, store := b.j.t, b.j.store
	if rs := projectes.Repos(t.Sources); len(rs) == 1 {
		p.Repo = strings.TrimPrefix(rs[0], "gh:")
	}
	byCycle := map[int][]projectes.Event{}
	var cycles []int
	for _, e := range t.Events {
		if e.Cycle == 0 {
			continue
		}
		if byCycle[e.Cycle] == nil {
			cycles = append(cycles, e.Cycle)
		}
		byCycle[e.Cycle] = append(byCycle[e.Cycle], e)
	}
	slices.Sort(cycles)
	slices.Reverse(cycles)
	for _, c := range cycles {
		p.Dies = append(p.Dies, unDia(byCycle[c], store))
	}
	return p
}

func unDia(events []projectes.Event, store projectes.Store) Dia {
	d := Dia{Data: dia(events[0].Day), Cicle: events[0].Cycle, Propostes: []Proposta{}, Mirat: Mirat{Llista: []Enllac{}}}
	titles := map[string]string{}
	seen := map[string]bool{}
	for _, e := range events {
		switch e.Kind {
		case projectes.KindFailure:
			if e.Err == "sense_permis" {
				d.SensePermis = true
			} else {
				d.Fallades++
			}
		case projectes.KindRead:
			if e.Reason == projectes.ReasonBudget {
				d.Pressupost = true
			}
			for _, h := range e.Obs {
				n, ok := store[h]
				if !ok || seen[n.ID] {
					continue
				}
				seen[n.ID] = true
				titles[n.ID] = n.Title
				l, ok := enllac(n.ID, n.Title)
				if !ok {
					continue
				}
				switch l.Tipus {
				case "issue":
					d.Mirat.Issues++
				case "pr":
					d.Mirat.PRs++
				case "execucio":
					d.Mirat.Execucions++
				case "commit":
					d.Mirat.Commits++
				}
				d.Mirat.Llista = append(d.Mirat.Llista, l)
			}
		case projectes.KindProposal:
			d.Propostes = append(d.Propostes, proposta(e, store, titles))
		}
	}
	slices.SortStableFunc(d.Mirat.Llista, func(a, b Enllac) int { return strings.Compare(a.Tipus, b.Tipus) })
	return d
}

func proposta(e projectes.Event, store projectes.Store, titles map[string]string) Proposta {
	name, _, _ := strings.Cut(e.Detector, "/")
	p := Proposta{Tipus: "altre", Enllacos: []Enllac{}}
	for _, s := range detect.TableV1().Detectors {
		if s.Name == name {
			p.Dies = s.Days
		}
	}
	add := func(id string) {
		if l, ok := enllac(id, titles[id]); ok {
			p.Enllacos = append(p.Enllacos, l)
		}
	}
	fs := e.Fields
	atoi := func(s string) int { n, _ := strconv.Atoi(s); return n }
	switch name {
	case detect.CIRed:
		p.Tipus, p.Numero, p.Des = "ci", atoi(fs["workflow"]), dia(atoi(fs["since_day"]))
		var runs []string
		for _, h := range e.Obs {
			if n, ok := store[h]; ok && n.Kind == projectes.NodeRun {
				runs = append(runs, n.ID)
			}
		}
		if len(runs) == 0 {
			runs = []string{e.Node}
		}
		slices.SortFunc(runs, func(a, b string) int { return number(a) - number(b) })
		for _, id := range slices.Compact(runs) {
			add(id)
		}
	case detect.IssueChanged:
		p.Tipus, p.Numero = "issue", number(fs["issue"])
		for _, h := range e.Obs {
			if n, ok := store[h]; ok && n.Kind == projectes.NodeIssue {
				for _, path := range n.Paths {
					if projectes.FileID(projectes.RepoOf(n.ID), path) == fs["file"] {
						p.Fitxer = neteja(path)
					}
				}
			}
		}
		add(fs["issue"])
		add(fs["commit"])
	case detect.PRStalled:
		p.Tipus, p.Numero, p.Des = "pr", number(fs["pr"]), dia(atoi(fs["updated_day"]))
		add(fs["pr"])
	case detect.Dependency:
		// Not reachable in the beta: the alerts are never read.
		p.Tipus = "dependencia"
	}
	return p
}
