package explore

import (
	"bytes"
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

// New starts a trajectory with its first anchor. The seed is recorded as given.
func New(xenID string, seed uint64, dna []int, a Anchor) (Trajectory, error) {
	a.Seq = 1
	t := Trajectory{
		Version: 1, XenID: xenID, DNA: slices.Clone(dna), Seed: seed,
		Engine:  Engine{Version: EngineVersion, RulesHash: RulesHash(), Langs: v1().Langs},
		Anchors: []Anchor{a}, Events: []Event{},
	}
	if _, err := Replay(t, Store{}); err != nil {
		return Trajectory{}, err
	}
	return t, nil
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
	if t.Version != 1 || !uuidRe.MatchString(t.XenID) || len(t.DNA) != Traits {
		return State{}, invalid("header")
	}
	for _, v := range t.DNA {
		if v < 0 || v > r.Scale {
			return State{}, invalid("dna")
		}
	}
	if t.Engine.Version != EngineVersion || t.Engine.RulesHash != RulesHash() || !validLangs(t.Engine.Langs) {
		return State{}, invalid("engine, rules hash or langs")
	}
	if t.Events == nil || len(t.Events) > MaxEvents {
		return State{}, invalid("events")
	}
	if len(t.Anchors) < 1 || len(t.Anchors) > maxAnchors || t.Anchors[0].Seq != 1 {
		return State{}, invalid("anchors")
	}
	for i, a := range t.Anchors {
		if (i > 0 && a.Seq <= t.Anchors[i-1].Seq) || a.Seq > len(t.Events)+1 || !ValidQID(a.QID) || !slices.Contains(anchorBy(), a.By) ||
			strings.TrimSpace(a.Text) == "" || !utf8.ValidString(a.Text) || utf8.RuneCountInString(a.Text) > maxAnchorText {
			return State{}, invalid("anchors")
		}
	}
	s := State{
		XenID: t.XenID, DNA: slices.Clone(t.DNA), Seed: t.Seed, Langs: slices.Clone(t.Engine.Langs),
		Visited: map[string]bool{}, Dead: map[string]bool{}, Known: map[string]Observation{},
		Next: 1, Complete: store != nil, anchors: slices.Clone(t.Anchors),
	}
	setAnchor(&s)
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
				s.Known[o.QID] = o
			}
		}
		if err := apply(&s, e); err != nil {
			return State{}, err
		}
	}
	if s.Open {
		return State{}, invalid("last cycle not closed")
	}
	if rest := len(s.anchors) - s.nextAnchor; rest > 1 || (rest == 1 && s.anchors[s.nextAnchor].Seq != s.Next) {
		return State{}, invalid("anchors")
	}
	return s, nil
}

func setAnchor(s *State) {
	s.Anchor = s.anchors[s.nextAnchor]
	s.Path = []PathStep{{QID: s.Anchor.QID}}
	s.Visited[s.Anchor.QID] = true
	s.nextAnchor++
}

// Begin opens a cycle on a complete State.
func Begin(s State, day, cycle int) (State, error) {
	if !s.Complete {
		return State{}, errors.New("state rebuilt without observations cannot continue")
	}
	s = s.clone()
	if err := openCycle(&s, day, cycle); err != nil {
		return State{}, err
	}
	return s, nil
}

func openCycle(s *State, day, cycle int) error {
	if s.Open || cycle < 1 || cycle <= s.LastCycle || day < s.LastDay || day > maxDay {
		return invalid("cycle or day")
	}
	s.Open, s.Day, s.Cycle, s.LastDay, s.LastCycle = true, day, cycle, day, cycle
	s.Steps, s.Backs, s.Pending = 0, 0, nil
	s.Unchosen, s.Stepped = map[string]Score{}, map[string]bool{}
	if s.nextAnchor < len(s.anchors) && s.anchors[s.nextAnchor].Seq == s.Next {
		setAnchor(s)
	}
	return nil
}

func closeCycle(s *State) {
	s.Open, s.Pending, s.Unchosen, s.Stepped = false, nil, nil, nil
}

// apply validates one event against State and applies it. Replay and Step share it.
func apply(s *State, e Event) error {
	r := v1()
	p := Derive(s.DNA)
	if e.Seq != s.Next {
		return invalid("seq not consecutive")
	}
	inCycle := e.Kind == KindStep || e.Kind == KindBack || e.Kind == KindFinding || e.Kind == KindNothing || e.Kind == KindFailure
	if inCycle {
		if !s.Open {
			if err := openCycle(s, e.Day, e.Cycle); err != nil {
				return err
			}
		}
		if e.Cycle != s.Cycle || e.Day != s.Day {
			return invalid("event outside its cycle")
		}
	} else {
		if e.Cycle != 0 || s.Open || e.Day < s.LastDay || e.Day > maxDay {
			return invalid("event outside cycle")
		}
		s.LastDay = e.Day
	}
	if s.nextAnchor < len(s.anchors) && s.anchors[s.nextAnchor].Seq <= e.Seq {
		return invalid("anchor must start a cycle")
	}
	top := s.Path[len(s.Path)-1]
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
		closeCycle(s)
	case KindNothing:
		if !slices.Contains(nothingReasons(), e.Reason) || e.From != "" || e.Via != "" || e.Dir != 0 || e.Path != nil || e.Cands != 0 || e.Ties != 0 ||
			e.Answer != "" || e.Ref != 0 || e.Err != "" || (e.To == "") != (e.Score == nil) || (e.To != "" && !ValidQID(e.To)) {
			return invalid("sense_troballa")
		}
		if e.Score != nil && checkScore(p, e.Score, -1) != nil {
			return invalid("sense_troballa score")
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
	case KindPause, KindResume:
		if !bare || !none || e.Obs != nil {
			return invalid("pausa")
		}
	default:
		return invalid("kind")
	}
	s.Next++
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
	if s.WRel != p.WRel || s.WNov != p.WNov || s.WStr != p.WStr || s.WPref != p.WPref || s.WCont != p.WCont || s.WRep != p.WRep || s.WHub != p.WHub {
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
	c.DNA, c.Langs, c.Path, c.Findings = slices.Clone(s.DNA), slices.Clone(s.Langs), slices.Clone(s.Path), slices.Clone(s.Findings)
	c.Pending, c.anchors = slices.Clone(s.Pending), slices.Clone(s.anchors)
	c.Visited, c.Dead, c.Known = maps.Clone(s.Visited), maps.Clone(s.Dead), maps.Clone(s.Known)
	c.Unchosen, c.Stepped = maps.Clone(s.Unchosen), maps.Clone(s.Stepped)
	return c
}
