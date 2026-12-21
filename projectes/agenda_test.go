package projectes_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/qtorb/9xadn/projectes"
)

// agendaCycle is the index of the mode event of the agenda cycle of the vector.
func agendaCycle(t *testing.T, tr projectes.Trajectory) int {
	t.Helper()
	for i, e := range tr.Events {
		if e.Kind == projectes.KindMode && e.Mode == projectes.ModeAgenda {
			return i
		}
	}
	t.Fatal("the vector has no agenda cycle")
	return 0
}

func TestReplayAgenda(t *testing.T) {
	tr, store, _ := vector(t)
	start := agendaCycle(t, tr)
	if err := projectes.ReplayAgenda(tr, store, start); err != nil {
		t.Fatal(err)
	}
	var steps []int
	end := start + 1
	for ; end < len(tr.Events) && tr.Events[end].Cycle == tr.Events[start].Cycle; end++ {
		if k := tr.Events[end].Kind; k == projectes.KindStep || k == projectes.KindBack {
			steps = append(steps, end)
		}
		if k := tr.Events[end].Kind; k == projectes.KindAction || k == projectes.KindProposal || k == projectes.KindNothing {
			break
		}
	}
	if len(steps) < 2 {
		t.Fatalf("the agenda cycle has %d steps", len(steps))
	}
	cut := func(at int, reason string) projectes.Trajectory {
		c := tr
		c.Events = append(slices.Clone(tr.Events[:at+1]), tr.Events[end:]...)
		c.Events[at].Reason = reason
		return c
	}
	var we *projectes.WalkError
	// A walk that stops while it could go on.
	if err := projectes.ReplayAgenda(cut(steps[0], ""), store, start); !errors.As(err, &we) || we.Seq != tr.Events[steps[0]].Seq {
		t.Fatalf("truncated walk: %v", err)
	}
	// The same stop for lack of budget is a walk that ends.
	if err := projectes.ReplayAgenda(cut(steps[0], projectes.ReasonBudget), store, start); err != nil {
		t.Fatalf("stop by budget: %v", err)
	}
	for name, change := range map[string]func(*projectes.Event){
		"to":    func(e *projectes.Event) { e.To = e.From },
		"ties":  func(e *projectes.Event) { e.Ties++ },
		"cands": func(e *projectes.Event) { e.Cands++ },
		"kind": func(e *projectes.Event) {
			if e.Kind == projectes.KindStep {
				e.Kind = projectes.KindBack
			} else {
				e.Kind = projectes.KindStep
			}
		},
	} {
		c := tr
		c.Events = slices.Clone(tr.Events)
		change(&c.Events[steps[1]])
		if err := projectes.ReplayAgenda(c, store, start); !errors.As(err, &we) || we.Seq != tr.Events[steps[1]].Seq {
			t.Errorf("%s changed: %v", name, err)
		}
	}
}
