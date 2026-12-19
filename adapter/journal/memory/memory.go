// Package memory is an in-memory explore.Journal, for tests and for the CLI
// until CTO4 decides how journals are stored on disk.
//
// It keeps the same bytes a store on disk would keep: the canonical JSON of the
// trajectory, and each observation as canonical JSON under its hash. Load
// checks both, so tests can alter bytes (Raw, SetRaw) and see the errors a
// damaged store would give.
package memory

import (
	"errors"
	"maps"
	"sync"

	"github.com/qtorb/9xadn/explore"
)

type entry struct {
	traj []byte
	obs  map[string][]byte
}

// Journal implements explore.Journal. The zero value is not usable: call New.
type Journal struct {
	mu     sync.Mutex
	xens   map[string]*entry
	locked map[string]bool
}

// New returns an empty journal.
func New() *Journal { return &Journal{xens: map[string]*entry{}, locked: map[string]bool{}} }

// Lock implements explore.Journal. Appends are serialised by the mutex in any
// case; the lock only refuses a second writer of the same Xen.
func (j *Journal) Lock(xenID string) (func() error, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.locked[xenID] {
		return nil, explore.ErrBusy
	}
	j.locked[xenID] = true
	return func() error {
		j.mu.Lock()
		defer j.mu.Unlock()
		delete(j.locked, xenID)
		return nil
	}, nil
}

// Create implements explore.Journal.
func (j *Journal) Create(t explore.Trajectory) (string, error) {
	if len(t.Events) != 0 {
		return "", errors.New("journal: a new trajectory has no events")
	}
	if _, err := explore.Replay(t, explore.Store{}); err != nil {
		return "", err
	}
	raw, err := explore.Encode(t)
	if err != nil {
		return "", err
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if _, ok := j.xens[t.XenID]; ok {
		return "", explore.ErrExists
	}
	j.xens[t.XenID] = &entry{traj: raw, obs: map[string][]byte{}}
	return explore.Version(t)
}

// Load implements explore.Journal.
func (j *Journal) Load(xenID string) (explore.Trajectory, explore.Store, string, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.load(xenID)
}

func (j *Journal) load(xenID string) (explore.Trajectory, explore.Store, string, error) {
	e, ok := j.xens[xenID]
	if !ok {
		return explore.Trajectory{}, nil, "", explore.ErrNoXen
	}
	t, _, err := explore.Parse(e.traj, nil)
	if err != nil {
		return explore.Trajectory{}, nil, "", err
	}
	if canon, err := explore.Encode(t); err != nil || string(canon) != string(e.traj) || t.XenID != xenID {
		return explore.Trajectory{}, nil, "", errors.New("journal: trajectory is not canonical or belongs to another Xen")
	}
	store := explore.Store{}
	for _, ev := range t.Events {
		for _, h := range ev.Obs {
			raw, ok := e.obs[h]
			if !ok {
				return explore.Trajectory{}, nil, "", errors.New("journal: missing observation " + h)
			}
			o, err := explore.ParseObservation(raw, t.Engine.Langs)
			if err != nil || explore.ObsHash(o) != h {
				return explore.Trajectory{}, nil, "", errors.New("journal: observation does not match its hash " + h)
			}
			store[h] = o
		}
	}
	if _, err := explore.Replay(t, store); err != nil {
		return explore.Trajectory{}, nil, "", err
	}
	v, err := explore.Version(t)
	return t, store, v, err
}

// Append implements explore.Journal. The whole check and write happen under
// one lock, so two writers with the same version cannot both succeed.
func (j *Journal) Append(xenID, expected string, anchors []explore.Anchor, events []explore.Event, obs []explore.Observation) (string, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	t, store, version, err := j.load(xenID)
	if err != nil {
		return "", err
	}
	if version != expected {
		return "", explore.ErrStale
	}
	next, _, err := explore.Extend(t, store, anchors, events, obs)
	if err != nil {
		return "", err
	}
	raw, err := explore.Encode(next)
	if err != nil {
		return "", err
	}
	add := map[string][]byte{}
	for _, o := range obs {
		b, err := explore.EncodeObservation(o)
		if err != nil {
			return "", err
		}
		add[explore.ObsHash(o)] = b
	}
	e := j.xens[xenID]
	maps.Copy(e.obs, add)
	e.traj = raw
	return explore.Version(next)
}

// Raw returns a copy of the stored bytes of a Xen, for tests.
func (j *Journal) Raw(xenID string) (traj []byte, obs map[string][]byte) {
	j.mu.Lock()
	defer j.mu.Unlock()
	e, ok := j.xens[xenID]
	if !ok {
		return nil, nil
	}
	obs = map[string][]byte{}
	for h, b := range e.obs {
		obs[h] = append([]byte(nil), b...)
	}
	return append([]byte(nil), e.traj...), obs
}

// SetRaw replaces the stored bytes of a Xen, for tests that damage a store.
func (j *Journal) SetRaw(xenID string, traj []byte, obs map[string][]byte) {
	j.mu.Lock()
	defer j.mu.Unlock()
	e := &entry{traj: append([]byte(nil), traj...), obs: map[string][]byte{}}
	for h, b := range obs {
		e.obs[h] = append([]byte(nil), b...)
	}
	j.xens[xenID] = e
}
