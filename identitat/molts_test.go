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

// B2 (doc 33), BUILDER212: with many accounts, a request of the app does not
// read them all. All accounts are SYNTHETIC (example.org).

// comptador counts what the service asks of the store.
type comptador struct {
	*memoria.Comptes
	ids, llegeix, perTestimoni int
}

func (c *comptador) Ids() ([]string, error) { c.ids++; return c.Comptes.Ids() }
func (c *comptador) Llegeix(id string) (identitat.Compte, error) {
	c.llegeix++
	return c.Comptes.Llegeix(id)
}
func (c *comptador) PerTestimoni(h []byte) (identitat.Compte, error) {
	c.perTestimoni++
	return c.Comptes.PerTestimoni(h)
}

func Test200Comptes(t *testing.T) {
	k, err := caixa.Nova(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	m := &comptador{Comptes: memoria.Nou()}
	r := &rellotge{inici}
	s := identitat.Nou(identitat.Ports{Comptes: m, Correu: fitxer.Nou(t.TempDir()), Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, identitat.Config{})
	type compte struct {
		adreca string
		secret []byte
		sessio string
	}
	var cs []compte
	for i := range 200 {
		a := fmt.Sprintf("p%03d@example.org", i)
		uri, _, err := s.Alta(a, pw)
		if err != nil {
			t.Fatal(err)
		}
		cs = append(cs, compte{adreca: a, secret: secretDe(t, uri)})
	}
	// Three of them sign in.
	for _, i := range []int{0, 77, 199} {
		repte, err := s.Entra(cs[i].adreca, pw, ip)
		if err != nil {
			t.Fatal(err)
		}
		if cs[i].sessio, err = s.SegonFactor(repte, identitat.CodiTOTP(cs[i].secret, r.t), ip); err != nil {
			t.Fatal(err)
		}
	}
	// Each session is of its own account, and finding it reads no list of
	// accounts and no account by its address.
	*m = comptador{Comptes: m.Comptes}
	for _, i := range []int{0, 77, 199} {
		v, err := s.Sessio(cs[i].sessio)
		if err != nil || v.Correu != cs[i].adreca {
			t.Fatalf("session of %s: %+v %v", cs[i].adreca, v, err)
		}
	}
	// (Two looks at the index per session: one to know which account to
	// lock, and one more once it is locked.)
	if m.ids != 0 || m.llegeix != 0 || m.perTestimoni != 6 {
		t.Fatalf("three sessions asked the store: Ids %d, Llegeix %d, PerTestimoni %d", m.ids, m.llegeix, m.perTestimoni)
	}
	// A sign-up reads one account, not the 200.
	*m = comptador{Comptes: m.Comptes}
	if _, _, err := s.Alta("nou@example.org", pw); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Alta(cs[5].adreca, pw); !errors.Is(err, identitat.ErrJaHiHa) {
		t.Fatalf("an address that has an account: %v", err)
	}
	if m.ids != 0 || m.llegeix != 2 {
		t.Fatalf("two sign-ups asked the store: Ids %d, Llegeix %d", m.ids, m.llegeix)
	}
}

// The index says which account holds a token, not what the token is for.
func TestTestimoniDUnaAltraMena(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	sessio := b.sessio()
	b.correus()
	if err := b.s.DemanaRestabliment(adreca, ip); err != nil {
		t.Fatal(err)
	}
	enllac := b.correus()[0].Vars["testimoni"]
	// A session token is not a reset link, nor a challenge.
	if err := b.s.Restableix(sessio, b.totp(), pw2, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("a session as a reset link: %v", err)
	}
	if _, err := b.s.SegonFactor(sessio, b.totp(), ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("a session as a challenge: %v", err)
	}
	// A reset link is not a session, nor a link of a recovery.
	if _, err := b.s.Sessio(enllac); !errors.Is(err, identitat.ErrSessio) {
		t.Fatalf("a reset link as a session: %v", err)
	}
	if err := b.s.AturaRecuperacio(enllac, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("a reset link as a stop link: %v", err)
	}
	// Both still work as what they are.
	if _, err := b.s.Sessio(sessio); err != nil {
		t.Fatalf("the session: %v", err)
	}
	if err := b.s.Restableix(enllac, b.totp(), pw2, ip); err != nil {
		t.Fatalf("the reset link: %v", err)
	}
}
