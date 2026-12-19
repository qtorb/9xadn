package explore

import (
	"fmt"
	"testing"
)

// Unit tests of the experience rule (09 §2.3) on a hand-made complete State:
// each closing event is fed to afterCycle and the ajust it owes are applied.
// Synthetic.

type lab struct {
	s    State
	seq  int
	adjs []Event
}

func newLab(t *testing.T, dna []int) *lab {
	t.Helper()
	e := v2(true).Experiencia
	s := State{DNA: dna, Complete: true, exp: e, history: map[int][2]int{}, Known: map[string]Observation{}, Next: 1}
	return &lab{s: s}
}

// close feeds one cycle that closes with e (troballa classes given by cls).
func (l *lab) close(t *testing.T, e Event, backs int, cls ...string) []Event {
	t.Helper()
	l.s.Cycle++
	l.s.Day = l.s.Cycle
	l.s.first = l.s.Next
	l.s.Backs, l.s.lastBack = backs, 0
	if backs > 0 {
		l.s.lastBack = l.s.Next
	}
	e.Seq, e.Cycle, e.Day = l.s.Next, l.s.Cycle, l.s.Day
	if e.Kind == KindFinding {
		q := fmt.Sprintf("Q%d", 800000+l.s.Cycle)
		e.To = q
		l.s.Known[q] = Observation{QID: q, Classes: cls}
		l.s.found = append(l.s.found, q)
	}
	l.s.Next++
	l.s.afterCycle(e)
	var out []Event
	for len(l.s.expect) > 0 {
		a := l.s.expect[0]
		if err := applyAdjust(&l.s, a); err != nil {
			t.Fatal(err)
		}
		out = append(out, a)
	}
	l.adjs = append(l.adjs, out...)
	return out
}

func finding(rel int) Event { return Event{Kind: KindFinding, Score: &Score{Rel: rel}} }

var (
	drought = Event{Kind: KindNothing, Reason: ReasonSteps}
	failure = Event{Kind: KindFailure}
	budget  = Event{Kind: KindNothing, Reason: ReasonBudget}
)

// fresh is a troballa that is neither repeated nor far: no signal.
func (l *lab) fresh(t *testing.T) []Event {
	return l.close(t, finding(100), 0, fmt.Sprintf("Q7%05d", l.s.Cycle))
}

func TestExperienceRule(t *testing.T) {
	bal := v1().Balanced
	capacity, rest := Bounds(bal[:], v2(true).Experiencia)
	if capacity != 4 || rest != 3 {
		t.Fatalf("ADN 50: Cap %d, Repòs %d; 09 §2.3 says 4 and 3", capacity, rest)
	}
	for _, dna := range [][9]int{v1().Balanced, v1().Deepen, v1().Drift, {100, 100, 100, 100, 100, 100, 100, 100, 100}, {}} {
		capacity, rest := Bounds(dna[:], v2(true).Experiencia)
		l := newLab(t, dna[:])
		// Drought and dead ends up to the cap, and beyond: never over it. The
		// sequera signal fires once every Repòs cycles (CTO26).
		for range 3 * capacity * rest {
			l.close(t, drought, Derive(dna[:]).BacksMax)
			if l.s.Openness > capacity || l.s.Tenacity > capacity {
				t.Fatalf("over the cap: %d %d", l.s.Openness, l.s.Tenacity)
			}
		}
		if l.s.Openness != capacity || l.s.Tenacity != capacity {
			t.Fatalf("drought did not reach the cap: %d %d (cap %d)", l.s.Openness, l.s.Tenacity, capacity)
		}
		p := l.s.Params()
		r := v1()
		if p.WNov < r.WNov.Base || p.WNov > r.WNov.Base+r.WNov.Mul || p.WRel < r.WRel.Base || p.WRel > r.WRel.Base+r.WRel.Mul ||
			p.StepMin < r.StepMin.Base || p.StepMin > r.StepMin.Base+r.StepMin.Mul {
			t.Fatalf("weights out of their range: %+v", p)
		}
		// Neutral cycles move nothing and are not quiet cycles (09 §1.2, F9).
		before, quiet := [2]int{l.s.Openness, l.s.Tenacity}, l.s.quiet
		for _, e := range []Event{failure, budget, failure} {
			if adj := l.close(t, e, Derive(dna[:]).BacksMax); len(adj) != 0 {
				t.Fatalf("neutral cycle adjusted: %+v", adj)
			}
		}
		if [2]int{l.s.Openness, l.s.Tenacity} != before || l.s.quiet != quiet {
			t.Fatal("a neutral cycle changed the experience")
		}
		// Back to 0 in at most Cap·Repòs cycles without a signal (E4).
		n := 0
		for l.s.Openness != 0 || l.s.Tenacity != 0 {
			l.fresh(t)
			if n++; n > capacity*rest {
				t.Fatalf("DNA %v: not back to 0 after %d quiet cycles (Cap·Repòs %d)", dna, n, capacity*rest)
			}
		}
		if n != capacity*rest {
			t.Errorf("DNA %v: back to 0 in %d cycles, expected exactly Cap·Repòs %d", dna, n, capacity*rest)
		}
	}
}

func TestExperienceSignals(t *testing.T) {
	bal := v1().Balanced
	relMin := Derive(bal[:]).RelMin
	l := newLab(t, bal[:])
	if adj := l.close(t, finding(relMin+9), 0, "Qa"); len(adj) != 1 || adj[0].Signal != SignalFar || adj[0].Delta != -1 || adj[0].Value != -1 {
		t.Fatalf("troballa llunyana: %+v", adj)
	}
	if adj := l.close(t, finding(relMin+10), 0, "Qb"); len(adj) != 0 {
		t.Fatalf("Rel = RelacióMin + 10 is not far: %+v", adj)
	}
	// Jaccard({Qa,Qc},{Qa}) = 50: repeated.
	if adj := l.close(t, finding(100), 0, "Qa", "Qc"); len(adj) != 1 || adj[0].Signal != SignalRepeated || adj[0].Value != 0 {
		t.Fatalf("zona repetida: %+v", adj)
	}
	// Repeated and far in the same cycle cancel out, and count as a signal.
	if adj := l.close(t, finding(relMin), 0, "Qb"); len(adj) != 0 {
		t.Fatalf("opposite signals must cancel: %+v", adj)
	}
	if l.s.quiet[axisO] != 0 {
		t.Fatal("a cancelled signal is still a signal")
	}
	// Only the previous 5 troballes count.
	for i := range 5 {
		l.close(t, finding(100), 0, fmt.Sprintf("Qz%d", i))
	}
	if adj := l.close(t, finding(100), 0, "Qa"); len(adj) != 0 && adj[0].Signal == SignalRepeated {
		t.Fatalf("a troballa older than 5 counted: %+v", adj)
	}
	// Drought ref is the sense_troballa; dead end ref is the last torna. The
	// sequera needs Repòs cycles in a row without troballa (CTO26).
	_, rest := Bounds(bal[:], l.s.exp)
	for range rest - 1 {
		if adj := l.close(t, drought, 0); len(adj) != 0 {
			t.Fatalf("sequera before Repòs cycles in a row: %+v", adj)
		}
	}
	adj := l.close(t, drought, Derive(bal[:]).BacksMax)
	if len(adj) != 2 || adj[0].Axis != AxisOpenness || adj[0].Ref != l.s.Next-3 || adj[1].Axis != AxisTenacity || adj[1].Signal != SignalDeadEnd || adj[1].Ref != l.s.first {
		t.Fatalf("drought + dead end: %+v (next %d)", adj, l.s.Next)
	}
	if h := l.s.History()[l.s.Cycle]; h != [2]int{l.s.Openness, l.s.Tenacity} {
		t.Fatalf("history %v", h)
	}
}

// G2 (CTO26): with Repòs r, the sequera signal fires at the r-th, 2r-th…
// cycle without troballa in a row; a troballa resets the run, and a neutral
// cycle neither resets it nor adds to it. For every Repòs from 1 to 5.
func TestDroughtRuns(t *testing.T) {
	for _, con := range []int{0, 25, 50, 75, 100} {
		dna := v1().Balanced
		dna[TraitRetention] = con
		_, rest := Bounds(dna[:], v2(true).Experiencia)
		if rest != 1+con/25 {
			t.Fatalf("Con %d: Repòs %d", con, rest)
		}
		l := newLab(t, dna[:])
		fired := func(adj []Event) bool {
			return len(adj) > 0 && adj[0].Signal == SignalDrought
		}
		run := 0
		for i := 1; i <= 3*rest; i++ {
			adj := l.close(t, drought, 0)
			run++
			if fired(adj) != (run%rest == 0) {
				t.Fatalf("Repòs %d: cycle %d of the run, signal %v", rest, run, fired(adj))
			}
			if i == rest-1 || rest == 1 && i == 1 { // a neutral cycle inside the run: it does not count
				for _, e := range []Event{failure, budget} {
					if adj := l.close(t, e, 0); len(adj) != 0 {
						t.Fatalf("Repòs %d: neutral cycle adjusted: %+v", rest, adj)
					}
				}
			}
		}
		if l.s.drought != 3*rest {
			t.Fatalf("Repòs %d: run %d", rest, l.s.drought)
		}
		l.fresh(t) // a troballa resets the run
		if l.s.drought != 0 {
			t.Fatal("a troballa did not reset the run")
		}
		for i := 1; i <= rest; i++ {
			if adj := l.close(t, drought, 0); fired(adj) != (i == rest) {
				t.Fatalf("Repòs %d: after a troballa, cycle %d signal %v", rest, i, fired(adj))
			}
		}
	}
}

// F5a (CTO27, obligatory): for every DNA with Cap 2–6 and Repòs 1–5, from
// every value of each tendency, quiet cycles bring it back to 0 in at most
// Cap·Repòs cycles, one step every Repòs cycles, and it stays there.
func TestReturnAllDNA(t *testing.T) {
	for _, pla := range []int{0, 25, 50, 75, 100} {
		for _, con := range []int{0, 25, 50, 75, 100} {
			dna := v1().Balanced
			dna[TraitPlasticity], dna[TraitRetention] = pla, con
			capacity, rest := Bounds(dna[:], v2(true).Experiencia)
			if capacity != 2+pla/25 || rest != 1+con/25 {
				t.Fatalf("Pla %d Con %d: Cap %d Repòs %d", pla, con, capacity, rest)
			}
			for o := -capacity; o <= capacity; o++ {
				for ten := 0; ten <= capacity; ten++ {
					l := newLab(t, dna[:])
					l.s.Openness, l.s.Tenacity = o, ten
					steps := max(abs(o), ten) * rest
					for n := 1; n <= capacity*rest+rest; n++ {
						l.fresh(t)
						if n == steps && (l.s.Openness != 0 || l.s.Tenacity != 0) {
							t.Fatalf("Cap %d Repòs %d from (%d,%d): not at 0 after %d quiet cycles", capacity, rest, o, ten, n)
						}
						if n%rest != 0 && n < steps && (l.s.Openness != o-sign(o)*min(abs(o), n/rest) && o != 0) {
							t.Fatalf("Cap %d Repòs %d from (%d,%d): moved between steps", capacity, rest, o, ten)
						}
					}
					if l.s.Openness != 0 || l.s.Tenacity != 0 || steps > capacity*rest {
						t.Fatalf("Cap %d Repòs %d from (%d,%d): ends at (%d,%d)", capacity, rest, o, ten, l.s.Openness, l.s.Tenacity)
					}
				}
			}
		}
	}
}

func abs(v int) int { return max(v, -v) }
