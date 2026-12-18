package explore_test

// All tests run on the SYNTHETIC fixture testdata/graph/synthetic-v1.json.
// Their figures are synthetic: they show technical capability, not value for people.

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/source/fixture"
)

const (
	anchorA   = "Q901001" // region A
	anchorZ   = "Q904001" // zone without findings
	budget    = 200
	midTraits = 50
)

var (
	graphOnce sync.Once
	graph     *fixture.Graph
	graphErr  error
)

func loadGraph(t testing.TB) *fixture.Graph {
	t.Helper()
	graphOnce.Do(func() {
		raw, err := os.ReadFile(filepath.Join("testdata", "graph", "synthetic-v1.json"))
		if err != nil {
			graphErr = err
			return
		}
		graph, graphErr = fixture.Load(raw)
	})
	if graphErr != nil {
		t.Fatal(graphErr)
	}
	return graph
}

// xenID derives a valid UUID v4 from a seed: the XenID is what seeds the tie-break.
func xenID(seed int) string { return fmt.Sprintf("%08x-0000-4000-8000-%012x", seed, seed) }

func mid() []int {
	d := make([]int, explore.Traits)
	for i := range d {
		d[i] = midTraits
	}
	return d
}

func start(t testing.TB, seed int, dna []int, anchor string) explore.Trajectory {
	t.Helper()
	tr, err := explore.New(xenID(seed), dna, explore.Anchor{Text: "curiositat sintètica", QID: anchor, By: "curator"})
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func cycles(t testing.TB, tr explore.Trajectory, src explore.Source, from, n int) explore.Trajectory {
	t.Helper()
	for c := from; c < from+n; c++ {
		var err error
		if tr, err = explore.Cycle(tr, src, c, c, budget); err != nil {
			t.Fatal(err)
		}
	}
	return tr
}

func encode(t testing.TB, tr explore.Trajectory) []byte {
	t.Helper()
	raw, err := explore.Encode(tr)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// A2
func TestDeterminism(t *testing.T) {
	g := loadGraph(t)
	for _, seed := range []int{1, 2, 77} {
		a := encode(t, cycles(t, start(t, seed, mid(), anchorA), &fixture.Source{G: g}, 1, 5))
		b := encode(t, cycles(t, start(t, seed, mid(), anchorA), &fixture.Source{G: g}, 1, 5))
		if !bytes.Equal(a, b) {
			t.Fatalf("seed %d: two runs differ", seed)
		}
	}
}

// A3
func TestResume(t *testing.T) {
	g := loadGraph(t)
	for _, seed := range []int{1, 5, 30} {
		for _, dna := range [][]int{mid(), deepen(), drift()} {
			whole := encode(t, cycles(t, start(t, seed, dna, anchorA), &fixture.Source{G: g}, 1, 3))
			first := encode(t, cycles(t, start(t, seed, dna, anchorA), &fixture.Source{G: g}, 1, 1))
			tr, _, err := explore.Parse(first)
			if err != nil {
				t.Fatal(err)
			}
			resumed := encode(t, cycles(t, tr, &fixture.Source{G: g}, 2, 2))
			if !bytes.Equal(whole, resumed) {
				t.Fatalf("seed %d: resumed journal differs from the continuous one", seed)
			}
		}
	}
}

// A4
func TestGate(t *testing.T) {
	g := loadGraph(t)
	r := explore.RulesV1()
	var anchors []string
	for _, q := range g.Nodes() {
		if o, _ := g.Peek(q); strings.HasPrefix(o.Label["ca"], "Entitat sintètica") && len(o.Edges) > 0 {
			anchors = append(anchors, q)
		}
	}
	dnas := [][]int{mid(), deepen(), drift()}
	steps, finds := 0, 0
	for seed := 1; seed <= 1000; seed++ {
		tr := cycles(t, start(t, seed, dnas[seed%3], anchors[seed%len(anchors)]), &fixture.Source{G: g}, 1, 1)
		path := []string{tr.Anchors[0].QID}
		for _, e := range tr.Events {
			switch e.Kind {
			case explore.KindStep:
				steps++
				o, ok := g.Peek(e.To)
				if !ok {
					t.Fatalf("seed %d: pas to unknown node %s", seed, e.To)
				}
				hasLabel := slices.ContainsFunc(r.Langs, func(l string) bool { return o.Label[l] != "" })
				banned := slices.ContainsFunc(o.Classes, func(k string) bool { return slices.Contains(r.Banned, k) })
				if slices.Contains(r.Hubs, e.To) || o.InDegree > r.MaxDegree || banned || !hasLabel || slices.Contains(path, e.To) {
					t.Fatalf("seed %d: gate let through %s (%v)", seed, e.To, o.Label)
				}
				path = append(path, e.To)
			case explore.KindBack:
				path = path[:len(path)-1]
			case explore.KindFinding:
				finds++
			}
		}
	}
	if steps == 0 {
		t.Fatal("no steps at all: the gate test is vacuous")
	}
	t.Logf("synthetic: 1000 cycles, %d pas, %d troballes, no gate violation", steps, finds)
}

// A5
func TestExplanation(t *testing.T) {
	g := loadGraph(t)
	r := explore.RulesV1()
	finds := 0
	for seed := 1; seed <= 200; seed++ {
		tr := cycles(t, start(t, seed, [][]int{mid(), deepen(), drift()}[seed%3], anchorA), &fixture.Source{G: g}, 1, 3)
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
				if at != e.To || e.From != tr.Anchors[0].QID || len(e.Path) < r.FindDist {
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
	g := loadGraph(t)
	for seed := 1; seed <= 30; seed++ {
		for _, dna := range [][]int{mid(), deepen(), drift()} {
			tr := cycles(t, start(t, seed, dna, anchorZ), &fixture.Source{G: g}, 1, 1)
			last := tr.Events[len(tr.Events)-1]
			for _, e := range tr.Events {
				if e.Kind == explore.KindFinding || e.Kind == explore.KindFailure {
					t.Fatalf("seed %d: %s in the zone without findings", seed, e.Kind)
				}
			}
			if last.Kind != explore.KindNothing {
				t.Fatalf("seed %d: cycle ended with %s", seed, last.Kind)
			}
		}
	}
}

// A7
func TestSourceFailure(t *testing.T) {
	g := loadGraph(t)
	base := cycles(t, start(t, 3, mid(), anchorA), &fixture.Source{G: g}, 1, 1)
	counter := &fixture.Source{G: g}
	full := cycles(t, base, counter, 2, 1)
	reference := full.Events[len(base.Events):]
	if counter.Calls < 2 {
		t.Fatalf("cycle 2 made %d calls: too few to test failures", counter.Calls)
	}
	for k := 1; k <= counter.Calls; k++ {
		src := &fixture.Source{G: g, FailOnCall: k}
		got, err := explore.Cycle(base, src, 2, 2, budget)
		if err != nil {
			t.Fatalf("k=%d: a source failure must not be an error: %v", k, err)
		}
		if !bytes.Equal(encode(t, explore.Trajectory{Events: got.Events[:len(base.Events)]}), encode(t, explore.Trajectory{Events: base.Events})) {
			t.Fatalf("k=%d: earlier events changed", k)
		}
		cyc := got.Events[len(base.Events):]
		last := cyc[len(cyc)-1]
		if last.Kind != explore.KindFailure || last.To == "" || last.Err == "" {
			t.Fatalf("k=%d: cycle ended with %+v", k, last)
		}
		for i, e := range cyc[:len(cyc)-1] {
			if e.Kind == explore.KindNothing || !eventEqual(e, reference[i]) {
				t.Fatalf("k=%d: event %d differs from the run without failure", k, e.Seq)
			}
		}
	}
	// A failing QID is reported with that QID.
	got, err := explore.Cycle(base, &fixture.Source{G: g, FailQID: anchorA}, 2, 2, budget)
	if err != nil || got.Events[len(got.Events)-1].To != anchorA || got.Events[len(got.Events)-1].Kind != explore.KindFailure {
		t.Fatalf("failure on the anchor not reported: %v", err)
	}
}

func eventEqual(a, b explore.Event) bool {
	x, _ := explore.Encode(explore.Trajectory{Events: []explore.Event{a}})
	y, _ := explore.Encode(explore.Trajectory{Events: []explore.Event{b}})
	return bytes.Equal(x, y)
}

// A8
func TestBudget(t *testing.T) {
	g := loadGraph(t)
	exhausted := 0
	for b := 1; b <= 80; b++ {
		for _, anchor := range []string{anchorA, anchorZ} {
			tr := start(t, b, mid(), anchor)
			for c := 1; c <= 2; c++ {
				src := &fixture.Source{G: g}
				var err error
				if tr, err = explore.Cycle(tr, src, c, c, b); err != nil {
					t.Fatalf("budget %d: %v", b, err)
				}
				if src.Calls > b {
					t.Fatalf("budget %d: %d calls", b, src.Calls)
				}
				last := tr.Events[len(tr.Events)-1]
				if last.Reason == explore.ReasonBudget {
					exhausted++
					if last.Kind != explore.KindNothing || src.Calls != b {
						t.Fatalf("budget %d: exhausted budget reported as %+v after %d calls", b, last, src.Calls)
					}
				}
			}
		}
	}
	if exhausted == 0 {
		t.Fatal("the budget was never exhausted: test is vacuous")
	}
	for _, b := range []int{0, -1, explore.RulesV1().MaxBudget + 1} {
		if _, err := explore.Cycle(start(t, 1, mid(), anchorA), &fixture.Source{G: g}, 1, 1, b); err == nil {
			t.Fatalf("budget %d accepted", b)
		}
	}
}

// A9: sanity check, not experiment E3.
func TestPredisposition(t *testing.T) {
	g := loadGraph(t)
	wins := 0
	var report []string
	for seed := 1; seed <= 30; seed++ {
		// The seed sets the XenID (tie-break) and the anchor inside region A.
		anchor := fmt.Sprintf("Q%d", 901000+seed)
		dist := distances(g, anchor)
		a := meanDistance(t, dist, cycles(t, start(t, seed, deepen(), anchor), &fixture.Source{G: g}, 1, 3))
		b := meanDistance(t, dist, cycles(t, start(t, seed, drift(), anchor), &fixture.Source{G: g}, 1, 3))
		if b > a {
			wins++
		}
		report = append(report, fmt.Sprintf("%d:%s/%s", seed, strconv.FormatFloat(a, 'f', 2, 64), strconv.FormatFloat(b, 'f', 2, 64)))
	}
	t.Logf("synthetic: Desviar-se farther than Aprofundir in %d/30 seeds (seed:deepen/drift) %s", wins, strings.Join(report, " "))
	if wins < 25 {
		t.Fatalf("Desviar-se farther in only %d of 30 seeds", wins)
	}
}

func deepen() []int { d := explore.RulesV1().Deepen; return d[:] }
func drift() []int  { d := explore.RulesV1().Drift; return d[:] }

// distances is a BFS over whitelisted edges in both directions, from one node.
func distances(g *fixture.Graph, from string) map[string]int {
	r := explore.RulesV1()
	ok := func(p string) bool {
		return slices.ContainsFunc(r.Properties, func(x explore.Property) bool { return x.PID == p })
	}
	d := map[string]int{from: 0}
	queue := []string{from}
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]
		o, _ := g.Peek(q)
		for _, e := range o.Edges {
			if _, seen := d[e.Q]; !seen && ok(e.P) {
				if _, exists := g.Peek(e.Q); exists {
					d[e.Q] = d[q] + 1
					queue = append(queue, e.Q)
				}
			}
		}
	}
	return d
}

func meanDistance(t *testing.T, dist map[string]int, tr explore.Trajectory) float64 {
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

// The core does no I/O and reads no clock: only these imports are allowed.
func TestPurity(t *testing.T) {
	allowed := []string{"bytes", "crypto/sha256", "encoding/binary", "encoding/hex", "encoding/json", "errors", "io",
		"math", "math/rand/v2", "regexp", "slices", "strings", "unicode/utf8"}
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range af.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); !slices.Contains(allowed, p) {
				t.Errorf("%s imports %s", f, p)
			}
		}
	}
}

// A12: engine.go holds no number other than 0 and 1; weights and thresholds live in rules.go.
func TestNoMagicNumbers(t *testing.T) {
	af, err := parser.ParseFile(token.NewFileSet(), "engine.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(af, func(n ast.Node) bool {
		if l, ok := n.(*ast.BasicLit); ok && (l.Kind == token.INT || l.Kind == token.FLOAT) && l.Value != "0" && l.Value != "1" {
			t.Errorf("number %s in engine.go", l.Value)
		}
		return true
	})
}
