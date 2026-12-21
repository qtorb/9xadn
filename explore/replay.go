package explore

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// Limits of the Trajectory v1 contract.
const (
	MaxTrajectoryBytes = 4 << 20
	MaxEvents          = 20000
	maxAnchors         = 1000
	maxAnchorText      = 200
	maxDay             = 1_000_000
	maxObsPerEvent     = 512
)

func invalid(why string) error { return errors.New("invalid trajectory: " + why) }

func answers() []string  { return []string{"segueix", "guarda", "per_aqui_no", "ja_ho_sabia"} }
func anchorBy() []string { return []string{"person", "curator", "engine"} }
func nothingReasons() []string {
	return []string{ReasonSteps, ReasonBacks, ReasonBudget, ReasonNoCands}
}

// Births of a Xen, recorded in the header (CTO39).
const (
	BirthLab  = "laboratori" // made with xen-run crea (CTO39, CTO64): DNA drawn at random by the program
	BirthLife = "life"       // born from an external Life v1 (xen-run new)
)

// Create starts an empty trajectory with rules v1, without anchors yet. The
// seed is recorded as given.
func Create(xenID string, seed uint64, dna []int) (Trajectory, error) {
	return CreateWith(xenID, seed, dna, RulesHash())
}

// CreateWith starts an empty trajectory with the rule table named by
// rulesHash (v1, v2 or v2-control), born from a Life (BirthLife).
func CreateWith(xenID string, seed uint64, dna []int, rulesHash string) (Trajectory, error) {
	return CreateBorn(xenID, seed, dna, rulesHash, BirthLife)
}

// CreateBorn is CreateWith with the birth recorded in the header.
func CreateBorn(xenID string, seed uint64, dna []int, rulesHash, birth string) (Trajectory, error) {
	r, engine, ok := RulesByHash(rulesHash)
	if !ok {
		return Trajectory{}, invalid("unknown rules hash")
	}
	t := Trajectory{
		Version: 1, XenID: xenID, Birth: birth, DNA: slices.Clone(dna), Seed: seed,
		Engine:  Engine{Version: engine, RulesHash: rulesHash, Langs: slices.Clone(r.Langs)},
		Anchors: []Anchor{}, Events: []Event{},
	}
	if _, err := Replay(t, Store{}); err != nil {
		return Trajectory{}, err
	}
	return t, nil
}

// New starts a trajectory with its first anchor, which applies from seq 1.
func New(xenID string, seed uint64, dna []int, a Anchor) (Trajectory, error) {
	t, err := Create(xenID, seed, dna)
	if err != nil {
		return Trajectory{}, err
	}
	a.Seq = 1
	t.Anchors = []Anchor{a}
	if _, err := Replay(t, Store{}); err != nil {
		return Trajectory{}, err
	}
	return t, nil
}

// Version identifies a stored journal: the hex SHA-256 of its canonical JSON.
func Version(t Trajectory) (string, error) {
	raw, err := Encode(t)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// Extend appends anchors, events and observations to a complete trajectory and
// returns the result only if it replays. Every new observation must be valid
// and referenced by a new event. Neither input is modified (BUILDER28).
func Extend(t Trajectory, store Store, anchors []Anchor, events []Event, obs []Observation) (Trajectory, Store, error) {
	if store == nil {
		return Trajectory{}, nil, errors.New("extend needs the observations of the journal")
	}
	if _, err := Replay(t, store); err != nil {
		return Trajectory{}, nil, err
	}
	refs := map[string]bool{}
	for _, e := range events {
		for _, h := range e.Obs {
			refs[h] = true
		}
	}
	all := maps.Clone(store)
	for _, o := range obs {
		h := ObsHash(o)
		if ValidateObservation(o, t.Engine.Langs) != nil || !refs[h] {
			return Trajectory{}, nil, invalid("observation " + o.QID + " invalid or not referenced")
		}
		all[h] = o
	}
	out := t
	out.DNA, out.Engine.Langs = slices.Clone(t.DNA), slices.Clone(t.Engine.Langs)
	out.Anchors = append(slices.Clip(slices.Clone(t.Anchors)), anchors...)
	out.Events = append(slices.Clip(slices.Clone(t.Events)), events...)
	if _, err := Replay(out, all); err != nil {
		return Trajectory{}, nil, err
	}
	return out, all, nil
}

// Encode returns the canonical JSON of a trajectory.
func Encode(t Trajectory) ([]byte, error) { return json.Marshal(t) }

// Parse decodes a journal strictly and rebuilds its State. With a nil store it
// only validates the journal: the State is then incomplete and cannot continue.
func Parse(raw []byte, store Store) (Trajectory, State, error) {
	var t Trajectory
	if len(raw) > MaxTrajectoryBytes {
		return Trajectory{}, State{}, invalid("too large")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&t) != nil || d.Decode(new(any)) != io.EOF {
		return Trajectory{}, State{}, invalid("not strict JSON")
	}
	s, err := Replay(t, store)
	if err != nil {
		return Trajectory{}, State{}, err
	}
	return t, s, nil
}

// Replay validates a trajectory and rebuilds State from its events and, when a
// store is given, from the observations the events reference. It is pure.
func Replay(t Trajectory, store Store) (State, error) {
	r := v1()
	if t.Version != 1 || !uuidRe.MatchString(t.XenID) || (t.Birth != BirthLab && t.Birth != BirthLife) || len(t.DNA) != Traits {
		return State{}, invalid("header")
	}
	for _, v := range t.DNA {
		if v < 0 || v > r.Scale {
			return State{}, invalid("dna")
		}
	}
	if ver, rev, old := priorRules(t.Engine.RulesHash); old {
		return State{}, RulesRevisionError{Version: ver, Revision: rev}
	}
	rules, engine, known := RulesByHash(t.Engine.RulesHash)
	if !known || t.Engine.Version != engine || !validLangs(t.Engine.Langs) {
		return State{}, invalid("engine, rules hash or langs")
	}
	if t.Events == nil || len(t.Events) > MaxEvents {
		return State{}, invalid("events")
	}
	if t.Anchors == nil || len(t.Anchors) > maxAnchors {
		return State{}, invalid("anchors")
	}
	for i, a := range t.Anchors {
		if a.Seq < 1 || (i > 0 && a.Seq <= t.Anchors[i-1].Seq) || a.Seq > len(t.Events)+1 || !ValidQID(a.QID) || !slices.Contains(anchorBy(), a.By) ||
			strings.TrimSpace(a.Text) == "" || !utf8.ValidString(a.Text) || utf8.RuneCountInString(a.Text) > maxAnchorText {
			return State{}, invalid("anchors")
		}
	}
	s := State{
		XenID: t.XenID, DNA: slices.Clone(t.DNA), Seed: t.Seed, Langs: slices.Clone(t.Engine.Langs),
		Visited: map[string]bool{}, Dead: map[string]bool{}, Known: map[string]Observation{},
		Next: 1, Complete: store != nil, anchors: slices.Clone(t.Anchors), history: map[int][2]int{},
		pref: map[string]int{}, findGroup: map[int]string{},
	}
	if e := rules.Experiencia; e != nil && e.Enabled {
		s.exp = e
	} else if e != nil {
		s.control = true
	}
	for _, e := range t.Events {
		if err := checkObs(e.Obs); err != nil {
			return State{}, err
		}
		if store != nil {
			for _, h := range e.Obs {
				o, ok := store[h]
				if !ok || ObsHash(o) != h || ValidateObservation(o, s.Langs) != nil {
					return State{}, invalid("observation " + h + " missing or altered")
				}
				// The expansion of an entity replaces its read, never the reverse (CTO33).
				if !s.Known[o.QID].Expanded || o.Expanded {
					s.Known[o.QID] = o
				}
			}
		}
		if err := apply(&s, e); err != nil {
			return State{}, err
		}
	}
	if s.Open {
		return State{}, invalid("last cycle not closed")
	}
	if len(s.expect) > 0 {
		return State{}, invalid("ajust missing after the last cycle")
	}
	if len(s.anchors)-s.nextAnchor > 1 {
		return State{}, invalid("more than one anchor waiting for a cycle")
	}
	return s, nil
}

// PendingAnchor reports whether an anchor is waiting for the next cycle.
func (s State) PendingAnchor() bool { return s.nextAnchor < len(s.anchors) }

func setAnchor(s *State) {
	s.Anchor = s.anchors[s.nextAnchor]
	s.Visited[s.Anchor.QID] = true
	s.nextAnchor++
}

// Begin opens a cycle on a complete State with a request budget.
func Begin(s State, day, cycle, budget int) (State, error) {
	if !s.Complete {
		return State{}, errors.New("state rebuilt without observations cannot continue")
	}
	s = s.clone()
	if err := openCycle(&s, day, cycle, budget); err != nil {
		return State{}, err
	}
	return s, nil
}

// openCycle opens a cycle and activates the anchor waiting for it, if any.
func openCycle(s *State, day, cycle, budget int) error {
	if s.Open || s.Paused || cycle < 1 || cycle <= s.LastCycle || day < s.LastDay || day > maxDay {
		return invalid("cycle or day, or the Xen is paused")
	}
	if budget < 1 || budget > v1().MaxBudget {
		return invalid("cycle budget")
	}
	if s.nextAnchor < len(s.anchors) && s.anchors[s.nextAnchor].Seq <= s.Next {
		setAnchor(s)
	}
	if s.Anchor.QID == "" {
		return invalid("no anchor")
	}
	// CTO18: every cycle starts at the active anchor, so its first pas leaves from it.
	s.Path = []PathStep{{QID: s.Anchor.QID}}
	if s.nextAnchor < len(s.anchors) && s.anchors[s.nextAnchor].Seq <= s.Next {
		return invalid("an anchor was skipped")
	}
	if s.CycleDay > 0 && day > s.CycleDay {
		forget(s)
	}
	s.Open, s.Day, s.Cycle, s.LastDay, s.LastCycle, s.CycleDay = true, day, cycle, day, cycle, day
	s.Budget, s.Used, s.Steps, s.Backs, s.Pending, s.PendingReq = budget, 0, 0, 0, nil, nil
	s.Unchosen, s.Stepped, s.fresh = map[string]Score{}, map[string]bool{}, true
	return nil
}

// prefer applies a feedback to the group of its troballa (CTO35):
// segueix +250, guarda +125, per_aqui_no −250 and ja_ho_sabia nothing, within ±1000.
func prefer(s *State, e Event) {
	r := v1()
	delta := map[string]int{"segueix": r.PrefFollow, "guarda": r.PrefKeep, "per_aqui_no": r.PrefNot}[e.Answer]
	g := s.findGroup[e.Ref]
	if delta == 0 || g == "" {
		return
	}
	if s.pref == nil {
		s.pref = map[string]int{}
	}
	s.pref[g] = max(-r.PrefMax, min(r.PrefMax, s.pref[g]+delta))
	if s.pref[g] == 0 {
		delete(s.pref, g)
	}
}

// Feedback builds the answer of the person to troballa ref (CTO35), checked
// against the state.
func Feedback(s State, day, ref int, answer string) (Event, error) {
	e := Event{Seq: s.Next, Day: day, Kind: KindFeedback, Answer: answer, Ref: ref}
	c := s.clone()
	if err := apply(&c, e); err != nil {
		return Event{}, err
	}
	return e, nil
}

// Preference returns the preference of each relation group, in thousandths of
// PrefMax (CTO35). Groups at 0 are left out.
func (s State) Preference() map[string]int { return maps.Clone(s.pref) }

// forget brings every group PrefOblit·Oblit closer to 0: once, in the first
// cycle of a new day (CTO35).
func forget(s *State) {
	step := v1().PrefOblit * s.Params().Oblit
	for g, v := range s.pref {
		switch {
		case v > step:
			s.pref[g] = v - step
		case v < -step:
			s.pref[g] = v + step
		default:
			delete(s.pref, g)
		}
	}
}

func closeCycle(s *State) {
	s.Open, s.Pending, s.PendingReq, s.Unchosen, s.Stepped = false, nil, nil, nil, nil
}

// apply validates one event against State and applies it. Replay and Step share it.
func apply(s *State, e Event) error {
	r := v1()
	p := s.Params()
	if e.Seq != s.Next {
		return invalid("seq not consecutive")
	}
	if e.Kind == KindAdjust {
		return applyAdjust(s, e)
	}
	if len(s.expect) > 0 {
		return invalid("ajust missing after the cycle")
	}
	s.adjusting = false
	if e.Axis != "" || e.Delta != 0 || e.Signal != "" || e.Value != 0 {
		return invalid("experience fields outside an ajust")
	}
	if (e.Rules != "") != (e.Kind == KindActivate) {
		return invalid("rules hash outside an activa_experiencia")
	}
	inCycle := e.Kind == KindStep || e.Kind == KindBack || e.Kind == KindFinding || e.Kind == KindNothing || e.Kind == KindFailure
	if inCycle {
		if !s.Open {
			if err := openCycle(s, e.Day, e.Cycle, e.Budget); err != nil {
				return err
			}
		}
		if (s.fresh && e.Budget != s.Budget) || (!s.fresh && e.Budget != 0) {
			return invalid("the budget goes on the first event of a cycle, and only there")
		}
		if s.fresh {
			s.first = e.Seq
		}
		s.fresh = false
		if e.Cycle != s.Cycle || e.Day != s.Day {
			return invalid("event outside its cycle")
		}
		if s.nextAnchor < len(s.anchors) && s.anchors[s.nextAnchor].Seq <= e.Seq {
			return invalid("anchor must start a cycle")
		}
		if err := checkReq(s, e, r.CallMax); err != nil {
			return err
		}
	} else {
		if e.Cycle != 0 || e.Budget != 0 || e.Req != nil || s.Open || e.Day < s.LastDay || e.Day > maxDay {
			return invalid("event outside cycle")
		}
		s.LastDay = e.Day
	}
	var top PathStep
	if len(s.Path) > 0 {
		top = s.Path[len(s.Path)-1]
	}
	none := e.Path == nil && e.Reason == "" && e.Answer == "" && e.Ref == 0 && e.Err == ""
	bare := e.From == "" && e.To == "" && e.Via == "" && e.Dir == 0 && e.Score == nil && e.Cands == 0 && e.Ties == 0
	switch e.Kind {
	case KindStep:
		prop, ok := r.property(e.Via)
		if !ok || e.From != top.QID || !ValidQID(e.To) || onPath(s.Path, e.To) || s.Dead[e.To] || (e.Dir != 1 && e.Dir != -1) ||
			e.Cands < 1 || e.Ties < 1 || e.Ties > e.Cands || !none {
			return invalid("pas")
		}
		if checkScore(p, e.Score, prop.Weight) != nil || e.Score.Total < p.StepMin {
			return invalid("pas score")
		}
		if e.Score.Pref != s.pref[prop.Group]*Scale/r.PrefMax {
			return invalid("pas preference")
		}
		s.Path = append(s.Path, PathStep{QID: e.To, Via: e.Via, Seq: e.Seq})
		s.Visited[e.To], s.Stepped[e.To] = true, true
		if s.Steps++; s.Steps > p.StepsMax {
			return invalid("too many steps")
		}
	case KindBack:
		i := slices.IndexFunc(s.Path[:len(s.Path)-1], func(n PathStep) bool { return n.QID == e.To })
		if i < 0 || e.From != top.QID || e.Via != "" || e.Dir != 0 || e.Score != nil || e.Cands != 0 || e.Ties != 0 || !none {
			return invalid("torna")
		}
		s.Dead[e.From] = true
		s.Path = s.Path[:i+1]
		s.lastBack = e.Seq
		if s.Backs++; s.Backs > p.BacksMax {
			return invalid("too many torna")
		}
	case KindFinding:
		if e.From != s.Anchor.QID || e.To != top.QID || len(s.Path)-1 < r.DistMin || e.Reason != ReasonFindingHit || !slices.Equal(e.Path, pathSeqs(s.Path)) ||
			e.Via != "" || e.Dir != 0 || e.Cands != 0 || e.Ties != 0 || e.Answer != "" || e.Ref != 0 || e.Err != "" {
			return invalid("troballa")
		}
		if checkScore(p, e.Score, -1) != nil || e.Score.Total < p.FindMin || e.Score.Nov < p.NovMin || e.Score.Rel < p.RelMin {
			return invalid("troballa score")
		}
		if o, ok := s.Known[e.To]; s.Complete && (!ok || !hasAny(o.Desc, s.Langs, "") || !hasAny(o.Sitelinks, s.Langs, "wiki")) {
			return invalid("troballa without article or description")
		}
		s.Findings = append(s.Findings, e.Seq)
		s.found = append(s.found, e.To)
		via, _ := r.property(top.Via)
		s.findGroup[e.Seq] = via.Group
		closeCycle(s)
	case KindNothing:
		if !slices.Contains(nothingReasons(), e.Reason) || e.From != "" || e.Via != "" || e.Dir != 0 || e.Path != nil || e.Cands != 0 || e.Ties != 0 ||
			e.Answer != "" || e.Ref != 0 || e.Err != "" || (e.To == "") != (e.Score == nil) || (e.To != "" && !ValidQID(e.To)) {
			return invalid("sense_troballa")
		}
		if e.Score != nil && checkScore(p, e.Score, -1) != nil {
			return invalid("sense_troballa score")
		}
		if e.Reason == ReasonBudget && s.Used+r.CallMax <= s.Budget {
			return invalid("pressupost does not match the recorded requests")
		}
		closeCycle(s)
	case KindFailure:
		if !ValidQID(e.To) || e.Err == "" || len(e.Err) > r.ErrMax || !utf8.ValidString(e.Err) || e.From != "" || e.Via != "" || e.Dir != 0 ||
			e.Score != nil || e.Cands != 0 || e.Ties != 0 || e.Path != nil || e.Reason != "" || e.Answer != "" || e.Ref != 0 {
			return invalid("font_fallida")
		}
		closeCycle(s)
	case KindFeedback:
		if !slices.Contains(answers(), e.Answer) || !slices.Contains(s.Findings, e.Ref) || !bare || e.Path != nil || e.Reason != "" || e.Err != "" || e.Obs != nil {
			return invalid("feedback")
		}
		prefer(s, e)
	case KindPause, KindResume:
		if !bare || !none || e.Obs != nil || s.Paused != (e.Kind == KindResume) {
			return invalid("pausa or represa out of order")
		}
		s.Paused = e.Kind == KindPause
	case KindActivate:
		if !bare || !none || e.Obs != nil {
			return invalid("activa_experiencia")
		}
		if err := applyActivate(s, e); err != nil {
			return err
		}
	case KindRestore:
		if !bare || e.Path != nil || e.Reason != "" || e.Answer != "" || e.Err != "" || e.Obs != nil {
			return invalid("restaura")
		}
		if err := applyRestore(s, e); err != nil {
			return err
		}
	default:
		return invalid("kind")
	}
	s.Next++
	if inCycle && !s.Open && s.exp != nil {
		s.afterCycle(e)
	}
	return nil
}

// checkReq validates the cost of each call attached to an in-cycle event: one
// entry per call that delivered observations, each within CallMax, and each
// call affordable before it was made (BUILDER14, BUILDER19).
func checkReq(s *State, e Event, callMax int) error {
	if (e.Req == nil) != (e.Obs == nil) || len(e.Req) > len(e.Obs) {
		return invalid("req does not match obs")
	}
	for _, c := range e.Req {
		if c < 0 || c > callMax || s.Used+callMax > s.Budget {
			return invalid("req outside the budget")
		}
		s.Used += c
	}
	return nil
}

func checkObs(obs []string) error {
	if obs == nil {
		return nil
	}
	if len(obs) == 0 || len(obs) > maxObsPerEvent {
		return invalid("obs")
	}
	for i, h := range obs {
		if !hashRe.MatchString(h) || (i > 0 && obs[i-1] >= h) {
			return invalid("obs")
		}
	}
	return nil
}

// checkScore verifies ranges, DNA-derived weights and the total. strength is
// the property weight Str must equal, or −1 when it is not checked.
func checkScore(p Params, s *Score, strength int) error {
	bad := errors.New("invalid score")
	if s == nil {
		return bad
	}
	for _, f := range []int{s.Rel, s.Nov, s.Str, s.Cont, s.Rep, s.Hub} {
		if f < 0 || f > Scale {
			return bad
		}
	}
	if s.Pref < -Scale || s.Pref > Scale {
		return bad
	}
	if s.RelSat != p.RelSat || s.WRel != p.WRel || s.WNov != p.WNov || s.WStr != p.WStr || s.WPref != p.WPref || s.WCont != p.WCont || s.WRep != p.WRep || s.WHub != p.WHub {
		return bad
	}
	if (strength >= 0 && s.Str != strength) || s.Total != s.Sum() {
		return bad
	}
	return nil
}

func onPath(p []PathStep, q string) bool {
	return slices.ContainsFunc(p, func(n PathStep) bool { return n.QID == q })
}

func pathSeqs(p []PathStep) []int {
	out := make([]int, 0, len(p)-1)
	for _, n := range p[1:] {
		out = append(out, n.Seq)
	}
	return out
}

func (s State) clone() State {
	c := s
	c.DNA, c.Langs, c.Path, c.Findings, c.found = slices.Clone(s.DNA), slices.Clone(s.Langs), slices.Clone(s.Path), slices.Clone(s.Findings), slices.Clone(s.found)
	c.Pending, c.PendingReq, c.anchors = slices.Clone(s.Pending), slices.Clone(s.PendingReq), slices.Clone(s.anchors)
	c.Visited, c.Dead, c.Known = maps.Clone(s.Visited), maps.Clone(s.Dead), maps.Clone(s.Known)
	c.Unchosen, c.Stepped = maps.Clone(s.Unchosen), maps.Clone(s.Stepped)
	c.history, c.expect = maps.Clone(s.history), slices.Clone(s.expect)
	c.pref, c.findGroup = maps.Clone(s.pref), maps.Clone(s.findGroup)
	return c
}
