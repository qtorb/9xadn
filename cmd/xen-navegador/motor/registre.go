package motor

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/projectes"
)

// MaxDesat bounds what the browser may hand back.
const MaxDesat = 32 << 20

// ErrDesat means the saved register cannot be read: it is damaged or it was
// made by another version.
var ErrDesat = errors.New("motor: the saved register is not valid")

// desat is what the browser keeps: the journal v2 byte for byte, its nodes by
// hash and the list items the last cycle could not read.
type desat struct {
	V        int
	Registre string
	Nodes    map[string]string
	Fallides []string
}

// registre implements app.JournalV2 in memory for one organism. Like
// adapter/journal/files, it validates everything it loads and appends.
type registre struct {
	traj  []byte
	nodes map[string][]byte
}

func (r *registre) CreateV2(t projectes.Trajectory) (string, error) {
	if r.traj != nil || len(t.Events) != 0 {
		return "", errors.New("motor: the register is not empty")
	}
	if _, err := projectes.Validate(t, projectes.Store{}); err != nil {
		return "", err
	}
	raw, err := projectes.Encode(t)
	if err != nil {
		return "", err
	}
	r.traj, r.nodes = raw, map[string][]byte{}
	return projectes.Version(t)
}

func (r *registre) LoadV2(xenID string) (projectes.Trajectory, projectes.Store, string, error) {
	fail := func() (projectes.Trajectory, projectes.Store, string, error) {
		return projectes.Trajectory{}, nil, "", ErrDesat
	}
	if len(r.traj) == 0 || len(r.traj) > projectes.MaxTrajectoryBytes {
		return fail()
	}
	t, _, err := projectes.Parse(r.traj, nil)
	if err != nil || (xenID != "" && t.XenID != xenID) {
		return fail()
	}
	store := projectes.Store{}
	for _, e := range t.Events {
		for _, h := range e.Obs {
			if _, ok := store[h]; ok {
				continue
			}
			n, err := projectes.ParseNode(r.nodes[h])
			if err != nil || projectes.NodeHash(n) != h {
				return fail()
			}
			store[h] = n
		}
	}
	if _, err := projectes.Validate(t, store); err != nil {
		return fail()
	}
	v, err := projectes.Version(t)
	return t, store, v, err
}

func (r *registre) AppendV2(xenID, expected string, events []projectes.Event, nodes []projectes.Node) (string, error) {
	t, store, version, err := r.LoadV2(xenID)
	if err != nil {
		return "", err
	}
	if version != expected {
		return "", explore.ErrStale
	}
	t.Events = append(slices.Clip(t.Events), events...)
	t.Anchors = projectes.Anchors(t.Sources, t.Events)
	refs := map[string]bool{}
	for _, e := range events {
		for _, h := range e.Obs {
			refs[h] = true
		}
	}
	add := map[string][]byte{}
	for _, n := range nodes {
		h := projectes.NodeHash(n)
		if !refs[h] {
			return "", errors.New("motor: node not referenced by a new event")
		}
		b, err := projectes.EncodeNode(n)
		if err != nil {
			return "", err
		}
		store[h], add[h] = n, b
	}
	if _, err := projectes.Validate(t, store); err != nil {
		return "", err
	}
	raw, err := projectes.Encode(t)
	if err != nil {
		return "", err
	}
	maps.Copy(r.nodes, add)
	r.traj = raw
	return projectes.Version(t)
}

func obre(s string) (*registre, []string, error) {
	var d desat
	if len(s) > MaxDesat || json.Unmarshal([]byte(s), &d) != nil || d.V != 1 {
		return nil, nil, ErrDesat
	}
	r := &registre{traj: []byte(d.Registre), nodes: map[string][]byte{}}
	for h, n := range d.Nodes {
		r.nodes[h] = []byte(n)
	}
	return r, d.Fallides, nil
}

func (r *registre) desa(fallides []string) (string, error) {
	d := desat{V: 1, Registre: string(r.traj), Nodes: map[string]string{}, Fallides: fallides}
	for h, n := range r.nodes {
		d.Nodes[h] = string(n)
	}
	b, err := json.Marshal(d)
	return string(b), err
}
