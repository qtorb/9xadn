package explore_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/source/fixture"
)

func valid(t testing.TB) explore.Trajectory {
	t.Helper()
	return cycles(t, start(t, 4, mid(), anchorA), &fixture.Source{G: loadGraph(t)}, 1, 3)
}

func clone(t testing.TB, tr explore.Trajectory) explore.Trajectory {
	t.Helper()
	var out explore.Trajectory
	if err := json.Unmarshal(encode(t, tr), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func firstStep(tr explore.Trajectory) int {
	for i, e := range tr.Events {
		if e.Kind == explore.KindStep {
			return i
		}
	}
	return -1
}

// A10
func TestReject(t *testing.T) {
	base := valid(t)
	raw := encode(t, base)
	if _, _, err := explore.Parse(raw); err != nil {
		t.Fatalf("valid journal rejected: %v", err)
	}
	if len(base.Events) < 3 || firstStep(base) < 0 {
		t.Fatal("base journal too short for the rejection cases")
	}
	mutate := map[string]func(*explore.Trajectory){
		"seq gap":           func(x *explore.Trajectory) { x.Events[1].Seq += 4 },
		"seq repeated":      func(x *explore.Trajectory) { x.Events[2].Seq = x.Events[1].Seq },
		"bad QID":           func(x *explore.Trajectory) { x.Events[firstStep(*x)].To = "Q0123" },
		"bad QID letters":   func(x *explore.Trajectory) { x.Events[firstStep(*x)].To = "q901002" },
		"bad PID":           func(x *explore.Trajectory) { x.Events[firstStep(*x)].Via = "P0" },
		"PID off whitelist": func(x *explore.Trajectory) { x.Events[firstStep(*x)].Via = "P17" },
		"rules hash":        func(x *explore.Trajectory) { x.Engine.RulesHash = strings.Repeat("0", 64) },
		"engine version":    func(x *explore.Trajectory) { x.Engine.Version = "explore/0" },
		"score total":       func(x *explore.Trajectory) { x.Events[firstStep(*x)].Score.Total++ },
		"score weight":      func(x *explore.Trajectory) { x.Events[firstStep(*x)].Score.WNov++ },
		"anchor QID":        func(x *explore.Trajectory) { x.Anchors[0].QID = "Q-1" },
		"anchor text":       func(x *explore.Trajectory) { x.Anchors[0].Text = strings.Repeat("x", 201) },
		"dna range":         func(x *explore.Trajectory) { x.DNA[0] = 101 },
		"xen id":            func(x *explore.Trajectory) { x.XenID = "not-a-uuid" },
		"open cycle":        func(x *explore.Trajectory) { x.Events = x.Events[:len(x.Events)-1] },
		"unknown kind":      func(x *explore.Trajectory) { x.Events[0].Kind = "executa" },
		"failure with no error": func(x *explore.Trajectory) {
			x.Events[len(x.Events)-1] = explore.Event{Seq: len(x.Events), Day: x.Events[len(x.Events)-1].Day, Cycle: x.Events[len(x.Events)-1].Cycle, Kind: explore.KindFailure, To: anchorA}
		},
		"feedback to nothing": func(x *explore.Trajectory) {
			x.Events = append(x.Events, explore.Event{Seq: len(x.Events) + 1, Day: 9, Kind: explore.KindFeedback, Answer: "guarda", Ref: 1})
		},
	}
	for name, f := range mutate {
		x := clone(t, base)
		f(&x)
		if _, _, err := explore.Parse(encode(t, x)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// Unknown field, trailing data, oversize and too many events act on bytes.
	if _, _, err := explore.Parse(bytes.Replace(raw, []byte(`{"Version":1`), []byte(`{"Extra":1,"Version":1`), 1)); err == nil {
		t.Error("unknown top-level field accepted")
	}
	if _, _, err := explore.Parse(bytes.Replace(raw, []byte(`"Kind":"pas"`), []byte(`"Kind":"pas","Run":"rm"`), 1)); err == nil {
		t.Error("unknown event field accepted")
	}
	if _, _, err := explore.Parse(append(append([]byte{}, raw...), []byte(`{}`)...)); err == nil {
		t.Error("trailing data accepted")
	}
	if _, _, err := explore.Parse(append(append([]byte{}, raw...), bytes.Repeat([]byte(" "), explore.MaxTrajectoryBytes)...)); err == nil {
		t.Error("oversize journal accepted")
	}
	many := start(t, 4, mid(), anchorA)
	for i := 1; i <= explore.MaxEvents+1; i++ {
		many.Events = append(many.Events, explore.Event{Seq: i, Kind: explore.KindPause})
	}
	if _, _, err := explore.Parse(encode(t, many)); err == nil {
		t.Error("more than MaxEvents accepted")
	}
	many.Events = many.Events[:explore.MaxEvents]
	if _, _, err := explore.Parse(encode(t, many)); err != nil {
		t.Errorf("exactly MaxEvents rejected: %v", err)
	}
}

// Feedback, pausa and represa are part of the contract even if Cycle does not use feedback yet.
func TestContractEvents(t *testing.T) {
	tr := valid(t)
	var find int
	for _, e := range tr.Events {
		if e.Kind == explore.KindFinding {
			find = e.Seq
		}
	}
	if find == 0 {
		t.Skip("no troballa in this synthetic run")
	}
	n := len(tr.Events)
	day := tr.Events[n-1].Day
	tr.Events = append(tr.Events,
		explore.Event{Seq: n + 1, Day: day, Kind: explore.KindFeedback, Answer: "per_aqui_no", Ref: find},
		explore.Event{Seq: n + 2, Day: day, Kind: explore.KindPause},
		explore.Event{Seq: n + 3, Day: day + 1, Kind: explore.KindResume})
	if _, _, err := explore.Parse(encode(t, tr)); err != nil {
		t.Fatalf("contract events rejected: %v", err)
	}
	if _, err := explore.Cycle(tr, &fixture.Source{G: loadGraph(t)}, day+1, 4, budget); err != nil {
		t.Fatalf("cycle after feedback: %v", err)
	}
}

// A11
func FuzzParse(f *testing.F) {
	raw := encode(f, valid(f))
	f.Add(raw)
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"Version":1,"Events":[]}`))
	f.Add(raw[:len(raw)/2])
	f.Fuzz(func(t *testing.T, b []byte) {
		tr, _, err := explore.Parse(b)
		if err != nil {
			return
		}
		again, err := explore.Encode(tr)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := explore.Parse(again); err != nil {
			t.Fatalf("accepted journal does not round-trip: %v", err)
		}
	})
}

// A11
func FuzzObservation(f *testing.F) {
	g := loadGraph(f)
	for _, q := range []string{anchorA, anchorZ, "Q905001", "Q905003", "Q900001"} {
		o, _ := g.Peek(q)
		raw, _ := json.Marshal(o)
		f.Add(raw)
	}
	f.Add([]byte(`{"QID":"Q1"}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		o, err := explore.ParseObservation(b)
		if err != nil {
			return
		}
		if explore.ValidateObservation(o) != nil || explore.ObsHash(o) != explore.ObsHash(o) {
			t.Fatal("accepted observation is not stable")
		}
	})
}
