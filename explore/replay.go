package explore

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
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
	maxObsPerEvent     = 256
	maxEngineLangs     = 5
)

var errInvalid = errors.New("invalid trajectory")

func invalid(why string) error { return errors.New("invalid trajectory: " + why) }

var answers = []string{"segueix", "guarda", "per_aqui_no", "ja_ho_sabia"}
var anchorBy = []string{"person", "curator", "engine"}
var nothingReasons = []string{ReasonSteps, ReasonBudget, ReasonNoCands}

// New starts a trajectory for a Xen with its first anchor.
func New(xenID string, dna []int, a Anchor) (Trajectory, error) {
	a.Seq = 1
	t := Trajectory{
		Version: 1,
		XenID:   xenID,
		DNA:     append([]int(nil), dna...),
		Engine:  Engine{Version: EngineVersion, RulesHash: RulesHash(), Langs: append([]string(nil), v1.Langs...)},
		Anchors: []Anchor{a},
		Events:  []Event{},
	}
	if _, err := Replay(t); err != nil {
		return Trajectory{}, err
	}
	return t, nil
}

// Encode returns the canonical JSON of a trajectory.
func Encode(t Trajectory) ([]byte, error) { return json.Marshal(t) }

// Parse decodes a journal strictly, validates it and rebuilds its State.
func Parse(raw []byte) (Trajectory, State, error) {
	var t Trajectory
	if len(raw) > MaxTrajectoryBytes {
		return Trajectory{}, State{}, invalid("too large")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&t) != nil || d.Decode(new(any)) != io.EOF {
		return Trajectory{}, State{}, invalid("not strict JSON")
	}
	s, err := Replay(t)
	if err != nil {
		return Trajectory{}, State{}, err
	}
	return t, s, nil
}

// Replay validates a trajectory and rebuilds the derived State from its events.
func Replay(t Trajectory) (State, error) {
	r := v1
	if t.Version != 1 || !uuidRe.MatchString(t.XenID) {
		return State{}, invalid("header")
	}
	if len(t.DNA) != Traits {
		return State{}, invalid("dna")
	}
	for _, v := range t.DNA {
		if v < 0 || v > r.Scale {
			return State{}, invalid("dna")
		}
	}
	if t.Engine.Version != EngineVersion || t.Engine.RulesHash != RulesHash() {
		return State{}, invalid("engine or rules hash")
	}
	if len(t.Engine.Langs) < 1 || len(t.Engine.Langs) > maxEngineLangs {
		return State{}, invalid("langs")
	}
	for i, l := range t.Engine.Langs {
		if !langRe.MatchString(l) || slices.Contains(t.Engine.Langs[:i], l) {
			return State{}, invalid("langs")
		}
	}
	if t.Events == nil || len(t.Events) > MaxEvents {
		return State{}, invalid("events")
	}
	if len(t.Anchors) < 1 || len(t.Anchors) > maxAnchors || t.Anchors[0].Seq != 1 {
		return State{}, invalid("anchors")
	}
	for i, a := range t.Anchors {
		if (i > 0 && a.Seq <= t.Anchors[i-1].Seq) || a.Seq > len(t.Events)+1 || !ValidQID(a.QID) || !slices.Contains(anchorBy, a.By) ||
			strings.TrimSpace(a.Text) == "" || !utf8.ValidString(a.Text) || utf8.RuneCountInString(a.Text) > maxAnchorText {
			return State{}, invalid("anchors")
		}
	}
	w := weights(r, t.DNA)
	s := State{Visited: map[string]bool{}, Dead: map[string]bool{}, Next: 1}
	next := 0 // index of the next anchor to apply
	setAnchor := func() {
		s.Anchor = t.Anchors[next]
		s.Path = []PathStep{{QID: s.Anchor.QID}}
		s.Visited[s.Anchor.QID] = true
		next++
	}
	setAnchor()
	open, steps, found := false, 0, 0
	for i, e := range t.Events {
		if e.Seq != i+1 {
			return State{}, invalid("seq not consecutive")
		}
		if e.Day < s.LastDay || e.Day > maxDay {
			return State{}, invalid("day")
		}
		s.LastDay = e.Day
		inCycle := e.Kind == KindStep || e.Kind == KindBack || e.Kind == KindFinding || e.Kind == KindNothing || e.Kind == KindFailure
		if inCycle {
			if e.Cycle < 1 {
				return State{}, invalid("cycle")
			}
			if !open {
				if e.Cycle <= s.LastCycle {
					return State{}, invalid("cycle order")
				}
				open, steps, found = true, 0, 0
				s.LastCycle = e.Cycle
				if next < len(t.Anchors) && t.Anchors[next].Seq == e.Seq {
					setAnchor()
				}
			} else if e.Cycle != s.LastCycle {
				return State{}, invalid("cycle not closed")
			}
		} else if e.Cycle != 0 || open {
			return State{}, invalid("event outside cycle")
		}
		if next < len(t.Anchors) && t.Anchors[next].Seq <= e.Seq {
			return State{}, invalid("anchor must start a cycle")
		}
		if err := checkObs(e.Obs); err != nil {
			return State{}, err
		}
		top := s.Path[len(s.Path)-1]
		switch e.Kind {
		case KindStep:
			p, ok := r.property(e.Via)
			if !ok || e.From != top.QID || !ValidQID(e.To) || onPath(s.Path, e.To) || s.Dead[e.To] || (e.Dir != 1 && e.Dir != -1) ||
				e.Cands < 1 || e.Ties < 1 || e.Ties > e.Cands || e.Path != nil || e.Reason != "" || e.Answer != "" || e.Ref != 0 || e.Err != "" {
				return State{}, invalid("pas")
			}
			if err := checkScore(r, w, e.Score, p.Weight); err != nil || e.Score.Total < r.StepMin {
				return State{}, invalid("pas score")
			}
			s.Path = append(s.Path, PathStep{QID: e.To, Via: e.Via, Seq: e.Seq})
			s.Visited[e.To] = true
			steps++
		case KindBack:
			if len(s.Path) < 2 || e.From != top.QID || e.To != s.Path[len(s.Path)-2].QID || e.Via != "" || e.Dir != 0 || e.Score != nil ||
				e.Cands != 0 || e.Ties != 0 || e.Path != nil || e.Reason != "" || e.Answer != "" || e.Ref != 0 || e.Err != "" {
				return State{}, invalid("torna")
			}
			s.Dead[e.From] = true
			s.Path = s.Path[:len(s.Path)-1]
			steps++
		case KindFinding:
			if e.From != s.Anchor.QID || e.To != top.QID || len(s.Path)-1 < r.FindDist || e.Reason != ReasonFindingHit || !slices.Equal(e.Path, pathSeqs(s.Path)) ||
				e.Via != "" || e.Dir != 0 || e.Cands != 0 || e.Ties != 0 || e.Answer != "" || e.Ref != 0 || e.Err != "" || found >= r.MaxFound {
				return State{}, invalid("troballa")
			}
			if err := checkScore(r, w, e.Score, -1); err != nil || e.Score.Nov < r.FindNov || e.Score.Rel < r.FindRel.of(t.DNA, r.Scale) {
				return State{}, invalid("troballa score")
			}
			found++
			s.Findings = append(s.Findings, e.Seq)
			open = false
		case KindNothing:
			if !slices.Contains(nothingReasons, e.Reason) || e.From != "" || e.Via != "" || e.Dir != 0 || e.Path != nil || e.Cands != 0 || e.Ties != 0 ||
				e.Answer != "" || e.Ref != 0 || e.Err != "" || (e.To == "") != (e.Score == nil) || (e.To != "" && !ValidQID(e.To)) {
				return State{}, invalid("sense_troballa")
			}
			if e.Score != nil {
				if err := checkScore(r, w, e.Score, -1); err != nil {
					return State{}, invalid("sense_troballa score")
				}
			}
			open = false
		case KindFailure:
			if !ValidQID(e.To) || e.Err == "" || len(e.Err) > r.ErrMax || !utf8.ValidString(e.Err) || e.From != "" || e.Via != "" || e.Dir != 0 ||
				e.Score != nil || e.Cands != 0 || e.Ties != 0 || e.Path != nil || e.Reason != "" || e.Answer != "" || e.Ref != 0 || e.Obs != nil {
				return State{}, invalid("font_fallida")
			}
			open = false
		case KindFeedback:
			if !slices.Contains(answers, e.Answer) || !slices.Contains(s.Findings, e.Ref) || e.From != "" || e.To != "" || e.Via != "" || e.Dir != 0 ||
				e.Score != nil || e.Cands != 0 || e.Ties != 0 || e.Path != nil || e.Reason != "" || e.Err != "" || e.Obs != nil {
				return State{}, invalid("feedback")
			}
		case KindPause, KindResume:
			if e.From != "" || e.To != "" || e.Via != "" || e.Dir != 0 || e.Score != nil || e.Cands != 0 || e.Ties != 0 || e.Path != nil ||
				e.Reason != "" || e.Answer != "" || e.Ref != 0 || e.Err != "" || e.Obs != nil {
				return State{}, invalid("pausa")
			}
		default:
			return State{}, invalid("kind")
		}
		if steps > r.MaxSteps {
			return State{}, invalid("too many steps in cycle")
		}
	}
	if open {
		return State{}, invalid("last cycle not closed")
	}
	s.Next = len(t.Events) + 1
	if next < len(t.Anchors) {
		if next != len(t.Anchors)-1 || t.Anchors[next].Seq != s.Next {
			return State{}, invalid("anchors")
		}
		setAnchor()
	}
	return s, nil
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

// checkScore verifies ranges, DNA-derived weights and the sum. strength is the
// property weight the Str factor must equal, or −1 when it is not checked.
func checkScore(r Rules, w Score, s *Score, strength int) error {
	if s == nil {
		return errInvalid
	}
	for _, f := range []int{s.Rel, s.Nov, s.Str, s.Pref, s.Rep, s.Hub} {
		if f < 0 || f > r.Scale {
			return errInvalid
		}
	}
	if s.WRel != w.WRel || s.WNov != w.WNov || s.WStr != w.WStr || s.WPref != w.WPref || s.WRep != w.WRep || s.WHub != w.WHub {
		return errInvalid
	}
	if (strength >= 0 && s.Str != strength) || s.Total != s.Sum() {
		return errInvalid
	}
	return nil
}

// weights returns a Score carrying only the DNA-derived weights.
func weights(r Rules, dna []int) Score {
	return Score{
		WRel: r.WRel.of(dna, r.Scale), WNov: r.WNov.of(dna, r.Scale), WStr: r.WStr.of(dna, r.Scale),
		WPref: r.WPref.of(dna, r.Scale), WRep: r.WRep.of(dna, r.Scale), WHub: r.WHub.of(dna, r.Scale),
	}
}

func onPath(p []PathStep, q string) bool {
	for _, n := range p {
		if n.QID == q {
			return true
		}
	}
	return false
}

func pathSeqs(p []PathStep) []int {
	out := make([]int, 0, len(p)-1)
	for _, n := range p[1:] {
		out = append(out, n.Seq)
	}
	return out
}
