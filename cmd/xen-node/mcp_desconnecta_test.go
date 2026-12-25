//go:build !js

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestDesconnectaMCPTreuNomes9xadn(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "mcp.json")
	original := "{\n  \"globalShortcut\": \"Ctrl+Alt+C\",\n  \"numeroGran\": 12345678901234567890,\n  \"mcpServers\": {\n    \"9xadn\": {\"command\": \"/opt/9xadn/xen-node\", \"args\": [\"mcp\"]},\n    \"altre\": {\"command\": \"npx\", \"args\": [\"-y\", \"servidor-x\"]}\n  }\n}\n"
	if err := os.WriteFile(ruta, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	ara := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	r := desconnectaClientMCP("cursor", ruta, ara)
	if r.Estat != "desconnectat" || r.Copia == "" {
		t.Fatalf("resultat: %+v", r)
	}
	if b, err := os.ReadFile(r.Copia); err != nil || string(b) != original {
		t.Fatalf("la còpia no és l'original: %v", err)
	}
	m := llegeixMapa(t, ruta)
	srv := m["mcpServers"].(map[string]any)
	if _, ok := srv["9xadn"]; ok || len(srv) != 1 || srv["altre"] == nil || m["globalShortcut"] != "Ctrl+Alt+C" {
		t.Fatalf("contingut després de desconnectar: %v", m)
	}
	raw, _ := os.ReadFile(ruta)
	if !strings.Contains(string(raw), "12345678901234567890") {
		t.Fatalf("número gran alterat: %s", raw)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(ruta); fi.Mode().Perm() != 0o600 {
			t.Errorf("permisos: %v", fi.Mode().Perm())
		}
		if fi, _ := os.Stat(r.Copia); fi.Mode().Perm() != 0o600 {
			t.Errorf("permisos de la còpia: %v", fi.Mode().Perm())
		}
	}
	// Segon cop: ja desconnectat, no es toca res ni es fa cap còpia.
	abans, _ := os.ReadFile(ruta)
	if r := desconnectaClientMCP("cursor", ruta, ara.Add(time.Second)); r.Estat != "ja_desconnectat" || r.Copia != "" {
		t.Fatalf("segon cop: %+v", r)
	}
	if b, _ := os.ReadFile(ruta); string(b) != string(abans) {
		t.Fatal("el fitxer ha canviat sense l'entrada 9xadn")
	}
	// Sense fitxer: ja desconnectat i no es crea res.
	nova := filepath.Join(t.TempDir(), ".cursor", "mcp.json")
	if r := desconnectaClientMCP("cursor", nova, ara); r.Estat != "ja_desconnectat" {
		t.Fatalf("sense fitxer: %+v", r)
	}
	if _, err := os.Lstat(nova); !os.IsNotExist(err) {
		t.Fatal("s'ha creat un fitxer en desconnectar")
	}
}

func TestDesconnectaMCPRefusaInsegurs(t *testing.T) {
	for _, dolent := range []string{"{\"mcpServers\": {", "[1,2]", "{\"mcpServers\": \"x\"}"} {
		ruta := filepath.Join(t.TempDir(), "mcp.json")
		if err := os.WriteFile(ruta, []byte(dolent), 0o600); err != nil {
			t.Fatal(err)
		}
		if r := desconnectaClientMCP("cursor", ruta, time.Now()); r.Estat != "error" || r.Copia != "" {
			t.Errorf("%q: %+v", dolent, r)
		}
		if b, _ := os.ReadFile(ruta); string(b) != dolent {
			t.Errorf("%q: el fitxer s'ha modificat", dolent)
		}
	}
	if runtime.GOOS == "windows" {
		return
	}
	// Configuració que és un enllaç simbòlic: no es toca.
	dir := t.TempDir()
	real := filepath.Join(dir, "real.json")
	original := "{\"mcpServers\":{\"9xadn\":{}}}"
	_ = os.WriteFile(real, []byte(original), 0o600)
	ruta := filepath.Join(dir, "mcp.json")
	_ = os.Symlink(real, ruta)
	if r := desconnectaClientMCP("cursor", ruta, time.Now()); r.Estat != "error" {
		t.Errorf("enllaç acceptat: %+v", r)
	}
	if b, _ := os.ReadFile(real); string(b) != original {
		t.Error("el destí de l'enllaç s'ha modificat")
	}
	// Còpia de seguretat que ja existeix com a enllaç: s'atura sense modificar.
	ara := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	dir2 := t.TempDir()
	ruta2 := filepath.Join(dir2, "mcp.json")
	_ = os.WriteFile(ruta2, []byte(original), 0o600)
	victima := filepath.Join(dir2, "victima.txt")
	_ = os.WriteFile(victima, []byte("original"), 0o600)
	_ = os.Symlink(victima, ruta2+"."+ara.Format("20060102-150405")+".9xadn.bak")
	if r := desconnectaClientMCP("cursor", ruta2, ara); r.Estat != "error" {
		t.Errorf("còpia amb enllaç acceptada: %+v", r)
	}
	if b, _ := os.ReadFile(ruta2); string(b) != original {
		t.Error("la configuració s'ha modificat")
	}
	if b, _ := os.ReadFile(victima); string(b) != "original" {
		t.Error("s'ha sobreescrit la víctima")
	}
}

func TestPanellDesconnectaMCPEndpoint(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	e := nouEntorn(t)
	e.dos()
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	post := func(body string) (int, string) {
		return cp.fes("POST", "/api/mcp/desconnecta", "", "http://"+cp.host, "same-origin", "application/json", body)
	}
	if code, _ := cp.fes("POST", "/api/mcp/desconnecta", "", "http://mal.example", "cross-site", "application/json", "{\"client\":\"cursor\"}"); code != 403 {
		t.Errorf("origen estrany: %d", code)
	}
	if code, _ := cp.fes("POST", "/api/mcp/desconnecta", "", "", "same-origin", "application/json", "{\"client\":\"cursor\"}"); code != 403 {
		t.Errorf("sense Origin: %d", code)
	}
	if code, _ := cp.fes("POST", "/api/mcp/desconnecta", "", "http://"+cp.host, "same-origin", "text/plain", "{\"client\":\"cursor\"}"); code != 415 {
		t.Errorf("content-type: %d", code)
	}
	if code, _ := cp.fes("GET", "/api/mcp/desconnecta", "", "", "same-origin", "", ""); code != 405 {
		t.Errorf("GET: %d", code)
	}
	if code, _ := post("{\"client\":\"altre\"}"); code != 400 {
		t.Errorf("client desconegut: %d", code)
	}
	if code, _ := post("{\"client\":\"cursor\",\"extra\":1}"); code != 400 {
		t.Errorf("camp desconegut: %d", code)
	}
	if code, body := postConnecta(cp, "{\"client\":\"cursor\"}"); code != 200 {
		t.Fatalf("connecta: %d %s", code, body)
	}
	ruta := filepath.Join(home, ".cursor", "mcp.json")
	_ = os.WriteFile(ruta, []byte("{\"tema\":\"fosc\",\"mcpServers\":{\"9xadn\":{\"command\":\"x\"},\"altre\":{\"command\":\"y\"}}}"), 0o600)
	_, body := cp.fes("GET", "/api/mcp/clients", "", "", "same-origin", "", "")
	if !strings.Contains(body, "\"estat\":\"no_configurat\"") {
		t.Fatalf("entrada diferent no hauria de ser configurada: %s", body)
	}
	_ = os.Remove(ruta)
	if code, body := postConnecta(cp, "{\"client\":\"cursor\"}"); code != 200 {
		t.Fatalf("connecta: %d %s", code, body)
	}
	_, body = cp.fes("GET", "/api/mcp/clients", "", "", "same-origin", "", "")
	if !strings.Contains(body, "\"estat\":\"configurat\"") {
		t.Fatalf("després de configurar: %s", body)
	}
	m := llegeixMapa(t, ruta)
	m["mcpServers"].(map[string]any)["altre"] = map[string]any{"command": "y"}
	m["tema"] = "fosc"
	raw, _ := json.MarshalIndent(m, "", "  ")
	_ = os.WriteFile(ruta, raw, 0o600)
	code, body := post("{\"client\":\"cursor\"}")
	if code != 200 || !strings.Contains(body, "\"estat\":\"desconnectat\"") || !strings.Contains(body, ".9xadn.bak") {
		t.Fatalf("desconnecta: %d %s", code, body)
	}
	m = llegeixMapa(t, ruta)
	srv := m["mcpServers"].(map[string]any)
	if _, ok := srv["9xadn"]; ok || srv["altre"] == nil || m["tema"] != "fosc" {
		t.Fatalf("després de desconnectar: %v", m)
	}
	_, body = cp.fes("GET", "/api/mcp/clients", "", "", "same-origin", "", "")
	if strings.Contains(body, "\"configurat\":true") {
		t.Fatalf("encara configurat: %s", body)
	}
}
