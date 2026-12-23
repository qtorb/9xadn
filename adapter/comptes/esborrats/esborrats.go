//go:build !js

// Package esborrats is the Esborrats port of identitat on two small files in
// a folder of the server, outside the database of accounts (B6 of doc 33):
//
//	esborrats  one line for each account erased not long ago: its random
//	           reference and when. A restored copy of the database is
//	           checked against it.
//	feina      written each time there is work for the task of the server.
//	           A systemd path unit watches it; what it says does not matter.
//
// Neither holds an address, a place or anything of an organism.
package esborrats

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const (
	fitxer  = "esborrats"
	feina   = "feina"
	midaMax = 1 << 20
)

// Carpeta implements identitat.Esborrats.
type Carpeta struct {
	dir string
	mu  sync.Mutex
}

// Nova opens the folder, which must exist and be closed to group and others,
// and checks that what it holds can be read.
func Nova(dir string) (*Carpeta, error) {
	fi, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() || fi.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("esborrats: la carpeta ha de ser una carpeta 0700")
	}
	c := &Carpeta{dir: dir}
	if _, err := c.Recordats(); err != nil {
		return nil, err
	}
	return c, nil
}

func refBona(r string) bool {
	return len(r) == 16 && strings.Trim(r, "0123456789abcdef") == ""
}

// llegeix fails on any line it does not understand: a list read in part
// could let a restored copy bring someone back.
func (c *Carpeta) llegeix() (map[string]int64, error) {
	m := map[string]int64{}
	fi, err := os.Lstat(filepath.Join(c.dir, fitxer))
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	} else if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > midaMax {
		return nil, errors.New("esborrats: fitxer estrany")
	}
	b, err := os.ReadFile(filepath.Join(c.dir, fitxer))
	if err != nil {
		return nil, err
	}
	for i, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		if l == "" && len(b) == 0 {
			break
		}
		ref, quan, _ := strings.Cut(l, " ")
		t, err := strconv.ParseInt(quan, 10, 64)
		if err != nil || !refBona(ref) {
			return nil, fmt.Errorf("esborrats: línia %d il·legible", i+1)
		}
		m[ref] = t
	}
	return m, nil
}

// escriu writes a file whole, under another name first, and waits for the
// disk: the file and its name in the folder.
func (c *Carpeta) escriu(nom, cos string) (err error) {
	tmp := filepath.Join(c.dir, "."+nom+".nou")
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(cos)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, filepath.Join(c.dir, nom)); err != nil {
		os.Remove(tmp)
		return err
	}
	d, err := os.Open(c.dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

func (c *Carpeta) desa(m map[string]int64) error {
	ls := make([]string, 0, len(m))
	for ref, t := range m {
		ls = append(ls, ref+" "+strconv.FormatInt(t, 10)+"\n")
	}
	slices.Sort(ls)
	return c.escriu(fitxer, strings.Join(ls, ""))
}

// Recorda implements identitat.Esborrats.
func (c *Carpeta) Recorda(ref string, ara int64) error {
	if !refBona(ref) {
		return errors.New("esborrats: referència no vàlida")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	m, err := c.llegeix()
	if err != nil {
		return err
	}
	m[ref] = ara
	return c.desa(m)
}

// Recordats implements identitat.Esborrats.
func (c *Carpeta) Recordats() (map[string]int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.llegeix()
}

// Oblida implements identitat.Esborrats. With nothing to drop it writes nothing.
func (c *Carpeta) Oblida(des int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	m, err := c.llegeix()
	if err != nil {
		return err
	}
	n := len(m)
	for ref, t := range m {
		if t <= des {
			delete(m, ref)
		}
	}
	if len(m) == n {
		return nil
	}
	return c.desa(m)
}

// Crida implements identitat.Esborrats.
func (c *Carpeta) Crida() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.escriu(feina, "hi ha feina\n")
}
