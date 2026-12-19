package explore

import (
	"errors"
	"maps"
	"slices"
)

// The Xen's own experience (rules v2, 09 and CTO12): two small tendencies,
// rebuilt from the journal, that retouch w_nov, w_rel and LlindarPas within
// the range of their DNA formula. The DNA and the rules never change.

const (
	axisO = 0 // obertura
	axisT = 1 // tenacitat
)

func axisName(a int) string { return []string{AxisOpenness, AxisTenacity}[a] }

// Effective returns the weights and thresholds of a DNA under rules r with
// tendencies o (obertura) and t (tenacitat): w_nov + 3·o, w_rel − 3·o and
// LlindarPas − 2·t, each clamped to the range of its formula (09 §2.2). Rules
// without experience, or with it switched off, give Derive(dna).
func Effective(dna []int, r Rules, o, t int) Params {
	p := Derive(dna)
	e := r.Experiencia
	if e == nil || !e.Enabled {
		return p
	}
	p.WNov = clampTo(p.WNov+e.UnitNov*o, r.WNov)
	p.WRel = clampTo(p.WRel-e.UnitRel*o, r.WRel)
	p.StepMin = clampTo(p.StepMin-e.UnitStepMin*t, r.StepMin)
	return p
}

// clampTo keeps v within the values formula f can give: Base … Base+Mul.
func clampTo(v int, f Formula) int {
	lo, hi := f.Base, f.Base+f.Mul
	if lo > hi {
		lo, hi = hi, lo
	}
	return min(max(v, lo), hi)
}

// Bounds returns the cap of the tendencies and the quiet cycles for one step
// back to 0 of a DNA: Cap = 2 + 4·Pla/100 and Repòs = 1 + Con/25 (09 §2.3).
func Bounds(dna []int, e *Experience) (capacity, rest int) {
	return derive(e.Cap, dna), derive(e.Rest, dna)
}

// Params are the weights in force for the next decision: the DNA plus the
// experience. Tendencies only change between cycles (09 §3.2).
func (s State) Params() Params {
	if s.exp == nil {
		return Derive(s.DNA)
	}
	r := v1()
	r.Experiencia = s.exp
	return Effective(s.DNA, r, s.Openness, s.Tenacity)
}

// Experienced reports whether the journal's rules carry an active experience block.
func (s State) Experienced() bool { return s.exp != nil }

func (s State) tendency(a int) int {
	if a == axisO {
		return s.Openness
	}
	return s.Tenacity
}

func (s *State) setTendency(a, v int) {
	if a == axisO {
		s.Openness = v
	} else {
		s.Tenacity = v
	}
}

// limits are the bounds of a tendency: obertura −Cap…+Cap, tenacitat 0…+Cap.
func (s State) limits(a int) (int, int) {
	capacity, _ := Bounds(s.DNA, s.exp)
	if a == axisO {
		return -capacity, capacity
	}
	return 0, capacity
}

// signal is what one closed cycle says about one axis.
type signal struct {
	hit   bool // a signal on this axis (even if two cancel out, 09 §2.3)
	delta int
	name  string
	ref   int
}

// afterCycle runs when a cycle closes with its last event e. On a complete
// state it works out the ajust the cycle owes (s.expect); on an incomplete one
// it lets the recorded ajust follow and checks their shape (BUILDER60).
func (s *State) afterCycle(e Event) {
	s.history[s.Cycle] = [2]int{s.Openness, s.Tenacity}
	// font_fallida and sense_troballa/pressupost are neutral: no signal, and
	// they do not count as quiet cycles either (09 §1.2).
	if e.Kind == KindFailure || (e.Kind == KindNothing && e.Reason == ReasonBudget) {
		return
	}
	// The sequera run (CTO26): a troballa resets it, a cycle without one adds
	// to it, and the signal fires at every multiple of Repòs.
	_, rest := Bounds(s.DNA, s.exp)
	if e.Kind == KindNothing {
		s.drought++
	} else {
		s.drought = 0
	}
	if !s.Complete {
		s.adjusting, s.adjAxes = true, [2]bool{}
		return
	}
	p := Derive(s.DNA) // BacksMax and RelMin: experience never touches them
	var sig [2]signal
	switch e.Kind {
	case KindNothing:
		if s.drought%rest == 0 {
			sig[axisO] = signal{true, 1, SignalDrought, e.Seq}
		}
	case KindFinding:
		if s.repeated(e.To) {
			sig[axisO] = signal{true, 1, SignalRepeated, e.Seq}
		}
		if e.Score.Rel < p.RelMin+s.exp.FarMargin {
			if sig[axisO].hit {
				sig[axisO] = signal{hit: true} // the two cancel out
			} else {
				sig[axisO] = signal{true, -1, SignalFar, e.Seq}
			}
		}
	}
	if s.Backs >= p.BacksMax {
		sig[axisT] = signal{true, 1, SignalDeadEnd, s.lastBack}
	}
	next := s.Next
	for a := range 2 {
		v := s.tendency(a)
		lo, hi := s.limits(a)
		move, name, ref := 0, "", 0
		if sig[a].hit {
			s.quiet[a] = 0
			if sig[a].delta != 0 && v+sig[a].delta*s.exp.Step >= lo && v+sig[a].delta*s.exp.Step <= hi {
				move, name, ref = sig[a].delta, sig[a].name, sig[a].ref
			}
		} else if s.quiet[a]++; s.quiet[a] >= rest && v != 0 {
			move, name, ref = -sign(v), SignalRest, e.Seq
			s.quiet[a] = 0
		}
		if move == 0 {
			continue
		}
		s.expect = append(s.expect, Event{Seq: next, Day: s.Day, Cycle: s.Cycle, Kind: KindAdjust,
			Axis: axisName(a), Delta: move, Signal: name, Value: v + move*s.exp.Step, Ref: ref})
		next++
	}
}

// repeated reports whether the classes of q have Jaccard ≥ 50 with those of
// one of the previous 5 troballes (09 §1.1).
func (s State) repeated(q string) bool {
	prev := s.found[:len(s.found)-1]
	prev = prev[max(0, len(prev)-s.exp.RepeatWindow):]
	return slices.ContainsFunc(prev, func(f string) bool {
		return jaccard(s.Known[q].Classes, s.Known[f].Classes) >= s.exp.RepeatJaccard
	})
}

func sign(v int) int {
	if v < 0 {
		return -1
	}
	return 1
}

// applyAdjust validates an ajust against what the closed cycle owes (complete
// state) or against its shape (incomplete state), and applies it.
func applyAdjust(s *State, e Event) error {
	bad := invalid("ajust")
	if s.exp == nil || s.Open || e.From != "" || e.To != "" || e.Via != "" || e.Dir != 0 || e.Score != nil || e.Cands != 0 || e.Ties != 0 ||
		e.Path != nil || e.Obs != nil || e.Req != nil || e.Budget != 0 || e.Reason != "" || e.Answer != "" || e.Err != "" {
		return bad
	}
	a := slices.Index([]string{AxisOpenness, AxisTenacity}, e.Axis)
	if a < 0 {
		return bad
	}
	if s.Complete {
		if len(s.expect) == 0 || !sameAdjust(s.expect[0], e) {
			return invalid("ajust does not match the experience of the cycle")
		}
		s.expect = s.expect[1:]
	} else {
		v := s.tendency(a)
		lo, hi := s.limits(a)
		valid := map[string]bool{
			AxisOpenness + SignalDrought: e.Delta == 1, AxisOpenness + SignalRepeated: e.Delta == 1,
			AxisOpenness + SignalFar: e.Delta == -1, AxisTenacity + SignalDeadEnd: e.Delta == 1,
			AxisOpenness + SignalRest: v != 0 && e.Delta == -sign(v), AxisTenacity + SignalRest: v != 0 && e.Delta == -sign(v),
		}
		if !s.adjusting || s.adjAxes[a] || !valid[e.Axis+e.Signal] || e.Value != v+e.Delta*s.exp.Step || e.Value < lo || e.Value > hi ||
			e.Cycle != s.Cycle || e.Day != s.Day || e.Ref < s.first || e.Ref >= e.Seq {
			return bad
		}
		s.adjAxes[a] = true
	}
	s.setTendency(a, e.Value)
	s.history[s.Cycle] = [2]int{s.Openness, s.Tenacity}
	s.Next++
	return nil
}

// sameAdjust compares the fields an ajust carries; the others are checked empty
// by applyAdjust.
func sameAdjust(a, b Event) bool {
	return a.Seq == b.Seq && a.Day == b.Day && a.Cycle == b.Cycle && a.Kind == b.Kind && a.Axis == b.Axis &&
		a.Delta == b.Delta && a.Signal == b.Signal && a.Value == b.Value && a.Ref == b.Ref
}

// applyRestore validates and applies a restaura: the tendencies go back to
// their value when cycle Ref closed, or to zero with Ref 0 (09 §4). It
// rewrites nothing and is the only experience event the engine does not emit.
func applyRestore(s *State, e Event) error {
	if s.exp == nil || e.Ref < 0 {
		return invalid("restaura")
	}
	v, ok := [2]int{}, e.Ref == 0
	if !ok {
		v, ok = s.history[e.Ref]
	}
	if !ok {
		return invalid("restaura to a cycle that does not exist")
	}
	s.Openness, s.Tenacity, s.quiet, s.drought = v[0], v[1], [2]int{}, 0
	return nil
}

// applyActivate switches a v2-control journal to the v2 rules (CTO29): only
// forward, once, outside a cycle (apply checks it), and only to the v2 table
// in force. From here Replay applies v2 with the tendencies at 0; the cycles
// before keep no experience, so restaura cannot reach them.
func applyActivate(s *State, e Event) error {
	if !s.control || e.Rules != RulesHashV2() {
		return invalid("activa_experiencia: only once, from v2-control to v2")
	}
	s.exp, s.control = RulesV2().Experiencia, false
	s.Openness, s.Tenacity, s.quiet, s.drought = 0, 0, [2]int{}, 0
	return nil
}

// Activate builds the activa_experiencia of a v2-control journal, checked
// against the state.
func Activate(s State, day int) (Event, error) {
	e := Event{Seq: s.Next, Day: day, Kind: KindActivate, Rules: RulesHashV2()}
	c := s.clone()
	if err := apply(&c, e); err != nil {
		return Event{}, err
	}
	return e, nil
}

// Activable reports whether the journal is v2-control with the experience not
// activated yet (CTO29).
func (s State) Activable() bool { return s.control }

// Restore builds the restaura that brings the tendencies back to their value
// when cycle n closed (0: to zero), checked against the state.
func Restore(s State, day, n int) (Event, error) {
	if s.exp == nil {
		return Event{}, errors.New("the rules of this journal have no experience")
	}
	e := Event{Seq: s.Next, Day: day, Kind: KindRestore, Ref: n}
	c := s.clone()
	if err := apply(&c, e); err != nil {
		return Event{}, err
	}
	return e, nil
}

// History returns, for each closed cycle, the tendencies after its ajust.
func (s State) History() map[int][2]int { return maps.Clone(s.history) }

// Chain explains the tendencies in force at one event: for each axis
// (obertura, tenacitat), the ajust that built its value since it was last 0.
// The deltas of a chain add up to the tendency (09 §3.3, E3).
type Chain [2][]Event

// Chains returns, for every event of t (by seq), the chain in force when it
// was decided. It reads only the journal, which Replay has already checked.
func Chains(t Trajectory) map[int]Chain {
	var cur Chain
	byCycle := map[int]Chain{} // closed cycle → chain after its ajust
	out := make(map[int]Chain, len(t.Events))
	for _, e := range t.Events {
		out[e.Seq] = cur
		switch e.Kind {
		case KindAdjust:
			a := slices.Index([]string{AxisOpenness, AxisTenacity}, e.Axis)
			if a < 0 {
				continue
			}
			if e.Value == 0 {
				cur[a] = nil
			} else {
				cur[a] = append(slices.Clip(cur[a]), e)
			}
			byCycle[e.Cycle] = cur
		case KindRestore:
			cur = byCycle[e.Ref] // Ref 0: no chain
		default:
			if e.Cycle > 0 {
				byCycle[e.Cycle] = cur
			}
		}
	}
	return out
}
