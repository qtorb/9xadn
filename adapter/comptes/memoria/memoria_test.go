package memoria

import (
	"errors"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// The two bounded queries of the log, as the SQLite store answers them.
// SYNTHETIC entries.
func TestRegistreAcotat(t *testing.T) {
	m := Nou()
	for n := int64(1); n <= 20; n++ {
		e := identitat.Entrada{N: n, Tipus: "entrada", Compte: "ref1", Ara: 100 + n}
		if n%2 == 0 {
			e.Compte = "ref2"
		}
		if n%5 == 0 {
			e.Tipus = "recuperacio_demanada"
		}
		if err := m.Afegeix(e); err != nil {
			t.Fatal(err)
		}
	}
	r, err := m.RegistreDe("ref1", 3)
	if err != nil || len(r) != 3 || r[0].N != 15 || r[2].N != 19 {
		t.Fatalf("last three of the account: %+v %v", r, err)
	}
	if r, _ := m.RegistreDe("ref1", 200); len(r) != 10 {
		t.Fatalf("all of the account: %d", len(r))
	}
	d, err := m.RegistreDes("recuperacio_demanada", 110)
	if err != nil || len(d) != 2 || d[0].N != 15 || d[1].N != 20 {
		t.Fatalf("by kind after a moment: %+v %v", d, err)
	}
}

// S22: the same rules of the places as the database, so the tests of the
// domain that run on this store say something about the real one.
func TestPlaces(t *testing.T) {
	m := Nou()
	if err := m.Desa(identitat.Compte{Id: "anna@example.org", Placa: "b01"}); err != nil {
		t.Fatal(err)
	}
	c, _ := m.Llegeix("anna@example.org")
	c.Placa = "" // an older version stores it without the field
	if err := m.Desa(c); err != nil {
		t.Fatal(err)
	}
	if c, err := m.Llegeix("anna@example.org"); err != nil || c.Placa != "b01" {
		t.Fatalf("read: %q %v", c.Placa, err)
	}
	if err := m.Desa(identitat.Compte{Id: "bernat@example.org", Placa: "b01"}); !errors.Is(err, identitat.ErrPlaca) {
		t.Fatalf("a taken place: %v", err)
	}
	if _, err := m.Llegeix("bernat@example.org"); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatalf("half an account was stored: %v", err)
	}
	c, _ = m.Llegeix("anna@example.org")
	c.Placa = "b02"
	if err := m.Desa(c); !errors.Is(err, identitat.ErrPlaca) {
		t.Fatalf("another place for the same account: %v", err)
	}
	if p, _ := m.Places(); len(p) != 1 || p["b01"] != "anna@example.org" {
		t.Fatalf("places: %v", p)
	}
}
