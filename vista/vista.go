// Package vista is the view of a Xen over projects for its app (E15): a pure
// projection of the journal v2 and its store on one day, for the screens Avui
// and Agenda of delivery 10 (MARCA36). It reads; it never writes, and the
// journal does not change to make it.
//
// Every text comes from the detector and the fields of the journal: IDs,
// numbers and days. The title of a node (untrusted text of the source) enters
// only as such, in assumpte and in the list of open PRs, never in a sentence,
// a link or an action; and only with Placa. The name of a workflow enters a
// sentence only if it is plain (nomRe). The action is prepared, never done: «Sí»
// opens github.com with the issue filled in, and the person saves it (CTO53).
//
// Within the 14 days of the draw (Blind) the view says neither the mode, nor
// the requests, nor what each cycle read, nor the walk: an agenda cycle and
// a llista one read different things, and any of them would say the mode
// (CTO62 bis, BUILDER220).
package vista

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/qtorb/9xadn/detect"
	"github.com/qtorb/9xadn/projectes"
)

// Version of the contract of the view.
const Version = 1

// States of a day.
const (
	StateFindings = "troballes"   // the cycle of the day made one or more proposals
	StateNothing  = "res"         // the cycle read and no detector fired
	StateNoCycle  = "sense_cicle" // no cycle that day
	StatePaused   = "pausa"       // paused at the end of the day
)

// Answers of a finding, besides those of a resposta.
const (
	AnswerPending = "pendent"
)

// Results of an entry of the agenda.
const (
	ResultFinding = "troballa"
	ResultNothing = "res"
)

// Options say which day to show and whether the view is blind.
type Options struct {
	Day   int  // UTC day of the view
	Blind bool // within the 14 days of the draw: no mode, requests, reads or walk
	Until int  // with Blind: the first day the agenda can be shown
	// Placa is the view of a place of the beta: what the organism knows of
	// each project, and findings that wait for their answer. Without it the
	// view is byte for byte the one of the Xen #1. Blind wins over it.
	Placa bool
}

// Day is the view of one day.
type Day struct {
	Version  int       `json:"versio"`
	XenID    string    `json:"xen"`
	Date     string    `json:"data"` // AAAA-MM-DD, UTC; the journal keeps no hour (BUILDER221)
	State    string    `json:"estat"`
	Blind    bool      `json:"cec"`
	Projects int       `json:"projectes"`            // repos of the Xen that day
	Looked   *int      `json:"mirats,omitempty"`     // repos read that day; never when blind
	Findings []Finding `json:"troballes"`            // proposals of the cycle of the day, at most 3
	ToDo     int       `json:"per_fer"`              // findings still without answer or action
	Failures []Failure `json:"fallides"`             // sources that could not be read
	Read     *Counts   `json:"llegit,omitempty"`     // nodes read, by kind; never when blind
	Pause    *Pause    `json:"pausa,omitempty"`      // when paused at the end of the day
	Agenda   *Agenda   `json:"agenda,omitempty"`     // never when blind
	Hidden   *Hidden   `json:"amagada,omitempty"`    // when blind: until when the agenda is hidden
	Cycle    int       `json:"cicle,omitempty"`      // number of the cycle of the day
	Mode     string    `json:"mode,omitempty"`       // never when blind
	Requests *int      `json:"peticions,omitempty"`  // never when blind
	Last     string    `json:"ultima,omitempty"`     // day of the last cycle; only with Placa
	Cards    []Fitxa   `json:"fitxes,omitempty"`     // what it knows of each project; only with Placa
	Traits   []int     `json:"trets,omitempty"`      // its nine traits, 0 to 100; only with Placa
	Solved   []Solved  `json:"arreglades,omitempty"` // earlier findings that are no longer so; only with Placa
	ComVa    *ComVa    `json:"com_va,omitempty"`     // counts since its first cycle; only with Placa
}

// Solved is an earlier finding that the last reading proves is over.
type Solved struct {
	Seq  int    `json:"seq"`
	Repo string `json:"repo"`
	Text string `json:"text"`
}

// Finding is one proposal, with its proof and its prepared action.
type Finding struct {
	Seq      int      `json:"seq"`
	Repo     string   `json:"repo"`     // owner/repo
	Kind     string   `json:"tipus"`    // CI, Dependències, Issue, PR
	Detector string   `json:"detector"` // name/version
	Title    string   `json:"titol"`
	Why      string   `json:"perque"`
	Proof    string   `json:"prova"`
	Links    []string `json:"enllacos"` // github.com pages of the proof
	Template string   `json:"plantilla"`
	Action   Action   `json:"accio"`
	Answer   string   `json:"resposta"`        // pendent, si, no_ara, soroll
	Done     bool     `json:"fet"`             // the person marked the encàrrec as done
	Issue    string   `json:"issue,omitempty"` // the issue a cycle found with the marker
	Marker   string   `json:"marca"`
	Date     string   `json:"data,omitempty"`     // day it was found, when it was not in the cycle of the day
	Subject  string   `json:"assumpte,omitempty"` // title of the PR or issue: untrusted text; only with Placa
}

// Action is the prepared action: an issue to open (URL with title and body)
// or an encàrrec to copy. The Xen does neither (CTO53).
type Action struct {
	URL   string `json:"url,omitempty"` // issue: github.com/…/issues/new with title and body
	Title string `json:"titol,omitempty"`
	Text  string `json:"text"` // issue: the body; encarrec: the text to copy
}

// Failure is a source that could not be read in the cycle of the day.
type Failure struct {
	Seq  int    `json:"seq"`
	Repo string `json:"repo,omitempty"` // never when blind (CTO, follow-up of E14c)
	Code string `json:"codi"`
}

// Counts are the distinct nodes read in a cycle, by kind.
type Counts struct {
	Issues  int `json:"issues"`
	PRs     int `json:"pr"`
	Runs    int `json:"execucions"`
	Alerts  int `json:"alertes"`
	Commits int `json:"commits"`
}

// Pause says since when the Xen is paused.
type Pause struct {
	Since string `json:"des_de"` // AAAA-MM-DD
}

// Hidden says until when the agenda is not shown.
type Hidden struct {
	Until string `json:"fins"` // AAAA-MM-DD: first day it is shown
}

// Agenda is what the cycle looked at, in order, and what it did not.
type Agenda struct {
	Entries []Entry `json:"mirat"`
	Skipped []Skip  `json:"no_mirat"`
}

// Entry is one thing the cycle looked at.
type Entry struct {
	Seq    int    `json:"seq"`
	What   string `json:"que"`
	Why    string `json:"perque"`
	Result string `json:"resultat"` // troballa or res
}

// Skip is a repo the cycle did not look at, and why.
type Skip struct {
	Repo string `json:"repo"`
	Why  string `json:"perque"`
}

// Build makes the view of a day. It reads t and store and changes neither.
func Build(t projectes.Trajectory, store projectes.Store, o Options) Day {
	v := Day{Version: Version, XenID: t.XenID, Date: date(o.Day), Blind: o.Blind, Findings: []Finding{}, Failures: []Failure{}}
	sources := t.Sources
	answers, done, issues := map[int]string{}, map[int]bool{}, map[int]string{}
	paused, pausedSince := false, 0
	var cycle []projectes.Event
	for _, e := range t.Events {
		if e.Day > o.Day {
			break
		}
		switch e.Kind {
		case projectes.KindSources:
			sources = e.Sources
		case projectes.KindAnswer:
			answers[e.Ref] = e.Answer
		case projectes.KindAction:
			if e.By == "person" {
				done[e.Ref] = true
			} else {
				issues[e.Ref] = e.Node
			}
		case projectes.KindPause:
			paused, pausedSince = true, e.Day
		case projectes.KindResume:
			paused = false
		case projectes.KindMode:
			if e.Day == o.Day {
				cycle = nil
			}
		}
		if e.Cycle > 0 && e.Day == o.Day {
			cycle = append(cycle, e)
		}
	}
	repos := projectes.Repos(sources)
	v.Projects = len(repos)
	o.Placa = o.Placa && !o.Blind
	if o.Placa {
		v.coneix(t, store, repos, answers, done, issues, o.Day, paused)
	}
	if paused {
		v.Pause = &Pause{Since: date(pausedSince)}
	}
	switch {
	case paused:
		v.State = StatePaused
	case len(v.Findings) > 0:
		v.State = StateFindings
	case len(cycle) == 0:
		v.State = StateNoCycle
	default:
		v.State = StateNothing
	}
	if len(cycle) == 0 {
		return v
	}
	v.Cycle = cycle[0].Cycle
	earlier := v.Findings
	v.Findings = []Finding{}
	for _, e := range cycle {
		switch e.Kind {
		case projectes.KindProposal:
			f := finding(e, store, o.Placa)
			f.Answer = cmp.Or(answers[e.Seq], AnswerPending)
			f.Done, f.Issue = done[e.Seq], issues[e.Seq]
			if o.Placa {
				f.Subject = subject(e, store)
			}
			if f.Answer == AnswerPending && !f.Done && f.Issue == "" {
				v.ToDo++
			}
			v.Findings = append(v.Findings, f)
		case projectes.KindFailure:
			fl := Failure{Seq: e.Seq, Code: e.Err}
			if !o.Blind {
				fl.Repo = repoName(e.Node)
			}
			v.Failures = append(v.Failures, fl)
		}
	}
	v.Findings = append(v.Findings, earlier...) // the new ones first
	if len(v.Findings) > 0 && !paused {
		v.State = StateFindings
	}
	if o.Blind {
		v.Hidden = &Hidden{Until: date(o.Until)}
		return v
	}
	mode := cycle[0]
	v.Mode = mode.Mode
	req, read := 0, map[string]projectes.Node{}
	looked := map[string]bool{}
	for _, e := range cycle {
		for _, r := range e.Req {
			req += r
		}
		if e.Kind == projectes.KindFailure {
			looked[e.Node] = true
		}
		for _, h := range e.Obs {
			if n, ok := store[h]; ok && e.Kind != projectes.KindProposal {
				read[n.ID] = n
				looked[projectes.RepoOf(n.ID)] = true
			}
		}
	}
	v.Requests = &req
	nLooked := len(looked)
	v.Looked = &nLooked
	c := counts(read)
	v.Read = &c
	v.Agenda = agenda(t, cycle, read, repos, looked)
	return v
}

// coneix fills what does not depend on the cycle of the day: the card of each
// project, and the earlier findings the person has not closed. A finding does
// not go away because a day passed: it waits diesCua days, unless the person
// said no or a later reading proves it is over, and then the view says so.
func (v *Day) coneix(t projectes.Trajectory, store projectes.Store, repos []string, answers map[int]string, done map[int]bool, issues map[int]string, day int, paused bool) {
	ls := lectures(t, store, day)
	v.Cards = fitxes(repos, ls, day)
	v.Traits = slices.Clone(t.DNA)
	v.ComVa = comva(t, store, repos, ls, day)
	last := 0
	seen := map[string]bool{}
	var earlier []projectes.Event
	for _, e := range slices.Backward(t.Events) {
		if e.Day > day {
			continue
		}
		if e.Kind == projectes.KindMode && last == 0 {
			last = e.Day
			v.Last = date(last)
		}
		if e.Kind != projectes.KindProposal || seen[clau(e)] {
			continue
		}
		seen[clau(e)] = true
		if e.Day < day && day-e.Day <= diesCua && slices.Contains(repos, projectes.RepoOf(e.Node)) {
			earlier = append(earlier, e)
		}
	}
	for _, e := range earlier {
		a := cmp.Or(answers[e.Seq], AnswerPending)
		toMark := a == projectes.AnswerYes && e.Template == projectes.TemplateTask
		if done[e.Seq] || (a != AnswerPending && a != projectes.AnswerYes) {
			continue
		}
		name, _, _ := strings.Cut(e.Detector, "/")
		if h := ls[projectes.RepoOf(e.Node)]; len(h) > 0 && h[len(h)-1].day > e.Day {
			if s, text := situacio(e, name, h[len(h)-1]); s == arreglat {
				// Said once: on the reading that proves it, not every day after.
				before := continua
				if len(h) > 1 && h[len(h)-2].day > e.Day {
					before, _ = situacio(e, name, h[len(h)-2])
				}
				if before != arreglat && date(h[len(h)-1].day) == v.Last {
					v.Solved = append(v.Solved, Solved{Seq: e.Seq, Repo: repoName(e.Node), Text: text})
				}
				continue
			}
		}
		if issues[e.Seq] != "" || (a == projectes.AnswerYes && !toMark) {
			continue
		}
		f := finding(e, store, true)
		f.Answer, f.Date, f.Subject = a, date(e.Day), subject(e, store)
		if a == AnswerPending {
			v.ToDo++
		}
		v.Findings = append(v.Findings, f)
	}
}

// subject is the title of the PR or the issue of a proposal, as the source
// wrote it. It is untrusted text and enters no sentence, link or action.
func subject(e projectes.Event, store projectes.Store) string {
	for _, k := range []string{projectes.NodePR, projectes.NodeIssue} {
		if n, ok := firstNode(e.Obs, store, k); ok && n.ID == e.Node {
			return n.Title
		}
	}
	return ""
}

// finding writes the texts of a proposal from its detector and fields.
func finding(e projectes.Event, store projectes.Store, placa bool) Finding {
	repo := repoName(e.Node)
	f := Finding{Seq: e.Seq, Repo: repo, Detector: e.Detector, Template: e.Template, Marker: e.Marker, Links: []string{}}
	name, _, _ := strings.Cut(e.Detector, "/")
	days := specDays(name)
	fs := e.Fields
	switch name {
	case detect.CIRed:
		f.Kind = "CI"
		nom := ""
		if run, ok := firstNode(e.Obs, store, projectes.NodeRun); ok && placa {
			nom = nomFlux(run, "")
		}
		f.Title = "El CI de la branca principal falla des del " + short(atoi(fs["since_day"]))
		if nom != "" {
			f.Title = nom + " falla a la branca principal des del " + short(atoi(fs["since_day"]))
		}
		f.Why = "La darrera execució acabada del workflow " + cmp.Or(nom, fs["workflow"]) + " a la branca principal ha fallat, i la primera fallada seguida té " + plural(days, "dia", "dies") + " o més."
		runs := []int{}
		for _, h := range e.Obs {
			if n, ok := store[h]; ok && n.Kind == projectes.NodeRun {
				runs = append(runs, number(n.ID))
			}
		}
		if len(runs) == 0 {
			runs = append(runs, number(e.Node))
		}
		slices.Sort(runs)
		runs = slices.Compact(runs)
		f.Proof = "Execucions " + list(runs)
		if len(runs) == 1 {
			f.Proof = "Execució " + list(runs)
		}
		for _, r := range runs {
			f.Links = append(f.Links, page(projectes.RepoOf(e.Node)+"/run/"+strconv.Itoa(r)))
		}
	case detect.Dependency:
		sev := severity(fs["severity"])
		f.Kind = "Dependències"
		f.Title = "Alerta de dependència " + sev + " oberta"
		if n, ok := firstNode(e.Obs, store, projectes.NodeAlert); ok {
			f.Title += " des del " + short(n.Attrs["created_day"])
		}
		f.Why = "Hi ha una alerta " + sev + " oberta fa " + plural(days, "dia", "dies") + " o més."
		f.Proof = "Alerta " + fs["alert"]
		f.Links = append(f.Links, page(e.Node))
	case detect.IssueChanged:
		f.Kind = "Issue"
		path := ""
		if n, ok := firstNode(e.Obs, store, projectes.NodeIssue); ok {
			for _, p := range n.Paths {
				if projectes.FileID(projectes.RepoOf(n.ID), p) == fs["file"] {
					path = p
				}
			}
		}
		file := cmp.Or(path, "un fitxer")
		f.Title = "L'issue " + strconv.Itoa(number(fs["issue"])) + " cita " + file + ", que ha canviat"
		f.Why = "Un commit de la branca principal ha tocat " + file + " després de l'última actualització de l'issue, en els últims " + plural(days, "dia", "dies") + "."
		f.Proof = "Issue " + strconv.Itoa(number(fs["issue"])) + " · commit " + sha(fs["commit"])
		f.Links = append(f.Links, page(fs["issue"]), page(fs["commit"]))
	case detect.PRStalled:
		f.Kind = "PR"
		f.Title = "La PR " + strconv.Itoa(number(fs["pr"])) + " no es mou des del " + short(atoi(fs["updated_day"]))
		f.Why = "Està oberta, no és un esborrany i fa " + plural(days, "dia", "dies") + " o més que no s'actualitza."
		f.Proof = "PR " + strconv.Itoa(number(fs["pr"]))
		f.Links = append(f.Links, page(fs["pr"]))
	default:
		f.Kind, f.Title, f.Why, f.Proof = "?", "Troballa d'un detector que aquesta vista no coneix", "", ""
	}
	f.Action = action(f, repo, placa)
	return f
}

// action prepares the issue or the encàrrec. The body of an issue ends with
// the line "xen-proposta: <marker>": the next cycle finds it and writes the
// accio (doc 26 §1.4, BUILDER170).
func action(f Finding, repo string, placa bool) Action {
	lines := []string{f.Why, "", "Prova: " + f.Proof}
	for _, l := range f.Links {
		lines = append(lines, l)
	}
	if f.Template == projectes.TemplateTask {
		lines = append([]string{"A " + repo + ": " + f.Title + "."}, lines...)
		return Action{Text: strings.Join(append(lines, "", "xen-proposta: "+f.Marker), "\n")}
	}
	signatura := "Preparat pel Xen; l'has obert tu."
	if placa {
		signatura = "Preparat per un organisme de 9xADN; l'has obert tu."
	}
	body := strings.Join(append(lines, "", signatura, "", "xen-proposta: "+f.Marker), "\n")
	return Action{
		URL:   "https://github.com/" + repo + "/issues/new?title=" + escape(f.Title) + "&body=" + escape(body),
		Title: f.Title,
		Text:  body,
	}
}

// agenda is what the cycle looked at, in order. An agenda cycle: the anchor,
// then each pas and torna. A llista cycle: each repo, whole.
func agenda(t projectes.Trajectory, cycle []projectes.Event, read map[string]projectes.Node, repos []string, looked map[string]bool) *Agenda {
	found := map[string]bool{}
	foundRepo := map[string]bool{}
	budget := false
	for _, e := range cycle {
		if e.Kind == projectes.KindProposal {
			found[e.Node] = true
			foundRepo[projectes.RepoOf(e.Node)] = true
		}
		if e.Reason == projectes.ReasonBudget {
			budget = true
		}
	}
	result := func(ok bool) string {
		if ok {
			return ResultFinding
		}
		return ResultNothing
	}
	a := &Agenda{Entries: []Entry{}, Skipped: []Skip{}}
	open := cycle[0]
	if open.Mode == projectes.ModeAgenda {
		start := slices.IndexFunc(t.Events, func(e projectes.Event) bool { return e.Seq == open.Seq })
		if anchor := projectes.AgendaAnchor(t, start); anchor != "" {
			a.Entries = append(a.Entries, Entry{Seq: open.Seq, What: repoName(anchor),
				Why: "Perquè és el projecte que fa més dies que no miro.", Result: result(found[anchor])})
		}
		for _, e := range cycle {
			switch e.Kind {
			case projectes.KindStep:
				a.Entries = append(a.Entries, Entry{Seq: e.Seq, What: label(e.To),
					Why: "Perquè hi arribo des de " + label(e.From) + " (" + group(e.Via) + ").", Result: result(found[e.To])})
			case projectes.KindBack:
				a.Entries = append(a.Entries, Entry{Seq: e.Seq, What: label(e.To),
					Why: "Hi torno: des de " + label(e.From) + " no hi havia res millor per mirar.", Result: ResultNothing})
			}
		}
	} else {
		failed := map[string]string{}
		for _, e := range cycle {
			if e.Kind == projectes.KindFailure && failed[e.Node] == "" {
				failed[e.Node] = e.Err
			}
		}
		for _, r := range repos {
			if !looked[r] {
				continue
			}
			c := counts(filter(read, r))
			why := "Perquè avui toca llegir la llista sencera: " + plural(c.Issues, "issue", "issues") + ", " + plural(c.PRs, "PR", "PR") + ", " +
				plural(c.Runs, "execució", "execucions") + ", " + plural(c.Alerts, "alerta", "alertes") + " i " + plural(c.Commits, "commit", "commits") + "."
			if code := failed[r]; code != "" && c == (Counts{}) {
				why = "Avui tocava llegir la llista sencera, però no l'he pogut llegir (" + code + ")."
			}
			a.Entries = append(a.Entries, Entry{Seq: open.Seq, What: repoName(r), Why: why, Result: result(foundRepo[r])})
		}
	}
	// A proposal no step reached came from what the first read brought: it
	// goes to the first entry of its repo.
	for id := range found {
		if slices.ContainsFunc(a.Entries, func(x Entry) bool {
			return x.Result == ResultFinding && (x.What == label(id) || x.What == repoName(id))
		}) {
			continue
		}
		for i := range a.Entries {
			if a.Entries[i].What == repoName(id) {
				a.Entries[i].Result = ResultFinding
				break
			}
		}
	}
	for _, r := range repos {
		if looked[r] {
			continue
		}
		why := "Perquè el camí d'avui no hi ha arribat."
		if budget {
			why = "Perquè se m'han acabat les lectures d'avui abans d'arribar-hi."
		}
		a.Skipped = append(a.Skipped, Skip{Repo: repoName(r), Why: why})
	}
	return a
}

func filter(read map[string]projectes.Node, repo string) map[string]projectes.Node {
	out := map[string]projectes.Node{}
	for id, n := range read {
		if projectes.RepoOf(id) == repo {
			out[id] = n
		}
	}
	return out
}

func counts(read map[string]projectes.Node) Counts {
	c := Counts{}
	for _, id := range slices.Sorted(maps.Keys(read)) {
		switch read[id].Kind {
		case projectes.NodeIssue:
			c.Issues++
		case projectes.NodePR:
			c.PRs++
		case projectes.NodeRun:
			c.Runs++
		case projectes.NodeAlert:
			c.Alerts++
		case projectes.NodeCommit:
			c.Commits++
		}
	}
	return c
}

// firstNode is the first node of a kind among the evidence of a proposal.
func firstNode(obs []string, store projectes.Store, kind string) (projectes.Node, bool) {
	for _, h := range obs {
		if n, ok := store[h]; ok && n.Kind == kind {
			return n, true
		}
	}
	return projectes.Node{}, false
}

func specDays(name string) int {
	for _, s := range detect.TableV1().Detectors {
		if s.Name == name {
			return s.Days
		}
	}
	return 0
}

// label names a node by its repo, kind and number: never by its title.
func label(id string) string {
	repo := repoName(id)
	switch projectes.KindOf(id) {
	case projectes.NodeRepo:
		return repo
	case projectes.NodeIssue:
		return repo + " · issue " + strconv.Itoa(number(id))
	case projectes.NodePR:
		return repo + " · PR " + strconv.Itoa(number(id))
	case projectes.NodeRun:
		return repo + " · execució " + strconv.Itoa(number(id))
	case projectes.NodeAlert:
		return repo + " · alerta " + strconv.Itoa(number(id))
	case projectes.NodeCommit:
		return repo + " · commit " + sha(id)
	case projectes.NodeFile:
		return repo + " · un fitxer"
	}
	return repo
}

var groups = map[string]string{"feina": "feina", "ci": "CI", "dependencies": "dependències", "canvis": "canvis"}

func group(rel string) string { return cmp.Or(groups[projectes.RelGroup(rel)], "relació") }

// page is the github.com page of a node.
func page(id string) string {
	repo := repoName(id)
	n := strconv.Itoa(number(id))
	switch projectes.KindOf(id) {
	case projectes.NodeIssue:
		return "https://github.com/" + repo + "/issues/" + n
	case projectes.NodePR:
		return "https://github.com/" + repo + "/pull/" + n
	case projectes.NodeRun:
		return "https://github.com/" + repo + "/actions/runs/" + n
	case projectes.NodeAlert:
		return "https://github.com/" + repo + "/security/dependabot/" + n
	case projectes.NodeCommit:
		return "https://github.com/" + repo + "/commit/" + id[strings.LastIndex(id, "/")+1:]
	}
	return "https://github.com/" + repo
}

func repoName(id string) string {
	if projectes.KindOf(id) == "" {
		return ""
	}
	return strings.TrimPrefix(projectes.RepoOf(id), "gh:")
}

func number(id string) int {
	n, _ := strconv.Atoi(id[strings.LastIndex(id, "/")+1:])
	return n
}

func sha(id string) string {
	s := id[strings.LastIndex(id, "/")+1:]
	return s[:min(7, len(s))]
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

func severity(s string) string {
	if s == "4" {
		return "crítica"
	}
	return "alta"
}

// list is "1", "1 i 2" or "1, 2 i 3".
func list(ns []int) string {
	s := make([]string, len(ns))
	for i, n := range ns {
		s[i] = strconv.Itoa(n)
	}
	if len(s) == 1 {
		return s[0]
	}
	return strings.Join(s[:len(s)-1], ", ") + " i " + s[len(s)-1]
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func date(day int) string {
	if day < 1 {
		return ""
	}
	return projectes.Date(day)[:10]
}

// short is DD/MM.
func short(day int) string {
	d := date(day)
	if d == "" {
		return "?"
	}
	return d[8:10] + "/" + d[5:7]
}

// escape percent-encodes everything but the unreserved characters of RFC
// 3986, as a query value. net/url is not imported: the domain has no network.
func escape(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}
