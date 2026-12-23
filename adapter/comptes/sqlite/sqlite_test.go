//go:build !js

package sqlite

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

func TestComptes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "comptes.db")
	s, err := Obre(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Tanca()
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %v %v", fi.Mode(), err)
	}
	if _, err := s.Llegeix("a@example.org"); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatal(err)
	}
	c := identitat.Compte{Id: "a@example.org", Correu: "a@example.org", Codis: []identitat.Codi{{Hash: []byte{1, 2}}}}
	if err := s.Desa(c); err != nil {
		t.Fatal(err)
	}
	if err := s.Desa(c); !errors.Is(err, identitat.ErrConflicte) {
		t.Fatalf("alta dues vegades: %v", err)
	}
	got, err := s.Llegeix(c.Id)
	if err != nil || got.Versio != 1 || string(got.Codis[0].Hash) != "\x01\x02" {
		t.Fatalf("%+v %v", got, err)
	}
	got.Diferida = true
	if err := s.Desa(got); err != nil {
		t.Fatal(err)
	}
	if err := s.Desa(got); !errors.Is(err, identitat.ErrConflicte) {
		t.Fatalf("versió vella: %v", err)
	}
	ids, err := s.Ids()
	if err != nil || len(ids) != 1 || ids[0] != c.Id {
		t.Fatalf("%v %v", ids, err)
	}
	if _, ok, err := s.Darrera(); ok || err != nil {
		t.Fatal("registre buit")
	}
	for i := int64(1); i <= 3; i++ {
		if err := s.Afegeix(identitat.Entrada{N: i, Tipus: "prova"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Afegeix(identitat.Entrada{N: 3}); err == nil {
		t.Fatal("una entrada amb el mateix número")
	}
	d, ok, err := s.Darrera()
	r, err2 := s.Registre()
	if !ok || err != nil || d.N != 3 || err2 != nil || len(r) != 3 || r[0].N != 1 {
		t.Fatalf("%+v %v %v", d, r, err2)
	}
	s.Tanca()
	s, err = Obre(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.Llegeix(c.Id); err != nil || got.Versio != 2 || !got.Diferida {
		t.Fatalf("en tornar a obrir: %+v %v", got, err)
	}
	var mode string
	if err := s.db.QueryRow(`PRAGMA journal_mode`).Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal_mode %q %v", mode, err)
	}
}

// TestCopia checks the hot copy: a whole database, 0600, readable on its
// own, and never over an existing file.
func TestCopia(t *testing.T) {
	dir := t.TempDir()
	s, err := Obre(filepath.Join(dir, "comptes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Tanca()
	c := identitat.Compte{Id: "a@example.org", Correu: "a@example.org"}
	if err := s.Desa(c); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "copia.db")
	if err := s.Copia(out); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %v %v", fi.Mode(), err)
	}
	k, err := Obre(out)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Tanca()
	if got, err := k.Llegeix("a@example.org"); err != nil || got.Correu != "a@example.org" {
		t.Fatalf("la còpia no té el compte: %v %v", got, err)
	}
	if err := s.Copia(out); err == nil {
		t.Fatal("ha escrit sobre una còpia que ja hi era")
	}
}

// S24: the copy that leaves the server has one account and nothing of the
// others, in no byte of the file.
func TestCopiaCompte(t *testing.T) {
	dir := t.TempDir()
	s, err := Obre(filepath.Join(dir, "comptes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Tanca()
	const ref1, ref2 = "00000000000000a1", "00000000000000a2"
	for _, c := range []identitat.Compte{{Id: "u@example.org", Correu: "u@example.org", Ref: ref1, Placa: "x1"}, {Id: "anna@example.org", Correu: "anna@example.org", Ref: ref2, Placa: "b01"}, {Id: "vell@example.org", Correu: "vell@example.org"}} {
		if err := s.Desa(c); err != nil {
			t.Fatal(err)
		}
	}
	for i, ref := range []string{ref1, ref2, ref1, ""} {
		if err := s.Afegeix(entrada(int64(i+1), "entrada", ref, int64(i))); err != nil {
			t.Fatal(err)
		}
	}
	for _, ref := range []string{"", "00000000000000ff"} {
		out := filepath.Join(dir, "cap.db")
		if err := s.CopiaCompte(out, ref); err == nil {
			t.Fatalf("a copy of the account %q, which does not exist", ref)
		}
		if _, err := os.Stat(out); err == nil {
			t.Fatal("a copy that failed was left behind")
		}
	}
	out := filepath.Join(dir, "un.db")
	if err := s.CopiaCompte(out, ref1); err != nil {
		t.Fatal(err)
	}
	if err := s.CopiaCompte(out, ref1); err == nil {
		t.Fatal("it wrote over a copy")
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, no := range []string{"anna", "vell", ref2, "b01"} {
		if bytes.Contains(b, []byte(no)) {
			t.Errorf("the copy has %q, of another account", no)
		}
	}
	if fi, _ := os.Stat(out); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", fi.Mode())
	}
	k, err := Obre(out)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Tanca()
	ids, _ := k.Ids()
	r, _ := k.Registre()
	if len(ids) != 1 || ids[0] != "u@example.org" || len(r) != 2 || r[0].N != 1 || r[1].N != 3 {
		t.Fatalf("the copy: %v %+v", ids, r)
	}
}
