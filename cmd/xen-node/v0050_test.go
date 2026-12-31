//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestVersioApp0050(t *testing.T) {
	if versioApp != "0.06.7" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.06.7 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
	o := nouEntornOrg(t)
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"versio":"0.06.7"`) {
		t.Fatalf("GET /api/estat: %d %s", code, body)
	}
}

func TestOnboardingTresPassosISkip(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/onboarding")
	if code != 200 || !strings.Contains(body, `"pas":"organisme"`) || !strings.Contains(body, `"obrir":"inici"`) {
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
	if err != nil || len(reg.Organismes) != 1 || reg.Organismes[0].Nom != "Shared memory" {
		t.Fatalf("salta ha de desar Shared memory: %+v %v", reg, err)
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
	for _, cal := range []string{"ob.s1", "ob.s2", "ob.s3", "ob.promptRead", "ob.waitRead", "ob.readOk", "home.recentMem", "home.pending", "9xadn_onboarding_completed", "set.repl", "Grok Build", "prova_ia", "FORMAT.esEvidencia", "nav.ai", "tiraPassos", "pas-bloc"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "stepperOnb") || strings.Contains(s, "pasos-ll") {
		t.Error("la guia encara té la tira antiga de tres passos")
	}
	if strings.Contains(s, "NAV_ORG") || strings.Contains(s, "nav.groupOrg") || strings.Contains(s, "innerHTML") {
		t.Error("la barra o l'inici encara tenen el disseny anterior")
	}
	if strings.Contains(s, "Cursor") {
		t.Error("Cursor")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/i18n.js")
	text := string(tx)
	for _, cal := range []string{
		"'ob.s1': ['What do you want your organism to do?'",
		"'ob.s2': ['Try it with Claude or Grok Build'",
		"'ob.s3': ['Optional first check'",
		"'nav.settings': ['Settings', 'Ajustos', 'Ajustes']",
		"'nav.ai': ['Your AIs', 'Les teves IA', 'Tus IA']",
		"'ob.skipTop': ['Skip', 'Salta', 'Saltar']",
		"Read my 9xADN organism and tell me what active rules and notes I have.",
		"Ask before changing a saved rule",
		"'ob.st1': ['Organism', 'Organisme', 'Organismo']",
		"'ob.st2': ['Connect AI', 'Connectar IA', 'Conectar IA']",
	} {
		if !strings.Contains(text, cal) {
			t.Errorf("i18n sense %s", cal)
		}
	}
	css, _ := panellNouFS.ReadFile("panell/nou/style.css")
	if !strings.Contains(string(css), "228px") || !strings.Contains(string(css), "max-width: 920px") || !strings.Contains(string(css), "560px") || !strings.Contains(string(css), "padding: 20px") {
		t.Fatal("falten mides de la UI neta")
	}
	fmtJS, _ := panellNouFS.ReadFile("panell/nou/format.js")
	if !strings.Contains(string(fmtJS), "wifi-local") || !strings.Contains(string(fmtJS), "esEvidencia") {
		t.Fatal("format.js no parseja l'evidència")
	}
	if !strings.Contains(s, "Number(x.canvis_pendents) > 0") {
		t.Fatal("Marcar como visto només ha de sortir amb canvis pendents")
	}
	if strings.Contains(text, "Device replication (Ed25519)") || strings.Contains(text, "Réplica entre dispositivos (Ed25519)") {
		t.Fatal("el títol de la targeta de rèplica no ha de portar Ed25519")
	}
}

func TestReobreOnboardingAmbDadesUsades(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"nota","valor":"ja hi ha activitat"}`); code != 200 {
		t.Fatalf("nota: %d %s", code, body)
	}
	v := o.n.vistaOnboarding(o.e.bustia)
	if !v.DadesUsades || v.Obrir != "inici" {
		t.Fatalf("havia de ser usuari amb dades: %+v", v)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"repeteix"}`); code != 200 {
		t.Fatalf("repeteix: %d %s", code, body)
	}
	_, body := o.get("/api/onboarding")
	if !strings.Contains(body, `"obrir":"onboarding"`) || !strings.Contains(body, `"pas":"organisme"`) || !strings.Contains(body, `"estat":"in_progress"`) {
		t.Fatalf("reobrir: %s", body)
	}
	app, _ := panellNouFS.ReadFile("panell/nou/app.js")
	s := string(app)
	if strings.Contains(s, "dades_usades)) desaOnbFet()") {
		t.Fatal("dades_usades no pot marcar la guia com a feta")
	}
	for _, cal := range []string{"enOnboarding()", "obPas = 'organisme'", "primera-vegada"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
}

func TestPas2NoSurtQuanHiHaLectura(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/onboarding", `{"accio":"crea","plantilla":"multi-llm-context","idioma":"en","sense_web":true}`); code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"pas","pas":"prova_ia","idioma":"en"}`); code != 200 {
		t.Fatalf("pas: %d %s", code, body)
	}
	raw := []byte(`{"versio":1,"clients":{"claude":{"client":"claude","metode":"tools/call","eina":"9x_memoria_llegeix","quan":"2026-12-28T12:00:00Z","ultima_lectura_memoria":"2026-12-28T12:00:00Z"}}}` + "\n")
	if err := escriuPrivat(o.casa, fitxerActivitatMCP, raw); err != nil {
		t.Fatal(err)
	}
	v := o.n.vistaOnboarding(o.e.bustia)
	if !v.DadesUsades || v.Obrir != "onboarding" || v.Pas != pasProvaIA {
		t.Fatalf("la lectura no pot tancar la guia: %+v", v)
	}
	app, _ := panellNouFS.ReadFile("panell/nou/app.js")
	s := string(app)
	if !strings.Contains(s, "obPas === 'prova_ia'") && !strings.Contains(s, "'prova_ia'") {
		t.Fatal("el pas 2 ha de restar prova_ia")
	}
	if !strings.Contains(s, "✓ ") || !strings.Contains(s, "ob.readOk") {
		t.Fatal("el pas 2 ha de mostrar el vistiplau de lectura")
	}
	if !strings.Contains(s, "obpas3") {
		t.Fatal("Continue ha de portar al pas 3")
	}
}

func TestExploraOrganismeFrescSense400(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/onboarding", `{"accio":"crea","plantilla":"multi-llm-context","idioma":"en","sense_web":true}`); code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	if code, body := o.post("/api/explora", `{}`); code != 400 {
		t.Fatalf("un organisme fresc encara no pot explorar: %d %s", code, body)
	}
	code, body := o.get("/api/explora")
	if code != 200 || !strings.Contains(body, `"llest":false`) {
		t.Fatalf("vista: %d %s", code, body)
	}
	if code, body := o.post("/api/explora/prepara", `{}`); code != 200 || !strings.Contains(body, `"llest":true`) {
		t.Fatalf("prepara: %d %s", code, body)
	}
	if code, body := o.post("/api/explora", `{}`); code != 200 {
		t.Fatalf("explora després de prepara: %d %s", code, body)
	}
	app, _ := panellNouFS.ReadFile("panell/nou/app.js")
	s := string(app)
	for _, cal := range []string{"explLlest()", "/api/explora/prepara", "explwifi", "ves('explora')"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
}

func TestPanellOnboardingLlenguaIAjustosNets(t *testing.T) {
	app, _ := panellNouFS.ReadFile("panell/nou/app.js")
	s := string(app)
	if !strings.Contains(s, "lang-q") || !strings.Contains(s, "l.toUpperCase()") {
		t.Fatal("falta el selector EN CA ES a l'onboarding")
	}
	if strings.Contains(s, "opc(t('set.lang')") || strings.Contains(s, "opc(t('set.redo')") {
		t.Fatal("Application encara duplica idioma o la guia")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/i18n.js")
	if strings.Contains(string(tx), "Language, metrics and closing 9xADN") {
		t.Fatal("el resum d'Application encara parla de mètriques")
	}
	if strings.Contains(string(app), "opc(t('set.lang')") {
		t.Fatal("Application encara duplica idioma")
	}
}
