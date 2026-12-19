// Package app holds the use cases. It orchestrates the ports around the pure
// explore domain and imports nothing else from the project.
package app

import (
	"errors"
	"maps"
	"slices"

	"github.com/qtorb/9xadn/explore"
)

// ExecutarCicle runs one cycle: Need → Graph.Observe → Step until a troballa,
// sense_troballa or font_fallida. It is the only place that applies the request
// budget and turns a port error into font_fallida (06 §3).
//
// store holds the observations the journal already references (nil means none); the result
// returns the trajectory with the new events and the new observations to keep.
// Neither input is modified.
func ExecutarCicle(t explore.Trajectory, store explore.Store, g explore.Graph, day, cycle, budget int) (explore.Trajectory, explore.Store, error) {
	r := explore.RulesV1()
	if g == nil || budget < 1 || budget > r.MaxBudget {
		return explore.Trajectory{}, nil, errors.New("invalid graph or budget")
	}
	if store == nil {
		store = explore.Store{}
	}
	s, err := explore.Replay(t, store)
	if err != nil {
		return explore.Trajectory{}, nil, err
	}
	if s, err = explore.Begin(s, day, cycle); err != nil {
		return explore.Trajectory{}, nil, err
	}
	out := t
	out.DNA, out.Anchors = slices.Clone(t.DNA), slices.Clone(t.Anchors)
	out.Engine.Langs = slices.Clone(t.Engine.Langs)
	out.Events = slices.Clip(slices.Clone(t.Events))
	added := explore.Store{}
	used := 0
	for {
		var d explore.Decision
		need := explore.Need(s)
		if len(need) == 0 {
			s, d = explore.Step(s, nil)
		} else if used+r.CallMax > budget {
			s, d = explore.OutOfBudget(s)
		} else {
			ask := need[:min(len(need), r.BatchMax)]
			obs, req, err := g.Observe(ask)
			used += max(0, req)
			switch qid, problem := check(ask, obs, req, err, r.CallMax, s.Langs); {
			case problem != "":
				s, d = explore.Failure(s, qid, problem)
			default:
				for _, o := range obs {
					added[explore.ObsHash(o)] = o
				}
				s, d = explore.Step(s, obs)
			}
		}
		if d.Err != nil {
			return explore.Trajectory{}, nil, d.Err
		}
		out.Events = append(out.Events, d.Events...)
		if d.Done {
			break
		}
	}
	all := maps.Clone(store)
	maps.Copy(all, added)
	if _, err := explore.Replay(out, all); err != nil {
		return explore.Trajectory{}, nil, errors.New("cycle produced an invalid journal: " + err.Error())
	}
	return out, added, nil
}

// check turns anything wrong with a port answer into the QID and message of a font_fallida.
func check(ask []string, obs []explore.Observation, req int, err error, callMax int, langs []string) (string, string) {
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
		if o.QID != ask[i] || explore.ValidateObservation(o, langs) != nil {
			return ask[i], "observació invàlida"
		}
	}
	return "", ""
}
