package projectes

// The agenda (doc 26 §1.5, E14b): the v1 walk of CTO18, CTO19, CTO33 and
// CTO35 over the nodes of one repository. The walk decides only where to
// look: MaxFound is 0, and the proposals come from the detectors on what it
// read. Walk is pure: the cycle reads, Learn takes the nodes, Decide says the
// next pas or torna. Verify replays the same decisions from the journal.

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/explore"
)

// Scale of every score component, as v1.
const Scale = explore.Scale

// Params are the weights and thresholds of a DNA under projectes-v1.
type Params struct {
	WNov, WRel, WStr, WPref, WCont, WRep int
	StepMin, BacksMax, StepsMax, Oblit   int
}

// Derive computes the Params of a DNA with the formulas of the table. Oblit
// is that of explore v1 (frozen), the formula the forgetting of CTO35 uses.
func Derive(dna []int) Params {
	r := RulesV1()
	f := func(x explore.Formula) int {
		if x.Trait < 0 {
			return x.Base
		}
		v := dna[x.Trait]
		if x.Invert {
			v = Scale - v
		}
		return x.Base + x.Mul*v/Scale
	}
	return Params{WNov: f(r.WNov), WRel: f(r.WRel), WStr: f(r.WStr), WPref: f(r.WPref), WCont: f(r.WCont), WRep: f(r.WRep),
		StepMin: f(r.StepMin), BacksMax: f(r.BacksMax), StepsMax: r.Steps, Oblit: explore.Derive(dna).Oblit}
}

// Sum is the total of a score: the weighted components divided by Scale.
func (s Score) Sum() int {
	return (s.Rel*s.WRel + s.Nov*s.WNov + s.Str*s.WStr + s.Pref*s.WPref + s.Cont*s.WCont - s.Rep*s.WRep - s.Hub*s.WHub) / Scale
}

func (r Rules) relation(rel string) (Relation, bool) {
	for _, x := range r.Relations {
		if x.Rel == rel {
			return x, true
		}
	}
	return Relation{}, false
}

// GroupOf is the preference group of a node kind: the group of the relation
// that leads from the repo to it. A resposta moves the group of its node.
func GroupOf(kind string) string {
	switch kind {
	case NodeIssue, NodePR:
		return "feina"
	case NodeRun:
		return "ci"
	case NodeAlert:
		return "dependencies"
	}
	return "canvis"
}

// Walk is the state of one agenda walk.
type Walk struct {
	rules  Rules
	p      Params
	day    int
	cycle  int
	seed   uint64
	Anchor string

	Known    map[string]Node // the last version of each node read; an expanded one is never replaced by a plain one
	Path     []string
	groups   []string // relation group of each step of Path (the anchor has none)
	visited  map[string]bool
	dead     map[string]bool
	Steps    int
	Backs    int
	pref     map[string]int
	proposed []Node
}

// NewWalk starts the walk of the agenda cycle that begins at t.Events[start]
// (its mode event), anchored at the repo anchor. It reads the history before
// start: the preferences (CTO35) and the nodes of earlier proposals (CTO19).
func NewWalk(t Trajectory, store Store, start int, anchor string) *Walk {
	open := t.Events[start]
	w := &Walk{rules: RulesV1(), p: Derive(t.DNA), day: open.Day, cycle: open.Cycle, seed: t.Seed, Anchor: anchor,
		Known: map[string]Node{}, Path: []string{anchor}, groups: []string{""}, visited: map[string]bool{anchor: true},
		dead: map[string]bool{}}
	w.pref, w.proposed = history(t, store, start, w.p.Oblit)
	return w
}

// Preferences are the weights that the answers up to the event at end gave to
// each group of relations, as the agenda would use them: −PrefMax to PrefMax,
// and no entry for zero.
func Preferences(t Trajectory, store Store, end int) map[string]int {
	pref, _ := history(t, store, end, Derive(t.DNA).Oblit)
	return pref
}

// history replays the preferences up to and including the mode event at
// start, and collects the nodes of the proposals before it.
func history(t Trajectory, store Store, start, oblit int) (map[string]int, []Node) {
	r := RulesV1()
	pref := map[string]int{}
	props := map[int]Event{}
	var nodes []Node
	lastDay := 0
	for _, e := range t.Events[:start+1] {
		switch e.Kind {
		case KindMode:
			if lastDay > 0 && e.Day > lastDay {
				step := r.PrefOblit * oblit
				for g, v := range pref {
					switch {
					case v > step:
						pref[g] = v - step
					case v < -step:
						pref[g] = v + step
					default:
						delete(pref, g)
					}
				}
			}
			lastDay = e.Day
		case KindProposal:
			props[e.Seq] = e
			for _, h := range e.Obs {
				if n, ok := store[h]; ok && n.ID == e.Node {
					nodes = append(nodes, n)
				}
			}
		case KindAnswer:
			p, ok := props[e.Ref]
			if !ok {
				continue
			}
			delta := map[string]int{AnswerYes: r.PrefYes, AnswerLater: r.PrefLater, AnswerNoise: r.PrefNoise}[e.Answer]
			g := GroupOf(KindOf(p.Node))
			pref[g] = max(-r.PrefMax, min(r.PrefMax, pref[g]+delta))
			if pref[g] == 0 {
				delete(pref, g)
			}
		}
	}
	return pref, nodes
}

// Learn adds a node read by the cycle. A version of a node never gives way
// to one that knows less: expanded beats plain, and with files (a commit
// read in detail) beats without. So the order in which a replay learns the
// nodes of one event does not matter.
func (w *Walk) Learn(n Node) {
	if old, ok := w.Known[n.ID]; ok && rank(old) > rank(n) {
		return
	}
	w.Known[n.ID] = n
}

func rank(n Node) int {
	switch {
	case n.Expanded:
		return 2
	case n.Paths != nil:
		return 1
	}
	return 0
}

// Top is the node the walk stands on.
func (w *Walk) Top() string { return w.Path[len(w.Path)-1] }

// Done reports whether the walk has no step left.
func (w *Walk) Done() bool { return w.Steps >= w.p.StepsMax }

type cand struct {
	id, rel, group string
	dir            int8
	score          Score
}

// Decide returns the next event of the walk (pas or torna, with Seq seq), or
// ok false when the walk ends. The top node must be expanded.
func (w *Walk) Decide(seq int) (Event, bool) {
	if w.Done() || !w.Known[w.Top()].Expanded {
		return Event{}, false
	}
	cands := w.candidates()
	best, ties := w.choose(cands, seq)
	top := w.Top()
	if best == nil {
		if w.Backs >= w.p.BacksMax {
			return Event{}, false
		}
		a := w.ancestor()
		if a < 0 {
			return Event{}, false
		}
		return Event{Seq: seq, Kind: KindBack, From: top, To: w.Path[a]}, true
	}
	sc := best.score
	return Event{Seq: seq, Kind: KindStep, From: top, To: best.id, Via: best.rel, Dir: best.dir, Score: &sc, Cands: len(cands), Ties: ties}, true
}

// Apply moves the walk by an event Decide gave.
func (w *Walk) Apply(e Event) {
	switch e.Kind {
	case KindStep:
		rel, _ := w.rules.relation(e.Via)
		w.Path = append(w.Path, e.To)
		w.groups = append(w.groups, rel.Group)
		w.visited[e.To] = true
		w.Steps++
	case KindBack:
		i := slices.Index(w.Path, e.To)
		w.dead[e.From] = true
		w.Path, w.groups = w.Path[:i+1], w.groups[:i+1]
		w.Backs++
	}
}

func (w *Walk) prefilter(cur, id string) bool {
	return id != cur && !slices.Contains(w.Path, id) && !w.dead[id]
}

// links lists the relations of node n: its edges, and for an expanded file
// the nodes that point to it (direction −1).
func (w *Walk) links(n Node) []cand {
	var out []cand
	for _, e := range n.Edges {
		out = append(out, cand{id: e.To, rel: e.Rel, dir: 1})
	}
	for _, id := range n.In {
		rel := "toca_fitxer"
		if KindOf(id) == NodeIssue {
			rel = "cita_fitxer"
		}
		out = append(out, cand{id: id, rel: rel, dir: -1})
	}
	return out
}

func (w *Walk) candidates() []cand {
	cur := w.Known[w.Top()]
	seen := map[cand]bool{}
	var out []cand
	for _, c := range w.links(cur) {
		rel, ok := w.rules.relation(c.rel)
		n, known := w.Known[c.id]
		if !ok || !known || !w.prefilter(cur.ID, c.id) || seen[c] {
			continue
		}
		seen[c] = true
		c.group = rel.Group
		c.score = w.score(n, rel)
		out = append(out, c)
	}
	return out
}

func (w *Walk) score(n Node, rel Relation) Score {
	r, p := w.rules, w.p
	sc := Score{WRel: p.WRel, WNov: p.WNov, WStr: p.WStr, WPref: p.WPref, WCont: p.WCont, WRep: p.WRep}
	if d, ok := w.lastDay(n); ok {
		sc.Rel = max(0, Scale-r.RelDecay*max(0, w.day-d))
	}
	if !w.visited[n.ID] {
		sc.Nov = Scale - w.nearest(n)
	}
	sc.Str = rel.Weight
	steps := w.groups[1:]
	for _, g := range steps[max(0, len(steps)-r.RepWindow):] {
		if g == rel.Group {
			sc.Rep += r.RepUnit
		}
	}
	sc.Rep = min(Scale, sc.Rep)
	sc.Pref = w.pref[rel.Group] * Scale / r.PrefMax
	sc.Total = sc.Sum()
	return sc
}

// lastDay is the day a node last moved: updated_day of issues and PRs,
// created_day of runs and alerts, day of commits; for a file, the newest
// commit known to touch it.
func (w *Walk) lastDay(n Node) (int, bool) {
	switch n.Kind {
	case NodeIssue, NodePR:
		d, ok := n.Attrs["updated_day"]
		return d, ok
	case NodeRun, NodeAlert:
		d, ok := n.Attrs["created_day"]
		return d, ok
	case NodeCommit:
		d, ok := n.Attrs["day"]
		return d, ok
	case NodeFile:
		best, ok := 0, false
		for _, c := range w.Known {
			if c.Kind == NodeCommit && slices.ContainsFunc(c.Paths, func(p string) bool { return FileID(RepoOf(c.ID), p) == n.ID }) {
				best, ok = max(best, c.Attrs["day"]), true
			}
		}
		return best, ok
	}
	return w.day, true
}

// nearest is the highest likeness of n to the anchor and to the nodes of
// earlier proposals (CTO19): 100 for the same node, else the Jaccard of the
// files they touch or cite.
func (w *Walk) nearest(n Node) int {
	near := 0
	for _, p := range w.proposed {
		if p.ID == n.ID {
			return Scale
		}
		near = max(near, jaccard(n.Paths, p.Paths))
	}
	if n.ID == w.Anchor {
		return Scale
	}
	return near
}

func jaccard(a, b []string) int {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for _, x := range a {
		if slices.Contains(b, x) {
			inter++
		}
	}
	return Scale * inter / max(1, len(a)+len(b)-inter)
}

// choose orders by (score desc, ID, Rel, Dir) and breaks ties on the score
// with PCG(Seed, seq), as v1.
func (w *Walk) choose(cands []cand, seq int) (*cand, int) {
	slices.SortFunc(cands, func(a, b cand) int {
		return cmp.Or(cmp.Compare(b.score.Total, a.score.Total), strings.Compare(a.id, b.id),
			strings.Compare(a.rel, b.rel), cmp.Compare(a.dir, b.dir))
	})
	if len(cands) == 0 || cands[0].score.Total < w.p.StepMin {
		return nil, 0
	}
	ties := 0
	for ties < len(cands) && cands[ties].score.Total == cands[0].score.Total {
		ties++
	}
	pick := 0
	if ties > 1 {
		pick = rand.New(rand.NewPCG(w.seed, uint64(seq))).IntN(ties)
	}
	return &cands[pick], ties
}

// ancestor is the path node with most unvisited links (the deepest on a
// tie), or −1 when only the top is left.
func (w *Walk) ancestor() int {
	best, most := -1, -1
	for i, id := range w.Path[:len(w.Path)-1] {
		count := 0
		for _, c := range w.links(w.Known[id]) {
			if _, ok := w.Known[c.id]; ok && w.prefilter(id, c.id) && !w.visited[c.id] {
				count++
			}
		}
		if count >= most {
			best, most = i, count
		}
	}
	return best
}

// AgendaAnchor is the repo where an agenda cycle starts: the one whose last
// agenda cycle is the oldest (never is oldest); a tie goes to the order drawn
// from the seed and the cycle. It reads the agenda cycles before index start
// and the sources in force at start.
func AgendaAnchor(t Trajectory, start int) string {
	last := map[string]int{}
	sources := t.Sources
	for i, e := range t.Events[:start+1] {
		switch {
		case e.Kind == KindSources:
			sources = e.Sources
		case e.Kind == KindMode && e.Mode == ModeAgenda:
			a := pickAnchor(repos(sources), last, e.Day, e.Cycle, t.Seed)
			if i == start {
				return a
			}
			last[a] = e.Day
		}
	}
	return ""
}

func pickAnchor(ids []string, last map[string]int, day, cycle int, seed uint64) string {
	best, bestAge, bestKey := "", -1, ""
	for _, id := range ids {
		age := 1 << 30
		if d, ok := last[id]; ok {
			age = day - d
		}
		key := orderKey(seed, cycle, id)
		if age > bestAge || (age == bestAge && key < bestKey) {
			best, bestAge, bestKey = id, age, key
		}
	}
	return best
}

func orderKey(seed uint64, cycle int, id string) string {
	b := binary.BigEndian.AppendUint64(nil, seed)
	b = binary.BigEndian.AppendUint64(b, uint64(cycle))
	sum := sha256.Sum256(append(b, id...))
	return hex.EncodeToString(sum[:])
}

// Expansions: the version of a node that carries its relations. They are
// computed from what the cycle read, never from a source directly.

// ExpandRepo links a repo to the nodes read from its lists.
func ExpandRepo(repo Node, children []Node) Node {
	rel := map[string]string{NodeIssue: "te_issue", NodePR: "te_pr", NodeRun: "te_execucio", NodeAlert: "te_alerta", NodeCommit: "te_commit"}
	n := cloneNode(repo)
	for _, c := range children {
		if r, ok := rel[c.Kind]; ok && RepoOf(c.ID) == repo.ID {
			n.Edges = append(n.Edges, Edge{Rel: r, To: c.ID})
		}
	}
	n.Edges = SortEdges(n.Edges)
	if len(n.Edges) > maxEdges {
		n.Edges = n.Edges[:maxEdges]
	}
	n.Expanded = true
	return n
}

// FileNode is the node of a path of repo, made by the cycle (no request).
func FileNode(repoID, path string, day int) Node {
	return Node{ID: FileID(repoID, path), Kind: NodeFile, Day: day, Title: path, Attrs: map[string]int{}}
}

// ExpandPaths links an issue (cita_fitxer), a commit or a PR (toca_fitxer)
// to the files of its Paths, and returns those file nodes.
func ExpandPaths(n Node, day int) (Node, []Node) {
	rel := "toca_fitxer"
	if n.Kind == NodeIssue {
		rel = "cita_fitxer"
	}
	x := cloneNode(n)
	var files []Node
	for _, p := range n.Paths {
		f := FileNode(RepoOf(n.ID), p, day)
		files = append(files, f)
		x.Edges = append(x.Edges, Edge{Rel: rel, To: f.ID})
	}
	x.Edges = SortEdges(x.Edges)
	x.Expanded = true
	return x, files
}

// ExpandRun links a run to the commit it ran on (execucio_de); commit is ""
// when it could not be read.
func ExpandRun(n Node, commit string) Node {
	x := cloneNode(n)
	if commit != "" {
		x.Edges = []Edge{{Rel: "execucio_de", To: commit}}
	}
	x.Expanded = true
	return x
}

// ExpandLeaf marks a node with no relations of its own (an alert) expanded.
func ExpandLeaf(n Node) Node {
	x := cloneNode(n)
	x.Expanded = true
	return x
}

// ExpandFile lists the known commits, PRs and issues that touch or cite a file.
func ExpandFile(n Node, known map[string]Node) Node {
	x := cloneNode(n)
	x.In = nil
	for id, k := range known {
		if k.Kind != NodeCommit && k.Kind != NodePR && k.Kind != NodeIssue {
			continue
		}
		if slices.ContainsFunc(k.Paths, func(p string) bool { return FileID(RepoOf(k.ID), p) == n.ID }) {
			x.In = append(x.In, id)
		}
	}
	slices.Sort(x.In)
	if len(x.In) > maxIn {
		x.In = x.In[:maxIn]
	}
	x.InDegree = len(x.In)
	x.Expanded = true
	return x
}

func cloneNode(n Node) Node {
	x := n
	x.Attrs = make(map[string]int, len(n.Attrs))
	for k, v := range n.Attrs {
		x.Attrs[k] = v
	}
	x.Paths = slices.Clone(n.Paths)
	x.Edges = slices.Clone(n.Edges)
	x.In = slices.Clone(n.In)
	return x
}

// ReplayAgenda checks the walk of the agenda cycle whose mode event is
// t.Events[start]: with the nodes each event carries, every pas and torna
// must be the one Decide gives, and the walk must end only when it cannot
// go on, or for the budget or a failed read of the anchor. It assumes
// Validate has passed.
func ReplayAgenda(t Trajectory, store Store, start int) error {
	open := t.Events[start]
	w := NewWalk(t, store, start, AgendaAnchor(t, start))
	learn := func(e Event) {
		for _, h := range e.Obs {
			if n, ok := store[h]; ok {
				w.Learn(n)
			}
		}
	}
	budget, anchorFailed, last := false, false, open.Seq
	for _, e := range t.Events[start+1:] {
		if e.Cycle != open.Cycle || e.Kind == KindAction || e.Kind == KindProposal || e.Kind == KindNothing {
			break
		}
		last = e.Seq
		budget = budget || e.Reason == ReasonBudget
		switch e.Kind {
		case KindFailure:
			anchorFailed = anchorFailed || (e.Node == w.Anchor && w.Known[w.Anchor].ID == "")
		case KindRead:
			learn(e)
		case KindStep, KindBack:
			learn(e)
			want, ok := w.Decide(e.Seq)
			if !ok || want.Kind != e.Kind || want.From != e.From || want.To != e.To || want.Via != e.Via || want.Dir != e.Dir ||
				want.Cands != e.Cands || want.Ties != e.Ties || (want.Score == nil) != (e.Score == nil) || (want.Score != nil && *want.Score != *e.Score) {
				return &WalkError{Seq: e.Seq}
			}
			w.Apply(e)
		}
	}
	if budget || anchorFailed {
		return nil
	}
	if _, more := w.Decide(last + 1); more || (!w.Done() && !w.Known[w.Top()].Expanded) {
		return &WalkError{Seq: last}
	}
	return nil
}

// WalkError is a pas or torna that the walk would not have taken, or a walk
// that stopped while it could go on.
type WalkError struct{ Seq int }

func (e *WalkError) Error() string { return "agenda walk differs at seq " + itoa(e.Seq) }

func itoa(v int) string {
	b := []byte{}
	if v == 0 {
		return "0"
	}
	for ; v > 0; v /= 10 {
		b = append([]byte{byte('0' + v%10)}, b...)
	}
	return string(b)
}
