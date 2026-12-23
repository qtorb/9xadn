package identitat_test

import (
	"errors"
	"testing"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

// The emergency order of the breach procedure (doc 33). SYNTHETIC accounts.

// ensopega fails the first save of an account and the first log entry, as
// a server writing at the same time from another process would make them.
type ensopega struct {
	*memoria.Comptes
	desa, afegeix int
}

func (e *ensopega) Desa(c identitat.Compte) error {
	if e.desa > 0 {
		e.desa--
		return identitat.ErrConflicte
	}
	return e.Comptes.Desa(c)
}

func (e *ensopega) Afegeix(x identitat.Entrada) error {
	if e.afegeix > 0 {
		e.afegeix--
		return identitat.ErrRegistre
	}
	return e.Comptes.Afegeix(x)
}

func TestTancaSessions(t *testing.T) {
	k, err := caixa.Nova(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	m := &ensopega{Comptes: memoria.Nou()}
	r := &rellotge{inici}
	s := identitat.Nou(identitat.Ports{Comptes: m, Correu: fitxer.Nou(t.TempDir()), Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, identitat.Config{})
	// Three accounts: one with two sessions, one with a sign-in half done,
	// one with nothing open.
	secrets := map[string][]byte{}
	for _, a := range []string{"a@example.org", "b@example.org", "c@example.org"} {
		uri, _, err := s.Alta(a, pw)
		if err != nil {
			t.Fatal(err)
		}
		secrets[a] = secretDe(t, uri)
	}
	var sessions []string
	for range 2 {
		repte, err := s.Entra("a@example.org", pw, ip)
		if err != nil {
			t.Fatal(err)
		}
		ses, err := s.SegonFactor(repte, identitat.CodiTOTP(secrets["a@example.org"], r.t), ip)
		if err != nil {
			t.Fatal(err)
		}
		sessions = append(sessions, ses)
		r.t += 30
	}
	repte, err := s.Entra("b@example.org", pw, ip)
	if err != nil {
		t.Fatal(err)
	}
	abans, _ := m.Registre()
	m.desa, m.afegeix = 1, 1 // the server writes in between, once each
	comptes, n, err := s.TancaSessions()
	if err != nil || comptes != 1 || n != 2 {
		t.Fatalf("%d accounts, %d sessions: %v", comptes, n, err)
	}
	for _, ses := range sessions {
		if _, err := s.Sessio(ses); !errors.Is(err, identitat.ErrSessio) {
			t.Fatalf("a session still works: %v", err)
		}
	}
	if _, err := s.SegonFactor(repte, identitat.CodiTOTP(secrets["b@example.org"], r.t), ip); err == nil {
		t.Fatal("a sign-in half done went on")
	}
	reg, _ := m.Registre()
	nous := reg[len(abans):]
	// One entry for the account that had sessions, and one for the order.
	if len(nous) != 2 || nous[0].Tipus != "sessions_tancades" || nous[0].Compte == "" || nous[0].Resultat != "ordre" ||
		nous[1].Tipus != "sessions_tancades" || nous[1].Compte != "" || nous[1].Resultat != "1 comptes, 2 sessions" {
		t.Fatalf("log: %+v", nous)
	}
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatal(err)
	}
	// Signing in again works, and a second order finds nothing to close.
	if _, err := s.Entra("a@example.org", pw, ip); err != nil {
		t.Fatal(err)
	}
	if comptes, n, err := s.TancaSessions(); err != nil || comptes != 0 || n != 0 {
		t.Fatalf("second order: %d %d %v", comptes, n, err)
	}
	// A store that keeps failing stops the order with its error.
	repte, _ = s.Entra("c@example.org", pw, ip)
	if _, err := s.SegonFactor(repte, identitat.CodiTOTP(secrets["c@example.org"], r.t), ip); err != nil {
		t.Fatal(err)
	}
	m.desa = 100
	if _, _, err := s.TancaSessions(); !errors.Is(err, identitat.ErrConflicte) {
		t.Fatalf("a store that never saves: %v", err)
	}
}
