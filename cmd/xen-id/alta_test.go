//go:build !js

package main

import (
	"bytes"
	"encoding/base32"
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
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

// Public sign-up over HTTP (B3 of doc 33). SYNTHETIC addresses.

// bancAlta is the bench with places, the switch on a file and the log of
// the server kept, to look for secrets in it.
func bancAlta(t *testing.T, places ...string) (*banc, *bytes.Buffer, string) {
	t.Helper()
	k, _ := caixa.Nova(make([]byte, 32))
	r := &rellotgeProva{1798761600}
	m := fitxer.Nou(t.TempDir())
	sw := filepath.Join(t.TempDir(), "altes")
	cfg := config(identitat.Config{Places: places, Altes: altesFitxer(sw), Alerta: "alerta@example.org"})
	s := identitat.Nou(identitat.Ports{Comptes: memoria.Nou(), Correu: m, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, cfg)
	if _, _, err := s.Alta(adreca, pw); err != nil {
		t.Fatal(err)
	}
	var lg bytes.Buffer
	a := &api{s: s, origen: origenProva, ara: func() time.Time { return time.Unix(r.t, 0) }, ips: map[string]*comptador{}, log: log.New(&lg, "", 0), proxy: true}
	b := &banc{t: t, srv: httptest.NewServer(a.Handler()), r: r, correu: m, a: a}
	t.Cleanup(b.srv.Close)
	return b, &lg, sw
}

func galetaDe(r resposta, nom string) *http.Cookie {
	for _, c := range r.galetes {
		if c.Name == nom {
			return c
		}
	}
	return nil
}

func darrerCorreu(t *testing.T, b *banc, a string) identitat.Missatge {
	t.Helper()
	all, err := b.correu.Tots()
	if err != nil {
		t.Fatal(err)
	}
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].A == a {
			return all[i]
		}
	}
	t.Fatalf("no mail for %s", a)
	return identitat.Missatge{}
}

const demana = `{"correu":"%s","avis":"2026-12-23","l":"ca","major":true}`

func TestAltaHTTP(t *testing.T) {
	b, lg, sw := bancAlta(t, "b01", "b02")
	// Closed by default: the file of the switch is not there.
	if r := b.fes("POST", "/api/alta/estat", `{}`, nil); r.codi != 200 || r.cos["altes"] != "tancades" {
		t.Fatalf("state by default: %d %v", r.codi, r.cos)
	}
	if r := b.fes("POST", "/api/alta", fmt.Sprintf(demana, "nova@example.org"), nil); r.codi != 503 || r.cos["error"] != "altes_tancades" || galetaDe(r, galetaAlta) != nil {
		t.Fatalf("request with sign-ups closed: %d %v", r.codi, r.cos)
	}
	var out, errs strings.Builder
	if c := run([]string{"altes", "obre", "--fitxer", sw}, nil, &out, &errs); c != 0 {
		t.Fatalf("altes obre: %d %s", c, errs.String())
	}
	// With effect at the next request, nothing restarted.
	if r := b.fes("POST", "/api/alta/estat", `{}`, nil); r.cos["altes"] != "obertes" {
		t.Fatalf("state after «obre»: %v", r.cos)
	}
	r := b.fes("POST", "/api/alta", fmt.Sprintf(demana, "nova@example.org"), nil)
	g := galetaDe(r, galetaAlta)
	if r.codi != 200 || g == nil || !g.HttpOnly || !g.Secure || g.SameSite != http.SameSiteStrictMode || g.Path != "/" || g.MaxAge != 45*60 || len(r.cos) != 1 || r.cos["ok"] != true {
		t.Fatalf("request: %d %v %+v", r.codi, r.cos, g)
	}
	codi := darrerCorreu(t, b, "nova@example.org").Vars["codi"]
	// Without the cookie of the browser the code is of no use.
	if r := b.fes("POST", "/api/alta/codi", `{"codi":"`+codi+`","contrasenya":"`+pw+` nova"}`, nil); r.codi != 410 || r.cos["error"] != "alta_caducada" {
		t.Fatalf("code without the cookie: %d %v", r.codi, r.cos)
	}
	// The reason of a refused password comes as a fixed code too, for the
	// app to say it in its language (lliurament 15).
	for contrasenya, tipus := range map[string]string{"curta": "curta", strings.Repeat("llarga ", 20): "llarga", "1qaz2wsx3edc": "comuna"} {
		if r := b.fes("POST", "/api/alta/codi", `{"codi":"`+codi+`","contrasenya":"`+contrasenya+`"}`, amb(g)); r.codi != 400 || r.cos["tipus"] != tipus {
			t.Fatalf("password %q: %d %v, want tipus %s", contrasenya, r.codi, r.cos, tipus)
		}
	}
	if r := b.fes("POST", "/api/alta/codi", `{"codi":"`+codi+`","contrasenya":"curta"}`, amb(g)); r.codi != 400 || r.cos["error"] != "contrasenya" {
		t.Fatalf("weak password: %d %v", r.codi, r.cos)
	}
	mal := "000000"
	if codi == mal {
		mal = "000001"
	}
	if r := b.fes("POST", "/api/alta/codi", `{"codi":"`+mal+`","contrasenya":"`+pw+` nova"}`, amb(g)); r.codi != 401 || r.cos["error"] != "codi" {
		t.Fatalf("wrong code: %d %v", r.codi, r.cos)
	}
	r = b.fes("POST", "/api/alta/codi", `{"codi":"`+codi+`","contrasenya":"`+pw+` nova"}`, amb(g))
	uri, _ := r.cos["totp"].(string)
	if r.codi != 200 || !strings.HasPrefix(uri, "otpauth://totp/") || r.capc.Get("Cache-Control") != "no-store" {
		t.Fatalf("code: %d %v", r.codi, r.cos)
	}
	q := uri[strings.Index(uri, "secret=")+7:]
	clau := q[:strings.IndexByte(q, '&')]
	sec, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clau)
	if r := b.fes("POST", "/api/alta/totp", `{"codi":"12345"}`, amb(g)); r.codi != 401 || r.cos["error"] != "codi" {
		t.Fatalf("wrong TOTP: %d %v", r.codi, r.cos)
	}
	r = b.fes("POST", "/api/alta/totp", `{"codi":"`+codiTOTP(sec, b.r.t)+`"}`, amb(g))
	codis, _ := r.cos["codis"].([]any)
	ses, fora := galetaDe(r, galeta), galetaDe(r, galetaAlta)
	if r.codi != 200 || len(codis) != 10 || ses == nil || fora == nil || fora.MaxAge >= 0 || r.capc.Get("Cache-Control") != "no-store" {
		t.Fatalf("birth: %d %v", r.codi, r.cos)
	}
	// The session of the birth is the account's, with its place.
	if r := b.fes("GET", "/api/estat", "", amb(ses)); r.codi != 200 || r.cos["Placa"] != "b01" || r.cos["Correu"] != "nova@example.org" {
		t.Fatalf("session: %d %v", r.codi, r.cos)
	}
	// An account made by the administrator has no place, and says none.
	b.secret = nil
	// Only the person sees the TOTP and the codes: not the log of the
	// server, not a mail.
	all, _ := b.correu.Tots()
	text := lg.String() + fmt.Sprint(all)
	for _, secret := range append([]string{clau, uri, ses.Value, g.Value}, func() (cs []string) {
		for _, c := range codis {
			cs = append(cs, c.(string))
		}
		return cs
	}()...) {
		if strings.Contains(text, secret) {
			t.Fatalf("a secret of the sign-up is in the log or in a mail: %.6s…", secret)
		}
	}
	if strings.Contains(lg.String(), codi) || strings.Contains(lg.String(), "nova@") {
		t.Fatal("the code or the address is in the log of the server")
	}
	// Closed again: at the next request.
	if c := run([]string{"altes", "tanca", "--fitxer", sw}, nil, &out, &errs); c != 0 {
		t.Fatal(errs.String())
	}
	if r := b.fes("POST", "/api/alta/estat", `{}`, nil); r.cos["altes"] != "tancades" {
		t.Fatalf("state after «tanca»: %v", r.cos)
	}
}

// With an account or without: the same status, the same body and the same
// headers; only the value of the cookie differs.
func TestAltaMateixaResposta(t *testing.T) {
	b, _, sw := bancAlta(t, "b01")
	os.WriteFile(sw, []byte(altesObertes), 0o644)
	forma := func(a, ip string) string {
		r := b.fes("POST", "/api/alta", fmt.Sprintf(demana, a), func(q *http.Request) { q.Header.Set("X-Forwarded-For", ip) })
		g := galetaDe(r, galetaAlta)
		if g == nil {
			t.Fatalf("%s: no cookie (%d %v)", a, r.codi, r.cos)
		}
		r.capc.Del("Date")
		r.capc.Del("Set-Cookie")
		return fmt.Sprint(r.codi, r.cos, r.capc, len(g.Value), g.MaxAge, g.Path)
	}
	nou, vell, etiqueta := forma("nova@example.org", "192.0.2.10"), forma(adreca, "192.0.2.11"), forma("provador+x@example.org", "192.0.2.12")
	if nou != vell || nou != etiqueta {
		t.Fatalf("answers differ:\n%s\n%s\n%s", nou, vell, etiqueta)
	}
	if m := darrerCorreu(t, b, "provador@example.org"); m.Plantilla != "alta_ja_hi_ha" {
		t.Fatalf("mail to the address with an account: %+v", m)
	}
	if m := darrerCorreu(t, b, "nova@example.org"); m.Plantilla != "alta_codi" {
		t.Fatalf("mail to the new address: %+v", m)
	}
}

// What the routes of the sign-up refuse, and with which answer.
func TestAltaErrorsHTTP(t *testing.T) {
	b, _, sw := bancAlta(t, "b01")
	os.WriteFile(sw, []byte(altesObertes), 0o644)
	for _, c := range []struct {
		cos, err string
		codi     int
	}{
		{`{"correu":"no","avis":"2026-12-23","l":"ca","major":true}`, "correu", 400},
		{`{"correu":"nova@example.org","avis":"2026-12-23","l":"ca","major":false}`, "menor", 400},
		{`{"correu":"nova@example.org","avis":"2026-12-23","l":"ca"}`, "menor", 400},
		{`{"correu":"nova@example.org","avis":"","l":"ca","major":true}`, "estat", 409},
		{`{"correu":"nova@example.org","avis":"2026-12-23","l":"ca","major":true,"contrasenya":"x"}`, "peticio", 400},
	} {
		if r := b.fes("POST", "/api/alta", c.cos, nil); r.codi != c.codi || r.cos["error"] != c.err {
			t.Errorf("%s: %d %v", c.cos, r.codi, r.cos)
		}
	}
	// No route of the sign-up answers to a GET, nor to another origin.
	for _, p := range []string{"/api/alta", "/api/alta/estat", "/api/alta/codi", "/api/alta/totp"} {
		if r := b.fes("GET", p, "", nil); r.codi != 405 && r.codi != 404 {
			t.Errorf("GET %s: %d", p, r.codi)
		}
		if r := b.fes("POST", p, `{}`, func(q *http.Request) { q.Header.Set("Origin", "https://altre.example.org") }); r.codi != 403 {
			t.Errorf("POST %s from another origin: %d", p, r.codi)
		}
	}
	// Full: said at the state and at the request, and no mail goes out.
	b2, _, sw2 := bancAlta(t)
	os.WriteFile(sw2, []byte(altesObertes), 0o644)
	if r := b2.fes("POST", "/api/alta/estat", `{}`, nil); r.cos["altes"] != "plenes" {
		t.Fatalf("state with no places: %v", r.cos)
	}
	if r := b2.fes("POST", "/api/alta", fmt.Sprintf(demana, "nova@example.org"), nil); r.codi != 409 || r.cos["error"] != "ple" {
		t.Fatalf("request when full: %d %v", r.codi, r.cos)
	}
	if all, _ := b2.correu.Tots(); len(all) != 0 {
		t.Fatalf("%d mails when full", len(all))
	}
}

// The switch: open only with the exact word in a regular, small file.
func TestInterruptor(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "altes")
	obert := altesFitxer(f)
	if obert() || altesFitxer("")() {
		t.Fatal("open with no file")
	}
	for _, cos := range []string{"", "obertes", "obertes\n\n", "OBERTES\n", "tancades\n", " obertes\n", strings.Repeat("obertes\n", 20)} {
		os.WriteFile(f, []byte(cos), 0o644)
		if obert() {
			t.Errorf("open with %q", cos)
		}
	}
	os.WriteFile(f, []byte("obertes\n"), 0o644)
	if !obert() {
		t.Fatal("closed with the right word")
	}
	// Unreadable: closed (root reads everything: skipped there).
	if os.Getuid() != 0 {
		os.Chmod(f, 0)
		if obert() {
			t.Error("open with a file that cannot be read")
		}
	}
	// A link or a folder is not the switch.
	os.Remove(f)
	real := filepath.Join(dir, "real")
	os.WriteFile(real, []byte("obertes\n"), 0o644)
	os.Symlink(real, f)
	if obert() {
		t.Error("open through a symbolic link")
	}
	os.Remove(f)
	os.Mkdir(f, 0o755)
	if obert() {
		t.Error("open with a folder")
	}
	os.Remove(f)
	// The command.
	var out, errs strings.Builder
	for _, c := range []struct {
		verb, want string
		obert      bool
	}{{"estat", "altes: tancades\n", false}, {"obre", "altes: obertes\n", true}, {"estat", "altes: obertes\n", true}, {"obre", "altes: obertes\n", true},
		{"tanca", "altes: tancades\n", false}, {"tanca", "altes: tancades\n", false}, {"estat", "altes: tancades\n", false}} {
		out.Reset()
		if code := run([]string{"altes", c.verb, "--fitxer", f}, nil, &out, &errs); code != 0 || out.String() != c.want || obert() != c.obert {
			t.Fatalf("altes %s: %d %q %s, open=%v", c.verb, code, out.String(), errs.String(), obert())
		}
	}
	for _, bad := range [][]string{{"altes"}, {"altes", "obre"}, {"altes", "obre", "--fitxer", "relatiu"}, {"altes", "gira", "--fitxer", f}, {"altes", "obre", "--fitxer", f, "x"}} {
		if code := run(bad, nil, io.Discard, io.Discard); code != 2 {
			t.Errorf("%v: %d", bad, code)
		}
	}
	if obert() {
		t.Error("a refused command opened the sign-ups")
	}
}

func TestPlaces(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "places")
	os.WriteFile(f, []byte("# places de la beta\nb01 /run/xen-motor/b01.sock\n\n  b02\nb03\t/run/xen-motor/b03.sock\n"), 0o644)
	got, err := llegeixPlaces(f)
	if err != nil || fmt.Sprint(got) != "[b01 b02 b03]" {
		t.Fatalf("places: %v %v", got, err)
	}
	// The list of xen-api holds the place of the Xen #1 too: it is read,
	// and never kept as a place of a sign-up.
	os.WriteFile(f, []byte("xen1 /run/xen-motor/motor.sock\nb01 /run/xen-motor/b01.sock\nb00\nc07\nb99\n"), 0o644)
	if got, err := llegeixPlaces(f); err != nil || fmt.Sprint(got) != "[b01 b99]" {
		t.Fatalf("places with the Xen #1 on the list: %v %v", got, err)
	}
	for name, cos := range map[string]string{
		"repeated": "b01\nb01\n", "upper": "B01\n", "long": "b01234567\n", "digit first": "1b\n", "path": "../b01\n", "dash": "b-1\n",
	} {
		os.WriteFile(f, []byte(cos), 0o644)
		if _, err := llegeixPlaces(f); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	os.WriteFile(f, []byte("b01\n"), 0o644)
	os.Chmod(f, 0o664)
	if _, err := llegeixPlaces(f); err == nil {
		t.Error("a list the group can write was accepted")
	}
	if _, err := llegeixPlaces("relatiu"); err == nil {
		t.Error("a relative path was accepted")
	}
	if _, err := llegeixPlaces(filepath.Join(dir, "no-hi-es")); err == nil {
		t.Error("a missing file was accepted")
	}
	// An empty list is good: there are no places, and every sign-up is full.
	os.WriteFile(f, []byte("# cap\n"), 0o644)
	os.Chmod(f, 0o644)
	if got, err := llegeixPlaces(f); err != nil || len(got) != 0 {
		t.Errorf("empty list: %v %v", got, err)
	}
	// serveix wants the two files or none.
	var errs strings.Builder
	if c := run([]string{"serveix", "--db", "x", "--clau", "y", "--origen", origenProva, "--correu-dir", ".", "--altes", "/tmp/a"}, nil, io.Discard, &errs); c != 2 {
		t.Errorf("--altes without --places: %d", c)
	}
	if c := run([]string{"serveix", "--db", "x", "--clau", "y", "--origen", origenProva, "--correu-dir", ".", "--altes", "/tmp/a", "--places", filepath.Join(dir, "no-hi-es")}, nil, io.Discard, &errs); c == 0 || !strings.Contains(errs.String(), "places") {
		t.Errorf("missing places file: %d %s", c, errs.String())
	}
}
