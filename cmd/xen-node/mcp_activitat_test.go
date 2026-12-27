//go:build !js

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/mcp"
)

// El registre d'activitat MCP no desa mai noms lliures de client, noms
// d'agent, noms d'eina arbitraris ni arguments: només «claude», «cursor» o
// «desconegut», i per tant com a molt 3 entrades.
func TestActivitatMCPSanejadaIFitada(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	secret := "sk-ant-api03-EXEMPLESECRET1234567890"
	for i := 0; i < 40; i++ {
		o := &portaObservada{p: c.p}
		nom := fmt.Sprintf("client-%d-%s", i, secret)
		o.MCPInicialitzat(json.RawMessage(fmt.Sprintf("{\"name\":%q,\"version\":\"1\"}", nom)))
		args, _ := json.Marshal(map[string]any{"agent": "agent-lliure", "valor": "contingut-privat-de-memoria"})
		o.Call(context.Background(), "eina-inventada-"+secret+strings.Repeat("x", 2000), args)
	}
	for _, nom := range []string{"Claude Desktop", "cursor-vscode"} {
		o := &portaObservada{p: c.p}
		o.MCPInicialitzat(json.RawMessage(fmt.Sprintf("{\"name\":%q}", nom)))
		o.Call(context.Background(), "9x_estat", json.RawMessage("{\"agent\":\"claude\"}"))
	}
	raw, err := os.ReadFile(filepath.Join(e.casa("a"), fitxerActivitatMCP))
	if err != nil {
		t.Fatal(err)
	}
	for _, prohibit := range []string{secret, "client-", "agent-lliure", "contingut-privat", "eina-inventada", "\"agent\""} {
		if strings.Contains(string(raw), prohibit) {
			t.Errorf("el registre d'activitat conté %q: %s", prohibit, raw)
		}
	}
	var f fitxerActivitatJSON
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Clients) > 3 {
		t.Errorf("massa entrades: %d", len(f.Clients))
	}
	for k, r := range f.Clients {
		if k != "claude" && k != "cursor" && k != "desconegut" {
			t.Errorf("clau no permesa: %q", k)
		}
		if r.Client != k {
			t.Errorf("client incoherent: %q %+v", k, r)
		}
	}
	for _, k := range []string{"claude", "cursor", "desconegut"} {
		if _, ok := f.Clients[k]; !ok {
			t.Errorf("falta %q: %v", k, f.Clients)
		}
	}
	if f.Clients["claude"].Eina != "9x_estat" || f.Clients["desconegut"].Eina != "altra" {
		t.Errorf("eines: %+v", f.Clients)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(filepath.Join(e.casa("a"), fitxerActivitatMCP)); fi.Mode().Perm() != 0o600 {
			t.Errorf("permisos: %v", fi.Mode().Perm())
		}
	}
	// El servidor MCP real passa per portaObservada.
	var _ mcp.Inicialitzat = &portaObservada{}
}

// Un fitxer d'activitat antic o manipulat es torna a sanejar en llegir-lo.
func TestActivitatMCPCarregaSanejada(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	clients := map[string]any{}
	for i := 0; i < 50; i++ {
		clients[fmt.Sprintf("antic-%d", i)] = map[string]any{"client": "x", "metode": "tools/call", "eina": "nom-lliure", "agent": "algú", "quan": "2026-12-25T10:00:00Z"}
	}
	clients["claude"] = map[string]any{"metode": "initialize", "quan": "2026-12-25T11:00:00Z"}
	clients["dolent"] = map[string]any{"quan": "<script>"}
	clients["cursor"] = map[string]any{"quan": strings.Repeat("9", 5000)}
	raw, _ := json.Marshal(map[string]any{"versio": versioMCP, "darrera": "no-és-una-hora", "clients": clients})
	if err := os.WriteFile(filepath.Join(e.casa("a"), fitxerActivitatMCP), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	f := c.p.carregaActivitat()
	if len(f.Clients) != 2 || f.Clients["claude"].Quan == "" || f.Clients["desconegut"].Eina != "altra" {
		t.Fatalf("càrrega no sanejada: %+v", f)
	}
	if _, ok := f.Clients["cursor"]; ok {
		t.Error("hora invàlida acceptada")
	}
	if f.Darrera != "" {
		t.Errorf("darrera invàlida acceptada: %q", f.Darrera)
	}
	// Registrar després reescriu el fitxer ja sanejat i conserva «claude».
	c.p.registraActivitat("un-altre-nom", "tools/call", "9x_estat", "")
	b, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerActivitatMCP))
	if strings.Contains(string(b), "antic-") || strings.Contains(string(b), "un-altre-nom") || strings.Contains(string(b), "algú") || !strings.Contains(string(b), "\"claude\"") {
		t.Fatalf("fitxer reescrit: %s", b)
	}
}

// ultima_lectura_memoria només es marca amb una lectura correcta i no buida
// de 9x_memoria_llegeix: ni initialize, ni 9x_estat, ni una lectura buida o
// amb arguments no vàlids, ni una desada. Mai es desa cap contingut.
func TestUltimaLecturaMemoriaNomesAmbLecturaReal(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	ruta := filepath.Join(e.casa("a"), fitxerActivitatMCP)
	llegeix := func() fitxerActivitatJSON {
		var f fitxerActivitatJSON
		raw, err := os.ReadFile(ruta)
		if err != nil {
			return f
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		return f
	}
	claude := &portaObservada{p: c.p}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"claude-ai"}`))
	claude.Call(context.Background(), "9x_estat", json.RawMessage(`{"agent":"claude"}`))
	// Lectura d'un organisme amb les regles de sèrie i cap nota: llegir només
	// regles també és llegir (v0.04.3).
	if r := claude.Call(context.Background(), "9x_memoria_llegeix", nil); r.Error {
		t.Fatalf("lectura buida: %+v", r)
	}
	f := llegeix()
	if f.Clients["claude"].Quan == "" {
		t.Fatalf("l'activitat de claude no s'ha registrat: %+v", f)
	}
	if f.Clients["claude"].UltimaLecturaMemoria == "" {
		t.Fatalf("llegir només regles no ha marcat la lectura: %+v", f.Clients["claude"])
	}
	lectRegles := f.Clients["claude"].UltimaLecturaMemoria

	secret := "Nota privada del projecte Lluna"
	c.ok("9x_memoria_desa", map[string]any{"clau": "projecte/lluna", "valor": secret, "agent": "huma"})
	claude.Call(context.Background(), "9x_memoria_desa", json.RawMessage(`{"clau":"projecte/sol","valor":"Una altra nota","agent":"claude"}`))
	if f = llegeix(); f.Clients["claude"].UltimaLecturaMemoria != lectRegles {
		t.Fatalf("una desada ha canviat l'hora de lectura: %+v", f.Clients["claude"])
	}
	// Arguments no vàlids: error, no compta.
	if r := claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(`{"prefix":7}`)); !r.Error {
		t.Fatal("esperava error d'arguments")
	}
	// Cerca sense resultats: torna igualment les regles humanes, i llegir
	// regles també és llegir.
	claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(`{"cerca":"no-hi-es-enlloc"}`))
	if f = llegeix(); f.Clients["claude"].UltimaLecturaMemoria == "" {
		t.Fatalf("una lectura amb regles no ha marcat la lectura: %+v", f.Clients["claude"])
	}
	lectAbansError := f.Clients["claude"].UltimaLecturaMemoria
	// Arguments no vàlids un altre cop: error, no canvia l'hora.
	if r := claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(`{"prefix":7}`)); !r.Error {
		t.Fatal("esperava error d'arguments")
	}
	if f = llegeix(); f.Clients["claude"].UltimaLecturaMemoria != lectAbansError {
		t.Fatalf("una lectura fallida ha canviat l'hora de lectura: %+v", f.Clients["claude"])
	}

	if r := claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(`{"cerca":"Lluna"}`)); r.Error {
		t.Fatalf("lectura: %+v", r)
	}
	f = llegeix()
	lectClaude := f.Clients["claude"].UltimaLecturaMemoria
	if lectClaude == "" || !horaValida(lectClaude) {
		t.Fatalf("la lectura correcta no ha marcat ultima_lectura_memoria: %+v", f.Clients["claude"])
	}
	// Activitat posterior que no és lectura: es conserva l'hora de lectura.
	claude.Call(context.Background(), "9x_estat", json.RawMessage(`{}`))
	claude.MCPInicialitzat(json.RawMessage(`{"name":"claude-ai"}`))
	if f = llegeix(); f.Clients["claude"].UltimaLecturaMemoria != lectClaude {
		t.Fatalf("l'hora de lectura s'ha perdut: %+v", f.Clients["claude"])
	}

	cursor := &portaObservada{p: c.p}
	cursor.MCPInicialitzat(json.RawMessage(`{"name":"cursor-vscode"}`))
	if f = llegeix(); f.Clients["cursor"].UltimaLecturaMemoria != "" {
		t.Fatalf("initialize de cursor ha marcat la lectura: %+v", f.Clients["cursor"])
	}
	cursor.Call(context.Background(), "9x_memoria_llegeix", nil)
	if f = llegeix(); f.Clients["cursor"].UltimaLecturaMemoria == "" {
		t.Fatalf("la lectura de cursor no s'ha marcat: %+v", f.Clients["cursor"])
	}
	if len(f.Clients) > 3 {
		t.Errorf("massa entrades: %d", len(f.Clients))
	}
	raw, _ := os.ReadFile(ruta)
	for _, prohibit := range []string{secret, "Lluna", "lluna", "Una altra nota", "cerca", "prefix"} {
		if strings.Contains(string(raw), prohibit) {
			t.Errorf("el registre d'activitat conté %q: %s", prohibit, raw)
		}
	}
	// En tornar a carregar, l'hora de lectura es conserva.
	if g := c.p.carregaActivitat(); g.Clients["claude"].UltimaLecturaMemoria != lectClaude {
		t.Errorf("càrrega: %+v", g.Clients["claude"])
	}
	// Una hora de lectura invàlida al fitxer es descarta en llegir-lo.
	dolent, _ := json.Marshal(map[string]any{"versio": versioMCP, "clients": map[string]any{"claude": map[string]any{"metode": "tools/call", "quan": "2026-12-25T10:00:00Z", "ultima_lectura_memoria": "<script>"}}})
	if err := os.WriteFile(ruta, dolent, 0o600); err != nil {
		t.Fatal(err)
	}
	if g := c.p.carregaActivitat(); g.Clients["claude"].UltimaLecturaMemoria != "" {
		t.Errorf("hora de lectura invàlida acceptada: %+v", g.Clients["claude"])
	}
}

// GET /api/mcp/clients exposa ultima_lectura_memoria (només l'hora) i no la
// dedueix de l'activitat ni de traces històriques.
func TestClientsMCPExposaUltimaLecturaMemoria(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	e := nouEntorn(t)
	e.dos()
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	for _, cl := range []string{"cursor", "claude"} {
		if code, body := postConnecta(cp, `{"client":"`+cl+`"}`); code != 200 {
			t.Fatalf("connecta %s: %d %s", cl, code, body)
		}
	}
	n, err := obreNode(e.casa("a"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	c := &mcpClient{t: t, p: &portaMCP{n: n, bustia: e.bustia}, n: n}
	secret := "Contingut privat de la nota Tramuntana"
	c.ok("9x_memoria_desa", map[string]any{"clau": "projecte/demo", "valor": secret, "agent": "huma"})
	claude := &portaObservada{p: c.p}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"claude-ai"}`))
	claude.Call(context.Background(), "9x_estat", nil)
	cursor := &portaObservada{p: c.p}
	cursor.MCPInicialitzat(json.RawMessage(`{"name":"cursor"}`))
	cursor.Call(context.Background(), "9x_memoria_llegeix", nil)

	type vista struct {
		ID      string `json:"id"`
		Estat   string `json:"estat"`
		Lectura string `json:"ultima_lectura_memoria"`
	}
	llegeix := func() map[string]vista {
		code, body := cp.fes("GET", "/api/mcp/clients", "", "", "same-origin", "", "")
		if code != 200 {
			t.Fatalf("clients: %d %s", code, body)
		}
		if strings.Contains(body, secret) || strings.Contains(body, "Tramuntana") {
			t.Fatalf("la resposta exposa contingut de memòria: %s", body)
		}
		var r struct {
			Clients []vista `json:"clients"`
		}
		if err := json.Unmarshal([]byte(body), &r); err != nil {
			t.Fatal(err)
		}
		m := map[string]vista{}
		for _, v := range r.Clients {
			m[v.ID] = v
		}
		return m
	}
	m := llegeix()
	// Activitat sense cap lectura de memòria: configurat, no verificada.
	if m["claude"].Estat != "configurat" || m["claude"].Lectura != "" {
		t.Errorf("claude sense lectura: %+v", m["claude"])
	}
	if m["cursor"].Lectura == "" || !horaValida(m["cursor"].Lectura) {
		t.Errorf("cursor amb lectura: %+v", m["cursor"])
	}
	claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(`{"prefix":"projecte/"}`))
	if m = llegeix(); m["claude"].Lectura == "" {
		t.Errorf("la lectura de claude no s'exposa: %+v", m["claude"])
	}
}
