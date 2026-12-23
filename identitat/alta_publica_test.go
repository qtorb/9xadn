package identitat_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

// Public sign-up (B3 of doc 33). SYNTHETIC addresses and passwords.

const avisV = "2026-12-23"

func obert(places ...string) (identitat.Config, *bool) {
	on := true
	return identitat.Config{Places: places, Altes: func() bool { return on }, Alerta: "alerta@example.org"}, &on
}

// codiDe gives the code of the last sign-up mail sent to the address.
func codiDe(t *testing.T, b *banc, a string) string {
	t.Helper()
	all, err := b.correu.Tots()
	if err != nil {
		t.Fatal(err)
	}
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].A == a && all[i].Plantilla == "alta_codi" {
			return all[i].Vars["codi"]
		}
	}
	t.Fatalf("no sign-up mail for %s", a)
	return ""
}

// neix runs the three steps for one address.
func neix(t *testing.T, b *banc, a, ip string) (sessio string, codis []string) {
	t.Helper()
	tk, err := b.s.AltaDemana(a, avisV, "ca", true, "", ip)
	if err != nil {
		t.Fatal(err)
	}
	uri, err := b.s.AltaCodi(tk, codiDe(t, b, a), pw2, ip)
	if err != nil {
		t.Fatal(err)
	}
	sessio, codis, err = b.s.AltaTOTP(tk, identitat.CodiTOTP(secretDe(t, uri), b.r.t), ip)
	if err != nil {
		t.Fatal(err)
	}
	return sessio, codis
}

func TestAltaPublica(t *testing.T) {
	cfg, _ := obert("b01", "b02")
	b := nouBanc(t, cfg)
	if e, err := b.s.AltesEstat(); err != nil || e != identitat.AltesObertes {
		t.Fatalf("state %q %v", e, err)
	}
	b.correus()
	reg0, _ := b.m.Registre()
	tk, err := b.s.AltaDemana("Nova@Example.org", avisV, "es", true, "", ip)
	if err != nil {
		t.Fatal(err)
	}
	ms := b.correus()
	if len(ms) != 1 || ms[0].Plantilla != "alta_codi" || ms[0].A != "nova@example.org" || ms[0].Vars["l"] != "es" || len(ms[0].Vars["codi"]) != 6 {
		t.Fatalf("mails: %+v", ms)
	}
	// Until the code is good there is no account, no place and no entry.
	if _, err := b.m.Llegeix("nova@example.org"); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatalf("an account before the code: %v", err)
	}
	if reg, _ := b.m.Registre(); len(reg) != len(reg0) {
		t.Fatalf("asking for a code wrote %d entries", len(reg)-len(reg0))
	}
	// The third step does not work before the second: there is no secret
	// yet, and the code of an empty secret is not good.
	if _, _, err := b.s.AltaTOTP(tk, identitat.CodiTOTP(nil, b.r.t), ip); !errors.Is(err, identitat.ErrAltaCaducada) {
		t.Fatalf("TOTP before the mail code: %v", err)
	}
	if _, err := b.m.Llegeix("nova@example.org"); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatal("an account was born without the mail code")
	}
	// The password is checked before a try is spent.
	var feble identitat.ErrContrasenya
	for range 8 {
		if _, err := b.s.AltaCodi(tk, ms[0].Vars["codi"], "curta", ip); !errors.As(err, &feble) {
			t.Fatalf("weak password: %v", err)
		}
	}
	uri, err := b.s.AltaCodi(tk, ms[0].Vars["codi"], pw2, ip)
	if err != nil || !strings.HasPrefix(uri, "otpauth://totp/") {
		t.Fatalf("code: %q %v", uri, err)
	}
	if _, err := b.m.Llegeix("nova@example.org"); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatalf("an account before the TOTP code: %v", err)
	}
	// The code of the mail is spent.
	if _, err := b.s.AltaCodi(tk, ms[0].Vars["codi"], pw2, ip); !errors.Is(err, identitat.ErrAltaCaducada) {
		t.Fatalf("code twice: %v", err)
	}
	if _, _, err := b.s.AltaTOTP(tk, "000000", ip); !errors.Is(err, identitat.ErrAltaCodi) && identitat.CodiTOTP(secretDe(t, uri), b.r.t) != "000000" {
		t.Fatalf("wrong TOTP: %v", err)
	}
	s, codis, err := b.s.AltaTOTP(tk, identitat.CodiTOTP(secretDe(t, uri), b.r.t), ip)
	if err != nil || len(codis) != 10 {
		t.Fatalf("birth: %v, %d codes", err, len(codis))
	}
	// Born whole: place, declaration, notice, TOTP, codes and a session.
	c, err := b.m.Llegeix("nova@example.org")
	if err != nil || c.Placa != "b01" || c.Major != b.r.t || c.Avis != avisV || len(c.TOTP) == 0 || len(c.TOTPNou) != 0 || len(c.Codis) != 10 || len(c.Sessions) != 1 || !c.Diferida {
		t.Fatalf("account: %+v %v", c, err)
	}
	v, err := b.s.Sessio(s)
	if err != nil || v.Placa != "b01" || v.Correu != "nova@example.org" || v.CodisRestants != 10 {
		t.Fatalf("session: %+v %v", v, err)
	}
	// The token of the sign-up is spent, and the TOTP code too.
	if _, _, err := b.s.AltaTOTP(tk, identitat.CodiTOTP(secretDe(t, uri), b.r.t), ip); !errors.Is(err, identitat.ErrAltaCaducada) {
		t.Fatalf("birth twice: %v", err)
	}
	// One entry, «alta», with no address in it; the chain holds.
	reg, _ := b.m.Registre()
	if len(reg) != len(reg0)+1 || reg[len(reg)-1].Tipus != "alta" || reg[len(reg)-1].Compte != c.Ref || reg[len(reg)-1].IP != ip {
		t.Fatalf("log: %+v", reg[len(reg0):])
	}
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatal(err)
	}
	for _, e := range reg {
		if strings.Contains(fmt.Sprint(e), "nova@") {
			t.Fatal("the address is in the log")
		}
	}
	// The person signs in with the password and the TOTP of the sign-up.
	b.r.t += 30
	repte, err := b.s.Entra("nova@example.org", pw2, ip)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.SegonFactor(repte, identitat.CodiTOTP(secretDe(t, uri), b.r.t), ip); err != nil {
		t.Fatal(err)
	}
	// And a recovery code of the ten works.
	b.r.t += 30
	repte, _ = b.s.Entra("nova@example.org", pw2, ip)
	if _, err := b.s.SegonFactor(repte, codis[3], ip); err != nil {
		t.Fatal(err)
	}
}

// Closed by default, and closed means that no sign-up ends either.
func TestAltesTancades(t *testing.T) {
	for name, cfg := range map[string]identitat.Config{
		"no switch":  {Places: []string{"b01"}},
		"switch off": {Places: []string{"b01"}, Altes: func() bool { return false }},
	} {
		b := nouBanc(t, cfg)
		b.correus()
		if e, _ := b.s.AltesEstat(); e != identitat.AltesTancades {
			t.Errorf("%s: state %q", name, e)
		}
		if _, err := b.s.AltaDemana("nova@example.org", avisV, "ca", true, "", ip); !errors.Is(err, identitat.ErrAltesTancades) {
			t.Errorf("%s: %v", name, err)
		}
		if ms := b.correus(); len(ms) != 0 {
			t.Errorf("%s: %d mails", name, len(ms))
		}
	}
	cfg, on := obert("b01")
	b := nouBanc(t, cfg)
	tk, _ := b.s.AltaDemana("nova@example.org", avisV, "ca", true, "", ip)
	codi := codiDe(t, b, "nova@example.org")
	*on = false
	if _, err := b.s.AltaCodi(tk, codi, pw2, ip); !errors.Is(err, identitat.ErrAltesTancades) {
		t.Fatalf("code with sign-ups closed: %v", err)
	}
	*on = true
	uri, err := b.s.AltaCodi(tk, codi, pw2, ip)
	if err != nil {
		t.Fatal(err)
	}
	*on = false
	if _, _, err := b.s.AltaTOTP(tk, identitat.CodiTOTP(secretDe(t, uri), b.r.t), ip); !errors.Is(err, identitat.ErrAltesTancades) {
		t.Fatalf("birth with sign-ups closed: %v", err)
	}
	if _, err := b.m.Llegeix("nova@example.org"); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatal("an account was born with sign-ups closed")
	}
	// The accounts that are there do not notice.
	if _, err := b.entra(pw, b.totp()); err != nil {
		t.Fatalf("sign-in with sign-ups closed: %v", err)
	}
}

// What is refused before anything is kept or sent.
func TestAltaRefusada(t *testing.T) {
	cfg, _ := obert("b01")
	b := nouBanc(t, cfg)
	b.correus()
	for name, f := range map[string]func() error{
		"address":   func() error { _, err := b.s.AltaDemana("no és adreça", avisV, "ca", true, "", ip); return err },
		"minor":     func() error { _, err := b.s.AltaDemana("nova@example.org", avisV, "ca", false, "", ip); return err },
		"no notice": func() error { _, err := b.s.AltaDemana("nova@example.org", "", "ca", true, "", ip); return err },
		"notice": func() error {
			_, err := b.s.AltaDemana("nova@example.org", "V 1<script>", "ca", true, "", ip)
			return err
		},
	} {
		if err := f(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := func() error { _, err := b.s.AltaDemana("nova@example.org", avisV, "ca", false, "", ip); return err }(); !errors.Is(err, identitat.ErrMenor) {
		t.Errorf("minor: %v", err)
	}
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("%d mails for refused requests", len(ms))
	}
	// A language that is not one of the three is Catalan.
	if _, err := b.s.AltaDemana("nova@example.org", avisV, "xx", true, "", ip); err != nil {
		t.Fatal(err)
	}
	if ms := b.correus(); len(ms) != 1 || ms[0].Vars["l"] != "ca" {
		t.Fatalf("language: %+v", ms)
	}
}

// The code: 15 minutes, 5 tries, and only with the browser that asked.
func TestAltaCodi(t *testing.T) {
	cfg, _ := obert("b01", "b02", "b03")
	b := nouBanc(t, cfg)
	a := "nova@example.org"
	altre := func(c string) string {
		if c == "123456" {
			return "654321"
		}
		return "123456"
	}
	// Five wrong tries: the sixth, with the right code, is late.
	tk, _ := b.s.AltaDemana(a, avisV, "ca", true, "", ip)
	codi := codiDe(t, b, a)
	for i := range 5 {
		if _, err := b.s.AltaCodi(tk, altre(codi), pw2, ip); !errors.Is(err, identitat.ErrAltaCodi) {
			t.Fatalf("wrong try %d: %v", i+1, err)
		}
	}
	if _, err := b.s.AltaCodi(tk, codi, pw2, ip); !errors.Is(err, identitat.ErrAltaCaducada) {
		t.Fatalf("after five tries: %v", err)
	}
	// Four wrong and then the right one: good.
	tk, _ = b.s.AltaDemana(a, avisV, "ca", true, "", "192.0.2.2")
	codi = codiDe(t, b, a)
	for range 4 {
		b.s.AltaCodi(tk, altre(codi), pw2, ip)
	}
	if _, err := b.s.AltaCodi(tk, codi, pw2, ip); err != nil {
		t.Fatalf("fifth try, right: %v", err)
	}
	// After 15 minutes, late. One second before, good.
	for _, c := range []struct {
		espera int64
		bo     bool
	}{{15*60 - 1, true}, {15 * 60, false}} {
		n := "tard" + fmt.Sprint(c.espera) + "@example.org"
		tk, err := b.s.AltaDemana(n, avisV, "ca", true, "", "192.0.2.3")
		if err != nil {
			t.Fatal(err)
		}
		codi := codiDe(t, b, n)
		b.r.t += c.espera
		_, err = b.s.AltaCodi(tk, codi, pw2, "192.0.2.3")
		if c.bo && err != nil || !c.bo && !errors.Is(err, identitat.ErrAltaCaducada) {
			t.Fatalf("after %d s: %v", c.espera, err)
		}
	}
	// The code of one browser does not work with the token of another.
	b.r.t += 3600
	t1, _ := b.s.AltaDemana("u1@example.org", avisV, "ca", true, "", "192.0.2.4")
	c1 := codiDe(t, b, "u1@example.org")
	t2, _ := b.s.AltaDemana("u2@example.org", avisV, "ca", true, "", "192.0.2.5")
	if _, err := b.s.AltaCodi(t2, c1, pw2, ip); !errors.Is(err, identitat.ErrAltaCodi) && c1 != codiDe(t, b, "u2@example.org") {
		t.Fatalf("code of another browser: %v", err)
	}
	for _, bad := range []string{"", "x", t1 + "x", strings.Repeat("A", 26)} {
		if _, err := b.s.AltaCodi(bad, c1, pw2, ip); !errors.Is(err, identitat.ErrAltaCaducada) {
			t.Fatalf("token %q: %v", bad, err)
		}
	}
	// A code that is not six digits is wrong even if it «matches».
	if _, err := b.s.AltaCodi(t1, " "+c1, pw2, ip); !errors.Is(err, identitat.ErrAltaCodi) {
		t.Fatalf("code with a space: %v", err)
	}
}

// With or without an account: the same answer, and the mail says which.
// name+tag@ is the mailbox of name@.
func TestAltaJaTeCompte(t *testing.T) {
	cfg, _ := obert("b01", "b02", "b03")
	b := nouBanc(t, cfg)
	b.correus()
	for i, a := range []string{adreca, "provador+beta@example.org", "PROVADOR+x+y@example.org"} {
		tk, err := b.s.AltaDemana(a, avisV, "en", true, "", fmt.Sprintf("192.0.2.%d", i+10))
		if err != nil || len(tk) < 16 {
			t.Fatalf("%s: %q %v", a, tk, err)
		}
		ms := b.correus()
		if len(ms) != 1 || ms[0].Plantilla != "alta_ja_hi_ha" || ms[0].Vars["codi"] != "" || ms[0].Vars["l"] != "en" {
			t.Fatalf("%s: mails %+v", a, ms)
		}
		// No code works: wrong five times, then late, like any other.
		for j := range 5 {
			if _, err := b.s.AltaCodi(tk, fmt.Sprintf("%06d", j), pw2, ip); !errors.Is(err, identitat.ErrAltaCodi) {
				t.Fatalf("%s try %d: %v", a, j+1, err)
			}
		}
		if _, err := b.s.AltaCodi(tk, "000007", pw2, ip); !errors.Is(err, identitat.ErrAltaCaducada) {
			t.Fatalf("%s after five: %v", a, err)
		}
	}
	// The account that was there is untouched.
	if _, err := b.entra(pw, b.totp()); err != nil {
		t.Fatal(err)
	}
	// Two browsers with two tags of one new mailbox: the one that confirms
	// ends the other, and after the birth the other tag has an account.
	t1, _ := b.s.AltaDemana("doble+a@example.org", avisV, "ca", true, "", "192.0.2.20")
	c1 := codiDe(t, b, "doble+a@example.org")
	t2, _ := b.s.AltaDemana("doble+b@example.org", avisV, "ca", true, "", "192.0.2.21")
	c2 := codiDe(t, b, "doble+b@example.org")
	uri, err := b.s.AltaCodi(t2, c2, pw2, "192.0.2.21")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AltaCodi(t1, c1, pw2, "192.0.2.20"); !errors.Is(err, identitat.ErrAltaCaducada) {
		t.Fatalf("second tag of a confirmed mailbox: %v", err)
	}
	if _, _, err := b.s.AltaTOTP(t2, identitat.CodiTOTP(secretDe(t, uri), b.r.t), "192.0.2.21"); err != nil {
		t.Fatal(err)
	}
	b.correus()
	b.s.AltaDemana("doble@example.org", avisV, "ca", true, "", "192.0.2.22")
	if ms := b.correus(); len(ms) != 1 || ms[0].Plantilla != "alta_ja_hi_ha" {
		t.Fatalf("mailbox with an account under a tag: %+v", ms)
	}
}

// Full is said before any mail goes out; a place kept counts, and comes
// back after 30 minutes if the sign-up is not finished.
func TestAltaPle(t *testing.T) {
	cfg, _ := obert("b01")
	b := nouBanc(t, cfg)
	t1, _ := b.s.AltaDemana("u1@example.org", avisV, "ca", true, "", "192.0.2.1")
	c1 := codiDe(t, b, "u1@example.org")
	t2, _ := b.s.AltaDemana("u2@example.org", avisV, "ca", true, "", "192.0.2.2")
	c2 := codiDe(t, b, "u2@example.org")
	uri, err := b.s.AltaCodi(t1, c1, pw2, "192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	// The last place is kept: the other sees «full» and is dropped.
	if _, err := b.s.AltaCodi(t2, c2, pw2, "192.0.2.2"); !errors.Is(err, identitat.ErrPle) {
		t.Fatalf("second for the last place: %v", err)
	}
	if _, err := b.s.AltaCodi(t2, c2, pw2, "192.0.2.2"); !errors.Is(err, identitat.ErrAltaCaducada) {
		t.Fatalf("after «full»: %v", err)
	}
	if e, _ := b.s.AltesEstat(); e != identitat.AltesPlenes {
		t.Fatalf("state %q", e)
	}
	b.correus()
	if _, err := b.s.AltaDemana("u3@example.org", avisV, "ca", true, "", "192.0.2.3"); !errors.Is(err, identitat.ErrPle) {
		t.Fatalf("request when full: %v", err)
	}
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("%d mails when full", len(ms))
	}
	// 30 minutes later nobody finished: the place is free again and the
	// first one is late.
	b.r.t += 30*60 - 1
	if e, _ := b.s.AltesEstat(); e != identitat.AltesPlenes {
		t.Fatalf("one second before the end: %q", e)
	}
	b.r.t++
	if e, _ := b.s.AltesEstat(); e != identitat.AltesObertes {
		t.Fatalf("after 30 minutes: %q", e)
	}
	if _, _, err := b.s.AltaTOTP(t1, identitat.CodiTOTP(secretDe(t, uri), b.r.t), "192.0.2.1"); !errors.Is(err, identitat.ErrAltaCaducada) {
		t.Fatalf("birth after 30 minutes: %v", err)
	}
	if _, err := b.m.Llegeix("u1@example.org"); !errors.Is(err, identitat.ErrNoTrobat) {
		t.Fatal("an account was born late")
	}
	// Someone takes it; then it is full for good.
	b.r.t += 3600
	neix(t, b, "u4@example.org", "192.0.2.4")
	b.r.t += 24 * 3600
	if e, _ := b.s.AltesEstat(); e != identitat.AltesPlenes {
		t.Fatalf("with the place taken: %q", e)
	}
	// No places configured: full.
	b2 := nouBanc(t, identitat.Config{Altes: func() bool { return true }})
	if e, _ := b2.s.AltesEstat(); e != identitat.AltesPlenes {
		t.Fatalf("no places: %q", e)
	}
}

// Two people at once for the last place: one is born, the other is not.
func TestAltaUltimaPlacaAlhora(t *testing.T) {
	for range 20 {
		cfg, _ := obert("b01")
		b := nouBanc(t, cfg)
		type u struct{ tk, codi, ip string }
		var us []u
		for i := range 2 {
			a := fmt.Sprintf("u%d@example.org", i)
			x := u{ip: fmt.Sprintf("192.0.2.%d", i+1)}
			x.tk, _ = b.s.AltaDemana(a, avisV, "ca", true, "", x.ip)
			x.codi = codiDe(t, b, a)
			us = append(us, x)
		}
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i, x := range us {
			wg.Add(1)
			go func() {
				defer wg.Done()
				uri, err := b.s.AltaCodi(x.tk, x.codi, pw2, x.ip)
				if err == nil {
					_, _, err = b.s.AltaTOTP(x.tk, identitat.CodiTOTP(secretDe(t, uri), b.r.t), x.ip)
				}
				errs[i] = err
			}()
		}
		wg.Wait()
		if (errs[0] == nil) == (errs[1] == nil) || !errors.Is(errors.Join(errs...), identitat.ErrPle) {
			t.Fatalf("errors: %v", errs)
		}
		ids, _ := b.m.Ids()
		if len(ids) != 2 { // the account of the bench and one more
			t.Fatalf("%d accounts", len(ids))
		}
	}
}

// Limits: 5 requests per hour and IP, 3 mails per day and mailbox, two
// places kept per IP.
func TestAltaLimits(t *testing.T) {
	cfg, _ := obert("b01", "b02", "b03", "b04")
	b := nouBanc(t, cfg)
	b.correus()
	for i := range 5 {
		if _, err := b.s.AltaDemana(fmt.Sprintf("ip%d@example.org", i), avisV, "ca", true, "", ip); err != nil {
			t.Fatal(err)
		}
	}
	var e identitat.ErrEspera
	if _, err := b.s.AltaDemana("ip6@example.org", avisV, "ca", true, "", ip); !errors.As(err, &e) || e.Fins != b.r.t+3600 {
		t.Fatalf("sixth request of an IP: %v", err)
	}
	if _, err := b.s.AltaDemana("ip6@example.org", avisV, "ca", true, "", "192.0.2.99"); err != nil {
		t.Fatalf("another IP: %v", err)
	}
	b.r.t += 3600
	if _, err := b.s.AltaDemana("ip7@example.org", avisV, "ca", true, "", ip); err != nil {
		t.Fatalf("an hour later: %v", err)
	}
	// Three mails a day per mailbox, tags folded. The fourth request gets
	// the same answer and no mail, and its code is not good.
	b.correus()
	var tk string
	for i := range 4 {
		var err error
		tk, err = b.s.AltaDemana(fmt.Sprintf("molts+%d@example.org", i), avisV, "ca", true, "", fmt.Sprintf("198.51.100.%d", i))
		if err != nil || tk == "" {
			t.Fatalf("request %d: %v", i+1, err)
		}
	}
	if ms := b.correus(); len(ms) != 3 {
		t.Fatalf("%d mails for four requests of one mailbox", len(ms))
	}
	if _, err := b.s.AltaCodi(tk, "123456", pw2, ip); !errors.Is(err, identitat.ErrAltaCodi) {
		t.Fatalf("code of a request with no mail: %v", err)
	}
	b.r.t += 24 * 3600
	b.s.AltaDemana("molts@example.org", avisV, "ca", true, "", "198.51.100.9")
	if ms := b.correus(); len(ms) != 1 {
		t.Fatalf("a day later: %d mails", len(ms))
	}
	// Two places kept per IP: the third waits for the first to end.
	b.r.t += 24 * 3600
	var tks, codis []string
	for i := range 3 {
		a := fmt.Sprintf("res%d@example.org", i)
		x, err := b.s.AltaDemana(a, avisV, "ca", true, "", "203.0.113.7")
		if err != nil {
			t.Fatal(err)
		}
		tks, codis = append(tks, x), append(codis, codiDe(t, b, a))
	}
	for i := range 2 {
		if _, err := b.s.AltaCodi(tks[i], codis[i], pw2, "203.0.113.7"); err != nil {
			t.Fatal(err)
		}
		b.r.t += 10
	}
	if _, err := b.s.AltaCodi(tks[2], codis[2], pw2, "203.0.113.7"); !errors.As(err, &e) || e.Fins != b.r.t-20+30*60 {
		t.Fatalf("third place kept for one IP: %v", err)
	}
	// From another IP the same sign-up goes on: the try was not spent.
	if _, err := b.s.AltaCodi(tks[2], codis[2], pw2, "203.0.113.8"); err != nil {
		t.Fatalf("from another IP: %v", err)
	}
}

// 60 sign-up mails in a clock hour over everyone: sign-ups close by
// themselves until the next hour, and Albert is told how many IPs and
// networks are behind.
func TestAltaTopallDeCorreus(t *testing.T) {
	cfg, _ := obert("b01", "b02")
	cfg.Xarxa = xarxa24
	b := nouBanc(t, cfg)
	b.r.t += 600 // ten minutes into the hour
	b.correus()
	// Someone asks for a code before the cap, and someone else already
	// has a place kept.
	tAbans, _ := b.s.AltaDemana("abans@example.org", avisV, "ca", true, "", "198.51.100.1")
	cAbans := codiDe(t, b, "abans@example.org")
	tRes, _ := b.s.AltaDemana("reserva@example.org", avisV, "ca", true, "", "198.51.101.1")
	uriRes, err := b.s.AltaCodi(tRes, codiDe(t, b, "reserva@example.org"), pw2, "198.51.101.1")
	if err != nil {
		t.Fatal(err)
	}
	b.correus()
	for i := range 58 {
		// 58 addresses in 20 networks, three requests a network at most.
		ipn := fmt.Sprintf("203.0.%d.%d", i%20, i%3+1)
		if _, err := b.s.AltaDemana(fmt.Sprintf("t%d@example.org", i), avisV, "ca", true, "", ipn); err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
	}
	ms := b.correus()
	if len(ms) != 59 || ms[58].Plantilla != "avis_altes" || ms[58].A != "alerta@example.org" {
		t.Fatalf("%d mails, last %+v", len(ms), ms[len(ms)-1])
	}
	if v := ms[58].Vars; v["correus"] != "60" || v["ips"] != "60" || v["xarxes"] != "22" {
		t.Fatalf("alert: %v", v)
	}
	if es := entrades(t, b, "altes_tancades", "ok"); len(es) != 1 || es[0].Vegades != 60 || es[0].IP != "" || es[0].Compte != "" {
		t.Fatalf("log: %+v", es)
	}
	if e, _ := b.s.AltesEstat(); e != identitat.AltesTancades {
		t.Fatalf("state %q", e)
	}
	if _, err := b.s.AltaDemana("t61@example.org", avisV, "ca", true, "", "192.0.2.200"); !errors.Is(err, identitat.ErrAltesTancades) {
		t.Fatalf("request 61: %v", err)
	}
	// The cap stops mails, not the sign-ups that have theirs: the code that
	// went out before is good, and the place kept ends in an account.
	if _, err := b.s.AltaCodi(tAbans, cAbans, pw2, "198.51.100.1"); err != nil {
		t.Fatalf("a code sent before the cap: %v", err)
	}
	if _, _, err := b.s.AltaTOTP(tRes, identitat.CodiTOTP(secretDe(t, uriRes), b.r.t), "198.51.101.1"); err != nil {
		t.Fatalf("a place kept before the cap: %v", err)
	}
	if p := plantilles(b.correus()); p != "avis_places" { // one of two places taken
		t.Fatalf("mails after the birth: %s", p)
	}
	// The mails about security are not stopped by this cap.
	if err := b.s.DemanaRestabliment(adreca, ip); err != nil {
		t.Fatal(err)
	}
	if ms := b.correus(); plantilles(ms) != "restabliment" {
		t.Fatalf("reset mail with sign-ups closed: %s", plantilles(ms))
	}
	// Until the next clock hour, not an hour from now.
	b.r.t += 50*60 - 1
	if e, _ := b.s.AltesEstat(); e != identitat.AltesTancades {
		t.Fatalf("one second before the hour: %q", e)
	}
	b.r.t++
	if e, _ := b.s.AltesEstat(); e != identitat.AltesObertes {
		t.Fatalf("at the next hour: %q", e)
	}
	if _, err := b.s.AltaDemana("t62@example.org", avisV, "ca", true, "", "192.0.2.201"); err != nil {
		t.Fatal(err)
	}
	if ms := b.correus(); plantilles(ms) != "alta_codi" {
		t.Fatalf("after the hour: %s", plantilles(ms))
	}
}

// «Send another»: the token before is dropped with the new request.
func TestAltaUnAltreCodi(t *testing.T) {
	cfg, _ := obert("b01")
	b := nouBanc(t, cfg)
	a := "nova@example.org"
	t1, _ := b.s.AltaDemana(a, avisV, "ca", true, "", ip)
	c1 := codiDe(t, b, a)
	t2, err := b.s.AltaDemana(a, avisV, "ca", true, t1, ip)
	if err != nil || t2 == t1 {
		t.Fatal(err)
	}
	if _, err := b.s.AltaCodi(t1, c1, pw2, ip); !errors.Is(err, identitat.ErrAltaCaducada) {
		t.Fatalf("the code before: %v", err)
	}
	if _, err := b.s.AltaCodi(t2, codiDe(t, b, a), pw2, ip); err != nil {
		t.Fatal(err)
	}
}

func xarxa24(ip string) string { return ip[:strings.LastIndexByte(ip, '.')] }

// The limits «per IP» are per network: other addresses of one network do
// not get five more requests nor two more places kept.
func TestAltaLimitsPerXarxa(t *testing.T) {
	cfg, _ := obert("b01", "b02", "b03", "b04")
	cfg.Xarxa = xarxa24
	b := nouBanc(t, cfg)
	var tks, codis []string
	for i := range 5 {
		a := fmt.Sprintf("x%d@example.org", i)
		tk, err := b.s.AltaDemana(a, avisV, "ca", true, "", fmt.Sprintf("203.0.113.%d", i+1))
		if err != nil {
			t.Fatal(err)
		}
		tks, codis = append(tks, tk), append(codis, codiDe(t, b, a))
	}
	var e identitat.ErrEspera
	if _, err := b.s.AltaDemana("x6@example.org", avisV, "ca", true, "", "203.0.113.200"); !errors.As(err, &e) {
		t.Fatalf("sixth request of a network, from a new address: %v", err)
	}
	if _, err := b.s.AltaDemana("x6@example.org", avisV, "ca", true, "", "203.0.114.1"); err != nil {
		t.Fatalf("another network: %v", err)
	}
	for i := range 2 {
		if _, err := b.s.AltaCodi(tks[i], codis[i], pw2, fmt.Sprintf("203.0.113.%d", i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.s.AltaCodi(tks[2], codis[2], pw2, "203.0.113.77"); !errors.As(err, &e) {
		t.Fatalf("third place kept for a network, from a new address: %v", err)
	}
}

// No public sign-up ever gets a place that is not b01 to b99: with the
// place of the Xen #1 on the list and no account holding it, it is not free.
func TestAltaMaiElXen1(t *testing.T) {
	for p, vol := range map[string]bool{"b01": true, "b99": true, "b00": false, "b1": false, "b001": false, "xen1": false, "a01": false, "b0a": false, "": false, "B01": false} {
		if identitat.PlacaAlta(p) != vol {
			t.Errorf("PlacaAlta(%q) = %v", p, !vol)
		}
	}
	cfg, _ := obert("xen1", "a01", "b00", "b02")
	b := nouBanc(t, cfg)
	neix(t, b, "u1@example.org", "192.0.2.1")
	if c, _ := b.m.Llegeix("u1@example.org"); c.Placa != "b02" {
		t.Fatalf("place given: %q", c.Placa)
	}
	if e, _ := b.s.AltesEstat(); e != identitat.AltesPlenes {
		t.Fatalf("with only the place of the Xen #1 left: %q", e)
	}
	b.correus()
	if _, err := b.s.AltaDemana("u2@example.org", avisV, "ca", true, "", "192.0.2.2"); !errors.Is(err, identitat.ErrPle) {
		t.Fatalf("request with only the place of the Xen #1 left: %v", err)
	}
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("%d mails", len(ms))
	}
}

// trencat fails every entry of the log after the account is stored.
type trencat struct {
	identitat.Comptes
	falla bool
}

func (x *trencat) Afegeix(e identitat.Entrada) error {
	if x.falla {
		return errors.New("registre: disc ple (SINTÈTIC)")
	}
	return x.Comptes.Afegeix(e)
}

func TestBustia(t *testing.T) {
	for in, want := range map[string]string{
		"nom@example.org": "nom@example.org", "nom+a@example.org": "nom@example.org", "nom+a+b@example.org": "nom@example.org",
		"+a@example.org": "+a@example.org", "n.o.m@example.org": "n.o.m@example.org", "sense-arrova": "sense-arrova",
	} {
		if got := identitat.Bustia(in); got != want {
			t.Errorf("Bustia(%q) = %q, want %q", in, got, want)
		}
	}
}

// Once the account is stored the person gets the session and the ten
// codes, even if the entry of the log cannot be written: the codes are
// shown only once, and an error here would lose them for good.
func TestAltaRegistreFalla(t *testing.T) {
	cfg, _ := obert("b01")
	k, err := caixa.Nova(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	r, m, cor := &rellotge{inici}, &trencat{Comptes: memoria.Nou()}, fitxer.Nou(t.TempDir())
	s := identitat.Nou(identitat.Ports{Comptes: m, Correu: cor, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, cfg)
	tk, err := s.AltaDemana("nova@example.org", avisV, "ca", true, "", ip)
	if err != nil {
		t.Fatal(err)
	}
	all, _ := cor.Tots()
	uri, err := s.AltaCodi(tk, all[len(all)-1].Vars["codi"], pw2, ip)
	if err != nil {
		t.Fatal(err)
	}
	m.falla = true
	ses, codis, err := s.AltaTOTP(tk, identitat.CodiTOTP(secretDe(t, uri), r.t), ip)
	if err != nil || len(codis) != 10 || ses == "" {
		t.Fatalf("birth with the log failing: %v, %d codes", err, len(codis))
	}
	m.falla = false
	if v, err := s.Sessio(ses); err != nil || v.Placa != "b01" {
		t.Fatalf("session: %+v %v", v, err)
	}
}
