package vista_test

// Synthetic journals only (fixtures labelled sintetic/…).

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

const day = 20808

func node(id, kind string, attrs map[string]int) projectes.Node {
	return projectes.Node{ID: id, Kind: kind, Day: day, Title: "<script>títol de la font</script>", Attrs: attrs}
}

// journal is a cycle in mode, with one read of alfa and a failure of beta,
// and a proposal of each detector.
func journal(mode string) (projectes.Trajectory, projectes.Store) {
	run := node("gh:sintetic/alfa/run/20", projectes.NodeRun, map[string]int{"default_branch": 1, "conclusion": 1, "created_day": day - 3, "workflow": 7})
	run2 := node("gh:sintetic/alfa/run/31", projectes.NodeRun, map[string]int{"default_branch": 1, "conclusion": 1, "created_day": day - 1, "workflow": 7})
	alert := node("gh:sintetic/alfa/alert/1", projectes.NodeAlert, map[string]int{"open": 1, "severity": 3, "created_day": day - 5})
	issue := node("gh:sintetic/alfa/issue/3", projectes.NodeIssue, map[string]int{"open": 1})
	issue.Paths = []string{"src/parser.go"}
	store := projectes.Store{}
	for _, n := range []projectes.Node{run, run2, alert, issue} {
		store[projectes.NodeHash(n)] = n
	}
	h := projectes.NodeHash
	ev := []projectes.Event{
		{Seq: 1, Day: day - 1, Kind: projectes.KindSources, Sources: []string{"github:sintetic/alfa", "github:sintetic/beta"}},
		{Seq: 2, Day: day, Cycle: 1, Kind: projectes.KindMode, Mode: mode, Budget: 40},
	}
	if mode == projectes.ModeAgenda {
		ev = append(ev, projectes.Event{Seq: 3, Day: day, Cycle: 1, Kind: projectes.KindStep, From: "gh:sintetic/alfa", To: run.ID, Via: "te_execucio", Obs: []string{h(run), h(run2)}, Req: []int{1, 1}})
	} else {
		ev = append(ev, projectes.Event{Seq: 3, Day: day, Cycle: 1, Kind: projectes.KindRead, Obs: []string{h(run), h(run2), h(alert), h(issue)}, Req: []int{1, 1, 1, 1, 1}})
	}
	ev = append(ev,
		projectes.Event{Seq: 4, Day: day, Cycle: 1, Kind: projectes.KindFailure, Node: "gh:sintetic/beta", Err: "limit", Req: []int{1}},
		projectes.Event{Seq: 5, Day: day, Cycle: 1, Kind: projectes.KindProposal, Detector: "ci_vermell/1", Node: run.ID, Template: projectes.TemplateIssue,
			Fields: map[string]string{"workflow": "7", "since_day": "20805", "last_run": run2.ID}, Obs: []string{h(run), h(run2)}, Marker: "aaaaaaaaaaaa"},
		projectes.Event{Seq: 6, Day: day, Cycle: 1, Kind: projectes.KindProposal, Detector: "alerta_dependencia/1", Node: alert.ID, Template: projectes.TemplateTask,
			Fields: map[string]string{"alert": "1", "severity": "3"}, Obs: []string{h(alert)}, Marker: "bbbbbbbbbbbb"},
		projectes.Event{Seq: 7, Day: day, Cycle: 1, Kind: projectes.KindProposal, Detector: "issue_fitxer_canviat/1", Node: issue.ID, Template: projectes.TemplateIssue,
			Fields: map[string]string{"issue": issue.ID, "file": projectes.FileID("gh:sintetic/alfa", "src/parser.go"), "commit": "gh:sintetic/alfa/commit/111111111111"},
			Obs:    []string{h(issue)}, Marker: "cccccccccccc"},
	)
	return projectes.Trajectory{Version: 2, XenID: "00000000-0000-4000-8000-000000000001", Sources: []string{"github:sintetic/alfa", "github:sintetic/beta"}, Events: ev}, store
}

func encode(t *testing.T, v vista.Day) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// Within the draw, an agenda cycle and a llista one that propose the same
// give the same view, byte for byte: nothing of it says the mode (CTO62 bis).
func TestBlindSameForBothModes(t *testing.T) {
	o := vista.Options{Day: day, Blind: true, Until: day + 10}
	ta, sa := journal(projectes.ModeAgenda)
	tl, sl := journal(projectes.ModeList)
	a, l := encode(t, vista.Build(ta, sa, o)), encode(t, vista.Build(tl, sl, o))
	if a != l {
		t.Fatalf("blind views differ:\n%s\n%s", a, l)
	}
	for _, w := range []string{"agenda", "llista", "peticions", "mirats", "llegit", `"mirat"`, `"mode"`, "sintetic/beta"} {
		if strings.Contains(a, w) {
			t.Errorf("blind view says %q: %s", w, a)
		}
	}
	if !strings.Contains(a, `"amagada":{"fins":"2026-12-31"}`) || !strings.Contains(a, `"codi":"limit"`) || !strings.Contains(a, `"cec":true`) {
		t.Fatalf("blind view: %s", a)
	}
	// Outside the draw the two views differ, and say mode and requests.
	o.Blind = false
	a, l = encode(t, vista.Build(ta, sa, o)), encode(t, vista.Build(tl, sl, o))
	if a == l || !strings.Contains(a, `"mode":"agenda"`) || !strings.Contains(l, `"peticions":6`) || !strings.Contains(l, `"repo":"sintetic/beta"`) {
		t.Fatalf("views outside the draw:\n%s\n%s", a, l)
	}
}

func TestFindings(t *testing.T) {
	tr, store := journal(projectes.ModeList)
	v := vista.Build(tr, store, vista.Options{Day: day})
	if v.State != vista.StateFindings || len(v.Findings) != 3 || v.ToDo != 3 || v.Projects != 2 || v.Date != "2026-12-21" {
		t.Fatalf("%+v", v)
	}
	raw := encode(t, v)
	if strings.Contains(raw, "script") || strings.Contains(raw, "títol de la font") {
		t.Fatalf("the title of a node entered the view: %s", raw)
	}
	ci := v.Findings[0]
	if ci.Title != "El CI de la branca principal falla des del 18/12" || ci.Proof != "Execucions 20 i 31" || len(ci.Links) != 2 ||
		ci.Links[1] != "https://github.com/sintetic/alfa/actions/runs/31" {
		t.Fatalf("ci: %+v", ci)
	}
	// «Sí» opens github.com with the issue filled in; the body ends with the
	// marker line that the next cycle finds (BUILDER170).
	u, err := url.Parse(ci.Action.URL)
	if err != nil || u.Host != "github.com" || u.Path != "/sintetic/alfa/issues/new" {
		t.Fatalf("url %q %v", ci.Action.URL, err)
	}
	q := u.Query()
	body := q.Get("body")
	lines := strings.Split(strings.TrimRight(body, "\n"), "\n")
	if q.Get("title") != ci.Title || body != ci.Action.Text || lines[len(lines)-1] != "xen-proposta: aaaaaaaaaaaa" || len(q) != 2 {
		t.Fatalf("query %v", q)
	}
	dep := v.Findings[1]
	if dep.Action.URL != "" || !strings.HasPrefix(dep.Action.Text, "A sintetic/alfa: Alerta de dependència alta oberta des del 16/12.") || dep.Kind != "Dependències" {
		t.Fatalf("encàrrec: %+v", dep)
	}
	if is := v.Findings[2]; is.Title != "L'issue 3 cita src/parser.go, que ha canviat" || is.Proof != "Issue 3 · commit 1111111" {
		t.Fatalf("issue: %+v", is)
	}
	// Answers and actions.
	tr.Events = append(tr.Events,
		projectes.Event{Seq: 8, Day: day, Kind: projectes.KindAnswer, Ref: 5, Answer: projectes.AnswerYes},
		projectes.Event{Seq: 9, Day: day + 1, Kind: projectes.KindAnswer, Ref: 6, Answer: projectes.AnswerNoise},
		projectes.Event{Seq: 10, Day: day + 1, Cycle: 2, Kind: projectes.KindMode, Mode: projectes.ModeList},
		projectes.Event{Seq: 11, Day: day + 1, Cycle: 2, Kind: projectes.KindAction, Ref: 5, Node: "gh:sintetic/alfa/issue/9"},
		projectes.Event{Seq: 12, Day: day + 1, Cycle: 2, Kind: projectes.KindNothing, Reason: projectes.ReasonNoDetector},
		projectes.Event{Seq: 13, Day: day + 2, Kind: projectes.KindAction, Ref: 7, By: "person"},
	)
	v = vista.Build(tr, store, vista.Options{Day: day})
	if v.ToDo != 2 || v.Findings[0].Answer != "si" || v.Findings[1].Answer != vista.AnswerPending {
		t.Fatalf("day 1 sees only what was answered by its end: %+v", v)
	}
	v = vista.Build(tr, store, vista.Options{Day: day + 2})
	if v.State != vista.StateNoCycle || len(v.Findings) != 0 {
		t.Fatalf("day without cycle: %+v", v)
	}
	v = vista.Build(tr, store, vista.Options{Day: day + 1})
	if v.State != vista.StateNothing || v.Cycle != 2 || len(v.Findings) != 0 || v.ToDo != 0 {
		t.Fatalf("res: %+v", v)
	}
}

func TestPause(t *testing.T) {
	tr, store := journal(projectes.ModeList)
	tr.Events = append(tr.Events, projectes.Event{Seq: 8, Day: day + 1, Kind: projectes.KindPause})
	if v := vista.Build(tr, store, vista.Options{Day: day}); v.State != vista.StateFindings || v.Pause != nil {
		t.Fatalf("before the pause: %+v", v)
	}
	v := vista.Build(tr, store, vista.Options{Day: day + 3})
	if v.State != vista.StatePaused || v.Pause == nil || v.Pause.Since != "2026-12-22" {
		t.Fatalf("paused: %+v", v)
	}
	tr.Events = append(tr.Events, projectes.Event{Seq: 9, Day: day + 4, Kind: projectes.KindResume})
	if v := vista.Build(tr, store, vista.Options{Day: day + 4}); v.State != vista.StateNoCycle || v.Pause != nil {
		t.Fatalf("resumed: %+v", v)
	}
}

// The view reads and never changes what it is given.
func TestReadOnly(t *testing.T) {
	tr, store := journal(projectes.ModeAgenda)
	before, _ := json.Marshal([]any{tr, store})
	vista.Build(tr, store, vista.Options{Day: day})
	vista.Build(tr, store, vista.Options{Day: day, Blind: true, Until: day + 1})
	if after, _ := json.Marshal([]any{tr, store}); string(after) != string(before) {
		t.Fatal("Build changed the journal")
	}
}
