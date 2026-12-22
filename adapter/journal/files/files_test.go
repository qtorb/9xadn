package files

// Tests over a real folder (t.TempDir) with the SYNTHETIC fixture. Internal
// package: they use the beforeRename hook to simulate a crash.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

const (
	xen     = "00000000-0000-4000-8000-000000000001"
	anchorA = "Q901001"
	budget  = 60
)

var (
	once sync.Once
	data *fixture.Data
	derr error
)

func graph(t testing.TB) *fixture.Graph {
	t.Helper()
	once.Do(func() {
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "explore", "testdata", "graph", "synthetic-v1.json"))
		if err == nil {
			data, err = fixture.Load(raw, explore.RulesV1().Langs)
		}
		derr = err
	})
	if derr != nil {
		t.Fatal(derr)
	}
	return &fixture.Graph{D: data}
}

func life() []byte {
	return []byte(fmt.Sprintf(`{"Version":1,"ID":%q,"Name":"Sintètic","Born":1,"DNA":[50,50,50,50,50,50,50,50,50],"Interests":[50,50,50],"Events":[]}`, xen))
}

func open(t testing.TB, dir string) *Journal {
	t.Helper()
	j, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { j.Close() })
	return j
}

// build creates the synthetic Xen with an anchor and n cycles in dir.
func build(t testing.TB, dir string, n int) *Journal {
	t.Helper()
	j := open(t, dir)
	if _, err := app.CrearXen(j, fixed.Clock(1), life()); err != nil {
		t.Fatal(err)
	}
	if err := app.Ancorar(j, xen, anchorA, "curiositat sintètica"); err != nil {
		t.Fatal(err)
	}
	for day := 1; day <= n; day++ {
		if _, err := app.ExecutarCicle(context.Background(), j, graph(t), fixed.Clock(day), xen, budget); err != nil {
			t.Fatal(err)
		}
	}
	return j
}

// snapshot returns every entry under dir with its mode and content.
func snapshot(t testing.TB, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		fi, err := os.Lstat(p)
		if err != nil {
			return err
		}
		v := fi.Mode().String()
		if fi.Mode().IsRegular() {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			v += " " + string(b)
		}
		out[rel] = v
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func same(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	build(t, dir, 3)
	// A new instance (as a new process would) reads the same journal and verifies it.
	j := open(t, dir)
	tr, store, v, err := j.Load(xen)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, xen, trajectoryFile))
	if want, _ := explore.Version(tr); want != v || len(raw) == 0 {
		t.Fatal("version is not the SHA-256 of trajectory.json")
	}
	if _, err := app.Verificar(j, xen); err != nil {
		t.Fatal(err)
	}
	for h, o := range store {
		b, _ := os.ReadFile(filepath.Join(dir, xen, obsDir, h+".json"))
		if want, _ := explore.EncodeObservation(o); !bytes.Equal(b, want) {
			t.Fatalf("observation %s is not stored as its canonical JSON", h)
		}
	}
	t.Logf("synthetic: %d events, %d observation files", len(tr.Events), len(store))
}

// C5
func TestStaleVersion(t *testing.T) {
	dir := t.TempDir()
	j := build(t, dir, 1)
	_, _, v1, err := j.Load(xen)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Pausar(j, fixed.Clock(2), xen); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dir)
	tr, _, _, _ := j.Load(xen)
	e := explore.Event{Seq: len(tr.Events) + 1, Day: 3, Kind: explore.KindResume}
	if _, err := j.Append(xen, v1, nil, []explore.Event{e}, nil); !errors.Is(err, explore.ErrStale) {
		t.Fatalf("stale version accepted: %v", err)
	}
	if !same(before, snapshot(t, dir)) {
		t.Fatal("a stale append wrote")
	}
}

// C4, file part: a lock held by another writer stops a second one, which
// writes nothing; an empty lock (no owner) is never broken (BUILDER30).
func TestLock(t *testing.T) {
	dir := t.TempDir()
	build(t, dir, 1)
	a, b := open(t, dir), open(t, dir)
	unlock, err := a.Lock(xen)
	if err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dir)
	if _, err := app.ExecutarCicle(context.Background(), b, graph(t), fixed.Clock(2), xen, budget); !errors.Is(err, explore.ErrBusy) {
		t.Fatalf("second writer: %v", err)
	}
	if err := app.Pausar(b, fixed.Clock(2), xen); !errors.Is(err, explore.ErrBusy) {
		t.Fatalf("second writer pausa: %v", err)
	}
	if !same(before, snapshot(t, dir)) {
		t.Fatal("the second writer wrote")
	}
	if err := unlock(); err != nil {
		t.Fatal(err)
	}
	// Orphan: the file stays after a crash. Still busy until removed by hand.
	if err := os.WriteFile(filepath.Join(dir, xen, lockFile), nil, filePerm); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ExecutarCicle(context.Background(), b, graph(t), fixed.Clock(2), xen, budget); !errors.Is(err, explore.ErrBusy) {
		t.Fatalf("orphan lock: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, xen, lockFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ExecutarCicle(context.Background(), b, graph(t), fixed.Clock(2), xen, budget); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(dir, xen, lockFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("lock left behind after a cycle")
	}
}

// C8
func TestHostileFiles(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	j := build(t, src, 2)
	_, store, _, err := j.Load(xen)
	if err != nil {
		t.Fatal(err)
	}
	var hashes []string
	for h := range store {
		hashes = append(hashes, h)
	}
	traj := filepath.Join(xen, trajectoryFile)
	obs := func(i int) string { return filepath.Join(xen, obsDir, hashes[i]+".json") }
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(outside, dirPerm); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(dir string) error{
		"truncated journal": func(dir string) error {
			b, _ := os.ReadFile(filepath.Join(dir, traj))
			return os.WriteFile(filepath.Join(dir, traj), b[:len(b)/2], filePerm)
		},
		"corrupt JSON": func(dir string) error {
			return os.WriteFile(filepath.Join(dir, traj), []byte("{\"Version\":1,"), filePerm)
		},
		"empty journal": func(dir string) error { return os.WriteFile(filepath.Join(dir, traj), nil, filePerm) },
		"observation hash mismatch": func(dir string) error {
			b, _ := os.ReadFile(filepath.Join(dir, obs(1)))
			return os.WriteFile(filepath.Join(dir, obs(0)), b, filePerm)
		},
		"one byte of an observation": func(dir string) error {
			b, _ := os.ReadFile(filepath.Join(dir, obs(0)))
			b[len(b)/2] ^= 1
			return os.WriteFile(filepath.Join(dir, obs(0)), b, filePerm)
		},
		"missing observation": func(dir string) error { return os.Remove(filepath.Join(dir, obs(0))) },
		"journal is a symlink": func(dir string) error {
			b, _ := os.ReadFile(filepath.Join(dir, traj))
			copyPath := filepath.Join(outside, "trajectory.json")
			if err := os.WriteFile(copyPath, b, filePerm); err != nil {
				return err
			}
			if err := os.Remove(filepath.Join(dir, traj)); err != nil {
				return err
			}
			return os.Symlink(copyPath, filepath.Join(dir, traj))
		},
		"observation is a symlink": func(dir string) error {
			b, _ := os.ReadFile(filepath.Join(dir, obs(0)))
			copyPath := filepath.Join(outside, "obs.json")
			if err := os.WriteFile(copyPath, b, filePerm); err != nil {
				return err
			}
			if err := os.Remove(filepath.Join(dir, obs(0))); err != nil {
				return err
			}
			return os.Symlink(copyPath, filepath.Join(dir, obs(0)))
		},
		"obs folder is a symlink": func(dir string) error {
			moved := filepath.Join(outside, "obsdir")
			if err := os.Rename(filepath.Join(dir, xen, obsDir), moved); err != nil {
				return err
			}
			return os.Symlink(moved, filepath.Join(dir, xen, obsDir))
		},
		"Xen folder is a symlink": func(dir string) error {
			moved := filepath.Join(outside, "xen")
			if err := os.Rename(filepath.Join(dir, xen), moved); err != nil {
				return err
			}
			return os.Symlink(moved, filepath.Join(dir, xen))
		},
		"journal too large": func(dir string) error {
			b, _ := os.ReadFile(filepath.Join(dir, traj))
			pad := bytes.Repeat([]byte(" "), explore.MaxTrajectoryBytes+1-len(b))
			return os.WriteFile(filepath.Join(dir, traj), append(b, pad...), filePerm)
		},
		"observation too large": func(dir string) error {
			return os.WriteFile(filepath.Join(dir, obs(0)), bytes.Repeat([]byte(" "), explore.MaxObservationBytes+1), filePerm)
		},
		"journal is a folder": func(dir string) error {
			if err := os.Remove(filepath.Join(dir, traj)); err != nil {
				return err
			}
			return os.Mkdir(filepath.Join(dir, traj), dirPerm)
		},
	}
	for name, damage := range cases {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(base, "case")
			os.RemoveAll(dir)
			os.RemoveAll(outside)
			os.MkdirAll(outside, dirPerm)
			if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
				t.Fatal(err)
			}
			if err := damage(dir); err != nil {
				t.Fatal(err)
			}
			before, beforeOut := snapshot(t, dir), snapshot(t, outside)
			d := open(t, dir)
			want := ErrDamaged
			if strings.Contains(name, "symlink") || strings.Contains(name, "too large") || strings.Contains(name, "folder") {
				want = ErrUnsafe
			}
			if _, _, _, err := d.Load(xen); !errors.Is(err, want) {
				t.Fatalf("load: %v, want %v", err, want)
			}
			if _, err := app.ExecutarCicle(context.Background(), d, graph(t), fixed.Clock(9), xen, budget); err == nil {
				t.Fatal("a cycle ran")
			}
			if err := app.Pausar(d, fixed.Clock(9), xen); err == nil {
				t.Fatal("a pausa was written")
			}
			if _, err := app.Verificar(d, xen); err == nil {
				t.Fatal("verified")
			}
			if !same(before, snapshot(t, dir)) || !same(beforeOut, snapshot(t, outside)) {
				t.Fatal("something was overwritten")
			}
		})
	}
}

// C8: a crash between writing the temporary file and renaming it leaves the
// previous journal intact, and the next write works.
func TestCrashBeforeRename(t *testing.T) {
	for _, target := range []string{trajectoryFile, ".json"} {
		dir := t.TempDir()
		j := build(t, dir, 1)
		before := snapshot(t, dir)
		_, _, v, _ := j.Load(xen)
		j.beforeRename = func(name string) error {
			if strings.HasSuffix(name, target) {
				return errors.New("simulated crash")
			}
			return nil
		}
		if _, err := app.ExecutarCicle(context.Background(), j, graph(t), fixed.Clock(2), xen, budget); err == nil {
			t.Fatalf("%s: crash not reported", target)
		}
		j.beforeRename = nil
		after := snapshot(t, dir)
		for k := range after {
			if strings.HasSuffix(k, tmpSuffix) {
				t.Fatalf("%s: temporary file left: %s", target, k)
			}
		}
		if after[filepath.Join(xen, trajectoryFile)] != before[filepath.Join(xen, trajectoryFile)] {
			t.Fatalf("%s: trajectory.json changed", target)
		}
		fresh := open(t, dir)
		if _, _, v2, err := fresh.Load(xen); err != nil || v2 != v {
			t.Fatalf("%s: journal after crash: %v", target, err)
		}
		if _, err := app.ExecutarCicle(context.Background(), fresh, graph(t), fixed.Clock(2), xen, budget); err != nil {
			t.Fatalf("%s: next write: %v", target, err)
		}
		if _, err := app.Verificar(fresh, xen); err != nil {
			t.Fatal(err)
		}
	}
}

// C9: 0700 folders, 0600 files, nothing written outside the data folder, no
// lock or temporary file left.
func TestPermissions(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "dades")
	j := build(t, dir, 3)
	if err := app.Pausar(j, fixed.Clock(4), xen); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(parent)
	if len(entries) != 1 || entries[0].Name() != "dades" {
		t.Fatalf("written outside the data folder: %v", entries)
	}
	files := 0
	for rel, v := range snapshot(t, dir) {
		mode := strings.Fields(v)[0]
		switch {
		case runtime.GOOS == "windows":
			// No Unix modes there (BUILDER262): the folder's ACL decides.
			files++
		case strings.HasPrefix(mode, "d"):
			if mode != "drwx------" {
				t.Errorf("%s: %s", rel, mode)
			}
		case mode != "-rw-------":
			t.Errorf("%s: %s", rel, mode)
		default:
			files++
		}
		if strings.HasSuffix(rel, tmpSuffix) || filepath.Base(rel) == lockFile {
			t.Errorf("left behind: %s", rel)
		}
	}
	t.Logf("%d files checked", files)
}

func TestInvalidXenID(t *testing.T) {
	j := open(t, t.TempDir())
	for _, id := range []string{"../x", "", "00000000-0000-4000-8000-00000000000G", xen + "/obs"} {
		if _, _, _, err := j.Load(id); err == nil || errors.Is(err, explore.ErrNoXen) {
			t.Errorf("%q: %v", id, err)
		}
		if _, err := j.Lock(id); err == nil {
			t.Errorf("%q locked", id)
		}
	}
	if _, _, _, err := j.Load(xen); !errors.Is(err, explore.ErrNoXen) {
		t.Fatal(err)
	}
}
