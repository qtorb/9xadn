//go:build !js

package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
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

// Synthetic account and origin of the tests.
const (
	origenProva = "https://app.example.org"
	adreca      = "provador@example.org"
	pw          = "cavall bateria grapa correcte"
)

type rellotgeProva struct{ t int64 }

func (r *rellotgeProva) Ara() int64 { return r.t }

type banc struct {
	t      *testing.T
	srv    *httptest.Server
	r      *rellotgeProva
	correu *fitxer.Correu
	secret []byte
	a      *api
}

func nouBanc(t *testing.T) *banc {
	t.Helper()
	k, _ := caixa.Nova(make([]byte, 32))
	r := &rellotgeProva{1798761600}
	m := fitxer.Nou(t.TempDir())
	s := identitat.Nou(identitat.Ports{Comptes: memoria.Nou(), Correu: m, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, config(identitat.Config{}))
	uri, _, err := s.Alta(adreca, pw)
	if err != nil {
		t.Fatal(err)
	}
	q := uri[strings.Index(uri, "secret=")+7:]
	sec, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(q[:strings.IndexByte(q, '&')])
	a := &api{s: s, origen: origenProva, ara: func() time.Time { return time.Unix(r.t, 0) }, ips: map[string]*comptador{}, log: log.New(io.Discard, "", 0), proxy: true}
	b := &banc{t: t, srv: httptest.NewServer(a.Handler()), r: r, correu: m, secret: sec, a: a}
	t.Cleanup(b.srv.Close)
	return b
}

type resposta struct {
	codi    int
	cos     map[string]any
	capc    http.Header
	galetes []*http.Cookie
}

func (b *banc) fes(metode, cami, cos string, mod func(*http.Request)) resposta {
	b.t.Helper()
	req, _ := http.NewRequest(metode, b.srv.URL+cami, strings.NewReader(cos))
	if metode == "POST" {
		req.Header.Set("Origin", origenProva)
		req.Header.Set("Content-Type", "application/json")
	}
	if mod != nil {
		mod(req)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	return resposta{res.StatusCode, m, res.Header, res.Cookies()}
}

func (b *banc) totp() string { return codiTOTP(b.secret, b.r.t) }

// codiTOTP is RFC 6238 with SHA-1 and 6 digits, written again here so the
// test does not lean on the code it tests.
func codiTOTP(secret []byte, t int64) string {
	var c [8]byte
	binary.BigEndian.PutUint64(c[:], uint64(t/30))
	m := hmac.New(sha1.New, secret)
	m.Write(c[:])
	s := m.Sum(nil)
	o := s[19] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(s[o:])&0x7fffffff)%1000000)
}

func (b *banc) entra() *http.Cookie {
	b.t.Helper()
	r := b.fes("POST", "/api/entrada", `{"correu":"`+adreca+`","contrasenya":"`+pw+`"}`, nil)
	if r.codi != 200 {
		b.t.Fatalf("entrada: %+v", r)
	}
	codi := b.totp()
	if r.cos["segon"] == "correu" {
		codi = darrerCorreu(b.t, b, adreca).Vars["codi"]
	}
	r = b.fes("POST", "/api/entrada/segon", `{"repte":"`+r.cos["repte"].(string)+`","codi":"`+codi+`"}`, nil)
	if r.codi != 200 || len(r.galetes) != 1 {
		b.t.Fatalf("segon: %+v", r)
	}
	b.r.t += 30
	return r.galetes[0]
}

func amb(c *http.Cookie) func(*http.Request) { return func(r *http.Request) { r.AddCookie(c) } }

func TestCapcaleres(t *testing.T) {
	b := nouBanc(t)
	for _, r := range []resposta{
		b.fes("GET", "/api/estat", "", nil),
		b.fes("GET", "/no/existeix", "", nil),
		b.fes("POST", "/api/entrada", `{}`, nil),
		b.fes("GET", "/api/entrada", "", nil),
	} {
		for k, v := range map[string]string{
			"Content-Security-Policy":      "default-src 'none'; frame-ancestors 'none'",
			"X-Content-Type-Options":       "nosniff",
			"Referrer-Policy":              "no-referrer",
			"Cross-Origin-Resource-Policy": "same-site",
			"Cache-Control":                "no-store",
		} {
			if r.capc.Get(k) != v {
				t.Errorf("%d: %s = %q", r.codi, k, r.capc.Get(k))
			}
		}
	}
}

func TestPeticions(t *testing.T) {
	b := nouBanc(t)
	cos := `{"correu":"` + adreca + `","contrasenya":"x"}`
	for _, c := range []struct {
		desc string
		cos  string
		mod  func(*http.Request)
		codi int
		err  string
	}{
		{"sense Origin", cos, func(r *http.Request) { r.Header.Del("Origin") }, 403, "origen"},
		{"un altre origen", cos, func(r *http.Request) { r.Header.Set("Origin", "https://atac.example.org") }, 403, "origen"},
		{"origen amb barra", cos, func(r *http.Request) { r.Header.Set("Origin", origenProva+"/") }, 403, "origen"},
		{"formulari", cos, func(r *http.Request) { r.Header.Set("Content-Type", "application/x-www-form-urlencoded") }, 415, "tipus"},
		{"camp desconegut", `{"correu":"a@b.c","contrasenya":"x","admin":true}`, nil, 400, "peticio"},
		{"dos objectes", cos + cos, nil, 400, "peticio"},
		{"no és JSON", `correu=a`, nil, 400, "peticio"},
		{"massa gran", `{"correu":"` + strings.Repeat("a", 70<<10) + `"}`, nil, 413, "mida"},
	} {
		r := b.fes("POST", "/api/entrada", c.cos, c.mod)
		if r.codi != c.codi || r.cos["error"] != c.err {
			t.Errorf("%s: %d %v", c.desc, r.codi, r.cos)
		}
	}
	// CORS: only the exact origin, with credentials; nothing for another.
	r := b.fes("OPTIONS", "/api/entrada", "", func(r *http.Request) { r.Header.Set("Origin", origenProva) })
	if r.codi != 204 || r.capc.Get("Access-Control-Allow-Origin") != origenProva || r.capc.Get("Access-Control-Allow-Credentials") != "true" {
		t.Errorf("preflight: %+v", r)
	}
	r = b.fes("OPTIONS", "/api/entrada", "", func(r *http.Request) { r.Header.Set("Origin", "https://atac.example.org") })
	if r.codi == 204 || r.capc.Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("preflight d'un altre origen: %+v", r)
	}
}

func TestFlux(t *testing.T) {
	b := nouBanc(t)
	if r := b.fes("GET", "/api/estat", "", nil); r.codi != 401 || r.cos["error"] != "sessio" {
		t.Fatalf("sense sessió: %+v", r)
	}
	r := b.fes("POST", "/api/entrada", `{"correu":"`+adreca+`","contrasenya":"una altra frase llarga"}`, nil)
	desconegut := b.fes("POST", "/api/entrada", `{"correu":"ningu@example.org","contrasenya":"una altra frase llarga"}`, nil)
	if r.codi != 401 || desconegut.codi != 401 || r.cos["error"] != desconegut.cos["error"] {
		t.Fatalf("errònia %+v, desconegut %+v", r, desconegut)
	}
	if r := b.fes("POST", "/api/entrada", `{"correu":"`+adreca+`","contrasenya":"`+pw+`"}`, nil); r.codi != 429 || r.capc.Get("Retry-After") != "1" {
		t.Fatalf("espera: %+v", r)
	}
	b.r.t += 1
	g := b.entra()
	if g.Name != "__Host-xen-sessio" || !g.HttpOnly || !g.Secure || g.SameSite != http.SameSiteStrictMode || g.Path != "/" || g.Domain != "" || g.MaxAge != 30*24*3600 {
		t.Fatalf("galeta: %+v", g)
	}
	if r := b.fes("GET", "/api/estat", "", amb(g)); r.codi != 200 || r.cos["Correu"] != adreca || r.cos["CodisRestants"] != float64(10) || len(fmt.Sprint(r.cos["Compte"])) != 16 {
		t.Fatalf("estat: %+v", r)
	}
	if r := b.fes("POST", "/api/recuperacio/atura", `{}`, amb(g)); r.codi != 409 {
		t.Fatalf("aturar sense recuperació: %+v", r)
	}
	// The same answer for a reset of an account that exists and one that does not.
	a := b.fes("POST", "/api/restabliment", `{"correu":"`+adreca+`"}`, nil)
	n := b.fes("POST", "/api/restabliment", `{"correu":"ningu@example.org"}`, nil)
	if a.codi != 202 || n.codi != 202 || a.cos["ok"] != n.cos["ok"] {
		t.Fatalf("restabliment: %+v %+v", a, n)
	}
	ms, _ := b.correu.Tots()
	tok := ms[len(ms)-1].Vars["testimoni"]
	if r := b.fes("POST", "/api/restabliment/fi", `{"testimoni":"`+tok+`","codi":"000000","nova":"una frase nova prou llarga"}`, nil); r.codi != 401 {
		t.Fatalf("restabliment sense segon factor: %+v", r)
	}
	if r := b.fes("POST", "/api/restabliment/fi", `{"testimoni":"`+tok+`","codi":"`+b.totp()+`","nova":"curta"}`, nil); r.codi != 400 || r.cos["error"] != "contrasenya" {
		t.Fatalf("contrasenya curta: %+v", r)
	}
	if r := b.fes("GET", "/api/registre", "", amb(g)); r.codi != 200 {
		t.Fatalf("registre: %+v", r)
	}
	if r := b.fes("POST", "/api/sortida", `{}`, amb(g)); r.codi != 200 || len(r.galetes) != 1 || r.galetes[0].MaxAge >= 0 {
		t.Fatalf("sortida: %+v", r)
	}
	if r := b.fes("GET", "/api/estat", "", amb(g)); r.codi != 401 {
		t.Fatalf("després de sortir: %+v", r)
	}
}

// TestLimitIP checks the 30 sign-in requests per IP and minute, by the
// client address Caddy forwards.
func TestLimitIP(t *testing.T) {
	b := nouBanc(t)
	des := func(ip string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set("X-Forwarded-For", ip) }
	}
	// A different address each time: one address alone would now wait
	// after its first wrong password, with an account or without (BUILDER214).
	cos := `{"correu":"ningu@example.org","contrasenya":"una altra frase llarga"}`
	for i := range 30 {
		un := fmt.Sprintf(`{"correu":"ningu%d@example.org","contrasenya":"una altra frase llarga"}`, i)
		if r := b.fes("POST", "/api/entrada", un, des("198.51.100.7")); r.codi != 401 {
			t.Fatalf("petició %d: %+v", i+1, r)
		}
	}
	if r := b.fes("POST", "/api/entrada", cos, des("198.51.100.7")); r.codi != 429 || r.cos["error"] != "massa_peticions" {
		t.Fatalf("31a: %+v", r)
	}
	if r := b.fes("POST", "/api/entrada", cos, des("203.0.113.9, 198.51.100.8")); r.codi != 401 {
		t.Fatalf("una altra IP: %+v", r)
	}
	b.r.t += 60
	if r := b.fes("POST", "/api/entrada", cos, des("198.51.100.7")); r.codi != 401 {
		t.Fatalf("un minut després: %+v", r)
	}
}

// TestIPDe checks the key of the client (E21b): behind the socket the last
// X-Forwarded-For entry, on loopback always the peer; IPv6 by its /64.
func TestIPDe(t *testing.T) {
	for _, c := range []struct {
		proxy            bool
		remot, xff, want string
	}{
		{true, "@", "203.0.113.1", "203.0.113.1"},
		{true, "@", "10.0.0.1, 203.0.113.1", "203.0.113.1"},
		{true, "@", "no-ip", "socket"},
		{true, "@", "", "socket"},
		{true, "@", "2001:db8:1:2:aaaa::1", "2001:db8:1:2::/64"},
		{true, "@", "2001:db8:1:2:bbbb::9", "2001:db8:1:2::/64"},
		{true, "@", "2001:db8:1:3::1", "2001:db8:1:3::/64"},
		{true, "@", "::ffff:203.0.113.5", "203.0.113.5"},
		// On loopback the header is never trusted: any local user can connect.
		{false, "127.0.0.1:5000", "203.0.113.1", "127.0.0.1"},
		{false, "198.51.100.1:5000", "203.0.113.1", "198.51.100.1"},
		{false, "[::1]:5000", "2001:db8::1", "::/64"},
		{false, "[2001:db8:9:9:1::1]:5000", "", "2001:db8:9:9::/64"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remot
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		a := &api{proxy: c.proxy}
		if got := a.ipDe(r); got != c.want {
			t.Errorf("proxy=%v %s %q: %s, want %s", c.proxy, c.remot, c.xff, got, c.want)
		}
	}
}

// TestLimitIPv6 checks that one /64 shares the sign-in limit, whatever
// address of it each request comes from (E21b).
func TestLimitIPv6(t *testing.T) {
	b := nouBanc(t)
	cos := `{"correu":"ningu@example.org","contrasenya":"una altra frase llarga"}`
	for i := range 30 {
		ip := fmt.Sprintf("2001:db8:5:6:%x::1", i+1)
		un := fmt.Sprintf(`{"correu":"ningu%d@example.org","contrasenya":"una altra frase llarga"}`, i)
		if r := b.fes("POST", "/api/entrada", un, func(r *http.Request) { r.Header.Set("X-Forwarded-For", ip) }); r.codi != 401 {
			t.Fatalf("petició %d: %+v", i+1, r)
		}
	}
	if r := b.fes("POST", "/api/entrada", cos, func(r *http.Request) { r.Header.Set("X-Forwarded-For", "2001:db8:5:6:ffff::1") }); r.codi != 429 {
		t.Fatalf("31a del mateix /64: %+v", r)
	}
	if r := b.fes("POST", "/api/entrada", cos, func(r *http.Request) { r.Header.Set("X-Forwarded-For", "2001:db8:5:7::1") }); r.codi != 401 {
		t.Fatalf("un altre /64: %+v", r)
	}
}

// TestEscolta checks where xen-id can listen: a clean absolute socket path
// (0660, trusted) or loopback (not trusted); never another address, and a
// file that is not a socket is not removed.
func TestEscolta(t *testing.T) {
	for _, bad := range []string{"0.0.0.0:8081", "192.0.2.1:8081", "localhost:8081", "unix:rel/id.sock", "unix:/tmp/../tmp/x.sock", ":8081"} {
		if l, _, err := escoltaA(bad); err == nil {
			l.Close()
			t.Errorf("%s: s'ha obert", bad)
		}
	}
	l, proxy, err := escoltaA("127.0.0.1:0")
	if err != nil || proxy {
		t.Fatalf("loopback: %v %v", proxy, err)
	}
	l.Close()
	dir, err := os.MkdirTemp("", "xi")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "id.sock")
	l, proxy, err = escoltaA("unix:" + path)
	if err != nil || !proxy {
		t.Fatalf("socket: %v %v", proxy, err)
	}
	fi, err := os.Stat(path)
	if err != nil || fi.Mode().Perm() != 0o660 {
		t.Fatalf("permisos: %v %v", fi.Mode(), err)
	}
	l.Close()
	file := filepath.Join(dir, "fitxer")
	os.WriteFile(file, []byte("x"), 0o600)
	if _, _, err := escoltaA("unix:" + file); err == nil {
		t.Fatal("un fitxer que no és un socket s'ha obert")
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal("el fitxer s'ha esborrat")
	}
}

// TestRutes enumerates every route. The delayed recovery has only the
// steps of its state machine: request, stop, confirm after the wait,
// complete. No route releases or shortens it (doc 20 annex B).
func TestRutes(t *testing.T) {
	var got []string
	for _, r := range rutes {
		got = append(got, r.metode+" "+r.cami)
	}
	want := []string{
		"POST /api/entrada", "POST /api/entrada/segon", "POST /api/sortida", "GET /api/estat", "GET /api/registre", "POST /api/exportacio",
		"POST /api/contrasenya", "POST /api/codis", "POST /api/codi", "POST /api/totp", "POST /api/totp/confirma", "POST /api/totp/treu", "POST /api/diferida",
		"POST /api/restabliment", "POST /api/restabliment/fi",
		"POST /api/recuperacio", "POST /api/recuperacio/atura", "POST /api/recuperacio/confirma", "POST /api/recuperacio/completa",
		"POST /api/esborrat", "POST /api/esborrat/atura",
		"POST /api/obertures/vistes",
		"POST /api/alta/estat", "POST /api/alta", "POST /api/alta/codi",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("rutes:\n%v\nvolia\n%v", got, want)
	}
	for _, r := range rutes {
		if r.metode == "GET" && !r.sessio {
			t.Errorf("%s: un GET sense sessió", r.cami)
		}
	}
}

func TestOrdres(t *testing.T) {
	var out, errs strings.Builder
	if c := run([]string{"serveix", "--db", "x", "--clau", "y", "--origen", origenProva, "--correu-dir", ".", "--escolta", "0.0.0.0:8081"}, nil, &out, &errs); c != 2 || !strings.Contains(errs.String(), "loopback") {
		t.Fatalf("escolta pública: %d %s", c, errs.String())
	}
	errs.Reset()
	if c := run([]string{"serveix", "--db", "x", "--clau", "y", "--origen", "http://app.example.org", "--correu-dir", "."}, nil, &out, &errs); c != 2 || !strings.Contains(errs.String(), "https") {
		t.Fatalf("origen http: %d %s", c, errs.String())
	}
	for _, a := range [][]string{{}, {"allibera", "--db", "x"}, {"escurça", "--db", "x"}, {"alta", "--db", "x"}} {
		if c := run(a, nil, &out, &errs); c != 2 {
			t.Errorf("%v: %d", a, c)
		}
	}
}
