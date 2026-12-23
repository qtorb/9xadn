package identitat_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// The last corrections of B2 (CTO review of PR 183). SYNTHETIC accounts.

func entrades(t *testing.T, b *banc, tipus, resultat string) (es []identitat.Entrada) {
	t.Helper()
	reg, err := b.m.Registre()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range reg {
		if e.Tipus == tipus && e.Resultat == resultat {
			es = append(es, e)
		}
	}
	return es
}

// No request without a session or a right password writes an entry of its
// own: wrong passwords and locks are one entry per hour, with the count.
// The only one that goes alone is the lock that sends the mail of the day.
func TestContrasenyesErroniesAgregades(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	reg0, _ := b.m.Registre()
	for i := range 50 {
		if _, err := b.s.Entra(adreca, "no és la contrasenya", fmt.Sprintf("198.51.100.%d", i+1)); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatalf("try %d: %v", i+1, err)
		}
	}
	if reg, _ := b.m.Registre(); len(reg) != len(reg0) {
		t.Fatalf("50 wrong passwords wrote %d entries", len(reg)-len(reg0))
	}
	// The first lock of the day sends the mail, and is written alone with
	// the IP it came from.
	b.bloqueja(adreca, ipA)
	sols := entrades(t, b, "contrasenya", "bloqueig")
	if len(sols) != 1 || sols[0].IP != ipA || sols[0].Vegades != 0 {
		t.Fatalf("the lock with the mail: %+v", sols)
	}
	if n := avisos(b.correus()); n != 1 {
		t.Fatalf("%d lock mails", n)
	}
	// A second lock the same day sends no mail and writes no entry of its own.
	abans, _ := b.m.Registre()
	b.bloqueja(adreca, "198.51.100.200")
	if reg, _ := b.m.Registre(); len(entrades(t, b, "contrasenya", "bloqueig")) != 1 || avisos(b.correus()) != 0 {
		t.Fatalf("a second lock: %d new entries", len(reg)-len(abans))
	}
	// When the hour ends: one entry per result, with how many, and no IP.
	b.r.t += 2 * 3600
	if err := b.s.Avisos(); err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, res := range []string{"contrasenya", "espera", "bloqueig"} {
		for _, e := range entrades(t, b, "contrasenya", res) {
			if e.Vegades == 0 {
				continue // the one with the mail
			}
			if e.IP != "" {
				t.Fatalf("an aggregated entry keeps an IP: %+v", e)
			}
			total += e.Vegades
		}
	}
	if total < 50+9+9+1 {
		t.Fatalf("the aggregated entries count %d requests", total)
	}
	reg, _ := b.m.Registre()
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatal(err)
	}
	if n := len(reg) - len(reg0); n > 12 {
		t.Fatalf("some 90 requests wrote %d entries", n)
	}
}

// The pair is the address and the network Config.Xarxa gives: ten wrong
// passwords from ten addresses of one network lock that network, and no other.
func TestParellPerXarxa(t *testing.T) {
	xarxa := func(ip string) string { return strings.SplitN(ip, "|", 2)[0] }
	b := nouBanc(t, identitat.Config{Xarxa: xarxa})
	for i := 0; ; i++ {
		if i == 40 {
			t.Fatal("never locked")
		}
		_, err := b.s.Entra(adreca, "no és la contrasenya", fmt.Sprintf("xarxa-a|%d", i))
		if f, ok := esEspera(err); ok {
			if f-b.r.t >= 10*60 {
				break
			}
			b.r.t = f
		} else if !errors.Is(err, identitat.ErrCredencial) {
			t.Fatal(err)
		}
	}
	// The wait already came from the network: a new address of it waits too.
	if _, err := b.s.Entra(adreca, pw, "xarxa-a|999"); err == nil {
		t.Fatal("a new address of the locked network got in")
	} else if _, ok := esEspera(err); !ok {
		t.Fatal(err)
	}
	if _, err := b.s.Entra(adreca, pw, "xarxa-b|1"); err != nil {
		t.Fatalf("the owner, from another network: %v", err)
	}
	// The log keeps the IP as it came, not the network.
	sols := entrades(t, b, "contrasenya", "bloqueig")
	if len(sols) != 1 || !strings.HasPrefix(sols[0].IP, "xarxa-a|") {
		t.Fatalf("the lock entry: %+v", sols)
	}
	// A right password forgets the wrong ones of its network, whichever
	// address of it they came from: the next mistake waits as a first one.
	for i := range 3 {
		_, err := b.s.Entra(adreca, "no és la contrasenya", fmt.Sprintf("xarxa-c|%d", i))
		if !errors.Is(err, identitat.ErrCredencial) {
			t.Fatalf("xarxa-c, try %d: %v", i, err)
		}
		b.r.t += 60
	}
	if _, err := b.s.Entra(adreca, pw, "xarxa-c|50"); err != nil {
		t.Fatal(err)
	}
	b.s.Entra(adreca, "no és la contrasenya", "xarxa-c|51")
	_, err := b.s.Entra(adreca, pw, "xarxa-c|52")
	if f, ok := esEspera(err); !ok || f != b.r.t+1 {
		t.Fatalf("after a right password, one mistake asks to wait %d s (%v)", f-b.r.t, err)
	}

	b = nouBanc(t, identitat.Config{})
	for i := range 30 {
		if _, err := b.s.Entra(adreca, "no és la contrasenya", fmt.Sprintf("xarxa-a|%d", i)); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatalf("try %d from its own address: %v", i, err)
		}
	}
	if _, err := b.s.Entra(adreca, pw, "xarxa-a|999"); err != nil {
		t.Fatalf("no Xarxa: %v", err)
	}
}

// Locking an address for everyone takes a thousand wrong passwords in an
// hour: 999 do not.
func TestTopallMil(t *testing.T) {
	if identitat.FalladesCompteMax != 1000 {
		t.Fatalf("limit of the address: %d", identitat.FalladesCompteMax)
	}
	b := nouBanc(t, identitat.Config{})
	for i := range 999 {
		if _, err := b.s.Entra(adreca, "no és la contrasenya", fmt.Sprintf("198.%d.%d.%d", 18+i/40000, i/200%200, i%200+1)); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatalf("try %d: %v", i+1, err)
		}
	}
	if _, err := b.s.Entra(adreca, pw, ipB); err != nil {
		t.Fatalf("the owner after 999 wrong passwords from 999 networks: %v", err)
	}
}
