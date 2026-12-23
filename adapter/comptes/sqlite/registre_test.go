//go:build !js

package sqlite

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// S3 of the independent review (issue 167): the two bounded queries of the
// security log. All entries are SYNTHETIC.

func entrada(n int64, tipus, compte string, ara int64) identitat.Entrada {
	return identitat.Entrada{N: n, Tipus: tipus, Compte: compte, Ara: ara, Resultat: "ok", Hash: fmt.Sprint("h", n)}
}

func pla(t *testing.T, s *Comptes, q string, args ...any) string {
	t.Helper()
	rows, err := s.db.Query("EXPLAIN QUERY PLAN "+q, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var a, c, d int
		var det string
		if err := rows.Scan(&a, &c, &d, &det); err != nil {
			t.Fatal(err)
		}
		b.WriteString(det + "\n")
	}
	return b.String()
}

func TestRegistreAcotat(t *testing.T) {
	s, err := Obre(filepath.Join(t.TempDir(), "comptes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Tanca()
	// 1,000 entries: three accounts in turn, and every tenth of another kind.
	for n := int64(1); n <= 1000; n++ {
		tipus := "entrada"
		if n%10 == 0 {
			tipus = "recuperacio_demanada"
		}
		if err := s.Afegeix(entrada(n, tipus, fmt.Sprint("ref", n%3), 1000+n)); err != nil {
			t.Fatal(err)
		}
	}
	r, err := s.RegistreDe("ref1", 200)
	if err != nil || len(r) != 200 {
		t.Fatalf("%d entries: %v", len(r), err)
	}
	// The account's own, the last 200 of its 334, oldest first: 1000 is the last.
	for i, e := range r {
		if want := int64(1000 - 3*(199-i)); e.N != want || e.Compte != "ref1" {
			t.Fatalf("entry %d: number %d of %s, want %d", i, e.N, e.Compte, want)
		}
	}
	if r, _ := s.RegistreDe("ref1", 5); len(r) != 5 || r[4].N != 1000 {
		t.Fatalf("limit 5: %d", len(r))
	}
	if r, err := s.RegistreDe("cap", 200); err != nil || len(r) != 0 {
		t.Fatalf("unknown account: %d %v", len(r), err)
	}
	// By kind and time: only that kind, strictly after the moment, in order.
	d, err := s.RegistreDes("recuperacio_demanada", 1000+950)
	if err != nil || len(d) != 5 {
		t.Fatalf("%d entries: %v", len(d), err)
	}
	for i, e := range d {
		if e.N != int64(960+10*i) || e.Tipus != "recuperacio_demanada" {
			t.Fatalf("entry %d: %+v", i, e)
		}
	}
	// Neither query walks the table: each goes through its index.
	for q, idx := range map[string]string{
		`SELECT dades FROM registre WHERE compte = ? ORDER BY n DESC LIMIT ?`: "registre_compte",
		`SELECT dades FROM registre WHERE tipus = ? AND ara > ? ORDER BY n`:   "registre_tipus",
	} {
		p := pla(t, s, q, "x", 1)
		if !strings.Contains(p, "USING INDEX "+idx) || strings.Contains(p, "SCAN registre") {
			t.Errorf("%s:\n%s", q, p)
		}
	}
	if p := pla(t, s, `SELECT dades FROM registre WHERE compte = ? ORDER BY n DESC LIMIT ?`, "x", 1); strings.Contains(p, "TEMP B-TREE") {
		t.Errorf("the account's query sorts all its entries:\n%s", p)
	}
}

// A database written before the columns existed gets them when it is
// opened, and its entries are found; the entries themselves do not change.
func TestRegistreDUnaBaseVella(t *testing.T) {
	path := filepath.Join(t.TempDir(), "comptes.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE registre (n INTEGER PRIMARY KEY, dades BLOB NOT NULL) STRICT`); err != nil {
		t.Fatal(err)
	}
	var vells [][]byte
	for n := int64(1); n <= 30; n++ {
		b, _ := json.Marshal(entrada(n, "entrada", fmt.Sprint("ref", n%2), 500+n))
		vells = append(vells, b)
		if _, err := db.Exec(`INSERT INTO registre (n, dades) VALUES (?, ?)`, n, b); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	for volta := range 2 { // opening twice changes nothing more
		s, err := Obre(path)
		if err != nil {
			t.Fatalf("open %d: %v", volta, err)
		}
		if volta == 0 {
			if err := s.Afegeix(entrada(31, "entrada", "ref1", 531)); err != nil {
				t.Fatal(err)
			}
		}
		r, err := s.RegistreDe("ref1", 200)
		if err != nil || len(r) != 16 || r[0].N != 1 || r[15].N != 31 {
			t.Fatalf("open %d: %d entries: %v", volta, len(r), err)
		}
		if d, _ := s.RegistreDes("entrada", 520); len(d) != 11 {
			t.Fatalf("open %d: %d entries after 520", volta, len(d))
		}
		tot, err := s.Registre()
		if err != nil || len(tot) != 31 {
			t.Fatalf("whole log: %d %v", len(tot), err)
		}
		for i, b := range vells {
			var got []byte
			if err := s.db.QueryRow(`SELECT dades FROM registre WHERE n = ?`, i+1).Scan(&got); err != nil || string(got) != string(b) {
				t.Fatalf("entry %d changed: %v", i+1, err)
			}
		}
		s.Tanca()
	}
	// A row whose number is not the one of its entry stops the opening.
	db, _ = sql.Open("sqlite", path)
	b, _ := json.Marshal(entrada(99, "entrada", "ref1", 600))
	if _, err := db.Exec(`INSERT INTO registre (n, dades) VALUES (32, ?)`, b); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if s, err := Obre(path); err == nil {
		s.Tanca()
		t.Fatal("a database with a row out of place was opened")
	}
}
