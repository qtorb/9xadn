// Package fixture adapts a local, hand-built SYNTHETIC graph to the explore.Graph
// port. It does no network access; reading the file is the composition's job.
package fixture

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/explore"
)

// MaxBytes bounds the fixture file before decoding.
const MaxBytes = 8 << 20

// File is the on-disk format. Synthetic must be true and the note must say so.
type File struct {
	Version   int
	Synthetic bool
	Note      string
	Nodes     []Node
}

// Node is one entity with its outgoing and incoming statements, explicit and
// with their property (02 §3.7). InDegree is the total, as a search would report.
type Node struct {
	QID       string
	Rev       string
	Label     map[string]string `json:",omitempty"`
	Desc      map[string]string `json:",omitempty"`
	Classes   []string          `json:",omitempty"`
	Sitelinks map[string]string `json:",omitempty"`
	Edges     []Link            `json:",omitempty"`
	In        []Link            `json:",omitempty"`
	InDegree  int
}

// Link is one statement. Stale marks an incoming link the source no longer
// declares, as a lagging search index would return it.
type Link struct {
	P, Q  string
	Stale bool `json:",omitempty"`
}

// Data is a loaded and validated fixture, already reduced to the accepted languages.
type Data struct {
	obs map[string]explore.Observation
}

// Load parses a fixture and keeps only the accepted languages (minimisation).
func Load(raw []byte, langs []string) (*Data, error) {
	var f File
	if len(raw) > MaxBytes {
		return nil, errors.New("fixture too large")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&f); err != nil || d.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("fixture is not strict JSON: %v", err)
	}
	if f.Version != 1 || !f.Synthetic || !strings.Contains(strings.ToLower(f.Note), "sint") {
		return nil, errors.New("fixture must be version 1 and labelled synthetic")
	}
	out := &Data{obs: map[string]explore.Observation{}}
	byQID := map[string]Node{}
	for _, n := range f.Nodes {
		if _, dup := byQID[n.QID]; dup {
			return nil, fmt.Errorf("fixture node %q duplicated", n.QID)
		}
		byQID[n.QID] = n
	}
	for _, n := range f.Nodes {
		// CTO34: synthetic worlds have no wikis; Wikis follows the in-degree so
		// that the gate and Hub behave as they did with InDegree and CapGrau.
		o := explore.Observation{QID: n.QID, Rev: n.Rev, Classes: n.Classes, InDegree: n.InDegree, Expanded: true,
			Wikis: n.InDegree * explore.RulesV1().WikisCap / SyntheticDegreeCap,
			Label: keep(n.Label, langs, ""), Desc: keep(n.Desc, langs, ""), Sitelinks: keep(n.Sitelinks, langs, "wiki")}
		for _, e := range n.Edges {
			o.Edges = append(o.Edges, explore.Edge{P: e.P, Q: e.Q})
		}
		for _, in := range n.In {
			src, declared := byQID[in.Q], false
			for _, e := range src.Edges {
				declared = declared || (e.P == in.P && e.Q == n.QID)
			}
			if declared == in.Stale {
				return nil, fmt.Errorf("fixture node %s: incoming %s/%s does not match its source", n.QID, in.P, in.Q)
			}
			o.In = append(o.In, in.Q)
		}
		if err := explore.ValidateObservation(o, langs); err != nil {
			return nil, fmt.Errorf("fixture node %s: %v", n.QID, err)
		}
		out.obs[n.QID] = o
	}
	return out, nil
}

func keep(m map[string]string, langs []string, suffix string) map[string]string {
	out := map[string]string{}
	for _, l := range langs {
		if v, ok := m[l+suffix]; ok {
			out[l+suffix] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Nodes returns the QIDs of the graph, sorted.
func (d *Data) Nodes() []string { return slices.Sorted(maps.Keys(d.obs)) }

// SyntheticDegreeCap is the in-degree that maps to WikisCap (CTO34): the
// CapGrau of rules revision 2.
const SyntheticDegreeCap = 5000

// Read is the observation of q as a read returns it (CTO33): without In or InDegree.
func Read(o explore.Observation) explore.Observation {
	o.In, o.InDegree, o.Expanded = nil, 0, false
	return o
}

// Peek returns the expanded observation without a request (tests and analysis only).
func (d *Data) Peek(q string) (explore.Observation, bool) {
	o, ok := d.obs[q]
	return o, ok
}

// ErrNotFound is returned for a QID the fixture does not contain.
var ErrNotFound = errors.New("no existeix al fixture")

// Graph serves Data through explore.Graph. Each call costs one request per
// batch of BatchMax QIDs, like a batched entity read, plus one search when it
// expands an entity (CTO33). It can fail on demand.
type Graph struct {
	D          *Data
	FailOnCall int    // 1-based Observe call that fails; 0 never
	FailQID    string // QID that always fails; empty never
	Calls      int
	Requests   int
}

// Observe implements explore.Graph. A cancelled ctx is reported before any
// work, as a real source would.
func (g *Graph) Observe(ctx context.Context, read []string, expand string) ([]explore.Observation, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	qids := slices.Clone(read)
	if expand != "" {
		qids = append(qids, expand)
	}
	if len(qids) == 0 {
		return nil, 0, nil
	}
	g.Calls++
	batch := explore.RulesV1().BatchMax
	cost := (len(qids) + batch - 1) / batch
	if expand != "" {
		cost++
	}
	g.Requests += cost
	if g.Calls == g.FailOnCall {
		return nil, cost, &explore.ObserveError{QID: qids[0], Err: fmt.Errorf("fallada simulada a la crida %d", g.Calls)}
	}
	out := make([]explore.Observation, 0, len(qids))
	for i, q := range qids {
		o, ok := g.D.obs[q]
		if i < len(read) {
			o = Read(o)
		}
		if q == g.FailQID {
			return nil, cost, &explore.ObserveError{QID: q, Err: errors.New("fallada simulada")}
		}
		if !ok {
			return nil, cost, &explore.ObserveError{QID: q, Err: ErrNotFound}
		}
		out = append(out, o)
	}
	return out, cost, nil
}
