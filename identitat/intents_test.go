package identitat_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// S4 of the independent review (issue 167) and BUILDER214: wrong passwords
// are counted by address and IP, the same with an account or without.
// SYNTHETIC accounts; the IPs are documentation addresses.

const (
	ipA = "198.51.100.66" // whoever knows the address
	ipB = "203.0.113.5"   // its owner
)

func esEspera(err error) (int64, bool) {
	var e identitat.ErrEspera
	if errors.As(err, &e) {
		return e.Fins, true
	}
	return 0, false
}

// bloqueja sends wrong passwords from ip until the pair is locked, waiting
// what each answer asks.
func (b *banc) bloqueja(a, ip string) {
	b.t.Helper()
	for range 40 {
		_, err := b.s.Entra(a, "no és la contrasenya", ip)
		if f, ok := esEspera(err); ok {
			if f-b.r.t >= 10*60 {
				return
			}
			b.r.t = f
		} else if !errors.Is(err, identitat.ErrCredencial) {
			b.t.Fatal(err)
		}
	}
	b.t.Fatal("never locked")
}

func avisos(ms []identitat.Missatge) (n int) {
	for _, m := range ms {
		if m.Plantilla == "avis_bloqueig" {
			n++
		}
	}
	return n
}

// The lock is of the address and the IP it was tried from: the owner, from
// another network, signs in at once.
func TestBloqueigPerIP(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	b.bloqueja(adreca, ipA)
	if _, err := b.s.Entra(adreca, pw, ipA); err == nil {
		t.Fatal("the locked IP signed in")
	} else if _, ok := esEspera(err); !ok {
		t.Fatalf("the locked IP: %v", err)
	}
	repte, err := b.s.Entra(adreca, pw, ipB)
	if err != nil {
		t.Fatalf("the owner, from another IP, was kept out: %v", err)
	}
	if _, err := b.s.SegonFactor(repte, b.totp(), ipB); err != nil {
		t.Fatal(err)
	}
	if n := avisos(b.correus()); n != 1 {
		t.Fatalf("%d lock mails", n)
	}
	// The lock ends by itself after 15 minutes.
	b.r.t += 15 * 60
	if _, err := b.s.Entra(adreca, pw, ipA); err != nil {
		t.Fatalf("15 minutes later: %v", err)
	}
	// The owner's password is never «locked» for a reset either.
	b.bloqueja(adreca, ipA)
	if err := b.s.DemanaRestabliment(adreca, ipB); err != nil {
		t.Fatal(err)
	}
}

// The scenario of the review: one IP, 12 tries a minute for 24 hours. The
// owner, from another IP, was refused 1,412 times of 1,416 and got 75 lock
// mails; now never, and one mail.
func TestUnaIPNoDeixaForaElTitular(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	inici := b.r.t
	refusat, provat := 0, 0
	for b.r.t < inici+24*3600 {
		for range 12 {
			b.s.Entra(adreca, "no és la contrasenya", ipA)
			b.r.t += 5
		}
		provat++
		if _, err := b.s.Entra(adreca, pw, ipB); err != nil {
			refusat++
		}
	}
	if refusat != 0 {
		t.Fatalf("the owner was refused %d times of %d", refusat, provat)
	}
	if n := avisos(b.correus()); n != 1 {
		t.Fatalf("%d lock mails in 24 hours", n)
	}
	// The day after, one more at most.
	for range 300 {
		b.s.Entra(adreca, "no és la contrasenya", ipA)
		b.r.t += 5
	}
	if n := avisos(b.correus()); n != 1 {
		t.Fatalf("%d lock mails the day after", n)
	}
	reg, _ := b.m.Registre()
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatal(err)
	}
}

// An address with an account and one without answer the same to the same
// tries: the same error at each step, with the same wait.
func TestAmbCompteOSenseResponIgual(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	type pas struct {
		espera bool
		fins   int64
	}
	prova := func(a string) (ps []pas) {
		for i := range 60 {
			_, err := b.s.Entra(a, "no és la contrasenya", ipA)
			f, esp := esEspera(err)
			if !esp && !errors.Is(err, identitat.ErrCredencial) {
				t.Fatalf("%s, step %d: %v", a, i, err)
			}
			ps = append(ps, pas{esp, f})
		}
		return ps
	}
	passos := func(a string) (tot []pas) {
		// Bursts of tries with the clock moved between them: some inside a
		// wait, some after it, and enough to lock.
		for _, salt := range []int64{0, 1, 1, 2, 5, 9, 20, 61, 61, 61, 61, 61, 61, 3, 900} {
			b.r.t += salt
			tot = append(tot, prova(a)[:4]...)
		}
		return tot
	}
	t0 := b.r.t
	amb := passos(adreca)
	b.r.t = t0
	sense := passos("ningu@example.org")
	bloqueigs := 0
	for i := range amb {
		if amb[i] != sense[i] {
			t.Fatalf("step %d: with an account %+v, without %+v", i, amb[i], sense[i])
		}
		if amb[i].espera && amb[i].fins-t0 >= 15*60 {
			bloqueigs++
		}
	}
	if bloqueigs == 0 {
		t.Fatal("the tries never got to a lock: the test compares too little")
	}
}

// A right password forgets the wrong ones of that IP, and no other's.
func TestEncertNetejaElSeuParell(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	id, _ := identitat.NormalitzaCorreu(adreca)
	for range 3 {
		b.s.Entra(adreca, "no és la contrasenya", ipA)
		b.s.Entra(adreca, "no és la contrasenya", ipB)
		b.r.t += 61
	}
	if _, err := b.s.Entra(adreca, pw, ipB); err != nil {
		t.Fatal(err)
	}
	if par, _ := b.s.Fallades(id, ipB); par != 0 {
		t.Fatalf("the IP that signed in keeps %d wrong passwords", par)
	}
	if par, adr := b.s.Fallades(id, ipA); par != 3 || adr != 6 {
		t.Fatalf("the other IP: %d, the address: %d", par, adr)
	}
}

// Many IPs together are bounded too: the thousandth wrong password of an
// address in an hour locks it for everyone for 15 minutes, with an account
// or without.
func TestTopallPerAdreca(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	for _, a := range []string{adreca, "ningu@example.org"} {
		for i := range identitat.FalladesCompteMax {
			_, err := b.s.Entra(a, "no és la contrasenya", fmt.Sprintf("198.%d.%d.%d", 51+i/40000, i/200%200, i%200+1))
			if !errors.Is(err, identitat.ErrCredencial) {
				t.Fatalf("%s, try %d from a new IP: %v", a, i+1, err)
			}
		}
		_, err := b.s.Entra(a, pw, "203.0.113.99")
		if f, ok := esEspera(err); !ok || f != b.r.t+15*60 {
			t.Fatalf("%s after 1,000 wrong passwords from 1,000 IPs: %v", a, err)
		}
	}
	if n := avisos(b.correus()); n != 1 {
		t.Fatalf("%d lock mails", n)
	}
	b.r.t += 15 * 60
	if _, err := b.s.Entra(adreca, pw, "203.0.113.99"); err != nil {
		t.Fatalf("15 minutes later: %v", err)
	}
}

// The table is bounded: tries against many addresses do not grow it, and
// they do not stop a new address from being counted.
func TestTaulaDIntentsAcotada(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.s.IntentsMax(50)
	for i := range 400 {
		b.s.Entra(fmt.Sprintf("ningu%d@example.org", i), "no és la contrasenya", ipA)
		if n := b.s.Intents(); n > 50 {
			t.Fatalf("the table grew to %d entries", n)
		}
		b.r.t++
	}
	if par, adr := b.s.Fallades("ningu399@example.org", ipA); par != 1 || adr != 1 {
		t.Fatalf("the last address is not counted: %d %d", par, adr)
	}
	if par, _ := b.s.Fallades("ningu0@example.org", ipA); par != 0 {
		t.Fatal("the oldest address is still in the table")
	}
	// An hour later nothing of it counts, and the next try clears it out.
	b.r.t += 3601
	b.s.Entra("ningu@example.org", "no és la contrasenya", ipA)
	if n := b.s.Intents(); n != 2 {
		t.Fatalf("%d entries an hour later", n)
	}
}
