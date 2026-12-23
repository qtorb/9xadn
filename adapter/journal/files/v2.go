package files

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"path"
	"slices"

	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/projectes"
)

// The journal v2 (doc 26, CTO65) on the same layout as v1: trajectory.json
// and one node per file in obs/, named by its hash. The lock, the reports
// and anything of the machine stay outside the journal (§1.7).

// ErrV2 means a v1 command found a journal v2.
var ErrV2 = errors.New("journal files: this Xen has a journal v2 (projectes)")

// CreateV2 stores a new journal v2 (crea --graph projectes) the way Neix
// stores a v1: in the hidden folder .crea, made with O_EXCL and renamed to
// <XenID>. It refuses with ErrNotEmpty when the data folder already has any
// Xen or a cut crea: a folder holds one Xen, made once (CTO39, MARCA3).
func (j *Journal) CreateV2(t projectes.Trajectory) (v string, err error) {
	dir, err := xenDir(t.XenID)
	if err != nil {
		return "", err
	}
	if len(t.Events) != 0 {
		return "", errors.New("journal files: a new trajectory has no events")
	}
	if _, err := projectes.Validate(t, projectes.Store{}); err != nil {
		return "", err
	}
	raw, err := projectes.Encode(t)
	if err != nil {
		return "", err
	}
	if err := j.root.Mkdir(nurseryDir, dirPerm); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return "", ErrNotEmpty
		}
		return "", err
	}
	defer func() {
		if err != nil {
			_ = j.root.RemoveAll(nurseryDir)
		}
	}()
	if found, err := j.hasXen(); err != nil || found {
		return "", cmpErr(err, ErrNotEmpty)
	}
	if err := j.root.Mkdir(path.Join(nurseryDir, obsDir), dirPerm); err != nil {
		return "", err
	}
	if err := j.write(nurseryDir, trajectoryFile, raw); err != nil {
		return "", err
	}
	if j.beforeRename != nil {
		if err := j.beforeRename(dir); err != nil {
			return "", err
		}
	}
	if err := j.root.Rename(nurseryDir, dir); err != nil {
		return "", err
	}
	if err := j.syncDir("."); err != nil {
		return "", err
	}
	return projectes.Version(t)
}

// LoadV2 reads a journal v2 and every node it references, and validates both.
func (j *Journal) LoadV2(xenID string) (projectes.Trajectory, projectes.Store, string, error) {
	dir, err := xenDir(xenID)
	if err != nil {
		return projectes.Trajectory{}, nil, "", err
	}
	if err := j.checkDir(dir); err != nil {
		return projectes.Trajectory{}, nil, "", err
	}
	raw, err := j.read(path.Join(dir, trajectoryFile), projectes.MaxTrajectoryBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return projectes.Trajectory{}, nil, "", explore.ErrNoXen
	}
	if err != nil {
		return projectes.Trajectory{}, nil, "", err
	}
	t, store, err := parseV2(raw, xenID, func(h string) ([]byte, error) {
		return j.read(path.Join(dir, obsDir, h+".json"), projectes.MaxNodeBytes)
	})
	if err != nil {
		return projectes.Trajectory{}, nil, "", err
	}
	v, err := projectes.Version(t)
	return t, store, v, err
}

// parseV2 parses a journal v2 and its nodes, got by hash from node.
func parseV2(raw []byte, xenID string, node func(h string) ([]byte, error)) (projectes.Trajectory, projectes.Store, error) {
	t, _, err := projectes.Parse(raw, nil)
	if err != nil {
		return projectes.Trajectory{}, nil, errors.Join(ErrDamaged, err)
	}
	if xenID != "" && t.XenID != xenID {
		return projectes.Trajectory{}, nil, ErrDamaged
	}
	store := projectes.Store{}
	for _, h := range referencedV2(t) {
		b, err := node(h)
		if err != nil {
			return projectes.Trajectory{}, nil, errors.Join(ErrDamaged, errors.New("node "+h), err)
		}
		n, err := projectes.ParseNode(b)
		if err != nil || projectes.NodeHash(n) != h {
			return projectes.Trajectory{}, nil, errors.Join(ErrDamaged, errors.New("node "+h+" does not match its name"))
		}
		store[h] = n
	}
	if _, err := projectes.Validate(t, store); err != nil {
		return projectes.Trajectory{}, nil, errors.Join(ErrDamaged, err)
	}
	return t, store, nil
}

func referencedV2(t projectes.Trajectory) []string {
	var hs []string
	for _, e := range t.Events {
		hs = append(hs, e.Obs...)
	}
	slices.Sort(hs)
	return slices.Compact(hs)
}

// AppendV2 adds events and their nodes if the journal is still at expected
// and the result validates. Nodes are written first, then trajectory.json.
func (j *Journal) AppendV2(xenID, expected string, events []projectes.Event, nodes []projectes.Node) (v string, err error) {
	dir, err := xenDir(xenID)
	if err != nil {
		return "", err
	}
	unlock, err := j.own(xenID)
	if err != nil {
		return "", err
	}
	defer release(unlock, &err)
	t, store, version, err := j.LoadV2(xenID)
	if err != nil {
		return "", err
	}
	if version != expected {
		return "", explore.ErrStale
	}
	next := t
	next.Events = append(slices.Clip(slices.Clone(t.Events)), events...)
	// A fonts event brings the anchor of each new repo (E25): the only change
	// to the header, derived in projectes and checked by Validate.
	next.Anchors = projectes.Anchors(next.Sources, next.Events)
	all := maps.Clone(store)
	refs := map[string]bool{}
	for _, e := range events {
		for _, h := range e.Obs {
			refs[h] = true
		}
	}
	for _, n := range nodes {
		h := projectes.NodeHash(n)
		if !refs[h] {
			return "", errors.New("journal files: node " + n.ID + " not referenced by a new event")
		}
		all[h] = n
	}
	if _, err := projectes.Validate(next, all); err != nil {
		return "", err
	}
	raw, err := projectes.Encode(next)
	if err != nil {
		return "", err
	}
	od := path.Join(dir, obsDir)
	for _, n := range nodes {
		b, err := projectes.EncodeNode(n)
		if err != nil {
			return "", err
		}
		name := projectes.NodeHash(n) + ".json"
		old, err := j.read(path.Join(od, name), projectes.MaxNodeBytes)
		switch {
		case err == nil && bytes.Equal(old, b):
			continue
		case err == nil:
			return "", errors.Join(ErrDamaged, errors.New("node "+name+" exists with other content"))
		case !errors.Is(err, fs.ErrNotExist):
			return "", err
		}
		if err := j.write(od, name, b); err != nil {
			return "", err
		}
	}
	if err := j.write(dir, trajectoryFile, raw); err != nil {
		return "", err
	}
	return projectes.Version(next)
}

// VersionOf returns the journal version (1 or 2) of a Xen, without parsing it.
func (j *Journal) VersionOf(xenID string) (int, error) {
	dir, err := xenDir(xenID)
	if err != nil {
		return 0, err
	}
	raw, err := j.read(path.Join(dir, trajectoryFile), projectes.MaxTrajectoryBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, explore.ErrNoXen
	}
	if err != nil {
		return 0, err
	}
	return projectes.PeekVersion(raw), nil
}
