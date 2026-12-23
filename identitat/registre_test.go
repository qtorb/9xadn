package identitat_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

// S3 of the independent review (issue 167): the security log must not grow
// with anonymous requests, nor be read whole for one account. SYNTHETIC.

func TestDesconegutsAgregats(t *testing.T) {
	b := nouBanc(t, identitat.Config{FreLlindar: 3})
	reg0, _ := b.m.Registre()
	// 500 requests against addresses with no account, of the three kinds.
	for i := range 500 {
		a := fmt.Sprintf("ningu%d@example.org", i)
		if _, err := b.s.Entra(a, pw, ip); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatal(err)
		}
		if err := b.s.DemanaRestabliment(a, ip); err != nil {
			t.Fatal(err)
		}
		if i%2 == 0 {
			if err := b.s.DemanaRecuperacio(a, ip); err != nil {
				t.Fatal(err)
			}
		}
	}
	// None of them is in the log yet: the hour is not over.
	if reg, _ := b.m.Registre(); len(reg) != len(reg0) {
		t.Fatalf("the log grew by %d entries with anonymous requests", len(reg)-len(reg0))
	}
	// The round of the next hour writes one entry per kind, with the count,
	// no address and no IP.
	b.r.t += 3600
	if err := b.s.Avisos(); err != nil {
		t.Fatal(err)
	}
	reg, _ := b.m.Registre()
	nous := reg[len(reg0):]
	got := map[string]int{}
	for _, e := range nous {
		if e.Resultat != "desconegut" || e.Compte != "" || e.IP != "" {
			t.Fatalf("entry: %+v", e)
		}
		got[e.Tipus] = e.Vegades
	}
	if len(nous) != 3 || got["contrasenya"] != 500 || got["restabliment_demanat"] != 500 || got["recuperacio_demanada"] != 250 {
		t.Fatalf("%d entries: %v", len(nous), got)
	}
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatalf("chain: %v", err)
	}
	// Written once: another round adds nothing.
	b.s.Avisos()
	if r2, _ := b.m.Registre(); len(r2) != len(reg) {
		t.Fatalf("the round wrote the counts again: %d → %d", len(reg), len(r2))
	}
	// Without the round, the next anonymous request of a later hour writes
	// the hour before, and starts its own count.
	b.s.DemanaRestabliment("ningu@example.org", ip)
	b.r.t += 3600
	b.s.DemanaRestabliment("ningu@example.org", ip)
	r3, _ := b.m.Registre()
	if len(r3) != len(reg)+1 || r3[len(r3)-1].Vegades != 1 {
		t.Fatalf("the next hour: %d entries, last %+v", len(r3)-len(reg), r3[len(r3)-1])
	}
	// An entry with no count keeps the hash it had before the field existed.
	if err := identitat.VerificaRegistre(reg0); err != nil {
		t.Fatal(err)
	}
}

// comptaRegistre counts the reads of the whole log.
type comptaRegistre struct {
	*comptador
	sencer int
}

func (c *comptaRegistre) Registre() ([]identitat.Entrada, error) {
	c.sencer++
	return c.comptador.Registre()
}

// An account sees its own last 200 entries, and neither that nor the brake
// reads the whole log.
func TestRegistreAcotat(t *testing.T) {
	b := nouBanc(t, identitat.Config{FreLlindar: 3})
	if _, _, err := b.s.Alta("altre@example.org", pw); err != nil {
		t.Fatal(err)
	}
	s := b.sessio()
	// 260 steps of the account, and some of another one in between.
	for i := range 260 {
		if _, err := b.s.Entra(adreca, pw, ip); err != nil {
			t.Fatal(err)
		}
		if i%10 == 0 {
			b.s.DemanaRestabliment("altre@example.org", ip)
		}
	}
	r, err := b.s.Registre(s)
	if err != nil || len(r) != identitat.RegistreMax {
		t.Fatalf("%d entries: %v", len(r), err)
	}
	tot, _ := b.m.Registre()
	var meus []identitat.Entrada
	for _, e := range tot {
		if e.Compte == r[0].Compte {
			meus = append(meus, e)
		}
	}
	// They are the account's own, the last ones, oldest first.
	for i, e := range r {
		if want := meus[len(meus)-identitat.RegistreMax+i]; e.N != want.N {
			t.Fatalf("entry %d is number %d, want %d", i, e.N, want.N)
		}
	}
}

// What a request does never reads the whole log: not the account's own
// view, not the brake of the recoveries, not writing an entry.
func TestCapPeticioLlegeixTotElRegistre(t *testing.T) {
	k, err := caixa.Nova(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	m := &comptaRegistre{comptador: &comptador{Comptes: memoria.Nou()}}
	r := &rellotge{inici}
	s := identitat.Nou(identitat.Ports{Comptes: m, Correu: fitxer.Nou(t.TempDir()), Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, identitat.Config{FreLlindar: 3})
	uri, _, err := s.Alta(adreca, pw)
	if err != nil {
		t.Fatal(err)
	}
	repte, err := s.Entra(adreca, pw, ip)
	if err != nil {
		t.Fatal(err)
	}
	sessio, err := s.SegonFactor(repte, identitat.CodiTOTP(secretDe(t, uri), r.t), ip)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Registre(sessio); err != nil {
		t.Fatal(err)
	}
	if err := s.DemanaRecuperacio(adreca, ip); err != nil {
		t.Fatal(err)
	}
	s.DemanaRecuperacio("ningu@example.org", ip)
	r.t += 3600
	if err := s.Avisos(); err != nil {
		t.Fatal(err)
	}
	if m.sencer != 0 {
		t.Fatalf("the whole log was read %d times", m.sencer)
	}
}

// The brake of the recoveries counts the requests of the last 24 hours, and
// no older one.
func TestFreNomes24Hores(t *testing.T) {
	for _, cas := range []struct {
		hores int64
		fre   bool
	}{{23, true}, {25, false}} {
		b := nouBanc(t, identitat.Config{FreLlindar: 2, Alerta: "alerta@example.org"})
		if _, _, err := b.s.Alta("altre@example.org", pw); err != nil {
			t.Fatal(err)
		}
		if err := b.s.DemanaRecuperacio("altre@example.org", ip); err != nil {
			t.Fatal(err)
		}
		b.r.t += cas.hores * 3600
		if err := b.s.DemanaRecuperacio(adreca, ip); err != nil {
			t.Fatal(err)
		}
		reg, _ := b.m.Registre()
		fre := false
		for _, e := range reg {
			fre = fre || e.Tipus == "fre_global"
		}
		if fre != cas.fre {
			t.Errorf("a second request %d hours after the first: brake %v, want %v", cas.hores, fre, cas.fre)
		}
	}
}

// Whoever knows an address cannot push the real entries of its owner out
// of the 200 the owner is shown (CTO review of PR 181): the anonymous
// requests against an account that change nothing are counted, and written
// as one entry per kind, result and hour.
func TestNoEsPotAmagarUnaEntrada(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	abans, err := b.s.Registre(s)
	if err != nil || len(abans) == 0 {
		t.Fatalf("%d entries: %v", len(abans), err)
	}
	tot0, _ := b.m.Registre()
	// 1,000 of each, from one IP: sign-ins inside a wait, resets over the
	// limit of the hour, and recoveries with one already running.
	b.s.Entra(adreca, "no és la contrasenya", ipA)
	b.s.DemanaRecuperacio(adreca, ipA)
	for range 1000 {
		b.s.Entra(adreca, "no és la contrasenya", ipA)
		b.s.DemanaRestabliment(adreca, ipA)
		b.s.DemanaRecuperacio(adreca, ipA)
	}
	tot, _ := b.m.Registre()
	// What changed something is written: the recovery started and the
	// three resets sent. The wrong password is counted with the rest.
	if n := len(tot) - len(tot0); n != 4 {
		t.Fatalf("3,002 anonymous requests wrote %d entries", n)
	}
	b.r.t += 3600
	if err := b.s.Avisos(); err != nil {
		t.Fatal(err)
	}
	despres, err := b.s.Registre(s)
	if err != nil {
		t.Fatal(err)
	}
	// Every entry from before is still shown.
	for i, e := range abans {
		if despres[i].N != e.N {
			t.Fatalf("entry %d of the account went out of its list", e.N)
		}
	}
	// And the owner sees how many there were, by kind, with no IP.
	got := map[string]int{}
	for _, e := range despres[len(abans):] {
		if e.Vegades > 0 {
			if e.IP != "" {
				t.Fatalf("a counted entry with an IP: %+v", e)
			}
			got[e.Tipus+"/"+e.Resultat] = e.Vegades
		}
	}
	want := map[string]int{"contrasenya/espera": 1000, "restabliment_demanat/limit": 997, "recuperacio_demanada/ja_en_curs": 1000}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("counted entries: %v, want %v", got, want)
		}
	}
	all, _ := b.m.Registre()
	if err := identitat.VerificaRegistre(all); err != nil {
		t.Fatal(err)
	}
}
