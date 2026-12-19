package graph

import (
	"context"
	"errors"
	"maps"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

// AdaptRow is one seed of the adaptation test (CTO35, 02 §5.2).
type AdaptRow struct {
	Seed        uint64
	Anchor      string
	Group       string // group of the pas that reached the first troballa: the one the per_aqui_no is about
	With, Plain int    // ‰ of the pas of that group in the cycles after the answer, with and without it
	Lower       bool   // With < Plain
}

// Adapt is the result of the adaptation test: the frequency of the group must
// go down after a per_aqui_no in ≥ Need seeds, and nothing changes without
// feedback (every Pref 0).
type Adapt struct {
	Rows       []AdaptRow
	Lowered    int
	Need       int
	After      int  // cycles looked at after the answer
	PlainZero  bool // no pas of the plain runs has a Pref
	NoTroballa int  // seeds without a troballa before AdaptFirstMax cycles (they count as not lowered)
	Passed     bool
}

// AdaptFirstMax is the most cycles the adaptation test waits for a first
// troballa; AdaptAfter is how many cycles it looks at after the answer: the
// life of a per_aqui_no with the balanced DNA (−250, 50 forgotten per day).
const (
	AdaptFirstMax = 7
	AdaptAfter    = 5
)

// Adaptation runs the adaptation test of CTO35 on one world with the balanced
// DNA, rules v1 and the given budget. Seed s explores anchors[(s−1) mod n]
// until its first troballa; then the same journal goes on for AdaptAfter
// cycles twice, with a per_aqui_no to that troballa and without it.
func Adaptation(ctx context.Context, d *fixture.Data, anchors []string, seeds, budget int) (Adapt, error) {
	res := Adapt{Need: (seeds*25 + 29) / 30, After: AdaptAfter, PlainZero: true}
	if d == nil || len(anchors) == 0 || seeds < 1 {
		return res, errors.New("lab: invalid adaptation config")
	}
	r := explore.RulesV1()
	group := func(pid string) string {
		for _, p := range r.Properties {
			if p.PID == pid {
				return p.Group
			}
		}
		return ""
	}
	cycles := func(tr explore.Trajectory, store explore.Store, from, n int) (explore.Trajectory, explore.Store, error) {
		store = maps.Clone(store)
		for c := from; c < from+n; c++ {
			next, added, err := app.Cicle(ctx, tr, store, &fixture.Graph{D: d}, c, c, budget)
			if err != nil {
				return tr, store, err
			}
			tr = next
			maps.Copy(store, added)
		}
		return tr, store, nil
	}
	share := func(events []explore.Event, g string) (int, bool) {
		steps, hits, zero := 0, 0, true
		for _, e := range events {
			if e.Kind != explore.KindStep {
				continue
			}
			steps++
			if group(e.Via) == g {
				hits++
			}
			zero = zero && e.Score.Pref == 0
		}
		return 1000 * hits / max(1, steps), zero
	}
	for seed := uint64(1); seed <= uint64(seeds); seed++ {
		row := AdaptRow{Seed: seed, Anchor: anchors[(int(seed)-1)%len(anchors)]}
		tr, err := explore.New(LabXen, seed, r.Balanced[:], explore.Anchor{Text: "àncora sintètica del Lab", QID: row.Anchor, By: "curator"})
		if err != nil {
			return res, err
		}
		store, find, c := explore.Store{}, -1, 1
		for ; find < 0 && c <= AdaptFirstMax; c++ {
			if tr, store, err = cycles(tr, store, c, 1); err != nil {
				return res, err
			}
			for i, e := range tr.Events {
				if e.Kind == explore.KindFinding {
					find = i
				}
			}
		}
		if find < 0 {
			res.NoTroballa++
			res.Rows = append(res.Rows, row)
			continue
		}
		row.Group = group(tr.Events[find-1].Via) // the pas that reached the troballa
		s, err := explore.Replay(tr, store)
		if err != nil {
			return res, err
		}
		fb, err := explore.Feedback(s, c-1, tr.Events[find].Seq, "per_aqui_no")
		if err != nil {
			return res, err
		}
		answered := tr
		answered.Events = append(append([]explore.Event(nil), tr.Events...), fb)
		with, _, err := cycles(answered, store, c, AdaptAfter)
		if err != nil {
			return res, err
		}
		plain, _, err := cycles(tr, store, c, AdaptAfter)
		if err != nil {
			return res, err
		}
		row.With, _ = share(with.Events[len(answered.Events):], row.Group)
		row.Plain, _ = share(plain.Events[len(tr.Events):], row.Group)
		_, zero := share(plain.Events, row.Group)
		res.PlainZero = res.PlainZero && zero
		row.Lower = row.With < row.Plain
		if row.Lower {
			res.Lowered++
		}
		res.Rows = append(res.Rows, row)
	}
	res.Passed = res.Lowered >= res.Need && res.PlainZero
	return res, nil
}
