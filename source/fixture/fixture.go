// Package fixture is a Source adapter over a local, hand-built synthetic graph.
// It does no network access. Reading the file is the caller's job.
package fixture

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/explore"
)

// MaxBytes bounds the fixture file before decoding.
const MaxBytes = 8 << 20

// File is the on-disk format. Synthetic must be true: this adapter refuses to
// load anything that does not declare itself synthetic.
type File struct {
	Version   int
	Synthetic bool
	Note      string
	Nodes     []Node
}

// Node is one entity with its outgoing statements. Incoming statements are
// derived. ExtraInDegree simulates the in-degree of a real hub.
type Node struct {
	QID           string
	Rev           string
	Label         map[string]string `json:",omitempty"`
	Desc          map[string]string `json:",omitempty"`
	Classes       []string          `json:",omitempty"`
	Sitelinks     map[string]string `json:",omitempty"`
	Edges         []Out             `json:",omitempty"`
	ExtraInDegree int               `json:",omitempty"`
}

// Out is one outgoing statement.
type Out struct{ P, Q string }

// Graph holds the validated observations by QID.
type Graph struct {
	obs map[string]explore.Observation
}

// Load parses and validates a fixture file.
func Load(raw []byte) (*Graph, error) {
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
	g := &Graph{obs: map[string]explore.Observation{}}
	for _, n := range f.Nodes {
		if _, dup := g.obs[n.QID]; dup || n.ExtraInDegree < 0 {
			return nil, fmt.Errorf("fixture node %q duplicated or invalid", n.QID)
		}
		g.obs[n.QID] = explore.Observation{QID: n.QID, Rev: n.Rev, Label: n.Label, Desc: n.Desc,
			Classes: n.Classes, Sitelinks: n.Sitelinks, InDegree: n.ExtraInDegree}
	}
	for _, n := range f.Nodes {
		for _, e := range n.Edges {
			o := g.obs[n.QID]
			o.Edges = append(o.Edges, explore.Edge{P: e.P, Q: e.Q, Dir: 1})
			g.obs[n.QID] = o
			if t, ok := g.obs[e.Q]; ok {
				t.Edges = append(t.Edges, explore.Edge{P: e.P, Q: n.QID, Dir: -1})
				t.InDegree++
				g.obs[e.Q] = t
			}
		}
	}
	for q, o := range g.obs {
		slices.SortFunc(o.Edges, func(a, b explore.Edge) int {
			return strings.Compare(fmt.Sprintf("%s %s %+d", a.P, a.Q, a.Dir), fmt.Sprintf("%s %s %+d", b.P, b.Q, b.Dir))
		})
		if err := explore.ValidateObservation(o); err != nil {
			return nil, fmt.Errorf("fixture node %s: %v", q, err)
		}
		g.obs[q] = o
	}
	return g, nil
}

// Nodes returns the QIDs of the graph, sorted.
func (g *Graph) Nodes() []string {
	out := make([]string, 0, len(g.obs))
	for q := range g.obs {
		out = append(out, q)
	}
	slices.Sort(out)
	return out
}

// Peek returns an observation without counting it as a Source call (tests only).
func (g *Graph) Peek(q string) (explore.Observation, bool) {
	o, ok := g.obs[q]
	return o, ok
}

// ErrNotFound is returned for a QID the fixture does not contain.
var ErrNotFound = errors.New("no existeix al fixture")

// Source serves the graph through the explore.Source port. It can fail on
// demand to test font_fallida.
type Source struct {
	G          *Graph
	FailOnCall int    // 1-based Get call that fails; 0 never
	FailQID    string // QID that always fails; empty never
	Calls      int
}

// Get implements explore.Source.
func (s *Source) Get(q string) (explore.Observation, error) {
	s.Calls++
	if s.Calls == s.FailOnCall || q == s.FailQID {
		return explore.Observation{}, fmt.Errorf("fallada simulada a %s", q)
	}
	o, ok := s.G.obs[q]
	if !ok {
		return explore.Observation{}, ErrNotFound
	}
	return o, nil
}
