//go:build !js

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdrecaLoopback(t *testing.T) {
	for _, a := range []string{"127.0.0.1:18790", "localhost:18790", "[::1]:18790", "127.0.0.2:0"} {
		if !adrecaLoopback(a) {
			t.Errorf("%s hauria de ser loopback", a)
		}
	}
	for _, a := range []string{"0.0.0.0:18790", ":18790", "192.168.1.10:18790", "[::]:18790", "example.com:80", "18790", ""} {
		if adrecaLoopback(a) {
			t.Errorf("%s no hauria de ser acceptada", a)
		}
		if l, err := escolta(a); err == nil {
			l.Close()
			t.Errorf("escolta(%s) ha obert", a)
		}
	}
	l, err := escolta("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l.Close()
	e := nouEntorn(t)
	e.dos()
	if code, _, errb := cli(t, "panell", "--casa", e.casa("a"), "--bustia", e.bustia, "--addr", "0.0.0.0:18790"); code != 2 || !strings.Contains(errb, "loopback") {
		t.Fatalf("panell fora de loopback: %d %s", code, errb)
	}
}

type client struct {
	t    *testing.T
	base string
	host string
}

func (c client) fes(method, path, host, origin, site, ctype, body string) (int, string) {
	c.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, c.base+path, rd)
	if err != nil {
		c.t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if site != "" {
		req.Header.Set("Sec-Fetch-Site", site)
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestPanellSeguretatIFlux(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("b"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(nil)
	srv.Start()
	host := strings.TrimPrefix(srv.URL, "http://")
	p := &panell{n: n, bustia: e.bustia, o: opcions{Bateria: -1}, host: host}
	srv.Config.Handler = p.handler()
	defer srv.Close()
	c := client{t: t, base: srv.URL, host: host}

	// Pàgina i estat.
	code, body := c.fes("GET", "/tecnic", "", "", "", "", "")
	if code != 200 || !strings.Contains(body, "Pausa la coordinació") || !strings.Contains(body, "Actualitza") {
		t.Fatalf("GET /tecnic: %d", code)
	}
	if code, _ := c.fes("GET", "/panell.css", "", "", "", "", ""); code != 200 {
		t.Fatalf("css: %d", code)
	}
	if code, _ := c.fes("GET", "/panell.js", "", "", "", "", ""); code != 200 {
		t.Fatalf("js: %d", code)
	}

	// Host i Origin estranys.
	if code, _ := c.fes("GET", "/", "malicios.example", "", "", "", ""); code != 403 {
		t.Errorf("Host estrany: %d", code)
	}
	if code, _ := c.fes("GET", "/api/estat", "", "http://malicios.example", "", "", ""); code != 403 {
		t.Errorf("Origin estrany: %d", code)
	}
	if code, _ := c.fes("GET", "/api/estat", "", "", "cross-site", "", ""); code != 403 {
		t.Errorf("Sec-Fetch-Site cross-site: %d", code)
	}
	// Mutacions: només POST, amb Origin propi i JSON.
	if code, _ := c.fes("POST", "/api/pols", "", "", "", "application/json", "{}"); code != 403 {
		t.Errorf("POST sense Origin: %d", code)
	}
	if code, _ := c.fes("POST", "/api/atura-tot", "", "http://malicios.example", "", "application/json", "{}"); code != 403 {
		t.Errorf("POST amb Origin estrany: %d", code)
	}
	if code, _ := c.fes("POST", "/api/pols", "", "http://"+host, "", "text/plain", "{}"); code != 415 {
		t.Errorf("POST sense JSON: %d", code)
	}
	if code, _ := c.fes("GET", "/api/pols", "", "", "", "", ""); code == 200 {
		t.Errorf("GET /api/pols acceptat")
	}
	if e.estat("b").Aturat {
		t.Fatal("una petició refusada ha aturat la colònia")
	}

	// Flux: el pare germina i el panell del fill aprova, fa un pols i atura.
	g := e.ok("germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "feina del panell", "--organs", "fitxers_locals")
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", str(g, "solicitud"), "--decisio", "aprova")
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)

	code, body = c.fes("POST", "/api/pols", "", "http://"+host, "same-origin", "application/json", "{}")
	if code != 200 || !strings.Contains(body, `"brots_rebuts":1`) {
		t.Fatalf("POST /api/pols: %d %s", code, body)
	}
	code, body = c.fes("GET", "/api/estat", "", "", "", "", "")
	if code != 200 {
		t.Fatalf("estat: %d", code)
	}
	var r resum
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	sol := primeraPendent(t, r, "activa")
	code, body = c.fes("POST", "/api/aprova", "", "http://"+host, "same-origin", "application/json", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 {
		t.Fatalf("aprova: %d %s", code, body)
	}
	if code, body = c.fes("POST", "/api/aprova", "", "http://"+host, "", "application/json", `{"solicitud":"x","decisio":"atura_tot"}`); code != 400 {
		t.Fatalf("decisió no permesa per /api/aprova: %d %s", code, body)
	}
	code, body = c.fes("POST", "/api/pols", "", "http://"+host, "", "application/json", "{}")
	// PR 11: aprovar des del panell ja fa el pols, així que l'activació passa en aprovar.
	if code != 200 || !strings.Contains(body, `"brots_activats":0`) {
		t.Fatalf("activació pel panell: %d %s", code, body)
	}
	if rb := e.estat("b"); len(rb.Brots) != 1 || rb.Brots[0].Estat != "actiu" {
		t.Fatalf("el brot no s'ha activat en aprovar: %+v", rb.Brots)
	}

	// Cap resposta no porta claus privades.
	_, estat := c.fes("GET", "/api/estat", "", "", "", "", "")
	for _, casa := range []string{"a", "b"} {
		for _, f := range []string{fitxerX, fitxerEd} {
			k, _ := os.ReadFile(filepath.Join(e.casa(casa), f))
			if bytes.Contains([]byte(estat), bytes.TrimSpace(k)) {
				t.Fatalf("clau privada a /api/estat")
			}
		}
	}
	if strings.Contains(estat, "clau") || strings.Contains(estat, "privad") {
		t.Fatalf("camp sospitós a /api/estat: %s", estat)
	}
	_, pag := c.fes("GET", "/tecnic", "", "", "", "", "")
	if strings.Contains(pag, "x25519.clau") {
		t.Fatal("pàgina amb referència a claus")
	}

	// Aturada global des del panell i represa.
	if code, body = c.fes("POST", "/api/atura-tot", "", "http://"+host, "", "application/json", "{}"); code != 200 {
		t.Fatalf("atura-tot: %d %s", code, body)
	}
	_, estat = c.fes("GET", "/api/estat", "", "", "", "", "")
	_ = json.Unmarshal([]byte(estat), &r)
	if !r.Aturat || r.Brots[0].Estat != "aturat" || r.Cadena != "verificada" {
		t.Fatalf("després d'aturar: %s", estat)
	}
	if pa := e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia); pa["aturat"] != true {
		t.Fatalf("l'aturada del panell no ha arribat al pare: %v", pa)
	}
	if code, body = c.fes("POST", "/api/repren", "", "http://"+host, "", "application/json", "{}"); code != 200 {
		t.Fatalf("repren: %d %s", code, body)
	}
	if e.estat("b").Aturat {
		t.Fatal("no reprès")
	}
}
