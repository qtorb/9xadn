// Package files is an explore.Journal, the log (registre), on local files,
// in a folder the person chooses (CTO4, decided by Albert on 19/12/2026):
//
//	<dir>/<XenID>/trajectory.json   canonical JSON of the trajectory
//	<dir>/<XenID>/obs/<sha256>.json one observation per file, named by its hash
//	<dir>/<XenID>/life.json         only for a Xen born with Neix (CTO39): its Life v1
//	<dir>/<XenID>/lock              exists while a writer holds the Xen: PID, machine and process start
//
// Every file is written atomically (temporary file, fsync, rename, fsync of
// the folder), folders are 0700 and files 0600. All access goes through an
// os.Root on <dir>, so nothing is read or written outside it, and symbolic
// links and files over the contract limits are refused. The version of a
// journal is the SHA-256 of trajectory.json.
package files

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"sync"

	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/projectes"
)

const (
	trajectoryFile = "trajectory.json"
	obsDir         = "obs"
	lockFile       = "lock"
	lifeFile       = "life.json"
	nurseryDir     = ".crea"
	tmpSuffix      = ".tmp"
	dirPerm        = 0o700
	filePerm       = 0o600
)

// ErrUnsafe means a path in the data folder is a symbolic link, not of the
// expected kind, or over the size limit. Nothing is followed or overwritten.
var ErrUnsafe = errors.New("journal files: unsafe or oversized entry")

// ErrDamaged means a stored file does not parse, is not canonical or does not
// match its hash.
var ErrDamaged = errors.New("journal files: damaged entry")

// Journal implements explore.Journal on a folder.
type Journal struct {
	root *os.Root

	mu     sync.Mutex
	held   map[string]bool  // Xens whose lock this instance holds
	broken map[string]Owner // orphan locks this instance broke, by Xen
	procs  procs

	// beforeRename, when set by tests, runs between writing a temporary
	// file and renaming it; an error simulates a crash at that point.
	beforeRename func(name string) error

	// beforeLink, when set by tests, runs between writing the temporary lock
	// and linking it; an error simulates a crash at that point.
	beforeLink func() error
}

// Open uses dir as the data folder, creating it with 0700 if needed. dir
// itself must not be a symbolic link.
func Open(dir string) (*Journal, error) {
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return nil, err
	}
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
		return nil, ErrUnsafe
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Journal{root: root, held: map[string]bool{}, broken: map[string]Owner{}, procs: system{}}, nil
}

// Close releases the folder.
func (j *Journal) Close() error { return j.root.Close() }

func xenDir(xenID string) (string, error) {
	if !explore.ValidXenID(xenID) {
		return "", errors.New("journal files: invalid XenID")
	}
	return xenID, nil
}

// Lock implements explore.Journal with a file created with O_EXCL, which
// holds the Owner of the lock. A lock found in place is broken only when it is
// an orphan (BUILDER30, doc 14 §4.1): it was taken on this machine and its
// process no longer exists, or its PID now belongs to a process that started
// at another time. It is never broken because it is old, nor when it comes
// from another machine, cannot be read, or the process table cannot tell (not
// Linux): then the result is ErrBusy and the person removes the file after
// checking that no xen-run is running. Broken reports a broken lock.
func (j *Journal) Lock(xenID string) (func() error, error) {
	dir, err := xenDir(xenID)
	if err != nil {
		return nil, err
	}
	if err := j.checkDir(dir); err != nil {
		return nil, err
	}
	if _, err := j.root.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil, explore.ErrNoXen
	}
	name := path.Join(dir, lockFile)
	content, _ := json.Marshal(j.procs.self())
	err = j.place(dir, name, content)
	if errors.Is(err, fs.ErrExist) {
		old, ok := j.orphan(name)
		if !ok {
			return nil, explore.ErrBusy
		}
		if err := j.root.Remove(name); err != nil {
			return nil, explore.ErrBusy
		}
		err = j.place(dir, name, content)
		if errors.Is(err, fs.ErrExist) {
			return nil, explore.ErrBusy // another writer was quicker
		}
		if err == nil {
			j.mu.Lock()
			j.broken[xenID] = old
			j.mu.Unlock()
		}
	}
	if err != nil {
		return nil, err
	}
	j.mu.Lock()
	j.held[xenID] = true
	j.mu.Unlock()
	return func() error {
		j.mu.Lock()
		delete(j.held, xenID)
		j.mu.Unlock()
		return j.root.Remove(name)
	}, nil
}

// place puts a complete lock at name: the content goes first to a temporary
// file with a random name, which is then hard-linked to name. The link fails
// with fs.ErrExist if name exists, as O_EXCL would, and the lock never exists
// empty: a process that dies before the link leaves no lock, only a small
// temporary file that nothing reads (review of the CTO, PR 54).
func (j *Journal) place(dir, name string, content []byte) (err error) {
	var r [8]byte
	if _, err := rand.Read(r[:]); err != nil {
		return err
	}
	tmp := path.Join(dir, lockFile+"."+hex.EncodeToString(r[:])+tmpSuffix)
	f, err := j.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, filePerm)
	if err != nil {
		return err
	}
	defer func() { _ = j.root.Remove(tmp) }() // once linked, the lock keeps its own name
	if _, err := f.Write(content); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if j.beforeLink != nil {
		if err := j.beforeLink(); err != nil {
			return err
		}
	}
	return j.root.Link(tmp, name)
}

// Owner is the process that took a lock.
type Owner struct {
	PID   int
	Host  string
	Start uint64 // start time of the process, in clock ticks since boot (Linux); 0 unknown
}

// Broken returns the owner of the orphan lock this instance broke for xenID, if any.
func (j *Journal) Broken(xenID string) (Owner, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	o, ok := j.broken[xenID]
	return o, ok
}

// orphan reads the lock in place and says whether it may be broken.
func (j *Journal) orphan(name string) (Owner, bool) {
	fi, err := j.root.Lstat(name)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 512 {
		return Owner{}, false
	}
	raw, err := j.root.ReadFile(name)
	if err != nil {
		return Owner{}, false
	}
	var o Owner
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&o) != nil || o.PID <= 0 || o.Host == "" || o.Start == 0 {
		return Owner{}, false // an empty or unknown lock is never broken
	}
	me := j.procs.self()
	if me.Host == "" || o.Host != me.Host {
		return Owner{}, false // another machine: never touched
	}
	start, state := j.procs.start(o.PID)
	switch {
	case state == procGone:
		return o, true
	case state == procRunning && start != o.Start:
		return o, true // the PID was reused
	}
	return Owner{}, false
}

// own takes the lock unless this instance already holds it.
func (j *Journal) own(xenID string) (func() error, error) {
	j.mu.Lock()
	held := j.held[xenID]
	j.mu.Unlock()
	if held {
		return func() error { return nil }, nil
	}
	return j.Lock(xenID)
}

// checkDir refuses a Xen folder (or its obs folder) that is a symbolic link or
// not a folder. A missing folder is not an error here.
func (j *Journal) checkDir(dir string) error {
	for _, d := range []string{dir, path.Join(dir, obsDir)} {
		fi, err := j.root.Lstat(d)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !fi.IsDir() {
			return ErrUnsafe
		}
	}
	return nil
}

// Create implements explore.Journal.
func (j *Journal) Create(t explore.Trajectory) (v string, err error) {
	dir, err := xenDir(t.XenID)
	if err != nil {
		return "", err
	}
	if len(t.Events) != 0 {
		return "", errors.New("journal files: a new trajectory has no events")
	}
	if _, err := explore.Replay(t, explore.Store{}); err != nil {
		return "", err
	}
	raw, err := explore.Encode(t)
	if err != nil {
		return "", err
	}
	if err := j.checkDir(dir); err != nil {
		return "", err
	}
	// A folder left without trajectory.json by an interrupted Create is reused.
	if err := j.root.Mkdir(dir, dirPerm); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	if err := j.root.Mkdir(path.Join(dir, obsDir), dirPerm); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	if err := j.checkDir(dir); err != nil {
		return "", err
	}
	unlock, err := j.own(t.XenID)
	if err != nil {
		return "", err
	}
	defer release(unlock, &err)
	if _, err := j.root.Lstat(path.Join(dir, trajectoryFile)); !errors.Is(err, fs.ErrNotExist) {
		if err == nil {
			return "", explore.ErrExists
		}
		return "", err
	}
	if err := j.syncDir("."); err != nil {
		return "", err
	}
	if err := j.write(dir, trajectoryFile, raw); err != nil {
		return "", err
	}
	return explore.Version(t)
}

// ErrNotEmpty means Neix found a Xen, or a birth left by a crash, in the data
// folder: a Xen is born only once there (CTO39, MARCA3).
var ErrNotEmpty = errors.New("journal files: the data folder already has a Xen")

// Neix stores a Xen born in the laboratory (CTO39): its Life v1, as life.json,
// and its new trajectory, all at once. Both are written in a hidden folder
// (.crea), created with O_EXCL, which is then renamed to <XenID>. If anything
// fails before the rename the folder is removed and nothing is left; a crash
// can leave .crea behind, and then Neix refuses until the person removes it.
// It refuses with ErrNotEmpty when the data folder already has any Xen.
func (j *Journal) Neix(t explore.Trajectory, life []byte) (v string, err error) {
	dir, err := xenDir(t.XenID)
	if err != nil {
		return "", err
	}
	if len(t.Events) != 0 || len(t.Anchors) != 0 {
		return "", errors.New("journal files: a new trajectory has no events")
	}
	if _, err := explore.Replay(t, explore.Store{}); err != nil {
		return "", err
	}
	raw, err := explore.Encode(t)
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
	if err := j.write(nurseryDir, lifeFile, life); err != nil {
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
	return explore.Version(t)
}

// hasXen reports whether the data folder holds a Xen folder (named by a
// XenID), complete or not.
func (j *Journal) hasXen() (bool, error) {
	d, err := j.root.Open(".")
	if err != nil {
		return false, err
	}
	defer d.Close()
	names, err := d.Readdirnames(-1)
	if err != nil {
		return false, err
	}
	for _, n := range names {
		if explore.ValidXenID(n) {
			return true, nil
		}
	}
	return false, nil
}

func cmpErr(err, otherwise error) error {
	if err != nil {
		return err
	}
	return otherwise
}

func release(unlock func() error, err *error) {
	if e := unlock(); e != nil && *err == nil {
		*err = e
	}
}

// Load implements explore.Journal.
func (j *Journal) Load(xenID string) (explore.Trajectory, explore.Store, string, error) {
	dir, err := xenDir(xenID)
	if err != nil {
		return explore.Trajectory{}, nil, "", err
	}
	if err := j.checkDir(dir); err != nil {
		return explore.Trajectory{}, nil, "", err
	}
	raw, err := j.read(path.Join(dir, trajectoryFile), explore.MaxTrajectoryBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return explore.Trajectory{}, nil, "", explore.ErrNoXen
	}
	if err != nil {
		return explore.Trajectory{}, nil, "", err
	}
	if projectes.PeekVersion(raw) == projectes.VersionV2 {
		return explore.Trajectory{}, nil, "", ErrV2
	}
	t, _, err := explore.Parse(raw, nil)
	if err != nil {
		return explore.Trajectory{}, nil, "", errors.Join(ErrDamaged, err)
	}
	if canon, err := explore.Encode(t); err != nil || !bytes.Equal(canon, raw) || t.XenID != xenID {
		return explore.Trajectory{}, nil, "", ErrDamaged
	}
	store := explore.Store{}
	for _, e := range t.Events {
		for _, h := range e.Obs {
			b, err := j.read(path.Join(dir, obsDir, h+".json"), explore.MaxObservationBytes)
			if err != nil {
				return explore.Trajectory{}, nil, "", errors.Join(ErrDamaged, errors.New("observation "+h), err)
			}
			o, err := explore.ParseObservation(b, t.Engine.Langs)
			if err != nil || explore.ObsHash(o) != h {
				return explore.Trajectory{}, nil, "", errors.Join(ErrDamaged, errors.New("observation "+h+" does not match its name"))
			}
			store[h] = o
		}
	}
	if _, err := explore.Replay(t, store); err != nil {
		return explore.Trajectory{}, nil, "", errors.Join(ErrDamaged, err)
	}
	v, err := explore.Version(t)
	return t, store, v, err
}

// Append implements explore.Journal. Observations are written first, then
// trajectory.json: a crash in between leaves unreferenced observation files,
// which Load ignores, and the previous journal intact.
func (j *Journal) Append(xenID, expected string, anchors []explore.Anchor, events []explore.Event, obs []explore.Observation) (v string, err error) {
	dir, err := xenDir(xenID)
	if err != nil {
		return "", err
	}
	unlock, err := j.own(xenID)
	if err != nil {
		return "", err
	}
	defer release(unlock, &err)
	t, store, version, err := j.Load(xenID)
	if err != nil {
		return "", err
	}
	if version != expected {
		return "", explore.ErrStale
	}
	next, _, err := explore.Extend(t, store, anchors, events, obs)
	if err != nil {
		return "", err
	}
	raw, err := explore.Encode(next)
	if err != nil {
		return "", err
	}
	od := path.Join(dir, obsDir)
	for _, o := range obs {
		b, err := explore.EncodeObservation(o)
		if err != nil {
			return "", err
		}
		name := explore.ObsHash(o) + ".json"
		old, err := j.read(path.Join(od, name), explore.MaxObservationBytes)
		switch {
		case err == nil && bytes.Equal(old, b):
			continue // content-addressed: already there
		case err == nil:
			return "", errors.Join(ErrDamaged, errors.New("observation "+name+" exists with other content"))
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
	return explore.Version(next)
}

// read returns a regular file of at most limit bytes, refusing links.
func (j *Journal) read(name string, limit int) ([]byte, error) {
	fi, err := j.root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > int64(limit) {
		return nil, ErrUnsafe
	}
	f, err := j.root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(b) > limit {
		return nil, ErrUnsafe
	}
	return b, nil
}

// write replaces dir/name atomically: temporary file, fsync, rename, fsync of
// the folder. The caller holds the lock, so the temporary name is free; one
// left by a crash is removed first. A link at the final name is refused.
func (j *Journal) write(dir, name string, data []byte) (err error) {
	final, tmp := path.Join(dir, name), path.Join(dir, name+tmpSuffix)
	if fi, err := j.root.Lstat(final); err == nil && !fi.Mode().IsRegular() {
		return ErrUnsafe
	}
	if fi, err := j.root.Lstat(tmp); err == nil {
		if !fi.Mode().IsRegular() {
			return ErrUnsafe
		}
		if err := j.root.Remove(tmp); err != nil {
			return err
		}
	}
	f, err := j.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, filePerm)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = j.root.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if j.beforeRename != nil {
		if err := j.beforeRename(final); err != nil {
			return err
		}
	}
	if err := j.root.Rename(tmp, final); err != nil {
		return err
	}
	return j.syncDir(dir)
}

// syncDir makes a rename or a new name in dir durable (sync_unix.go). On
// Windows it does nothing (sync_windows.go, BUILDER260).
func (j *Journal) syncDir(dir string) error { return syncDir(j.root, dir) }
