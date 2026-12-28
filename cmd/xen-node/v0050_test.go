//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestVersioApp0050(t *testing.T) {
	if versioApp != "0.05.0" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.05.0 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
	o := nouEntornOrg(t)
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"versio":"0.05.0"`) {
		t.Fatalf("GET /api/estat: %d %s", code, body)
	}
}

func TestOnboardingTresPassosISkip(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/onboarding")
	if code != 200 || !strings.Contains(body, `"pas":"organisme"`) || !strings.Contains(body, `"obrir":"onboarding"`) {
		t.Fatalf("fresh: %d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"crea","plantilla":"multi-llm-context","idioma":"en","sense_web":true}`); code != 200 {
		t.Fatalf("crea multi: %d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"pas","pas":"prova_ia","idioma":"en"}`); code != 200 {
		t.Fatalf("pas 2: %d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"pas","pas":"explora","idioma":"en"}`); code != 200 {
		t.Fatalf("pas 3: %d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"completa"}`); code != 200 {
		t.Fatalf("completa: %d %s", code, body)
	}
	_, body = o.get("/api/onboarding")
	if !strings.Contains(body, `"estat":"completed"`) || !strings.Contains(body, `"obrir":"inici"`) {
		t.Fatalf("completat: %s", body)
	}

	o2 := nouEntornOrg(t)
	if code, body := o2.post("/api/onboarding", `{"accio":"salta"}`); code != 200 {
		t.Fatalf("salta: %d %s", code, body)
	}
	reg, err := o2.n.carregaOrganismes()
	if err != nil || len(reg.Organismes) != 1 || reg.Organismes[0].Nom != "Multi-LLM Context" {
		t.Fatalf("salta ha de desar Multi-LLM Context: %+v %v", reg, err)
	}
}

func TestOnboardingCreaDefensaIAdsSenseDomini(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/onboarding", `{"accio":"crea","plantilla":"digital-defense-explorer","idioma":"ca","sense_web":true}`); code != 200 {
		t.Fatalf("defensa: %d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"repeteix"}`); code != 200 {
		t.Fatalf("repeteix: %d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"crea","plantilla":"google-ads-performance","idioma":"es","sense_web":true}`); code != 200 {
		t.Fatalf("ads: %d %s", code, body)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil || len(reg.Organismes) != 2 {
		t.Fatalf("organismes: %+v %v", reg, err)
	}
}

func TestPanellV0050UINeta(t *testing.T) {
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{"ob.s1", "ob.s2", "ob.s3", "ob.promptRead", "ob.waitRead", "ob.readOk", "home.recentMem", "home.pending", "9xadn_onboarding_completed", "set.ais", "set.repl", "Grok Build", "prova_ia"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "NAV_ORG") || strings.Contains(s, "nav.groupOrg") || strings.Contains(s, "cartesResum()") && strings.Contains(s, "calma && !S.wsBuit ? cartesResum()") {
		t.Error("la barra o l'inici encara tenen el disseny anterior")
	}
	if strings.Contains(s, "Cursor") {
		t.Error("Cursor")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/textos.js")
	text := string(tx)
	for _, cal := range []string{
		"'ob.s1': ['Choose what your organism watches'",
		"'ob.s2': ['Try it with Claude or Grok Build'",
		"'ob.s3': ['Run your first exploration'",
		"'nav.settings': ['Settings', 'Ajustos', 'Ajustes']",
		"'ob.skipTop': ['Skip', 'Salta', 'Saltar']",
		"Read my 9xADN organism and tell me what active rules and notes I have.",
	} {
		if !strings.Contains(text, cal) {
			t.Errorf("textos sense %s", cal)
		}
	}
	css, _ := panellNouFS.ReadFile("panell/nou/afegits.css")
	if !strings.Contains(string(css), "216px") || !strings.Contains(string(css), "max-width: 680px") || !strings.Contains(string(css), "520px") {
		t.Fatal("falten mides de la UI neta")
	}
}
