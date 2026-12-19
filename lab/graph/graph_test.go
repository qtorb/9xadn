package graph

// Lab tests over the SYNTHETIC fixture. Every figure they log is virtual and
// synthetic: technical capability, not value.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

var (
	once sync.Once
	syn  *fixture.Data
	err0 error
)

func load(t testing.TB) *fixture.Data {
	t.Helper()
	once.Do(func() {
		raw, err := os.ReadFile("../../explore/testdata/graph/synthetic-v1.json")
		if err == nil {
			syn, err = fixture.Load(raw, explore.RulesV1().Langs)
		}
		err0 = err
	})
	if err0 != nil {
		t.Fatal(err0)
	}
	return syn
}

var anchors = []string{"Q901001", "Q902001", "Q903001"}

func spec(t testing.TB, dna [explore.Traits]int, seed uint64, anchor string, cycles, budget int) Spec {
	return Spec{DNA: dna[:], Seed: seed, Worlds: []World{{From: 1, Data: load(t)}}, Anchors: []AnchorAt{{From: 1, QID: anchor}}, Cycles: cycles, Budget: budget}
}

// The Lab's tracker gives the engine's exact scores and troballa decisions,
// so engine and random walk are measured with the same formula.
func TestTrackerMatchesEngine(t *testing.T) {
	r := explore.RulesV1()
	runs, moves, adjusts := 0, 0, 0
	for _, rules := range []string{explore.RulesHash(), explore.RulesHashV2(), explore.RulesHashV2Control()} {
		for _, dna := range [][explore.Traits]int{r.Balanced, r.Deepen, r.Drift} {
			for seed := uint64(1); seed <= 5; seed++ {
				for _, a := range append(anchors, "Q904001") {
					sp := spec(t, dna, seed, a, 7, 60)
					sp.Rules = rules
					tr, store, err := Run(context.Background(), sp)
					if err != nil {
						t.Fatal(err)
					}
					recs, err := EngineCycles(tr, store)
					if err != nil {
						t.Fatalf("seed %d anchor %s: %v", seed, a, err)
					}
					steps := 0
					for _, e := range tr.Events {
						if e.Kind == explore.KindStep {
							steps++
						}
					}
					for _, c := range recs {
						moves += len(c.Moves)
						adjusts += len(c.Adjusts)
					}
					runs++
					got := 0
					for _, d := range dists(recs) {
						got += len(d)
					}
					if got < steps {
						t.Fatalf("tracker lost moves: %d < %d", got, steps)
					}
				}
			}
		}
	}
	if adjusts == 0 {
		t.Fatal("no v2 run adjusted: the tracker was not checked with retouched weights")
	}
	t.Logf("synthetic: tracker equals the engine on %d runs (v1, v2, v2-control), %d moves, %d ajust", runs, moves, adjusts)
}

// L3: a Lab trajectory is the engine's; an altered one is not accepted.
func TestVerify(t *testing.T) {
	tr, store, err := Run(context.Background(), spec(t, explore.RulesV1().Balanced, 3, anchors[1], 7, 60))
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(tr, store); err != nil {
		t.Fatal(err)
	}
	for i, e := range tr.Events {
		if e.Kind == explore.KindStep && e.Ties < e.Cands {
			tr.Events[i].Ties++
			break
		}
	}
	if Verify(tr, store) == nil {
		t.Fatal("altered trajectory verified")
	}
}

// L4: the random walk is random, and respects the gate and the budget.
func TestRandomWalk(t *testing.T) {
	r := explore.RulesV1()
	d := load(t)
	a, _ := RandomRun(context.Background(), spec(t, r.Balanced, 1, anchors[0], 7, 60))
	b, _ := RandomRun(context.Background(), spec(t, r.Balanced, 2, anchors[0], 7, 60))
	if fmt.Sprint(a) == fmt.Sprint(b) {
		t.Fatal("two seeds give the same random walk")
	}
	again, _ := RandomRun(context.Background(), spec(t, r.Balanced, 1, anchors[0], 7, 60))
	if fmt.Sprint(a) != fmt.Sprint(again) {
		t.Fatal("the random walk is not reproducible")
	}
	moves, cycles := 0, 0
	for _, budget := range []int{3, 10, 60} {
		for seed := uint64(1); seed <= 30; seed++ {
			for _, an := range append(anchors, "Q904001") {
				recs, err := RandomRun(context.Background(), spec(t, r.Balanced, seed, an, 7, budget))
				if err != nil {
					t.Fatal(err)
				}
				for _, c := range recs {
					cycles++
					if c.Requests > budget {
						t.Fatalf("budget %d: cycle used %d requests", budget, c.Requests)
					}
					if len(c.Moves) > explore.Derive(r.Balanced[:]).StepsMax {
						t.Fatal("more steps than PassosMax")
					}
					for _, m := range c.Moves {
						moves++
						o, _ := d.Peek(m.To)
						banned := slices.ContainsFunc(o.Classes, func(k string) bool { return slices.Contains(r.Banned, k) })
						if slices.Contains(r.Hubs, m.To) || banned || o.InDegree > r.CapGrau || len(o.Label) == 0 || m.To == "Q905001" || m.To == "Q905002" {
							t.Fatalf("random step to %s passes no gate", m.To)
						}
					}
				}
			}
		}
	}
	t.Logf("synthetic: %d random moves in %d cycles, none to a hub, list, disambiguation or unlabeled node, none over budget", moves, cycles)
}

// phase2 is the first synthetic world plus a chain of 8 new nodes (BUILDER40:
// a later world adds entities and never changes one already read). With base
// false it is the chain alone; edit changes the label of one node of world 1.
func phase2(t testing.TB, base bool, edit string) *fixture.Data {
	t.Helper()
	f := fixture.File{Version: 1, Synthetic: true, Note: "món sintètic de la fase 2 (prova L7)"}
	if base {
		raw, err := os.ReadFile("../../explore/testdata/graph/synthetic-v1.json")
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		for i := range f.Nodes {
			if f.Nodes[i].QID == edit {
				f.Nodes[i].Label = map[string]string{"ca": "Etiqueta canviada a la fase 2"}
			}
		}
	}
	for i := 1; i <= 8; i++ {
		n := fixture.Node{QID: fmt.Sprintf("Q90600%d", i), Rev: "1", InDegree: 0,
			Label: map[string]string{"ca": fmt.Sprintf("Fase dos %d", i)}, Desc: map[string]string{"ca": "node sintètic"},
			Classes: []string{fmt.Sprintf("Q90690%d", i%3)}, Sitelinks: map[string]string{"cawiki": fmt.Sprintf("Fase dos %d", i)}}
		if i < 8 {
			n.Edges = []fixture.Link{{P: "P361", Q: fmt.Sprintf("Q90600%d", i+1)}}
		}
		if i > 1 {
			n.In = []fixture.Link{{P: "P361", Q: fmt.Sprintf("Q90600%d", i-1)}}
			n.InDegree = 1
		}
		f.Nodes = append(f.Nodes, n)
	}
	raw, _ := json.Marshal(f)
	d, err := fixture.Load(raw, explore.RulesV1().Langs)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// L7: a two-phase spec changes world and anchor at the given cycle.
func TestPhases(t *testing.T) {
	r := explore.RulesV1()
	s := Spec{DNA: r.Balanced[:], Seed: 1, Cycles: 5, Budget: 60,
		Worlds:  []World{{From: 1, Data: load(t)}, {From: 3, Data: phase2(t, true, "")}},
		Anchors: []AnchorAt{{From: 1, QID: anchors[0]}, {From: 3, QID: "Q906001"}}}
	tr, store, err := Run(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(tr, store); err != nil {
		t.Fatal(err)
	}
	recs, err := EngineCycles(tr, store)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range recs {
		want := anchors[0]
		if c.Cycle >= 3 {
			want = "Q906001"
		}
		if c.Anchor != want {
			t.Fatalf("cycle %d anchor %s", c.Cycle, c.Anchor)
		}
		for _, m := range c.Moves {
			if c.Cycle >= 3 && !strings.HasPrefix(m.To, "Q906") {
				t.Fatalf("cycle %d stepped into the first world: %s", c.Cycle, m.To)
			}
		}
	}
	if len(tr.Anchors) != 2 || tr.Anchors[1].Seq == 1 {
		t.Fatalf("anchors %+v", tr.Anchors)
	}
	// BUILDER40: a later world that changes or drops an entity already read stops
	// the Lab, for the engine and for the random walk.
	for name, d := range map[string]*fixture.Data{"changed anchor": phase2(t, true, anchors[0]), "dropped world 1": phase2(t, false, "")} {
		bad := s
		bad.Worlds = []World{{From: 1, Data: load(t)}, {From: 3, Data: d}}
		if _, _, err := Run(context.Background(), bad); !errors.Is(err, ErrPhaseChanged) {
			t.Errorf("%s: engine run gives %v", name, err)
		}
		if _, err := RandomRun(context.Background(), bad); !errors.Is(err, ErrPhaseChanged) {
			t.Errorf("%s: random run gives %v", name, err)
		}
	}
	if _, err := RandomRun(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Spec{
		{DNA: r.Balanced[:], Cycles: 5, Budget: 60, Worlds: []World{{From: 2, Data: load(t)}}, Anchors: []AnchorAt{{From: 1, QID: anchors[0]}}},
		{DNA: r.Balanced[:], Cycles: 5, Budget: 60, Worlds: []World{{From: 1, Data: load(t)}}, Anchors: []AnchorAt{{From: 1, QID: anchors[0]}, {From: 9, QID: anchors[1]}}},
		{DNA: r.Balanced[:], Cycles: 0, Budget: 60, Worlds: []World{{From: 1, Data: load(t)}}, Anchors: []AnchorAt{{From: 1, QID: anchors[0]}}},
	} {
		if _, _, err := Run(context.Background(), bad); err == nil {
			t.Errorf("invalid spec accepted: %+v", bad)
		}
	}
}

// L5, L6 and L3 over every trajectory: the experiments of encàrrec 04 with the
// approved parameters. The criteria are reported, not asserted: a failing
// criterion is a result for the CTO (CTO11), not a broken test.
func TestExperiments(t *testing.T) {
	res, err := Experiments(context.Background(), Config{Data: load(t), FixtureHash: "test", Anchors: anchors, Seeds: 30, Cycles: 7, Budget: 60})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.T.Rows) != 30 || len(res.R5.Rows) != 30 || res.Verified != 30*3*5 || len(res.T.Curve) == 0 || len(res.R5.Curve) == 0 {
		t.Fatalf("incomplete results: %d %d %d", len(res.T.Rows), len(res.R5.Rows), res.Verified)
	}
	t.Logf("%s: T %v (%d/30; findings %d, relation %d, diversity not inferior %d, wins %d; old rule, all three %d/30) · R5 %v (%d/30) · %d trajectories verified",
		res.Label, res.T.Passed, res.T.Count, res.T.WinsFindings, res.T.WinsRelation, res.T.DivNotInferior, res.T.WinsDiv, res.T.WinsAll, res.R5.Passed, res.R5.Count, res.Verified)
}

// N2 (CTO24): diversity is not inferior down to random − 1000 (one group), and
// inferior at random − 1001; troballes and relació still need a strict win.
func TestTNonInferiority(t *testing.T) {
	m := func(f, r, d int) Metrics { return Metrics{Findings: f, Relation: r, Diversity: d} }
	for _, c := range []struct {
		name              string
		engine, random    Metrics
		notInferior, pass bool
		all               bool
	}{
		{"one group below", m(500, 500, 5000), m(400, 400, 6000), true, true, false},
		{"one group and a thousandth below", m(500, 500, 4999), m(400, 400, 6000), false, false, false},
		{"diversity wins", m(500, 500, 7000), m(400, 400, 6000), true, true, true},
		{"troballes tie", m(400, 500, 6000), m(400, 400, 6000), true, false, false},
		{"relació tie", m(500, 400, 6000), m(400, 400, 6000), true, false, false},
	} {
		row := TRow{Engine: c.engine, Random: c.random}
		judge(&row)
		if row.DivNotInferior != c.notInferior || row.Pass != c.pass || row.All != c.all {
			t.Errorf("%s: not inferior %v pass %v all %v", c.name, row.DivNotInferior, row.Pass, row.All)
		}
	}
}

// L8: labels are escaped, and the report has no script, no tag from the data,
// no link and no external resource.
func TestReportInert(t *testing.T) {
	res := Results{Label: Label, Anchors: []string{"Q1", "Q2"}, T: TResult{Rows: []TRow{{Seed: 1}}}, R5: R5Result{Rows: []R5Row{{Seed: 1}}}}
	var b bytes.Buffer
	if err := Report(&b, res, map[string]string{"Q1": "Etiqueta sintètica", "Q2": `<script>alert(1)</script><img src=x onerror=alert(2)><a href="https://example.org">x</a>`}); err != nil {
		t.Fatal(err)
	}
	html := b.String()
	if !strings.Contains(html, "&lt;script&gt;") || !strings.Contains(html, "&lt;img") {
		t.Fatal("label not escaped")
	}
	// The hostile text stays as escaped text; remove it, and what is left
	// (the template itself) must have no link or resource at all.
	hostile := "&lt;script&gt;alert(1)&lt;/script&gt;&lt;img src=x onerror=alert(2)&gt;&lt;a href=&#34;https://example.org&#34;&gt;x&lt;/a&gt;"
	if !strings.Contains(html, hostile) {
		t.Fatalf("unexpected escaping: %s", html[strings.Index(html, "Q2"):][:300])
	}
	CheckInert(t, strings.Replace(html, hostile, "", 1))
}

// CheckInert fails if a report has a script, a tag that loads or links
// something, or an external URL.
func CheckInert(t testing.TB, html string) {
	t.Helper()
	low := strings.ToLower(html)
	for _, bad := range []string{"<script", "<img", "<a ", "<link", "<iframe", "<object", "<embed", "<form", "https://", "http://", "src=", "href=", "javascript:", "url(", "@import"} {
		if strings.Contains(low, bad) {
			t.Fatalf("report contains %q", bad)
		}
	}
}

func TestParseAnchors(t *testing.T) {
	raw, err := os.ReadFile("../../explore/testdata/graph/anchors-synthetic-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseAnchors(raw)
	if err != nil || strings.Join(got, ",") != strings.Join(anchors, ",") {
		t.Fatalf("%v %v", got, err)
	}
	for _, bad := range []string{`{}`, `{"Version":1,"Anchors":[]}`, `{"Version":1,"Anchors":[{"QID":"Q0"}]}`, `{"Version":1,"Anchors":[{"QID":"Q1"}],"X":1}`, `{"Version":1,"Anchors":[{"QID":"Q1"}]} {}`} {
		if _, err := ParseAnchors([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
