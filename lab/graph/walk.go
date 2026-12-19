package graph

import (
	"cmp"
	"context"
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/qtorb/9xadn/explore"
)

// Move is one step of a walk, with the score the engine's formula gives it.
type Move struct {
	From, To, Via string
	Dir           int8
	Group         string
	Score         explore.Score
}

// CycleRec is what the metrics read from one cycle, for the engine and for
// the random walk alike.
type CycleRec struct {
	Cycle  int
	Anchor string
	Moves  []Move
	Found  bool  // the last move met the troballa condition
	Dists  []int // depth of the path in this cycle (from the anchor, CTO18) after each move or step back

	// Engine cycles only.
	Tend     [2]int          // obertura and tenacitat in force during the cycle
	Close    string          // kind of the event that closed the cycle
	Reason   string          // its reason, for sense_troballa
	Backs    int             // torna in the cycle
	FindTo   string          // the troballa, if any
	FindRel  int             // its relation with the anchor
	Adjusts  []explore.Event // ajust written when the cycle closed
	Requests int
}

// hop is one node of the tracked path.
type hop struct{ q, via string }

// tracker follows a path with the engine's own bookkeeping (path, visited,
// abandoned) and evaluates moves with the engine's formulas, read from the
// exported rule table. It lives in the Lab so that the engine is not changed;
// TestTrackerMatchesEngine checks that it gives the engine's exact scores and
// troballa decisions.
type tracker struct {
	r       explore.Rules
	dna     []int
	p       explore.Params // weights in force: the DNA plus the experience (rules v2)
	tend    [2]int         // obertura, tenacitat in force
	hist    map[int][2]int // closed cycle → tendencies after its ajust
	langs   []string
	known   func(string) (explore.Observation, bool)
	anchor  string
	anchors []string // anchors activated so far
	found   []string // troballes so far; with the anchors, the base of novelty (CTO19)
	path    []hop
	visited map[string]bool
	dead    map[string]bool
}

func newTracker(dna []int, r explore.Rules, known func(string) (explore.Observation, bool)) *tracker {
	return &tracker{r: r, dna: dna, p: explore.Derive(dna), hist: map[int][2]int{}, langs: r.Langs, known: known, visited: map[string]bool{}, dead: map[string]bool{}}
}

// setTend sets the tendencies in force and the weights they give (BUILDER36:
// the same rule as the engine, explore.Effective).
func (k *tracker) setTend(v [2]int) {
	k.tend = v
	k.p = explore.Effective(k.dna, k.r, v[0], v[1])
}

// setAnchor activates a new anchor; visited and abandoned nodes stay, as in
// the engine.
func (k *tracker) setAnchor(q string) {
	k.anchor = q
	k.anchors = append(k.anchors, q)
	k.visited[q] = true
}

// startCycle puts the path back at the active anchor (CTO18), as the engine
// does when a cycle opens.
func (k *tracker) startCycle() { k.path = []hop{{q: k.anchor}} }

// nearest is the engine's novelty base (CTO19): the highest class Jaccard with
// the anchors and the troballes, not with every node walked through.
func (k *tracker) nearest(classes []string) int {
	near := 0
	for _, q := range slices.Concat(k.anchors, k.found) {
		o, _ := k.known(q)
		near = max(near, jaccard(classes, o.Classes))
	}
	return near
}

func (k *tracker) top() string { return k.path[len(k.path)-1].q }

func (k *tracker) onPath(q string) bool {
	return slices.ContainsFunc(k.path, func(h hop) bool { return h.q == q })
}

func (k *tracker) property(pid string) (explore.Property, bool) {
	i := slices.IndexFunc(k.r.Properties, func(p explore.Property) bool { return p.PID == pid })
	if i < 0 {
		return explore.Property{}, false
	}
	return k.r.Properties[i], true
}

// prefilter is the engine's veto before reading a target.
func (k *tracker) prefilter(cur, q string) bool {
	return q != cur && !k.onPath(q) && !k.dead[q] && !slices.Contains(k.r.Hubs, q) && !slices.Contains(k.r.Banned, q)
}

// targets are the QIDs that must be known to list the candidates of cur.
func (k *tracker) targets(cur explore.Observation) []string {
	var out []string
	for _, e := range cur.Edges {
		if _, ok := k.property(e.P); ok && k.prefilter(cur.QID, e.Q) {
			out = append(out, e.Q)
		}
	}
	for _, q := range cur.In {
		if k.prefilter(cur.QID, q) {
			out = append(out, q)
		}
	}
	return out
}

// gate is the engine's quality gate on a read candidate.
func (k *tracker) gate(o explore.Observation) bool {
	label := slices.ContainsFunc(k.langs, func(l string) bool { return o.Label[l] != "" })
	banned := slices.ContainsFunc(o.Classes, func(c string) bool { return slices.Contains(k.r.Banned, c) })
	return label && o.Wikis <= k.r.WikisCap && !banned
}

// candidates lists the moves out of the current node that pass the gate, by
// edge (target, property, direction), as the engine does.
func (k *tracker) candidates() []Move {
	cur, _ := k.known(k.top())
	type key struct {
		q, pid string
		dir    int8
	}
	seen := map[key]bool{}
	var out []Move
	add := func(q, pid string, dir int8) {
		prop, ok := k.property(pid)
		if !ok || seen[key{q, pid, dir}] {
			return
		}
		seen[key{q, pid, dir}] = true
		o, ok := k.known(q)
		if !ok || !k.gate(o) {
			return
		}
		out = append(out, Move{From: cur.QID, To: q, Via: pid, Dir: dir, Group: prop.Group, Score: k.score(o, prop)})
	}
	for _, e := range cur.Edges {
		if k.prefilter(cur.QID, e.Q) {
			add(e.Q, e.P, 1)
		}
	}
	for _, q := range cur.In {
		if !k.prefilter(cur.QID, q) {
			continue
		}
		if src, ok := k.known(q); ok {
			for _, e := range src.Edges {
				if e.Q == cur.QID {
					add(q, e.P, -1)
				}
			}
		}
	}
	return out
}

func jaccard(a, b []string) int {
	a, b = uniq(a), uniq(b)
	inter := 0
	for _, x := range a {
		if slices.Contains(b, x) {
			inter++
		}
	}
	return explore.Scale * inter / max(1, len(a)+len(b)-inter)
}

func uniq(list []string) []string {
	out := slices.Clone(list)
	slices.Sort(out)
	return slices.Compact(out)
}

// score is the engine's formula (02 §3.3) for moving to o by prop.
func (k *tracker) score(o explore.Observation, prop explore.Property) explore.Score {
	p := k.p
	anchor, _ := k.known(k.anchor)
	cur, _ := k.known(k.top())
	sc := explore.Score{WRel: p.WRel, WNov: p.WNov, WStr: p.WStr, WPref: p.WPref, WCont: p.WCont, WRep: p.WRep, WHub: p.WHub, RelSat: p.RelSat}
	sc.Rel = jaccard(o.Classes, anchor.Classes)
	if !k.visited[o.QID] {
		sc.Nov = explore.Scale - k.nearest(o.Classes)
	}
	sc.Str = prop.Weight
	if slices.ContainsFunc(o.Classes, func(c string) bool { return slices.Contains(cur.Classes, c) }) {
		sc.Cont = explore.Scale
	}
	steps := k.path[1:]
	for _, h := range steps[max(0, len(steps)-k.r.RepWindow):] {
		if q, _ := k.property(h.via); q.Group == prop.Group {
			sc.Rep += k.r.RepUnit
		}
	}
	sc.Rep = min(explore.Scale, sc.Rep)
	sc.Hub = min(explore.Scale, explore.Scale*o.Wikis/k.r.WikisCap) // Pref stays 0: the Lab gives no feedback (CTO35)
	sc.Total = sc.Sum()
	return sc
}

// move applies m and says whether the node reached meets the troballa
// condition of the rules (depth, thresholds, description and article).
func (k *tracker) move(m Move) bool {
	k.path = append(k.path, hop{q: m.To, via: m.Via})
	k.visited[m.To] = true
	o, _ := k.known(m.To)
	desc := slices.ContainsFunc(k.langs, func(l string) bool { return o.Desc[l] != "" })
	link := slices.ContainsFunc(k.langs, func(l string) bool { return o.Sitelinks[l+"wiki"] != "" })
	return len(k.path)-1 >= k.r.DistMin && m.Score.Total >= k.p.FindMin && m.Score.Nov >= k.p.NovMin && m.Score.Rel >= k.p.RelMin && desc && link
}

// back abandons the top of the path and returns to node index i.
func (k *tracker) back(i int) {
	k.dead[k.top()] = true
	k.path = k.path[:i+1]
}

// EngineCycles reads the cycles of an engine trajectory with the tracker. It
// fails if the tracker does not give the engine's exact scores, so that the
// metrics of the engine and of the random walk come from the same formula.
func EngineCycles(t explore.Trajectory, store explore.Store) ([]CycleRec, error) {
	// known follows the journal as Replay does: each event's observations
	// arrive before it is applied, and an expansion replaces a read, never the
	// reverse (CTO33). A read and an expansion of one entity can differ (real
	// data read at two moments, or an entity left out of a recorded sample).
	known := map[string]explore.Observation{}
	rules, _, ok := explore.RulesByHash(t.Engine.RulesHash)
	if !ok {
		return nil, errTracker(0)
	}
	k := newTracker(t.DNA, rules, func(q string) (explore.Observation, bool) { o, ok := known[q]; return o, ok })
	var out []CycleRec
	anchor := 0
	for _, e := range t.Events {
		for _, h := range e.Obs {
			if o, ok := store[h]; ok && (!known[o.QID].Expanded || o.Expanded) {
				known[o.QID] = o
			}
		}
		if e.Kind == explore.KindRestore {
			k.setTend(k.hist[e.Ref]) // Ref 0: zero
			continue
		}
		if e.Cycle == 0 {
			continue
		}
		if len(out) == 0 || out[len(out)-1].Cycle != e.Cycle {
			if anchor < len(t.Anchors) && t.Anchors[anchor].Seq <= e.Seq {
				k.setAnchor(t.Anchors[anchor].QID)
				anchor++
			}
			k.startCycle()
			out = append(out, CycleRec{Cycle: e.Cycle, Anchor: k.anchor, Tend: k.tend})
		}
		c := &out[len(out)-1]
		k.hist[e.Cycle] = k.tend
		for _, r := range e.Req {
			c.Requests += r
		}
		switch e.Kind {
		case explore.KindStep:
			prop, _ := k.property(e.Via)
			o := known[e.To]
			m := Move{From: e.From, To: e.To, Via: e.Via, Dir: e.Dir, Group: prop.Group, Score: k.score(o, prop)}
			if e.Score == nil || m.Score != *e.Score {
				return nil, errTracker(e.Seq)
			}
			c.Moves = append(c.Moves, m)
			c.Found = k.move(m)
			c.Dists = append(c.Dists, len(k.path)-1)
		case explore.KindBack:
			i := slices.IndexFunc(k.path, func(h hop) bool { return h.q == e.To })
			if i < 0 {
				return nil, errTracker(e.Seq)
			}
			k.back(i)
			c.Dists = append(c.Dists, len(k.path)-1)
			c.Backs++
		case explore.KindFinding:
			if !c.Found || e.To != k.top() {
				return nil, errTracker(e.Seq)
			}
			k.found = append(k.found, e.To)
			c.Close, c.FindTo, c.FindRel = e.Kind, e.To, e.Score.Rel
		case explore.KindNothing, explore.KindFailure:
			c.Close, c.Reason = e.Kind, e.Reason
		case explore.KindAdjust:
			v := k.tend
			v[slices.Index([]string{explore.AxisOpenness, explore.AxisTenacity}, e.Axis)] = e.Value
			k.setTend(v)
			k.hist[e.Cycle] = v
			c.Adjusts = append(c.Adjusts, e)
		}
	}
	// A cycle whose last move met the condition must have ended in a troballa, and vice versa.
	for _, e := range t.Events {
		if e.Kind == explore.KindNothing || e.Kind == explore.KindFailure {
			for i := range out {
				if out[i].Cycle == e.Cycle && out[i].Found {
					return nil, errTracker(e.Seq)
				}
			}
		}
	}
	return out, nil
}

type trackerError int

func (e trackerError) Error() string { return "lab: tracker disagrees with the engine" }
func errTracker(seq int) error       { return trackerError(seq) }

// RandomRun is the random baseline (encàrrec 04 §2): a uniform walk over the
// same whitelisted edges, with the same gate, the same steps and backs per
// cycle, the same request budget and cost per call, and PCG seeded with the
// spec's Seed. It records what it does as CycleRec, never as a Trajectory.
func RandomRun(ctx context.Context, s Spec) ([]CycleRec, error) {
	if err := s.check(); err != nil {
		return nil, err
	}
	r := explore.RulesV1()
	known := map[string]explore.Observation{}
	k := newTracker(s.DNA, explore.RulesV1(), func(q string) (explore.Observation, bool) { o, ok := known[q]; return o, ok })
	rng := rand.New(rand.NewPCG(s.Seed, 0x6c6162)) // "lab"
	var out []CycleRec
	next := 0
	for c := 1; c <= s.Cycles; c++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if d, ok := s.opens(c); ok {
			if err := unchanged(d, slices.Collect(maps.Values(known))); err != nil {
				return nil, err
			}
		}
		if next < len(s.Anchors) && s.Anchors[next].From == c {
			k.setAnchor(s.Anchors[next].QID)
			next++
		}
		k.startCycle()
		g := s.graphAt(c)
		rec := CycleRec{Cycle: c, Anchor: k.anchor}
		used := 0
		// read fetches unknown QIDs in batches; false means the budget or the source stopped the cycle.
		read := func(qs []string) bool {
			var need []string
			for _, q := range qs {
				if _, ok := known[q]; !ok && !slices.Contains(need, q) {
					need = append(need, q)
				}
			}
			slices.SortFunc(need, func(a, b string) int { return cmp.Or(cmp.Compare(len(a), len(b)), cmp.Compare(a, b)) })
			for len(need) > 0 {
				if used+r.CallMax > s.Budget {
					return false
				}
				ask := need[:min(len(need), r.BatchMax)]
				obs, req, err := g.Observe(ctx, ask, "")
				used += max(0, req)
				rec.Requests += max(0, req)
				if err != nil || len(obs) != len(ask) {
					return false
				}
				for _, o := range obs {
					known[o.QID] = o
				}
				need = need[len(ask):]
			}
			return true
		}
		// expand asks for the incoming links of q, one call each, as the engine (CTO33).
		expand := func(q string) bool {
			if known[q].Expanded {
				return true
			}
			if used+r.CallMax > s.Budget {
				return false
			}
			obs, req, err := g.Observe(ctx, nil, q)
			used += max(0, req)
			rec.Requests += max(0, req)
			if err != nil || len(obs) != 1 {
				return false
			}
			known[q] = obs[0]
			return true
		}
		steps, backs := 0, 0
		for steps < k.p.StepsMax {
			if !expand(k.anchor) || !expand(k.top()) {
				break
			}
			cur := known[k.top()]
			if !read(k.targets(cur)) {
				break
			}
			cands := k.candidates()
			if len(cands) == 0 {
				if backs >= k.p.BacksMax || len(k.path) == 1 {
					break
				}
				k.back(len(k.path) - 2)
				backs++
				rec.Dists = append(rec.Dists, len(k.path)-1)
				continue
			}
			slices.SortFunc(cands, func(a, b Move) int {
				return cmp.Or(cmp.Compare(len(a.To), len(b.To)), cmp.Compare(a.To, b.To), cmp.Compare(a.Via, b.Via), cmp.Compare(a.Dir, b.Dir))
			})
			m := cands[rng.IntN(len(cands))]
			rec.Moves = append(rec.Moves, m)
			rec.Found = k.move(m)
			rec.Dists = append(rec.Dists, len(k.path)-1)
			steps++
			if rec.Found {
				k.found = append(k.found, m.To)
				break
			}
		}
		out = append(out, rec)
	}
	return out, nil
}
