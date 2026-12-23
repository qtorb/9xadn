package main

import (
	"path/filepath"
	"syscall"
	"testing"
)

// Another program holds a file, as Word or Outlook do.
func TestFitxerBlocat(t *testing.T) {
	m, mira, desti := mon(t)
	escriuA(t, mira, repo("sol", map[string]string{"src/a.go": "package a"}))
	be(t, m.tria(mira, desti))
	x := veu(t, m)["sol"]
	p, err := syscall.UTF16PtrFromString(filepath.Join(mira, "sol", "src", "a.go"))
	be(t, err)
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	be(t, err)
	defer syscall.CloseHandle(h)
	noLlegit(t, m, x, desti)
}
