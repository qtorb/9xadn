package explore

import "context"

// Output ports (06 §4). Adapters live in adapter/…; only package app calls them.
// The domain declares them and never calls them.

// Graph is the knowledge graph.
//
// Observe reads the entities of read, without their incoming links, and
// expands expand (at most one, CTO33): its Observation carries In, InDegree
// and Expanded. It returns the reads in order and then the expansion, and how
// many requests the call cost. A call with at most Rules.BatchMax QIDs in all
// must declare at most Rules.CallMax requests (one batched entity read plus
// one search for the incoming links of expand); the use case refuses a call it
// cannot pay for and treats a larger declaration as a port failure.
// ctx lets the caller interrupt a call (BUILDER20); an interrupted cycle is
// never recorded, so it is never a font_fallida.
type Graph interface {
	Observe(ctx context.Context, read []string, expand string) (obs []Observation, requests int, err error)
}

// ObserveError lets an adapter say which entity failed. Any other error is
// attributed to the first QID of the call.
type ObserveError struct {
	QID string
	Err error
}

func (e *ObserveError) Error() string { return e.QID + ": " + e.Err.Error() }
func (e *ObserveError) Unwrap() error { return e.Err }

// Journal is the log (registre) of the Xens: it keeps trajectories and the
// observations they reference, addressed by ObsHash (BUILDER21). The version of a journal is Version(t): the SHA-256
// of its canonical JSON. Every write is checked against the expected version
// and validated with Extend before anything is stored, so an adapter never
// keeps an invalid journal.
type Journal interface {
	// Create stores a new trajectory. It fails with ErrExists if there is one.
	Create(t Trajectory) (version string, err error)
	// Load returns the trajectory, every observation its events reference and its version.
	Load(xenID string) (t Trajectory, store Store, version string, err error)
	// Append adds anchors, events and the observations they reference, in one
	// write, if the stored version is still expected. Otherwise ErrStale and nothing is written.
	Append(xenID, expected string, anchors []Anchor, events []Event, obs []Observation) (version string, err error)
	// Lock gives this writer the Xen until unlock is called, or fails with
	// ErrBusy if another writer has it. A use case holds it from Load to
	// Append, so two processes never run the same cycle (BUILDER29). Append
	// takes the lock by itself when the caller does not hold it.
	Lock(xenID string) (unlock func() error, err error)
}

// Clock gives the current UTC day. Only package app reads it; the domain
// receives the day as a parameter.
type Clock interface {
	Today() int
}

// JournalError is a sentinel error of the Journal port. It is a constant so
// that the domain keeps no mutable package state.
type JournalError string

func (e JournalError) Error() string { return string(e) }

// Errors every Journal adapter returns, comparable with errors.Is.
const (
	ErrNoXen  JournalError = "journal: no trajectory for this Xen"
	ErrExists JournalError = "journal: the Xen already has a trajectory"
	ErrStale  JournalError = "journal: stale version, nothing written"
	ErrBusy   JournalError = "journal: another writer holds the lock"
)
