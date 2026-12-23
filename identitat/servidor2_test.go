package identitat_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/qtorb/9xadn/identitat"
)

// S13: the lock of the second factor is said only after a right password.
// With a wrong one, the answer is the one of an address with no account.
func TestBloqueigDespresDeLaContrasenya(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	for i := 0; i < 10; i++ {
		if i%4 == 0 {
			b.r.t += 30
		}
		repte, err := b.s.Entra(adreca, pw, ip)
		if err != nil {
			t.Fatalf("password before wrong code %d: %v", i+1, err)
		}
		if _, err := b.s.SegonFactor(repte, "000000", ip); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatal(err)
		}
	}
	var e identitat.ErrEspera
	if _, err := b.s.Entra(adreca, pw, ip); !errors.As(err, &e) || e.Fins != b.r.t+900 {
		t.Fatalf("right password with the account locked: %v", err)
	}
	// From another network, so that the wait of wrong passwords of the
	// pair does not answer first.
	_, errAmb := b.s.Entra(adreca, pw2, "198.51.100.9")
	_, errSense := b.s.Entra("ningu@example.org", pw2, "198.51.100.10")
	if errors.As(errAmb, &e) || !errors.Is(errAmb, identitat.ErrCredencial) || !errors.Is(errSense, identitat.ErrCredencial) {
		t.Fatalf("wrong password with the account locked: %v; with no account: %v", errAmb, errSense)
	}
	b.r.t += 900
	if _, err := b.entra(pw, b.totp()); err != nil {
		t.Fatalf("after the lock: %v", err)
	}
}

// S11: five of the twenty slow hashes are kept for the networks that
// signed in well. Requests from anywhere else cannot take them, and so
// cannot shut the door on the people who use the server.
func TestReservaDEntrades(t *testing.T) {
	const coneguda = "198.51.100.7"
	b, secrets := nouBancLent(t, "a@example.org")
	// A password alone does not make a network known: the whole sign-in does.
	if _, err := b.s.Entra("a@example.org", pw, "198.51.100.8"); err != nil {
		t.Fatal(err)
	}
	repte, err := b.s.Entra("a@example.org", pw, coneguda)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.SegonFactor(repte, identitat.CodiTOTP(secrets["a@example.org"], b.r.t), coneguda); err != nil {
		t.Fatal(err)
	}
	b.h.aturat.Store(true)
	var wg sync.WaitGroup
	entra := func(a, ip string) {
		wg.Add(1)
		go func() { defer wg.Done(); b.s.Entra(a, pw, ip) }()
		select {
		case <-b.h.entra:
		case <-time.After(3 * time.Second):
			t.Fatalf("%s from %s did not reach the hash", a, ip)
		}
	}
	for i := range identitat.LentesAltres {
		entra(fmt.Sprintf("x%d@example.org", i), fmt.Sprintf("203.0.113.%d", i+1))
	}
	for _, altra := range []string{"203.0.113.200", "198.51.100.8", ""} {
		if _, err := b.s.Entra("ningu@example.org", pw, altra); !errors.Is(err, identitat.ErrSaturat) {
			t.Fatalf("a network that is not known (%q), with its part full: %v", altra, err)
		}
	}
	// The known network gets in: with an account and without, the same.
	for i := range identitat.LentesMax - identitat.LentesAltres {
		entra(fmt.Sprintf("k%d@example.org", i), coneguda)
	}
	if int(b.h.dins.Load()) != identitat.LentesMax {
		t.Fatalf("%d hashes running", b.h.dins.Load())
	}
	if _, err := b.s.Entra("ningu@example.org", pw, coneguda); !errors.Is(err, identitat.ErrSaturat) {
		t.Fatalf("the known network, with everything full: %v", err)
	}
	close(b.h.deixa)
	wg.Wait()
	b.h.aturat.Store(false)
	// The mark has an end: thirty days later the network is not known.
	b.r.t += 30*86400 - 1
	if !b.s.Coneguda(coneguda) {
		t.Fatal("forgotten before thirty days")
	}
	b.r.t++
	if b.s.Coneguda(coneguda) {
		t.Fatal("still known after thirty days")
	}
}

// Reset mails: three an hour up to six a day, and from there one every two
// hours. The owner is never a whole day without one.
func TestRestablimentsRitme(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	demana := func(vol int, quan string) {
		t.Helper()
		if err := b.s.DemanaRestabliment(adreca, ip); err != nil {
			t.Fatal(err)
		}
		if n := len(b.correus()); n != vol {
			t.Fatalf("%s: %d mails, want %d", quan, n, vol)
		}
	}
	t0 := b.r.t
	for range 3 {
		demana(1, "first hour")
	}
	demana(0, "fourth in an hour")
	b.r.t = t0 + 3600
	for range 3 {
		demana(1, "second hour")
	}
	demana(0, "seventh, at once")
	b.r.t = t0 + 2*3600 // an hour after the sixth: the hour is free, the day is not
	demana(0, "seventh, an hour after the sixth")
	b.r.t = t0 + 3*3600 - 1
	demana(0, "seventh, a second early")
	b.r.t++
	demana(1, "seventh, two hours after the sixth")
	demana(0, "eighth, at once")
	b.r.t += 2 * 3600
	demana(1, "eighth, two hours later")
	// A day after the first ones, they no longer count.
	b.r.t = t0 + 86400 + 3600
	for range 3 {
		demana(1, "the day after")
	}
}

// S19: three accounts a day from one network, counting the places it keeps.
func TestAltaTresPerXarxa(t *testing.T) {
	cfg, _ := obert("b01", "b02", "b03", "b04", "b05", "b06")
	cfg.Xarxa = xarxa24
	b := nouBanc(t, cfg)
	t0 := b.r.t
	for i := range 2 {
		neix(t, b, fmt.Sprintf("u%d@example.org", i), fmt.Sprintf("203.0.113.%d", i+1))
		b.r.t += 1800
	}
	// Two born and one place kept: the fourth waits before its second step.
	t3, err := b.s.AltaDemana("u3@example.org", avisV, "ca", true, "", "203.0.113.3")
	if err != nil {
		t.Fatal(err)
	}
	c3 := codiDe(t, b, "u3@example.org")
	uri3, err := b.s.AltaCodi(t3, c3, pw2, "203.0.113.3")
	if err != nil {
		t.Fatalf("third of the network: %v", err)
	}
	t4, _ := b.s.AltaDemana("u4@example.org", avisV, "ca", true, "", "203.0.113.4")
	c4 := codiDe(t, b, "u4@example.org")
	var e identitat.ErrEspera
	if _, err := b.s.AltaCodi(t4, c4, pw2, "203.0.113.4"); !errors.As(err, &e) || e.Fins != t0+86400 {
		t.Fatalf("fourth of the network: %v, want a wait until %d", err, t0+86400)
	}
	if _, _, err := b.s.AltaTOTP(t3, identitat.CodiTOTP(secretDe(t, uri3), b.r.t), "203.0.113.3"); err != nil {
		t.Fatal(err)
	}
	// The code was good and is not spent: but the network has its three.
	if _, err := b.s.AltaCodi(t4, c4, pw2, "203.0.113.4"); !errors.As(err, &e) {
		t.Fatalf("fourth, with three born: %v", err)
	}
	// Another network is not stopped by it.
	neix(t, b, "v@example.org", "203.0.114.1")
	// A day after the first birth the network has a place again.
	b.r.t = t0 + 86400
	neix(t, b, "u5@example.org", "203.0.113.5")
	if cs, _ := b.m.Ids(); len(cs) != 6 { // the one of the bench and five born
		t.Fatalf("%d accounts", len(cs))
	}
}

// S19: the operator gets a mail when half the places are taken, and when
// all of them are.
func TestAltaAvisPlaces(t *testing.T) {
	cfg, _ := obert("xen1", "b01", "b02", "b03", "b04")
	b := nouBanc(t, cfg)
	b.correus()
	vol := map[int]string{2: "2 de 4", 4: "4 de 4"}
	for i := 1; i <= 4; i++ {
		neix(t, b, fmt.Sprintf("u%d@example.org", i), fmt.Sprintf("203.0.%d.1", i))
		var avisos []identitat.Missatge
		for _, m := range b.correus() {
			if m.Plantilla == "avis_places" {
				avisos = append(avisos, m)
			}
		}
		if vol[i] == "" && len(avisos) != 0 {
			t.Fatalf("place %d: %d warnings", i, len(avisos))
		}
		if vol[i] != "" && (len(avisos) != 1 || avisos[0].A != "alerta@example.org" || avisos[0].Vars["ocupades"]+" de "+avisos[0].Vars["places"] != vol[i]) {
			t.Fatalf("place %d: %+v", i, avisos)
		}
	}
}

// S22: an older version of the program stores an account without its
// place. The place is still taken, the person still has it, and the next
// sign-up gets another.
func TestPlacaSobreviuAUnaVersioAntiga(t *testing.T) {
	cfg, _ := obert("xen1", "b01", "b02")
	b := nouBanc(t, cfg)
	anna, _ := neix(t, b, "anna@example.org", "192.0.2.10")
	c, err := b.m.Llegeix("anna@example.org")
	if err != nil || c.Placa != "b01" {
		t.Fatalf("Anna: %q %v", c.Placa, err)
	}
	// What the older version does: it reads the account into a type without
	// the field and stores it back.
	c.Placa = ""
	if err := b.m.Desa(c); err != nil {
		t.Fatal(err)
	}
	if v, err := b.s.Sessio(anna); err != nil || v.Placa != "b01" {
		t.Fatalf("Anna after the older version: %+v %v", v, err)
	}
	bernat, _ := neix(t, b, "bernat@example.org", "198.51.100.10")
	if v, err := b.s.Sessio(bernat); err != nil || v.Placa != "b02" {
		t.Fatalf("Bernat: %+v %v", v, err)
	}
	if v, err := b.s.Sessio(anna); err != nil || v.Placa != "b01" {
		t.Fatalf("Anna at the end: %+v %v", v, err)
	}
	// And with both taken there is no third, whatever the accounts say.
	if _, err := b.s.AltaDemana("carla@example.org", avisV, "ca", true, "", "203.0.113.10"); !errors.Is(err, identitat.ErrPle) {
		t.Fatalf("third: %v", err)
	}
}
