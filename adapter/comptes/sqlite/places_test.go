//go:build !js

package sqlite

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// S22: the place of an account is in its own table. SYNTHETIC accounts.

// desaAntic stores the account as a version of the program from before the
// places does: it does not know the field, so the JSON goes without it, and
// it does not know the table, so it does not touch it.
func desaAntic(t *testing.T, s *Comptes, id string) {
	t.Helper()
	var b []byte
	var v int64
	if err := s.db.QueryRow(`SELECT versio, dades FROM comptes WHERE id = ?`, id).Scan(&v, &b); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "Placa")
	m["Versio"] = v + 1
	b, _ = json.Marshal(m)
	if _, err := s.db.Exec(`UPDATE comptes SET versio = ?, dades = ? WHERE id = ? AND versio = ?`, v+1, b, id, v); err != nil {
		t.Fatal(err)
	}
}

func TestPlacaNoDepenDelCompte(t *testing.T) {
	path := filepath.Join(t.TempDir(), "comptes.db")
	s, err := Obre(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Tanca() }()
	anna := identitat.Compte{Id: "anna@example.org", Correu: "anna@example.org", Placa: "b01",
		Sessions: []identitat.Sessio{{Hash: []byte("sessio-anna")}}}
	if err := s.Desa(anna); err != nil {
		t.Fatal(err)
	}
	if p, err := s.Places(); err != nil || len(p) != 1 || p["b01"] != anna.Id {
		t.Fatalf("places: %v %v", p, err)
	}

	// The older version stores Anna: the field is gone from the account.
	desaAntic(t, s, anna.Id)
	var cru []byte
	s.db.QueryRow(`SELECT dades FROM comptes WHERE id = ?`, anna.Id).Scan(&cru)
	var sense identitat.Compte
	if json.Unmarshal(cru, &sense); sense.Placa != "" {
		t.Fatalf("the test did not take the field away: %s", cru)
	}
	comprova := func(quan string) {
		t.Helper()
		// The place is still hers: in the list, and in what is read.
		if p, err := s.Places(); err != nil || p["b01"] != anna.Id {
			t.Fatalf("%s: places %v %v", quan, p, err)
		}
		if c, err := s.Llegeix(anna.Id); err != nil || c.Placa != "b01" {
			t.Fatalf("%s: read %q %v", quan, c.Placa, err)
		}
		if c, err := s.PerTestimoni([]byte("sessio-anna")); err != nil || c.Placa != "b01" {
			t.Fatalf("%s: read by session %q %v", quan, c.Placa, err)
		}
	}
	comprova("after the older version")

	// Bernat cannot take it, and nothing of him is stored if he tries.
	bernat := identitat.Compte{Id: "bernat@example.org", Correu: "bernat@example.org", Placa: "b01"}
	if err := s.Desa(bernat); !errors.Is(err, identitat.ErrPlaca) {
		t.Fatalf("a taken place: %v", err)
	}
	if _, err := s.Llegeix(bernat.Id); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatalf("half an account was stored: %v", err)
	}
	bernat.Placa = "b02"
	if err := s.Desa(bernat); err != nil {
		t.Fatal(err)
	}

	// Storing Anna without the place, or with another, frees nothing.
	c, _ := s.Llegeix(anna.Id)
	c.Placa = ""
	if err := s.Desa(c); err != nil {
		t.Fatal(err)
	}
	comprova("stored without the place")
	c, _ = s.Llegeix(anna.Id)
	for _, p := range []string{"b02", "b03"} {
		c.Placa = p
		if err := s.Desa(c); !errors.Is(err, identitat.ErrPlaca) {
			t.Fatalf("Anna to %s: %v", p, err)
		}
	}
	comprova("after trying another place")

	// Closed and opened again, with the field still missing in her account.
	desaAntic(t, s, anna.Id)
	s.Tanca()
	if s, err = Obre(path); err != nil {
		t.Fatal(err)
	}
	comprova("opened again")
	if p, _ := s.Places(); len(p) != 2 || p["b02"] != bernat.Id {
		t.Fatalf("places at the end: %v", p)
	}
}

// A database from before the table gets it from what the accounts say, and
// where the two do not agree the table rules.
func TestPlacesDUnaBaseAnterior(t *testing.T) {
	path := filepath.Join(t.TempDir(), "comptes.db")
	s, err := Obre(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Tanca() }()
	for _, c := range []identitat.Compte{
		{Id: "anna@example.org", Correu: "anna@example.org", Placa: "b01"},
		{Id: "bernat@example.org", Correu: "bernat@example.org", Placa: "b02"},
		{Id: "sense@example.org", Correu: "sense@example.org"},
	} {
		if err := s.Desa(c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.Exec(`DROP TABLE places`); err != nil {
		t.Fatal(err)
	}
	s.Tanca()
	if s, err = Obre(path); err != nil {
		t.Fatal(err)
	}
	if p, err := s.Places(); err != nil || len(p) != 2 || p["b01"] != "anna@example.org" || p["b02"] != "bernat@example.org" {
		t.Fatalf("places from the accounts: %v %v", p, err)
	}
	// The table says b01 is Bernat's; Anna's account still says b01.
	if _, err := s.db.Exec(`DELETE FROM places; INSERT INTO places (placa, compte) VALUES ('b01', 'bernat@example.org')`); err != nil {
		t.Fatal(err)
	}
	s.Tanca()
	if s, err = Obre(path); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.Places(); len(p) != 1 || p["b01"] != "bernat@example.org" {
		t.Fatalf("the table did not rule: %v", p)
	}
	if c, _ := s.Llegeix("anna@example.org"); c.Placa != "" {
		t.Fatalf("Anna reads %q", c.Placa)
	}
	if c, _ := s.Llegeix("bernat@example.org"); c.Placa != "b01" {
		t.Fatalf("Bernat reads %q", c.Placa)
	}
}
