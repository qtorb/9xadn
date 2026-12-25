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
