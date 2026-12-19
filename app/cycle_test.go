package app_test

// Cycle tests through the Graph port with adapter/fixture over the SYNTHETIC
// graph. Every figure they log is synthetic: technical capability, not value.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

const (
	xen     = "00000000-0000-4000-8000-000000000001" // the same XenID everywhere; only Seed varies
	anchorA = "Q901001"                              // region A, next to four symmetric nodes
	anchorZ = "Q904001"                              // zone without findings
	budget  = 200
)

var ctx = context.Background()

var (
	dataOnce sync.Once
	data     *fixture.Data
	dataErr  error
)

func load(t testing.TB) *fixture.Data {
	t.Helper()
	dataOnce.Do(func() {
		raw, err := os.ReadFile(filepath.Join("..", "explore", "testdata", "graph", "synthetic-v1.json"))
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

func dna(a [explore.Traits]int) []int { return a[:] }

var refs = func() [][]int {
	r := explore.RulesV1()
	return [][]int{dna(r.Balanced), dna(r.Deepen), dna(r.Drift)}
}

func start(t testing.TB, seed uint64, d []int, anchor string) explore.Trajectory {
	t.Helper()
	tr, err := explore.New(xen, seed, d, explore.Anchor{Text: "curiositat sintètica", QID: anchor, By: "curator"})
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func run(t testing.TB, tr explore.Trajectory, store explore.Store, from, n int) (explore.Trajectory, explore.Store) {
	t.Helper()
	all := explore.Store{}
	for k, v := range store {
		all[k] = v
	}
	for c := from; c < from+n; c++ {
		next, added, err := app.Cicle(ctx, tr, all, &fixture.Graph{D: load(t)}, c, c, budget)
		if err != nil {
			t.Fatal(err)
		}
		tr = next
		for k, v := range added {
			all[k] = v
		}
	}
	return tr, all
}

func encode(t testing.TB, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A2
func TestDeterminism(t *testing.T) {
	for seed := uint64(1); seed <= 3; seed++ {
		for _, d := range refs() {
			a, sa := run(t, start(t, seed, d, anchorA), nil, 1, 5)
			b, sb := run(t, start(t, seed, d, anchorA), nil, 1, 5)
			if !bytes.Equal(encode(t, a), encode(t, b)) || !bytes.Equal(encode(t, sa), encode(t, sb)) {
				t.Fatalf("seed %d: two runs differ", seed)
			}
		}
	}
	// The seed is really used: with ties in the fixture, different seeds give different journals.
	journals, ties := map[string]bool{}, 0
	for seed := uint64(1); seed <= 30; seed++ {
		tr, _ := run(t, start(t, seed, refs()[0], anchorA), nil, 1, 1)
		journals[string(encode(t, tr.Events))] = true
		for _, e := range tr.Events {
			if e.Ties > 1 {
				ties++
			}
		}
	}
	t.Logf("synthetic: 30 seeds, %d distinct journals, %d decisions with ties", len(journals), ties)
	if ties == 0 || len(journals) < 2 {
		t.Fatal("the seed does not change anything")
	}
}

// A3
func TestResume(t *testing.T) {
	for seed := uint64(1); seed <= 3; seed++ {
		for _, d := range refs() {
			whole, ws := run(t, start(t, seed, d, anchorA), nil, 1, 3)
			first, fs := run(t, start(t, seed, d, anchorA), nil, 1, 1)
			tr, _, err := explore.Parse(encode(t, first), fs)
			if err != nil {
				t.Fatal(err)
			}
			resumed, rs := run(t, tr, fs, 2, 2)
			if !bytes.Equal(encode(t, whole), encode(t, resumed)) || !bytes.Equal(encode(t, ws), encode(t, rs)) {
				t.Fatalf("seed %d: resumed journal differs from the continuous one", seed)
			}
		}
	}
}

func checkGate(t *testing.T, tr explore.Trajectory) (steps, finds, incoming int) {
	t.Helper()
	r := explore.RulesV1()
	path, cycle := []string{tr.Anchors[0].QID}, 0
	for _, e := range tr.Events {
		if e.Cycle != 0 && e.Cycle != cycle {
			path, cycle = []string{tr.Anchors[0].QID}, e.Cycle // CTO18: every cycle starts at the anchor
			if e.Kind == explore.KindStep && e.From != path[0] {
				t.Fatalf("cycle %d starts at %s, not at the anchor", e.Cycle, e.From)
			}
		}
		switch e.Kind {
		case explore.KindStep:
			steps++
			if e.Dir == -1 {
				incoming++
			}
			o, ok := load(t).Peek(e.To)
			hasLabel := slices.ContainsFunc(r.Langs, func(l string) bool { return o.Label[l] != "" })
			banned := slices.ContainsFunc(o.Classes, func(k string) bool { return slices.Contains(r.Banned, k) })
			if !ok || slices.Contains(r.Hubs, e.To) || o.Wikis > r.WikisCap || banned || !hasLabel || slices.Contains(path, e.To) {
				t.Fatalf("gate let through %s (%v)", e.To, o.Label)
			}
			path = append(path, e.To)
		case explore.KindBack:
			path = path[:slices.Index(path, e.To)+1]
		case explore.KindFinding:
			finds++
		}
	}
	return
}

// A4
func TestGate(t *testing.T) {
	steps, finds := 0, 0
	for seed := uint64(1); seed <= 1000; seed++ {
		tr, _ := run(t, start(t, seed, refs()[seed%3], anchorA), nil, 1, 1)
		s, f, _ := checkGate(t, tr)
		steps, finds = steps+s, finds+f
	}
	if steps == 0 {
		t.Fatal("no steps: the gate test is vacuous")
	}
	t.Logf("synthetic: Seed 1–1000, same XenID: %d pas, %d troballes, no gate violation", steps, finds)
}

// A4 widened: every labelled entity as anchor, with the three reference DNAs.
func TestGateAllAnchors(t *testing.T) {
	steps := 0
	for _, q := range load(t).Nodes() {
		if o, _ := load(t).Peek(q); !strings.HasPrefix(o.Label["ca"], "Entitat sintètica") {
			continue
		}
		for _, d := range refs() {
			tr, _ := run(t, start(t, 1, d, q), nil, 1, 2)
			s, _, _ := checkGate(t, tr)
			steps += s
		}
	}
	t.Logf("synthetic: all anchors × 3 DNA × 2 cycles: %d pas, no gate violation", steps)
}

// A5
func TestExplanation(t *testing.T) {
	r := explore.RulesV1()
	finds := 0
	for seed := uint64(1); seed <= 200; seed++ {
		tr, _ := run(t, start(t, seed, refs()[seed%3], anchorA), nil, 1, 3)
		for _, e := range tr.Events {
			switch e.Kind {
			case explore.KindStep:
				p := slices.IndexFunc(r.Properties, func(p explore.Property) bool { return p.PID == e.Via })
				if e.From == "" || e.To == "" || p < 0 || e.Score == nil || e.Score.Total != e.Score.Sum() || e.Cands < 1 || e.Score.Str != r.Properties[p].Weight {
					t.Fatalf("seed %d: unexplained pas %+v", seed, e)
				}
			case explore.KindFinding:
				finds++
				at := tr.Anchors[0].QID
				for _, s := range e.Path {
					if s < 1 || s >= e.Seq {
						t.Fatalf("seed %d: troballa %d refers to a later event %d", seed, e.Seq, s)
					}
					p := tr.Events[s-1]
					if p.Kind != explore.KindStep || p.From != at {
						t.Fatalf("seed %d: troballa %d path broken at %d", seed, e.Seq, s)
					}
					at = p.To
				}
				if at != e.To || e.From != tr.Anchors[0].QID || len(e.Path) < r.DistMin {
					t.Fatalf("seed %d: troballa %d path does not reach %s from the anchor", seed, e.Seq, e.To)
				}
			}
		}
	}
	if finds == 0 {
		t.Fatal("no troballa on the fixture: the explanation test is vacuous")
	}
	t.Logf("synthetic: %d troballes with a reconstructible path", finds)
}

// A6
func TestSilence(t *testing.T) {
	for seed := uint64(1); seed <= 30; seed++ {
		for _, d := range refs() {
			tr, _ := run(t, start(t, seed, d, anchorZ), nil, 1, 1)
			for _, e := range tr.Events {
				if e.Kind == explore.KindFinding || e.Kind == explore.KindFailure {
					t.Fatalf("seed %d: %s in the zone without findings", seed, e.Kind)
				}
			}
			if last := tr.Events[len(tr.Events)-1]; last.Kind != explore.KindNothing {
				t.Fatalf("seed %d: cycle ended with %s", seed, last.Kind)
			}
		}
	}
}

// A7: a failure at every port call k of cycles 1–3.
func TestGraphFailure(t *testing.T) {
	tried := 0
	for c := 1; c <= 3; c++ {
		base, store := run(t, start(t, 3, refs()[0], anchorA), nil, 1, c-1)
		counter := &fixture.Graph{D: load(t)}
		full, _, err := app.Cicle(ctx, base, store, counter, c, c, budget)
		if err != nil {
			t.Fatal(err)
		}
		reference := full.Events[len(base.Events):]
		for k := 1; k <= counter.Calls; k++ {
			tried++
			got, _, err := app.Cicle(ctx, base, store, &fixture.Graph{D: load(t), FailOnCall: k}, c, c, budget)
			if err != nil {
				t.Fatalf("cycle %d k=%d: a port failure must not be an error: %v", c, k, err)
			}
			if !bytes.Equal(encode(t, got.Events[:len(base.Events)]), encode(t, base.Events)) {
				t.Fatalf("cycle %d k=%d: earlier events changed", c, k)
			}
			cyc := got.Events[len(base.Events):]
			last := cyc[len(cyc)-1]
			if last.Kind != explore.KindFailure || last.To == "" || last.Err == "" {
				t.Fatalf("cycle %d k=%d: cycle ended with %+v", c, k, last)
			}
			for i, e := range cyc[:len(cyc)-1] {
				if e.Kind == explore.KindNothing || !bytes.Equal(encode(t, e), encode(t, reference[i])) {
					t.Fatalf("cycle %d k=%d: event %d differs from the run without failure", c, k, e.Seq)
				}
			}
		}
	}
	if tried < 3 {
		t.Fatalf("only %d failure points: too few", tried)
	}
	t.Logf("synthetic: font_fallida checked at %d port calls", tried)
	// Answers that break the port contract are also font_fallida, never errors.
	for name, g := range map[string]explore.Graph{
		"wrong entity": stub(func(q []string) ([]explore.Observation, int, error) {
			o, _ := load(t).Peek("Q902001")
			return []explore.Observation{o}, 1, nil
		}),
		"cost above contract": stub(func(q []string) ([]explore.Observation, int, error) { return nil, explore.RulesV1().CallMax + 1, nil }),
		"plain error":         stub(func(q []string) ([]explore.Observation, int, error) { return nil, 1, errors.New("timeout") }),
	} {
		got, _, err := app.Cicle(ctx, start(t, 1, refs()[0], anchorA), nil, g, 1, 1, budget)
		if err != nil || got.Events[len(got.Events)-1].Kind != explore.KindFailure {
			t.Fatalf("%s: not reported as font_fallida (%v)", name, err)
		}
	}
}

type stub func([]string) ([]explore.Observation, int, error)

func (f stub) Observe(_ context.Context, read []string, expand string) ([]explore.Observation, int, error) {
	return f(explore.Request{Read: read, Expand: expand}.QIDs())
}

// A8
func TestBudget(t *testing.T) {
	exhausted := 0
	for b := 1; b <= 80; b++ {
		for _, anchor := range []string{anchorA, anchorZ} {
			tr, store := start(t, uint64(b), refs()[0], anchor), explore.Store{}
			for c := 1; c <= 2; c++ {
				g := &fixture.Graph{D: load(t)}
				next, added, err := app.Cicle(ctx, tr, store, g, c, c, b)
				if err != nil {
					t.Fatalf("budget %d: %v", b, err)
				}
				if g.Requests > b {
					t.Fatalf("budget %d: %d requests", b, g.Requests)
				}
				if last := next.Events[len(next.Events)-1]; last.Reason == explore.ReasonBudget {
					exhausted++
					if last.Kind != explore.KindNothing || g.Requests+explore.RulesV1().CallMax <= b {
						t.Fatalf("budget %d: exhausted reported as %+v after %d requests", b, last, g.Requests)
					}
				}
				tr = next
				for k, v := range added {
					store[k] = v
				}
			}
		}
	}
	if exhausted == 0 {
		t.Fatal("the budget was never exhausted: test is vacuous")
	}
	// A port that always declares the maximum cost still never exceeds the budget.
	spent := 0
	costly := stub(func(q []string) ([]explore.Observation, int, error) {
		var out []explore.Observation
		for _, x := range q {
			o, _ := load(t).Peek(x)
			out = append(out, o)
		}
		spent += explore.RulesV1().CallMax
		return out, explore.RulesV1().CallMax, nil
	})
	for b := 1; b <= 30; b++ {
		spent = 0
		if _, _, err := app.Cicle(ctx, start(t, 1, refs()[0], anchorA), nil, costly, 1, 1, b); err != nil || spent > b {
			t.Fatalf("budget %d: spent %d (%v)", b, spent, err)
		}
	}
	for _, b := range []int{0, -1, explore.RulesV1().MaxBudget + 1} {
		if _, _, err := app.Cicle(ctx, start(t, 1, refs()[0], anchorA), nil, &fixture.Graph{D: load(t)}, 1, 1, b); err == nil {
			t.Fatalf("budget %d accepted", b)
		}
	}
}

// A9: sanity check, not experiment E3. Fixed anchor, Seed 1–30, DNAs of 02 §3.6.
// Informative since encàrrec 06 (Albert's decision, PR 31): the result is
// reported, not required to reach 25/30, as T and R5 in the Lab (BUILDER42).
// The v1 fixture is development data and E3 is measured by R5 in the Lab.
// What is required is that the measurement ran.
func TestPredisposition(t *testing.T) {
	r := explore.RulesV1()
	dist := distances(load(t), anchorA)
	wins := 0
	var report []string
	for seed := uint64(1); seed <= 30; seed++ {
		a := mean(t, dist, seed, dna(r.Deepen))
		b := mean(t, dist, seed, dna(r.Drift))
		if b > a {
			wins++
		}
		report = append(report, fmt.Sprintf("%d:%.2f/%.2f", seed, a, b))
	}
	t.Logf("synthetic: Desviar-se farther than Aprofundir in %d/30 seeds (seed:deepen/drift) %s", wins, strings.Join(report, " "))
	if len(report) != 30 {
		t.Fatalf("measured %d of 30 seeds", len(report))
	}
}

func mean(t *testing.T, dist map[string]int, seed uint64, d []int) float64 {
	tr, _ := run(t, start(t, seed, d, anchorA), nil, 1, 3)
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

// distances is a BFS over whitelisted statements in both directions.
func distances(d *fixture.Data, from string) map[string]int {
	r := explore.RulesV1()
	white := func(p string) bool {
		return slices.ContainsFunc(r.Properties, func(x explore.Property) bool { return x.PID == p })
	}
	adj := map[string][]string{}
	for _, q := range d.Nodes() {
		o, _ := d.Peek(q)
		for _, e := range o.Edges {
			if _, ok := d.Peek(e.Q); ok && white(e.P) {
				adj[q] = append(adj[q], e.Q)
				adj[e.Q] = append(adj[e.Q], q)
			}
		}
	}
	dist := map[string]int{from: 0}
	queue := []string{from}
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]
		for _, n := range adj[q] {
			if _, seen := dist[n]; !seen {
				dist[n] = dist[q] + 1
				queue = append(queue, n)
			}
		}
	}
	return dist
}

// A14, through the port: some pas use an incoming link, and the stale one
// (B33 → A10, listed but not declared) is never taken.
func TestIncoming(t *testing.T) {
	incoming := 0
	for _, q := range load(t).Nodes() {
		if !strings.HasPrefix(q, "Q901") {
			continue
		}
		tr, _ := run(t, start(t, 1, refs()[0], q), nil, 1, 2)
		_, _, in := checkGate(t, tr)
		incoming += in
		for _, e := range tr.Events {
			if e.Kind == explore.KindStep && e.From == "Q901010" && e.To == "Q902033" {
				t.Fatal("stale incoming link taken")
			}
		}
	}
	tr, _ := run(t, start(t, 1, refs()[0], "Q901010"), nil, 1, 1)
	if tr.Events[0].Kind == explore.KindFailure {
		t.Fatal("stale incoming link produced a failure")
	}
	t.Logf("synthetic: %d pas through incoming links from region A anchors", incoming)
	if incoming == 0 {
		t.Fatal("no pas with Dir = -1")
	}
}
