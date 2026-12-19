package explore

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode/utf8"
)

// Every weight, threshold and limit used here comes from rules.go.

// Need says what the domain needs before it can take its next decision
// (CTO33): first the expansion of the anchor and of the node it stands on,
// one at a time, and then a read of the targets of that node it does not
// know, sorted by QID number. Empty means Step can decide with what it knows.
func Need(s State) Request {
	if !s.Open {
		return Request{}
	}
	for _, q := range []string{s.Anchor.QID, s.top().QID} {
		if !s.Known[q].Expanded {
			return Request{Expand: q}
		}
	}
	if s.Steps >= Derive(s.DNA).StepsMax {
		return Request{}
	}
	var read []string
	for _, q := range s.targets(s.Known[s.top().QID]) {
		if _, ok := s.Known[q]; !ok {
			read = append(read, q)
		}
	}
	return Request{Read: sortQIDs(read)}
}

// Step takes the observations of the last Need, and the requests the call
// declared, and returns the next State and Decision. With no observations no
// call was made and req must be 0. It is pure: the input State is not modified
// and no port is called.
func Step(s State, obs []Observation, req int) (State, Decision) {
	if !s.Open {
		return s, Decision{Err: errors.New("no cycle open")}
	}
	if req < 0 || req > v1().CallMax || (len(obs) == 0 && req != 0) {
		return s, Decision{Err: errors.New("request count outside the contract")}
	}
	want := Need(s)
	s = s.clone()
	if len(obs) > 0 {
		s.PendingReq = append(s.PendingReq, req)
	}
	for _, o := range obs {
		asked := o.Expanded && o.QID == want.Expand || !o.Expanded && slices.Contains(want.Read, o.QID)
		if !asked || ValidateObservation(o, s.Langs) != nil {
			return s, Decision{Err: errors.New("unrequested or invalid observation " + o.QID)}
		}
		s.Known[o.QID] = o
		s.Pending = append(s.Pending, ObsHash(o))
	}
	if !Need(s).Empty() {
		return s, Decision{}
	}
	return s.decide()
}

// Failure closes the open cycle with font_fallida: the port failed on qid.
func Failure(s State, qid, msg string) (State, Decision) {
	if !s.Open || !ValidQID(qid) {
		return s, Decision{Err: errors.New("failure outside a cycle or without a valid QID")}
	}
	return s.clone().emit(Event{Kind: KindFailure, To: qid, Err: clip(msg, v1().ErrMax)}, true)
}

// OutOfBudget closes the open cycle with sense_troballa / pressupost.
func OutOfBudget(s State) (State, Decision) {
	if !s.Open {
		return s, Decision{Err: errors.New("no cycle open")}
	}
	return s.clone().nothing(ReasonBudget)
}

type cand struct {
	q, via string
	dir    int8
	group  string
	score  Score
}

func (s State) decide() (State, Decision) {
	p := s.Params()
	if s.Steps >= p.StepsMax {
		return s.nothing(ReasonSteps)
	}
	cands := s.candidates(p)
	best, ties := s.choose(cands, p)
	top := s.top().QID
	if best == nil {
		if s.Backs >= p.BacksMax {
			return s.nothing(ReasonBacks)
		}
		a := s.ancestor()
		if a < 0 {
			return s.nothing(ReasonNoCands)
		}
		return s.emit(Event{Kind: KindBack, From: top, To: s.Path[a].QID}, false)
	}
	sc := best.score
	s, d := s.emit(Event{Kind: KindStep, From: top, To: best.q, Via: best.via, Dir: best.dir, Score: &sc, Cands: len(cands), Ties: ties}, false)
	if d.Err != nil || !s.isFinding(best, p) {
		return s, d
	}
	fs := best.score
	s, f := s.emit(Event{Kind: KindFinding, From: s.Anchor.QID, To: best.q, Score: &fs, Path: pathSeqs(s.Path), Reason: ReasonFindingHit}, true)
	f.Events = append(d.Events, f.Events...)
	return s, f
}

// prefilter rejects a target before reading it: current node, path, abandoned,
// vetoed hubs and meta classes.
func (s State) prefilter(cur, q string) bool {
	r := v1()
	return q != cur && !onPath(s.Path, q) && !s.Dead[q] && !contains(r.Hubs, q) && !contains(r.Banned, q)
}

// targets are the QIDs the domain must know to list the candidates of cur.
func (s State) targets(cur Observation) []string {
	r := v1()
	var out []string
	for _, e := range cur.Edges {
		if _, ok := r.property(e.P); ok && s.prefilter(cur.QID, e.Q) {
			out = append(out, e.Q)
		}
	}
	for _, q := range cur.In {
		if s.prefilter(cur.QID, q) {
			out = append(out, q)
		}
	}
	return out
}

func (s State) candidates(p Params) []cand {
	r := v1()
	cur := s.Known[s.top().QID]
	type key struct {
		q, pid string
		dir    int8
	}
	seen := map[key]bool{}
	var out []cand
	add := func(q, pid string, dir int8) {
		prop, ok := r.property(pid)
		k := key{q, pid, dir}
		if !ok || seen[k] {
			return
		}
		seen[k] = true
		o := s.Known[q]
		if !hasAny(o.Label, s.Langs, "") || o.Wikis > r.WikisCap || slices.ContainsFunc(o.Classes, func(k string) bool { return contains(r.Banned, k) }) {
			return
		}
		out = append(out, cand{q: q, via: pid, dir: dir, group: prop.Group, score: s.score(o, prop, p)})
	}
	for _, e := range cur.Edges {
		if s.prefilter(cur.QID, e.Q) {
			add(e.Q, e.P, 1)
		}
	}
	for _, q := range cur.In {
		if !s.prefilter(cur.QID, q) {
			continue
		}
		// The incoming index may be stale: keep q only if it still declares a statement to cur.
		for _, e := range s.Known[q].Edges {
			if e.Q == cur.QID {
				add(q, e.P, -1)
			}
		}
	}
	return out
}

func (s State) score(o Observation, prop Property, p Params) Score {
	r := v1()
	anchor, cur := s.Known[s.Anchor.QID], s.Known[s.top().QID]
	sc := Score{WRel: p.WRel, WNov: p.WNov, WStr: p.WStr, WPref: p.WPref, WCont: p.WCont, WRep: p.WRep, WHub: p.WHub, RelSat: p.RelSat}
	sc.Rel = jaccard(o.Classes, anchor.Classes)
	if !s.Visited[o.QID] {
		sc.Nov = Scale - s.nearest(o.Classes)
	}
	sc.Str = prop.Weight
	if slices.ContainsFunc(o.Classes, func(k string) bool { return slices.Contains(cur.Classes, k) }) {
		sc.Cont = Scale
	}
	steps := s.Path[1:]
	for _, n := range steps[max(0, len(steps)-r.RepWindow):] {
		if q, _ := r.property(n.Via); q.Group == prop.Group {
			sc.Rep += r.RepUnit
		}
	}
	sc.Rep = min(Scale, sc.Rep)
	sc.Pref = s.pref[prop.Group] * Scale / r.PrefMax
	sc.Hub = min(Scale, Scale*o.Wikis/r.WikisCap)
	sc.Total = sc.Sum()
	return sc
}

// nearest is the highest class Jaccard of classes with the anchors activated so
// far and the troballes (CTO19): the nodes only walked through do not count.
func (s State) nearest(classes []string) int {
	near := 0
	for _, a := range s.anchors[:s.nextAnchor] {
		near = max(near, jaccard(classes, s.Known[a.QID].Classes))
	}
	for _, q := range s.found {
		near = max(near, jaccard(classes, s.Known[q].Classes))
	}
	return near
}

// jaccard is 100·|A∩B| / max(1, |A∪B|) over distinct classes.
func jaccard(a, b []string) int {
	a, b = uniq(a), uniq(b)
	inter := 0
	for _, k := range a {
		if slices.Contains(b, k) {
			inter++
		}
	}
	return Scale * inter / max(1, len(a)+len(b)-inter)
}

// choose orders by (score desc, QID, PID, Dir) and breaks ties on the score with
// PCG(Seed, seq). It records the candidates not taken.
func (s *State) choose(cands []cand, p Params) (*cand, int) {
	slices.SortFunc(cands, func(a, b cand) int {
		return cmp.Or(cmp.Compare(b.score.Total, a.score.Total), cmp.Compare(qnum(a.q), qnum(b.q)),
			cmp.Compare(qnum("Q"+a.via[1:]), qnum("Q"+b.via[1:])), cmp.Compare(a.dir, b.dir))
	})
	pick, ties := -1, 0
	if len(cands) > 0 && cands[0].score.Total >= p.StepMin {
		for ties < len(cands) && cands[ties].score.Total == cands[0].score.Total {
			ties++
		}
		pick = 0
		if ties > 1 {
			pick = rand.New(rand.NewPCG(s.Seed, uint64(s.Next))).IntN(ties)
		}
	}
	for i, n := range cands {
		if old, ok := s.Unchosen[n.q]; i != pick && (!ok || n.score.Total > old.Total) {
			s.Unchosen[n.q] = n.score
		}
	}
	if pick < 0 {
		return nil, 0
	}
	return &cands[pick], ties
}

// ancestor returns the index of the path node with most unexplored targets
// (the deepest on a tie), or −1 at the anchor.
func (s State) ancestor() int {
	best, most := -1, -1
	for i, n := range s.Path[:len(s.Path)-1] {
		count := 0
		for _, q := range s.targets(s.Known[n.QID]) {
			if !s.Visited[q] {
				count++
			}
		}
		if count >= most {
			best, most = i, count
		}
	}
	return best
}

func (s State) isFinding(n *cand, p Params) bool {
	o := s.Known[n.q]
	return len(s.Path)-1 >= v1().DistMin && n.score.Total >= p.FindMin && n.score.Nov >= p.NovMin && n.score.Rel >= p.RelMin &&
		hasAny(o.Desc, s.Langs, "") && hasAny(o.Sitelinks, s.Langs, "wiki")
}

func (s State) nothing(reason string) (State, Decision) {
	e := Event{Kind: KindNothing, Reason: reason}
	best := ""
	for q, sc := range s.Unchosen {
		if s.Stepped[q] || onPath(s.Path, q) {
			continue
		}
		if b, ok := s.Unchosen[best]; !ok || sc.Total > b.Total || (sc.Total == b.Total && qnum(q) < qnum(best)) {
			best = q
		}
	}
	if best != "" {
		sc := s.Unchosen[best]
		e.To, e.Score = best, &sc
	}
	return s.emit(e, true)
}

// emit stamps an event, attaches the pending observations and applies it with
// the same validation Replay uses.
func (s State) emit(e Event, done bool) (State, Decision) {
	e.Seq, e.Day, e.Cycle = s.Next, s.Day, s.Cycle
	if len(s.Pending) > 0 {
		e.Obs, e.Req = sortedSet(s.Pending), s.PendingReq
		s.Pending, s.PendingReq = nil, nil
	}
	if s.fresh {
		e.Budget = s.Budget
	}
	if err := apply(&s, e); err != nil {
		return s, Decision{Err: errors.New("engine produced an invalid event: " + err.Error())}
	}
	out := []Event{e}
	// A cycle that closes owes its ajust (rules v2): the domain emits them now.
	for len(s.expect) > 0 {
		a := s.expect[0]
		if err := apply(&s, a); err != nil {
			return s, Decision{Err: errors.New("engine produced an invalid ajust: " + err.Error())}
		}
		out = append(out, a)
	}
	return s, Decision{Events: out, Done: done}
}

func (s State) top() PathStep { return s.Path[len(s.Path)-1] }

func hasAny(m map[string]string, langs []string, suffix string) bool {
	return slices.ContainsFunc(langs, func(l string) bool { return m[l+suffix] != "" })
}

func uniq(list []string) []string {
	out := slices.Clone(list)
	slices.Sort(out)
	return slices.Compact(out)
}

func sortQIDs(list []string) []string {
	out := uniq(list)
	slices.SortFunc(out, func(a, b string) int { return cmp.Compare(qnum(a), qnum(b)) })
	return out
}

func sortedSet(list []string) []string {
	out := uniq(list)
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
