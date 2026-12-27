//go:build !js

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/mcp"
)

// v0.04.3 PR 1 (motor): el que escriu la persona, només ho canvia la persona.
func TestNotaDeLaPersonaProtegidaPerDefecte(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	c := e.porta("a", true)

	// crea sense nomes_lectura → protegida; una IA no la pot canviar.
	if code, body := postMemoria(cp, `{"accio":"crea","clau":"persona/pressupost","valor":"1.200 €"}`); code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	n := notesDe(t, func() string { _, b := cp.fes("GET", "/api/memoria", "", "", "same-origin", "", ""); return b }())["persona/pressupost"]
	if !n.NomesLectura {
		t.Fatalf("crea sense nomes_lectura ha de quedar protegida: %+v", n)
	}
	m, isErr, raw := c.crida("9x_memoria_desa", map[string]any{"clau": "persona/pressupost", "valor": "9.999 €", "agent": "claude"})
	if !isErr || m["error"] != errNomesLectura {
		t.Fatalf("la IA ha pogut canviar una nota de la persona: %s", raw)
	}
	despres := notesDe(t, func() string { _, b := cp.fes("GET", "/api/memoria", "", "", "same-origin", "", ""); return b }())["persona/pressupost"]
	if despres.Valor != "1.200 €" || despres.Versio != n.Versio {
		t.Fatalf("text o versió canviats: %+v", despres)
	}

	// crea amb false explícit → la IA la pot canviar.
	if code, body := postMemoria(cp, `{"accio":"crea","clau":"persona/lliure","valor":"esborrany","nomes_lectura":false}`); code != 200 {
		t.Fatalf("crea false: %d %s", code, body)
	}
	c.ok("9x_memoria_desa", map[string]any{"clau": "persona/lliure", "valor": "canviat per la IA", "agent": "claude"})

	// edita amb un valor nou i sense nomes_lectura → protegida.
	code, body := postMemoria(cp, `{"accio":"edita","clau":"persona/lliure","valor":"revisat per la persona"}`)
	if code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	if n := notesDe(t, body)["persona/lliure"]; !n.NomesLectura || n.Valor != "revisat per la persona" {
		t.Fatalf("editar el text sense nomes_lectura ha de protegir: %+v", n)
	}
	if _, isErr, raw := c.crida("9x_memoria_desa", map[string]any{"clau": "persona/lliure", "valor": "IA", "agent": "claude"}); !isErr || !strings.Contains(raw, "només lectura") {
		t.Fatalf("la IA ha pogut canviar la nota editada per la persona: %s", raw)
	}

	// edita sense canviar el text → la protecció no es toca.
	postMemoria(cp, `{"accio":"edita","clau":"persona/lliure","nomes_lectura":false}`)
	if code, body := postMemoria(cp, `{"accio":"edita","clau":"persona/lliure","valor":"revisat per la persona"}`); code != 200 || notesDe(t, body)["persona/lliure"].NomesLectura {
		t.Fatalf("editar sense canviar el text ha tocat la protecció: %d %s", code, body)
	}
	if code, body := postMemoria(cp, `{"accio":"edita","clau":"persona/lliure","projecte":"Tramuntana"}`); code != 200 || notesDe(t, body)["persona/lliure"].NomesLectura {
		t.Fatalf("editar només el projecte ha tocat la protecció: %d %s", code, body)
	}
	// Valor explícit: es respecta encara que canviï el text.
	if code, body := postMemoria(cp, `{"accio":"edita","clau":"persona/pressupost","valor":"1.300 €","nomes_lectura":false}`); code != 200 || notesDe(t, body)["persona/pressupost"].NomesLectura {
		t.Fatalf("false explícit no respectat: %d %s", code, body)
	}
}

// El panell actual marca per defecte la protecció en crear una nota nova.
func TestPanellCasellesProteccioPerDefecte(t *testing.T) {
	js, err := os.ReadFile(filepath.Join("panell", "panell.js"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(js)
	for _, cal := range []string{
		`chk.id = "nota-nomes-lectura";
  chk.checked = nota ? !!nota.nomes_lectura : true;`,
		`chk.id = "criteri-nomes-lectura";
  chk.checked = nota ? !!nota.nomes_lectura : true;`,
		`protegeix: protegeix === undefined ? true : !!protegeix`,
		`protegeix: nota ? !!nota.nomes_lectura : true`,
		`let onbNota = { titol: "", valor: "", protegeix: true };`,
	} {
		if !strings.Contains(s, cal) {
			t.Errorf("panell.js no té la protecció per defecte: %q", cal)
		}
	}
	if strings.Contains(s, "protegeix: false") {
		t.Error("panell.js encara deixa una nota nova sense protecció per defecte")
	}
}

func TestClientDeNomReconeixGrok(t *testing.T) {
	for nom, vol := range map[string]string{
		"grok-shell":       "cursor",
		"Grok Build":       "cursor",
		"cursor-vscode":    "cursor",
		"Claude Desktop":   "claude",
		"un-client-lliure": "desconegut",
		"":                 "",
	} {
		if got := clientDeNom(nom); got != vol {
			t.Errorf("clientDeNom(%q) = %q, vol %q", nom, got, vol)
		}
	}
}

// Els límits de Grok Build també s'apliquen a un client que es presenta com a grok-shell.
func TestLimitsGrokBuildAmbGrokShell(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "a", "valor": "core", "agent": "claude"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "b", "valor": "arxiu", "agent": "claude", "tier": "archive"})
	if code, body := desaAcces(t, o, organismeInicial, map[string]any{"grok-build": map[string]any{"nivell_maxim": "core"}}); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	iniciaAssistent(m.p, "grok-shell")
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})); k != "a" {
		t.Fatalf("grok-shell sense els límits de Grok Build: %s", k)
	}
	// I l'activitat de grok-shell s'atribueix a «cursor».
	obs := &portaObservada{p: m.p}
	obs.MCPInicialitzat(json.RawMessage(`{"name":"grok-shell"}`))
	obs.Call(context.Background(), "9x_memoria_llegeix", nil)
	if a := m.p.carregaActivitat(); a.Clients["cursor"].UltimaLecturaMemoria == "" {
		t.Fatalf("grok-shell no s'ha atribuït a cursor: %+v", a.Clients)
	}
}

func TestLecturaNomesReglesCompta(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	claude := &portaObservada{p: c.p}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"claude-ai"}`))
	// Organisme inicial: regles de sèrie, cap nota.
	r := claude.Call(context.Background(), "9x_memoria_llegeix", nil)
	if r.Error || !lecturaMemoriaCorrecta("9x_memoria_llegeix", r) {
		t.Fatalf("1 regla + 0 notes ha de comptar: %+v", r)
	}
	if a := c.p.carregaActivitat(); a.Clients["claude"].UltimaLecturaMemoria == "" {
		t.Fatal("1 regla + 0 notes no ha actualitzat ultima_lectura_memoria")
	}
	if lecturaMemoriaCorrecta("9x_memoria_llegeix", mcp.Result{Error: true, Valor: map[string]any{"total": 3, "regles_humanes": []any{1}}}) {
		t.Fatal("una crida amb error no ha de comptar")
	}
	if lecturaMemoriaCorrecta("9x_estat", mcp.Result{Valor: map[string]any{"total": 3}}) {
		t.Fatal("una altra eina no ha de comptar")
	}
	if lecturaMemoriaCorrecta("9x_memoria_llegeix", mcp.Result{Valor: map[string]any{"total": 0, "regles_humanes": []reglaLlegida{}}}) {
		t.Fatal("0 regles + 0 notes no ha de comptar")
	}
	if !lecturaMemoriaCorrecta("9x_memoria_llegeix", mcp.Result{Valor: map[string]any{"total": 2}}) {
		t.Fatal("notes sense regles han de comptar")
	}
}

func estatClientMCPTest(t *testing.T, cp client, id string) string {
	t.Helper()
	code, body := cp.fes("GET", "/api/mcp/clients", "", "", "same-origin", "", "")
	if code != 200 {
		t.Fatalf("clients: %d %s", code, body)
	}
	var r struct {
		Clients []struct {
			ID    string `json:"id"`
			Estat string `json:"estat"`
		} `json:"clients"`
	}
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Clients {
		if c.ID == id {
			return c.Estat
		}
	}
	t.Fatalf("client %s no trobat: %s", id, body)
	return ""
}

func TestVerificadaNomesAmbLecturaDespresDeConnectar(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	e := nouEntorn(t)
	e.dos()
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	n, err := obreNode(e.casa("a"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	claude := &portaObservada{p: &portaMCP{n: n, bustia: e.bustia}}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"grok-shell"}`))
	post := func(accio string) {
		code, body := cp.fes("POST", "/api/mcp/"+accio, "", "http://"+cp.host, "same-origin", "application/json", `{"client":"cursor"}`)
		if code != 200 {
			t.Fatalf("%s: %d %s", accio, code, body)
		}
	}
	pausa := func() { time.Sleep(1100 * time.Millisecond) }

	post("connecta")
	if s := estatClientMCPTest(t, cp, "cursor"); s != "configurat" {
		t.Fatalf("després de connectar: %s", s)
	}
	pausa()
	claude.Call(context.Background(), "9x_estat", nil)
	if s := estatClientMCPTest(t, cp, "cursor"); s != "configurat" {
		t.Fatalf("activitat sense lectura ha de quedar configurat: %s", s)
	}
	claude.Call(context.Background(), "9x_memoria_llegeix", nil)
	if s := estatClientMCPTest(t, cp, "cursor"); s != "verificada" {
		t.Fatalf("lectura després de connectar: %s", s)
	}
	pausa()
	post("desconnecta")
	pausa()
	post("connecta")
	if s := estatClientMCPTest(t, cp, "cursor"); s != "configurat" {
		t.Fatalf("reconnectar ha de tornar a configurat fins a la lectura següent: %s", s)
	}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"grok-shell"}`))
	if s := estatClientMCPTest(t, cp, "cursor"); s != "configurat" {
		t.Fatalf("initialize després de reconnectar: %s", s)
	}
	pausa()
	claude.Call(context.Background(), "9x_memoria_llegeix", nil)
	if s := estatClientMCPTest(t, cp, "cursor"); s != "verificada" {
		t.Fatalf("lectura després de reconnectar: %s", s)
	}
	raw, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerActivitatMCP))
	if strings.Contains(string(raw), "grok-shell") {
		t.Fatalf("nom lliure desat: %s", raw)
	}
}

func TestActivitatAntigaSenseConnectatElConservaVerificada(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	e := nouEntorn(t)
	e.dos()
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	if code, body := postConnecta(cp, `{"client":"cursor"}`); code != 200 {
		t.Fatalf("connecta: %d %s", code, body)
	}
	// Fitxer antic: lectura registrada, sense connectat_el.
	vell := `{"versio":` + jsonNum(versioMCP) + `,
	  "clients":{"cursor":{"client":"cursor","metode":"tools/call","eina":"9x_memoria_llegeix","quan":"2026-12-20T10:00:00Z","ultima_lectura_memoria":"2026-12-20T10:00:00Z"}}}`
	if err := os.WriteFile(filepath.Join(e.casa("a"), fitxerActivitatMCP), []byte(vell), 0o600); err != nil {
		t.Fatal(err)
	}
	if s := estatClientMCPTest(t, cp, "cursor"); s != "verificada" {
		t.Fatalf("instal·lació antiga ha perdut verificada: %s", s)
	}
	// Amb activitat però sense lectura: configurat.
	vell = `{"versio":` + jsonNum(versioMCP) + `,
	  "clients":{"cursor":{"client":"cursor","metode":"initialize","quan":"2026-12-20T10:00:00Z"}}}`
	if err := os.WriteFile(filepath.Join(e.casa("a"), fitxerActivitatMCP), []byte(vell), 0o600); err != nil {
		t.Fatal(err)
	}
	if s := estatClientMCPTest(t, cp, "cursor"); s != "configurat" {
		t.Fatalf("activitat sense lectura antiga: %s", s)
	}
}

func jsonNum(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestLecturesSenseLimitsAlLedgerFitades(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	secret := "Nota privada Tramuntana 1.200 €"
	c.ok("9x_memoria_desa", map[string]any{"clau": "projecte/demo", "valor": secret, "agent": "huma"})
	claude := &portaObservada{p: c.p}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"Claude Desktop secret-lliure"}`))
	for i := 0; i < 12; i++ {
		claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(`{"cerca":"Tramuntana"}`))
	}
	f, err := c.p.n.carregaHarness()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, d := range f.Decisions {
		if d.Regla == reglaLecturaSenseLimits {
			n++
			if d.Agent != "claude" || d.Detall != "" || d.OrganismeID != organismeInicial {
				t.Errorf("entrada de lectura: %+v", d)
			}
		}
	}
	if n != 1 {
		t.Fatalf("12 lectures han deixat %d entrades, vol 1", n)
	}
	raw, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerHarness))
	for _, prohibit := range []string{"secret-lliure", "Claude Desktop", "Tramuntana", "1.200", "cerca"} {
		if strings.Contains(string(raw), prohibit) {
			t.Errorf("el ledger conté %q: %s", prohibit, raw)
		}
	}
}
