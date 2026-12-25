package identitat_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// A copy of the server is restored with an erasure in progress, whose 7 days
// are already over. Its owner may have stopped it after that copy: the wait
// starts again, with a new mail and 3 days from it.
func TestReprograma(t *testing.T) {
	b, ses := nouBancE(t)
	vell, fi := b.demana(ses)
	b.r.t = fi + 7*dia
	n, err := b.s.Reprograma()
	if n != 1 || err != nil {
		t.Fatalf("%d %v", n, err)
	}
	// The mail cannot go out for longer than the margin: nobody closes it.
	b.ct.no = "esborrat_reprogramat"
	for range 5 {
		_ = b.s.Avisos()
		b.venciments()
		if e := b.compte().Esborrat; e == nil || e.Tancat != 0 {
			t.Fatalf("closed with no mail: %+v", e)
		}
		b.r.t += dia
	}
	b.ct.no = ""
	b.avisos()
	ms := b.correus()
	if plantilles(ms) != "esborrat_reprogramat" || ms[0].A != nova {
		t.Fatalf("mails: %+v", ms)
	}
	enviat, tk := b.r.t, ms[0].Vars["testimoni"]
	if e := b.compte().Esborrat; e.Fi != enviat+3*dia {
		t.Fatalf("margin: %d, sent at %d", e.Fi, enviat)
	}
	b.avisos()
	if len(b.correus()) != 0 {
		t.Fatal("the mail twice")
	}
	if err := b.s.AturaEsborrat(vell, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("the link of the first mail: %v", err)
	}
	fs, err := b.s.Feines()
	if err != nil || len(fs) != 1 || fs[0].Buida {
		t.Fatalf("the organism is not paused: %+v %v", fs, err)
	}
	b.r.t = enviat + 3*dia - 1
	b.venciments()
	if err := b.s.AturaEsborrat(tk, ip); err != nil {
		t.Fatalf("one second before the end: %v", err)
	}
	b.r.t += 30 * dia
	b.avisos()
	b.venciments()
	if b.compte().Esborrat != nil {
		t.Fatal("it goes on after it was stopped")
	}
}

// Nobody answers: after the 3 days it goes on to the end, and the last mail
// says the real day by which no copy is left, not the one of the policy.
func TestReprogramaSegueix(t *testing.T) {
	b, ses := nouBancE(t)
	_, fi := b.demana(ses)
	b.r.t = fi + 7*dia
	if _, err := b.s.Reprograma(); err != nil {
		t.Fatal(err)
	}
	b.avisos()
	b.correus()
	nouFi := b.r.t + 3*dia
	b.r.t = nouFi
	b.venciments()
	ref := b.compte().Ref
	if b.compte().Esborrat.Tancat == 0 {
		t.Fatal("not closed after the margin")
	}
	// Closed for good: another order changes nothing.
	if n, err := b.s.Reprograma(); n != 0 || err != nil || b.compte().Esborrat.Avisar {
		t.Fatalf("a closed account starts again: %d %v", n, err)
	}
	if err := b.s.Buidada("b01", ref); err != nil {
		t.Fatal(err)
	}
	b.avisos()
	ms := b.correus()
	if plantilles(ms) != "esborrat_fet" || ms[0].Vars["copies"] != strconv.FormatInt(nouFi+23*dia, 10) {
		t.Fatalf("mails: %+v, want %d", ms, nouFi+23*dia)
	}
	if _, err := b.m.Llegeix(nova); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatalf("the account stays: %v", err)
	}
}

// One with more than 3 days left keeps its day; one with no erasure is not
// touched; and twice is another mail with a link of its own.
func TestReprogramaNoEscurca(t *testing.T) {
	b, ses := nouBancE(t)
	if n, err := b.s.Reprograma(); n != 0 || err != nil || b.compte().Esborrat != nil {
		t.Fatalf("with nothing in progress: %d %v", n, err)
	}
	_, fi := b.demana(ses)
	b.r.t = fi - 5*dia
	var tk [2]string
	for i := range tk {
		if n, err := b.s.Reprograma(); n != 1 || err != nil {
			t.Fatalf("%d %v", n, err)
		}
		b.avisos()
		tk[i] = b.correus()[0].Vars["testimoni"]
	}
	if e := b.compte().Esborrat; e.Fi != fi {
		t.Fatalf("the day changed: %d, was %d", e.Fi, fi)
	}
	if err := b.s.AturaEsborrat(tk[0], ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("the link before the last: %v", err)
	}
	if err := b.s.AturaEsborrat(tk[1], ip); err != nil {
		t.Fatal(err)
	}
}

// The new mail waits in the queue for a day: the administrator knows, with
// days left, also when the one of the request had already been looked at.
func TestReprogramaCorreuNoSurt(t *testing.T) {
	b, ses := nouBancE(t)
	b.cfg.Alerta = "alerta@example.org"
	b.engega()
	_, fi := b.demana(ses)
	b.r.t = fi - dia
	b.avisos() // the first mail went out
	b.r.t = fi + dia
	if _, err := b.s.Reprograma(); err != nil {
		t.Fatal(err)
	}
	b.avisos()
	b.correus()
	b.ct.espera = true
	b.r.t += dia - 1
	b.avisos()
	if len(b.correus()) != 0 {
		t.Fatal("told too soon")
	}
	b.r.t++
	b.avisos()
	b.avisos()
	if p := plantilles(b.correus()); p != "avis_esborrat" {
		t.Fatalf("mails: %s", p)
	}
}
