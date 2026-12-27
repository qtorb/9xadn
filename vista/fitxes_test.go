package vista_test

// Synthetic journals only (fixtures labelled sintetic/…).

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/detect"
	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

const alfa = "gh:sintetic/alfa"

// diari builds a journal cycle by cycle, one reading of alfa in each.
type diari struct {
	t     projectes.Trajectory
	store projectes.Store
	cycle int
}

func nouDiari() *diari {
	return &diari{t: projectes.Trajectory{Version: 2, XenID: "00000000-0000-4000-8000-000000000001", DNA: []int{50, 50, 50, 50, 50, 50, 50, 50, 50}, Sources: []string{"github:sintetic/alfa"}}, store: projectes.Store{}}
}

func (d *diari) add(e projectes.Event) int {
	e.Seq = len(d.t.Events) + 1
	d.t.Events = append(d.t.Events, e)
	return e.Seq
}

func (d *diari) cicle(day int, fail bool, ns ...projectes.Node) {
	d.cycle++
	d.add(projectes.Event{Day: day, Cycle: d.cycle, Kind: projectes.KindMode, Mode: projectes.ModeList, Budget: 40})
	open := 0
	for _, n := range ns {
		if n.Kind == projectes.NodePR {
			open++
		}
	}
	ns = append(ns, projectes.Node{ID: alfa, Kind: projectes.NodeRepo, Day: day, Attrs: map[string]int{"default_branch_ok": 1, "open_issues": open + 2}})
	var hs []string
	for _, n := range ns {
		n.Day = day
		d.store[projectes.NodeHash(n)] = n
		hs = append(hs, projectes.NodeHash(n))
	}
	d.add(projectes.Event{Day: day, Cycle: d.cycle, Kind: projectes.KindRead, Obs: hs, Req: []int{1}})
	if fail {
		d.add(projectes.Event{Day: day, Cycle: d.cycle, Kind: projectes.KindFailure, Node: alfa, Err: "font", Req: []int{1}})
	}
	for _, p := range detect.Run(detect.TableV1(), ns, day, d.cycle, 1, nil) {
		if !slices.ContainsFunc(d.t.Events, func(e projectes.Event) bool { return e.Kind == projectes.KindProposal && e.Node == p.Node }) {
			d.add(projectes.Event{Day: day, Cycle: d.cycle, Kind: projectes.KindProposal, Detector: p.Detector, Node: p.Node, Template: p.Template, Fields: p.Fields, Obs: p.Obs, Marker: "aaaaaaaaaaaa"})
		}
	}
}

func run(n, day, conclusion int) projectes.Node {
	return projectes.Node{ID: alfa + "/run/" + strconv.Itoa(n), Kind: projectes.NodeRun, Title: "tests",
		Attrs: map[string]int{"default_branch": 1, "conclusion": conclusion, "created_day": day, "workflow": 7}}
}

func pr(n, updated int) projectes.Node {
	return projectes.Node{ID: alfa + "/pr/" + strconv.Itoa(n), Kind: projectes.NodePR, Title: "<b>una PR</b>",
		Attrs: map[string]int{"open": 1, "draft": 0, "created_day": updated, "updated_day": updated}}
}

func commit(n, day int) projectes.Node {
	return projectes.Node{ID: alfa + "/commit/" + strings.Repeat("0", 11) + strconv.Itoa(n), Kind: projectes.NodeCommit, Attrs: map[string]int{"day": day, "default_branch": 1}}
}

func (d *diari) vista(day int) vista.Day {
	return vista.Build(d.t, d.store, vista.Options{Day: day, Placa: true})
}

func textos(fs []vista.Fet) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Text)
	}
	return strings.Join(out, " | ")
}

// Without Placa the view says nothing of all this: the Xen #1 keeps its own,
// and a blind view never has it, whatever is asked.
func TestSensePlaca(t *testing.T) {
	d := nouDiari()
	d.cicle(day, false, run(1, day-2, 1), pr(4, day-8), commit(1, day))
	plain := encode(t, vista.Build(d.t, d.store, vista.Options{Day: day}))
	blind := encode(t, vista.Build(d.t, d.store, vista.Options{Day: day, Blind: true, Until: day + 1, Placa: true}))
	for _, w := range []string{"fitxes", "ultima", "arreglades", "assumpte", "trets", "com_va", "una PR", "«tests»", "organisme"} {
		if strings.Contains(plain, w) || strings.Contains(blind, w) {
			t.Errorf("the view says %q", w)
		}
	}
	if v := vista.Build(d.t, d.store, vista.Options{Day: day + 1}); v.State != vista.StateNoCycle || len(v.Findings) != 0 {
		t.Fatalf("%+v", v)
	}
}

// The first day: the facts of the reading, and what is being watched.
func TestFitxa(t *testing.T) {
	d := nouDiari()
	d.cicle(day, false, run(1, day, 1), pr(4, day-4), pr(5, day), commit(1, day-1), commit(2, day-9))
	v := d.vista(day)
	if v.State != vista.StateNothing || len(v.Cards) != 1 || v.Last != v.Date {
		t.Fatalf("%+v", v)
	}
	f := v.Cards[0]
	if f.URL != "https://github.com/sintetic/alfa" || f.Commits.N != 1 || f.LastDay != "2026-12-20" || f.PRs.N != 2 || f.Issues == nil || *f.Issues != 2 || f.Partial || f.Since != "" ||
		len(f.Open) != 2 || f.Open[0].Number != 4 || f.Open[0].Days != 4 || f.Open[0].Title != "<b>una PR</b>" ||
		len(f.Workflows) != 1 || !f.Workflows[0].Fails {
		t.Fatalf("%+v", f)
	}
	if len(f.Activity) != 7 || f.Activity[5].N != 1 || !f.Activity[5].Known || len(f.Workflows[0].History) != 1 || !f.Workflows[0].History[0].Fails {
		t.Fatalf("series: %+v %+v", f.Activity, f.Workflows)
	}
	w := textos(f.Watching)
	if len(f.Watching) != 2 || !strings.Contains(w, "«tests» acaba de fallar") || !strings.Contains(w, "La PR 4 no es mou des del 17/12") || strings.Contains(w, "<b>") {
		t.Fatalf("vigila: %s", w)
	}
}

// A finding waits: the next day, before and after the cycle, until the person
// answers, a reading proves it is over, or its days end.
func TestTroballaEspera(t *testing.T) {
	d := nouDiari()
	d.cicle(day, false, run(1, day-2, 1), pr(4, day-8))
	if v := d.vista(day); len(v.Findings) != 2 || v.ToDo != 2 {
		t.Fatalf("%+v", v.Findings)
	}
	v := d.vista(day + 1) // no cycle yet
	if v.State != vista.StateFindings || v.ToDo != 2 || v.Findings[0].Date != "2026-12-21" || v.Last != "2026-12-21" {
		t.Fatalf("before the cycle: %+v", v)
	}
	if v := d.vista(day + 8); len(v.Findings) != 0 || v.State != vista.StateNoCycle {
		t.Fatalf("after its days: %+v", v)
	}

	// The CI passes and the PR is not open any more: said once, with the change.
	d.cicle(day+1, false, run(1, day-2, 1), run(2, day+1, 0), commit(3, day+1))
	v = d.vista(day + 1)
	if v.State != vista.StateNothing || v.ToDo != 0 || len(v.Findings) != 0 || len(v.Solved) != 2 {
		t.Fatalf("solved: %+v", v)
	}
	if n := textos(v.Cards[0].News); n != "1 commit nou | «tests» torna a passar | La PR 4 ja no és oberta" {
		t.Fatalf("canvis: %s", n)
	}
	d.cicle(day+2, false, run(2, day+1, 0), commit(3, day+1))
	if v := d.vista(day + 2); len(v.Solved) != 0 || len(v.Findings) != 0 || len(v.Cards[0].News) != 0 {
		t.Fatalf("said twice: %+v", v)
	}
}

// A reading that failed in part proves nothing: the PR it did not see is
// neither closed nor solved, and the number of issues is not told.
func TestLecturaIncompleta(t *testing.T) {
	d := nouDiari()
	d.cicle(day, false, pr(4, day-8))
	d.cicle(day+1, true)
	v := d.vista(day + 1)
	if len(v.Solved) != 0 || v.ToDo != 1 || len(v.Cards[0].News) != 0 || !v.Cards[0].Partial || v.Cards[0].Issues != nil {
		t.Fatalf("%+v", v)
	}
}

// What the person answered is not shown again, except an accepted encàrrec,
// which waits to be marked as done.
func TestRespostaTanca(t *testing.T) {
	for _, c := range []struct {
		answer string
		left   int
	}{{projectes.AnswerNoise, 0}, {projectes.AnswerLater, 0}, {projectes.AnswerYes, 1}} {
		d := nouDiari()
		d.cicle(day, false, pr(4, day-8))
		seq := len(d.t.Events)
		d.add(projectes.Event{Day: day, Kind: projectes.KindAnswer, Ref: seq, Answer: c.answer})
		if v := d.vista(day + 1); len(v.Findings) != c.left || v.ToDo != 0 {
			t.Fatalf("%s: %+v", c.answer, v.Findings)
		}
		if c.left == 1 {
			d.add(projectes.Event{Day: day + 1, Kind: projectes.KindAction, Ref: seq, By: "person"})
			if v := d.vista(day + 1); len(v.Findings) != 0 {
				t.Fatalf("done: %+v", v.Findings)
			}
		}
	}
}

// The name of a workflow enters a sentence, which can end in an issue, only
// when it is plain.
func TestNomDeWorkflow(t *testing.T) {
	d := nouDiari()
	r := run(1, day-2, 1)
	r.Title = "@algu [x](https://example.org)"
	d.cicle(day, false, r)
	f := d.vista(day).Findings[0]
	if strings.Contains(f.Title+f.Why+f.Action.Text+f.Action.URL, "algu") || !strings.HasPrefix(f.Title, "El CI de la branca principal") {
		t.Fatalf("%+v", f)
	}
}
