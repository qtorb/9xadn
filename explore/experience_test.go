package explore_test

// Contract of the Xen's own experience (rules v2, encàrrec 03, 09): ajust and
// restaura in the journal, Replay that recomputes them, and v1 journals that do
// not change. Synthetic fixture only.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/qtorb/9xadn/explore"
)

func startWith(t testing.TB, hash string, seed uint64, anchor string) explore.Trajectory {
	t.Helper()
	tr, err := explore.CreateWith(xen, seed, balanced(), hash)
	if err != nil {
		t.Fatal(err)
	}
	tr.Anchors = []explore.Anchor{{Seq: 1, Text: "curiositat sintètica", QID: anchor, By: "curator"}}
	return tr
}

func count(tr explore.Trajectory, kind string) int {
	n := 0
	for _, e := range tr.Events {
		if e.Kind == kind {
			n++
		}
	}
	return n
}

// v2run is a v2 journal with ajust on both axes.
func v2run(t testing.TB) (explore.Trajectory, explore.Store) {
	t.Helper()
	tr, store := drive(t, startWith(t, explore.RulesHashV2(), 4, anchorA), explore.Store{}, 1, 8)
	if count(tr, explore.KindAdjust) == 0 {
		t.Fatal("no ajust in 8 synthetic cycles: the test does not exercise the experience")
	}
	return tr, store
}

func TestRulesRegistry(t *testing.T) {
	if explore.RulesHash() != "321328538efa7c083ed353b638fec92df827af96ba9bff8cad1397d9078bf3ba" {
		t.Fatal("the v1 rules hash changed")
	}
	hashes := []string{explore.RulesHash(), explore.RulesHashV2(), explore.RulesHashV2Control()}
	for i, h := range hashes {
		if slices.Index(hashes, h) != i {
			t.Fatal("two rule tables share a hash")
		}
		if _, _, ok := explore.RulesByHash(h); !ok {
			t.Fatalf("hash %d not registered", i)
		}
	}
	if _, _, ok := explore.RulesByHash("00"); ok {
		t.Fatal("unknown hash accepted")
	}
	// v2 is v1 plus the experience block; v2-control has it switched off.
	v1, v2, ctl := explore.RulesV1(), explore.RulesV2(), explore.RulesV2Control()
	v2.Experiencia, v2.Version = nil, 1
	a, _ := json.Marshal(v1)
	b, _ := json.Marshal(v2)
	if !bytes.Equal(a, b) {
		t.Fatal("v2 changes something of v1 besides the experience block")
	}
	e := explore.RulesV2().Experiencia
	if !e.Enabled || ctl.Experiencia.Enabled || e.Step != 1 || e.UnitNov != 3 || e.UnitRel != 3 || e.UnitStepMin != 2 || e.RepeatJaccard != 50 || e.RepeatWindow != 5 || e.FarMargin != 10 ||
		e.Cap != (explore.Formula{Base: 2, Mul: 4, Trait: explore.TraitPlasticity}) || e.Rest != (explore.Formula{Base: 1, Mul: 4, Trait: explore.TraitRetention}) {
		t.Fatalf("experience constants differ from 09 §2.3: %+v", e)
	}
	// A v2 journal carries explore/2; with any other engine version it fails.
	tr := startWith(t, explore.RulesHashV2(), 1, anchorA)
	if tr.Engine.Version != "explore/2" {
		t.Fatal(tr.Engine.Version)
	}
	tr.Engine.Version = "explore/1"
	if _, err := explore.Replay(tr, explore.Store{}); err == nil {
		t.Fatal("v2 rules with engine explore/1 accepted")
	}
	tr.Engine.Version, tr.Engine.RulesHash = "explore/2", "00"
	if _, err := explore.Replay(tr, explore.Store{}); err == nil {
		t.Fatal("unknown rules hash accepted")
	}
}

// F1: a v1 journal written by the B2 code replays, and the same cycles re-run
// with this code give it back byte for byte, with no ajust.
func TestV1Unchanged(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "journal", "v1-b2.json"))
	if err != nil {
		t.Fatal(err)
	}
	ob, err := os.ReadFile(filepath.Join("testdata", "journal", "v1-b2-obs.json"))
	if err != nil {
		t.Fatal(err)
	}
	var obs []explore.Observation
	if err := json.Unmarshal(ob, &obs); err != nil {
		t.Fatal(err)
	}
	store := explore.Store{}
	for _, o := range obs {
		store[explore.ObsHash(o)] = o
	}
	tr, s, err := explore.Parse(raw, store)
	if err != nil {
		t.Fatal(err)
	}
	if s.Experienced() || s.Openness != 0 || s.Tenacity != 0 || count(tr, explore.KindAdjust) != 0 || tr.Engine.Version != "explore/1" {
		t.Fatal("a v1 journal has experience")
	}
	// Re-run: the same cycles with this code, the person's events copied.
	again := startWith(t, explore.RulesHash(), 4, anchorA)
	again.Engine.Version = "explore/1"
	if _, err := explore.Replay(again, explore.Store{}); err != nil {
		t.Fatal(err)
	}
	cut := slices.IndexFunc(tr.Events, func(e explore.Event) bool { return e.Kind == explore.KindFeedback })
	again, st := drive(t, again, explore.Store{}, 1, 4)
	again.Events = append(again.Events, tr.Events[cut:cut+3]...)
	again, _ = drive(t, again, st, tr.Events[cut+2].Day+1, 2)
	got, _ := explore.Encode(again)
	if !bytes.Equal(got, raw) {
		t.Fatal("v1 cycles re-run with rules v2 code differ from the B2 journal")
	}
	// v1 does not know restaura or ajust.
	n := len(tr.Events)
	for _, e := range []explore.Event{
		{Seq: n + 1, Day: 99, Kind: explore.KindRestore},
		{Seq: n + 1, Day: tr.Events[n-1].Day, Cycle: tr.Events[n-1].Cycle, Kind: explore.KindAdjust, Axis: explore.AxisOpenness, Delta: 1, Signal: explore.SignalDrought, Value: 1, Ref: n},
	} {
		bad := tr
		bad.Events = append(slices.Clone(tr.Events), e)
		if _, err := explore.Replay(bad, store); err == nil {
			t.Fatalf("v1 journal accepted %s", e.Kind)
		}
	}
}

// A v2 journal replays with and without observations; every effective weight
// is the DNA plus the tendencies in force, within its range (F4 in the domain).
func TestV2Journal(t *testing.T) {
	tr, store := v2run(t)
	raw, _ := explore.Encode(tr)
	_, full, err := explore.Parse(raw, store)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := explore.Parse(raw, nil); err != nil {
		t.Fatalf("v2 journal without observations: %v", err)
	}
	t.Logf("synthetic v2 run: %d events, %d ajust, obertura %d, tenacitat %d", len(tr.Events), count(tr, explore.KindAdjust), full.Openness, full.Tenacity)
	// Tendencies from the ajust alone, then the weights of every score.
	r := explore.RulesV2()
	o, ten := 0, 0
	for _, e := range tr.Events {
		switch e.Kind {
		case explore.KindAdjust:
			if e.Axis == explore.AxisOpenness {
				o = e.Value
			} else {
				ten = e.Value
			}
			if e.Ref < 1 || e.Ref >= e.Seq || tr.Events[e.Ref-1].Cycle != e.Cycle {
				t.Fatalf("ajust #%d points to #%d outside its cycle", e.Seq, e.Ref)
			}
		case explore.KindStep, explore.KindFinding:
			p := explore.Effective(tr.DNA, r, o, ten)
			if e.Score.WNov != p.WNov || e.Score.WRel != p.WRel {
				t.Fatalf("#%d weights %d/%d, expected %d/%d", e.Seq, e.Score.WNov, e.Score.WRel, p.WNov, p.WRel)
			}
		}
	}
	// v2-control: the same cycles never adjust anything.
	ctl, _ := drive(t, startWith(t, explore.RulesHashV2Control(), 4, anchorA), explore.Store{}, 1, 8)
	if count(ctl, explore.KindAdjust) != 0 {
		t.Fatal("v2-control adjusted")
	}
}

// renumber removes event i and shifts every later seq and every reference to it.
func renumber(tr explore.Trajectory, i int) explore.Trajectory {
	gone := tr.Events[i].Seq
	out := tr
	out.Events = nil
	shift := func(v int) int {
		if v > gone {
			return v - 1
		}
		return v
	}
	for k, e := range tr.Events {
		if k == i {
			continue
		}
		e.Seq, e.Ref = shift(e.Seq), shift(e.Ref)
		if e.Path != nil {
			e.Path = slices.Clone(e.Path)
			for j := range e.Path {
				e.Path[j] = shift(e.Path[j])
			}
		}
		out.Events = append(out.Events, e)
	}
	out.Anchors = slices.Clone(tr.Anchors)
	for k := range out.Anchors {
		out.Anchors[k].Seq = shift(out.Anchors[k].Seq)
	}
	return out
}

// F8: Replay rejects an altered ajust, a missing ajust, a weight retouched by
// hand and a restaura to a cycle that does not exist.
func TestV2Tampering(t *testing.T) {
	tr, store := v2run(t)
	adj := slices.IndexFunc(tr.Events, func(e explore.Event) bool { return e.Kind == explore.KindAdjust })
	edit := func(f func(*explore.Trajectory)) explore.Trajectory {
		c := tr
		c.Events = slices.Clone(tr.Events)
		f(&c)
		return c
	}
	cases := map[string]explore.Trajectory{
		"ajust value":            edit(func(c *explore.Trajectory) { c.Events[adj].Value++ }),
		"ajust delta":            edit(func(c *explore.Trajectory) { c.Events[adj].Delta = -c.Events[adj].Delta }),
		"ajust signal":           edit(func(c *explore.Trajectory) { c.Events[adj].Signal = explore.SignalRepeated }),
		"ajust ref":              edit(func(c *explore.Trajectory) { c.Events[adj].Ref-- }),
		"ajust axis":             edit(func(c *explore.Trajectory) { c.Events[adj].Axis = explore.AxisTenacity }),
		"ajust missing (middle)": renumber(tr, adj),
		"ajust missing (end)": edit(func(c *explore.Trajectory) {
			last := len(c.Events) - 1
			for c.Events[last].Kind != explore.KindAdjust {
				last--
			}
			c.Events = c.Events[:last] // the journal ends where that ajust was owed
		}),
		"ajust added": edit(func(c *explore.Trajectory) {
			e := c.Events[adj]
			e.Seq, e.Value = len(c.Events)+1, e.Value+e.Delta
			e.Cycle, e.Day = c.Events[len(c.Events)-1].Cycle, c.Events[len(c.Events)-1].Day
			c.Events = append(c.Events, e)
		}),
		"restaura to a cycle that does not exist": edit(func(c *explore.Trajectory) {
			c.Events = append(c.Events, explore.Event{Seq: len(c.Events) + 1, Day: 99, Kind: explore.KindRestore, Ref: 9})
		}),
		"restaura with a negative cycle": edit(func(c *explore.Trajectory) {
			c.Events = append(c.Events, explore.Event{Seq: len(c.Events) + 1, Day: 99, Kind: explore.KindRestore, Ref: -1})
		}),
		"experience fields on a pas": edit(func(c *explore.Trajectory) { c.Events[0].Signal = explore.SignalRest }),
	}
	// A weight retouched by hand: the first pas after an obertura ajust gets the
	// DNA weights back, with a consistent total.
	for i := adj; i < len(tr.Events); i++ {
		if e := tr.Events[i]; e.Kind == explore.KindStep {
			cases["weight retouched by hand"] = edit(func(c *explore.Trajectory) {
				sc := *c.Events[i].Score
				sc.WNov, sc.WRel = explore.Derive(c.DNA).WNov, explore.Derive(c.DNA).WRel
				sc.Total = sc.Sum()
				c.Events[i].Score = &sc
			})
			break
		}
	}
	if _, ok := cases["weight retouched by hand"]; !ok || tr.Events[adj].Axis != explore.AxisOpenness {
		t.Fatal("the run has no pas after an obertura ajust")
	}
	for name, c := range cases {
		if _, err := explore.Replay(c, store); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := explore.Replay(tr, store); err != nil {
		t.Fatal(err)
	}
}

// F7: restaura goes back to the tendencies of a closed cycle (or to zero),
// rewrites nothing, and the next cycle uses the expected weights.
func TestRestore(t *testing.T) {
	tr, store := v2run(t)
	s, err := explore.Replay(tr, store)
	if err != nil {
		t.Fatal(err)
	}
	if s.Openness == 0 && s.Tenacity == 0 {
		t.Fatal("nothing to restore")
	}
	day := tr.Events[len(tr.Events)-1].Day
	hist := s.History()
	for _, n := range []int{0, 3, s.LastCycle} {
		e, err := explore.Restore(s, day, n)
		if err != nil {
			t.Fatal(err)
		}
		c := tr
		c.Events = append(slices.Clone(tr.Events), e)
		r, err := explore.Replay(c, store)
		if err != nil {
			t.Fatalf("restaura %d rejected: %v", n, err)
		}
		if got := [2]int{r.Openness, r.Tenacity}; got != hist[n] {
			t.Fatalf("restaura %d: %v, expected %v", n, got, hist[n])
		}
		next, _ := drive(t, c, store, day+1, 1)
		p := explore.Effective(tr.DNA, explore.RulesV2(), hist[n][0], hist[n][1])
		for _, e := range next.Events[len(c.Events):] {
			if e.Kind == explore.KindStep && (e.Score.WNov != p.WNov || e.Score.WRel != p.WRel) {
				t.Fatalf("after restaura %d the weights are %d/%d, expected %d/%d", n, e.Score.WNov, e.Score.WRel, p.WNov, p.WRel)
			}
		}
		if n == 0 && (p != explore.Derive(tr.DNA)) {
			t.Fatal("restaura 0 does not give the DNA weights")
		}
	}
	// restaura is refused without experience.
	ctl, cs := drive(t, startWith(t, explore.RulesHashV2Control(), 4, anchorA), explore.Store{}, 1, 2)
	st, _ := explore.Replay(ctl, cs)
	if _, err := explore.Restore(st, 9, 0); err == nil {
		t.Fatal("restaura accepted on v2-control")
	}
	// Not inside a cycle.
	open, _ := explore.Begin(s, day+1, s.LastCycle+1, budget)
	if _, err := explore.Restore(open, day+1, 0); err == nil {
		t.Fatal("restaura accepted inside a cycle")
	}
}

// F9: a cycle closed by font_fallida or by pressupost writes no ajust.
func TestNeutralCycles(t *testing.T) {
	tr, store := v2run(t)
	before, _ := explore.Replay(tr, store)
	for _, mode := range []string{"failure", "budget"} {
		b := budget
		if mode == "budget" {
			b = 1 // below CallMax: the cycle cannot afford a call
		}
		s, err := explore.Begin(before, 100, before.LastCycle+1, b)
		if err != nil {
			t.Fatal(err)
		}
		var d explore.Decision
		if mode == "failure" {
			s, d = explore.Failure(s, anchorA, "fallada sintètica")
		} else {
			s, d = explore.OutOfBudget(s)
		}
		if d.Err != nil {
			t.Fatal(d.Err)
		}
		if len(d.Events) != 1 {
			t.Fatalf("%s: %d events, expected only the closing one", mode, len(d.Events))
		}
		if s.Openness != before.Openness || s.Tenacity != before.Tenacity {
			t.Fatalf("%s moved a tendency", mode)
		}
	}
}

// F10: the journal parser with the new kinds.
func FuzzReplay(f *testing.F) {
	tr, store := v2run(f)
	s, _ := explore.Replay(tr, store)
	day := tr.Events[len(tr.Events)-1].Day
	e, _ := explore.Restore(s, day, 0)
	tr.Events = append(tr.Events, e)
	raw, _ := explore.Encode(tr)
	f.Add(raw)
	ctl, _ := drive(f, startWith(f, explore.RulesHashV2Control(), 4, anchorA), explore.Store{}, 1, 2)
	c, _ := explore.Encode(ctl)
	f.Add(c)
	f.Add([]byte(`{"Version":1,"Events":[{"Kind":"ajust"}]}`))
	r := explore.RulesV2()
	f.Fuzz(func(t *testing.T, b []byte) {
		for _, st := range []explore.Store{store, nil} {
			got, s, err := explore.Parse(b, st)
			if err != nil {
				continue
			}
			again, err := explore.Encode(got)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := explore.Parse(again, st); err != nil {
				t.Fatalf("accepted journal does not round-trip: %v", err)
			}
			if s.Experienced() {
				if c, _ := explore.Bounds(s.DNA, r.Experiencia); s.Openness < -c || s.Openness > c || s.Tenacity < 0 || s.Tenacity > c {
					t.Fatalf("tendency out of its cap %d: %d %d", c, s.Openness, s.Tenacity)
				}
			} else if s.Openness != 0 || s.Tenacity != 0 {
				t.Fatal("tendencies without experience")
			}
		}
	})
}

// checkChains is E3/F4: every weight that differs from the DNA has a chain of
// ajust whose deltas add up to the tendency in force, each pointing to an event
// of its own cycle of the kind its signal names.
func checkChains(t testing.TB, tr explore.Trajectory) (retouched int) {
	t.Helper()
	dna := explore.Derive(tr.DNA)
	r := explore.RulesV2()
	bySeq := map[int]explore.Event{}
	for _, e := range tr.Events {
		bySeq[e.Seq] = e
	}
	kinds := map[string][]string{
		explore.SignalDrought: {explore.KindNothing}, explore.SignalRepeated: {explore.KindFinding}, explore.SignalFar: {explore.KindFinding},
		explore.SignalDeadEnd: {explore.KindBack}, explore.SignalRest: {explore.KindFinding, explore.KindNothing},
	}
	chains := explore.Chains(tr)
	for _, e := range tr.Events {
		if e.Kind != explore.KindStep && e.Kind != explore.KindFinding {
			continue
		}
		c := chains[e.Seq]
		var tend [2]int
		for a := range 2 {
			for _, adj := range c[a] {
				tend[a] += adj.Delta
				ref, ok := bySeq[adj.Ref]
				if !ok || ref.Cycle != adj.Cycle || !slices.Contains(kinds[adj.Signal], ref.Kind) {
					t.Fatalf("#%d: ajust #%d points to #%d (%s), not to its signal %s", e.Seq, adj.Seq, adj.Ref, ref.Kind, adj.Signal)
				}
			}
		}
		p := explore.Effective(tr.DNA, r, tend[0], tend[1])
		if e.Score.WNov != p.WNov || e.Score.WRel != p.WRel {
			t.Fatalf("#%d: weights %d/%d, the chain gives %d/%d", e.Seq, e.Score.WNov, e.Score.WRel, p.WNov, p.WRel)
		}
		if e.Score.WNov != dna.WNov || e.Score.WRel != dna.WRel {
			retouched++
			if len(c[0]) == 0 {
				t.Fatalf("#%d: weight retouched without a chain", e.Seq)
			}
		}
	}
	return retouched
}

func TestChains(t *testing.T) {
	tr, store := v2run(t)
	if n := checkChains(t, tr); n == 0 {
		t.Fatal("no retouched weight to explain")
	}
	// After a restaura the chain is the one of the restored cycle.
	s, _ := explore.Replay(tr, store)
	day := tr.Events[len(tr.Events)-1].Day
	for _, n := range []int{0, 4} {
		e, err := explore.Restore(s, day, n)
		if err != nil {
			t.Fatal(err)
		}
		c := tr
		c.Events = append(slices.Clone(tr.Events), e)
		c, _ = drive(t, c, store, day+1, 2)
		checkChains(t, c)
	}
}

// G4 (CTO29): a v2-control journal, then activa_experiencia, then v2 cycles,
// replays and round-trips byte for byte; the experience starts at 0 at the
// activation. It is rejected backwards, twice, inside a cycle and towards
// other rules. Synthetic fixture.
func TestActivateExperience(t *testing.T) {
	tr, store := drive(t, startWith(t, explore.RulesHashV2Control(), 4, anchorA), explore.Store{}, 1, 4)
	s, err := explore.Replay(tr, store)
	if err != nil || s.Experienced() || !s.Activable() {
		t.Fatalf("v2-control before activation: %v", err)
	}
	last := tr.Events[len(tr.Events)-1]
	act, err := explore.Activate(s, last.Day)
	if err != nil || act.Kind != explore.KindActivate || act.Rules != explore.RulesHashV2() || act.Cycle != 0 {
		t.Fatalf("activate: %+v %v", act, err)
	}
	before := len(tr.Events)
	tr.Events = append(tr.Events, act)
	tr, store = drive(t, tr, store, last.Day+1, 8)
	if count(tr, explore.KindAdjust) == 0 {
		t.Fatal("no ajust after the activation: the test does not exercise the experience")
	}
	for _, e := range tr.Events[:before] {
		if e.Kind == explore.KindAdjust {
			t.Fatal("ajust before the activation")
		}
	}
	s, err = explore.Replay(tr, store)
	if err != nil || !s.Experienced() || s.Activable() {
		t.Fatalf("after activation: %v", err)
	}
	raw, _ := explore.Encode(tr)
	back, _, err := explore.Parse(raw, store)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := explore.Encode(back)
	if !bytes.Equal(raw, again) || tr.Engine.RulesHash != explore.RulesHashV2Control() {
		t.Fatal("the activated journal does not round-trip, or its header changed")
	}
	// The cycles before the activation have no experience to restore.
	if _, ok := s.History()[1]; ok {
		t.Fatal("history before the activation")
	}
	if _, err := explore.Restore(s, 99, 1); err == nil {
		t.Fatal("restaura to a cycle before the activation accepted")
	}
	// Rejections.
	n := len(tr.Events)
	end := tr.Events[n-1]
	bad := map[string]explore.Trajectory{}
	twice := tr
	twice.Events = append(slices.Clone(tr.Events), explore.Event{Seq: n + 1, Day: end.Day, Kind: explore.KindActivate, Rules: explore.RulesHashV2()})
	bad["twice"] = twice
	v2tr, v2store := drive(t, startWith(t, explore.RulesHashV2(), 4, anchorA), explore.Store{}, 1, 2)
	m := len(v2tr.Events)
	for name, rules := range map[string]string{"from v2": explore.RulesHashV2(), "back to v2-control": explore.RulesHashV2Control()} {
		x := v2tr
		x.Events = append(slices.Clone(v2tr.Events), explore.Event{Seq: m + 1, Day: v2tr.Events[m-1].Day, Kind: explore.KindActivate, Rules: rules})
		if _, err := explore.Replay(x, v2store); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	ctl, ctlStore := drive(t, startWith(t, explore.RulesHashV2Control(), 4, anchorA), explore.Store{}, 1, 2)
	k := len(ctl.Events)
	day := ctl.Events[k-1].Day
	for name, e := range map[string]explore.Event{
		"towards v1":         {Seq: k + 1, Day: day, Kind: explore.KindActivate, Rules: explore.RulesHash()},
		"towards v2-control": {Seq: k + 1, Day: day, Kind: explore.KindActivate, Rules: explore.RulesHashV2Control()},
		"without rules":      {Seq: k + 1, Day: day, Kind: explore.KindActivate},
		"inside a cycle":     {Seq: k + 1, Day: day, Cycle: ctl.Events[k-1].Cycle, Kind: explore.KindActivate, Rules: explore.RulesHashV2()},
		"rules on a pausa":   {Seq: k + 1, Day: day, Kind: explore.KindPause, Rules: explore.RulesHashV2()},
	} {
		x := ctl
		x.Events = append(slices.Clone(ctl.Events), e)
		bad[name] = x
	}
	// In the middle of a cycle: insert it between the first two events of cycle 2.
	mid := ctl
	i := slices.IndexFunc(ctl.Events, func(e explore.Event) bool { return e.Cycle == 2 })
	mid.Events = slices.Clone(ctl.Events[:i+1])
	mid.Events = append(mid.Events, explore.Event{Seq: i + 2, Day: ctl.Events[i].Day, Kind: explore.KindActivate, Rules: explore.RulesHashV2()})
	bad["in the middle of a cycle"] = mid
	for name, x := range bad {
		st := ctlStore
		if name == "twice" {
			st = store
		}
		if _, err := explore.Replay(x, st); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	v1tr, v1store := drive(t, start(t, 1, anchorA), explore.Store{}, 1, 1)
	j := len(v1tr.Events)
	v1tr.Events = append(v1tr.Events, explore.Event{Seq: j + 1, Day: v1tr.Events[j-1].Day, Kind: explore.KindActivate, Rules: explore.RulesHashV2()})
	if _, err := explore.Replay(v1tr, v1store); err == nil {
		t.Error("activation of a v1 journal accepted")
	}
}
