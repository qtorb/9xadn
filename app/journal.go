package app

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"

	"github.com/qtorb/9xadn/core"
	"github.com/qtorb/9xadn/explore"
)

// Errors of the use cases, besides the explore.Journal ones.
var (
	ErrPaused        = errors.New("the Xen is paused: no cycle runs")
	ErrNotPaused     = errors.New("the Xen is not paused")
	ErrNoAnchor      = errors.New("the Xen has no anchor yet")
	ErrAnchorWaiting = errors.New("an anchor is already waiting for the next cycle")
	ErrInvalidLife   = errors.New("not a valid Life v1")
	ErrNoExperience  = errors.New("the rules of this Xen have no experience")
	ErrNoCycle       = errors.New("no closed cycle with that number")
	ErrNotActivable  = errors.New("the experience can only be activated once, on a v2-control Xen")
	ErrUnknownRules  = errors.New("unknown rules")
	ErrNoFinding     = errors.New("no troballa with that seq")
	ErrBadAnswer     = errors.New("the answer must be segueix, guarda, per_aqui_no or ja_ho_sabia")
)

// CrearXen creates the trajectory of a Xen from its Life v1. It reads only the
// ID and the DNA, never the name or the events (CTO5, BUILDER26), and records
// Seed = DefaultSeed(ID).
func CrearXen(j explore.Journal, c explore.Clock, life []byte) (string, error) {
	return CrearXenAmb(j, c, life, explore.RulesHash())
}

// CrearXenAmb is CrearXen with the rule table named by rulesHash: v1, v2 (with
// experience) or v2-control (BUILDER62).
func CrearXenAmb(j explore.Journal, c explore.Clock, life []byte, rulesHash string) (string, error) {
	if _, _, ok := explore.RulesByHash(rulesHash); !ok {
		return "", ErrUnknownRules
	}
	l, _, err := core.Parse(string(life), c.Today())
	if err != nil {
		return "", ErrInvalidLife
	}
	t, err := explore.CreateWith(l.ID, explore.DefaultSeed(l.ID), l.DNA, rulesHash)
	if err != nil {
		return "", err
	}
	if _, err := j.Create(t); err != nil {
		return "", err
	}
	return l.ID, nil
}

// Ancorar records a curiosity chosen by the person: the literal text and the
// QID. It applies from the next cycle (BUILDER22). Candidate search (CTO6) is B4.
func Ancorar(j explore.Journal, xenID, qid, text string) (err error) {
	unlock, err := j.Lock(xenID)
	if err != nil {
		return err
	}
	defer release(unlock, &err)
	t, store, version, err := j.Load(xenID)
	if err != nil {
		return err
	}
	s, err := explore.Replay(t, store)
	if err != nil {
		return err
	}
	if s.PendingAnchor() {
		return ErrAnchorWaiting
	}
	a := explore.Anchor{Seq: s.Next, Text: text, QID: qid, By: "person"}
	_, err = j.Append(xenID, version, []explore.Anchor{a}, nil, nil)
	return err
}

// Pausar records a pausa: no cycle runs until Reprendre.
func Pausar(j explore.Journal, c explore.Clock, xenID string) error {
	return mark(j, c, xenID, explore.KindPause)
}

// Reprendre records a represa.
func Reprendre(j explore.Journal, c explore.Clock, xenID string) error {
	return mark(j, c, xenID, explore.KindResume)
}

func mark(j explore.Journal, c explore.Clock, xenID, kind string) (err error) {
	unlock, err := j.Lock(xenID)
	if err != nil {
		return err
	}
	defer release(unlock, &err)
	t, store, version, err := j.Load(xenID)
	if err != nil {
		return err
	}
	s, err := explore.Replay(t, store)
	if err != nil {
		return err
	}
	switch {
	case kind == explore.KindPause && s.Paused:
		return ErrPaused
	case kind == explore.KindResume && !s.Paused:
		return ErrNotPaused
	}
	e := explore.Event{Seq: s.Next, Day: c.Today(), Kind: kind}
	_, err = j.Append(xenID, version, nil, []explore.Event{e}, nil)
	return err
}

// RestaurarExperiencia appends a restaura: the tendencies go back to their
// value when cycle n closed, or to zero with n = 0 (09 §4). It rewrites
// nothing: the journal stays append-only and the restaura can itself be undone.
func RestaurarExperiencia(j explore.Journal, c explore.Clock, xenID string, n int) (err error) {
	unlock, err := j.Lock(xenID)
	if err != nil {
		return err
	}
	defer release(unlock, &err)
	t, store, version, err := j.Load(xenID)
	if err != nil {
		return err
	}
	s, err := explore.Replay(t, store)
	if err != nil {
		return err
	}
	if !s.Experienced() {
		return ErrNoExperience
	}
	if _, ok := s.History()[n]; n != 0 && !ok {
		return ErrNoCycle
	}
	e, err := explore.Restore(s, c.Today(), n)
	if err != nil {
		return err
	}
	_, err = j.Append(xenID, version, nil, []explore.Event{e}, nil)
	return err
}

// Respondre appends the answer of the person to troballa ref (CTO35):
// segueix, guarda, per_aqui_no or ja_ho_sabia. From now on the relation group
// of the pas that reached it weighs more or less in the score.
func Respondre(j explore.Journal, c explore.Clock, xenID string, ref int, answer string) (err error) {
	if !slices.Contains([]string{"segueix", "guarda", "per_aqui_no", "ja_ho_sabia"}, answer) {
		return ErrBadAnswer
	}
	unlock, err := j.Lock(xenID)
	if err != nil {
		return err
	}
	defer release(unlock, &err)
	t, store, version, err := j.Load(xenID)
	if err != nil {
		return err
	}
	s, err := explore.Replay(t, store)
	if err != nil {
		return err
	}
	if !slices.Contains(s.Findings, ref) {
		return ErrNoFinding
	}
	e, err := explore.Feedback(s, c.Today(), ref, answer)
	if err != nil {
		return err
	}
	_, err = j.Append(xenID, version, nil, []explore.Event{e}, nil)
	return err
}

// ActivarExperiencia appends an activa_experiencia (CTO29): a v2-control Xen
// switches to the v2 rules from now on, with the tendencies at 0. It goes only
// forward and only once; the journal stays append-only.
func ActivarExperiencia(j explore.Journal, c explore.Clock, xenID string) (err error) {
	unlock, err := j.Lock(xenID)
	if err != nil {
		return err
	}
	defer release(unlock, &err)
	t, store, version, err := j.Load(xenID)
	if err != nil {
		return err
	}
	s, err := explore.Replay(t, store)
	if err != nil {
		return err
	}
	if !s.Activable() {
		return ErrNotActivable
	}
	e, err := explore.Activate(s, c.Today())
	if err != nil {
		return err
	}
	_, err = j.Append(xenID, version, nil, []explore.Event{e}, nil)
	return err
}

// release gives the lock back; a failure to release is reported if nothing
// else failed.
func release(unlock func() error, err *error) {
	if e := unlock(); e != nil && *err == nil {
		*err = e
	}
}

// Result describes what ExecutarCicle did.
type Result struct {
	Skipped  bool            // a cycle already ran today: nothing written (BUILDER24)
	Cycle    int             // number of the cycle that ran
	Events   []explore.Event // events appended
	Requests int             // requests the Graph port declared, failed calls included
	Version  string          // journal version after the write
}

// ExecutarCicle runs today's cycle of a Xen and stores it with one Append: the
// events and every observation they reference. At most one cycle runs per day.
// If ctx is cancelled it writes nothing and returns ErrInterrupted. A stale
// version (another writer) is returned as explore.ErrStale, also without writing.
func ExecutarCicle(ctx context.Context, j explore.Journal, g explore.Graph, c explore.Clock, xenID string, budget int) (res Result, err error) {
	if g == nil {
		return Result{}, errors.New("no graph")
	}
	unlock, err := j.Lock(xenID)
	if err != nil {
		return Result{}, err
	}
	defer release(unlock, &err)
	day := c.Today()
	t, store, version, err := j.Load(xenID)
	if err != nil {
		return Result{}, err
	}
	s, err := explore.Replay(t, store)
	switch {
	case err != nil:
		return Result{}, err
	case s.Paused:
		return Result{}, ErrPaused
	case s.LastCycle > 0 && s.CycleDay == day:
		return Result{Skipped: true, Cycle: s.LastCycle, Version: version}, nil
	case len(s.Path) == 0 && !s.PendingAnchor():
		return Result{}, ErrNoAnchor
	}
	out, added, req, err := run(ctx, t, store, live{g}, day, s.LastCycle+1, budget)
	if err != nil {
		return Result{Requests: req}, err
	}
	if ctx.Err() != nil {
		return Result{Requests: req}, ErrInterrupted
	}
	events := out.Events[len(t.Events):]
	obs := make([]explore.Observation, 0, len(added))
	for _, h := range slices.Sorted(maps.Keys(added)) {
		obs = append(obs, added[h])
	}
	v, err := j.Append(xenID, version, nil, events, obs)
	if err != nil {
		return Result{Requests: req}, err
	}
	return Result{Cycle: s.LastCycle + 1, Events: events, Requests: req, Version: v}, nil
}

// Report describes a successful verification.
type Report struct {
	Cycles, Events, Observations int
}

// MismatchError says where a re-run cycle differs from the journal.
type MismatchError struct{ Seq int }

func (e *MismatchError) Error() string {
	return "verify: the journal differs from the re-run from event " + strconv.Itoa(e.Seq)
}

// Verificar re-runs every cycle from an empty trajectory, with no source: the
// observations, the declared costs and the failures all come from what the
// journal stored (BUILDER25). The result must equal the stored journal byte for
// byte. Events outside cycles (pausa, represa, feedback, restaura, activa_experiencia) are the person's and are
// carried over, then validated by Replay. It requires a complete store (BUILDER13).
func Verificar(j explore.Journal, xenID string) (Report, error) {
	t, store, _, err := j.Load(xenID)
	if err != nil {
		return Report{}, err
	}
	if s, err := explore.Replay(t, store); err != nil || !s.Complete {
		return Report{}, errors.New("verify: the journal does not replay with its observations")
	}
	want, err := explore.Encode(t)
	if err != nil {
		return Report{}, err
	}
	rebuilt := t
	rebuilt.Anchors, rebuilt.Events = []explore.Anchor{}, []explore.Event{}
	rep := Report{Observations: len(store)}
	for i := 0; i < len(t.Events); {
		e := t.Events[i]
		if e.Cycle == 0 {
			rebuilt.Events = append(rebuilt.Events, e)
			i++
			continue
		}
		k := i
		for k < len(t.Events) && t.Events[k].Cycle == e.Cycle {
			k++
		}
		recorded := t.Events[i:k]
		rebuilt.Anchors = anchorsUpTo(t.Anchors, len(rebuilt.Events)+1)
		out, _, _, err := run(context.Background(), rebuilt, store, newStored(recorded, store), e.Day, e.Cycle, e.Budget)
		if err != nil {
			return Report{}, &MismatchError{Seq: e.Seq}
		}
		got := out.Events[len(rebuilt.Events):]
		for n := range max(len(got), len(recorded)) {
			if n >= len(got) || n >= len(recorded) || !sameEvent(got[n], recorded[n]) {
				return Report{}, &MismatchError{Seq: e.Seq + n}
			}
		}
		rebuilt.Events = out.Events
		rep.Cycles++
		i = k
	}
	rebuilt.Anchors = t.Anchors
	got, err := explore.Encode(rebuilt)
	if err != nil || string(got) != string(want) {
		return Report{}, &MismatchError{Seq: len(t.Events)}
	}
	rep.Events = len(t.Events)
	return rep, nil
}

func anchorsUpTo(all []explore.Anchor, next int) []explore.Anchor {
	out := []explore.Anchor{}
	for _, a := range all {
		if a.Seq <= next {
			out = append(out, a)
		}
	}
	return out
}

func sameEvent(a, b explore.Event) bool {
	x, errA := explore.Encode(explore.Trajectory{Events: []explore.Event{a}})
	y, errB := explore.Encode(explore.Trajectory{Events: []explore.Event{b}})
	return errA == nil && errB == nil && string(x) == string(y)
}

// stored replays one recorded cycle: it serves only observations the cycle's
// events reference, with the cost recorded for each call, and the recorded
// font_fallida when the cycle reaches the call that failed. Anything else is a
// font_fallida that will not match the journal.
type stored struct {
	obs   map[string]explore.Observation // QID → observation read in this cycle
	exp   map[string]explore.Observation // QID → observation expanded in this cycle
	costs []int                          // Req of the events, in order
	call  int
	fail  *explore.Event
}

func newStored(recorded []explore.Event, store explore.Store) *stored {
	st := &stored{obs: map[string]explore.Observation{}, exp: map[string]explore.Observation{}}
	for _, e := range recorded {
		for _, h := range e.Obs {
			o := store[h]
			if o.Expanded {
				st.exp[o.QID] = o
			} else {
				st.obs[o.QID] = o
			}
		}
		st.costs = append(st.costs, e.Req...)
	}
	for _, e := range slices.Backward(recorded) {
		if e.Kind != explore.KindAdjust { // ajust follow the event that closes the cycle
			if e.Kind == explore.KindFailure {
				st.fail = &e
			}
			break
		}
	}
	return st
}

func (st *stored) observe(_ context.Context, req explore.Request, _ []string) ([]explore.Observation, int, string, string) {
	ask := req.QIDs()
	if st.call >= len(st.costs) {
		if st.fail != nil && slices.Contains(ask, st.fail.To) {
			return nil, 0, st.fail.To, st.fail.Err
		}
		return nil, 0, ask[0], "verificació: crida que el registre no recull"
	}
	out := make([]explore.Observation, 0, len(ask))
	for i, q := range ask {
		from := st.obs
		if req.Expand != "" && i == len(ask)-1 {
			from = st.exp
		}
		o, ok := from[q]
		if !ok {
			return nil, 0, q, "verificació: observació no desada"
		}
		out = append(out, o)
	}
	cost := st.costs[st.call]
	st.call++
	return out, cost, "", ""
}
