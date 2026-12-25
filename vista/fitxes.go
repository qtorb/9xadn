package vista

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"

	"github.com/qtorb/9xadn/detect"
	"github.com/qtorb/9xadn/projectes"
)

// What the organism knows of each project, from the last cycle that read it:
// facts of the register, with nothing supposed. It is what Avui shows when no
// detector fired, and it is there every day, before the cycle of the day too.
// Only for a place of the beta (Options.Placa), and never when blind: a cycle
// that read one repo and one that read all differ.

const (
	maxOberts  = 10 // PRs shown per project
	diesCua    = 7  // days a finding waits in Avui after the cycle that made it
	diesVigila = 3  // days without moving from which an open PR is watched
)

// Quant is a count; Mes says the source gave a full page, so there may be more.
type Quant struct {
	N   int  `json:"n"`
	Mes bool `json:"mes,omitempty"`
}

// diesSerie are the days of Activity, and maxHist the runs of History.
const (
	diesSerie = 7
	maxHist   = 10
)

// Fitxa is what the organism knows of one project.
type Fitxa struct {
	Repo      string  `json:"repo"`
	URL       string  `json:"url"`            // its page at github.com
	Date      string  `json:"data,omitempty"` // day of the last reading; "" if never read
	Partial   bool    `json:"incompleta,omitempty"`
	Commits   Quant   `json:"commits"`          // of the default branch, the last 7 days
	LastDay   string  `json:"ultim,omitempty"`  // of the newest of them
	Activity  []Dia   `json:"activitat"`        // commits of each of those days, oldest first
	PRs       Quant   `json:"pr"`               // open
	Open      []Obert `json:"pr_obertes"`       // the ones that have not moved for longest
	Issues    *int    `json:"issues,omitempty"` // open; absent when it cannot be told from the PRs
	Workflows []Flux  `json:"ci"`               // of the default branch, by their last finished run
	News      []Fet   `json:"canvis"`           // since the reading before
	Since     string  `json:"canvis_des,omitempty"`
	Watching  []Fet   `json:"vigila"` // what is not a finding yet, and what would make it one
}

// Obert is an open PR. Title is untrusted text: the page writes it as text.
type Obert struct {
	Number int    `json:"numero"`
	Title  string `json:"titol"`
	URL    string `json:"url"`
	Days   int    `json:"dies"` // without moving, on the day of the view
	Draft  bool   `json:"esborrany,omitempty"`
}

// Flux is a workflow and how its last finished run went. Name is untrusted
// text, like the title of a PR.
type Flux struct {
	Name  string `json:"nom"`
	Fails bool   `json:"falla"`
	Since string `json:"des_de,omitempty"`
	URL   string `json:"url"`
	// History are its last finished runs, oldest first.
	History []Execucio `json:"historia"`
}

// Execucio is a finished run.
type Execucio struct {
	Date  string `json:"data"`
	Fails bool   `json:"falla"`
}

// Dia is a day and its commits. Known is false for a day the page of commits
// did not reach whole: it may have more.
type Dia struct {
	Date  string `json:"data"`
	N     int    `json:"n"`
	Known bool   `json:"sencer"`
}

// Fet is one sentence with the page that proves it.
type Fet struct {
	Text string `json:"text"`
	URL  string `json:"url,omitempty"`
}

// lectura is what one cycle read of one repo.
type lectura struct {
	day     int
	nodes   map[string]projectes.Node
	partial bool // a request failed or the budget ended: what is missing is not known
}

func (l lectura) kind(k string) []projectes.Node {
	var out []projectes.Node
	for _, n := range l.nodes {
		if n.Kind == k {
			out = append(out, n)
		}
	}
	slices.SortFunc(out, func(a, b projectes.Node) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// lectures returns, for each repo, the cycles that read it until day, in order.
// A cycle read a repo when it kept the node of the repo itself.
func lectures(t projectes.Trajectory, store projectes.Store, day int) map[string][]lectura {
	out := map[string][]lectura{}
	cur, bad, budget, today, cycle := map[string]map[string]projectes.Node{}, map[string]bool{}, false, 0, 0
	flush := func() {
		for repo, nodes := range cur {
			if _, ok := nodes[repo]; ok {
				out[repo] = append(out[repo], lectura{day: today, nodes: nodes, partial: bad[repo] || budget})
			}
		}
		cur, bad, budget = map[string]map[string]projectes.Node{}, map[string]bool{}, false
	}
	for _, e := range t.Events {
		if e.Day > day {
			break
		}
		if e.Kind == projectes.KindMode {
			flush()
			today, cycle = e.Day, e.Cycle
		}
		if e.Cycle == 0 || e.Cycle != cycle || e.Kind == projectes.KindProposal || e.Kind == projectes.KindAction {
			continue
		}
		budget = budget || e.Reason == projectes.ReasonBudget
		if e.Kind == projectes.KindFailure {
			bad[projectes.RepoOf(e.Node)] = true
		}
		for _, h := range e.Obs {
			n, ok := store[h]
			if !ok {
				continue
			}
			r := projectes.RepoOf(n.ID)
			if cur[r] == nil {
				cur[r] = map[string]projectes.Node{}
			}
			cur[r][n.ID] = n
		}
	}
	flush()
	return out
}

func fitxes(repos []string, ls map[string][]lectura, day int) []Fitxa {
	out := []Fitxa{}
	for _, r := range repos {
		f := Fitxa{Repo: repoName(r), URL: page(r), Open: []Obert{}, Activity: []Dia{}, Workflows: []Flux{}, News: []Fet{}, Watching: []Fet{}}
		if h := ls[r]; len(h) > 0 {
			f.omple(r, h[len(h)-1], day)
			if len(h) > 1 {
				f.Since = date(h[len(h)-2].day)
				f.News = canvis(h[len(h)-2], h[len(h)-1])
			}
		}
		out = append(out, f)
	}
	return out
}

func (f *Fitxa) omple(repo string, l lectura, day int) {
	r := projectes.RulesV1()
	f.Date, f.Partial = date(l.day), l.partial
	last, first := 0, l.day
	perDay := map[int]int{}
	for _, c := range l.kind(projectes.NodeCommit) {
		if d := c.Attrs["day"]; c.Attrs["default_branch"] == 1 && d >= l.day-r.ListDays {
			f.Commits.N++
			last, first = max(last, d), min(first, d)
			perDay[d]++
		}
	}
	f.Commits.Mes = f.Commits.N >= r.PerPage
	f.LastDay = date(last)
	for d := l.day - diesSerie + 1; d <= l.day; d++ {
		f.Activity = append(f.Activity, Dia{Date: date(d), N: perDay[d], Known: !l.partial && (!f.Commits.Mes || d > first)})
	}

	prs := obertes(l)
	f.PRs = Quant{N: len(prs), Mes: len(prs) >= r.PerPage}
	for _, p := range prs[:min(len(prs), maxOberts)] {
		f.Open = append(f.Open, Obert{Number: number(p.ID), Title: p.Title, URL: page(p.ID),
			Days: max(0, day-p.Attrs["updated_day"]), Draft: p.Attrs["draft"] == 1})
	}
	// GitHub counts issues and PRs together; with every PR read, the rest are issues.
	if n := l.nodes[repo].Attrs["open_issues"] - len(prs); !f.PRs.Mes && !l.partial && n >= 0 {
		f.Issues = &n
	}

	for _, w := range fluxos(l) {
		x := Flux{Name: cmp.Or(w.ultima.Title, "workflow "+strconv.Itoa(w.id)), Fails: w.falla, URL: page(w.ultima.ID), History: w.historia}
		if w.falla {
			x.Since = date(w.primera.Attrs["created_day"])
			if limit := dies(detect.CIRed); l.day-w.primera.Attrs["created_day"] < limit {
				f.Watching = append(f.Watching, Fet{Text: w.nom("Un workflow") + " acaba de fallar. Si la propera vegada que ho miri continua igual, t’ho proposaré.", URL: page(w.ultima.ID)})
			}
		}
		f.Workflows = append(f.Workflows, x)
	}
	for _, p := range prs {
		limit := dies(detect.PRStalled)
		if quiet := l.day - p.Attrs["updated_day"]; p.Attrs["draft"] == 0 && quiet >= diesVigila && quiet < limit {
			f.Watching = append(f.Watching, Fet{URL: page(p.ID), Text: "La PR " + strconv.Itoa(number(p.ID)) + " no es mou des del " + short(p.Attrs["updated_day"]) +
				". Si arriba a " + plural(limit, "dia", "dies") + ", t’ho proposaré."})
		}
	}
}

func dies(detector string) int { return specDays(detector) }

// obertes are the open PRs of a reading, the quietest first and drafts last.
func obertes(l lectura) []projectes.Node {
	prs := slices.DeleteFunc(l.kind(projectes.NodePR), func(n projectes.Node) bool { return n.Attrs["open"] != 1 })
	slices.SortStableFunc(prs, func(a, b projectes.Node) int {
		return cmp.Or(cmp.Compare(a.Attrs["draft"], b.Attrs["draft"]), cmp.Compare(a.Attrs["updated_day"], b.Attrs["updated_day"]), cmp.Compare(number(a.ID), number(b.ID)))
	})
	return prs
}

// flux is a workflow of the default branch in a reading.
type flux struct {
	id       int
	falla    bool
	ultima   projectes.Node // the last finished run
	primera  projectes.Node // the first failure in a row, when it fails
	historia []Execucio
	clar     bool // when it fails: the finished run before primera passed
}

// nomRe is what a workflow name may be to go inside a sentence, which can end
// in an issue the person opens: letters, digits, spaces and . _ - / only.
var nomRe = regexp.MustCompile(`^[\pL\pN][\pL\pN ._/-]{0,39}$`)

func (w flux) nom(si string) string { return nomFlux(w.ultima, si) }

func nomFlux(n projectes.Node, si string) string {
	if nomRe.MatchString(n.Title) {
		return "«" + n.Title + "»"
	}
	return si
}

// fluxos groups the runs as the detector ci_vermell does: the last finished
// one decides, and one that was cancelled or skipped says neither.
func fluxos(l lectura) []flux {
	by := map[int][]projectes.Node{}
	for _, n := range l.kind(projectes.NodeRun) {
		if c, done := n.Attrs["conclusion"]; done && c <= 3 && n.Attrs["default_branch"] == 1 {
			by[n.Attrs["workflow"]] = append(by[n.Attrs["workflow"]], n)
		}
	}
	var out []flux
	for id, runs := range by {
		slices.SortFunc(runs, func(a, b projectes.Node) int {
			return cmp.Or(cmp.Compare(a.Attrs["created_day"], b.Attrs["created_day"]), cmp.Compare(number(a.ID), number(b.ID)))
		})
		w := flux{id: id, ultima: runs[len(runs)-1]}
		if c := w.ultima.Attrs["conclusion"]; c > 1 {
			continue
		}
		for _, x := range runs {
			if c := x.Attrs["conclusion"]; c <= 1 {
				w.historia = append(w.historia, Execucio{Date: date(x.Attrs["created_day"]), Fails: c == 1})
			}
		}
		w.historia = w.historia[max(0, len(w.historia)-maxHist):]
		for i := len(runs) - 1; i >= 0 && runs[i].Attrs["conclusion"] == 1; i-- {
			w.falla, w.primera = true, runs[i]
			w.clar = false
			for j := i - 1; j >= 0; j-- {
				if c := runs[j].Attrs["conclusion"]; c <= 1 {
					w.clar = c == 0
					break
				}
			}
		}
		out = append(out, w)
	}
	slices.SortFunc(out, func(a, b flux) int {
		if a.falla != b.falla {
			if a.falla {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(a.ultima.Title, b.ultima.Title), cmp.Compare(a.id, b.id))
	})
	return out
}

// canvis says what is different between two readings of a repo, and only what
// both can prove: nothing is «closed» if a list was cut or a request failed.
func canvis(before, now lectura) []Fet {
	out := []Fet{}
	repo := ""
	n := 0
	for _, c := range now.kind(projectes.NodeCommit) {
		repo = projectes.RepoOf(c.ID)
		if _, old := before.nodes[c.ID]; !old && c.Attrs["default_branch"] == 1 && c.Attrs["day"] >= before.day {
			n++
		}
	}
	if per := projectes.RulesV1().PerPage; n >= per {
		out = append(out, Fet{Text: strconv.Itoa(n) + " commits nous o més", URL: page(repo) + "/commits"})
	} else if n > 0 {
		out = append(out, Fet{Text: plural(n, "commit nou", "commits nous"), URL: page(repo) + "/commits"})
	}
	was := map[int]flux{}
	for _, w := range fluxos(before) {
		was[w.id] = w
	}
	for _, w := range fluxos(now) {
		if old, ok := was[w.id]; ok && old.falla && !w.falla {
			out = append(out, Fet{Text: w.nom("Un workflow") + " torna a passar", URL: page(w.ultima.ID)})
		} else if w.falla && (!ok || !old.falla) {
			out = append(out, Fet{Text: w.nom("Un workflow") + " ha fallat", URL: page(w.ultima.ID)})
		}
	}
	for _, p := range obertes(now) {
		if _, old := before.nodes[p.ID]; !old && p.Attrs["created_day"] >= before.day {
			out = append(out, Fet{Text: "PR " + strconv.Itoa(number(p.ID)) + ", nova", URL: page(p.ID)})
		}
	}
	for _, p := range obertes(before) {
		if tancada(now, p.ID) {
			out = append(out, Fet{Text: "La PR " + strconv.Itoa(number(p.ID)) + " ja no és oberta", URL: page(p.ID)})
		}
	}
	return out
}

// tancada says that a PR is not among the open ones, when the reading has them all.
func tancada(l lectura, id string) bool {
	n, ok := l.nodes[id]
	return !l.partial && len(obertes(l)) < projectes.RulesV1().PerPage && (!ok || n.Attrs["open"] != 1)
}

// How an earlier finding stands against the last reading of its repo.
const (
	continua = iota // still so, or not known
	arreglat        // the reading proves it is not so any more
)

func situacio(e projectes.Event, detector string, l lectura) (int, string) {
	switch detector {
	case detect.CIRed:
		for _, w := range fluxos(l) {
			if strconv.Itoa(w.id) == e.Fields["workflow"] && !w.falla {
				return arreglat, w.nom("El CI") + " torna a passar."
			}
		}
	case detect.PRStalled:
		name := "La PR " + strconv.Itoa(number(e.Node))
		if tancada(l, e.Node) {
			return arreglat, name + " ja no és oberta."
		}
		if n, ok := l.nodes[e.Node]; ok && n.Attrs["updated_day"] > atoi(e.Fields["updated_day"]) {
			return arreglat, name + " s’ha tornat a moure."
		}
	}
	return continua, ""
}

// clau names what a finding is about: a workflow, not the run that showed it,
// so that the same failing CI is not two findings.
func clau(e projectes.Event) string {
	if w := e.Fields["workflow"]; w != "" {
		return e.Detector + "#" + projectes.RepoOf(e.Node) + "#" + w
	}
	return e.Detector + "#" + e.Node
}
