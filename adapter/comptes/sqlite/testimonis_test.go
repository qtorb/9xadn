//go:build !js

package sqlite

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// BUILDER212 (B2, doc 33): the index of tokens. All accounts are SYNTHETIC.

func h(s string) []byte { return []byte("hash-de-prova-" + s) }

func troba(t *testing.T, s *Comptes, hash []byte, want string) {
	t.Helper()
	c, err := s.PerTestimoni(hash)
	switch {
	case want == "" && !errors.Is(err, identitat.ErrNoTrobat):
		t.Fatalf("%s: found %q, %v", hash, c.Id, err)
	case want != "" && (err != nil || c.Id != want):
		t.Fatalf("%s: got %q %v, want %q", hash, c.Id, err, want)
	}
}

func TestIndexTestimonis(t *testing.T) {
	path := filepath.Join(t.TempDir(), "comptes.db")
	s, err := Obre(path)
	if err != nil {
		t.Fatal(err)
	}
	a := identitat.Compte{Id: "a@example.org", Sessions: []identitat.Sessio{{Hash: h("a1")}, {Hash: h("a2")}},
		Repte: &identitat.Testimoni{Hash: h("a-repte")}, Restabliment: &identitat.Testimoni{Hash: h("a-rest")},
		Recuperacio: &identitat.Recuperacio{Atura: [][]byte{h("a-atura1"), h("a-atura2")}, Confirma: h("a-conf"), Allibera: &identitat.Testimoni{Hash: h("a-all")}}}
	b := identitat.Compte{Id: "b@example.org", Sessions: []identitat.Sessio{{Hash: h("b1")}}}
	for _, c := range []identitat.Compte{a, b} {
		if err := s.Desa(c); err != nil {
			t.Fatal(err)
		}
	}
	for _, x := range []string{"a1", "a2", "a-repte", "a-rest", "a-atura1", "a-atura2", "a-conf", "a-all"} {
		troba(t, s, h(x), a.Id)
	}
	troba(t, s, h("b1"), b.Id)
	troba(t, s, h("cap"), "")
	troba(t, s, nil, "")

	// A token that leaves the account leaves the index in the same step.
	a, _ = s.Llegeix(a.Id)
	a.Sessions = a.Sessions[1:]
	a.Repte, a.Recuperacio = nil, nil
	a.Sessions = append(a.Sessions, identitat.Sessio{Hash: h("a3")})
	if err := s.Desa(a); err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{"a1", "a-repte", "a-atura1", "a-conf", "a-all"} {
		troba(t, s, h(x), "")
	}
	for _, x := range []string{"a2", "a3", "a-rest"} {
		troba(t, s, h(x), a.Id)
	}
	troba(t, s, h("b1"), b.Id)

	// A Desa that is refused changes nothing of the index.
	vell := a // the version before the last Desa
	vell.Versio--
	vell.Sessions = []identitat.Sessio{{Hash: h("no-ha-d-entrar")}}
	if err := s.Desa(vell); !errors.Is(err, identitat.ErrConflicte) {
		t.Fatalf("stale version: %v", err)
	}
	troba(t, s, h("no-ha-d-entrar"), "")
	troba(t, s, h("a2"), a.Id)

	// A hash that another account holds: neither the account nor the index
	// changes, and the session keeps pointing at its one account.
	lladre := identitat.Compte{Id: "c@example.org", Sessions: []identitat.Sessio{{Hash: h("c1")}, {Hash: h("b1")}}}
	if err := s.Desa(lladre); !errors.Is(err, identitat.ErrRegistre) {
		t.Fatalf("a token of two accounts: %v", err)
	}
	if _, err := s.Llegeix(lladre.Id); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatalf("the account was stored: %v", err)
	}
	troba(t, s, h("c1"), "")
	troba(t, s, h("b1"), b.Id)

	// A database from before the index, or with a damaged one: it is
	// written again when the database is opened.
	if _, err := s.db.Exec(`DELETE FROM testimonis`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO testimonis (hash, id) VALUES (?, ?)`, h("fals"), b.Id); err != nil {
		t.Fatal(err)
	}
	// A row left by an account that is no longer there, holding the hash of
	// a live session: it must not keep that session out of the index.
	if _, err := s.db.Exec(`INSERT INTO testimonis (hash, id) VALUES (?, ?)`, h("a2"), "fantasma@example.org"); err != nil {
		t.Fatal(err)
	}
	troba(t, s, h("a2"), "")
	s.Tanca()
	if s, err = Obre(path); err != nil {
		t.Fatal(err)
	}
	defer s.Tanca()
	for _, x := range []string{"a2", "a3", "a-rest"} {
		troba(t, s, h(x), a.Id)
	}
	troba(t, s, h("b1"), b.Id)
	troba(t, s, h("fals"), "")
}

// With 200 accounts, finding the account of a session reads one row: the
// query uses the primary key of the index and never scans the accounts.
func TestIndexAmb200Comptes(t *testing.T) {
	s, err := Obre(filepath.Join(t.TempDir(), "comptes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Tanca()
	for i := range 200 {
		c := identitat.Compte{Id: fmt.Sprintf("p%03d@example.org", i), Sessions: []identitat.Sessio{{Hash: h(fmt.Sprint("s", i))}, {Hash: h(fmt.Sprint("t", i))}}}
		if err := s.Desa(c); err != nil {
			t.Fatal(err)
		}
	}
	for _, i := range []int{0, 99, 199} {
		troba(t, s, h(fmt.Sprint("t", i)), fmt.Sprintf("p%03d@example.org", i))
	}
	rows, err := s.db.Query(`EXPLAIN QUERY PLAN SELECT c.dades FROM testimonis t JOIN comptes c ON c.id = t.id WHERE t.hash = ?`, h("s7"))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		n++
		if len(detail) < 6 || detail[:6] != "SEARCH" {
			t.Errorf("the plan scans a table: %s", detail)
		}
	}
	if n != 2 {
		t.Errorf("%d steps in the plan, want 2", n)
	}
}
