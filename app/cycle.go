// Package app holds the use cases. It orchestrates the ports around the pure
// explore domain. From the project it imports explore and, only to read a
// Life v1 in CrearXen, core (06 §2, rules 2 and 5).
package app

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/qtorb/9xadn/explore"
)

// ErrInterrupted means the context was cancelled during a cycle. Nothing was
// written: an interruption is never a font_fallida (BUILDER20).
var ErrInterrupted = errors.New("cycle interrupted, nothing written")

// source is where the cycle loop gets observations: the Graph port when the
// cycle is live, or the journal itself when Verificar re-runs it (BUILDER25).
// It returns the observations and their declared cost, or the QID and message
// of a font_fallida.
type source interface {
	observe(ctx context.Context, ask explore.Request, langs []string) (obs []explore.Observation, req int, qid, problem string)
}

// Cicle runs one cycle in memory: Need → Graph.Observe → Step until a troballa,
// sense_troballa or font_fallida. It is the only place that applies the request
// budget and turns a port error into font_fallida (06 §3).
//
// store holds the observations the journal already references (nil means none);
// the result returns the trajectory with the new events and the new
// observations to keep. Neither input is modified. ExecutarCicle wraps it with
// the Journal and the Clock.
func Cicle(ctx context.Context, t explore.Trajectory, store explore.Store, g explore.Graph, day, cycle, budget int) (explore.Trajectory, explore.Store, error) {
	if g == nil {
		return explore.Trajectory{}, nil, errors.New("no graph")
	}
	out, added, _, err := run(ctx, t, store, live{g}, day, cycle, budget)
	return out, added, err
}

// run is the cycle loop shared by Cicle, ExecutarCicle and Verificar. It also
// returns the requests the source declared, including those of a failed call.
func run(ctx context.Context, t explore.Trajectory, store explore.Store, src source, day, cycle, budget int) (explore.Trajectory, explore.Store, int, error) {
	r := explore.RulesV1()
	if ctx == nil || budget < 1 || budget > r.MaxBudget {
		return explore.Trajectory{}, nil, 0, errors.New("invalid context or budget")
	}
	if store == nil {
		store = explore.Store{}
	}
	s, err := explore.Replay(t, store)
	if err != nil {
		return explore.Trajectory{}, nil, 0, err
	}
	if s, err = explore.Begin(s, day, cycle, budget); err != nil {
		return explore.Trajectory{}, nil, 0, err
	}
	out := t
	out.DNA, out.Anchors = slices.Clone(t.DNA), slices.Clone(t.Anchors)
	out.Engine.Langs = slices.Clone(t.Engine.Langs)
	out.Events = slices.Clip(slices.Clone(t.Events))
	added := explore.Store{}
	used, declared := 0, 0
	for {
		if ctx.Err() != nil {
			return explore.Trajectory{}, nil, declared, ErrInterrupted
		}
		var d explore.Decision
		need := explore.Need(s)
		if need.Empty() {
			s, d = explore.Step(s, nil, 0)
		} else if used+r.CallMax > budget {
			s, d = explore.OutOfBudget(s)
		} else {
			ask := explore.Request{Read: need.Read[:min(len(need.Read), r.BatchMax)], Expand: need.Expand}
			obs, req, qid, problem := src.observe(ctx, ask, s.Langs)
			declared += max(0, req)
			// Checked before the answer is looked at: a call cut by the
			// context is an interruption whatever the source returned.
			if ctx.Err() != nil {
				return explore.Trajectory{}, nil, declared, ErrInterrupted
			}
			used += max(0, req)
			if problem != "" {
				s, d = explore.Failure(s, qid, problem)
			} else {
				for _, o := range obs {
					added[explore.ObsHash(o)] = o
				}
				s, d = explore.Step(s, obs, req)
			}
		}
		if d.Err != nil {
			return explore.Trajectory{}, nil, declared, d.Err
		}
		out.Events = append(out.Events, d.Events...)
		if d.Done {
			break
		}
	}
	all := maps.Clone(store)
	maps.Copy(all, added)
	if _, err := explore.Replay(out, all); err != nil {
		return explore.Trajectory{}, nil, declared, errors.New("cycle produced an invalid journal: " + err.Error())
	}
	return out, added, declared, nil
}

// live is the source of a real cycle: the Graph port.
type live struct{ g explore.Graph }

func (l live) observe(ctx context.Context, ask explore.Request, langs []string) ([]explore.Observation, int, string, string) {
	obs, req, err := l.g.Observe(ctx, ask.Read, ask.Expand)
	qid, problem := check(ask, obs, req, err, explore.RulesV1().CallMax, langs)
	return obs, req, qid, problem
}

// check turns anything wrong with a port answer into the QID and message of a font_fallida.
func check(req0 explore.Request, obs []explore.Observation, req int, err error, callMax int, langs []string) (string, string) {
	ask := req0.QIDs()
	if err != nil {
		var oe *explore.ObserveError
		if errors.As(err, &oe) && slices.Contains(ask, oe.QID) {
			return oe.QID, err.Error()
		}
		return ask[0], err.Error()
	}
	if req < 0 || req > callMax {
		return ask[0], "el port ha declarat un cost de peticions fora del contracte"
	}
	if len(obs) != len(ask) {
		return ask[0], "el port no ha retornat totes les entitats demanades"
	}
	for i, o := range obs {
		expanded := req0.Expand != "" && i == len(ask)-1
		if o.QID != ask[i] || o.Expanded != expanded || explore.ValidateObservation(o, langs) != nil {
			return ask[i], "observació invàlida"
		}
	}
	return "", ""
}
