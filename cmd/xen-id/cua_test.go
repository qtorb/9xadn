//go:build !js

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/cua"
	"github.com/qtorb/9xadn/identitat"
)

// S1 and S6 of the independent review (issue 167), as the review asks to
// close them: a mail server that takes 5 s, 20 requests at once that each
// send a mail, and the session of another account in less than 100 ms. All
// accounts are SYNTHETIC (example.org).

// correuLent takes temps for each mail.
type correuLent struct {
	temps  time.Duration
	enviat atomic.Int32
}

func (c *correuLent) Envia(identitat.Missatge) error {
	time.Sleep(c.temps)
	c.enviat.Add(1)
	return nil
}

func TestCorreuLentNoAturaNingu(t *testing.T) {
	k, _ := caixa.Nova(make([]byte, 32))
	dir := filepath.Join(t.TempDir(), "cua")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	lent := &correuLent{temps: 5 * time.Second}
	q, err := cua.Nova(dir, k, lent, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go q.Treballa(ctx)
	r := &rellotgeProva{1798761600}
	s := identitat.Nou(identitat.Ports{Comptes: memoria.Nou(), Correu: q, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, config(identitat.Config{}))
	var uri string
	for i := range 21 {
		u, _, err := s.Alta(fmt.Sprintf("p%02d@example.org", i), pw)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			uri = u
		}
	}
	repte, err := s.Entra("p00@example.org", pw, "192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	sessio, err := s.SegonFactor(repte, codiTOTP(secretDe(t, uri), r.t), "192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	// Twenty requests at once, each one sends a mail: none waits for the
	// mail server, with an account or without.
	var wg sync.WaitGroup
	var pitjor atomic.Int64
	mesura := func(f func() error) {
		defer wg.Done()
		start := time.Now()
		if err := f(); err != nil {
			t.Error(err)
		}
		d := int64(time.Since(start))
		for m := pitjor.Load(); d > m && !pitjor.CompareAndSwap(m, d); m = pitjor.Load() {
		}
	}
	for i := 1; i <= 20; i++ {
		wg.Add(2)
		go mesura(func() error { return s.DemanaRestabliment(fmt.Sprintf("p%02d@example.org", i), "192.0.2.1") })
		go mesura(func() error { return s.DemanaRestabliment(fmt.Sprintf("ningu%02d@example.org", i), "192.0.2.1") })
	}
	// Meanwhile, the app of another account.
	var sessioPitjor time.Duration
	for range 50 {
		start := time.Now()
		if v, err := s.Sessio(sessio); err != nil || v.Correu != "p00@example.org" {
			t.Fatalf("session: %+v %v", v, err)
		}
		sessioPitjor = max(sessioPitjor, time.Since(start))
		time.Sleep(2 * time.Millisecond)
	}
	wg.Wait()
	if sessioPitjor > 100*time.Millisecond {
		t.Errorf("a session took %v with a 5 s mail server and 20 requests", sessioPitjor)
	}
	if d := time.Duration(pitjor.Load()); d > time.Second {
		t.Errorf("a request that sends a mail took %v: it waited for the mail server", d)
	}
	// The twenty mails are waiting or being sent, not lost: at most one is
	// out after this short while.
	if n, e := q.Pendents(), int(lent.enviat.Load()); n+e != 20 || e > 1 {
		t.Errorf("%d waiting and %d sent, want 20 in all", n, e)
	}
}

// The time of an answer does not say whether the address has an account
// (S6): with the queue, asking for a reset or a recovery costs the same.
func TestTempsNoDiuSiHiHaCompte(t *testing.T) {
	k, _ := caixa.Nova(make([]byte, 32))
	dir := filepath.Join(t.TempDir(), "cua")
	os.Mkdir(dir, 0o700)
	q, err := cua.Nova(dir, k, &correuLent{temps: 800 * time.Millisecond}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go q.Treballa(ctx)
	r := &rellotgeProva{1798761600}
	s := identitat.Nou(identitat.Ports{Comptes: memoria.Nou(), Correu: q, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, config(identitat.Config{}))
	for i := range 2 {
		if _, _, err := s.Alta(fmt.Sprintf("p%d@example.org", i), pw); err != nil {
			t.Fatal(err)
		}
	}
	temps := func(f func() error) time.Duration {
		start := time.Now()
		if err := f(); err != nil {
			t.Fatal(err)
		}
		return time.Since(start)
	}
	for _, c := range []struct {
		nom string
		f   func(adreca string) error
	}{
		{"restabliment", func(a string) error { return s.DemanaRestabliment(a, "192.0.2.1") }},
		{"recuperacio", func(a string) error { return s.DemanaRecuperacio(a, "192.0.2.1") }},
	} {
		amb := temps(func() error { return c.f("p0@example.org") })
		sense := temps(func() error { return c.f("ningu@example.org") })
		// The mail server takes 800 ms: before the queue that was the gap.
		if amb > 200*time.Millisecond || sense > 200*time.Millisecond {
			t.Errorf("%s: %v with an account, %v without", c.nom, amb, sense)
		}
	}
}

// serveix refuses a queue folder that others can read.
func TestCuaDirOberta(t *testing.T) {
	dir := t.TempDir()
	db, clau := filepath.Join(dir, "c.db"), filepath.Join(dir, "clau")
	os.WriteFile(clau, []byte("0000000000000000000000000000000000000000000000000000000000000000\n"), 0o400)
	oberta := filepath.Join(dir, "cua")
	os.Mkdir(oberta, 0o755)
	os.Chmod(oberta, 0o755)
	correus := filepath.Join(dir, "correus")
	os.Mkdir(correus, 0o700)
	var e strings.Builder
	c := run([]string{"serveix", "--db", db, "--clau", clau, "--origen", "https://app.example.org", "--correu-dir", correus, "--cua-dir", oberta, "--escolta", "unix:" + filepath.Join(dir, "id.sock")}, strings.NewReader(""), io.Discard, &e)
	if c != 1 || !strings.Contains(e.String(), "cua") {
		t.Fatalf("exit %d: %s", c, e.String())
	}
}
