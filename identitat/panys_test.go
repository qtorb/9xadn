package identitat_test

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

// B2 (doc 33), BUILDER213 and S1 of the independent review: one lock per
// account. All accounts are SYNTHETIC (example.org).

// hashLent is a slow hash the test holds: each Deriva says it has started
// and then waits for the test to let it go.
type hashLent struct {
	*argon2id.Hash
	dins   atomic.Int32
	total  atomic.Int32
	entra  chan struct{} // one value per Deriva that starts
	deixa  chan struct{} // closed, or fed, to let them go
	aturat atomic.Bool   // only then Deriva waits
}

func (h *hashLent) Deriva(secret, sal []byte) []byte {
	h.total.Add(1)
	if h.aturat.Load() {
		h.dins.Add(1)
		h.entra <- struct{}{}
		<-h.deixa
		h.dins.Add(-1)
	}
	return h.Hash.Deriva(secret, sal)
}

type bancLent struct {
	s *identitat.Servei
	h *hashLent
	m *memoria.Comptes
	r *rellotge
}

func nouBancLent(t *testing.T, adreces ...string) (*bancLent, map[string][]byte) {
	t.Helper()
	k, err := caixa.Nova(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	b := &bancLent{h: &hashLent{Hash: argon2id.Lleuger(), entra: make(chan struct{}, 1000), deixa: make(chan struct{})}, m: memoria.Nou(), r: &rellotge{inici}}
	b.s = identitat.Nou(identitat.Ports{Comptes: b.m, Correu: fitxer.Nou(t.TempDir()), Caixa: k, Rellotge: b.r, Atzar: atzar{}, Hash: b.h, Comunes: contrasenyes.Nova()}, identitat.Config{})
	secrets := map[string][]byte{}
	for _, a := range adreces {
		uri, _, err := b.s.Alta(a, pw)
		if err != nil {
			t.Fatal(err)
		}
		secrets[a] = secretDe(t, uri)
	}
	return b, secrets
}

func (b *bancLent) sessio(t *testing.T, a string, secret []byte) string {
	t.Helper()
	repte, err := b.s.Entra(a, pw, ip)
	if err != nil {
		t.Fatal(err)
	}
	s, err := b.s.SegonFactor(repte, identitat.CodiTOTP(secret, b.r.t), ip)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// abans fails the test if f has not returned within d.
func abans(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { f(); close(done) }()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s: still waiting after %v", what, d)
	}
}

// Twenty wrong passwords at once on one account are twenty tries, one after
// the other: one is checked and counted, and the other nineteen meet the
// wait that it starts. None is lost, none fails for a stale version, and the
// slow hash runs once, not twenty times side by side.
func TestVintIntentsAlhora(t *testing.T) {
	b, _ := nouBancLent(t, "a@example.org")
	abans := b.h.total.Load()
	var wg sync.WaitGroup
	var credencial, espera, altres atomic.Int32
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := b.s.Entra("a@example.org", "una contrasenya que no és", ip)
			var e identitat.ErrEspera
			switch {
			case errors.As(err, &e):
				espera.Add(1)
			case errors.Is(err, identitat.ErrCredencial) && !errors.Is(err, identitat.ErrConflicte):
				credencial.Add(1)
			default:
				altres.Add(1)
			}
		}()
	}
	wg.Wait()
	if credencial.Load() != 1 || espera.Load() != 19 || altres.Load() != 0 {
		t.Fatalf("20 tries at once: %d wrong password, %d wait, %d other", credencial.Load(), espera.Load(), altres.Load())
	}
	if n := b.h.total.Load() - abans; n != 1 {
		t.Fatalf("the slow hash ran %d times, want 1", n)
	}
	c, err := b.m.Llegeix("a@example.org")
	if err != nil || len(c.Fallades) != 1 {
		t.Fatalf("failures counted: %d %v", len(c.Fallades), err)
	}
	reg, _ := b.m.Registre()
	n := map[string]int{}
	for _, e := range reg {
		if e.Tipus == "contrasenya" {
			n[e.Resultat]++
		}
	}
	if n["contrasenya"] != 1 || n["espera"] != 19 {
		t.Fatalf("log: %v", n)
	}
	// The chain of the log holds with twenty writers.
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatalf("log chain: %v", err)
	}
}

// While the password of one account is being checked, however long it
// takes, the app of another account answers at once.
func TestUnCompteNoAturaUnAltre(t *testing.T) {
	b, secrets := nouBancLent(t, "a@example.org", "b@example.org")
	sa := b.sessio(t, "a@example.org", secrets["a@example.org"])
	sb := b.sessio(t, "b@example.org", secrets["b@example.org"])
	b.r.t += 30
	b.h.aturat.Store(true)
	// Four sign-ins held in the slow hash: one on a, three on unknown addresses.
	var wg sync.WaitGroup
	for _, a := range []string{"a@example.org", "x1@example.org", "x2@example.org", "x3@example.org"} {
		wg.Add(1)
		go func() { defer wg.Done(); b.s.Entra(a, "una contrasenya que no és", ip) }()
	}
	for range 4 {
		<-b.h.entra
	}
	abans(t, 2*time.Second, "the session of b", func() {
		start := time.Now()
		for range 50 {
			if v, err := b.s.Sessio(sb); err != nil || v.Correu != "b@example.org" {
				t.Errorf("session of b: %+v %v", v, err)
			}
		}
		if d := time.Since(start) / 50; d > 100*time.Millisecond {
			t.Errorf("a session of b took %v with four sign-ins held", d)
		}
	})
	// Other steps of b do not wait either.
	abans(t, 2*time.Second, "a reset asked for b", func() {
		if err := b.s.DemanaRestabliment("b@example.org", ip); err != nil {
			t.Error(err)
		}
	})
	// The account being checked does wait: its tries go one after the other.
	got := make(chan error, 1)
	go func() { _, err := b.s.Sessio(sa); got <- err }()
	select {
	case err := <-got:
		t.Fatalf("the session of a did not wait for its own sign-in: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(b.h.deixa)
	wg.Wait()
	if err := <-got; err != nil {
		t.Fatalf("the session of a, after: %v", err)
	}
}

// The queue of slow hashes has an end: over it, a sign-in is refused at
// once, the same for an address with an account and for one without.
func TestCuaDEntradesLimitada(t *testing.T) {
	b, _ := nouBancLent(t, "a@example.org")
	b.h.aturat.Store(true)
	var wg sync.WaitGroup
	for i := range identitat.LentesMax {
		wg.Add(1)
		go func() { defer wg.Done(); b.s.Entra(fmt.Sprintf("x%d@example.org", i), pw, ip) }()
	}
	for range identitat.LentesMax {
		<-b.h.entra
	}
	for _, a := range []string{"a@example.org", "ningu@example.org", "no és una adreça"} {
		abans(t, 2*time.Second, a, func() {
			if _, err := b.s.Entra(a, pw, ip); !errors.Is(err, identitat.ErrSaturat) || errors.Is(err, identitat.ErrCredencial) {
				t.Errorf("%s with the queue full: %v", a, err)
			}
		})
	}
	// A refused sign-in is not a wrong password: nothing is counted.
	if c, _ := b.m.Llegeix("a@example.org"); len(c.Fallades) != 0 {
		t.Errorf("failures counted with the queue full: %d", len(c.Fallades))
	}
	// More refusals than the queue is long: a refusal gives its place back.
	for range identitat.LentesMax + 5 {
		if _, err := b.s.Entra("ningu@example.org", pw, ip); !errors.Is(err, identitat.ErrSaturat) {
			t.Fatalf("with the queue full: %v", err)
		}
	}
	close(b.h.deixa)
	wg.Wait()
	b.h.aturat.Store(false)
	if _, err := b.s.Entra("a@example.org", pw, ip); err != nil {
		t.Fatalf("after the queue emptied: %v", err)
	}
}

// Many accounts write to the one security log at once: every step is there
// and the chain holds.
func TestRegistreAmbMoltsComptes(t *testing.T) {
	b, _ := nouBancLent(t)
	const comptes, voltes = 16, 25
	var wg sync.WaitGroup
	for i := range comptes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range voltes {
				b.s.DemanaRestabliment(fmt.Sprintf("x%d@example.org", i), ip)
			}
		}()
	}
	wg.Wait()
	reg, err := b.m.Registre()
	if err != nil || len(reg) != comptes*voltes {
		t.Fatalf("%d entries, want %d: %v", len(reg), comptes*voltes, err)
	}
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatalf("log chain: %v", err)
	}
}

// S5: with a session and the password, a wrong second factor is counted
// where a right password does not clear it. The tenth locks the account.
func TestSegonFactorAmbSessio(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	b.correus()
	for i := range 9 {
		if _, err := b.s.RegeneraCodis(s, pw, "000000", ip); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatalf("wrong code %d: %v", i+1, err)
		}
		// A right password in between, as an attacker with it would send.
		if _, err := b.s.Entra(adreca, pw, ip); err != nil {
			t.Fatalf("password after %d wrong codes: %v", i+1, err)
		}
		b.r.t++
	}
	if _, err := b.s.NouTOTP(s, pw, "000000", ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("tenth wrong code: %v", err)
	}
	if p := plantilles(b.correus()); p != "avis_segon_factor" {
		t.Fatalf("mails: %q", p)
	}
	var e identitat.ErrEspera
	if _, err := b.s.RegeneraCodis(s, pw, b.totp(), ip); !errors.As(err, &e) {
		t.Fatalf("the right code while locked: %v", err)
	}
}
