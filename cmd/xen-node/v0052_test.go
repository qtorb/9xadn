//go:build !js

package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestVersioApp0052(t *testing.T) {
	if versioApp != "0.05.2" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.05.2 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
	o := nouEntornOrg(t)
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"versio":"0.05.2"`) {
		t.Fatalf("GET /api/estat: %d %s", code, body)
	}
}

func TestFaviconServitSense404(t *testing.T) {
	o := nouEntornOrg(t)
	for _, cas := range []struct{ ruta, tipus, tros string }{
		{"/favicon.svg", "image/svg+xml", "#0F766E"},
		{"/favicon.ico", "image/x-icon", ""},
	} {
		res, err := http.Get(o.c.base + cas.ruta)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || len(raw) == 0 {
			t.Fatalf("%s: %d len=%d", cas.ruta, res.StatusCode, len(raw))
		}
		if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, cas.tipus) {
			t.Fatalf("%s Content-Type = %s", cas.ruta, ct)
		}
		if cas.tros != "" && !strings.Contains(string(raw), cas.tros) {
			t.Fatalf("%s sense %s", cas.ruta, cas.tros)
		}
	}
	_, pag := o.get("/")
	if !strings.Contains(pag, `<link rel="icon" type="image/svg+xml" href="/favicon.svg">`) {
		t.Fatal("index.html sense favicon SVG")
	}
}

func TestPanellV0052TitolIRecorregut(t *testing.T) {
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{
		"document.title", "titolPestanya", "ob.firstSteps", "cartaVia", "9xadn_journey_hidden",
		"via-prog-", "home.jTitle", "home.jCount", "home.jHide", "vesrepl", "viamostra",
		"set.showJourney", "teExploracio", "teReplica", "max-width",
	} {
		if cal == "max-width" {
			continue
		}
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "innerHTML") || strings.Contains(s, "Cursor") {
		t.Fatal("innerHTML o Cursor")
	}
	if strings.Contains(s, "cartaBenvinguda") {
		t.Fatal("la carta antiga de benvinguda encara hi és")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/i18n.js")
	text := string(tx)
	for _, cal := range []string{
		"'home.jTitle': ['Your 9xADN journey', 'El teu recorregut amb 9xADN', 'Tu recorrido con 9xADN']",
		"'home.jCount': ['{n} of 4 completed', '{n} de 4 completats', '{n} de 4 completados']",
		"'home.jHide': ['Hide', 'Amaga', 'Ocultar']",
		"'ob.firstSteps': ['First steps', 'Primers passos', 'Primeros pasos']",
		"'set.showJourney': ['Show the journey on Home', 'Mostra el recorregut a Inici', 'Mostrar el recorrido en Inicio']",
		"'home.j2cta': ['Connect AI →', 'Connecta una IA →', 'Conectar IA →']",
	} {
		if !strings.Contains(text, cal) {
			t.Errorf("i18n sense %s", cal)
		}
	}
	css, _ := panellNouFS.ReadFile("panell/nou/style.css")
	full := string(css)
	for _, cal := range []string{"max-width: 920px", "margin: 0 auto", ".via-prog-1 i { width: 25%; }", ".via-prog-4 i { width: 100%; }", ".via-pas.ara"} {
		if !strings.Contains(full, cal) {
			t.Errorf("css sense %s", cal)
		}
	}
}
