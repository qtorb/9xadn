//go:build !js

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCacheControlNoStorePanell(t *testing.T) {
	o := nouEntornOrg(t)
	for _, path := range []string{"/", "/nou/app.js", "/nou/estil.css", "/nou/tokens.css"} {
		req, err := http.NewRequest(http.MethodGet, o.c.base+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		cc := resp.Header.Get("Cache-Control")
		resp.Body.Close()
		if resp.StatusCode != 200 || !strings.Contains(cc, "no-store") || !strings.Contains(cc, "max-age=0") {
			t.Errorf("%s: %d Cache-Control=%q", path, resp.StatusCode, cc)
		}
	}
}

func TestInstanciaTancaToken(t *testing.T) {
	t.Setenv("XEN_NODE_POLS_FONS", "1")
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("b"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	l, err := escolta("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host := l.Addr().String()
	fet := make(chan int, 1)
	go func() {
		fet <- n.serveixPanell(t.Context(), e.bustia, l, host, opcions{Bateria: -1}, io.Discard, true)
	}()
	c := client{t: t, base: "http://" + host, host: host}
	for i := 0; ; i++ {
		if code, _ := c.fes("GET", "/api/estat", "", "", "", "", ""); code == 200 {
			break
		}
		if i > 100 {
			t.Fatal("el panell no ha arrencat")
		}
		time.Sleep(20 * time.Millisecond)
	}
	tok := llegeixTokenCasa(e.casa("b"))
	if tok == "" {
		t.Fatal("falta instancia.token")
	}
	fi, err := os.Lstat(filepath.Join(e.casa("b"), fitxerInstanciaToken))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos token: %v %v", fi, err)
	}
	_, body := c.fes("GET", "/api/estat", "", "", "", "", "")
	if strings.Contains(body, tok) {
		t.Fatal("el testimoni ha sortit a /api/estat")
	}
	post := func(token, origin string) int {
		req, _ := http.NewRequest(http.MethodPost, c.base+"/api/instancia/tanca", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set(capcaleraInstancia, token)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if post("", "") != 403 {
		t.Fatal("sense testimoni havia de ser 403")
	}
	if post("00"+tok[2:], "") != 403 {
		t.Fatal("testimoni incorrecte havia de ser 403")
	}
	if post(tok, "http://malicios.example") != 403 {
		t.Fatal("Origin estrany havia de ser 403")
	}
	if post(tok, "") != 200 {
		t.Fatal("testimoni correcte havia de tancar")
	}
	if codi := <-fet; codi != 0 {
		t.Fatalf("aturada: %d", codi)
	}
}

func TestOnboardingBackIdempotent(t *testing.T) {
	o := nouEntornOrg(t)
	for i := 0; i < 5; i++ {
		code, body := o.post("/api/onboarding", `{"accio":"crea","plantilla":"seo-technical-guardian","idioma":"en","domini":"yourbrand.com","permis":"allow"}`)
		if code != 200 {
			t.Fatalf("crea %d: %d %s", i, code, body)
		}
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	if len(reg.Organismes) != 1 {
		t.Fatalf("duplicats: %d", len(reg.Organismes))
	}
	if strings.HasSuffix(reg.Organismes[0].ID, "-2") {
		t.Fatalf("id duplicat: %s", reg.Organismes[0].ID)
	}
}

func TestNormalitzaDominiViu(t *testing.T) {
	d, err := netejaDominiOnboarding("https://www.acme.com/path")
	if err != nil || d != "acme.com" {
		t.Fatalf("normalitza: %q %v", d, err)
	}
	raw, _ := panellNouFS.ReadFile("panell/nou/app.js")
	if !strings.Contains(string(raw), "replace(/^www\\./") {
		t.Fatal("el panell no normalitza www")
	}
}

func TestOnboardingIAPersistida(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/onboarding", `{"accio":"crea","plantilla":"personal","idioma":"en","regla":"Answer briefly."}`); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"pas","pas":"prova","ia":"claude"}`); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	code, body := o.get("/api/onboarding")
	if code != 200 || !strings.Contains(body, `"ia":"claude"`) || !strings.Contains(body, `"pas":"prova"`) {
		t.Fatalf("%d %s", code, body)
	}
}

func TestHomeEtiquetaNoVerificada(t *testing.T) {
	raw, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, "see.zeroWait") || !strings.Contains(s, "!S.verif[ia]") {
		t.Fatal("Home no distingeix una IA connectada sense lectura")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/textos.js")
	if !strings.Contains(string(tx), "Connected — waiting for first read") {
		t.Fatal("falta el text de connexió sense lectura")
	}
}

func TestTelemetriaPerDefecteOn(t *testing.T) {
	o, _, _ := entornTelemetria(t)
	code, body := o.get("/api/telemetria")
	if code != 200 || !strings.Contains(body, `"activa":true`) {
		t.Fatalf("telemetria per defecte: %d %s", code, body)
	}
	peu, _ := panellNouFS.ReadFile("panell/nou/app.js")
	if !strings.Contains(string(peu), "foot.metrics") {
		t.Fatal("el peu no mostra l'interruptor")
	}
}

func TestPlantillaAds20Regles(t *testing.T) {
	for _, idioma := range []string{"en", "ca", "es"} {
		f, err := llegeixPlantillaV0044(plantillaAds, idioma)
		if err != nil {
			t.Fatal(err)
		}
		if len(f.Organism.ReglesHumanes) != 20 {
			t.Fatalf("%s: %d regles", idioma, len(f.Organism.ReglesHumanes))
		}
		blob := ""
		for _, r := range f.Organism.ReglesHumanes {
			blob += r.Titol + "\n"
		}
		for _, cal := range []string{"ROAS", "ROI"} {
			if !strings.Contains(blob, cal) && idioma == "en" {
				t.Errorf("falta regla Meridian (%s)", cal)
			}
		}
	}
	// Els fitxers incrustats han de coincidir amb el que es llegeix.
	for _, nom := range []string{
		"plantilles/google-ads-performance.v0044.9x-template.json",
		"plantilles/google-ads-performance.v0044.ca.9x-template.json",
		"plantilles/google-ads-performance.v0044.es.9x-template.json",
	} {
		raw, err := plantillesV0044FS.ReadFile(nom)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(raw, []byte(`"schema_version": 1`)) {
			t.Fatalf("%s inesperat", nom)
		}
	}
}

func TestImportSenseLlavor(t *testing.T) {
	o := nouEntornOrg(t)
	raw, err := plantillesV0044FS.ReadFile("plantilles/google-ads-performance.v0044.9x-template.json")
	if err != nil {
		t.Fatal(err)
	}
	code, body := o.post("/api/organismes/importa", string(raw))
	if code != 200 {
		t.Fatalf("import: %d %s", code, body)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	for _, org := range reg.Organismes {
		if org.ID == organismeInicial || org.Nom == "Multi-LLM Context" {
			t.Fatalf("llavor visible: %+v", org)
		}
	}
	if len(reg.Organismes) != 1 {
		t.Fatalf("organismes: %d", len(reg.Organismes))
	}
}

func TestProcesClaudeAPI(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/proces-claude")
	if code != 200 || !strings.Contains(body, `"processos"`) {
		t.Fatalf("%d %s", code, body)
	}
	var v map[string]any
	if json.Unmarshal([]byte(body), &v) != nil {
		t.Fatal(body)
	}
}
