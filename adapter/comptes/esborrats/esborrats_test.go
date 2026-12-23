//go:build !js

package esborrats

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

const (
	refA = "00112233445566aa"
	refB = "ffeeddccbbaa9988"
)

func TestCarpeta(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "esborrats")
	if _, err := Nova(dir); err == nil {
		t.Fatal("a folder that is not there")
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Nova(dir); err == nil {
		t.Fatal("a folder open to others")
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	c, err := Nova(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Oblida(1 << 40); err != nil {
		t.Fatal(err)
	}
	if es, _ := os.ReadDir(dir); len(es) != 0 {
		t.Fatalf("written with nothing to write: %v", es)
	}
	for _, x := range []struct {
		ref string
		t   int64
	}{{refA, 100}, {refB, 200}, {refA, 150}} {
		if err := c.Recorda(x.ref, x.t); err != nil {
			t.Fatal(err)
		}
	}
	for _, mal := range []string{"", "x", refA + "0", "nova@example.org", "00112233445566AA", "0011223344556\n66"} {
		if err := c.Recorda(mal, 1); err == nil {
			t.Errorf("reference %q kept", mal)
		}
	}
	// Another run reads the same.
	if c, err = Nova(dir); err != nil {
		t.Fatal(err)
	}
	if m, err := c.Recordats(); err != nil || !maps.Equal(m, map[string]int64{refA: 150, refB: 200}) {
		t.Fatalf("%v %v", m, err)
	}
	if err := c.Oblida(150); err != nil {
		t.Fatal(err)
	}
	if m, err := c.Recordats(); err != nil || !maps.Equal(m, map[string]int64{refB: 200}) {
		t.Fatalf("%v %v", m, err)
	}
	if err := c.Oblida(200); err != nil {
		t.Fatal(err)
	}
	if m, err := c.Recordats(); err != nil || len(m) != 0 {
		t.Fatalf("%v %v", m, err)
	}
	if err := c.Crida(); err != nil {
		t.Fatal(err)
	}
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if fi, _ := e.Info(); fi.Mode().Perm() != 0o600 || e.Name() != fitxer && e.Name() != feina {
			t.Errorf("%s %v", e.Name(), fi.Mode())
		}
	}
}

// A list that cannot be read whole is an error, never a shorter list.
func TestIllegible(t *testing.T) {
	for _, cos := range []string{"x\n", refA + "\n", refA + " ara\n", refA + " 1\n\n" + refB + " 2\n", refA + " 1\n" + refB, "nova@example.org 1\n"} {
		dir := t.TempDir()
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, fitxer), []byte(cos), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Nova(dir); err == nil {
			t.Errorf("%q is read", cos)
		}
	}
	dir := t.TempDir()
	os.Chmod(dir, 0o700)
	if err := os.Symlink("/dev/null", filepath.Join(dir, fitxer)); err == nil {
		if _, err := Nova(dir); err == nil {
			t.Error("a link is read")
		}
	}
}
