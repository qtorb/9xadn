package files

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/explore"
)

// portableXen makes the SYNTHETIC Xen of build with 3 cycles, plus a
// life.json as crea leaves, and returns its folder.
func portableXen(t *testing.T) (string, *Journal) {
	t.Helper()
	dir := t.TempDir()
	j := build(t, dir, 3)
	if err := os.WriteFile(filepath.Join(dir, xen, lifeFile), life(), filePerm); err != nil {
		t.Fatal(err)
	}
	return dir, j
}

func TestExportImport(t *testing.T) {
	dirA, a := portableXen(t)
	blocks, err := a.Export(xen)
	if err != nil {
		t.Fatal(err)
	}
	for n := range blocks {
		if n != BlockTrajectory && n != BlockLife && !strings.HasPrefix(n, BlockObsPrefix) {
			t.Fatalf("unexpected block %q", n)
		}
	}
	if blocks[BlockLife] == nil || len(blocks) < 3 {
		t.Fatalf("blocks: %v", slicesOf(blocks))
	}
	dirB := t.TempDir()
	b, err := Open(dirB)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	id, v, err := b.Import(maps.Clone(blocks))
	if err != nil || id != xen {
		t.Fatalf("import: %v", err)
	}
	_, _, va, _ := a.Load(xen)
	_, _, vb, err := b.Load(xen)
	if err != nil || va != vb || v != va {
		t.Fatalf("versions %s %s %s: %v", va, vb, v, err)
	}
	if !same(snapshot(t, filepath.Join(dirA, xen)), snapshot(t, filepath.Join(dirB, xen))) {
		t.Fatal("the imported folder is not byte for byte the exported one")
	}
	if _, _, err := b.Import(blocks); !errors.Is(err, explore.ErrExists) {
		t.Fatalf("second import: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dirB, nurseryDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a refused import left the staging folder")
	}
}

func TestImportRefuses(t *testing.T) {
	_, a := portableXen(t)
	blocks, err := a.Export(xen)
	if err != nil {
		t.Fatal(err)
	}
	var someObs string
	for n := range blocks {
		if strings.HasPrefix(n, BlockObsPrefix) {
			someObs = n
		}
	}
	cases := map[string]func(map[string][]byte){
		"unknown block":     func(b map[string][]byte) { b["pack/eco/diari"] = []byte("{}") },
		"credential":        func(b map[string][]byte) { b["token"] = []byte("ghp_synthetic") },
		"missing obs":       func(b map[string][]byte) { delete(b, someObs) },
		"unreferenced obs":  func(b map[string][]byte) { b[BlockObsPrefix+strings.Repeat("0", 64)] = b[someObs] },
		"obs other content": func(b map[string][]byte) { b[someObs] = append(bytes.Clone(b[someObs]), ' ') },
		"no trajectory":     func(b map[string][]byte) { delete(b, BlockTrajectory) },
		"not canonical":     func(b map[string][]byte) { b[BlockTrajectory] = append(bytes.Clone(b[BlockTrajectory]), '\n') },
		"big life":          func(b map[string][]byte) { b[BlockLife] = make([]byte, MaxLifeBytes+1) },
	}
	for name, change := range cases {
		b := maps.Clone(blocks)
		change(b)
		dir := t.TempDir()
		j, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := j.Import(b); err == nil {
			t.Fatalf("%s: imported", name)
		}
		j.Close()
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Fatalf("%s: left %d entries", name, len(entries))
		}
	}
}

// A crash before the rename leaves only the staging folder, never a half Xen.
func TestImportCrash(t *testing.T) {
	_, a := portableXen(t)
	blocks, _ := a.Export(xen)
	dir := t.TempDir()
	j, _ := Open(dir)
	defer j.Close()
	j.beforeRename = func(string) error { return errors.New("crash") }
	if _, _, err := j.Import(blocks); err == nil {
		t.Fatal("import survived the crash")
	}
	if _, err := os.Lstat(filepath.Join(dir, xen)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a half Xen is in the folder")
	}
}

func slicesOf(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
