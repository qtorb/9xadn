package graph

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

// Label goes on every table: the figures are virtual (Lab cycles, not days)
// and synthetic (hand-made graph).
const Label = "virtual · sintètic"

// Purpose of the world a run measures (encàrrec 05 §5.7): the v2 world is the
// validation data; the v1 fixture, already seen, is development data only.
const (
	PurposeValidation  = "validació"
	PurposeDevelopment = "desenvolupament"
)

// Metrics of a set of cycles (02 §5.2), as integers so that results.json is
// exact. Per mille unless said otherwise.
type Metrics struct {
	Findings  int // ‰ of cycles whose final node meets the troballa condition
	Relation  int // mean Jaccard of the nodes reached with the anchor, ×1000 (0–100000)
	Diversity int // mean number of distinct relation groups per cycle, ×1000
}

// Measure computes the metrics over cycle records.
func Measure(recs []CycleRec) Metrics {
	var m Metrics
	if len(recs) == 0 {
		return m
	}
	found, rel, moves, groups := 0, 0, 0, 0
	for _, c := range recs {
		if c.Found {
			found++
		}
		seen := map[string]bool{}
		for _, mv := range c.Moves {
			rel += mv.Score.Rel
			moves++
			seen[mv.Group] = true
		}
		groups += len(seen)
	}
	m.Findings = 1000 * found / len(recs)
	if moves > 0 {
		m.Relation = 1000 * rel / moves
	}
	m.Diversity = 1000 * groups / len(recs)
	return m
}

// Config of the two experiments of encàrrec 04.
type Config struct {
	Data        *fixture.Data
	FixtureHash string   // SHA-256 of the fixture file, to identify it without a path
	Anchors     []string // fixed beforehand, read from a separate file (CTO11)
	Seeds       int      // 30
	Cycles      int      // 7
	Budget      int
	Purpose     string // PurposeValidation or PurposeDevelopment (default)
}

// TRow is one seed of experiment T.
type TRow struct {
	Seed           uint64
	Engine, Random Metrics
	Wins           int  // metrics the engine wins (strictly greater)
	All            bool // the engine wins the three
}

// Point is one step of a curve, as a mean ×1000 over the runs that reach it.
type Point struct {
	Step   int
	Values []int
}

// TResult is experiment T: engine against random.
type TResult struct {
	Rows                                []TRow
	WinsFindings, WinsRelation, WinsDiv int // seeds where the engine wins each metric
	WinsAll                             int // seeds where it wins the three
	Need                                int
	Passed                              bool
	Curve                               []Point // distance to the anchor: engine, random
}

// R5Row is one pair of experiment R5.
type R5Row struct {
	Seed       uint64
	AB, AA, BB int // Jaccard of visited entities ×1000: Deepen–Drift, Deepen–Deepen′, Drift–Drift′
	Pass       bool
}

// R5Result is experiment R5: divergence by predisposition (E3).
type R5Result struct {
	Rows   []R5Row
	Count  int
	Need   int
	Passed bool
	Curve  []Point // Jaccard after k steps: AB, AA, BB
}

// Results is results.json.
type Results struct {
	Version   int
	Label     string
	Purpose   string // PurposeValidation or PurposeDevelopment
	Engine    string
	RulesHash string
	Fixture   string
	Anchors   []string
	Seeds     int
	Cycles    int
	Budget    int
	Verified  int // engine trajectories checked with Replay and Verificar (L3)
	T         TResult
	R5        R5Result
}

// controlOffset is the seed offset of the same-predisposition controls (02 §5.2).
const controlOffset = 1000

// Experiments runs T and R5. Every engine trajectory is verified (L3). A
// criterion that fails is reported as failed; nothing is tuned.
func Experiments(ctx context.Context, cfg Config) (Results, error) {
	if cfg.Data == nil || len(cfg.Anchors) == 0 || cfg.Seeds < 1 || cfg.Cycles < 1 || cfg.Budget < 1 {
		return Results{}, errors.New("lab: invalid config")
	}
	r := explore.RulesV1()
	need := (25*cfg.Seeds + 29) / 30
	res := Results{
		Version: 1, Label: Label, Purpose: cmp.Or(cfg.Purpose, PurposeDevelopment), Engine: explore.EngineVersion, RulesHash: explore.RulesHash(),
		Fixture: cfg.FixtureHash, Anchors: slices.Clone(cfg.Anchors), Seeds: cfg.Seeds, Cycles: cfg.Cycles, Budget: cfg.Budget,
		T: TResult{Need: need}, R5: R5Result{Need: need},
	}
	spec := func(dna [explore.Traits]int, seed uint64, anchor string) Spec {
		return Spec{DNA: dna[:], Seed: seed, Worlds: []World{{From: 1, Data: cfg.Data}}, Anchors: []AnchorAt{{From: 1, QID: anchor}}, Cycles: cfg.Cycles, Budget: cfg.Budget}
	}
	engine := func(s Spec) ([]CycleRec, error) {
		t, store, err := Run(ctx, s)
		if err != nil {
			return nil, err
		}
		if err := Verify(t, store); err != nil {
			return nil, err
		}
		res.Verified++
		return EngineCycles(t, store)
	}

	var eDist, rDist [][]int
	for seed := uint64(1); seed <= uint64(cfg.Seeds); seed++ {
		var eAll, rAll []CycleRec
		for _, a := range cfg.Anchors {
			e, err := engine(spec(r.Balanced, seed, a))
			if err != nil {
				return Results{}, err
			}
			w, err := RandomRun(ctx, spec(r.Balanced, seed, a))
			if err != nil {
				return Results{}, err
			}
			eAll, rAll = append(eAll, e...), append(rAll, w...)
			eDist, rDist = append(eDist, dists(e)...), append(rDist, dists(w)...)
		}
		row := TRow{Seed: seed, Engine: Measure(eAll), Random: Measure(rAll)}
		counters := []*int{&res.T.WinsFindings, &res.T.WinsRelation, &res.T.WinsDiv}
		for i, win := range []bool{row.Engine.Findings > row.Random.Findings, row.Engine.Relation > row.Random.Relation, row.Engine.Diversity > row.Random.Diversity} {
			if win {
				row.Wins++
				*counters[i]++
			}
		}
		if row.All = row.Wins == 3; row.All {
			res.T.WinsAll++
		}
		res.T.Rows = append(res.T.Rows, row)
	}
	res.T.Passed = res.T.WinsAll >= need
	res.T.Curve = curve(func(i, step int) int {
		if i == 0 {
			return meanAt(eDist, step)
		}
		return meanAt(rDist, step)
	}, 2, maxLen(eDist, rDist))

	var ab, aa, bb [][]map[string]bool
	for seed := uint64(1); seed <= uint64(cfg.Seeds); seed++ {
		row := R5Row{Seed: seed}
		for _, a := range cfg.Anchors {
			var v [4][]map[string]bool
			for i, s := range []Spec{spec(r.Deepen, seed, a), spec(r.Drift, seed, a), spec(r.Deepen, seed+controlOffset, a), spec(r.Drift, seed+controlOffset, a)} {
				e, err := engine(s)
				if err != nil {
					return Results{}, err
				}
				v[i] = visitedSteps(e)
			}
			row.AB += jaccardSets(last(v[0]), last(v[1]))
			row.AA += jaccardSets(last(v[0]), last(v[2]))
			row.BB += jaccardSets(last(v[1]), last(v[3]))
			ab, aa, bb = append(ab, v[0], v[1]), append(aa, v[0], v[2]), append(bb, v[1], v[3])
		}
		n := len(cfg.Anchors)
		row.AB, row.AA, row.BB = row.AB/n, row.AA/n, row.BB/n
		if row.Pass = row.AB < row.AA && row.AB < row.BB; row.Pass {
			res.R5.Count++
		}
		res.R5.Rows = append(res.R5.Rows, row)
	}
	res.R5.Passed = res.R5.Count >= need
	steps := 0
	for _, s := range ab {
		steps = max(steps, len(s)-1)
	}
	res.R5.Curve = curve(func(i, step int) int {
		return meanPairs([][][]map[string]bool{ab, aa, bb}[i], step)
	}, 3, steps)
	return res, nil
}

// dists is, per cycle, the depth reached from the anchor after each move or
// step back. Every cycle starts at the anchor (CTO18), so each one is a series
// of its own and the curve is the mean depth at each step of a cycle.
func dists(recs []CycleRec) [][]int {
	out := make([][]int, 0, len(recs))
	for _, c := range recs {
		out = append(out, c.Dists)
	}
	return out
}

func maxLen(lists ...[][]int) int {
	n := 0
	for _, l := range lists {
		for _, x := range l {
			n = max(n, len(x))
		}
	}
	return n
}

// meanAt is the mean ×1000 of the value at step (1-based) over the runs that
// reach it, or -1 when none does.
func meanAt(runs [][]int, step int) int {
	sum, n := 0, 0
	for _, r := range runs {
		if len(r) >= step {
			sum += r[step-1]
			n++
		}
	}
	if n == 0 {
		return -1
	}
	return 1000 * sum / n
}

func curve(value func(series, step int) int, series, steps int) []Point {
	out := make([]Point, 0, steps)
	for s := 1; s <= steps; s++ {
		p := Point{Step: s}
		for i := range series {
			p.Values = append(p.Values, value(i, s))
		}
		out = append(out, p)
	}
	return out
}

// visitedSteps returns the visited set after 0, 1, 2… moves: the anchor and every node reached.
func visitedSteps(recs []CycleRec) []map[string]bool {
	cur := map[string]bool{}
	for _, c := range recs {
		cur[c.Anchor] = true
	}
	out := []map[string]bool{clone(cur)}
	for _, c := range recs {
		for _, m := range c.Moves {
			cur[m.To] = true
			out = append(out, clone(cur))
		}
	}
	return out
}

func clone(m map[string]bool) map[string]bool {
	out := make(map[string]bool, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func last(s []map[string]bool) map[string]bool { return s[len(s)-1] }

// at returns the visited set after k moves, or the final one if the run is shorter.
func at(s []map[string]bool, k int) map[string]bool { return s[min(k, len(s)-1)] }

// meanPairs is the mean Jaccard ×1000 after k moves over consecutive pairs of runs.
func meanPairs(runs [][]map[string]bool, k int) int {
	sum, n := 0, 0
	for i := 0; i+1 < len(runs); i += 2 {
		sum += jaccardSets(at(runs[i], k), at(runs[i+1], k))
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / n
}

// jaccardSets is 1000·|A∩B| / |A∪B|.
func jaccardSets(a, b map[string]bool) int {
	inter, union := 0, len(b)
	for k := range a {
		if b[k] {
			inter++
		} else {
			union++
		}
	}
	if union == 0 {
		return 1000
	}
	return 1000 * inter / union
}
