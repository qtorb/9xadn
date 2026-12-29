//go:build !js

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersioApp0062(t *testing.T) {
	if versioApp != "0.06.2" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.06.2 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
	o := nouEntornOrg(t)
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"versio":"0.06.2"`) {
		t.Fatalf("GET /api/estat: %d %s", code, body)
	}
}

func TestActivacioNoCreaAmbGET(t *testing.T) {
	o := nouEntornOrg(t)
	res, err := http.Get(o.c.base + "/?activa=integral-defense&lang=es")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || !strings.Contains(string(raw), "app.js") {
		t.Fatalf("GET activació: %d", res.StatusCode)
	}
	if o.n.organismesDesats() {
		t.Fatal("un GET amb activa= no pot crear cap organisme")
	}
	_, orgs := o.get("/api/organismes")
	if !strings.Contains(orgs, `"primera_vegada":true`) {
		t.Fatalf("havia de seguir la primera vegada: %s", orgs)
	}
}

func TestActivacioPOSTProtegit(t *testing.T) {
	o := nouEntornOrg(t)
	code, _ := o.c.fes("POST", "/api/organismes", "", "https://9xadn.com", "cross-site", "application/json", `{"plantilla_id":"integral-defense","idioma":"es"}`)
	if code != 403 {
		t.Fatalf("POST cross-site havia de ser 403: %d", code)
	}
	if o.n.organismesDesats() {
		t.Fatal("un POST d'un altre origen no pot crear")
	}
	code, body := o.post("/api/organismes", `{"plantilla_id":"integral-defense","idioma":"es"}`)
	if code != 200 || !strings.Contains(body, `"plantilla_origen":"integral-defense"`) {
		t.Fatalf("POST del panell: %d %s", code, body)
	}
}

func TestPanellV0062PlantillesIActivacio(t *testing.T) {
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{
		"home.pickTitle", "IDS_ACTIVA", "activa=?", "activaId", "act.title", "act.ro",
		"creara1", "seo-technical-guardian", "multi-llm-context", "personal",
		"/api/organismes", "plantilla_id",
	} {
		if cal == "activa=?" {
			if !strings.Contains(s, "paramsIni.get('activa')") {
				t.Error("app.js no llegeix activa")
			}
			continue
		}
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "innerHTML") || strings.Contains(s, "Cursor") {
		t.Fatal("innerHTML o Cursor")
	}
	if strings.Contains(s, "Tramuntana") {
		t.Fatal("el panell nou no ha de mostrar Tramuntana")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/i18n.js")
	text := string(tx)
	for _, cal := range []string{
		"'home.pickTitle': ['What do you want your organism to do?'",
		"'home.seeAll': ['See all templates', 'Veure totes les plantilles', 'Ver todas las plantillas']",
		"'act.ro': ['Read-only checks. Exploration stays off until you turn it on.'",
		"'org.seoX': ['Watch one website",
	} {
		if !strings.Contains(text, cal) {
			t.Errorf("i18n sense %s", cal)
		}
	}
	if strings.Contains(text, "Tramuntana") || strings.Contains(text, "[EVIDENCIA]") || strings.Contains(text, "Meridian") {
		t.Fatal("text d'usuari amb demo o jargon")
	}
}

func TestTreuNotesDemoNomesExactesNoEditades(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/onboarding", `{"accio":"salta"}`); code != 200 {
		t.Fatalf("salta: %d %s", code, body)
	}
	suma := func(v string) string {
		s := sha256.Sum256([]byte(v))
		return hex.EncodeToString(s[:])
	}
	m := fitxerMemoriaJSON{Versio: versioMCP, Entrades: map[string]entradaMemoria{
		"El proyecto de demostración se llama Tramuntana": {
			Clau: "El proyecto de demostración se llama Tramuntana", Valor: "El proyecto de demostración se llama Tramuntana.",
			Autor: autorHuma, Actualitzat: "2026-12-20T00:00:00Z", Versio: 1, SHA256: suma("El proyecto de demostración se llama Tramuntana."), NomesLectura: true,
		},
		"El proyecto de demostración se llama Tramuntana editada": {
			Clau: "El proyecto de demostración se llama Tramuntana editada", Valor: "El proyecto de demostración se llama Tramuntana.",
			Autor: autorHuma, Actualitzat: "2026-12-21T00:00:00Z", Versio: 2, SHA256: suma("El proyecto de demostración se llama Tramuntana."), NomesLectura: true,
		},
		"Pressupost": {
			Clau: "Pressupost", Valor: "1.200 €",
			Autor: autorHuma, Actualitzat: "2026-12-20T00:00:00Z", Versio: 1, SHA256: suma("1.200 €"), NomesLectura: true,
		},
		"Preu real": {
			Clau: "Preu real", Valor: "1.200 €",
			Autor: autorHuma, Actualitzat: "2026-12-20T00:00:00Z", Versio: 1, SHA256: suma("1.200 €"), NomesLectura: true,
		},
		"Nota meva": {
			Clau: "Nota meva", Valor: "El proyecto de demostración se llama Tramuntana.",
			Autor: autorHuma, Actualitzat: "2026-12-20T00:00:00Z", Versio: 1, SHA256: suma("El proyecto de demostración se llama Tramuntana."), NomesLectura: true,
		},
	}}
	raw, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(o.casa, fitxerMemoria), append(raw, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	o.n.treuNotesDemo()
	got, err := (&portaMCP{n: o.n, ambit: organismeInicial}).carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.Entrades["El proyecto de demostración se llama Tramuntana"]; ok {
		t.Fatal("havia de treure la nota demo no editada")
	}
	if _, ok := got.Entrades["Pressupost"]; ok {
		t.Fatal("havia de treure el pressupost demo exacte")
	}
	if _, ok := got.Entrades["El proyecto de demostración se llama Tramuntana editada"]; !ok {
		t.Fatal("una nota editada s'ha de quedar")
	}
	if _, ok := got.Entrades["Preu real"]; !ok {
		t.Fatal("un pressupost real amb una altra clau s'ha de quedar")
	}
	if _, ok := got.Entrades["Nota meva"]; !ok {
		t.Fatal("una nota amb text demo però clau pròpia s'ha de quedar")
	}
}
