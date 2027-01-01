//go:build !js

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestVersioEstat0048(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"versio":"0.06.11"`) {
		t.Fatalf("GET /api/estat: %d %s", code, body)
	}
}

func TestNotesIReconnectSenseContradiccio(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"nota-claude","valor":"desada per la prova"}`); code != 200 {
		t.Fatalf("crea nota: %d %s", code, body)
	}
	_, mem := o.get("/api/memoria")
	var m struct {
		Notes []any `json:"notes"`
		Total int   `json:"total"`
	}
	if json.Unmarshal([]byte(mem), &m) != nil || m.Total < 1 || len(m.Notes) < 1 {
		t.Fatalf("memoria sense notes: %s", mem)
	}
	_, orgs := o.get("/api/organismes")
	var v struct {
		Actiu string         `json:"actiu_id"`
		Notes map[string]int `json:"notes"`
	}
	if json.Unmarshal([]byte(orgs), &v) != nil || v.Notes[v.Actiu] < 1 {
		t.Fatalf("recompte d'organismes: %s", orgs)
	}
	if v.Notes[v.Actiu] != m.Total {
		t.Fatalf("recompte contradictori: organismes=%d memoria=%d", v.Notes[v.Actiu], m.Total)
	}

	app, _ := panellNouFS.ReadFile("panell/nou/app.js")
	s := string(app)
	if !strings.Contains(s, "notesTotals") || !strings.Contains(s, "textNotes") {
		t.Fatal("el panell no calcula el recompte real de notes")
	}
	if strings.Contains(s, "if (!S.verif[ia]) return { gran: t('see.zeroWait'), petit: t('see.zeroX') }") {
		t.Fatal("una IA sense lectura encara diu que no hi ha notes")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/i18n.js")
	if !strings.Contains(string(tx), "Needs reconnect") || !strings.Contains(string(tx), "Necesita reconectar") || !strings.Contains(string(tx), "Cal reconnectar") {
		t.Fatal("falta l'estat Needs reconnect")
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	}
	ruta, err := rutaConfigClient("claude", runtime.GOOS, home, os.Getenv("APPDATA"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	vell := filepath.Join(home, "vell", "xen-node")
	cfg := map[string]any{"mcpServers": map[string]any{"9xadn": map[string]any{"command": vell, "args": []string{"mcp"}}}}
	raw, _ := json.Marshal(cfg)
	if err := os.WriteFile(ruta, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	code, body := o.get("/api/mcp/clients")
	if code != 200 || !strings.Contains(body, `"cal_reconnectar":true`) || !strings.Contains(body, `"estat":"cal_reconnectar"`) {
		t.Fatalf("clients: %d %s", code, body)
	}
	if strings.Contains(body, `"id":"claude"`) && strings.Contains(body, `"configurat":true`) && strings.Contains(body, vell) {
		t.Fatal("un camí antic no pot sortir com a configurat")
	}
	if !strings.Contains(s, "see.reconnect") || strings.Contains(s, "h1(t(ia === 'claude' ? 'ob.reC'") {
		t.Fatal("Home encara usa el bàner de reconnexió o no mostra Needs reconnect")
	}
}

func TestRelleuTokenIHandoff(t *testing.T) {
	t.Setenv("XEN_NODE_POLS_FONS", "1")
	t.Setenv("XEN_NODE_SENSE_MCP_HEAL", "1")
	t.Setenv("HOME", t.TempDir())
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("b"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	l, err := escolta("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host := l.Addr().String()
	fet := make(chan int, 1)
	go func() {
		fet <- n.serveixPanell(t.Context(), e.bustia, l, host, opcions{Bateria: -1}, io.Discard, true)
	}()
	c := client{t: t, base: "http://" + host, host: host}
	for i := 0; ; i++ {
		if code, _ := c.fes("GET", "/api/estat", "", "", "", "", ""); code == 200 {
			break
		}
		if i > 100 {
			t.Fatal("el panell no ha arrencat")
		}
		time.Sleep(20 * time.Millisecond)
	}
	tok := llegeixTokenCasa(e.casa("b"))
	if tok == "" {
		t.Fatal("falta el testimoni de relleu")
	}
	fi, err := os.Lstat(filepath.Join(e.casa("b"), fitxerInstanciaEstat))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos instancia.json: %v %v", fi, err)
	}
	raw, err := os.ReadFile(filepath.Join(e.casa("b"), fitxerInstanciaEstat))
	if err != nil || !strings.Contains(string(raw), `"versio":"0.06.11"`) || !strings.Contains(string(raw), tok) {
		t.Fatalf("instancia.json: %s %v", raw, err)
	}
	_, body := c.fes("GET", "/api/estat", "", "", "", "", "")
	if strings.Contains(body, tok) {
		t.Fatal("el testimoni ha sortit a /api/estat")
	}
	post := func(token string) int {
		req, _ := http.NewRequest(http.MethodPost, c.base+"/api/relleu", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set(capcaleraRelleu, token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if post("") != 403 {
		t.Fatal("sense testimoni havia de ser 403")
	}
	if post("00"+tok[2:]) != 403 {
		t.Fatal("testimoni incorrecte havia de ser 403")
	}
	if !demanaTancaInstancia(e.casa("b"), c.base+"/") {
		t.Fatal("el handoff amb testimoni vàlid havia de tancar")
	}
	if codi := <-fet; codi != 0 {
		t.Fatalf("aturada: %d", codi)
	}
}

func TestAutoReparaCamiMCP(t *testing.T) {
	o := nouEntornOrg(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	}
	ruta, err := rutaConfigClient("cursor", runtime.GOOS, home, os.Getenv("APPDATA"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	original := map[string]any{
		"mcpServers": map[string]any{
			"altre": map[string]any{"command": "npx", "args": []any{"-y", "servidor-x"}},
			"9xadn": map[string]any{"command": filepath.Join(home, "vell", "xen-node"), "args": []any{"mcp"}},
		},
		"altraClau": true,
	}
	raw, _ := json.MarshalIndent(original, "", "  ")
	if err := os.WriteFile(ruta, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	fets := o.n.autoReparaCamiMCP(o.e.bustia, io.Discard)
	if len(fets) != 1 || fets[0] != "cursor" {
		t.Fatalf("reparats: %v", fets)
	}
	m := llegeixMapa(t, ruta)
	srv := m["mcpServers"].(map[string]any)
	if _, ok := srv["altre"]; !ok {
		t.Fatal("s'ha perdut l'altre servidor MCP")
	}
	if m["altraClau"] != true {
		t.Fatal("s'ha perdut una clau aliena")
	}
	actual, _ := o.n.servidorMCP(o.e.bustia)["command"].(string)
	ent := srv["9xadn"].(map[string]any)
	if !mateixCamiBinari(ent["command"].(string), actual) {
		t.Fatalf("command = %v, vol %s", ent["command"], actual)
	}

	rutaC, err := rutaConfigClient("claude", runtime.GOOS, home, os.Getenv("APPDATA"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(rutaC), 0o700); err != nil {
		t.Fatal(err)
	}
	sense := []byte(`{"mcpServers":{"altre":{"command":"npx"}}}` + "\n")
	if err := os.WriteFile(rutaC, sense, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = o.n.autoReparaCamiMCP(o.e.bustia, io.Discard)
	despres, err := os.ReadFile(rutaC)
	if err != nil || string(despres) != string(sense) {
		t.Fatalf("una config sense 9xadn s'ha tocat: %s", despres)
	}
}

func TestAutoReparaNoTocaEmbolcall(t *testing.T) {
	o := nouEntornOrg(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	}
	ruta, err := rutaConfigClient("cursor", runtime.GOOS, home, os.Getenv("APPDATA"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	embolcall := filepath.Join(home, "launch-9xadn.sh")
	original := map[string]any{
		"mcpServers": map[string]any{
			"9xadn": map[string]any{"command": embolcall, "args": []any{"mcp"}},
		},
	}
	raw, _ := json.MarshalIndent(original, "", "  ")
	if err := os.WriteFile(ruta, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if fets := o.n.autoReparaCamiMCP(o.e.bustia, io.Discard); len(fets) != 0 {
		t.Fatalf("un embolcall no s'havia de reescriure: %v", fets)
	}
	m := llegeixMapa(t, ruta)
	ent := m["mcpServers"].(map[string]any)["9xadn"].(map[string]any)
	if ent["command"] != embolcall {
		t.Fatalf("command = %v, vol %s", ent["command"], embolcall)
	}
	for _, nom := range []string{"xen-node", "xen-node.exe", "xen-node-windows-amd64.exe", "xen-node-darwin-arm64"} {
		if !esBinariXenNode(filepath.Join(home, nom)) {
			t.Errorf("%s havia de comptar com a binari xen-node", nom)
		}
	}
	if esBinariXenNode(embolcall) {
		t.Fatal("launch-9xadn.sh no és un binari xen-node")
	}
}

func TestCampDecideixPendentDetall(t *testing.T) {
	raw, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	i := strings.Index(s, "function campDecideixPendent()")
	if i < 0 {
		t.Fatal("falta campDecideixPendent")
	}
	tros := s[i:]
	if j := strings.Index(tros[1:], "\nfunction "); j >= 0 {
		tros = tros[:j+1]
	}
	for _, cal := range []string{"detallExec(ex)", "home.now", "x.about", "home.why", "x.looked", `id: 'q-tot'`, "x.full", "x.yesNote", "home.ifNo", "aria-describedby"} {
		if !strings.Contains(tros, cal) {
			t.Errorf("campDecideixPendent sense %s", cal)
		}
	}
}

func TestPanellV0048NavIVersio(t *testing.T) {
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{"['explora', 'explore'", "['configuracio', 'settings'", "versioPeu", "0.06.11"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/i18n.js")
	text := string(tx)
	for _, cal := range []string{"'nav.explore': ['Exploration', 'Exploració', 'Exploración']", "'nav.replica': ['Replication', 'Rèplica', 'Réplica']", "9xADN v{v}"} {
		if !strings.Contains(text, cal) {
			t.Errorf("textos sense %s", cal)
		}
	}
	if strings.Contains(text, "Cursor") || strings.Contains(s, "Cursor") {
		t.Error("el panell no pot dir Cursor")
	}
	for _, p := range []string{"worm", "gusano"} {
		if strings.Contains(strings.ToLower(text+s), p) {
			t.Errorf("text prohibit %q", p)
		}
	}
}
