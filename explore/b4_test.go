package explore_test

// Encàrrec 09 (B4): read or expand (CTO33), Wikis (CTO34) and the preference
// by relation group (CTO35). Synthetic fixture v1; figures are synthetic.

import (
	"slices"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

// CTO33: the domain asks for one expansion at a time, the anchor first, and
// reads the targets of the node it stands on without their incoming links.
func TestReadOrExpand(t *testing.T) {
	d := load(t)
	tr := start(t, 1, anchorA)
	s, _ := explore.Replay(tr, explore.Store{})
	s, _ = explore.Begin(s, 1, 1, budget)
	need := explore.Need(s)
	if need.Expand != anchorA || len(need.Read) != 0 {
		t.Fatalf("first need %+v", need)
	}
	full, _ := d.Peek(anchorA)
	// A read where an expansion was asked, and an expansion of something else, are refused.
	if _, dec := explore.Step(s, []explore.Observation{fixture.Read(full)}, 1); dec.Err == nil {
		t.Fatal("a read accepted for an expansion")
	}
	s, dec := explore.Step(s, []explore.Observation{full}, 2)
	if dec.Err != nil {
		t.Fatal(dec.Err)
	}
	need = explore.Need(s)
	if need.Expand != "" || len(need.Read) == 0 {
		t.Fatalf("second need %+v", need)
	}
	var reads []explore.Observation
	for _, q := range need.Read {
		o, _ := d.Peek(q)
		reads = append(reads, fixture.Read(o))
	}
	expanded, _ := d.Peek(need.Read[0])
	if _, dec := explore.Step(s, append([]explore.Observation{expanded}, reads[1:]...), 1); dec.Err == nil {
		t.Fatal("an expansion accepted for a read")
	}
	if _, dec := explore.Step(s, reads, explore.RulesV1().CallMax+1); dec.Err == nil {
		t.Fatal("a call above CallMax accepted")
	}
	s, dec = explore.Step(s, reads, 1)
	if dec.Err != nil || len(dec.Events) == 0 || dec.Events[0].Kind != explore.KindStep {
		t.Fatalf("decision %+v", dec)
	}
	// The node reached is known as read; the next need expands it.
	if need = explore.Need(s); need.Expand != dec.Events[0].To || s.Known[need.Expand].Expanded {
		t.Fatalf("after the pas: %+v", need)
	}
}

// CTO33: a read carries neither In nor InDegree; Wikis is bounded.
func TestReadObservationValid(t *testing.T) {
	langs := explore.RulesV1().Langs
	o, _ := load(t).Peek(anchorA)
	if err := explore.ValidateObservation(o, langs); err != nil || !o.Expanded {
		t.Fatalf("expanded: %v", err)
	}
	r := fixture.Read(o)
	if err := explore.ValidateObservation(r, langs); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]explore.Observation{
		"read with In":       func() explore.Observation { x := r; x.In = []string{"Q2"}; x.InDegree = 1; return x }(),
		"read with InDegree": func() explore.Observation { x := r; x.InDegree = 3; return x }(),
		"negative Wikis":     func() explore.Observation { x := r; x.Wikis = -1; return x }(),
		"too many Wikis":     func() explore.Observation { x := r; x.Wikis = 10_001; return x }(),
	} {
		if explore.ValidateObservation(bad, langs) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

// CTO34: a candidate with more than WikisCap wikis does not pass the gate, and
// below it Hub grows in proportion.
func TestWikisGate(t *testing.T) {
	r := explore.RulesV1()
	mk := func(q string, wikis int, in []string, edges ...explore.Edge) explore.Observation {
		return explore.Observation{QID: q, Rev: "1", Label: map[string]string{"ca": "sintètic " + q}, Classes: []string{"Q900011"},
			In: in, InDegree: len(in), Edges: edges, Expanded: in != nil, Wikis: wikis}
	}
	anchor := mk("Q1", 0, []string{}, explore.Edge{P: "P361", Q: "Q2"}, explore.Edge{P: "P361", Q: "Q3"})
	famous := mk("Q2", r.WikisCap+1, nil)
	known := mk("Q3", r.WikisCap/2, nil)
	tr, err := explore.New(xen, 1, balanced(), explore.Anchor{Text: "prova", QID: "Q1", By: "curator"})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := explore.Replay(tr, explore.Store{})
	s, _ = explore.Begin(s, 1, 1, budget)
	s, _ = explore.Step(s, []explore.Observation{anchor}, 2)
	_, d := explore.Step(s, []explore.Observation{famous, known}, 1)
	if d.Err != nil || len(d.Events) == 0 {
		t.Fatalf("decision %+v", d)
	}
	e := d.Events[0]
	if e.Kind != explore.KindStep || e.To != "Q3" || e.Cands != 1 || e.Score.Hub != explore.Scale/2 {
		t.Fatalf("expected only Q3 with Hub %d, got %+v %+v", explore.Scale/2, e, e.Score)
	}
}

// G4 (CTO35): a per_aqui_no lowers the preference of the group of the troballa
// in the next pas of that group, and the journal replays; a forged Pref does not.
func TestPreferenceFromFeedback(t *testing.T) {
	tr, store := drive(t, start(t, 4, anchorA), explore.Store{}, 1, 3)
	find := tr.Events[slices.IndexFunc(tr.Events, func(e explore.Event) bool { return e.Kind == explore.KindFinding })]
	reached := tr.Events[find.Seq-2] // the pas that reached it
	group := groupOf(t, reached.Via)
	n, day := len(tr.Events), tr.Events[len(tr.Events)-1].Day
	tr.Events = append(tr.Events, explore.Event{Seq: n + 1, Day: day, Kind: explore.KindFeedback, Answer: "per_aqui_no", Ref: find.Seq})
	tr, store = drive(t, tr, store, day+1, 3)
	seen := false
	for _, e := range tr.Events[n+1:] {
		if e.Kind != explore.KindStep {
			continue
		}
		want := 0
		if groupOf(t, e.Via) == group {
			// −250 on the day of the feedback, 50 forgotten per new day (Oblit 2 with Con 50).
			want = (-250 + 50*(e.Day-day)) * explore.Scale / 1000
			seen = true
		}
		if e.Score.Pref != want {
			t.Fatalf("pas %d via %s (%s): Pref %d, want %d", e.Seq, e.Via, groupOf(t, e.Via), e.Score.Pref, want)
		}
	}
	if !seen {
		t.Fatalf("no later pas of group %s: the test does not exercise the preference", group)
	}
	if _, err := explore.Replay(tr, store); err != nil {
		t.Fatal(err)
	}
	// A pas whose Pref does not follow from the feedback does not replay.
	for i, e := range tr.Events[n+1:] {
		if e.Kind == explore.KindStep {
			bad := tr
			bad.Events = slices.Clone(tr.Events)
			sc := *e.Score
			sc.Pref++
			sc.Total = sc.Sum()
			bad.Events[n+1+i].Score = &sc
			if _, err := explore.Replay(bad, store); err == nil {
				t.Fatal("a forged Pref replays")
			}
			break
		}
	}
}

func groupOf(t *testing.T, pid string) string {
	t.Helper()
	for _, p := range explore.RulesV1().Properties {
		if p.PID == pid {
			return p.Group
		}
	}
	t.Fatalf("no property %s", pid)
	return ""
}
