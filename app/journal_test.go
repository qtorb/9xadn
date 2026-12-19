package app_test

// Use cases over the Journal port with adapter/journal/memory, the fixed clock
// and adapter/fixture over the SYNTHETIC graph. Storage on disk waits for CTO4:
// the criteria that need files or processes are blocked, not tested here.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/adapter/journal/memory"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

const lifeName = "Nom sintètic que no s'ha de desar"

// life is a synthetic Life v1 with the balanced DNA.
func life() []byte {
	return []byte(fmt.Sprintf(`{"Version":1,"ID":%q,"Name":%q,"Born":1,"DNA":[50,50,50,50,50,50,50,50,50],"Interests":[50,50,50],"Events":[]}`, xen, lifeName))
}

// newXen creates the synthetic Xen with one anchor in a fresh memory journal.
func newXen(t testing.TB, anchor string) *memory.Journal {
	t.Helper()
	j := memory.New()
	id, err := app.CrearXen(j, fixed.Clock(1), life())
	if err != nil || id != xen {
		t.Fatalf("CrearXen: %q %v", id, err)
	}
	if err := app.Ancorar(j, xen, anchor, "curiositat sintètica"); err != nil {
		t.Fatal(err)
	}
	return j
}

func cycleOn(t testing.TB, j explore.Journal, g explore.Graph, day, b int) app.Result {
	t.Helper()
	res, err := app.ExecutarCicle(ctx, j, g, fixed.Clock(day), xen, b)
	if err != nil {
		t.Fatalf("day %d: %v", day, err)
	}
	return res
}

func raw(t testing.TB, j *memory.Journal) []byte {
	t.Helper()
	tr, obs := j.Raw(xen)
	return append(tr, encode(t, obs)...)
}

// C2, memory part: each cycle reloads the journal (as a new process would) and
// gives the same journal and observations as the in-memory continuous run.
func TestPersistence(t *testing.T) {
	j := newXen(t, anchorA)
	for day := 1; day <= 3; day++ {
		cycleOn(t, j, &fixture.Graph{D: load(t)}, day, budget)
	}
	got, gotObs, _, err := j.Load(xen)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := explore.New(xen, explore.DefaultSeed(xen), dna(explore.RulesV1().Balanced), explore.Anchor{Text: "curiositat sintètica", QID: anchorA, By: "person"})
	if err != nil {
		t.Fatal(err)
	}
	want, wantObs := run(t, tr, nil, 1, 3)
	if !bytes.Equal(encode(t, got), encode(t, want)) || !bytes.Equal(encode(t, gotObs), encode(t, wantObs)) {
		t.Fatal("journal through the port differs from the continuous run")
	}
	stored, _ := j.Raw(xen)
	if bytes.Contains(stored, []byte(lifeName)) {
		t.Fatal("the Life name was stored")
	}
	t.Logf("synthetic: 3 cycles, %d events, %d observations", len(got.Events), len(gotObs))
}

// cutter cancels the context during its k-th call. With pass it still answers
// from the fixture, as a source that ignores the context would.
type cutter struct {
	g      explore.Graph
	at     int
	calls  int
	pass   bool
	cancel context.CancelFunc
}

func (c *cutter) Observe(cx context.Context, read []string, expand string) ([]explore.Observation, int, error) {
	c.calls++
	if c.calls == c.at {
		c.cancel()
		if c.pass {
			return c.g.Observe(context.Background(), read, expand)
		}
	}
	return c.g.Observe(cx, read, expand)
}

// C3
func TestInterrupt(t *testing.T) {
	// The cycle interrupted is the first one after cycle 1 that makes at least
	// two calls: which one it is depends on the rules, the criterion does not.
	ref := newXen(t, anchorA)
	cycleOn(t, ref, &fixture.Graph{D: load(t)}, 1, budget)
	day, counter := 2, &fixture.Graph{D: load(t)}
	want := app.Result{}
	for ; day <= 8; day++ {
		counter = &fixture.Graph{D: load(t)}
		want = cycleOn(t, ref, counter, day, budget)
		if counter.Calls >= 2 {
			break
		}
	}
	wantRaw := raw(t, ref)
	if counter.Calls < 2 {
		t.Fatal("no cycle long enough to interrupt")
	}
	cuts := 0
	for k := 0; k <= counter.Calls; k++ {
		for _, pass := range []bool{false, true} {
			j := newXen(t, anchorA)
			for d := 1; d < day; d++ {
				cycleOn(t, j, &fixture.Graph{D: load(t)}, d, budget)
			}
			before := raw(t, j)
			cx, cancel := context.WithCancel(ctx)
			if k == 0 {
				cancel() // cancelled before the first call
			}
			_, err := app.ExecutarCicle(cx, j, &cutter{g: &fixture.Graph{D: load(t)}, at: k, pass: pass, cancel: cancel}, fixed.Clock(day), xen, budget)
			cancel()
			if !errors.Is(err, app.ErrInterrupted) {
				t.Fatalf("cut at call %d (pass %v): %v", k, pass, err)
			}
			if !bytes.Equal(raw(t, j), before) {
				t.Fatalf("cut at call %d wrote to the journal", k)
			}
			again := cycleOn(t, j, &fixture.Graph{D: load(t)}, day, budget)
			if !bytes.Equal(encode(t, again.Events), encode(t, want.Events)) || !bytes.Equal(raw(t, j), wantRaw) {
				t.Fatalf("cut at call %d: re-run differs from the continuous run", k)
			}
			for _, e := range again.Events {
				if e.Kind == explore.KindFailure {
					t.Fatalf("cut at call %d left a font_fallida", k)
				}
			}
			cuts++
		}
	}
	t.Logf("synthetic: %d interrupted runs (before the first call and at each of %d calls, with a source that stops and one that still answers), journal unchanged in all", cuts, counter.Calls)
}

// C4
func TestNoDuplicates(t *testing.T) {
	j := newXen(t, anchorA)
	first := cycleOn(t, j, &fixture.Graph{D: load(t)}, 1, budget)
	before := raw(t, j)
	again := cycleOn(t, j, &fixture.Graph{D: load(t)}, 1, budget)
	if !again.Skipped || again.Cycle != first.Cycle || !bytes.Equal(raw(t, j), before) {
		t.Fatalf("second cycle on the same day: %+v", again)
	}
	// Two writers at once on day 2: one writes, the other finds the lock taken
	// (or, if it started after the write, skips). The journal holds one cycle 2.
	var wg sync.WaitGroup
	errs := make([]error, 2)
	res := make([]app.Result, 2)
	for i := range 2 {
		wg.Go(func() {
			res[i], errs[i] = app.ExecutarCicle(ctx, j, &fixture.Graph{D: load(t)}, fixed.Clock(2), xen, budget)
		})
	}
	wg.Wait()
	wrote := 0
	for i := range 2 {
		switch {
		case errs[i] == nil && !res[i].Skipped:
			wrote++
		case errs[i] == nil && res[i].Skipped, errors.Is(errs[i], explore.ErrBusy):
		default:
			t.Fatalf("writer %d: %v", i, errs[i])
		}
	}
	tr, _, _, err := j.Load(xen)
	if err != nil || wrote != 1 || tr.Events[len(tr.Events)-1].Cycle != 2 {
		t.Fatalf("wrote %d times (%v)", wrote, err)
	}
	if _, err := app.Verificar(j, xen); err != nil {
		t.Fatal(err)
	}
}

// C6
func TestPause(t *testing.T) {
	j := newXen(t, anchorA)
	cycleOn(t, j, &fixture.Graph{D: load(t)}, 1, budget)
	if err := app.Reprendre(j, fixed.Clock(2), xen); !errors.Is(err, app.ErrNotPaused) {
		t.Fatalf("represa without pausa: %v", err)
	}
	if err := app.Pausar(j, fixed.Clock(2), xen); err != nil {
		t.Fatal(err)
	}
	if err := app.Pausar(j, fixed.Clock(2), xen); !errors.Is(err, app.ErrPaused) {
		t.Fatalf("second pausa: %v", err)
	}
	before := raw(t, j)
	for day := 2; day <= 4; day++ {
		if _, err := app.ExecutarCicle(ctx, j, &fixture.Graph{D: load(t)}, fixed.Clock(day), xen, budget); !errors.Is(err, app.ErrPaused) {
			t.Fatalf("cycle ran while paused: %v", err)
		}
	}
	if !bytes.Equal(raw(t, j), before) {
		t.Fatal("a paused cycle wrote to the journal")
	}
	if err := app.Reprendre(j, fixed.Clock(5), xen); err != nil {
		t.Fatal(err)
	}
	res := cycleOn(t, j, &fixture.Graph{D: load(t)}, 5, budget)
	if res.Cycle != 2 {
		t.Fatalf("cycle after represa: %+v", res)
	}
	tr, _, _, _ := j.Load(xen)
	kinds := map[string]int{}
	for _, e := range tr.Events {
		kinds[e.Kind]++
	}
	if kinds[explore.KindPause] != 1 || kinds[explore.KindResume] != 1 {
		t.Fatalf("pausa/represa not in the journal: %v", kinds)
	}
	if _, err := app.Verificar(j, xen); err != nil {
		t.Fatalf("verify rejects pausa/represa: %v", err)
	}
}

// varied builds a journal with every kind of cycle ending: troballa or silence,
// a font_fallida, a pressupost, pausa and represa, and a second anchor.
func varied(t testing.TB) *memory.Journal {
	t.Helper()
	j := newXen(t, anchorA)
	cycleOn(t, j, &fixture.Graph{D: load(t)}, 1, budget)
	cycleOn(t, j, &fixture.Graph{D: load(t), FailOnCall: 1}, 2, budget) // CTO21: cycle 2 now makes a single call
	cycleOn(t, j, &fixture.Graph{D: load(t)}, 3, 1)                     // CTO18: from the anchor, already known, budget 3 no longer runs out
	if err := app.Pausar(j, fixed.Clock(4), xen); err != nil {
		t.Fatal(err)
	}
	if err := app.Reprendre(j, fixed.Clock(5), xen); err != nil {
		t.Fatal(err)
	}
	if err := app.Ancorar(j, xen, anchorZ, "segona curiositat sintètica"); err != nil {
		t.Fatal(err)
	}
	if err := app.Ancorar(j, xen, anchorA, "una altra"); !errors.Is(err, app.ErrAnchorWaiting) {
		t.Fatalf("two anchors waiting: %v", err)
	}
	cycleOn(t, j, &fixture.Graph{D: load(t)}, 5, budget)
	cycleOn(t, j, &fixture.Graph{D: load(t)}, 6, budget)
	tr, _, _, _ := j.Load(xen)
	seen := map[string]bool{}
	for _, e := range tr.Events {
		seen[e.Kind+"/"+e.Reason] = true
	}
	if !seen[explore.KindFailure+"/"] || !seen[explore.KindNothing+"/"+explore.ReasonBudget] || len(tr.Anchors) != 2 {
		t.Fatalf("journal lacks a failure, a pressupost or the second anchor: %v", seen)
	}
	return j
}

// C7
func TestVerify(t *testing.T) {
	j := varied(t)
	rep, err := app.Verificar(j, xen)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("synthetic: verified %d cycles, %d events, %d observations without a source", rep.Cycles, rep.Events, rep.Observations)
	tr, obs := j.Raw(xen)
	parsed, _, _, _ := j.Load(xen)

	damage := func(name string, mutate func(tr []byte, obs map[string][]byte) ([]byte, map[string][]byte)) {
		t.Helper()
		d := memory.New()
		tr2, obs2 := mutate(append([]byte(nil), tr...), clone(obs))
		d.SetRaw(xen, tr2, obs2)
		if _, err := app.Verificar(d, xen); err == nil {
			t.Errorf("%s: verify passed", name)
		}
	}
	h := parsed.Events[0].Obs[0]
	damage("one byte of an observation", func(tr []byte, obs map[string][]byte) ([]byte, map[string][]byte) {
		b := obs[h]
		i := bytes.Index(b, []byte(`"Rev":"`)) + len(`"Rev":"`)
		b[i]++
		return tr, obs
	})
	damage("missing observation", func(tr []byte, obs map[string][]byte) ([]byte, map[string][]byte) {
		delete(obs, h)
		return tr, obs
	})
	// Events altered so that Replay still accepts them: only re-running finds it.
	edit := func(name string, change func(tr *explore.Trajectory) bool) {
		t.Helper()
		x, _, _, _ := j.Load(xen)
		if !change(&x) {
			t.Fatalf("%s: nothing to change", name)
		}
		b, _ := explore.Encode(x)
		if _, err := explore.Replay(x, mustStore(t, j)); err != nil {
			t.Fatalf("%s: the edit is not replay-valid, so it would not test verify: %v", name, err)
		}
		damage(name, func(_ []byte, obs map[string][]byte) ([]byte, map[string][]byte) { return b, obs })
	}
	edit("candidates of a pas", func(x *explore.Trajectory) bool {
		for i, e := range x.Events {
			if e.Kind == explore.KindStep {
				x.Events[i].Cands++
				return true
			}
		}
		return false
	})
	// A budget changed on the pressupost cycle no longer matches the recorded
	// requests: Replay itself rejects it when the journal is loaded.
	damage("budget of the pressupost cycle", func(_ []byte, obs map[string][]byte) ([]byte, map[string][]byte) {
		x, _, _, _ := j.Load(xen)
		for i, e := range x.Events {
			if e.Budget == 1 {
				x.Events[i].Budget = 2
			}
		}
		b, _ := explore.Encode(x)
		return b, obs
	})
	edit("ties of a pas", func(x *explore.Trajectory) bool {
		for i, e := range x.Events {
			if e.Kind == explore.KindStep && e.Ties < e.Cands {
				x.Events[i].Ties++
				return true
			}
		}
		return false
	})
	// Limit, stated rather than hidden: observations, declared costs and
	// failure messages are recorded facts. Verify re-runs the decisions on
	// them; it cannot prove the facts. A changed failure message replays the
	// same way and passes.
	x, _, _, _ := j.Load(xen)
	for i, e := range x.Events {
		if e.Kind == explore.KindFailure {
			x.Events[i].Err = "un altre missatge"
		}
	}
	b, _ := explore.Encode(x)
	d := memory.New()
	d.SetRaw(xen, b, obs)
	if _, err := app.Verificar(d, xen); err != nil {
		t.Fatalf("a changed failure message was expected to pass (recorded fact): %v", err)
	}
}

func clone(m map[string][]byte) map[string][]byte {
	out := map[string][]byte{}
	for k, v := range m {
		out[k] = append([]byte(nil), v...)
	}
	return out
}

func mustStore(t testing.TB, j explore.Journal) explore.Store {
	t.Helper()
	_, s, _, err := j.Load(xen)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// C8, memory part: damaged bytes give a clear error, no panic, and no write.
func TestHostileBytes(t *testing.T) {
	j := varied(t)
	tr, obs := j.Raw(xen)
	h := ""
	for k := range obs {
		h = k
		break
	}
	cases := map[string]func() ([]byte, map[string][]byte){
		"truncated journal": func() ([]byte, map[string][]byte) { return tr[:len(tr)/2], obs },
		"corrupt JSON":      func() ([]byte, map[string][]byte) { return append([]byte("{x"), tr...), obs },
		"empty journal":     func() ([]byte, map[string][]byte) { return nil, obs },
		"trailing data":     func() ([]byte, map[string][]byte) { return append(append([]byte(nil), tr...), ' ', '{', '}'), obs },
		"not canonical":     func() ([]byte, map[string][]byte) { return append([]byte(" "), tr...), obs },
		"hash mismatch": func() ([]byte, map[string][]byte) {
			o := clone(obs)
			for k := range o {
				if k != h {
					o[h] = o[k]
					break
				}
			}
			return tr, o
		},
		"corrupt observation": func() ([]byte, map[string][]byte) {
			o := clone(obs)
			o[h] = []byte("{")
			return tr, o
		},
	}
	for name, mk := range cases {
		d := memory.New()
		b, o := mk()
		d.SetRaw(xen, b, o)
		before := raw(t, d)
		if _, _, _, err := d.Load(xen); err == nil {
			t.Errorf("%s: loaded", name)
		}
		if _, err := app.ExecutarCicle(ctx, d, &fixture.Graph{D: load(t)}, fixed.Clock(9), xen, budget); err == nil {
			t.Errorf("%s: a cycle ran", name)
		}
		if err := app.Pausar(d, fixed.Clock(9), xen); err == nil {
			t.Errorf("%s: pausa written", name)
		}
		if !bytes.Equal(raw(t, d), before) {
			t.Errorf("%s: the damaged store was overwritten", name)
		}
	}
}

func TestUseCaseErrors(t *testing.T) {
	j := memory.New()
	if _, err := app.CrearXen(j, fixed.Clock(1), []byte(`{"Version":1}`)); !errors.Is(err, app.ErrInvalidLife) {
		t.Fatalf("invalid life: %v", err)
	}
	if _, err := app.CrearXen(j, fixed.Clock(1), life()); err != nil {
		t.Fatal(err)
	}
	if _, err := app.CrearXen(j, fixed.Clock(1), life()); !errors.Is(err, explore.ErrExists) {
		t.Fatalf("second CrearXen: %v", err)
	}
	if _, err := app.ExecutarCicle(ctx, j, &fixture.Graph{D: load(t)}, fixed.Clock(1), xen, budget); !errors.Is(err, app.ErrNoAnchor) {
		t.Fatalf("cycle without anchor: %v", err)
	}
	if err := app.Ancorar(j, xen, "Q0", "x"); err == nil {
		t.Fatal("invalid QID anchored")
	}
	if err := app.Ancorar(j, "00000000-0000-4000-8000-000000000002", anchorA, "x"); !errors.Is(err, explore.ErrNoXen) {
		t.Fatalf("unknown Xen: %v", err)
	}
	if err := app.Ancorar(j, xen, anchorA, "curiositat sintètica"); err != nil {
		t.Fatal(err)
	}
	cycleOn(t, j, &fixture.Graph{D: load(t)}, 3, budget)
	if _, err := app.ExecutarCicle(ctx, j, &fixture.Graph{D: load(t)}, fixed.Clock(2), xen, budget); err == nil {
		t.Fatal("a cycle ran on an earlier day")
	}
}
