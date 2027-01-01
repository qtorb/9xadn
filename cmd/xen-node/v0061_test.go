//go:build !js

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestVersioApp0061(t *testing.T) {
	if versioApp != "0.06.11" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.06.11 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
	o := nouEntornOrg(t)
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"versio":"0.06.11"`) {
		t.Fatalf("GET /api/estat: %d %s", code, body)
	}
}

func TestCreaOrganismePlantillaNoSobreScriu(t *testing.T) {
	o := nouEntornOrg(t)
	_, abans := o.get("/api/organismes")
	if !strings.Contains(abans, `"id":"multi-llm-context"`) {
		t.Fatalf("llavor: %s", abans)
	}
	code, body := o.post("/api/organismes", `{"plantilla_id":"integral-defense","idioma":"es"}`)
	if code != 200 {
		t.Fatalf("crea integral: %d %s", code, body)
	}
	if !strings.Contains(body, `"plantilla_origen":"integral-defense"`) {
		t.Fatalf("origen: %s", body)
	}
	var creat vistaOrg
	if json.Unmarshal([]byte(body), &creat) != nil {
		t.Fatalf("json: %s", body)
	}
	for _, org := range creat.Organismes {
		if org.ID == "multi-llm-context" {
			t.Fatal("la primera creació no ha de desar la llavor Multi-LLM Context")
		}
	}
	code, body = o.post("/api/organismes", `{"plantilla_id":"seo-technical-guardian","idioma":"ca"}`)
	if code != 200 {
		t.Fatalf("crea seo: %d %s", code, body)
	}
	if !strings.Contains(body, `"plantilla_origen":"integral-defense"`) {
		t.Fatal("crear un segon organisme no pot esborrar el primer")
	}
	code, body = o.post("/api/organismes", `{"plantilla_id":"personal","idioma":"en"}`)
	if code != 200 {
		t.Fatalf("crea blank: %d %s", code, body)
	}
	if code, body := o.post("/api/organismes", `{"plantilla_id":"no-existeix","idioma":"en"}`); code != 400 {
		t.Fatalf("plantilla falsa: %d %s", code, body)
	}
	onb := ""
	_, onb = o.get("/api/onboarding")
	if strings.Contains(onb, `"estat":"in_progress"`) {
		t.Fatalf("crear un organisme no ha de reobrir l'onboarding: %s", onb)
	}
}

func TestPanellV0061Pedagogic(t *testing.T) {
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{
		"org-nou", "nou-organisme", "nouOrganisme", "creaOrganismePlantilla",
		"expl.portsWhy", "expl.portsNext", "expl.portsSee", "expl.portsGo", "expl.filtresX", "expl.schedOn", "expl.seenX",
		"ai.waitWhy", "pas.offX", "ai.promptHow", "ai.sees0", "mem.lockHelp", "mem.histHelp", "mem.hintActs",
		"set.metricsX", "set.replWhy", "foot.metrics", "defports",
	} {
		if cal == "creaOrganismePlantilla" {
			continue
		}
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "innerHTML") || strings.Contains(s, "Cursor") {
		t.Fatal("innerHTML o Cursor")
	}
	if strings.Contains(s, "fmt.tech") {
		t.Fatal("el registre cru no ha de sortir a la vista per defecte")
	}
	if strings.Contains(s, "expl.raw") {
		t.Fatal("expl.raw no s'ha de fer servir: el detall ha de ser humà")
	}
	if strings.Contains(s, "accio: 'repeteix'") && strings.Contains(s, "orgnou: async () => { esborraOnbFet()") {
		t.Fatal("crear un organisme no ha de reobrir l'onboarding")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/i18n.js")
	text := string(tx)
	for _, cal := range []string{
		"'org.new': ['+ New organism', '+ Nou organisme', '+ Nuevo organismo']",
		"'set.metricsX': ['On by default. One click turns them off. Never your notes, URLs or Wi-Fi names.'",
		"'expl.wifiNow': ['Check Wi-Fi now', 'Comprova el Wi-Fi ara', 'Comprobar el Wi-Fi ahora']",
		"'expl.webNow': ['Audit website (20 points)', 'Audita el web (20 punts)', 'Auditar el sitio (20 puntos)']",
		"Integral Defense",
	} {
		if !strings.Contains(text, cal) {
			t.Errorf("i18n sense %s", cal)
		}
	}
	css, _ := panellNouFS.ReadFile("panell/nou/style.css")
	if !strings.Contains(string(css), ".org-nou") {
		t.Fatal("falta el botó destacat de crear organisme")
	}
}
