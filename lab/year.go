// Package lab models a synthetic habitat with a discrete virtual clock.
package lab

import "math/rand/v2"

type Genome struct {
	Curiosity, Prudence, Persistence, Plasticity, Social, Focus, Retention, Efficiency, Initiative int
}
type State struct {
	Day, Tick, Balance, Spent, Findings, Confirmed, Dropped, Archived int
	Drives                                                            [6]int
	Interest, Pending, Attempts, Success                              [3]int
	Counts                                                            [10]int
}
type Step struct {
	Before, After State
	Scores        [10]int
	Cost          [10]int
	Yield         [3]int
	Action        int
}
type Run struct {
	Version  int
	Seed     uint64
	Adaptive bool
	DNA      Genome
	Log      []Step
}

func New(adapt bool) Run {
	return Run{1, 1, adapt, Genome{80, 65, 75, 70, 45, 55, 60, 70, 40}, nil}
}
func (r Run) Current() State {
	if len(r.Log) > 0 {
		return r.Log[len(r.Log)-1].After
	}
	return State{Balance: 100, Day: 1, Interest: [3]int{50, 50, 50}, Drives: [6]int{60, 50, 30, 0, 0, 0}}
}

// Advance runs eight opportunities per day. Each action occupies exactly one slot.
func (r *Run) Advance(days int) {
	for range days {
		for range 8 {
			s := r.Current()
			if s.Tick == 8 {
				s.Day++
				s.Tick = 0
				s.Balance = 100
			}
			e := decide(s, r.DNA, r.Adaptive, r.Seed)
			r.Log = append(r.Log, e)
		}
	}
}

func decide(s State, g Genome, learn bool, seed uint64) Step {
	e := Step{Before: s, Cost: [10]int{18, 18, 18, 14, 14, 14, 8, 7, 3, 0}}
	// Rotate the productive terrain every 60 days. All arms see identical weather.
	for i := range 3 {
		e.Yield[i] = [3]int{85, 50, 20}[(i+(s.Day-1)/60)%3]
	}
	d := s.Drives
	for i := range 3 {
		e.Scores[i] = d[0] + d[1]/2 + g.Curiosity/4 + g.Initiative/5 + s.Interest[i] - 50 - s.Pending[i]*7
		e.Scores[i+3] = d[4] + g.Persistence/4 + g.Focus/5 + s.Interest[i]/3 + s.Pending[i]*4
		if s.Pending[i] == 0 {
			e.Scores[i+3] = -1
		}
	}
	e.Scores[6] = d[2] + g.Social/3
	e.Scores[7] = d[3] + g.Retention/4
	if s.Confirmed == s.Archived {
		e.Scores[7] = -1
	}
	weakest := -1
	for i, n := range s.Pending {
		if n > 0 && (weakest < 0 || s.Interest[i] < s.Interest[weakest]) {
			weakest = i
		}
	}
	e.Scores[8] = -1
	if weakest >= 0 {
		e.Scores[8] = 77 - s.Interest[weakest] + g.Prudence/2 + s.Pending[weakest]*5
	}
	e.Scores[9] = d[5] + g.Prudence/6
	weather := rand.New(rand.NewPCG(seed, uint64(s.Day*8+s.Tick)))
	best := -1
	for i, c := range e.Cost {
		if c > 0 {
			e.Cost[i] = c - g.Efficiency/40
		}
		if e.Cost[i] > s.Balance {
			e.Scores[i] = -1
		}
	}
	for _, i := range weather.Perm(10) {
		if e.Scores[i] > best {
			e.Action = i
			best = e.Scores[i]
		}
	}
	a := e.Action
	s.Tick++
	s.Counts[a]++
	s.Spent += e.Cost[a]
	s.Balance -= e.Cost[a]
	for i, v := range [6]int{16, 12, 14, 0, 9, 13} {
		d[i] = min(100, d[i]+v)
	}
	switch {
	case a < 3:
		s.Attempts[a]++
		// A deterministic sample for each territory and clock slot, independent of policy.
		hit := weather.IntN(100) < e.Yield[a]
		change := -1
		if hit {
			s.Pending[a]++
			s.Findings++
			s.Success[a]++
			change = 1
			d[1] = 0
		}
		if learn {
			// Estimate yield with a bounded moving average.
			s.Interest[a] += ((50 + 50*change) - s.Interest[a]) * (1 + g.Plasticity/20) / 20
		}
		d[0] = 0
	case a < 6:
		s.Pending[a-3]--
		s.Confirmed++
		d[4] = 0
		d[3] = min(100, d[3]+36)
	case a == 6:
		d[2] = 0 // synthetic encounter
	case a == 7:
		s.Archived = s.Confirmed
		d[3] = 0
	case a == 8:
		s.Pending[weakest]--
		s.Dropped++
		d[4] = 0
	case a == 9:
		d[5] = 0
	}
	s.Drives = d
	e.After = s
	return e
}
