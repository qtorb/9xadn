//go:build !js

package main

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/comptes/sqlite"
	"github.com/qtorb/9xadn/identitat"
)

// xen-id placa (B9): the account of the administrator gets its place, once,
// and no place changes hands. SYNTHETIC accounts.
func TestPlaca(t *testing.T) {
	db := filepath.Join(t.TempDir(), "comptes.db")
	c, err := sqlite.Obre(db)
	if err != nil {
		t.Fatal(err)
	}
	const ref1, ref2 = "00000000000000a1", "00000000000000a2"
	for _, k := range []identitat.Compte{{Id: "u@example.org", Correu: "u@example.org", Ref: ref1}, {Id: "dos@example.org", Correu: "dos@example.org", Ref: ref2, Placa: "b01"}} {
		if err := c.Desa(k); err != nil {
			t.Fatal(err)
		}
	}
	c.Tanca()
	fes := func(ref, placa string) (int, string) {
		var o, e bytes.Buffer
		codi := run([]string{"placa", "--db", db, "--compte", ref, "--placa", placa}, nil, &o, &e)
		if strings.Contains(o.String()+e.String(), "@") {
			t.Errorf("placa says an address: %s%s", &o, &e)
		}
		return codi, o.String() + e.String()
	}
	for _, x := range []struct {
		ref, placa string
		codi       int
	}{
		{ref1, "b01", 1}, // of another account
		{ref1, "x1", 0},
		{ref1, "x1", 0}, // again: nothing changes
		{ref1, "x2", 1}, // it has one
		{ref2, "x1", 1},
		{"00000000000000ff", "x9", 1}, // no such account
		{"", "x9", 2},
		{ref1, "X1", 2},
		{ref1, "", 2},
	} {
		if codi, txt := fes(x.ref, x.placa); codi != x.codi {
			t.Errorf("placa %q %q: %d %s", x.ref, x.placa, codi, txt)
		}
	}
	if codi := run([]string{"placa", "--db", db + ".no", "--compte", ref1, "--placa", "x1"}, nil, io.Discard, io.Discard); codi != 1 {
		t.Errorf("placa on no database: %d", codi)
	}
	c, err = sqlite.Obre(db)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Tanca()
	k, err := c.Llegeix("u@example.org")
	if err != nil || k.Placa != "x1" || k.Versio != 2 {
		t.Errorf("account after: %+v %v", k, err)
	}
	r, err := c.Registre()
	if err != nil || len(r) != 1 || r[0].Tipus != "placa" || r[0].Compte != ref1 || identitat.VerificaRegistre(r) != nil {
		t.Errorf("log after: %+v %v", r, err)
	}
}

// With a mail server and no queue, serveix does not start (S12).
func TestServeixDemanaCua(t *testing.T) {
	var e bytes.Buffer
	args := []string{"serveix", "--db", "x", "--clau", "y", "--origen", origenProva, "--smtp-host", "smtp.example.org", "--smtp-usuari", "u", "--smtp-contrasenya", "/no", "--de", "a@example.org"}
	if codi := run(args, nil, io.Discard, &e); codi != 2 || !strings.Contains(e.String(), "--cua-dir") {
		t.Fatalf("serveix with SMTP and no queue: %d %s", codi, &e)
	}
	e.Reset()
	if codi := run(append(args, "--cua-dir", "/no"), nil, io.Discard, &e); codi == 0 || strings.Contains(e.String(), "demana --cua-dir") {
		t.Fatalf("serveix with the queue: %d %s", codi, &e)
	}
}
