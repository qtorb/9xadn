//go:build !js

package sqlite

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// B6: after erasing and wiping, nothing of the account is in the files of
// the database. SYNTHETIC accounts.
func TestEsborraNoDeixaRastre(t *testing.T) {
	dir := t.TempDir()
	s, err := Obre(filepath.Join(dir, "comptes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Tanca()
	hash := []byte("testimoni-sentinella")
	anna := identitat.Compte{Id: "anna.sentinella@example.org", Correu: "anna.sentinella@example.org", Ref: "00112233445566aa", Placa: "b01",
		HashNom: strings.Repeat("sentinella", 2000), Sessions: []identitat.Sessio{{Hash: hash}}}
	bernat := identitat.Compte{Id: "bernat@example.org", Correu: "bernat@example.org", Ref: "ffeeddccbbaa9988", Placa: "b02",
		Sessions: []identitat.Sessio{{Hash: []byte("bernat")}}}
	for _, c := range []identitat.Compte{anna, bernat} {
		if err := s.Desa(c); err != nil {
			t.Fatal(err)
		}
	}
	// Rewritten a few times: old versions are left in free pages.
	for v := range int64(5) {
		anna.Versio = v + 1
		anna.HashNom = strings.Repeat("sentinella", 2000-300*int(v))
		if err := s.Desa(anna); err != nil {
			t.Fatal(err)
		}
	}
	troba := func() (n int) {
		es, _ := os.ReadDir(dir)
		for _, e := range es {
			b, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			n += bytes.Count(b, []byte("sentinella"))
		}
		return n
	}
	var temp int
	if err := s.db.QueryRow(`PRAGMA temp_store`).Scan(&temp); err != nil || temp != 2 {
		t.Fatalf("VACUUM may write a temporary file: %d %v", temp, err)
	}
	if troba() == 0 {
		t.Fatal("the test does not see what is there")
	}
	var abans, despres []byte
	s.db.QueryRow(`SELECT dades FROM comptes WHERE id = ?`, bernat.Id).Scan(&abans)

	for _, x := range []struct {
		id string
		v  int64
	}{{anna.Id, 5}, {anna.Id, 0}, {"ningu@example.org", 1}} {
		if err := s.Esborra(x.id, x.v); !errors.Is(err, identitat.ErrConflicte) {
			t.Fatalf("%+v: %v", x, err)
		}
	}
	if _, err := s.PerTestimoni(hash); err != nil {
		t.Fatalf("a refused erasure took the tokens: %v", err)
	}
	if err := s.Esborra(anna.Id, 6); err != nil {
		t.Fatal(err)
	}
	if err := s.Neteja(); err != nil {
		t.Fatal(err)
	}
	if n := troba(); n != 0 {
		t.Fatalf("%d traces in the files", n)
	}
	if _, err := s.Llegeix(anna.Id); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatal(err)
	}
	if _, err := s.PerTestimoni(hash); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatal(err)
	}
	if p, err := s.Places(); err != nil || len(p) != 1 || p["b02"] != bernat.Id {
		t.Fatalf("places: %v %v", p, err)
	}
	s.db.QueryRow(`SELECT dades FROM comptes WHERE id = ?`, bernat.Id).Scan(&despres)
	if len(abans) == 0 || !bytes.Equal(abans, despres) {
		t.Fatal("the other account changed")
	}
	// The place can be taken by someone else now.
	if err := s.Desa(identitat.Compte{Id: "clara@example.org", Placa: "b01"}); err != nil {
		t.Fatal(err)
	}
}
