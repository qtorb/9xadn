package graph

import (
	"context"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

// Capacity conditions of a validation world (CTO20, doc 16 §4.4). They are
// measured on the world and with the random baseline only: never with the
// engine, so that the margin T needs does not depend on it.
const (
	CapMinSets      = 10  // C-a: distinct troballa class sets per anchor
	CapMaxJaccard   = 50  // C-a: class Jaccard between them and with the anchor
	CapMaxRandom    = 400 // C-b: ‰ of cycles in which the random baseline finds
	CapMaxStatic    = 100 // C-c: ‰ of nearby nodes meeting the static condition
	CapMinTraps     = 100 // C-d: ‰ of entities the gate rejects
	CapRandomSeed0  = 501 // C-b: seeds 501–530, not the 1–30 of T
	CapRandomSeeds  = 30
	CapRandomCycles = 7
	CapRandomBudget = 60
)

// AnchorCapacity is what one anchor offers.
type AnchorCapacity struct {
	Anchor     string
	Near       int // nodes the gate lets through within 1 … StepsMax−1 steps
	Static     int // of those, nodes meeting the static condition
	StaticPerM int // ‰
	Sets       int // C-a: distinct class sets, pairwise Jaccard ≤ 50, at 2 … StepsMax−1 steps
	Random     int // C-b: ‰ of the random baseline's cycles that find
	RandomRuns int
}

// CapacityReport is the result of C-a … C-d on a world.
type CapacityReport struct {
	Anchors    []AnchorCapacity
	Entities   int
	Traps      int
	TrapsPerM  int
	CA, CB, CC bool
	CD, Passed bool
}

// Capacity measures C-a … C-d on d for the anchors, with the Balanced DNA.
func Capacity(ctx context.Context, d *fixture.Data, anchors []string) (CapacityReport, error) {
	r := explore.RulesV1()
	p := explore.Derive(r.Balanced[:])
	var rep CapacityReport
	rep.CA, rep.CB, rep.CC = true, true, true

	isClass := map[string]bool{}
	for _, q := range d.Nodes() {
		o, _ := d.Peek(q)
		for _, c := range o.Classes {
			isClass[c] = true
		}
	}
	passes := func(o explore.Observation) bool { // the engine's gate and prefilter
		label := slices.ContainsFunc(r.Langs, func(l string) bool { return o.Label[l] != "" })
		banned := slices.ContainsFunc(o.Classes, func(c string) bool { return slices.Contains(r.Banned, c) })
		return label && !banned && o.InDegree <= r.CapGrau && !slices.Contains(r.Hubs, o.QID) && !slices.Contains(r.Banned, o.QID)
	}
	for _, q := range d.Nodes() {
		if isClass[q] {
			continue
		}
		rep.Entities++
		if o, _ := d.Peek(q); !passes(o) {
			rep.Traps++
		}
	}
	rep.TrapsPerM = 1000 * rep.Traps / max(1, rep.Entities)
	rep.CD = rep.TrapsPerM >= CapMinTraps

	white := func(pid string) bool {
		return slices.ContainsFunc(r.Properties, func(x explore.Property) bool { return x.PID == pid })
	}
	for _, a := range anchors {
		ao, ok := d.Peek(a)
		if !ok {
			return CapacityReport{}, ErrPhaseChanged
		}
		static := func(o explore.Observation) bool {
			desc := slices.ContainsFunc(r.Langs, func(l string) bool { return o.Desc[l] != "" })
			link := slices.ContainsFunc(r.Langs, func(l string) bool { return o.Sitelinks[l+"wiki"] != "" })
			return desc && link && jaccard(o.Classes, ao.Classes) >= p.RelMin
		}
		// Breadth-first over whitelisted edges in both directions, as served
		// (outgoing statements and the incoming index), through nodes the gate lets through.
		dist := map[string]int{a: 0}
		queue := []string{a}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			if dist[cur] >= p.StepsMax-1 {
				continue
			}
			o, _ := d.Peek(cur)
			var next []string
			for _, e := range o.Edges {
				if white(e.P) {
					next = append(next, e.Q)
				}
			}
			next = append(next, o.In...)
			for _, n := range next {
				if _, seen := dist[n]; seen {
					continue
				}
				no, ok := d.Peek(n)
				if !ok || !passes(no) {
					continue
				}
				dist[n] = dist[cur] + 1
				queue = append(queue, n)
			}
		}
		ac := AnchorCapacity{Anchor: a}
		var sets [][]string
		for _, n := range slices.Sorted(func(yield func(string) bool) {
			for k := range dist {
				if !yield(k) {
					return
				}
			}
		}) {
			if n == a {
				continue
			}
			o, _ := d.Peek(n)
			ac.Near++
			if !static(o) {
				continue
			}
			ac.Static++
			if dist[n] < r.DistMin || jaccard(o.Classes, ao.Classes) > CapMaxJaccard {
				continue
			}
			cls := uniq(o.Classes)
			if !slices.ContainsFunc(sets, func(s []string) bool { return jaccard(s, cls) > CapMaxJaccard }) {
				sets = append(sets, cls)
			}
		}
		ac.Sets = len(sets)
		ac.StaticPerM = 1000 * ac.Static / max(1, ac.Near)

		found, cycles := 0, 0
		for seed := uint64(CapRandomSeed0); seed < CapRandomSeed0+CapRandomSeeds; seed++ {
			recs, err := RandomRun(ctx, Spec{DNA: r.Balanced[:], Seed: seed, Worlds: []World{{From: 1, Data: d}},
				Anchors: []AnchorAt{{From: 1, QID: a}}, Cycles: CapRandomCycles, Budget: CapRandomBudget})
			if err != nil {
				return CapacityReport{}, err
			}
			for _, c := range recs {
				cycles++
				if c.Found {
					found++
				}
			}
			ac.RandomRuns++
		}
		ac.Random = 1000 * found / max(1, cycles)
		rep.CA = rep.CA && ac.Sets >= CapMinSets
		rep.CB = rep.CB && ac.Random <= CapMaxRandom
		rep.CC = rep.CC && ac.StaticPerM <= CapMaxStatic
		rep.Anchors = append(rep.Anchors, ac)
	}
	rep.Passed = rep.CA && rep.CB && rep.CC && rep.CD
	return rep, nil
}

// PickAnchors applies the anchor rule of the v2 recipe (doc 16 §4.5): in each
// region (a QID prefix), the lowest-QID node with description, article and at
// least 3 whitelisted outgoing statements.
func PickAnchors(d *fixture.Data, prefixes []string) []string {
	r := explore.RulesV1()
	var out []string
	for _, pre := range prefixes {
		for _, q := range d.Nodes() { // sorted by QID number within one prefix (same length)
			if !strings.HasPrefix(q, pre) {
				continue
			}
			o, _ := d.Peek(q)
			desc := slices.ContainsFunc(r.Langs, func(l string) bool { return o.Desc[l] != "" })
			link := slices.ContainsFunc(r.Langs, func(l string) bool { return o.Sitelinks[l+"wiki"] != "" })
			edges := 0
			for _, e := range o.Edges {
				if slices.ContainsFunc(r.Properties, func(x explore.Property) bool { return x.PID == e.P }) {
					edges++
				}
			}
			if desc && link && edges >= 3 {
				out = append(out, q)
				break
			}
		}
	}
	return out
}
