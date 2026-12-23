//go:build !js

package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/sqlite"
	"github.com/qtorb/9xadn/adapter/correu/cua"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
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
		{ref1, "b01", 2}, // of another account, and of the sign-ups
		{ref1, "x1", 0},
		{ref1, "x1", 0}, // again: nothing changes
		{ref1, "x2", 1}, // it has one
		{ref2, "x1", 1},
		{"00000000000000ff", "x9", 1}, // no such account
		{ref1, "b05", 2},              // of the sign-ups: never by hand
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
	// places: one line for each account, and nothing else about it.
	var o bytes.Buffer
	if codi := run([]string{"places", "--db", db}, nil, &o, io.Discard); codi != 0 || o.String() != "b01\nx1\n" {
		t.Errorf("places: %d %q", codi, &o)
	}
	if codi := run([]string{"places", "--db", db + ".no"}, nil, io.Discard, io.Discard); codi != 1 {
		t.Errorf("places on no database: %d", codi)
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

// S23: with --cua-clau, serveix and avisa only leave the mail in the queue,
// sealed with the key of the queue, and xen-id correu sends it.
func TestCuaAPart(t *testing.T) {
	dir := t.TempDir()
	cuaDir, bustia, clau, altra := filepath.Join(dir, "cua"), filepath.Join(dir, "bustia"), filepath.Join(dir, "clau"), filepath.Join(dir, "altra")
	for _, d := range []string{cuaDir, bustia} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	os.Chmod(cuaDir, 0o770)
	os.WriteFile(clau, []byte(strings.Repeat("ab", 32)), 0o600)
	os.WriteFile(altra, []byte(strings.Repeat("cd", 32)), 0o600)
	avisa := []string{"avisa", "--servei", "xen-motor@b01.service", "--alerta", "alerta@example.org", "--cua-dir", cuaDir, "--cua-clau", clau}
	var e bytes.Buffer
	if codi := run(avisa, nil, io.Discard, &e); codi != 0 {
		t.Fatalf("avisa: %d %s", codi, &e)
	}
	es, _ := os.ReadDir(cuaDir)
	if len(es) != 1 {
		t.Fatalf("%d mails in the queue", len(es))
	}
	b, _ := os.ReadFile(filepath.Join(cuaDir, es[0].Name()))
	if bytes.Contains(b, []byte("alerta@")) {
		t.Fatal("the mail is in clear")
	}
	// Who only puts mails in takes no mailbox, and the queue needs its key.
	for _, extra := range [][]string{{"--correu-dir", bustia}, {"--smtp-host", "smtp.example.org", "--smtp-usuari", "u", "--smtp-contrasenya", clau, "--de", "a@example.org"}} {
		if codi := run(append(slices.Clone(avisa), extra...), nil, io.Discard, io.Discard); codi != 2 {
			t.Errorf("avisa with the queue and %s: %d", extra[0], codi)
		}
	}
	if codi := run([]string{"correu", "--cua-dir", cuaDir, "--cua-clau", clau, "--origen", origenProva}, nil, io.Discard, io.Discard); codi != 2 {
		t.Errorf("correu with no mailbox: %d", codi)
	}
	// The sender: it runs until a signal, so the queue is worked here.
	k, err := caixa.DelFitxer(clau)
	if err != nil {
		t.Fatal(err)
	}
	q, err := cua.NovaCompartida(cuaDir, k, fitxer.Nou(bustia), nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { q.Treballa(ctx); close(done) }()
	for d := time.Now().Add(10 * time.Second); time.Now().Before(d); time.Sleep(10 * time.Millisecond) {
		if es, _ := os.ReadDir(cuaDir); len(es) == 0 {
			break
		}
	}
	cancel()
	<-done
	if es, _ := os.ReadDir(bustia); len(es) != 1 {
		t.Fatalf("%d mails sent", len(es))
	}
}
