package explore

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode/utf8"
)

// Every weight, threshold and limit used here comes from Rules (rules.go).

// Cycle runs one exploration cycle and returns the trajectory with the new
// events appended. The input is not modified. Source problems never produce an
// error: they end the cycle with font_fallida. An error means the trajectory or
// the parameters are invalid.
func Cycle(t Trajectory, src Source, day, cycle, budget int) (Trajectory, error) {
	r := v1
	s, err := Replay(t)
	if err != nil {
		return Trajectory{}, err
	}
	if src == nil || day < s.LastDay || day > maxDay || cycle <= s.LastCycle || budget < 1 || budget > r.MaxBudget {
		return Trajectory{}, errors.New("invalid cycle parameters")
	}
	c := &run{
		r: r, t: t, s: s, src: src, day: day, cycle: cycle, budget: budget,
		w: weights(r, t.DNA), cache: map[string]Observation{}, hash: map[string]string{},
		seen: map[string]bool{}, unchosen: map[string]Score{}, stepped: map[string]bool{},
	}
	c.explore()
	out := t
	out.DNA = slices.Clone(t.DNA)
	out.Anchors = slices.Clone(t.Anchors)
	out.Engine.Langs = slices.Clone(t.Engine.Langs)
	out.Events = append(slices.Clip(slices.Clone(t.Events)), c.events...)
	if _, err := Replay(out); err != nil {
		return Trajectory{}, errors.New("engine produced an invalid journal: " + err.Error())
	}
	return out, nil
}

type run struct {
	r                  Rules
	t                  Trajectory
	s                  State
	src                Source
	day, cycle, budget int
	calls              int
	w                  Score
	cache              map[string]Observation
	hash               map[string]string
	seen               map[string]bool  // classes of the path nodes observed in this cycle
	unchosen           map[string]Score // candidates that passed the gate and were not taken
	stepped            map[string]bool
	events             []Event
	done               bool
}

type cand struct {
	q, via string
	dir    int8
	str    int
	group  string
	score  Score
	obs    Observation
}

func (c *run) explore() {
	anchor, ok := c.fetch(c.s.Anchor.QID)
	if !ok {
		return
	}
	steps := 0
	for {
		cur, ok := c.fetch(c.top().QID)
		if !ok {
			return
		}
		for _, k := range cur.Classes {
			c.seen[k] = true
		}
		if steps >= c.r.MaxSteps {
			c.nothing(ReasonSteps)
			return
		}
		cands, used, ok := c.candidates(cur, anchor)
		if !ok {
			return
		}
		best, ties := c.choose(cands)
		if best == nil {
			rest := c.s.Path[:len(c.s.Path)-1]
			if len(rest) == 0 {
				c.nothing(ReasonNoCands)
				return
			}
			c.emit(Event{Kind: KindBack, From: cur.QID, To: rest[len(rest)-1].QID})
			c.s.Dead[cur.QID] = true
			c.s.Path = rest
			steps++
			continue
		}
		sc := best.score
		seq := c.emit(Event{Kind: KindStep, From: cur.QID, To: best.q, Via: best.via, Dir: best.dir, Score: &sc, Cands: len(cands), Ties: ties, Obs: used})
		c.s.Path = append(c.s.Path, PathStep{QID: best.q, Via: best.via, Seq: seq})
		c.s.Visited[best.q] = true
		c.stepped[best.q] = true
		steps++
		if c.isFinding(best) {
			fs := best.score
			c.emit(Event{Kind: KindFinding, From: c.s.Anchor.QID, To: best.q, Score: &fs, Path: pathSeqs(c.s.Path),
				Reason: ReasonFindingHit, Obs: sortedSet(c.hash[best.q], c.hash[anchor.QID])})
			return
		}
	}
}

// candidates applies the gate and scores every whitelisted neighbour of cur.
func (c *run) candidates(cur, anchor Observation) ([]cand, []string, bool) {
	byTarget := map[string]cand{}
	for _, e := range cur.Edges {
		p, ok := c.r.property(e.P)
		if !ok || onPath(c.s.Path, e.Q) || c.s.Dead[e.Q] || contains(c.r.Hubs, e.Q) || contains(c.r.Banned, e.Q) {
			continue
		}
		n := cand{q: e.Q, via: e.P, dir: e.Dir, str: p.Weight, group: p.Group}
		if old, ok := byTarget[e.Q]; ok && !better(n, old) {
			continue
		}
		byTarget[e.Q] = n
	}
	targets := make([]string, 0, len(byTarget))
	for q := range byTarget {
		targets = append(targets, q)
	}
	slices.Sort(targets) // never depend on map order
	used := []string{c.hash[cur.QID], c.hash[anchor.QID]}
	var out []cand
	for _, q := range targets {
		o, ok := c.fetch(q)
		if !ok {
			return nil, nil, false
		}
		used = append(used, c.hash[q])
		if !hasAny(o.Label, c.t.Engine.Langs, "") || o.InDegree > c.r.MaxDegree || slices.ContainsFunc(o.Classes, func(k string) bool { return contains(c.r.Banned, k) }) {
			continue
		}
		n := byTarget[q]
		n.obs = o
		n.score = c.score(n, o, anchor)
		out = append(out, n)
	}
	return out, sortedSet(used...), true
}

func better(a, b cand) bool {
	if a.str != b.str {
		return a.str > b.str
	}
	if a.via != b.via {
		return a.via < b.via
	}
	return a.dir > b.dir
}

func (c *run) score(n cand, o, anchor Observation) Score {
	r := c.r
	s := c.w
	shared := 0
	for _, k := range uniq(o.Classes) {
		if contains(anchor.Classes, k) {
			shared++
		}
	}
	if contains(anchor.Classes, o.QID) || contains(o.Classes, anchor.QID) {
		shared++
	}
	s.Rel = min(r.Scale, shared*r.RelUnit)
	if c.s.Visited[o.QID] {
		s.Nov = r.NovVisited
	} else {
		known := 0
		for _, k := range uniq(o.Classes) {
			if c.seen[k] {
				known++
			}
		}
		s.Nov = max(0, r.Scale-known*r.NovPenalty)
	}
	s.Str = n.str
	rep := 0
	for _, p := range c.s.Path[1:] {
		if q, _ := r.property(p.Via); q.Group == n.group {
			rep++
		}
	}
	s.Rep = min(r.Scale, rep*r.RepUnit)
	s.Hub = min(r.Scale, o.InDegree*r.Scale/r.MaxDegree)
	s.Total = s.Sum()
	return s
}

// choose returns the winner above StepMin, breaking ties with a PCG seeded by
// the XenID and the seq of the pas it would become. Candidates arrive sorted.
func (c *run) choose(cands []cand) (*cand, int) {
	top := math.MinInt
	for _, n := range cands {
		top = max(top, n.score.Total)
	}
	var tied []int
	for i, n := range cands {
		if n.score.Total == top {
			tied = append(tied, i)
		}
	}
	pick := -1
	if len(cands) > 0 && top >= c.r.StepMin {
		pick = tied[0]
		if len(tied) > 1 {
			pick = tied[c.rng().IntN(len(tied))]
		}
	}
	for i, n := range cands {
		if i != pick {
			if old, ok := c.unchosen[n.q]; !ok || n.score.Total > old.Total {
				c.unchosen[n.q] = n.score
			}
		}
	}
	if pick < 0 {
		return nil, 0
	}
	return &cands[pick], len(tied)
}

func (c *run) rng() *rand.Rand {
	h := sha256.Sum256([]byte(c.t.XenID))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(h[:]), uint64(c.s.Next+len(c.events))))
}

func (c *run) isFinding(n *cand) bool {
	r := c.r
	return len(c.s.Path)-1 >= r.FindDist && n.score.Nov >= r.FindNov && n.score.Rel >= r.FindRel.of(c.t.DNA, r.Scale) &&
		hasAny(n.obs.Desc, c.t.Engine.Langs, "") && hasAny(n.obs.Sitelinks, c.t.Engine.Langs, "wiki")
}

// fetch reads through the cache, enforces the budget and turns any Source
// problem into a terminal event. ok is false once the cycle has ended.
func (c *run) fetch(q string) (Observation, bool) {
	if c.done {
		return Observation{}, false
	}
	if o, ok := c.cache[q]; ok {
		return o, true
	}
	if c.calls >= c.budget {
		c.nothing(ReasonBudget)
		return Observation{}, false
	}
	c.calls++
	o, err := c.src.Get(q)
	if err == nil && (ValidateObservation(o) != nil || o.QID != q) {
		err = errors.New("observació invàlida")
	}
	if err != nil {
		c.emit(Event{Kind: KindFailure, To: q, Err: clip(err.Error(), c.r.ErrMax)})
		c.done = true
		return Observation{}, false
	}
	c.cache[q] = o
	c.hash[q] = ObsHash(o)
	return o, true
}

func (c *run) nothing(reason string) {
	e := Event{Kind: KindNothing, Reason: reason}
	best := ""
	for q, s := range c.unchosen {
		if c.stepped[q] || onPath(c.s.Path, q) {
			continue
		}
		if b, ok := c.unchosen[best]; best == "" || !ok || s.Total > b.Total || s.Total == b.Total && q < best {
			best = q
		}
	}
	if best != "" {
		sc := c.unchosen[best]
		e.To, e.Score = best, &sc
	}
	c.emit(e)
	c.done = true
}

func (c *run) emit(e Event) int {
	e.Seq = c.s.Next + len(c.events)
	e.Day, e.Cycle = c.day, c.cycle
	c.events = append(c.events, e)
	return e.Seq
}

func (c *run) top() PathStep { return c.s.Path[len(c.s.Path)-1] }

func hasAny(m map[string]string, langs []string, suffix string) bool {
	for _, l := range langs {
		if m[l+suffix] != "" {
			return true
		}
	}
	return false
}

func uniq(list []string) []string {
	out := slices.Clone(list)
	slices.Sort(out)
	return slices.Compact(out)
}

func sortedSet(list ...string) []string {
	out := uniq(slices.DeleteFunc(slices.Clone(list), func(s string) bool { return s == "" }))
	if len(out) == 0 {
		return nil
	}
	return out
}

func clip(s string, n int) string {
	s = strings.ToValidUTF8(s, "?")
	for len(s) > n {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	if s == "" {
		s = "error"
	}
	return s
}
