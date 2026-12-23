package identitat_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// S8 and S9 of the independent review (issue 167). SYNTHETIC accounts.

// espera is the wait, in days, of the recovery in course of an account.
func (b *banc) espera(a string) int {
	b.t.Helper()
	id, _ := identitat.NormalitzaCorreu(a)
	c, err := b.m.Llegeix(id)
	if err != nil || c.Recuperacio == nil {
		b.t.Fatalf("%s: no recovery in course (%v)", a, err)
	}
	return int(c.Recuperacio.Espera / dia)
}

func (b *banc) alta(n int) []string {
	b.t.Helper()
	var as []string
	for i := range n {
		a := fmt.Sprintf("c%02d@example.org", i)
		if _, _, err := b.s.Alta(a, pw); err != nil {
			b.t.Fatal(err)
		}
		as = append(as, a)
	}
	return as
}

func fres(b *banc) (n int) {
	reg, _ := b.m.Registre()
	for _, e := range reg {
		if e.Tipus == "fre_global" {
			n++
		}
	}
	return n
}

// With 40 accounts the brake needs 4 of them (10 %), not the 3 of the
// configuration: three accounts of one person do not turn it on.
func TestFreProporcional(t *testing.T) {
	b := nouBanc(t, identitat.Config{FreLlindar: 3, Alerta: "alerta@example.org"})
	as := b.alta(39) // 40 with the one of the bench
	for _, a := range as[:3] {
		if err := b.s.DemanaRecuperacio(a, ip); err != nil {
			t.Fatal(err)
		}
		if d := b.espera(a); d != 7 {
			t.Fatalf("%s waits %d days with 3 of 40 accounts asking", a, d)
		}
	}
	if fres(b) != 0 {
		t.Fatal("the brake went on with 3 of 40 accounts")
	}
	b.s.DemanaRecuperacio(as[3], ip)
	if d := b.espera(as[3]); d != 14 || fres(b) != 1 {
		t.Fatalf("the fourth account waits %d days, %d brakes in the log", d, fres(b))
	}
	// The ones already waiting are not made to wait longer.
	if d := b.espera(as[0]); d != 7 {
		t.Fatalf("a recovery already started now waits %d days", d)
	}
	// With few accounts the threshold is the configured one.
	p := nouBanc(t, identitat.Config{FreLlindar: 3})
	ps := p.alta(5)
	p.s.DemanaRecuperacio(ps[0], ip)
	p.s.DemanaRecuperacio(ps[1], ip)
	p.s.DemanaRecuperacio(ps[2], ip)
	if p.espera(ps[1]) != 7 || p.espera(ps[2]) != 14 {
		t.Fatalf("6 accounts, threshold 3: %d and %d days", p.espera(ps[1]), p.espera(ps[2]))
	}
}

// One account that asks, is stopped and asks again counts once.
func TestFreComptesDiferents(t *testing.T) {
	b := nouBanc(t, identitat.Config{FreLlindar: 2})
	s := b.sessio()
	for range 2 {
		if err := b.s.DemanaRecuperacio(adreca, ip); err != nil {
			t.Fatal(err)
		}
		if d := b.espera(adreca); d != 7 {
			t.Fatalf("one account alone waits %d days", d)
		}
		if err := b.s.AturaRecuperacioSessio(s, ip); err != nil {
			t.Fatal(err)
		}
	}
	if fres(b) != 0 {
		t.Fatal("one account turned the brake on by itself")
	}
}

// With the brake on, the operator gets one mail a day, not one per request.
func TestFreUnAvisAlDia(t *testing.T) {
	b := nouBanc(t, identitat.Config{FreLlindar: 2, Alerta: "alerta@example.org"})
	as := b.alta(8)
	b.correus()
	alertes := func() (n int) {
		for _, m := range b.correus() {
			if m.Plantilla == "fre_global" {
				if m.A != "alerta@example.org" {
					t.Fatalf("alert to %s", m.A)
				}
				n++
			}
		}
		return n
	}
	for _, a := range as[:6] {
		b.s.DemanaRecuperacio(a, ip)
	}
	for _, a := range as[1:6] {
		if b.espera(a) != 14 {
			t.Fatalf("%s: %d days with the brake on", a, b.espera(a))
		}
	}
	if n := alertes(); n != 1 || fres(b) != 1 {
		t.Fatalf("five requests with the brake on: %d mails, %d log entries", n, fres(b))
	}
	// A day later, with the brake on again, one more.
	b.r.t += 25 * 3600
	b.s.DemanaRecuperacio(as[6], ip)
	if n := alertes(); n != 0 {
		t.Fatalf("one request alone in a day: %d alerts", n)
	}
	b.s.DemanaRecuperacio(as[7], ip)
	if n := alertes(); n != 1 || fres(b) != 2 {
		t.Fatalf("the day after: %d mails, %d log entries", n, fres(b))
	}
}

func (b *banc) totpNou() []byte {
	b.t.Helper()
	id, _ := identitat.NormalitzaCorreu(adreca)
	c, err := b.m.Llegeix(id)
	if err != nil {
		b.t.Fatal(err)
	}
	return c.TOTPNou
}

// A recovery stopped or run out after its final link was used leaves no
// TOTP secret behind: whoever held the link has seen it.
func TestTOTPNouNoSobreviu(t *testing.T) {
	confirma := func(b *banc) string {
		ms := b.recupera(7)
		if _, _, err := b.s.ConfirmaRecuperacio(ms[len(ms)-1].Vars["confirma"], ip); err != nil {
			t.Fatal(err)
		}
		if b.totpNou() == nil {
			t.Fatal("the final link prepared no secret")
		}
		return ms[len(ms)-1].Vars["atura"]
	}
	// Stopped from an open session. Before that, the session cannot switch
	// to the secret of the recovery, even with a good code of it.
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	ms := b.recupera(7)
	_, uri, err := b.s.ConfirmaRecuperacio(ms[len(ms)-1].Vars["confirma"], ip)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.ConfirmaTOTP(s, identitat.CodiTOTP(secretDe(t, uri), b.r.t), ip); !errors.Is(err, identitat.ErrEstat) {
		t.Fatalf("a session switched to the secret of a recovery: %v", err)
	}
	if err := b.s.AturaRecuperacioSessio(s, ip); err != nil || b.totpNou() != nil {
		t.Fatalf("stopped from a session: secret kept (%v)", err)
	}
	// Stopped from the link of a mail.
	b = nouBanc(t, identitat.Config{})
	atura := confirma(b)
	if err := b.s.AturaRecuperacio(atura, ip); err != nil || b.totpNou() != nil {
		t.Fatalf("stopped from the mail: secret kept (%v)", err)
	}
	// Run out: the 30 minutes of the last step go by.
	b = nouBanc(t, identitat.Config{})
	confirma(b)
	b.r.t += 31 * 60
	if err := b.s.Avisos(); err != nil || b.totpNou() != nil {
		t.Fatalf("run out: secret kept (%v)", err)
	}
	// A change of TOTP prepared from a session is not thrown away by a
	// recovery that never got to its final link.
	b = nouBanc(t, identitat.Config{})
	s = b.sessio()
	if _, err := b.s.NouTOTP(s, pw, b.totp(), ip); err != nil {
		t.Fatal(err)
	}
	b.s.DemanaRecuperacio(adreca, ip)
	if err := b.s.AturaRecuperacioSessio(s, ip); err != nil || b.totpNou() == nil {
		t.Fatalf("a prepared change was lost with a recovery that saw no secret (%v)", err)
	}
}

// A secret prepared for a change of TOTP is good for 30 minutes.
func TestTOTPNouCaduca(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	uri, err := b.s.NouTOTP(s, pw, b.totp(), ip)
	if err != nil {
		t.Fatal(err)
	}
	nou := secretDe(t, uri)
	b.r.t += 29 * 60
	if b.s.Avisos(); b.totpNou() == nil {
		t.Fatal("thrown away before its 30 minutes")
	}
	b.r.t += 60
	if _, err := b.s.ConfirmaTOTP(s, identitat.CodiTOTP(nou, b.r.t), ip); !errors.Is(err, identitat.ErrEstat) {
		t.Fatalf("confirmed after 30 minutes: %v", err)
	}
	if b.s.Avisos(); b.totpNou() != nil {
		t.Fatal("the round kept a secret that ran out")
	}
	reg, _ := b.m.Registre()
	if e := reg[len(reg)-1]; e.Tipus != "totp_preparat" || e.Resultat != "caducat" {
		t.Fatalf("log: %+v", e)
	}
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatal(err)
	}
	// Within its time it still works.
	b.r.t += 30
	uri, err = b.s.NouTOTP(s, pw, b.totp(), ip)
	if err != nil {
		t.Fatal(err)
	}
	b.r.t += 60
	if _, err := b.s.ConfirmaTOTP(s, identitat.CodiTOTP(secretDe(t, uri), b.r.t), ip); err != nil {
		t.Fatalf("confirmed a minute later: %v", err)
	}
}
