package explore_test

// Pure domain tests. They drive Need/Step by hand with observations read from
// the SYNTHETIC fixture; no port, no app. Figures are synthetic.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

const (
	xen     = "00000000-0000-4000-8000-000000000001"
	anchorA = "Q901001"
	budget  = 60
)

var (
	dataOnce sync.Once
	data     *fixture.Data
	dataErr  error
)

func load(t testing.TB) *fixture.Data {
	t.Helper()
	dataOnce.Do(func() {
		raw, err := os.ReadFile(filepath.Join("testdata", "graph", "synthetic-v1.json"))
		if err == nil {
			data, err = fixture.Load(raw, explore.RulesV1().Langs)
		}
		dataErr = err
	})
	if dataErr != nil {
		t.Fatal(dataErr)
	}
	return data
}

func balanced() []int { d := explore.RulesV1().Balanced; return d[:] }

func start(t testing.TB, seed uint64, anchor string) explore.Trajectory {
	t.Helper()
	tr, err := explore.New(xen, seed, balanced(), explore.Anchor{Text: "curiositat sintètica", QID: anchor, By: "curator"})
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// drive runs cycles with the pure functions only, reading observations directly.
func drive(t testing.TB, tr explore.Trajectory, store explore.Store, from, n int) (explore.Trajectory, explore.Store) {
	t.Helper()
	d := load(t)
	for c := from; c < from+n; c++ {
		s, err := explore.Replay(tr, store)
		if err == nil {
			s, err = explore.Begin(s, c, c, budget)
		}
		if err != nil {
			t.Fatal(err)
		}
		for {
			var obs []explore.Observation
			need := explore.Need(s)
			for _, q := range need.QIDs() {
				o, ok := d.Peek(q)
				if !ok {
					t.Fatalf("fixture has no %s", q)
				}
				if q != need.Expand {
					o = fixture.Read(o)
				}
				obs = append(obs, o)
				store[explore.ObsHash(o)] = o
			}
			var dec explore.Decision
			req := 0
			if len(obs) > 0 {
				req = 1
			}
			if need.Expand != "" {
				req = 2
			}
			s, dec = explore.Step(s, obs, req)
			if dec.Err != nil {
				t.Fatal(dec.Err)
			}
			tr.Events = append(tr.Events, dec.Events...)
			if dec.Done {
				break
			}
		}
	}
	return tr, store
}

func valid(t testing.TB) ([]byte, explore.Store) {
	t.Helper()
	tr, store := drive(t, start(t, 4, anchorA), explore.Store{}, 1, 3)
	raw, err := explore.Encode(tr)
	if err != nil {
		t.Fatal(err)
	}
	return raw, store
}

// A13
func TestDNAMapping(t *testing.T) {
	all := func(v int) []int {
		d := make([]int, explore.Traits)
		for i := range d {
			d[i] = v
		}
		return d
	}
	r := explore.RulesV1()
	cases := []struct {
		name string
		dna  []int
		want explore.Params
	}{
		{"tot 0", all(0), explore.Params{WNov: 20, WRel: 20, WStr: 30, WPref: 10, WCont: 0, WRep: 10, WHub: 10, StepMin: 10, FindMin: 40, NovMin: 50, RelMin: 5, RelSat: 10, StepsMax: 8, BacksMax: 1, Oblit: 4}},
		{"tot 100", all(100), explore.Params{WNov: 80, WRel: 80, WStr: 30, WPref: 50, WCont: 30, WRep: 40, WHub: 60, StepMin: 30, FindMin: 70, NovMin: 50, RelMin: 30, RelSat: 60, StepsMax: 12, BacksMax: 3, Oblit: 0}},
		{"Equilibrada", r.Balanced[:], explore.Params{WNov: 50, WRel: 50, WStr: 30, WPref: 30, WCont: 15, WRep: 25, WHub: 35, StepMin: 20, FindMin: 55, NovMin: 50, RelMin: 17, RelSat: 34, StepsMax: 10, BacksMax: 2, Oblit: 2}},
		{"Aprofundir", r.Deepen[:], explore.Params{WNov: 32, WRel: 74, WStr: 30, WPref: 30, WCont: 24, WRep: 16, WHub: 40, StepMin: 22, FindMin: 58, NovMin: 50, RelMin: 27, RelSat: 54, StepsMax: 10, BacksMax: 2, Oblit: 2}},
		{"Desviar-se", r.Drift[:], explore.Params{WNov: 74, WRel: 32, WStr: 30, WPref: 30, WCont: 6, WRep: 37, WHub: 30, StepMin: 18, FindMin: 52, NovMin: 50, RelMin: 10, RelSat: 20, StepsMax: 10, BacksMax: 2, Oblit: 2}},
	}
	for _, c := range cases {
		if got := explore.Derive(c.dna); got != c.want {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
	// The reference DNAs are the ones of 02 §3.6.
	if r.Deepen != [explore.Traits]int{20, 60, 80, 50, 50, 90, 50, 50, 50} || r.Drift != [explore.Traits]int{90, 40, 20, 50, 50, 20, 50, 50, 50} {
		t.Error("reference DNAs differ from 02 §3.6")
	}
}

// A14, domain half: an incoming link whose source no longer declares a statement
// to the current node is dropped without error.
func TestStaleIncoming(t *testing.T) {
	langs := explore.RulesV1().Langs
	mk := func(q string, in []string, edges ...explore.Edge) explore.Observation {
		return explore.Observation{QID: q, Rev: "1", Label: map[string]string{"ca": "sintètic " + q}, Classes: []string{"Q900011"}, In: in, InDegree: len(in), Edges: edges, Expanded: in != nil}
	}
	anchor := mk("Q1", []string{"Q2", "Q3"})
	stale := mk("Q2", nil, explore.Edge{P: "P361", Q: "Q99"})                                // points elsewhere
	live := mk("Q3", nil, explore.Edge{P: "P361", Q: "Q1"}, explore.Edge{P: "P17", Q: "Q1"}) // P17 is not whitelisted
	for _, o := range []explore.Observation{anchor, stale, live} {
		if err := explore.ValidateObservation(o, langs); err != nil {
			t.Fatal(err)
		}
	}
	tr, err := explore.New(xen, 1, balanced(), explore.Anchor{Text: "prova", QID: "Q1", By: "curator"})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := explore.Replay(tr, explore.Store{})
	s, _ = explore.Begin(s, 1, 1, budget)
	s, d := explore.Step(s, []explore.Observation{anchor}, 1)
	if d.Err != nil || len(d.Events) != 0 {
		t.Fatalf("unexpected decision %+v", d)
	}
	if need := explore.Need(s); strings.Join(need.Read, ",") != "Q2,Q3" || need.Expand != "" {
		t.Fatalf("need %v", need)
	}
	_, d = explore.Step(s, []explore.Observation{stale, live}, 1)
	if d.Err != nil || len(d.Events) == 0 {
		t.Fatalf("decision %+v", d)
	}
	e := d.Events[0]
	if e.Kind != explore.KindStep || e.To != "Q3" || e.Dir != -1 || e.Via != "P361" || e.Cands != 1 {
		t.Fatalf("expected only the live incoming candidate, got %+v", e)
	}
}

// A10
func TestReject(t *testing.T) {
	raw, store := valid(t)
	base, _, err := explore.Parse(raw, store)
	if err != nil {
		t.Fatalf("valid journal rejected: %v", err)
	}
	step := -1
	for i, e := range base.Events {
		if e.Kind == explore.KindStep && step < 0 {
			step = i
		}
	}
	if step < 0 || len(base.Events) < 3 {
		t.Fatal("base journal too short")
	}
	clone := func() explore.Trajectory {
		var x explore.Trajectory
		if err := json.Unmarshal(raw, &x); err != nil {
			t.Fatal(err)
		}
		return x
	}
	last := len(base.Events) - 1
	mutate := map[string]func(*explore.Trajectory){
		"seq gap":           func(x *explore.Trajectory) { x.Events[1].Seq += 4 },
		"seq repeated":      func(x *explore.Trajectory) { x.Events[2].Seq = x.Events[1].Seq },
		"bad QID":           func(x *explore.Trajectory) { x.Events[step].To = "Q0123" },
		"bad QID letters":   func(x *explore.Trajectory) { x.Events[step].To = "q901002" },
		"bad PID":           func(x *explore.Trajectory) { x.Events[step].Via = "P0" },
		"PID off whitelist": func(x *explore.Trajectory) { x.Events[step].Via = "P17" },
		"rules hash":        func(x *explore.Trajectory) { x.Engine.RulesHash = strings.Repeat("0", 64) },
		"engine version":    func(x *explore.Trajectory) { x.Engine.Version = "explore/0" },
		"score total":       func(x *explore.Trajectory) { x.Events[step].Score.Total++ },
		"score weight":      func(x *explore.Trajectory) { x.Events[step].Score.WNov++ },
		"anchor QID":        func(x *explore.Trajectory) { x.Anchors[0].QID = "Q-1" },
		"anchor text":       func(x *explore.Trajectory) { x.Anchors[0].Text = strings.Repeat("x", 201) },
		"dna range":         func(x *explore.Trajectory) { x.DNA[0] = 101 },
		"xen id":            func(x *explore.Trajectory) { x.XenID = "not-a-uuid" },
		"open cycle":        func(x *explore.Trajectory) { x.Events = x.Events[:last] },
		"unknown kind":      func(x *explore.Trajectory) { x.Events[0].Kind = "executa" },
		"obs not sorted":    func(x *explore.Trajectory) { o := x.Events[step].Obs; o[0], o[len(o)-1] = o[len(o)-1], o[0] },
		"obs missing":       func(x *explore.Trajectory) { x.Events[step].Obs = []string{strings.Repeat("a", 64)} },
		"failure no error": func(x *explore.Trajectory) {
			x.Events[last] = explore.Event{Seq: last + 1, Day: x.Events[last].Day, Cycle: x.Events[last].Cycle, Kind: explore.KindFailure, To: anchorA}
		},
		"feedback to nothing": func(x *explore.Trajectory) {
			x.Events = append(x.Events, explore.Event{Seq: last + 2, Day: 9, Kind: explore.KindFeedback, Answer: "guarda", Ref: 1})
		},
	}
	for name, f := range mutate {
		x := clone()
		f(&x)
		b, _ := explore.Encode(x)
		if _, _, err := explore.Parse(b, store); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, _, err := explore.Parse(bytes.Replace(raw, []byte(`{"Version":1`), []byte(`{"Extra":1,"Version":1`), 1), store); err == nil {
		t.Error("unknown top-level field accepted")
	}
	if _, _, err := explore.Parse(bytes.Replace(raw, []byte(`"Kind":"pas"`), []byte(`"Kind":"pas","Run":"rm"`), 1), store); err == nil {
		t.Error("unknown event field accepted")
	}
	if _, _, err := explore.Parse(append(append([]byte{}, raw...), `{}`...), store); err == nil {
		t.Error("trailing data accepted")
	}
	if _, _, err := explore.Parse(append(append([]byte{}, raw...), bytes.Repeat([]byte(" "), explore.MaxTrajectoryBytes)...), store); err == nil {
		t.Error("oversize journal accepted")
	}
	// An altered observation in the store is refused.
	for h, o := range store {
		o.Rev = "999"
		bad := explore.Store{}
		for k, v := range store {
			bad[k] = v
		}
		bad[h] = o
		if _, _, err := explore.Parse(raw, bad); err == nil {
			t.Error("altered observation accepted")
		}
		break
	}
	many := start(t, 4, anchorA)
	for i := 1; i <= explore.MaxEvents+1; i++ {
		kind := explore.KindPause
		if i%2 == 0 {
			kind = explore.KindResume
		}
		many.Events = append(many.Events, explore.Event{Seq: i, Kind: kind})
	}
	b, _ := explore.Encode(many)
	if _, _, err := explore.Parse(b, explore.Store{}); err == nil {
		t.Error("more than MaxEvents accepted")
	}
	many.Events = many.Events[:explore.MaxEvents]
	b, _ = explore.Encode(many)
	if _, _, err := explore.Parse(b, explore.Store{}); err != nil {
		t.Errorf("exactly MaxEvents rejected: %v", err)
	}
}

// Without its observations a journal still validates, but cannot continue.
func TestParseWithoutStore(t *testing.T) {
	raw, _ := valid(t)
	_, s, err := explore.Parse(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := explore.Begin(s, 99, 99, budget); err == nil {
		t.Fatal("incomplete state allowed to continue")
	}
}

// Feedback, pausa and represa are part of the contract even if scoring does not use feedback yet.
func TestContractEvents(t *testing.T) {
	tr, store := drive(t, start(t, 4, anchorA), explore.Store{}, 1, 3)
	find := 0
	for _, e := range tr.Events {
		if e.Kind == explore.KindFinding {
			find = e.Seq
		}
	}
	if find == 0 {
		t.Skip("no troballa in this synthetic run")
	}
	n, day := len(tr.Events), tr.Events[len(tr.Events)-1].Day
	tr.Events = append(tr.Events,
		explore.Event{Seq: n + 1, Day: day, Kind: explore.KindFeedback, Answer: "per_aqui_no", Ref: find},
		explore.Event{Seq: n + 2, Day: day, Kind: explore.KindPause},
		explore.Event{Seq: n + 3, Day: day + 1, Kind: explore.KindResume})
	if _, err := explore.Replay(tr, store); err != nil {
		t.Fatalf("contract events rejected: %v", err)
	}
	drive(t, tr, store, day+1, 1)
}

// A11
func FuzzParse(f *testing.F) {
	raw, store := valid(f)
	f.Add(raw)
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"Version":1,"Events":[]}`))
	f.Add(raw[:len(raw)/2])
	f.Fuzz(func(t *testing.T, b []byte) {
		tr, _, err := explore.Parse(b, store)
		if err != nil {
			return
		}
		again, err := explore.Encode(tr)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := explore.Parse(again, store); err != nil {
			t.Fatalf("accepted journal does not round-trip: %v", err)
		}
	})
}

// A11
func FuzzObservation(f *testing.F) {
	d := load(f)
	langs := explore.RulesV1().Langs
	for _, q := range []string{anchorA, "Q904001", "Q905001", "Q905003", "Q900001", "Q901010"} {
		o, _ := d.Peek(q)
		raw, _ := json.Marshal(o)
		f.Add(raw)
	}
	f.Add([]byte(`{"QID":"Q1"}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		o, err := explore.ParseObservation(b, langs)
		if err != nil {
			return
		}
		if explore.ValidateObservation(o, langs) != nil || explore.ObsHash(o) != explore.ObsHash(o) {
			t.Fatal("accepted observation is not stable")
		}
	})
}

// Contract rules added for encàrrec 02: budget, request costs, pausa and
// deferred anchors (BUILDER19, BUILDER22, BUILDER23).
func TestContractB2(t *testing.T) {
	raw, store := valid(t)
	clone := func() explore.Trajectory {
		var x explore.Trajectory
		if err := json.Unmarshal(raw, &x); err != nil {
			t.Fatal(err)
		}
		return x
	}
	base := clone()
	first, second := 0, -1
	for i, e := range base.Events {
		if i > 0 && e.Cycle == base.Events[0].Cycle && e.Req != nil && second < 0 {
			second = i
		}
	}
	if base.Events[first].Budget != budget || second < 0 {
		t.Fatalf("base journal lacks a budget or a second event with requests")
	}
	n := len(base.Events)
	lastDay := base.Events[n-1].Day
	mutate := map[string]func(*explore.Trajectory){
		"no budget on the first event":   func(x *explore.Trajectory) { x.Events[first].Budget = 0 },
		"budget over MaxBudget":          func(x *explore.Trajectory) { x.Events[first].Budget = explore.RulesV1().MaxBudget + 1 },
		"budget on a later event":        func(x *explore.Trajectory) { x.Events[second].Budget = 5 },
		"request cost over CallMax":      func(x *explore.Trajectory) { x.Events[second].Req[0] = explore.RulesV1().CallMax + 1 },
		"negative request cost":          func(x *explore.Trajectory) { x.Events[second].Req[0] = -1 },
		"costs without observations":     func(x *explore.Trajectory) { x.Events[second].Obs = nil },
		"more calls than observations":   func(x *explore.Trajectory) { x.Events[second].Req = make([]int, len(x.Events[second].Obs)+1) },
		"calls the budget could not pay": func(x *explore.Trajectory) { x.Events[first].Budget = 2 },
		"req on a pausa": func(x *explore.Trajectory) {
			x.Events = append(x.Events, explore.Event{Seq: n + 1, Day: lastDay, Kind: explore.KindPause, Req: []int{1}})
		},
		"represa without pausa": func(x *explore.Trajectory) {
			x.Events = append(x.Events, explore.Event{Seq: n + 1, Day: lastDay, Kind: explore.KindResume})
		},
		"two pausas": func(x *explore.Trajectory) {
			x.Events = append(x.Events, explore.Event{Seq: n + 1, Day: lastDay, Kind: explore.KindPause}, explore.Event{Seq: n + 2, Day: lastDay, Kind: explore.KindPause})
		},
		"cycle while paused": func(x *explore.Trajectory) {
			c := x.Events[0]
			c.Seq, c.Day, c.Cycle = n+2, lastDay+1, x.Events[n-1].Cycle+1
			x.Events = append(x.Events, explore.Event{Seq: n + 1, Day: lastDay, Kind: explore.KindPause}, c)
		},
		"two anchors waiting": func(x *explore.Trajectory) {
			x.Anchors = append(x.Anchors, explore.Anchor{Seq: n, Text: "a", QID: "Q2", By: "person"}, explore.Anchor{Seq: n + 1, Text: "b", QID: "Q3", By: "person"})
		},
		"anchor inside a cycle": func(x *explore.Trajectory) {
			x.Anchors = append(x.Anchors, explore.Anchor{Seq: second + 1, Text: "a", QID: "Q2", By: "person"})
		},
		"anchor seq 0": func(x *explore.Trajectory) { x.Anchors[0].Seq = 0 },
	}
	for name, m := range mutate {
		x := clone()
		m(&x)
		if _, err := explore.Replay(x, store); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// Accepted: no anchor before the first cycle, pausa/represa before it,
	// and an anchor recorded after pausa events applies at the next cycle.
	empty, err := explore.Create(xen, 1, balanced())
	if err != nil || len(empty.Anchors) != 0 {
		t.Fatalf("create without anchor: %v", err)
	}
	empty.Events = append(empty.Events, explore.Event{Seq: 1, Day: 1, Kind: explore.KindPause}, explore.Event{Seq: 2, Day: 1, Kind: explore.KindResume})
	empty.Anchors = []explore.Anchor{{Seq: 2, Text: "curiositat sintètica", QID: anchorA, By: "person"}}
	if _, err := explore.Replay(empty, explore.Store{}); err != nil {
		t.Fatalf("anchor after pausa events rejected: %v", err)
	}
	s, _ := explore.Replay(empty, explore.Store{})
	if !s.PendingAnchor() || s.Paused {
		t.Fatal("anchor should wait for the next cycle")
	}
	drive(t, empty, explore.Store{}, 2, 1)
	if _, err := explore.Begin(s, 2, 1, 0); err == nil {
		t.Fatal("cycle without budget opened")
	}
	if _, d := explore.Step(s, nil, 0); d.Err == nil {
		t.Fatal("step outside a cycle")
	}
}
