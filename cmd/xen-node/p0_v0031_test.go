//go:build !js

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/perimetre"
)

func organismeDe(t *testing.T, r map[string]any, eina string) map[string]any {
	t.Helper()
	o, _ := r["organisme"].(map[string]any)
	if o == nil || o["id"] == nil || o["nom"] == nil || o["estat"] == nil {
		t.Fatalf("%s no torna organisme {id, nom, estat}: %v", eina, r)
	}
	return o
}

// P0-1: les regles humanes que parlen de «passwords» o «tokens» arriben
// intactes; només s'amaguen valors de secrets reals.
func TestP0ReglesHumanesSenseAmagatFals(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/organismes", `{"plantilla_id":"personal-sentinel"}`); code != 200 {
		t.Fatalf("crea sentinel: %d %s", code, body)
	}
	m := o.e.porta("b", true)
	r := m.ok("9x_memoria_llegeix", map[string]any{})
	raw, _ := json.Marshal(r)
	if strings.Contains(string(raw), "[amagat]") {
		t.Fatalf("una regla de sèrie arriba amagada: %s", raw)
	}
	regles, _ := r["regles_humanes"].([]any)
	if len(regles) != 3 {
		t.Fatalf("regles del sentinel: %v", r)
	}
	r0, _ := regles[0].(map[string]any)
	if r0["regla"] != "Never copy passwords, tokens or keys into notes, messages or shared files." || r0["titol"] != "Never share secrets" || r0["read_only"] != true {
		t.Fatalf("regla principal del sentinel: %v", r0)
	}
	// Regla escrita per la persona amb paraules sensibles i una excepció.
	if code, body := o.post("/api/organismes/regles", `{"accio":"crea","titol":"Password hygiene","regla":"Never paste a password, secret or API token in chat.","excepcio":"Unless it is a public credential name"}`); code != 200 {
		t.Fatalf("crea regla: %d %s", code, body)
	}
	r = m.ok("9x_memoria_llegeix", map[string]any{})
	regles, _ = r["regles_humanes"].([]any)
	r3, _ := regles[3].(map[string]any)
	if len(regles) != 4 || r3["regla"] != "Never paste a password, secret or API token in chat." || r3["excepcio"] != "Unless it is a public credential name" || r3["titol"] != "Password hygiene" {
		t.Fatalf("regla humana amb paraules sensibles: %v", regles)
	}

	// Secrets reals escrits directament al registre: s'amaguen en llegir.
	ghp := "ghp_" + "abcdefghijklmnopqrstuvwxyz0123"
	sk := "sk-" + "proj-abcdefghijklmnopqrstuvwxyz"
	reg := `{"versio":1,"actiu_id":"personal-sentinel","organismes":[{"id":"personal-sentinel","nom":"Personal Sentinel","missio":"m","estat":"actiu","plantilla_origen":"personal-sentinel","regles_humanes":[{"id":"r1","regla":"Never copy passwords, tokens or keys into notes, messages or shared files.","actualitzat_el":"2026-12-26T00:00:00Z"},{"id":"r2","titol":"t ` + ghp + `","regla":"clau ` + ghp + `","actualitzat_el":"2026-12-26T00:00:00Z"},{"id":"r3","regla":"usa ` + sk + `","excepcio":"https://usuari:clau@example.com/x","actualitzat_el":"2026-12-26T00:00:00Z"}],"creat_el":"2026-12-26T00:00:00Z","actualitzat_el":"2026-12-26T00:00:00Z"}]}`
	if err := os.WriteFile(filepath.Join(o.casa, fitxerOrganismes), []byte(reg), 0o600); err != nil {
		t.Fatal(err)
	}
	r = m.ok("9x_memoria_llegeix", map[string]any{})
	raw, _ = json.Marshal(r)
	for _, s := range []string{ghp, sk, "usuari:clau"} {
		if strings.Contains(string(raw), s) {
			t.Errorf("secret real %q exposat per MCP: %s", s, raw)
		}
	}
	regles, _ = r["regles_humanes"].([]any)
	if len(regles) != 3 {
		t.Fatalf("regles: %v", r)
	}
	a, _ := regles[0].(map[string]any)
	b, _ := regles[1].(map[string]any)
	c, _ := regles[2].(map[string]any)
	if a["regla"] != "Never copy passwords, tokens or keys into notes, messages or shared files." {
		t.Errorf("regla normal amagada: %v", a)
	}
	if b["regla"] != "[amagat]" || b["titol"] != "[amagat]" {
		t.Errorf("token ghp_ no amagat: %v", b)
	}
	if c["regla"] != "[amagat]" || c["excepcio"] != "[amagat]" {
		t.Errorf("sk- o URL amb credencials no amagat: %v", c)
	}
	// I el panell continua refusant desar un secret real en una regla.
	if code, _ := o.post("/api/organismes/regles", `{"accio":"crea","regla":"x `+sk+`"}`); code != 400 {
		t.Errorf("regla amb sk- acceptada: %d", code)
	}
}

// P0-2: l'organisme inicial neix amb les 2 regles de sèrie, editables i
// esborrables; un registre ja desat no es reescriu.
func TestP0SembraReglesInicial(t *testing.T) {
	o := nouEntornOrg(t)
	_, body := o.get("/api/organismes")
	v := llegeixVistaOrg(t, body)
	rs := v.org(organismeInicial).ReglesHumanes
	if len(rs) != 2 || rs[0].ID != "r1" || rs[1].ID != "r2" ||
		rs[0].Regla != "Before changing or deleting a rule or decision saved in 9xADN, ask me and wait for my answer." ||
		rs[1].Regla != "When you save a note for another assistant, say which assistant wrote it and when." {
		t.Fatalf("sembra de regles: %s", body)
	}
	m := o.e.porta("b", true)
	r := m.ok("9x_memoria_llegeix", map[string]any{})
	if regles, _ := r["regles_humanes"].([]any); len(regles) != 2 {
		t.Fatalf("MCP no veu les regles de sèrie: %v", r)
	}
	// Editables i esborrables per la persona.
	if code, body := o.post("/api/organismes/regles", `{"accio":"edita","id":"r1","regla":"Regla canviada"}`); code != 200 {
		t.Fatalf("edita r1: %d %s", code, body)
	}
	if code, body := o.post("/api/organismes/regles", `{"accio":"esborra","id":"r2"}`); code != 200 {
		t.Fatalf("esborra r2: %d %s", code, body)
	}
	_, body = o.get("/api/organismes")
	v = llegeixVistaOrg(t, body)
	if rs := v.org(organismeInicial).ReglesHumanes; len(rs) != 1 || rs[0].Regla != "Regla canviada" {
		t.Fatalf("regles de sèrie no editables: %s", body)
	}
	// Reobrir el node no torna a sembrar les regles tretes.
	n2, err := obreNode(o.casa, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := n2.carregaOrganismes()
	if err != nil || len(trobaOrganisme(reg, organismeInicial).ReglesHumanes) != 1 {
		t.Fatalf("registre existent reescrit: %v %+v", err, reg)
	}

	// Un registre antic de v0.03.0 sense regles es respecta tal qual.
	o2 := nouEntornOrg(t)
	antic := `{"versio":1,"actiu_id":"multi-llm-context","organismes":[{"id":"multi-llm-context","nom":"Multi-LLM Context","missio":"m","estat":"actiu","plantilla_origen":"multi-llm-context","regles_humanes":[],"creat_el":"2026-12-26T00:00:00Z","actualitzat_el":"2026-12-26T00:00:00Z"}]}`
	ruta := filepath.Join(o2.casa, fitxerOrganismes)
	if err := os.WriteFile(ruta, []byte(antic), 0o600); err != nil {
		t.Fatal(err)
	}
	_, body = o2.get("/api/organismes")
	if rs := llegeixVistaOrg(t, body).org(organismeInicial).ReglesHumanes; len(rs) != 0 {
		t.Fatalf("registre antic amb regles afegides: %s", body)
	}
	o2.post("/api/organismes", `{"nom":"Altre"}`)
	raw, _ := os.ReadFile(ruta)
	var desat registreOrganismes
	if err := json.Unmarshal(raw, &desat); err != nil || len(trobaOrganisme(&desat, organismeInicial).ReglesHumanes) != 0 {
		t.Fatalf("registre antic reescrit amb regles de sèrie: %s", raw)
	}
}

// P0-3: esborrar multi-llm-context treu la seva memòria, historial i
// esborrades; si es torna a crear, comença net.
func TestP0EsborraInicialSenseNotesFantasma(t *testing.T) {
	o := nouEntornOrg(t)
	for _, c := range [][2]string{{"fantasma", "nota antiga"}, {"segona", "una altra"}} {
		if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"`+c[0]+`","valor":"`+c[1]+`"}`); code != 200 {
			t.Fatalf("crea nota: %d %s", code, body)
		}
	}
	if code, body := o.post("/api/memoria", `{"accio":"edita","clau":"fantasma","valor":"nota antiga v2"}`); code != 200 {
		t.Fatalf("edita nota: %d %s", code, body)
	}
	if code, body := o.post("/api/memoria", `{"accio":"esborra","clau":"segona"}`); code != 200 {
		t.Fatalf("esborra nota: %d %s", code, body)
	}
	fitxers := []string{fitxerMemoria, fitxerHistorial, fitxerEsborrades}
	presents := 0
	for _, f := range fitxers {
		if _, err := os.Lstat(filepath.Join(o.casa, f)); err == nil {
			presents++
		}
	}
	if presents == 0 {
		t.Fatal("cap fitxer de memòria creat")
	}
	o.post("/api/organismes", `{"plantilla_id":"project-guardian"}`)
	if code, body := o.post("/api/organismes/elimina", `{"id":"multi-llm-context"}`); code != 200 {
		t.Fatalf("esborra inicial: %d %s", code, body)
	}
	for _, f := range fitxers {
		if _, err := os.Lstat(filepath.Join(o.casa, f)); !os.IsNotExist(err) {
			t.Errorf("%s continua després d'esborrar multi-llm-context: %v", f, err)
		}
	}
	// La sincronització no ha de fer reaparèixer la memòria esborrada.
	est, err := perimetre.NouEstat(o.n.cfg.Propietari, perimetre.Pressupost{})
	if err != nil {
		t.Fatal(err)
	}
	est.MemoriaMCP = map[string]perimetre.MemoriaMCP{
		"fantasma": {Clau: "fantasma", Valor: "nota antiga v2", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-26T00:00:00Z", Versio: 2},
	}
	if imp, _, _, err := o.n.sincronitzaMCP(est); err != nil || imp != 0 {
		t.Fatalf("sync amb inicial esborrat: %d %v", imp, err)
	}
	if _, err := os.Lstat(filepath.Join(o.casa, fitxerMemoria)); !os.IsNotExist(err) {
		t.Errorf("la sincronització ha recreat memoria.json d'un organisme esborrat")
	}
	// Tornar a crear-lo: net.
	code, body := o.post("/api/organismes", `{"plantilla_id":"multi-llm-context"}`)
	v := llegeixVistaOrg(t, body)
	if code != 200 || v.ID != organismeInicial {
		t.Fatalf("recrea inicial: %d %s", code, body)
	}
	_, body = o.get("/api/memoria")
	if strings.Contains(body, "fantasma") || strings.Contains(body, "segona") {
		t.Fatalf("notes fantasma en recrear l'inicial: %s", body)
	}
	_, body = o.get("/api/memoria/historial")
	if strings.Contains(body, "segona") || strings.Contains(body, "fantasma") {
		t.Fatalf("historial fantasma en recrear l'inicial: %s", body)
	}
}

func TestP0EsborraInicialNoSegueixEnllacos(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("els enllaços simbòlics requereixen privilegis a Windows")
	}
	o := nouEntornOrg(t)
	fora := filepath.Join(t.TempDir(), "fora.json")
	if err := os.WriteFile(fora, []byte(`{"entrades":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fora, filepath.Join(o.casa, fitxerMemoria)); err != nil {
		t.Fatal(err)
	}
	o.post("/api/organismes", `{"nom":"Altre"}`)
	if code, body := o.post("/api/organismes/elimina", `{"id":"multi-llm-context"}`); code != 200 {
		t.Fatalf("esborra inicial: %d %s", code, body)
	}
	if _, err := os.Lstat(fora); err != nil {
		t.Errorf("s'ha esborrat el destí d'un enllaç: %v", err)
	}
	if fi, err := os.Lstat(filepath.Join(o.casa, fitxerMemoria)); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("l'enllaç simbòlic s'ha tocat: %v", err)
	}
}

// P0-4: totes les eines MCP de treball tornen l'organisme actiu.
func TestP0OrganismeATotesLesRespostesMCP(t *testing.T) {
	o := nouEntornOrg(t)
	o.post("/api/organismes", `{"plantilla_id":"project-guardian"}`)
	m := o.e.porta("b", true)
	comprova := func(eina string, r map[string]any, estat string) {
		org := organismeDe(t, r, eina)
		if org["id"] != "project-guardian" || org["nom"] != "Project / Client Guardian" || org["estat"] != estat {
			t.Errorf("%s: organisme %v", eina, org)
		}
	}
	comprova("9x_estat", m.ok("9x_estat", nil), "actiu")
	comprova("9x_memoria_llegeix", m.ok("9x_memoria_llegeix", map[string]any{}), "actiu")
	comprova("9x_memoria_desa", m.ok("9x_memoria_desa", map[string]any{"clau": "a", "valor": "b", "agent": "claude"}), "actiu")
	l := m.ok("9x_intent_reclama", map[string]any{"recurs": "f.txt", "agent": "claude", "proposit": "editar"})
	comprova("9x_intent_reclama", l, "actiu")
	tok, _ := l["token"].(string)
	conf := m.ok("9x_intent_reclama", map[string]any{"recurs": "f.txt", "agent": "grok", "proposit": "editar"})
	if conf["conflicte"] != true {
		t.Fatalf("conflicte esperat: %v", conf)
	}
	comprova("9x_intent_reclama (conflicte)", conf, "actiu")
	noHi := m.ok("9x_intent_allibera", map[string]any{"recurs": "no-hi", "agent": "claude"})
	comprova("9x_intent_allibera (no trobat)", noHi, "actiu")
	comprova("9x_intent_allibera", m.ok("9x_intent_allibera", map[string]any{"recurs": "f.txt", "agent": "claude", "token": tok}), "actiu")
	comprova("9x_accio_proposa", m.ok("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "escriure", "resum": "canvi"}), "actiu")

	if code, _ := o.post("/api/organismes/estat", `{"id":"project-guardian","estat":"pausat"}`); code != 200 {
		t.Fatal("pausa")
	}
	comprova("9x_estat (pausat)", m.ok("9x_estat", nil), "pausat")
}

// P0-6: alliberar un lease i la sincronització respecten pausa/hibernació.
func TestP0AlliberaISyncRespectenPausa(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	l := m.ok("9x_intent_reclama", map[string]any{"recurs": "f.txt", "agent": "claude", "proposit": "editar"})
	tok, _ := l["token"].(string)
	for _, estat := range []string{"pausat", "hibernat"} {
		if code, _ := o.post("/api/organismes/estat", `{"id":"multi-llm-context","estat":"`+estat+`"}`); code != 200 {
			t.Fatal("estat")
		}
		res, isErr, raw := m.crida("9x_intent_allibera", map[string]any{"recurs": "f.txt", "agent": "claude", "token": tok})
		if !isErr || res["error"] != errOrganismeAturat {
			t.Errorf("9x_intent_allibera amb organisme %s: %s", estat, raw)
		}
		f, err := m.p.carregaLeases()
		if err != nil || f.Leases["f.txt"].Agent != "claude" {
			t.Errorf("el lease s'ha alliberat amb organisme %s: %v %+v", estat, err, f)
		}
	}
	o.post("/api/organismes/estat", `{"id":"multi-llm-context","estat":"actiu"}`)
	m.ok("9x_intent_allibera", map[string]any{"recurs": "f.txt", "agent": "claude", "token": tok})

	// Sincronització: amb l'inicial pausat/hibernat, memoria.json no canvia.
	m.ok("9x_memoria_desa", map[string]any{"clau": "local", "valor": "v", "agent": "claude"})
	ruta := filepath.Join(o.casa, fitxerMemoria)
	for _, estat := range []string{"pausat", "hibernat"} {
		o.post("/api/organismes/estat", `{"id":"multi-llm-context","estat":"`+estat+`"}`)
		abans, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		est, err := perimetre.NouEstat(o.n.cfg.Propietari, perimetre.Pressupost{})
		if err != nil {
			t.Fatal(err)
		}
		est.MemoriaMCP = map[string]perimetre.MemoriaMCP{
			"remota-" + estat: {Clau: "remota-" + estat, Valor: "del parell", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-26T00:00:00Z", Versio: 1},
		}
		imp, _, _, err := o.n.sincronitzaMCP(est)
		if err != nil || imp != 0 {
			t.Fatalf("sync amb %s: %d %v", estat, imp, err)
		}
		despres, _ := os.ReadFile(ruta)
		if string(abans) != string(despres) {
			t.Errorf("memoria.json ha canviat amb l'inicial %s", estat)
		}
		if _, ok := est.MemoriaMCP["local"]; !ok {
			t.Errorf("la memòria publicada a la colònia s'ha perdut amb l'inicial %s", estat)
		}
	}
	o.post("/api/organismes/estat", `{"id":"multi-llm-context","estat":"actiu"}`)
	est, _ := perimetre.NouEstat(o.n.cfg.Propietari, perimetre.Pressupost{})
	est.MemoriaMCP = map[string]perimetre.MemoriaMCP{
		"remota": {Clau: "remota", Valor: "del parell", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-26T00:00:00Z", Versio: 1},
	}
	if imp, _, _, err := o.n.sincronitzaMCP(est); err != nil || imp != 1 {
		t.Fatalf("sync amb actiu: %d %v", imp, err)
	}
	_ = context.Background()
}
