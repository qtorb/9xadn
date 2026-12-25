//go:build !js

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

var servidorProva = map[string]any{"command": "/opt/9xadn/xen-node", "args": []any{"mcp", "--casa", "/dades/casa", "--bustia", "/dades/bustia"}}

func llegeixMapa(t *testing.T, ruta string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("%s: %v\n%s", ruta, err, raw)
	}
	return m
}

func TestRutaConfigClient(t *testing.T) {
	h := filepath.Join("/", "home", "tu")
	casos := []struct{ client, goos, appdata, vol string }{
		{"claude", "linux", "", filepath.Join(h, ".config", "Claude", "claude_desktop_config.json")},
		{"claude", "darwin", "", filepath.Join(h, "Library", "Application Support", "Claude", "claude_desktop_config.json")},
		{"claude", "windows", `C:\Users\tu\AppData\Roaming`, filepath.Join(`C:\Users\tu\AppData\Roaming`, "Claude", "claude_desktop_config.json")},
		{"cursor", "linux", "", filepath.Join(h, ".cursor", "mcp.json")},
		{"cursor", "darwin", "", filepath.Join(h, ".cursor", "mcp.json")},
		{"cursor", "windows", "", filepath.Join(h, ".cursor", "mcp.json")},
	}
	for _, c := range casos {
		got, err := rutaConfigClient(c.client, c.goos, h, c.appdata)
		if err != nil || got != c.vol {
			t.Errorf("%s/%s: %q %v, vol %q", c.client, c.goos, got, err, c.vol)
		}
	}
	if _, err := rutaConfigClient("altre", "linux", h, ""); err == nil {
		t.Error("client desconegut acceptat")
	}
}

func TestConnectaMCPFitxerNou(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), ".cursor", "mcp.json")
	r := connectaClientMCP("cursor", ruta, servidorProva, time.Now())
	if r.Estat != "connectat" || !r.Creat || r.Copia != "" || r.Ruta != ruta {
		t.Fatalf("resultat: %+v", r)
	}
	m := llegeixMapa(t, ruta)
	srv := m["mcpServers"].(map[string]any)
	if !mateixaEntrada(srv["9xadn"], servidorProva) {
		t.Fatalf("entrada: %v", srv)
	}
	// Segon cop: ja connectat, sense còpia.
	if r := connectaClientMCP("cursor", ruta, servidorProva, time.Now()); r.Estat != "ja_connectat" || r.Copia != "" {
		t.Fatalf("segon cop: %+v", r)
	}
	if _, conf, _ := estatClientMCP(ruta, servidorProva); !conf {
		t.Fatal("estat: hauria de ser configurat")
	}
}

func TestConnectaMCPFusionaIFaCopia(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "claude_desktop_config.json")

	original := `{
  "globalShortcut": "Ctrl+Alt+C",
  "numeroGran": 12345678901234567890,
  "mcpServers": {
    "altre": {"command": "npx", "args": ["-y", "servidor-x"], "env": {"A": "b"}},
    "tercer": {"url": "https://exemple.test/mcp"}
  }
}`
	if err := os.WriteFile(ruta, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	ara := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	r := connectaClientMCP("claude", ruta, servidorProva, ara)
	if r.Estat != "connectat" || r.Copia == "" {
		t.Fatalf("resultat: %+v", r)
	}
	if !strings.HasSuffix(r.Copia, ".9xadn.bak") || !strings.Contains(r.Copia, "20261225-090000") {
		t.Fatalf("nom de la còpia: %s", r.Copia)
	}
	if b, err := os.ReadFile(r.Copia); err != nil || string(b) != original {
		t.Fatalf("la còpia no és l'original: %v", err)
	}
	m := llegeixMapa(t, ruta)
	if m["globalShortcut"] != "Ctrl+Alt+C" || m["numeroGran"].(float64) == 0 {
		t.Fatalf("claus perdudes: %v", m)
	}
	raw, _ := os.ReadFile(ruta)
	if !strings.Contains(string(raw), "12345678901234567890") {
		t.Fatalf("número gran alterat: %s", raw)
	}
	srv := m["mcpServers"].(map[string]any)
	if len(srv) != 3 || srv["altre"] == nil || srv["tercer"] == nil || !mateixaEntrada(srv["9xadn"], servidorProva) {
		t.Fatalf("servidors: %v", srv)
	}
	altre := srv["altre"].(map[string]any)
	if altre["command"] != "npx" || !reflect.DeepEqual(altre["args"], []any{"-y", "servidor-x"}) {
		t.Fatalf("servidor existent alterat: %v", altre)
	}
	if runtime.GOOS != "windows" {
		// Un 0644 previ es restringeix a 0600: la configuració pot dur claus.
		if fi, _ := os.Stat(ruta); fi.Mode().Perm() != 0o600 {
			t.Errorf("permisos massa oberts: %v", fi.Mode().Perm())
		}
		if fi, _ := os.Stat(r.Copia); fi.Mode().Perm() != 0o600 {
			t.Errorf("permisos de la còpia: %v", fi.Mode().Perm())
		}
	}
	// Cap temporal abandonat.
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("temporal abandonat: %s", e.Name())
		}
	}
}

func TestConnectaMCPRefusaJSONMalmes(t *testing.T) {
	for _, dolent := range []string{`{"mcpServers": {`, `[1,2]`, `{"mcpServers": "x"}`, `{"a":1} {"b":2}`} {
		ruta := filepath.Join(t.TempDir(), "mcp.json")
		if err := os.WriteFile(ruta, []byte(dolent), 0o600); err != nil {
			t.Fatal(err)
		}
		r := connectaClientMCP("cursor", ruta, servidorProva, time.Now())
		if r.Estat != "error" || r.Detall == "" || r.Copia != "" {
			t.Errorf("%q: %+v", dolent, r)
		}
		if b, _ := os.ReadFile(ruta); string(b) != dolent {
			t.Errorf("%q: el fitxer s'ha modificat: %s", dolent, b)
		}
	}
}

func TestPanellConnectaMCPEndpoints(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	e := nouEntorn(t)
	e.dos()
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	code, body := cp.fes("GET", "/api/mcp/clients", "", "", "same-origin", "", "")
	if code != 200 || !strings.Contains(body, `"id":"claude"`) || !strings.Contains(body, `"id":"cursor"`) {
		t.Fatalf("clients: %d %s", code, body)
	}
	if code, _ := cp.fes("POST", "/api/mcp/connecta", "", "http://mal.example", "cross-site", "application/json", `{"client":"cursor"}`); code != 403 {
		t.Errorf("origen estrany: %d", code)
	}
	if code, _ := postConnecta(cp, `{"client":"altre"}`); code != 400 {
		t.Errorf("client desconegut: %d", code)
	}
	code, body = postConnecta(cp, `{"client":"cursor"}`)
	if code != 200 || !strings.Contains(body, `"estat":"connectat"`) {
		t.Fatalf("connecta: %d %s", code, body)
	}
	ruta := filepath.Join(home, ".cursor", "mcp.json")
	m := llegeixMapa(t, ruta)
	ent := m["mcpServers"].(map[string]any)["9xadn"].(map[string]any)
	if args := ent["args"].([]any); len(args) != 5 || args[0] != "mcp" || args[1] != "--casa" {
		t.Fatalf("arguments: %v", ent)
	}
	code, body = postConnecta(cp, `{"client":"cursor"}`)
	if code != 200 || !strings.Contains(body, `"estat":"ja_connectat"`) {
		t.Fatalf("segon cop: %d %s", code, body)
	}
	_, body = cp.fes("GET", "/api/mcp/clients", "", "", "same-origin", "", "")
	if !strings.Contains(body, `"id":"cursor","nom":"Grok Build"`) || !strings.Contains(body, `"configurat":true`) {
		t.Fatalf("estat després de connectar: %s", body)
	}
}

func TestRutaConfigClientRealAbsoluta(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	for _, c := range []string{"claude", "cursor"} {
		ruta, err := rutaConfigClientReal(c)
		if err != nil || !filepath.IsAbs(ruta) {
			t.Errorf("%s: %q %v", c, ruta, err)
		}
	}
	// Sense carpeta d'usuari no es torna mai una ruta relativa.
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("HOMEDRIVE", "")
	t.Setenv("HOMEPATH", "")
	t.Setenv("APPDATA", "")
	for _, c := range []string{"claude", "cursor"} {
		if ruta, err := rutaConfigClientReal(c); err == nil && !filepath.IsAbs(ruta) {
			t.Errorf("%s: ruta relativa acceptada: %q", c, ruta)
		}
	}
	t.Setenv("HOME", "relatiu")
	t.Setenv("USERPROFILE", "relatiu")
	for _, c := range []string{"claude", "cursor"} {
		if ruta, err := rutaConfigClientReal(c); err == nil {
			t.Errorf("%s: carpeta d'usuari relativa acceptada: %q", c, ruta)
		}
	}
}

func TestConnectaMCPCopiaNoSegueixEnllacos(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("els enllaços simbòlics requereixen privilegis a Windows")
	}
	ara := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	for _, penjant := range []bool{false, true} {
		dir := t.TempDir()
		ruta := filepath.Join(dir, "mcp.json")
		original := `{"mcpServers":{"altre":{"command":"x"}}}`
		if err := os.WriteFile(ruta, []byte(original), 0o600); err != nil {
			t.Fatal(err)
		}
		victima := filepath.Join(dir, "victima.txt")
		if !penjant {
			if err := os.WriteFile(victima, []byte("original"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		copia := ruta + "." + ara.Format("20060102-150405") + ".9xadn.bak"
		if err := os.Symlink(victima, copia); err != nil {
			t.Fatal(err)
		}
		r := connectaClientMCP("cursor", ruta, servidorProva, ara)
		if r.Estat != "error" || r.Copia != "" {
			t.Errorf("penjant=%v: hauria de refusar: %+v", penjant, r)
		}
		if b, _ := os.ReadFile(ruta); string(b) != original {
			t.Errorf("penjant=%v: la configuració s'ha modificat: %s", penjant, b)
		}
		if penjant {
			if _, err := os.Lstat(victima); !os.IsNotExist(err) {
				t.Errorf("s'ha creat el fitxer apuntat per l'enllaç penjant: %v", err)
			}
		} else if b, _ := os.ReadFile(victima); string(b) != "original" {
			t.Errorf("s'ha sobreescrit el fitxer apuntat per l'enllaç: %s", b)
		}
	}
}

func TestConnectaMCPRefusaConfigEnllac(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("els enllaços simbòlics requereixen privilegis a Windows")
	}
	dir := t.TempDir()
	real := filepath.Join(dir, "altre.json")
	original := `{"mcpServers":{}}`
	if err := os.WriteFile(real, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, "mcp.json")
	if err := os.Symlink(real, ruta); err != nil {
		t.Fatal(err)
	}
	if r := connectaClientMCP("cursor", ruta, servidorProva, time.Now()); r.Estat != "error" {
		t.Errorf("enllaç acceptat: %+v", r)
	}
	if b, _ := os.ReadFile(real); string(b) != original {
		t.Errorf("el destí de l'enllaç s'ha modificat: %s", b)
	}
	if fi, err := os.Lstat(ruta); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("l'enllaç s'ha substituït: %v", err)
	}
}

func TestConnectaMCPPermisosRestrictius(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permisos Unix")
	}
	dir := t.TempDir()
	ruta := filepath.Join(dir, "mcp.json")
	if err := os.WriteFile(ruta, []byte(`{"mcpServers":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, 0o666); err != nil {
		t.Fatal(err)
	}
	r := connectaClientMCP("cursor", ruta, servidorProva, time.Now())
	if r.Estat != "connectat" {
		t.Fatalf("resultat: %+v", r)
	}
	fi, _ := os.Stat(ruta)
	fb, _ := os.Stat(r.Copia)
	if fi.Mode().Perm()&0o077 != 0 || fb.Mode().Perm() != 0o600 {
		t.Errorf("permisos: config %v, còpia %v", fi.Mode().Perm(), fb.Mode().Perm())
	}
	nova := filepath.Join(t.TempDir(), ".cursor", "mcp.json")
	if r := connectaClientMCP("cursor", nova, servidorProva, time.Now()); r.Estat != "connectat" {
		t.Fatalf("nou: %+v", r)
	}
	if fi, _ := os.Stat(nova); fi.Mode().Perm() != 0o600 {
		t.Errorf("fitxer nou: %v", fi.Mode().Perm())
	}
	if fi, _ := os.Stat(filepath.Dir(nova)); fi.Mode().Perm()&0o077 != 0 {
		t.Errorf("carpeta nova: %v", fi.Mode().Perm())
	}
}

func postConnecta(c client, body string) (int, string) {
	return c.fes("POST", "/api/mcp/connecta", "", "http://"+c.host, "same-origin", "application/json", body)
}
