package files

// CTO39: a Xen born in the laboratory is stored with its Life all at once.

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/core"
	"github.com/qtorb/9xadn/explore"
)

func entries(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names
}

func TestNeix(t *testing.T) {
	dir := t.TempDir()
	j := open(t, dir)
	l, err := app.Neixer(j, fixed.Clock(20806), rand.Reader, "Sintètic", explore.RulesHashV2())
	if err != nil {
		t.Fatal(err)
	}
	if got := entries(t, dir); len(got) != 1 || got[0] != l.ID {
		t.Fatalf("data folder holds %v, want only %s", got, l.ID)
	}
	name := filepath.Join(dir, l.ID, lifeFile)
	fi, err := os.Stat(name)
	if err != nil || fi.Mode().Perm() != filePerm {
		t.Fatalf("life.json: %v %v", fi, err)
	}
	if fi, err := os.Stat(filepath.Join(dir, l.ID)); err != nil || fi.Mode().Perm() != dirPerm {
		t.Fatalf("Xen folder: %v %v", fi, err)
	}
	raw, _ := os.ReadFile(name)
	life, _, err := core.Parse(string(raw), 20806)
	if err != nil || life.ID != l.ID || life.Born != 20806 {
		t.Fatalf("life.json is not the Life born: %v", err)
	}
	tr, _, _, err := open(t, dir).Load(l.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Birth != explore.BirthLab || tr.Engine.RulesHash != explore.RulesHashV2() || tr.Seed != explore.DefaultSeed(l.ID) || len(tr.DNA) != 9 {
		t.Fatalf("journal header: %+v", tr)
	}
	for i := range tr.DNA {
		if tr.DNA[i] != life.DNA[i] {
			t.Fatal("the journal and life.json have different DNA")
		}
	}
	// Born only once in a folder: a second birth is refused and changes nothing.
	before := snapshot(t, dir)
	if _, err := app.Neixer(j, fixed.Clock(20807), rand.Reader, "Un altre", explore.RulesHashV2()); !errors.Is(err, ErrNotEmpty) {
		t.Fatalf("second birth: %v", err)
	}
	if !same(before, snapshot(t, dir)) {
		t.Fatal("a refused birth changed the data folder")
	}
}

// A folder with a Xen made with new also refuses a birth.
func TestNeixAfterNew(t *testing.T) {
	dir := t.TempDir()
	build(t, dir, 0)
	if _, err := app.Neixer(open(t, dir), fixed.Clock(5), rand.Reader, "Sintètic", explore.RulesHashV2()); !errors.Is(err, ErrNotEmpty) {
		t.Fatalf("birth next to a Xen: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dir, nurseryDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a refused birth left .crea")
	}
}

// Cut halfway, at every write and at the final rename: nothing is left, and
// the next birth works.
func TestNeixCut(t *testing.T) {
	for _, at := range []string{lifeFile, trajectoryFile, "<XenID>"} {
		dir := t.TempDir()
		j := open(t, dir)
		j.beforeRename = func(name string) error {
			base := filepath.Base(name)
			if base == at || (at == "<XenID>" && explore.ValidXenID(base)) {
				return errors.New("simulated cut")
			}
			return nil
		}
		if _, err := app.Neixer(j, fixed.Clock(5), rand.Reader, "Sintètic", explore.RulesHashV2()); err == nil {
			t.Fatalf("%s: cut not reported", at)
		}
		if got := entries(t, dir); len(got) != 0 {
			t.Fatalf("%s: cut left %v", at, got)
		}
		j.beforeRename = nil
		if _, err := app.Neixer(j, fixed.Clock(5), rand.Reader, "Sintètic", explore.RulesHashV2()); err != nil {
			t.Fatalf("%s: birth after the cut: %v", at, err)
		}
	}
}

// A .crea left by a crash (a kill, a power cut) is never reused or removed by
// the program: births are refused until the person removes it.
func TestNeixLeftByCrash(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, nurseryDir), dirPerm); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Neixer(open(t, dir), fixed.Clock(5), rand.Reader, "Sintètic", explore.RulesHashV2()); !errors.Is(err, ErrNotEmpty) {
		t.Fatalf("birth over a crash: %v", err)
	}
	if got := entries(t, dir); len(got) != 1 || got[0] != nurseryDir {
		t.Fatalf("data folder: %v", got)
	}
}
