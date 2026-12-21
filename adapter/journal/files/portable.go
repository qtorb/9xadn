package files

import (
	"bytes"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/projectes"
)

// Names of the blocks of a Xen in a portable copy (doc 20 §3.2, CTO16):
// the trajectory, the Life v1 of a Xen made with crea, and one block per
// observation. Nothing else of the folder travels: not the lock, not the
// reports, and never a credential.
const (
	BlockTrajectory = "trajectoria"
	BlockLife       = "life"
	BlockObsPrefix  = "obs/"

	// MaxLifeBytes is the limit of life.json, as `new --life`.
	MaxLifeBytes = 1 << 20
)

// ErrBlock means a portable copy has a block this program does not know, or
// lacks one it needs. Importing it would lose data, so it is refused.
var ErrBlock = errors.New("journal files: unknown or missing block in the copy")

// Export returns the blocks of a Xen, byte for byte as they are on disk:
// trajectory.json, life.json if there is one, and every observation the
// journal refers to. The journal is checked first as Load does. It takes no
// lock: observations are written before the trajectory and never removed, so
// what trajectory.json refers to is already there.
func (j *Journal) Export(xenID string) (map[string][]byte, error) {
	dir, err := xenDir(xenID)
	if err != nil {
		return nil, err
	}
	if err := j.checkDir(dir); err != nil {
		return nil, err
	}
	raw, err := j.read(path.Join(dir, trajectoryFile), explore.MaxTrajectoryBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, explore.ErrNoXen
	}
	if err != nil {
		return nil, err
	}
	blocks := map[string][]byte{BlockTrajectory: raw}
	var refs []string
	if projectes.PeekVersion(raw) == projectes.VersionV2 {
		t, _, err := projectes.Parse(raw, nil)
		if err != nil || t.XenID != xenID {
			return nil, ErrDamaged
		}
		refs = referencedV2(t)
	} else {
		t, err := parseCanonical(raw, xenID)
		if err != nil {
			return nil, err
		}
		refs = referenced(t)
	}
	for _, h := range refs {
		b, err := j.read(path.Join(dir, obsDir, h+".json"), explore.MaxObservationBytes)
		if err != nil {
			return nil, errors.Join(ErrDamaged, errors.New("observation "+h), err)
		}
		blocks[BlockObsPrefix+h] = b
	}
	life, err := j.read(path.Join(dir, lifeFile), MaxLifeBytes)
	switch {
	case err == nil:
		blocks[BlockLife] = life
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	if _, err := check(blocks); err != nil {
		return nil, err
	}
	return blocks, nil
}

// Import writes a Xen from its blocks into the data folder and returns its
// XenID and journal version. Everything is checked before anything is
// written: the trajectory is canonical and replays with exactly the
// observations it refers to, each one matches its name, and there is no other
// block. Observations, like the trajectory, must be canonical, as Append
// writes them. The files are written in the staging folder (as crea) and renamed to
// <XenID> at once; it refuses with explore.ErrExists if that Xen is already
// in the folder. The bytes on disk are the bytes of the blocks.
func (j *Journal) Import(blocks map[string][]byte) (xenID, version string, err error) {
	t, err := check(blocks)
	if err != nil {
		return "", "", err
	}
	dir, err := xenDir(t.XenID)
	if err != nil {
		return "", "", err
	}
	if _, err := j.root.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
		return "", "", cmpErr(err, explore.ErrExists)
	}
	if err := j.root.Mkdir(nurseryDir, dirPerm); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return "", "", ErrNotEmpty
		}
		return "", "", err
	}
	defer func() {
		if err != nil {
			_ = j.root.RemoveAll(nurseryDir)
		}
	}()
	if err := j.root.Mkdir(path.Join(nurseryDir, obsDir), dirPerm); err != nil {
		return "", "", err
	}
	names := make([]string, 0, len(blocks))
	for n := range blocks {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		var err error
		switch {
		case n == BlockTrajectory:
			continue // last, as in Append
		case n == BlockLife:
			err = j.write(nurseryDir, lifeFile, blocks[n])
		default:
			err = j.write(path.Join(nurseryDir, obsDir), strings.TrimPrefix(n, BlockObsPrefix)+".json", blocks[n])
		}
		if err != nil {
			return "", "", err
		}
	}
	if err := j.write(nurseryDir, trajectoryFile, blocks[BlockTrajectory]); err != nil {
		return "", "", err
	}
	if j.beforeRename != nil {
		if err := j.beforeRename(dir); err != nil {
			return "", "", err
		}
	}
	if err := j.root.Rename(nurseryDir, dir); err != nil {
		if _, e := j.root.Lstat(dir); e == nil {
			return "", "", explore.ErrExists
		}
		return "", "", err
	}
	if err := j.syncDir("."); err != nil {
		return "", "", err
	}
	return t.XenID, t.Version, nil
}

// copied is what check found: the XenID and the version of the journal.
type copied struct {
	XenID, Version string
}

// check validates the blocks of one Xen, v1 or v2.
func check(blocks map[string][]byte) (copied, error) {
	raw, ok := blocks[BlockTrajectory]
	if !ok {
		return copied{}, ErrBlock
	}
	if len(raw) > explore.MaxTrajectoryBytes {
		return copied{}, ErrUnsafe
	}
	if projectes.PeekVersion(raw) == projectes.VersionV2 {
		return checkV2(blocks, raw)
	}
	t, err := checkV1(blocks, raw)
	if err != nil {
		return copied{}, err
	}
	v, err := explore.Version(t)
	return copied{t.XenID, v}, err
}

// checkV2: a journal v2 travels with its nodes only (no life, no other block).
func checkV2(blocks map[string][]byte, raw []byte) (copied, error) {
	t, store, err := parseV2(raw, "", func(h string) ([]byte, error) {
		b, ok := blocks[BlockObsPrefix+h]
		if !ok {
			return nil, ErrBlock
		}
		if len(b) > projectes.MaxNodeBytes {
			return nil, ErrUnsafe
		}
		return b, nil
	})
	if err != nil {
		if errors.Is(err, ErrBlock) {
			return copied{}, ErrBlock
		}
		return copied{}, err
	}
	if len(blocks) != 1+len(store) {
		return copied{}, ErrBlock // a life, an unreferenced node or any other block
	}
	v, err := projectes.Version(t)
	return copied{t.XenID, v}, err
}

func checkV1(blocks map[string][]byte, raw []byte) (explore.Trajectory, error) {
	t, err := parseCanonical(raw, "")
	if err != nil {
		return explore.Trajectory{}, err
	}
	refs := referenced(t)
	store := explore.Store{}
	for n, b := range blocks {
		switch {
		case n == BlockTrajectory:
		case n == BlockLife:
			if len(b) > MaxLifeBytes {
				return explore.Trajectory{}, ErrUnsafe
			}
		case strings.HasPrefix(n, BlockObsPrefix):
			h := strings.TrimPrefix(n, BlockObsPrefix)
			if _, found := slices.BinarySearch(refs, h); !found {
				return explore.Trajectory{}, ErrBlock // not referred to: it would not travel back
			}
			if len(b) > explore.MaxObservationBytes {
				return explore.Trajectory{}, ErrUnsafe
			}
			o, err := explore.ParseObservation(b, t.Engine.Langs)
			if err != nil || explore.ObsHash(o) != h {
				return explore.Trajectory{}, errors.Join(ErrDamaged, errors.New("observation "+h+" does not match its name"))
			}
			if canon, err := explore.EncodeObservation(o); err != nil || !bytes.Equal(canon, b) {
				return explore.Trajectory{}, errors.Join(ErrDamaged, errors.New("observation "+h+" is not canonical"))
			}
			store[h] = o
		default:
			return explore.Trajectory{}, ErrBlock
		}
	}
	if len(store) != len(refs) {
		return explore.Trajectory{}, ErrBlock
	}
	if _, err := explore.Replay(t, store); err != nil {
		return explore.Trajectory{}, errors.Join(ErrDamaged, err)
	}
	return t, nil
}

// parseCanonical parses a trajectory that must be in canonical form and, if
// xenID is not empty, belong to that Xen.
func parseCanonical(raw []byte, xenID string) (explore.Trajectory, error) {
	t, _, err := explore.Parse(raw, nil)
	if err != nil {
		return explore.Trajectory{}, errors.Join(ErrDamaged, err)
	}
	if canon, err := explore.Encode(t); err != nil || !bytes.Equal(canon, raw) || (xenID != "" && t.XenID != xenID) || !explore.ValidXenID(t.XenID) {
		return explore.Trajectory{}, ErrDamaged
	}
	return t, nil
}

// referenced returns the hashes of the observations of t, sorted, once each.
func referenced(t explore.Trajectory) []string {
	var hs []string
	for _, e := range t.Events {
		hs = append(hs, e.Obs...)
	}
	slices.Sort(hs)
	return slices.Compact(hs)
}
