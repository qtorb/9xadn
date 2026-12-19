package files

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

// putLock leaves a lock as a process with owner o would.
func putLock(t *testing.T, dir string, o Owner) string {
	t.Helper()
	raw, _ := json.Marshal(o)
	name := filepath.Join(dir, xen, lockFile)
	if err := os.WriteFile(name, raw, filePerm); err != nil {
		t.Fatal(err)
	}
	return name
}

func linux(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("the orphan check reads /proc: Linux only (elsewhere a lock is never broken)")
	}
}

// Doc 14 §4.1, test 1: a process that dies holding the lock; the next day's
// cycle works, and the journal says which lock it broke.
func TestOrphanDeadProcess(t *testing.T) {
	linux(t)
	dir := t.TempDir()
	build(t, dir, 1)
	dead := exec.Command("true")
	if err := dead.Run(); err != nil {
		t.Fatal(err)
	}
	me := system{}.self()
	putLock(t, dir, Owner{PID: dead.Process.Pid, Host: me.Host, Start: 12345})
	j := open(t, dir)
	if _, err := app.ExecutarCicle(context.Background(), j, graph(t), fixed.Clock(2), xen, budget); err != nil {
		t.Fatalf("the cycle after an orphan lock: %v", err)
	}
	if o, ok := j.Broken(xen); !ok || o.PID != dead.Process.Pid {
		t.Fatalf("broken lock not reported: %+v %v", o, ok)
	}
	if _, err := os.Lstat(filepath.Join(dir, xen, lockFile)); !os.IsNotExist(err) {
		t.Fatal("lock left behind")
	}
}

// Test 2: the lock of a live process is busy, whatever its age; a PID that a
// process started at another time now holds is an orphan.
func TestOrphanLiveProcess(t *testing.T) {
	linux(t)
	dir := t.TempDir()
	build(t, dir, 1)
	live := exec.Command("sleep", "60")
	if err := live.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = live.Process.Kill(); _ = live.Wait() }()
	start, state := system{}.start(live.Process.Pid)
	if state != procRunning {
		t.Fatal("cannot read the start of a live process")
	}
	me := system{}.self()
	putLock(t, dir, Owner{PID: live.Process.Pid, Host: me.Host, Start: start})
	j := open(t, dir)
	if _, err := app.ExecutarCicle(context.Background(), j, graph(t), fixed.Clock(2), xen, budget); !errors.Is(err, explore.ErrBusy) {
		t.Fatalf("a live lock: %v", err)
	}
	if _, ok := j.Broken(xen); ok {
		t.Fatal("a live lock reported as broken")
	}
	putLock(t, dir, Owner{PID: live.Process.Pid, Host: me.Host, Start: start + 1})
	if _, err := app.ExecutarCicle(context.Background(), j, graph(t), fixed.Clock(2), xen, budget); err != nil {
		t.Fatalf("a reused PID: %v", err)
	}
	if _, ok := j.Broken(xen); !ok {
		t.Fatal("a reused PID not reported")
	}
}

// Test 3: the lock of another machine is never touched, even if its PID does
// not exist here.
func TestOrphanOtherMachine(t *testing.T) {
	linux(t)
	dir := t.TempDir()
	build(t, dir, 1)
	dead := exec.Command("true")
	if err := dead.Run(); err != nil {
		t.Fatal(err)
	}
	o := Owner{PID: dead.Process.Pid, Host: "una-altra-maquina", Start: 12345}
	name := putLock(t, dir, o)
	before, _ := os.ReadFile(name)
	j := open(t, dir)
	if _, err := app.ExecutarCicle(context.Background(), j, graph(t), fixed.Clock(2), xen, budget); !errors.Is(err, explore.ErrBusy) {
		t.Fatalf("another machine's lock: %v", err)
	}
	after, err := os.ReadFile(name)
	if err != nil || string(after) != string(before) {
		t.Fatal("another machine's lock was touched")
	}
}

// The lock a writer takes names its own process.
func TestLockOwner(t *testing.T) {
	linux(t)
	dir := t.TempDir()
	j := build(t, dir, 1)
	unlock, err := j.Lock(xen)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	raw, _ := os.ReadFile(filepath.Join(dir, xen, lockFile))
	var o Owner
	if json.Unmarshal(raw, &o) != nil || o != (system{}).self() || o.Start == 0 {
		t.Fatalf("lock content %s", raw)
	}
}

// A process that dies after writing its lock but before placing it leaves no
// lock at all, never an empty one that could not be broken (review of the
// CTO, PR 54); the next writer takes the Xen at once.
func TestLockNeverEmpty(t *testing.T) {
	dir := t.TempDir()
	build(t, dir, 1)
	j := open(t, dir)
	j.beforeLink = func() error { return errors.New("mort simulada") }
	if _, err := j.Lock(xen); err == nil {
		t.Fatal("lock taken past a crash")
	}
	if _, err := os.Lstat(filepath.Join(dir, xen, lockFile)); !os.IsNotExist(err) {
		t.Fatal("a crash before the link left a lock")
	}
	j.beforeLink = nil
	if _, err := app.ExecutarCicle(context.Background(), j, graph(t), fixed.Clock(2), xen, budget); err != nil {
		t.Fatalf("the cycle after the crash: %v", err)
	}
	// Nothing temporary is left in the Xen's folder.
	entries, err := os.ReadDir(filepath.Join(dir, xen))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) == tmpSuffix {
			t.Fatalf("temporary file left: %s", e.Name())
		}
	}
	// Two writers: the second gets busy, and the first lock is intact.
	other := open(t, dir)
	unlock, err := j.Lock(xen)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, xen, lockFile))
	if _, err := other.Lock(xen); !errors.Is(err, explore.ErrBusy) {
		t.Fatalf("second writer: %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, xen, lockFile))
	if len(before) == 0 || string(after) != string(before) {
		t.Fatal("the lock was empty or changed")
	}
	if err := unlock(); err != nil {
		t.Fatal(err)
	}
}
