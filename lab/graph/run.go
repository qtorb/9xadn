// Package graph is the graph Lab (B3, encàrrec 04): it runs the real engine
// (app.Cicle) on a fixture for many virtual cycles, with many seeds and DNAs,
// and measures capacity against a random walk. It is composition, like cmd/:
// it may import app, explore and the adapters, and it never touches the
// network. Every figure it produces is VIRTUAL and, with the fixture
// adapter, SYNTHETIC: technical capability (T), not value for people (V).
package graph

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/adapter/journal/memory"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

// LabXen is the XenID of every Lab trajectory: only Seed and DNA vary.
const LabXen = "00000000-0000-4000-8000-00000000000b"

// World is the graph in force from cycle From on (a phase).
type World struct {
	From int
	Data *fixture.Data
}

// AnchorAt is the anchor in force from cycle From on.
type AnchorAt struct {
	From int
	QID  string
}

// RestoreAt is a restaura recorded just before cycle Before: the tendencies go
// back to their value when cycle Cycle closed (0: to zero).
type RestoreAt struct {
	Before, Cycle int
}

// Spec describes one virtual run. The same Spec gives the same result, byte
// for byte.
type Spec struct {
	Rules   string // RulesHash of the table; empty is v1
	DNA     []int
	Seed    uint64
	Worlds  []World    // sorted by From; the first must start at cycle 1
	Anchors []AnchorAt // sorted by From; the first must start at cycle 1
	Cycles  int
	Budget  int // requests per cycle

	Restores []RestoreAt // rules v2 only (09 §4)

	// Source, when set, replaces Worlds: a recorded sample served without the
	// network (CTO36, adapter/record). Worlds must then be empty.
	Source explore.Graph
}

// graphAt is the source the cycle c reads.
func (s Spec) graphAt(c int) explore.Graph {
	if s.Source != nil {
		return s.Source
	}
	return &fixture.Graph{D: s.worldAt(c)}
}

func (s Spec) check() error {
	ok := func(n int, from func(int) int) bool {
		if n == 0 || from(0) != 1 {
			return false
		}
		for i := 1; i < n; i++ {
			if from(i) <= from(i-1) || from(i) > s.Cycles {
				return false
			}
		}
		return true
	}
	worlds := s.Source != nil && len(s.Worlds) == 0 || s.Source == nil && ok(len(s.Worlds), func(i int) int { return s.Worlds[i].From })
	if s.Cycles < 1 || s.Budget < 1 || !worlds ||
		!ok(len(s.Anchors), func(i int) int { return s.Anchors[i].From }) {
		return errors.New("lab: invalid spec (cycles, budget, worlds or anchors)")
	}
	for _, w := range s.Worlds {
		if w.Data == nil {
			return errors.New("lab: world without data")
		}
	}
	return nil
}

// ErrPhaseChanged means that a later world changes or drops an entity the Xen
// has already read. With BUILDER15 the engine would keep serving the old data
// in silence, so the Lab stops instead (BUILDER40, CTO review of PR 27).
var ErrPhaseChanged = errors.New("lab: a later world changes or drops an entity already read")

// opens returns the world that begins at cycle c, if a later phase does.
func (s Spec) opens(c int) (*fixture.Data, bool) {
	for i, w := range s.Worlds {
		if i > 0 && w.From == c {
			return w.Data, true
		}
	}
	return nil, false
}

// unchanged checks that world d serves every observation already read exactly
// as it was read.
func unchanged(d *fixture.Data, read []explore.Observation) error {
	for _, o := range read {
		now, ok := d.Peek(o.QID)
		if !o.Expanded {
			now = fixture.Read(now) // CTO33: a read has no incoming links to compare
		}
		if !ok || explore.ObsHash(now) != explore.ObsHash(o) {
			return ErrPhaseChanged
		}
	}
	return nil
}

// worldAt returns the world in force at cycle c.
func (s Spec) worldAt(c int) *fixture.Data {
	d := s.Worlds[0].Data
	for _, w := range s.Worlds {
		if w.From <= c {
			d = w.Data
		}
	}
	return d
}

// Run executes the spec with app.Cicle in memory (BUILDER27): virtual day =
// cycle number. A new anchor is recorded before the cycle it starts. The
// result is the engine's own journal and observations.
func Run(ctx context.Context, s Spec) (explore.Trajectory, explore.Store, error) {
	if err := s.check(); err != nil {
		return explore.Trajectory{}, nil, err
	}
	t, err := explore.CreateWith(LabXen, s.Seed, s.DNA, cmp.Or(s.Rules, explore.RulesHash()))
	if err != nil {
		return explore.Trajectory{}, nil, err
	}
	store := explore.Store{}
	next := 0
	for c := 1; c <= s.Cycles; c++ {
		if d, ok := s.opens(c); ok {
			if err := unchanged(d, slices.Collect(maps.Values(store))); err != nil {
				return explore.Trajectory{}, nil, err
			}
		}
		for _, r := range s.Restores {
			if r.Before == c {
				st, err := explore.Replay(t, store)
				if err != nil {
					return explore.Trajectory{}, nil, err
				}
				e, err := explore.Restore(st, c, r.Cycle)
				if err != nil {
					return explore.Trajectory{}, nil, err
				}
				t.Events = append(t.Events, e)
			}
		}
		if next < len(s.Anchors) && s.Anchors[next].From == c {
			t.Anchors = append(t.Anchors, explore.Anchor{Seq: len(t.Events) + 1, Text: "àncora del Lab (sintètica)", QID: s.Anchors[next].QID, By: "curator"})
			next++
		}
		out, added, err := app.Cicle(ctx, t, store, s.graphAt(c), c, c, s.Budget)
		if err != nil {
			return explore.Trajectory{}, nil, err
		}
		t = out
		maps.Copy(store, added)
	}
	return t, store, nil
}

// Verify checks that a Lab trajectory is the engine's: it replays, and the
// Verificar of B2 re-runs it from what was stored, byte for byte (L3).
func Verify(t explore.Trajectory, store explore.Store) error {
	if _, err := explore.Replay(t, store); err != nil {
		return err
	}
	j := memory.New()
	head := t
	head.Events = []explore.Event{}
	head.Anchors = slices.DeleteFunc(slices.Clone(t.Anchors), func(a explore.Anchor) bool { return a.Seq > 1 })
	v, err := j.Create(head)
	if err != nil {
		return err
	}
	rest := slices.DeleteFunc(slices.Clone(t.Anchors), func(a explore.Anchor) bool { return a.Seq <= 1 })
	obs := make([]explore.Observation, 0, len(store))
	for _, h := range slices.Sorted(maps.Keys(store)) {
		obs = append(obs, store[h])
	}
	if _, err := j.Append(LabXen, v, rest, t.Events, obs); err != nil {
		return err
	}
	_, err = app.Verificar(j, LabXen)
	return err
}
