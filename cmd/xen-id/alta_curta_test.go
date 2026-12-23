//go:build !js

package main

import (
	"database/sql"
	"encoding/base32"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/sqlite"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

// The accounts without an authenticator app (docs/builder/53) over HTTP.
// SYNTHETIC addresses.

// altaHTTP signs up an address with the password pw and gives its session.
func altaHTTP(t *testing.T, b *banc, a string) *http.Cookie {
	t.Helper()
	g := galetaDe(b.fes("POST", "/api/alta", fmt.Sprintf(demana, a), nil), galetaAlta)
	if g == nil {
		t.Fatal("the sign-up did not start")
	}
	r := b.fes("POST", "/api/alta/codi", `{"codi":"`+darrerCorreu(t, b, a).Vars["codi"]+`","contrasenya":"`+pw+`"}`, amb(g))
	if r.codi != 200 || galetaDe(r, galeta) == nil {
		t.Fatalf("birth: %d %v", r.codi, r.cos)
	}
	return galetaDe(r, galeta)
}

func esperat(t *testing.T, que string, r resposta, codi int, err string) {
	t.Helper()
	if e, _ := r.cos["error"].(string); r.codi != codi || e != err {
		t.Fatalf("%s: %d %v, want %d %q", que, r.codi, r.cos, codi, err)
	}
}

// The contract with the screens, from the sign-in to turning the app on and
// off again.
func TestAltaCurtaHTTP(t *testing.T) {
	const a = "nova@example.org"
	b, lg, sw := bancAlta(t, "b01")
	os.WriteFile(sw, []byte(altesObertes), 0o644)
	ses := altaHTTP(t, b, a)
	entrada := func(contrasenya string) resposta {
		return b.fes("POST", "/api/entrada", `{"correu":"`+a+`","contrasenya":"`+contrasenya+`"}`, nil)
	}
	segon := func(r resposta, codi string) resposta {
		return b.fes("POST", "/api/entrada/segon", fmt.Sprintf(`{"repte":%q,"codi":%q}`, r.cos["repte"], codi), nil)
	}
	codi := func() string { return darrerCorreu(t, b, a).Vars["codi"] }
	altre := func(c string) string {
		if c == "123456" {
			return "654321"
		}
		return "123456"
	}

	r := entrada(pw)
	if r.codi != 200 || r.cos["segon"] != "correu" || len(r.cos) != 2 || len(r.galetes) != 0 {
		t.Fatalf("sign-in: %d %v", r.codi, r.cos)
	}
	c := codi()
	esperat(t, "wrong code", segon(r, altre(c)), 401, "credencials")
	ok := segon(r, c)
	if esperat(t, "right code", ok, 200, ""); galetaDe(ok, galeta) == nil {
		t.Fatal("no session")
	}
	esperat(t, "the code twice", segon(r, c), 400, "enllac")
	r = entrada(pw)
	c = codi()
	for range 5 {
		esperat(t, "wrong code", segon(r, altre(c)), 401, "credencials")
	}
	esperat(t, "the right one after five", segon(r, c), 400, "enllac")

	// What only makes sense with an app.
	esperat(t, "recovery codes", b.fes("POST", "/api/codis", `{"contrasenya":"`+pw+`","codi":""}`, amb(ses)), 409, "estat")
	esperat(t, "turning off an app that is not there", b.fes("POST", "/api/totp/treu", `{"contrasenya":"`+pw+`","codi":""}`, amb(ses)), 409, "estat")
	for _, cami := range []string{"/api/codi", "/api/totp/treu"} {
		esperat(t, cami+" with no session", b.fes("POST", cami, `{}`, nil), 401, "sessio")
		esperat(t, cami+" from another origin", b.fes("POST", cami, `{}`, func(q *http.Request) { q.AddCookie(ses); q.Header.Set("Origin", "https://altre.example.org") }), 403, "origen")
	}

	// A new password with the link alone; it opens no session.
	b.r.t += 60
	if r := b.fes("POST", "/api/recuperacio", `{"correu":"`+a+`"}`, nil); r.codi != 202 {
		t.Fatalf("recovery: %d %v", r.codi, r.cos)
	}
	m := darrerCorreu(t, b, a)
	if m.Plantilla != "restabliment_correu" {
		t.Fatalf("mail: %+v", m)
	}
	r = b.fes("POST", "/api/restabliment/fi", `{"testimoni":"`+m.Vars["testimoni"]+`","codi":"","nova":"`+pw+` nova"}`, nil)
	if r.codi != 200 || len(r.galetes) != 0 {
		t.Fatalf("new password: %d %v %v", r.codi, r.cos, r.galetes)
	}
	esperat(t, "the session of before", b.fes("GET", "/api/estat", "", amb(ses)), 401, "sessio")
	esperat(t, "the old password", entrada(pw), 401, "credencials")
	b.r.t += 60
	r = entrada(pw + " nova")
	ses = galetaDe(segon(r, codi()), galeta)
	r = b.fes("POST", "/api/contrasenya", `{"actual":"`+pw+` nova","codi":"","nova":"`+pw+`"}`, amb(ses))
	esperat(t, "a new password from Compte", r, 200, "")
	r = entrada(pw)
	ses = galetaDe(segon(r, codi()), galeta)

	// The app on, with the ten codes.
	esperat(t, "a code for the app", b.fes("POST", "/api/codi", `{}`, amb(ses)), 200, "")
	c = codi()
	esperat(t, "a wrong one", b.fes("POST", "/api/totp", `{"contrasenya":"`+pw+`","codi":"`+altre(c)+`"}`, amb(ses)), 401, "credencials")
	r = b.fes("POST", "/api/totp", `{"contrasenya":"`+pw+`","codi":"`+c+`"}`, amb(ses))
	uri, _ := r.cos["uri"].(string)
	if r.codi != 200 || uri == "" {
		t.Fatalf("app: %d %v", r.codi, r.cos)
	}
	clau := uri[strings.Index(uri, "secret=")+7:]
	clau = clau[:strings.IndexByte(clau, '&')]
	sec := desB32(t, clau)
	r = b.fes("POST", "/api/totp/confirma", `{"codi":"`+codiTOTP(sec, b.r.t)+`"}`, amb(ses))
	codis, _ := r.cos["codis"].([]any)
	if r.codi != 200 || len(codis) != 10 || galetaDe(r, galeta) == nil || galetaDe(r, galeta).MaxAge >= 0 {
		t.Fatalf("app on: %d %v", r.codi, r.cos)
	}
	b.r.t += 30
	all, _ := b.correu.Tots()
	r = entrada(pw)
	if r.codi != 200 || r.cos["segon"] != "totp" {
		t.Fatalf("sign-in with the app: %d %v", r.codi, r.cos)
	}
	if ara, _ := b.correu.Tots(); len(ara) != len(all) {
		t.Fatal("an account with the app got a mail at the sign-in")
	}
	ses = galetaDe(segon(r, codiTOTP(sec, b.r.t)), galeta)
	if r := b.fes("GET", "/api/estat", "", amb(ses)); r.cos["Segon"] != "totp" || r.cos["CodisRestants"] != 10.0 {
		t.Fatalf("state: %v", r.cos)
	}
	esperat(t, "a code by mail with the app on", b.fes("POST", "/api/codi", `{}`, amb(ses)), 409, "estat")
	// A change of app gives a list with nothing in it, not null.
	b.r.t += 30
	r = b.fes("POST", "/api/totp", `{"contrasenya":"`+pw+`","codi":"`+codiTOTP(sec, b.r.t)+`"}`, amb(ses))
	uri = r.cos["uri"].(string)
	uri = uri[strings.Index(uri, "secret=")+7:]
	sec = desB32(t, uri[:strings.IndexByte(uri, '&')])
	r = b.fes("POST", "/api/totp/confirma", `{"codi":"`+codiTOTP(sec, b.r.t)+`"}`, amb(ses))
	if l, ok := r.cos["codis"].([]any); r.codi != 200 || !ok || len(l) != 0 {
		t.Fatalf("change of app: %d %v", r.codi, r.cos)
	}
	b.r.t += 30
	ses = galetaDe(segon(entrada(pw), codiTOTP(sec, b.r.t)), galeta)
	r = b.fes("POST", "/api/totp/treu", `{"contrasenya":"`+pw+`","codi":"`+codis[0].(string)+`"}`, amb(ses))
	if r.codi != 200 || galetaDe(r, galeta).MaxAge >= 0 {
		t.Fatalf("app off: %d %v", r.codi, r.cos)
	}
	if r = entrada(pw); r.codi != 200 || r.cos["segon"] != "correu" {
		t.Fatalf("sign-in with the app off: %d %v", r.codi, r.cos)
	}
	// No code of any mail is in the log of the server.
	all, _ = b.correu.Tots()
	for _, m := range all {
		for _, x := range []string{m.Vars["codi"], m.Vars["testimoni"]} {
			if x != "" && strings.Contains(lg.String(), x) {
				t.Fatalf("the log has a code of %s", m.Plantilla)
			}
		}
	}
}

// Over the limit of codes the answer says how long to wait, and a mail that
// does not go out is never a 200: the screen says «we sent you a code».
func TestEntradaSenseCodi(t *testing.T) {
	const a = "nova@example.org"
	b, _, sw := bancAlta(t, "b01")
	os.WriteFile(sw, []byte(altesObertes), 0o644)
	altaHTTP(t, b, a)
	cos := `{"correu":"` + a + `","contrasenya":"` + pw + `"}`
	for range 5 {
		esperat(t, "sign-in", b.fes("POST", "/api/entrada", cos, nil), 200, "")
	}
	r := b.fes("POST", "/api/entrada", cos, nil)
	esperat(t, "sixth code in an hour", r, 429, "espera")
	if r.cos["segons"] != 3600.0 || r.capc.Get("Retry-After") != "3600" {
		t.Fatalf("wait: %v", r.cos)
	}
	b.r.t += 3600
	b.correu.Err = errors.New("synthetic: no queue")
	r = b.fes("POST", "/api/entrada", cos, nil)
	if r.codi != 500 || r.cos["repte"] != nil {
		t.Fatalf("a mail that cannot be queued: %d %v", r.codi, r.cos)
	}
}

func desB32(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A database made by beta-rc1 (testdata/rc1.sql): its accounts keep their
// password, TOTP, recovery codes, place and open session, with nobody doing
// anything, and none gets a code by mail.
func TestBaseDeRC1(t *testing.T) {
	const ( // SYNTHETIC: they only open testdata/rc1.sql
		secAdmin = "PMW5P45NZWVZA3ITLUPLC75CANITJSTH"
		recAdmin = "RX46-AT5R-H7IG-EOWB"
		secB01   = "D7H7IXWRQR3MCVJXRO7VOLHR4H73X5YT"
		sesB01   = "sUaJinPZN_qkOUZ6vo0Y-m0wCOrZxxSwv0xuV6AAWCg"
	)
	bolcat, err := os.ReadFile("testdata/rc1.sql")
	if err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "comptes.db")
	db, err := sql.Open("sqlite", f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(bolcat)); err != nil {
		t.Fatal(err)
	}
	db.Close()
	os.Chmod(f, 0o600)
	store, err := sqlite.Obre(f)
	if err != nil {
		t.Fatal(err)
	}
	k, _ := caixa.Nova(make([]byte, 32))
	r, m := &rellotgeProva{1798761600 + 60}, fitxer.Nou(t.TempDir())
	s := identitat.Nou(identitat.Ports{Comptes: store, Correu: m, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()},
		config(identitat.Config{Places: []string{"b01", "b02"}, Altes: func() bool { return true }}))
	a := &api{s: s, origen: origenProva, ara: func() time.Time { return time.Unix(r.t, 0) }, ips: map[string]*comptador{}, log: log.New(io.Discard, "", 0), proxy: true}
	b := &banc{t: t, srv: httptest.NewServer(a.Handler()), r: r, correu: m, a: a}
	t.Cleanup(b.srv.Close)

	if r := b.fes("GET", "/api/estat", "", amb(&http.Cookie{Name: galeta, Value: sesB01})); r.codi != 200 || r.cos["Segon"] != "totp" || r.cos["Placa"] != "b01" {
		t.Fatalf("the session of before: %d %v", r.codi, r.cos)
	}
	entra := func(correu, codi string) resposta {
		e := b.fes("POST", "/api/entrada", `{"correu":"`+correu+`","contrasenya":"`+pw+`"}`, nil)
		if e.codi != 200 || e.cos["segon"] != "totp" {
			t.Fatalf("%s: %d %v", correu, e.codi, e.cos)
		}
		e = b.fes("POST", "/api/entrada/segon", fmt.Sprintf(`{"repte":%q,"codi":%q}`, e.cos["repte"], codi), nil)
		esperat(t, correu, e, 200, "")
		return e
	}
	for _, c := range []struct{ correu, secret, placa string }{{"admin@example.org", secAdmin, "x1"}, {adreca, secB01, "b01"}} {
		sec := desB32(t, c.secret)
		b.r.t += 30
		ses := galetaDe(entra(c.correu, codiTOTP(sec, b.r.t)), galeta)
		if v := b.fes("GET", "/api/estat", "", amb(ses)); v.cos["Placa"] != c.placa || v.cos["Segon"] != "totp" || v.cos["CodisRestants"] != 10.0 {
			t.Fatalf("%s: %v", c.correu, v.cos)
		}
		esperat(t, c.correu+": a code by mail", b.fes("POST", "/api/codi", `{}`, amb(ses)), 409, "estat")
		if c.placa == "x1" {
			b.r.t += 30
			esperat(t, "the administrator turning the app off", b.fes("POST", "/api/totp/treu", `{"contrasenya":"`+pw+`","codi":"`+codiTOTP(sec, b.r.t)+`"}`, amb(ses)), 409, "estat")
			entra(c.correu, recAdmin)
		}
	}
	all, _ := m.Tots()
	for _, x := range all {
		if strings.HasPrefix(x.Plantilla, "codi_") {
			t.Fatalf("a code by mail to an account with a TOTP: %s", x.Plantilla)
		}
	}
	// And a new one is born next to them, in the next place.
	if v := b.fes("GET", "/api/estat", "", amb(altaHTTP(t, b, "nova@example.org"))); v.cos["Placa"] != "b02" || v.cos["Segon"] != "correu" {
		t.Fatalf("a new account: %v", v.cos)
	}
	reg, err := store.Registre()
	if err != nil {
		t.Fatal(err)
	}
	if err := identitat.VerificaRegistre(reg); err != nil {
		t.Fatal(err)
	}
}
