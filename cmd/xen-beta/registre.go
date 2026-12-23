package main

import (
	"errors"
	"strconv"

	"github.com/qtorb/9xadn/projectes"
)

// desat is the register as the browser keeps it: the trajectory as one JSON
// text, each node by its hash, and a version that grows by one each write.
type desat struct {
	Versio      int
	Trajectoria []byte
	Nodes       map[string][]byte
}

// magatzem keeps the register between visits. In the browser it is
// IndexedDB; Desa writes the trajectory and the nodes in one transaction and
// refuses, with errVersio, if the version it finds is not the one expected.
type magatzem interface {
	Llegeix() (*desat, error) // nil: nothing kept
	Desa(esperada int, trajectoria []byte, nodes map[string][]byte) error
}

var (
	errVersio  = errors.New("xen-beta: the register changed under this page")
	errMigs    = errors.New("xen-beta: a read failed for a passing reason; the cycle is not saved")
	errNoXen   = errors.New("xen-beta: no register")
	errCorrupt = errors.New("xen-beta: the register kept does not pass the checks")
)

// registre implements app.JournalV2 for one organism. With m == nil it lives
// only while the page is open.
type registre struct {
	m      magatzem
	t      projectes.Trajectory
	store  projectes.Store
	versio int
	te     bool
	// refusa is asked before a cycle is written: true means do not.
	refusa func() bool
}

// carrega reads what the browser keeps, checking every node against its hash.
func (j *registre) carrega() error {
	j.te, j.t, j.store, j.versio = false, projectes.Trajectory{}, projectes.Store{}, 0
	if j.m == nil {
		return nil
	}
	d, err := j.m.Llegeix()
	if err != nil {
		return err
	}
	if d == nil {
		return nil
	}
	store := projectes.Store{}
	for h, raw := range d.Nodes {
		n, err := projectes.ParseNode(raw)
		if err != nil || projectes.NodeHash(n) != h {
			return errCorrupt
		}
		store[h] = n
	}
	t, _, err := projectes.Parse(d.Trajectoria, store)
	if err != nil {
		return errCorrupt
	}
	j.te, j.t, j.store, j.versio = true, t, store, d.Versio
	return nil
}

func (j *registre) CreateV2(t projectes.Trajectory) (string, error) {
	if j.te {
		return "", errVersio
	}
	raw, err := projectes.Encode(t)
	if err != nil {
		return "", err
	}
	if j.m != nil {
		if err := j.m.Desa(0, raw, nil); err != nil {
			return "", err
		}
	}
	j.te, j.t, j.store, j.versio = true, t, projectes.Store{}, 1
	return strconv.Itoa(j.versio), nil
}

func (j *registre) LoadV2(xenID string) (projectes.Trajectory, projectes.Store, string, error) {
	if !j.te || j.t.XenID != xenID {
		return projectes.Trajectory{}, nil, "", errNoXen
	}
	return j.t, j.store, strconv.Itoa(j.versio), nil
}

func (j *registre) AppendV2(xenID, expected string, events []projectes.Event, nodes []projectes.Node) (string, error) {
	if !j.te || j.t.XenID != xenID {
		return "", errNoXen
	}
	if expected != strconv.Itoa(j.versio) {
		return "", errVersio
	}
	if j.refusa != nil && j.refusa() {
		return "", errMigs
	}
	next := j.t
	next.Events = append(append([]projectes.Event(nil), j.t.Events...), events...)
	next.Anchors = projectes.Anchors(next.Sources, next.Events)
	store := projectes.Store{}
	for h, n := range j.store {
		store[h] = n
	}
	fresh := map[string][]byte{}
	for _, n := range nodes {
		raw, err := projectes.EncodeNode(n)
		if err != nil {
			return "", err
		}
		h := projectes.NodeHash(n)
		store[h], fresh[h] = n, raw
	}
	// Nothing is written that would not open again.
	if _, err := projectes.Validate(next, store); err != nil {
		return "", err
	}
	raw, err := projectes.Encode(next)
	if err != nil {
		return "", err
	}
	if j.m != nil {
		if err := j.m.Desa(j.versio, raw, fresh); err != nil {
			return "", err
		}
	}
	j.t, j.store, j.versio = next, store, j.versio+1
	return strconv.Itoa(j.versio), nil
}
