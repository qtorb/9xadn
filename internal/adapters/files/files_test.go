package files

import (
	"aadn/internal/errs"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.json")
	if err := os.WriteFile(target, []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks not supported on this platform")
	}
	if _, err := Load(link); err == nil {
		t.Fatal("expected symlink rejection")
	}
}

func TestLimitsAndNoOverwrite(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data")
	if e := Write(p, []byte("original"), false); e != nil {
		t.Fatal(e)
	}
	if Write(p, []byte("new"), false) == nil {
		t.Fatal("overwrite")
	}
	if b, e := Read(p, 8); e != nil || string(b) != "original" {
		t.Fatal(e)
	}
	if e := os.Truncate(p, 9<<20); e != nil {
		t.Fatal(e)
	}
	if _, e := Load(p); errs.ExitCode(e) != 2 {
		t.Fatal(e)
	}
	if _, e := Inventory(p); errs.ExitCode(e) != 2 {
		t.Fatal(e)
	}
	if _, e := Taxonomy(p); errs.ExitCode(e) != 2 {
		t.Fatal(e)
	}
}
