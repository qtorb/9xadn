package graph

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

// The twins test of the Xen's own experience (09 §5, encàrrec 03 §6). Every
// figure is VIRTUAL and SYNTHETIC: technical capability (T), not value (V).

// TwinsConfig fixes the protocol: worlds, anchors and sizes (09 §5).
type TwinsConfig struct {
	Normal, Barren   *fixture.Data // twins-v2.json and twins-v2-erm.json
	NormalHash       string        // SHA-256 of the files, to identify them
	BarrenHash       string
	AnchorR, AnchorS string // phase 1 anchor in R, phase 2 anchor in S
	Seeds            int    // 30
	Phase            int    // cycles per phase: 20
	Budget           int
	LongCycles       int // E4: 10 000
	Return           int // F5b: cycles of the return to S, per seed: 120 (CTO27)
}

// E2Row is one seed of E2: Jaccard ×1000 of the entities visited by A and B
// in phase 2, with experience (v2) and without (v2-control), and the obertura
// of each twin when phase 2 starts.
type E2Row struct {
	Seed          uint64
	Evo, Ctl      int
	OpenA, OpenB  int
	Lower, Opener bool
}

// E4Row is one seed of the return to S (F5b, CTO27).
type E4Row struct {
	Seed                uint64
	Windows, Violations int
}

// TwinsResults is twins.json: canonical, without maps.
type TwinsResults struct {
	Version     int
	Label       string
	Engine      string
	RulesHash   string // v2
	ControlHash string // v2-control
	Normal      string
	Barren      string
	Seeds       int
	Phase       int
	Budget      int
	Verified    int // engine trajectories that passed Replay and Verificar (L3)

	E1 struct {
		Pairs, Identical int
		Passed           bool
	}
	E2 struct {
		Rows                []E2Row
		MeanEvo, MeanCtl    int // ×1000
		Lower, Opener, Need int
		Passed              bool
	}
	E3 struct {
		Retouched  int // steps of phase 2 with a weight other than the DNA's
		Explained  int // with a valid chain of ajust
		FromPhase1 int // chain links whose signal is in phase 1
		Passed     bool
	}
	E4 struct {
		Cycles            int // cycles in the barren world
		Cap, Rest         int
		MaxOpen, MaxTenac int // highest tendencies seen
		MinOpen           int
		WeightsInRange    bool
		ReturnCycles      int // cycles of the return to the normal region (S), per seed
		Windows           int // runs of Cap·Repòs quiet cycles that started away from 0, all seeds
		Violations        int // such runs that did not end at 0, all seeds
		Rows              []E4Row
		WithWindow, Need  int // F5b (CTO27): seeds with at least one complete window; 25 of 30
		SignalsChecked    int // cycles whose signals the Lab recomputed and matched with the ajust
		Passed            bool
	}
	E6 struct {
		ZeroWeights bool // restaura 0 before phase 2: every score of cycle Phase+1 has the DNA weights
		ToCycle     bool // restaura Phase/2: the tendencies are those of that cycle
		Verified    bool
		Passed      bool
	}
}

func twinSpec(rules string, dna []int, seed uint64, world *fixture.Data, cfg TwinsConfig) Spec {
	return Spec{Rules: rules, DNA: dna, Seed: seed, Worlds: []World{{From: 1, Data: world}},
		Anchors: []AnchorAt{{From: 1, QID: cfg.AnchorR}, {From: cfg.Phase + 1, QID: cfg.AnchorS}},
		Cycles:  2 * cfg.Phase, Budget: cfg.Budget}
}

// Twins runs E1–E4 and E6 of 09 §5 (E5 is Experiments with rules v2). A twin's
// world is the same in both phases: A in twins-v2, B in twins-v2-erm. S is an
// island that the two files serve byte for byte, so in phase 2 both twins
// explore the same world, and no entity a twin has read ever changes
// (BUILDER40, BUILDER64).
func Twins(ctx context.Context, cfg TwinsConfig) (TwinsResults, error) {
	if cfg.Normal == nil || cfg.Barren == nil || cfg.Seeds < 1 || cfg.Phase < 1 || cfg.Budget < 1 || cfg.LongCycles < 1 || cfg.Return < 1 {
		return TwinsResults{}, errors.New("lab: invalid twins config")
	}
	if err := sameIsland(cfg); err != nil {
		return TwinsResults{}, err
	}
	r := explore.RulesV2()
	bal := r.Balanced
	dna := bal[:]
	v2, ctl := explore.RulesHashV2(), explore.RulesHashV2Control()
	res := TwinsResults{Version: 1, Label: Label, Engine: explore.EngineVersion, RulesHash: v2, ControlHash: ctl,
		Normal: cfg.NormalHash, Barren: cfg.BarrenHash, Seeds: cfg.Seeds, Phase: cfg.Phase, Budget: cfg.Budget}
	res.E2.Need = (25*cfg.Seeds + 29) / 30
	res.E3.Passed = true
	run := func(s Spec) (explore.Trajectory, explore.Store, []CycleRec, error) {
		t, store, err := Run(ctx, s)
		if err != nil {
			return explore.Trajectory{}, nil, nil, err
		}
		if err := Verify(t, store); err != nil {
			return explore.Trajectory{}, nil, nil, err
		}
		res.Verified++
		recs, err := EngineCycles(t, store)
		return t, store, recs, err
	}
	sum := [2]int{}
	for seed := uint64(1); seed <= uint64(cfg.Seeds); seed++ {
		// E1: twins in the same world in both phases give the same journal.
		a1, _, _, err := run(twinSpec(v2, dna, seed, cfg.Normal, cfg))
		if err != nil {
			return TwinsResults{}, err
		}
		a2, _, _, err := run(twinSpec(v2, dna, seed, cfg.Normal, cfg))
		if err != nil {
			return TwinsResults{}, err
		}
		x, _ := explore.Encode(a1)
		y, _ := explore.Encode(a2)
		res.E1.Pairs++
		if string(x) == string(y) {
			res.E1.Identical++
		}
		// E2: A in the normal world, B in the barren one, then both in S.
		row := E2Row{Seed: seed}
		for i, rules := range []string{v2, ctl} {
			_, _, recA, err := run(twinSpec(rules, dna, seed, cfg.Normal, cfg))
			if err != nil {
				return TwinsResults{}, err
			}
			tB, _, recB, err := run(twinSpec(rules, dna, seed, cfg.Barren, cfg))
			if err != nil {
				return TwinsResults{}, err
			}
			j := jaccardSets(phase2Visited(recA, cfg), phase2Visited(recB, cfg))
			if i == 0 {
				row.Evo = j
				row.OpenA, row.OpenB = tendAt(recA, cfg.Phase+1)[0], tendAt(recB, cfg.Phase+1)[0]
				// E3: every retouched weight of phase 2 is explained.
				ret, exp, early := explain(tB, cfg.Phase)
				res.E3.Retouched += ret
				res.E3.Explained += exp
				res.E3.FromPhase1 += early
				res.E3.Passed = res.E3.Passed && ret == exp
			} else {
				row.Ctl = j
			}
		}
		row.Lower, row.Opener = row.Evo < row.Ctl, row.OpenB > row.OpenA
		sum[0] += row.Evo
		sum[1] += row.Ctl
		res.E2.Rows = append(res.E2.Rows, row)
		if row.Lower {
			res.E2.Lower++
		}
		if row.Opener {
			res.E2.Opener++
		}
	}
	res.E1.Passed = res.E1.Identical == res.E1.Pairs
	res.E2.MeanEvo, res.E2.MeanCtl = sum[0]/cfg.Seeds, sum[1]/cfg.Seeds
	res.E2.Passed = res.E2.MeanEvo <= res.E2.MeanCtl-150 && res.E2.Lower >= res.E2.Need && res.E2.Opener >= res.E2.Need
	res.E3.Passed = res.E3.Passed && res.E3.Retouched > 0

	if err := bounded(ctx, &res, cfg, dna); err != nil {
		return TwinsResults{}, err
	}
	res.E4.Need, res.E4.ReturnCycles = res.E2.Need, cfg.Return
	for seed := uint64(1); seed <= uint64(cfg.Seeds); seed++ {
		w, v := res.E4.Windows, res.E4.Violations
		if err := homeostasis(&res, cfg, dna, seed, run); err != nil {
			return TwinsResults{}, err
		}
		row := E4Row{Seed: seed, Windows: res.E4.Windows - w, Violations: res.E4.Violations - v}
		res.E4.Rows = append(res.E4.Rows, row)
		if row.Windows > 0 {
			res.E4.WithWindow++
		}
	}
	// F5 = F5b in the Lab (CTO27): bounds kept, no violation, and a complete
	// window in at least 25 of 30 seeds. F5a is TestExperienceRule.
	res.E4.Passed = res.E4.MaxOpen <= res.E4.Cap && res.E4.MinOpen >= -res.E4.Cap && res.E4.MaxTenac <= res.E4.Cap &&
		res.E4.WeightsInRange && res.E4.Violations == 0 && res.E4.WithWindow >= res.E4.Need

	// E6: restaura at the start of phase 2.
	zero := twinSpec(v2, dna, 1, cfg.Barren, cfg)
	zero.Restores = []RestoreAt{{Before: cfg.Phase + 1, Cycle: 0}}
	tz, _, recZ, err := run(zero)
	if err != nil {
		return TwinsResults{}, err
	}
	p := explore.Derive(dna)
	res.E6.ZeroWeights = true
	for _, e := range tz.Events {
		if e.Cycle == cfg.Phase+1 && e.Score != nil && (e.Score.WNov != p.WNov || e.Score.WRel != p.WRel) {
			res.E6.ZeroWeights = false
		}
	}
	res.E6.ZeroWeights = res.E6.ZeroWeights && tendAt(recZ, cfg.Phase+1) == [2]int{}
	half := twinSpec(v2, dna, 1, cfg.Barren, cfg)
	half.Restores = []RestoreAt{{Before: cfg.Phase + 1, Cycle: cfg.Phase / 2}}
	_, _, recH, err := run(half)
	if err != nil {
		return TwinsResults{}, err
	}
	res.E6.ToCycle = tendAt(recH, cfg.Phase+1) == tendAfter(recH, cfg.Phase/2)
	res.E6.Verified = true // both passed Verify in run
	res.E6.Passed = res.E6.ZeroWeights && res.E6.ToCycle && res.E6.Verified
	return res, nil
}

// sameIsland checks that the two worlds serve region S identically, so that
// phase 2 is the same world for both twins.
func sameIsland(cfg TwinsConfig) error {
	if !slices.Equal(cfg.Normal.Nodes(), cfg.Barren.Nodes()) {
		return errors.New("lab: the twins worlds do not have the same nodes")
	}
	island := region(cfg.Normal, cfg.AnchorS)
	if slices.Contains(island, cfg.AnchorR) || !slices.Equal(island, region(cfg.Barren, cfg.AnchorS)) {
		return errors.New("lab: S is not an island apart from R")
	}
	for _, q := range island {
		a, _ := cfg.Normal.Peek(q)
		b, _ := cfg.Barren.Peek(q)
		if explore.ObsHash(a) != explore.ObsHash(b) {
			return errors.New("lab: region S differs between the twins worlds")
		}
	}
	return nil
}

// region lists the nodes reachable from q by whitelisted statements, both ways.
func region(d *fixture.Data, q string) []string {
	seen := map[string]bool{q: true}
	for queue := []string{q}; len(queue) > 0; queue = queue[1:] {
		o, _ := d.Peek(queue[0])
		next := slices.Clone(o.In)
		for _, e := range o.Edges {
			next = append(next, e.Q)
		}
		for _, n := range next {
			if _, ok := d.Peek(n); ok && !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// phase2Visited is the anchor of phase 2 and every node reached in it.
func phase2Visited(recs []CycleRec, cfg TwinsConfig) map[string]bool {
	out := map[string]bool{cfg.AnchorS: true}
	for _, c := range recs {
		if c.Cycle > cfg.Phase {
			for _, m := range c.Moves {
				out[m.To] = true
			}
		}
	}
	return out
}

// tendAt is the tendencies in force during cycle c.
func tendAt(recs []CycleRec, c int) [2]int {
	for _, r := range recs {
		if r.Cycle == c {
			return r.Tend
		}
	}
	return [2]int{}
}

// tendAfter is the tendencies when cycle c closed, after its ajust.
func tendAfter(recs []CycleRec, c int) [2]int {
	for _, r := range recs {
		if r.Cycle == c {
			v := r.Tend
			for _, a := range r.Adjusts {
				v[slices.Index([]string{explore.AxisOpenness, explore.AxisTenacity}, a.Axis)] = a.Value
			}
			return v
		}
	}
	return [2]int{}
}

// explain is E3 on one trajectory: the steps of phase 2 whose weights differ
// from the DNA, those with a chain of ajust that adds up to the tendency and
// whose links point to an event of their own cycle of the kind the signal
// names, and the links whose signal is in phase 1.
func explain(t explore.Trajectory, phase int) (retouched, explained, early int) {
	r, _, _ := explore.RulesByHash(t.Engine.RulesHash)
	dna := explore.Derive(t.DNA)
	bySeq := map[int]explore.Event{}
	for _, e := range t.Events {
		bySeq[e.Seq] = e
	}
	kinds := map[string][]string{
		explore.SignalDrought: {explore.KindNothing}, explore.SignalRepeated: {explore.KindFinding}, explore.SignalFar: {explore.KindFinding},
		explore.SignalDeadEnd: {explore.KindBack}, explore.SignalRest: {explore.KindFinding, explore.KindNothing},
	}
	chains := explore.Chains(t)
	for _, e := range t.Events {
		if e.Cycle <= phase || e.Score == nil {
			continue
		}
		if e.Score.WNov == dna.WNov && e.Score.WRel == dna.WRel {
			continue
		}
		retouched++
		c, ok, links, tend := chains[e.Seq], true, 0, [2]int{}
		for a := range 2 {
			for _, adj := range c[a] {
				tend[a] += adj.Delta
				ref, found := bySeq[adj.Ref]
				ok = ok && found && ref.Cycle == adj.Cycle && slices.Contains(kinds[adj.Signal], ref.Kind)
				if adj.Cycle <= phase {
					links++
				}
			}
		}
		p := explore.Effective(t.DNA, r, tend[0], tend[1])
		if ok && len(c[0]) > 0 && p.WNov == e.Score.WNov && p.WRel == e.Score.WRel {
			explained++
			early += links
		}
	}
	return retouched, explained, early
}

// bounded is the first half of E4: LongCycles cycles of twin B in the barren
// world, driven on one State (a journal that long would pass MaxEvents), with
// the tendencies and the weights checked after every cycle.
func bounded(ctx context.Context, res *TwinsResults, cfg TwinsConfig, dna []int) error {
	r := explore.RulesV2()
	res.E4.Cap, res.E4.Rest = explore.Bounds(dna, r.Experiencia)
	res.E4.WeightsInRange = true
	t, err := explore.CreateWith(LabXen, 1, dna, explore.RulesHashV2())
	if err != nil {
		return err
	}
	t.Anchors = []explore.Anchor{{Seq: 1, Text: "àncora del Lab (sintètica)", QID: cfg.AnchorR, By: "curator"}}
	s, err := explore.Replay(t, explore.Store{})
	if err != nil {
		return err
	}
	g := &fixture.Graph{D: cfg.Barren}
	in := func(v int, f explore.Formula) bool { return v >= f.Base && v <= f.Base+f.Mul }
	for c := 1; c <= cfg.LongCycles; c++ {
		if s, err = cycleOn(ctx, s, g, c, cfg.Budget); err != nil {
			return err
		}
		res.E4.Cycles++
		res.E4.MaxOpen, res.E4.MinOpen = max(res.E4.MaxOpen, s.Openness), min(res.E4.MinOpen, s.Openness)
		res.E4.MaxTenac = max(res.E4.MaxTenac, s.Tenacity)
		p := s.Params()
		if !in(p.WNov, r.WNov) || !in(p.WRel, r.WRel) || !in(p.StepMin, r.StepMin) || s.Tenacity < 0 {
			res.E4.WeightsInRange = false
		}
	}
	return nil
}

// cycleOn runs one cycle on a State with the fixture graph, as app.Cicle does,
// without a journal.
func cycleOn(ctx context.Context, s explore.State, g *fixture.Graph, c, budget int) (explore.State, error) {
	r := explore.RulesV1()
	s, err := explore.Begin(s, c, c, budget)
	if err != nil {
		return s, err
	}
	used := 0
	for {
		if err := ctx.Err(); err != nil {
			return s, err
		}
		var d explore.Decision
		need := explore.Need(s)
		switch {
		case need.Empty():
			s, d = explore.Step(s, nil, 0)
		case used+r.CallMax > budget:
			s, d = explore.OutOfBudget(s)
		default:
			ask := explore.Request{Read: need.Read[:min(len(need.Read), r.BatchMax)], Expand: need.Expand}
			obs, req, err := g.Observe(ctx, ask.Read, ask.Expand)
			used += req
			if err != nil {
				s, d = explore.Failure(s, ask.QIDs()[0], "font sintètica")
			} else {
				s, d = explore.Step(s, obs, req)
			}
		}
		if d.Err != nil {
			return s, d.Err
		}
		if d.Done {
			return s, nil
		}
	}
}

// homeostasis is the second half of E4: twin B in barren R until its
// tendencies are high, then in the normal island S. The Lab recomputes every
// cycle's signals on its own (09 §1.1), checks them against the ajust the
// engine wrote, and checks that a tendency away from 0 is back at 0 after
// Cap·Repòs cycles in a row without a signal on its axis.
func homeostasis(res *TwinsResults, cfg TwinsConfig, dna []int, seed uint64, run func(Spec) (explore.Trajectory, explore.Store, []CycleRec, error)) error {
	s := twinSpec(explore.RulesHashV2(), dna, seed, cfg.Barren, cfg)
	s.Cycles = cfg.Phase + cfg.Return
	_, store, recs, err := run(s)
	if err != nil {
		return err
	}
	known := map[string]explore.Observation{}
	for _, o := range store {
		known[o.QID] = o
	}
	p := explore.Derive(dna)
	e := explore.RulesV2().Experiencia
	limit := res.E4.Cap * res.E4.Rest
	var finds []string
	quiet := [2]int{}
	start := [2]int{}
	drought := 0 // the sequera run (CTO26), recomputed on its own
	for _, c := range recs {
		neutral := c.Close == explore.KindFailure || (c.Close == explore.KindNothing && c.Reason == explore.ReasonBudget)
		after := tendAfter(recs, c.Cycle)
		var sig [2]int // +1 / −1 signal, 2 = signals that cancel, 0 none
		switch {
		case neutral:
		case c.Close == explore.KindNothing:
			if drought++; drought%res.E4.Rest == 0 {
				sig[0] = 1
			}
		case c.Close == explore.KindFinding:
			drought = 0
			rep := slices.ContainsFunc(finds[max(0, len(finds)-e.RepeatWindow):], func(f string) bool {
				return jaccard(known[c.FindTo].Classes, known[f].Classes) >= e.RepeatJaccard
			})
			far := c.FindRel < p.RelMin+e.FarMargin
			sig[0] = map[[2]bool]int{{true, false}: 1, {false, true}: -1, {true, true}: 2}[[2]bool{rep, far}]
		}
		if c.Close == explore.KindFinding {
			finds = append(finds, c.FindTo)
		}
		if !neutral && c.Backs >= p.BacksMax {
			sig[1] = 1
		}
		// The ajust the engine wrote must be the ones these signals give.
		for a := range 2 {
			moved := after[a] - c.Tend[a]
			lo, hi := -res.E4.Cap, res.E4.Cap
			if a == 1 {
				lo = 0
			}
			switch {
			case neutral && moved != 0, sig[a] == 2 && moved != 0:
				return errors.New("lab: the engine moved a tendency without a signal")
			case (sig[a] == 1 || sig[a] == -1) && c.Tend[a]+sig[a] >= lo && c.Tend[a]+sig[a] <= hi && moved != sig[a]:
				return errors.New("lab: the engine did not follow a signal")
			}
			if neutral {
				continue
			}
			if sig[a] != 0 {
				quiet[a] = 0
				continue
			}
			if quiet[a] == 0 {
				start[a] = c.Tend[a]
			}
			if quiet[a]++; quiet[a] == limit && start[a] != 0 {
				res.E4.Windows++
				if after[a] != 0 {
					res.E4.Violations++
				}
			}
		}
		res.E4.SignalsChecked++
	}
	return nil
}

// Summary reports the criteria of encàrrec 03 that the twins measure:
// F2 = E1, F3 = E2, F4 = E3, F5 = E4 and F7 = E6.
func (r TwinsResults) Summary() string {
	st := func(ok bool) string {
		if ok {
			return "passed"
		}
		return "failed"
	}
	return Label + " · F2 " + st(r.E1.Passed) + " · F3 " + st(r.E2.Passed) + " · F4 " + st(r.E3.Passed) +
		" · F5 " + st(r.E4.Passed) + " · F7 " + st(r.E6.Passed)
}
