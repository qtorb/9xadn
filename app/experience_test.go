package app_test

// Experience use cases (rules v2, encàrrec 03): a Xen created with v2 writes
// ajust, Verificar re-runs them without a source, and RestaurarExperiencia
// appends a restaura that Verificar accepts (F7). Synthetic graph.

import (
	"errors"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/adapter/journal/memory"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

func newXenWith(t testing.TB, hash, anchor string) *memory.Journal {
	t.Helper()
	j := memory.New()
	if _, err := app.CrearXenAmb(j, fixed.Clock(1), life(), hash); err != nil {
		t.Fatal(err)
	}
	if err := app.Ancorar(j, xen, anchor, "curiositat sintètica"); err != nil {
		t.Fatal(err)
	}
	return j
}

func TestExperienceUseCases(t *testing.T) {
	if _, err := app.CrearXenAmb(memory.New(), fixed.Clock(1), life(), "00"); !errors.Is(err, app.ErrUnknownRules) {
		t.Fatalf("unknown rules: %v", err)
	}
	j := newXenWith(t, explore.RulesHashV2(), "Q901001")
	g := &fixture.Graph{D: load(t)}
	adjusts := 0
	for day := 1; day <= 6; day++ {
		for _, e := range cycleOn(t, j, g, day, 60).Events {
			if e.Kind == explore.KindAdjust {
				adjusts++
			}
		}
	}
	if adjusts == 0 {
		t.Fatal("no ajust in 6 synthetic cycles")
	}
	if err := app.RestaurarExperiencia(j, fixed.Clock(7), xen, 99); !errors.Is(err, app.ErrNoCycle) {
		t.Fatalf("restaura to a missing cycle: %v", err)
	}
	if err := app.RestaurarExperiencia(j, fixed.Clock(7), xen, 2); err != nil {
		t.Fatal(err)
	}
	cycleOn(t, j, g, 8, 60)
	if err := app.RestaurarExperiencia(j, fixed.Clock(9), xen, 0); err != nil {
		t.Fatal(err)
	}
	tr, store, _, err := j.Load(xen)
	if err != nil {
		t.Fatal(err)
	}
	s, err := explore.Replay(tr, store)
	if err != nil {
		t.Fatal(err)
	}
	if s.Openness != 0 || s.Tenacity != 0 {
		t.Fatalf("after restaura 0: %d %d", s.Openness, s.Tenacity)
	}
	rep, err := app.Verificar(j, xen)
	if err != nil {
		t.Fatalf("verify with ajust and restaura: %v", err)
	}
	t.Logf("synthetic: %d ajust, %d cycles and %d events verified without a source", adjusts, rep.Cycles, rep.Events)

	// Without experience there is nothing to restore.
	v1 := newXen(t, "Q901001")
	cycleOn(t, v1, g, 1, 60)
	if err := app.RestaurarExperiencia(v1, fixed.Clock(2), xen, 0); !errors.Is(err, app.ErrNoExperience) {
		t.Fatalf("restaura on v1: %v", err)
	}
	ctl := newXenWith(t, explore.RulesHashV2Control(), "Q901001")
	cycleOn(t, ctl, g, 1, 60)
	if err := app.RestaurarExperiencia(ctl, fixed.Clock(2), xen, 0); !errors.Is(err, app.ErrNoExperience) {
		t.Fatalf("restaura on v2-control: %v", err)
	}
}

// F8 through Verificar: a stored ajust changed by hand is caught.
func TestVerifyAdjustTampered(t *testing.T) {
	j := newXenWith(t, explore.RulesHashV2(), "Q901001")
	g := &fixture.Graph{D: load(t)}
	for day := 1; day <= 5; day++ {
		cycleOn(t, j, g, day, 60)
	}
	tr, store, _, err := j.Load(xen)
	if err != nil {
		t.Fatal(err)
	}
	for i, e := range tr.Events {
		if e.Kind != explore.KindAdjust {
			continue
		}
		bad := tr
		bad.Events = append([]explore.Event{}, tr.Events...)
		bad.Events[i].Ref--
		m := memory.New()
		head := bad
		head.Events = []explore.Event{}
		v, _ := m.Create(head)
		if _, err := m.Append(xen, v, nil, bad.Events, sorted(store)); err == nil {
			t.Fatal("a tampered ajust was stored")
		}
		return
	}
	t.Fatal("no ajust")
}

func sorted(store explore.Store) []explore.Observation {
	out := []explore.Observation{}
	for _, o := range store {
		out = append(out, o)
	}
	return out
}

// F6 (encàrrec 03): A9 with rules v2, informative as A9 (Albert's decision,
// PR 31). Fixed anchor, Seed 1–30, the DNAs of 02 §3.6, 3 cycles; synthetic.
func TestPredispositionV2(t *testing.T) {
	r := explore.RulesV2()
	dist := distances(load(t), anchorA)
	mean := func(seed uint64, d []int) float64 {
		tr, err := explore.CreateWith(xen, seed, d, explore.RulesHashV2())
		if err != nil {
			t.Fatal(err)
		}
		tr.Anchors = []explore.Anchor{{Seq: 1, Text: "curiositat sintètica", QID: anchorA, By: "curator"}}
		tr, _ = run(t, tr, nil, 1, 3)
		sum, n := 0, 0
		for _, e := range tr.Events {
			if e.Kind == explore.KindStep {
				sum += dist[e.To]
				n++
			}
		}
		if n == 0 {
			t.Fatal("no steps")
		}
		return float64(sum) / float64(n)
	}
	wins := 0
	for seed := uint64(1); seed <= 30; seed++ {
		if mean(seed, dna(r.Drift)) > mean(seed, dna(r.Deepen)) {
			wins++
		}
	}
	t.Logf("synthetic, rules v2: Desviar-se farther than Aprofundir in %d/30 seeds", wins)
}
