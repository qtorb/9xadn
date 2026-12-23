package identitat_test

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

// Synthetic account of the tests: an example.org address and made-up passwords.
const (
	adreca = "Provador@Example.org"
	id     = "provador@example.org"
	pw     = "cavall bateria grapa correcte"
	pw2    = "una altra frase ben llarga"
	ip     = "192.0.2.1"
	inici  = int64(1798761600) // 2027-01-01 00:00 UTC
	dia    = int64(86400)
)

type rellotge struct{ t int64 }

func (r *rellotge) Ara() int64 { return r.t }

type atzar struct{}

func (atzar) Llegeix(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

type banc struct {
	t      *testing.T
	s      *identitat.Servei
	r      *rellotge
	m      *memoria.Comptes
	correu *fitxer.Correu
	secret []byte
	codis  []string
	vist   int
}

func nouBanc(t *testing.T, cfg identitat.Config) *banc {
	t.Helper()
	k, err := caixa.Nova(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	b := &banc{t: t, r: &rellotge{inici}, m: memoria.Nou(), correu: fitxer.Nou(t.TempDir())}
	b.s = identitat.Nou(identitat.Ports{Comptes: b.m, Correu: b.correu, Caixa: k, Rellotge: b.r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, cfg)
	uri, codis, err := b.s.Alta(adreca, pw)
	if err != nil {
		t.Fatal(err)
	}
	b.secret, b.codis = secretDe(t, uri), codis
	return b
}

func secretDe(t *testing.T, uri string) []byte {
	t.Helper()
	i := strings.Index(uri, "secret=")
	s := uri[i+7:]
	s = s[:strings.IndexByte(s, '&')]
	b, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (b *banc) totp() string { return identitat.CodiTOTP(b.secret, b.r.t) }

// correus returns the mails sent since the last call.
func (b *banc) correus() []identitat.Missatge {
	b.t.Helper()
	all, err := b.correu.Tots()
	if err != nil {
		b.t.Fatal(err)
	}
	nous := all[b.vist:]
	b.vist = len(all)
	return nous
}

func plantilles(ms []identitat.Missatge) string {
	var p []string
	for _, m := range ms {
		p = append(p, m.Plantilla)
	}
	return strings.Join(p, ",")
}

func (b *banc) entra(contrasenya, codi string) (string, error) {
	repte, err := b.s.Entra(adreca, contrasenya, ip)
	if err != nil {
		return "", err
	}
	return b.s.SegonFactor(repte, codi, ip)
}

func (b *banc) sessio() string {
	b.t.Helper()
	s, err := b.entra(pw, b.totp())
	if err != nil {
		b.t.Fatal(err)
	}
	b.r.t += 30 // next TOTP step
	return s
}

func TestAlta(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	if len(b.codis) != 10 || len(b.secret) != 20 {
		t.Fatalf("%d codis, secret de %d bytes", len(b.codis), len(b.secret))
	}
	for _, c := range b.codis {
		if len(c) != 19 || strings.Count(c, "-") != 3 {
			t.Fatalf("codi %q", c)
		}
	}
	// The same address, however it is written, has one account.
	for _, a := range []string{adreca, id, " " + strings.ToUpper(adreca)} {
		if _, _, err := b.s.Alta(a, pw); !errors.Is(err, identitat.ErrJaHiHa) && !errors.Is(err, identitat.ErrCorreu) {
			t.Errorf("%q: %v", a, err)
		}
	}
	if _, _, err := b.s.Alta(id, pw); !errors.Is(err, identitat.ErrJaHiHa) {
		t.Errorf("la mateixa adreça: %v", err)
	}
	b2 := nouBanc(t, identitat.Config{})
	for _, c := range []struct{ desc, pw string }{
		{"curta", "onze lletre"},
		{"comuna", "Password1234"},
		{"massa llarga", strings.Repeat("x", 129)},
	} {
		var e identitat.ErrContrasenya
		if _, _, err := b2.s.Alta("altre@example.org", c.pw); !errors.As(err, &e) {
			t.Errorf("%s: %v", c.desc, err)
		}
	}
	if _, _, err := b2.s.Alta("sense-arrova", pw2); !errors.Is(err, identitat.ErrCorreu) {
		t.Errorf("adreça: %v", err)
	}
	if _, _, err := b2.s.Alta("altre@example.org", pw2); err != nil {
		t.Errorf("segon compte: %v", err)
	}
}

func TestEntrada(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	if _, err := b.s.Entra("ningu@example.org", pw, ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("desconegut: %v", err)
	}
	if _, err := b.s.Entra(adreca, pw2, ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("errònia: %v", err)
	}
	b.r.t += 2
	codi := b.totp()
	s, err := b.entra(pw, codi)
	if err != nil {
		t.Fatal(err)
	}
	v, err := b.s.Sessio(s)
	if err != nil || v.Correu != id || v.CodisRestants != 10 || !v.Diferida {
		t.Fatalf("%+v %v", v, err)
	}
	if _, err := b.entra(pw, codi); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("mateix codi dues vegades: %v", err)
	}
	b.correus()
	if _, err := b.entra(pw, strings.ToLower(b.codis[0])); err != nil {
		t.Fatalf("codi de recuperació: %v", err)
	}
	if p := plantilles(b.correus()); p != "avis_codi" {
		t.Fatalf("correus: %s", p)
	}
	if _, err := b.entra(pw, b.codis[0]); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("codi gastat: %v", err)
	}
	if v, _ := b.s.Sessio(s); v.CodisRestants != 9 {
		t.Fatalf("codis restants %d", v.CodisRestants)
	}
	// Five wrong codes send back to the password.
	repte, err := b.s.Entra(adreca, pw, ip)
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if _, err := b.s.SegonFactor(repte, "000000", ip); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatal(err)
		}
	}
	if _, err := b.s.SegonFactor(repte, b.totp(), ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("sisè intent: %v", err)
	}
	// The step token lasts 5 minutes.
	b.r.t += 60
	repte, _ = b.s.Entra(adreca, pw, ip)
	b.r.t += 300
	if _, err := b.s.SegonFactor(repte, b.totp(), ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("repte caducat: %v", err)
	}
	if _, err := b.s.SegonFactor("no-es-un-testimoni", "123456", ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatal(err)
	}
	if err := b.s.Surt(s, ip); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.Sessio(s); !errors.Is(err, identitat.ErrSessio) {
		t.Fatalf("després de sortir: %v", err)
	}
}

// TestEspera checks the growing wait 1, 2, 4… 60 s and the 15-minute lock
// after 10 wrong passwords in an hour, with its mail; never a permanent lock.
func TestEspera(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	esperes := []int64{1, 2, 4, 8, 16, 32, 60, 60, 60}
	for i, w := range esperes {
		if _, err := b.s.Entra(adreca, pw2, ip); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatalf("intent %d: %v", i+1, err)
		}
		var e identitat.ErrEspera
		if _, err := b.s.Entra(adreca, pw, ip); !errors.As(err, &e) || e.Fins != b.r.t+w {
			t.Fatalf("després de %d errors: %v, volia esperar %d s", i+1, err, w)
		}
		b.r.t += w
	}
	if _, err := b.s.Entra(adreca, pw2, ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); p != "avis_bloqueig" {
		t.Fatalf("correus: %s", p)
	}
	var e identitat.ErrEspera
	if _, err := b.s.Entra(adreca, pw, ip); !errors.As(err, &e) || e.Fins != b.r.t+900 {
		t.Fatalf("bloqueig: %v", err)
	}
	b.r.t += 900
	if _, err := b.entra(pw, b.totp()); err != nil {
		t.Fatalf("després del bloqueig: %v", err)
	}
	// Old failures leave the window after an hour.
	b.r.t += 30
	b.s.Entra(adreca, pw2, ip)
	b.r.t += 3601
	if _, err := b.entra(pw, b.totp()); err != nil {
		t.Fatalf("una hora després: %v", err)
	}
}

func TestSessioCaduca(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	b.r.t += 14*dia - 60
	if _, err := b.s.Sessio(s); err != nil {
		t.Fatalf("13 dies: %v", err)
	}
	b.r.t += 14 * dia
	if _, err := b.s.Sessio(s); !errors.Is(err, identitat.ErrSessio) {
		t.Fatalf("14 dies sense ús: %v", err)
	}
	s = b.sessio()
	for range 31 {
		b.r.t += dia
		if _, err := b.s.Sessio(s); err != nil {
			if !errors.Is(err, identitat.ErrSessio) {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("la sessió ha durat més de 30 dies")
}

func TestCanvis(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	altra := b.sessio()
	b.correus()
	var e identitat.ErrContrasenya
	if err := b.s.CanviaContrasenya(s, pw, b.totp(), "curta", ip); !errors.As(err, &e) {
		t.Fatal(err)
	}
	if err := b.s.CanviaContrasenya(s, pw2, b.totp(), pw2, ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("contrasenya actual errònia: %v", err)
	}
	b.r.t += 2
	if err := b.s.CanviaContrasenya(s, pw, "000000", pw2, ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("codi erroni: %v", err)
	}
	b.r.t += 30
	if err := b.s.CanviaContrasenya(s, pw, b.totp(), pw2, ip); err != nil {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); p != "avis_contrasenya" {
		t.Fatalf("correus: %s", p)
	}
	for _, x := range []string{s, altra} {
		if _, err := b.s.Sessio(x); !errors.Is(err, identitat.ErrSessio) {
			t.Fatalf("la sessió continua oberta: %v", err)
		}
	}
	b.r.t += 30
	if _, err := b.entra(pw, b.totp()); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("contrasenya vella: %v", err)
	}
	b.r.t += 60
	s, err := b.entra(pw2, b.totp())
	if err != nil {
		t.Fatal(err)
	}
	b.r.t += 30
	codis, err := b.s.RegeneraCodis(s, pw2, b.totp(), ip)
	if err != nil || len(codis) != 10 {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); p != "avis_2fa" {
		t.Fatalf("correus: %s", p)
	}
	b.r.t += 30
	if _, err := b.entra(pw2, b.codis[1]); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("codi vell: %v", err)
	}
	b.r.t += 60
	s, err = b.entra(pw2, codis[1])
	if err != nil {
		t.Fatal(err)
	}
	// A new TOTP replaces the old one only after a code from it.
	b.r.t += 30
	uri, err := b.s.NouTOTP(s, pw2, b.totp(), ip)
	if err != nil {
		t.Fatal(err)
	}
	nou := secretDe(t, uri)
	if _, err := b.s.ConfirmaTOTP(s, identitat.CodiTOTP(b.secret, b.r.t), ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("codi del secret vell: %v", err)
	}
	if _, err := b.s.ConfirmaTOTP(s, identitat.CodiTOTP(nou, b.r.t), ip); err != nil {
		t.Fatal(err)
	}
	b.secret = nou
	b.r.t += 30
	if _, err := b.entra(pw2, b.totp()); err != nil {
		t.Fatalf("TOTP nou: %v", err)
	}
}

func TestRestabliment(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	b.correus()
	if err := b.s.DemanaRestabliment("ningu@example.org", ip); err != nil {
		t.Fatal(err)
	}
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("correu a una adreça sense compte: %v", plantilles(ms))
	}
	for range 4 {
		if err := b.s.DemanaRestabliment(adreca, ip); err != nil {
			t.Fatal(err)
		}
	}
	ms := b.correus()
	if p := plantilles(ms); p != "restabliment,restabliment,restabliment" {
		t.Fatalf("en una hora: %s", p)
	}
	vell, testimoni := ms[0].Vars["testimoni"], ms[2].Vars["testimoni"]
	if err := b.s.Restableix(vell, b.totp(), pw2, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("un enllaç anterior: %v", err)
	}
	// The link alone is not enough.
	for range 4 {
		if err := b.s.Restableix(testimoni, "000000", pw2, ip); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatal(err)
		}
	}
	if err := b.s.Restableix(testimoni, b.totp(), pw2, ip); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Restableix(testimoni, b.totp(), pw2, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("dues vegades: %v", err)
	}
	if p := plantilles(b.correus()); p != "avis_contrasenya" {
		t.Fatalf("correus: %s", p)
	}
	if _, err := b.s.Sessio(s); !errors.Is(err, identitat.ErrSessio) {
		t.Fatal("la sessió continua oberta")
	}
	// After an hour, a new link; it expires in 30 minutes; five wrong codes spend it.
	b.r.t += 3600
	b.s.DemanaRestabliment(adreca, ip)
	testimoni = b.correus()[0].Vars["testimoni"]
	b.r.t += 1800
	if err := b.s.Restableix(testimoni, b.totp(), pw, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("caducat: %v", err)
	}
	b.s.DemanaRestabliment(adreca, ip)
	testimoni = b.correus()[0].Vars["testimoni"]
	for range 5 {
		b.s.Restableix(testimoni, "AAAA-AAAA-AAAA-AAAA", pw, ip)
	}
	if err := b.s.Restableix(testimoni, b.totp(), pw, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("sisè intent: %v", err)
	}
	// A recovery code works as the second factor, and is spent.
	b.s.DemanaRestabliment(adreca, ip)
	testimoni = b.correus()[0].Vars["testimoni"]
	if err := b.s.Restableix(testimoni, b.codis[3], pw, ip); err != nil {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); p != "avis_contrasenya,avis_codi" {
		t.Fatalf("correus: %s", p)
	}
}

// recupera asks for a delayed recovery and runs the rounds day by day until
// the final mail, returning every mail.
func (b *banc) recupera(dies int) []identitat.Missatge {
	b.t.Helper()
	if err := b.s.DemanaRecuperacio(adreca, ip); err != nil {
		b.t.Fatal(err)
	}
	ms := b.correus()
	for range dies * 24 {
		b.r.t += 3600
		if err := b.s.Avisos(); err != nil {
			b.t.Fatal(err)
		}
		ms = append(ms, b.correus()...)
	}
	return ms
}

func TestRecuperacio(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	b.correus()
	ms := b.recupera(7)
	if p := plantilles(ms); p != "recuperacio_avis,recuperacio_avis,recuperacio_avis,recuperacio_avis,recuperacio_avis,recuperacio_final" {
		t.Fatalf("avisos: %s", p)
	}
	for i, d := range []string{"0", "1", "3", "5", "6", "7"} {
		if ms[i].Vars["dia"] != d || ms[i].Vars["atura"] == "" {
			t.Fatalf("avís %d: %v", i, ms[i].Vars["dia"])
		}
	}
	if v, _ := b.s.Sessio(s); v.Recuperacio != inici+30+7*dia {
		t.Fatalf("la sessió no veu la recuperació: %+v", v)
	}
	confirma := ms[5].Vars["confirma"]
	if _, _, err := b.s.ConfirmaRecuperacio(ms[0].Vars["atura"], ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("un enllaç d'aturar no confirma: %v", err)
	}
	allibera, uri, err := b.s.ConfirmaRecuperacio(confirma, ip)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.s.ConfirmaRecuperacio(confirma, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("dues vegades: %v", err)
	}
	nou := secretDe(t, uri)
	if _, err := b.s.CompletaRecuperacio(allibera, pw2, identitat.CodiTOTP(b.secret, b.r.t), ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("codi del TOTP vell: %v", err)
	}
	codis, err := b.s.CompletaRecuperacio(allibera, pw2, identitat.CodiTOTP(nou, b.r.t), ip)
	if err != nil || len(codis) != 10 {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); p != "recuperacio_alliberada" {
		t.Fatalf("correus: %s", p)
	}
	if _, err := b.s.Sessio(s); !errors.Is(err, identitat.ErrSessio) {
		t.Fatal("la sessió vella continua oberta")
	}
	b.secret = nou
	b.r.t += 30
	if _, err := b.entra(pw2, b.totp()); err != nil {
		t.Fatalf("entrada nova: %v", err)
	}
	if _, err := b.entra(pw2, b.codis[0]); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("codi vell: %v", err)
	}
}

// TestRecuperacioNoEsCurta checks that nothing releases a recovery before
// the wait: no confirm link exists until the last day, and none of the
// links sent before it confirms.
func TestRecuperacioNoEsCurta(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	ms := b.recupera(6)
	b.r.t += 23 * 3600
	b.s.Avisos()
	ms = append(ms, b.correus()...)
	for _, m := range ms {
		if m.Vars["confirma"] != "" {
			t.Fatalf("enllaç final abans de 7 dies: dia %s", m.Vars["dia"])
		}
		for _, v := range m.Vars {
			if _, _, err := b.s.ConfirmaRecuperacio(v, ip); err == nil {
				t.Fatal("s'ha confirmat abans de 7 dies")
			}
		}
	}
}

func TestRecuperacioAturada(t *testing.T) {
	// By the «No he estat jo» link of any mail.
	b := nouBanc(t, identitat.Config{})
	b.correus()
	ms := b.recupera(3)
	if err := b.s.AturaRecuperacio(ms[1].Vars["atura"], ip); err != nil {
		t.Fatal(err)
	}
	if p := plantilles(b.correus()); p != "recuperacio_aturada" {
		t.Fatalf("correus: %s", p)
	}
	if err := b.s.AturaRecuperacio(ms[0].Vars["atura"], ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("ja aturada: %v", err)
	}
	for range 5 * 24 {
		b.r.t += 3600
		b.s.Avisos()
	}
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("avisos després d'aturar: %s", plantilles(ms))
	}
	// By signing in.
	b.recupera(2)
	b.sessio()
	if p := plantilles(b.correus()); p != "recuperacio_aturada" {
		t.Fatalf("en entrar: %s", p)
	}
	// From an open session.
	s := b.sessio()
	b.correus()
	b.r.t += 31 * dia // out of the window of 3 requests in 30 days
	if _, err := b.s.Sessio(s); err == nil {
		s = b.sessio()
	} else {
		s = b.sessio()
	}
	b.recupera(1)
	if err := b.s.AturaRecuperacioSessio(s, ip); err != nil {
		t.Fatal(err)
	}
	if err := b.s.AturaRecuperacioSessio(s, ip); !errors.Is(err, identitat.ErrEstat) {
		t.Fatalf("sense recuperació: %v", err)
	}
}

func TestRecuperacioLimits(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	for i := range 3 {
		b.recupera(1)
		b.sessio() // stops it
		b.correus()
		_ = i
	}
	b.s.DemanaRecuperacio(adreca, ip)
	if p := plantilles(b.correus()); p != "recuperacio_limit" {
		t.Fatalf("quarta en 30 dies: %s", p)
	}
	b.r.t += 29 * dia
	b.s.DemanaRecuperacio(adreca, ip)
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("durant el bloqueig: %s", plantilles(ms))
	}
	b.r.t += 2 * dia
	b.s.DemanaRecuperacio(adreca, ip)
	if p := plantilles(b.correus()); p != "recuperacio_avis" {
		t.Fatalf("després del bloqueig: %s", p)
	}
	// Unknown address and a recovery in progress: same answer, nothing sent.
	if err := b.s.DemanaRecuperacio("ningu@example.org", ip); err != nil {
		t.Fatal(err)
	}
	b.s.DemanaRecuperacio(adreca, ip)
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("%s", plantilles(ms))
	}
}

func TestRecuperacioDesactivada(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	b.recupera(1)
	if err := b.s.Diferida(s, false, pw, b.totp(), ip); err != nil {
		t.Fatal(err)
	}
	if v, _ := b.s.Sessio(s); v.Diferida || v.Recuperacio != 0 {
		t.Fatalf("%+v", v)
	}
	b.correus()
	b.s.DemanaRecuperacio(adreca, ip)
	if ms := b.correus(); len(ms) != 0 {
		t.Fatalf("desactivada: %s", plantilles(ms))
	}
}

func TestFreGlobal(t *testing.T) {
	b := nouBanc(t, identitat.Config{FreLlindar: 1, Alerta: "albert@example.org"})
	b.correus()
	ms := b.recupera(14)
	if ms[0].Plantilla != "fre_global" || ms[0].A != "albert@example.org" {
		t.Fatalf("alerta: %s", plantilles(ms))
	}
	last := ms[len(ms)-1]
	if last.Plantilla != "recuperacio_final" || last.Vars["dies"] != "14" {
		t.Fatalf("espera amb fre: %s %v", plantilles(ms), last.Vars["dies"])
	}
	for _, m := range ms[:len(ms)-1] {
		if m.Vars["confirma"] != "" {
			t.Fatal("enllaç final abans de 14 dies")
		}
	}
}

func TestRecuperacioCaduca(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	ms := b.recupera(7)
	confirma := ms[len(ms)-1].Vars["confirma"]
	b.r.t += 7 * dia
	b.s.Avisos()
	if _, _, err := b.s.ConfirmaRecuperacio(confirma, ip); !errors.Is(err, identitat.ErrTestimoni) {
		t.Fatalf("7 dies després de l'espera: %v", err)
	}
	r, _ := b.m.Registre()
	if r[len(r)-1].Tipus != "recuperacio_caducada" {
		t.Fatalf("registre: %s", r[len(r)-1].Tipus)
	}
}

// TestRegistre checks the chain, that a change shows, and that the log
// never holds an address, a password, a code or a token.
func TestRegistre(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	s := b.sessio()
	b.s.Entra(adreca, pw2, ip)
	b.s.DemanaRestabliment(adreca, ip)
	ms := b.recupera(7)
	r, err := b.m.Registre()
	if err != nil {
		t.Fatal(err)
	}
	if err := identitat.VerificaRegistre(r); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(r)
	secrets := []string{id, pw, pw2, b.codis[0], s}
	for _, m := range ms {
		for _, v := range m.Vars {
			if len(v) > 20 {
				secrets = append(secrets, v)
			}
		}
	}
	for _, x := range secrets {
		if strings.Contains(strings.ToLower(string(raw)), strings.ToLower(x)) {
			t.Fatalf("el registre conté un secret o l'adreça")
		}
	}
	propi, err := b.s.Registre(b.sessio())
	if err != nil || len(propi) == 0 {
		t.Fatal(err)
	}
	e := r[3]
	e.Resultat = "ok"
	if e.Resultat == r[3].Resultat {
		e.Resultat = "fallat"
	}
	b.m.Altera(3, e)
	r, _ = b.m.Registre()
	if err := identitat.VerificaRegistre(r); !errors.Is(err, identitat.ErrRegistre) {
		t.Fatalf("canvi no detectat: %v", err)
	}
	if err := identitat.VerificaRegistre(append(r[:2:2], r[3:]...)); !errors.Is(err, identitat.ErrRegistre) {
		t.Fatal("esborrat no detectat")
	}
}

// TestSegonFactorEnBucle: with the password, «password, then five codes» does
// not start the count again. The tenth wrong code in an hour locks the
// account for 15 minutes, with its mail, and the reset link counts too
// (CTO review of PR 106). Only a complete sign-in clears the count.
func TestSegonFactorEnBucle(t *testing.T) {
	b := nouBanc(t, identitat.Config{})
	b.correus()
	fallat := 0
	for range 2 {
		repte, err := b.s.Entra(adreca, pw, ip)
		if err != nil {
			t.Fatalf("contrasenya després de %d codis: %v", fallat, err)
		}
		for range 4 {
			if _, err := b.s.SegonFactor(repte, "000000", ip); !errors.Is(err, identitat.ErrCredencial) {
				t.Fatal(err)
			}
			fallat++
			b.r.t++
		}
	}
	// The link of a reset adds to the same count.
	b.s.DemanaRestabliment(adreca, ip)
	testimoni := b.correus()[0].Vars["testimoni"]
	if err := b.s.Restableix(testimoni, "000000", pw2, ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatal(err)
	}
	repte, err := b.s.Entra(adreca, pw, ip)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.SegonFactor(repte, "000000", ip); !errors.Is(err, identitat.ErrCredencial) {
		t.Fatalf("desè codi: %v", err)
	}
	if p := plantilles(b.correus()); p != "avis_segon_factor" {
		t.Fatalf("correus: %s", p)
	}
	// Locked: not the password, not the challenge, not the reset link, even
	// with the right code.
	var e identitat.ErrEspera
	if _, err := b.s.Entra(adreca, pw, ip); !errors.As(err, &e) || e.Fins != b.r.t+900 {
		t.Fatalf("contrasenya durant el bloqueig: %v", err)
	}
	if _, err := b.s.SegonFactor(repte, b.totp(), ip); err == nil {
		t.Fatal("el repte d'abans del bloqueig obre una sessió")
	}
	if err := b.s.Restableix(testimoni, b.totp(), pw2, ip); err == nil {
		t.Fatal("l'enllaç d'abans del bloqueig canvia la contrasenya")
	}
	// After the lock, a complete sign-in clears the count: nine more wrong
	// codes do not lock again.
	b.r.t += 900
	b.sessio()
	for range 9 {
		repte, err := b.s.Entra(adreca, pw, ip)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := b.s.SegonFactor(repte, "000000", ip); !errors.Is(err, identitat.ErrCredencial) {
			t.Fatal(err)
		}
	}
	if _, err := b.entra(pw, b.totp()); err != nil {
		t.Fatalf("nou codis després d'una entrada completa: %v", err)
	}
	if p := plantilles(b.correus()); p != "" {
		t.Fatalf("correus: %s", p)
	}
}
