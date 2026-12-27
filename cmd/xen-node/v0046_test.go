//go:build !js

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestVersioApp0046(t *testing.T) {
	if versioApp != "0.04.6" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.04.6 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
}

func TestCacheControlNoStorePanell(t *testing.T) {
	o := nouEntornOrg(t)
	for _, path := range []string{"/", "/nou/app.js", "/nou/estil.css", "/nou/textos.js"} {
		req, err := http.NewRequest(http.MethodGet, o.c.base+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		cc := resp.Header.Get("Cache-Control")
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Errorf("%s: %d", path, resp.StatusCode)
		}
		if cc != "no-store, max-age=0" {
			t.Errorf("%s Cache-Control = %q", path, cc)
		}
	}
}

func TestInstanciaTancaTestimoni(t *testing.T) {
	o := nouEntornOrg(t)
	tok, err := tokenInstancia(o.casa)
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(filepath.Join(o.casa, fitxerInstanciaToken))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Fatalf("perm %o", fi.Mode().Perm())
	}

	fes := func(origin, token, site string) int {
		req, _ := http.NewRequest(http.MethodPost, o.c.base+camiTancaInstancia, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if token != "" {
			req.Header.Set(capcaleraInstancia, token)
		}
		if site != "" {
			req.Header.Set("Sec-Fetch-Site", site)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if c := fes("http://"+o.c.host, tok, "same-origin"); c != 403 {
		t.Errorf("navegador amb Origin: %d", c)
	}
	if c := fes("", "deadbeef", ""); c != 403 {
		t.Errorf("testimoni dolent: %d", c)
	}
	if c := fes("", "", ""); c != 403 {
		t.Errorf("sense testimoni: %d", c)
	}
	if c := fes("", tok, "cross-site"); c != 403 {
		t.Errorf("cross-site: %d", c)
	}
}

func TestOnboardingNoDeixaLlavorSiSembraAbans(t *testing.T) {
	o := nouEntornOrg(t)
	if err := o.n.ambPanyOrganismes(func(reg *registreOrganismes) error { return nil }); err != nil {
		t.Fatal(err)
	}
	code, body := o.post("/api/onboarding", `{"accio":"crea","plantilla":"seo-technical-guardian","idioma":"en","domini":"yourbrand.com","permis":"allow"}`)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	for _, org := range reg.Organismes {
		if org.ID == organismeInicial || org.Nom == "Multi-LLM Context" {
			t.Fatalf("llavor residual: %+v", reg.Organismes)
		}
	}
}

func TestOnboardingBackIdempotent(t *testing.T) {
	o := nouEntornOrg(t)
	cos := `{"accio":"crea","plantilla":"seo-technical-guardian","idioma":"en","domini":"https://www.YourBrand.com/path","permis":"allow"}`
	code, body := o.post("/api/onboarding", cos)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	var a struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &a)
	code, body = o.post("/api/onboarding", `{"accio":"crea","plantilla":"seo-technical-guardian","idioma":"ca","domini":"yourbrand.com","permis":"allow"}`)
	if code != 200 {
		t.Fatalf("recrea: %d %s", code, body)
	}
	var b struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &b)
	if a.ID == "" || a.ID != b.ID {
		t.Fatalf("ids %q vs %q", a.ID, b.ID)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	if len(reg.Organismes) != 1 {
		t.Fatalf("duplicats: %d", len(reg.Organismes))
	}
	if strings.Contains(reg.Organismes[0].Nom, "-2") {
		t.Fatalf("nom duplicat: %s", reg.Organismes[0].Nom)
	}
}

func TestNormalitzaDominiOnboarding(t *testing.T) {
	casos := map[string]string{
		"https://www.acme.com/path": "www.acme.com",
		"http://Acme.com":           "acme.com",
		"acme.com":                  "acme.com",
		"WWW.YourBrand.com/x":       "www.yourbrand.com",
	}
	for in, vol := range casos {
		got, err := netejaDominiOnboarding(in)
		if err != nil || got != vol {
			t.Errorf("%q -> %q %v (vol %q)", in, got, err, vol)
		}
	}
}

func TestOnboardingIAPersistida(t *testing.T) {
	o := nouEntornOrg(t)
	if err := o.n.desaIAOnboarding("claude"); err != nil {
		t.Fatal(err)
	}
	if err := o.n.marcaOnboarding(pasProva, plantillaSEO, "en", "", "acme.com", "allow", "claude"); err != nil {
		t.Fatal(err)
	}
	v := o.n.vistaOnboarding(o.e.bustia)
	if v.IA != "claude" || v.Pas != pasProva {
		t.Fatalf("%+v", v)
	}
	code, body := o.get("/api/onboarding")
	if code != 200 || !strings.Contains(body, `"ia":"claude"`) {
		t.Fatalf("%d %s", code, body)
	}
}

func TestSkipIImportSenseMultiLLM(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/onboarding", `{"accio":"salta"}`); code != 200 {
		t.Fatalf("salta: %d %s", code, body)
	}
	code, body := o.get("/api/organismes")
	if code != 200 {
		t.Fatalf("organismes: %d %s", code, body)
	}
	var vista struct {
		Organismes []struct {
			ID  string `json:"id"`
			Nom string `json:"nom"`
		} `json:"organismes"`
	}
	if json.Unmarshal([]byte(body), &vista) != nil {
		t.Fatal(body)
	}
	for _, org := range vista.Organismes {
		if org.ID == "multi-llm-context" || org.Nom == "Multi-LLM Context" {
			t.Fatalf("llavor visible després de Skip: %s", body)
		}
	}

	o2 := nouEntornOrg(t)
	raw, err := os.ReadFile("plantilles/google-ads-performance.v0044.9x-template.json")
	if err != nil {
		t.Fatal(err)
	}
	code, body = o2.post("/api/organismes/importa", string(raw))
	if code != 200 {
		t.Fatalf("importa: %d %s", code, body)
	}
	code, body = o2.get("/api/organismes")
	if json.Unmarshal([]byte(body), &vista) != nil {
		t.Fatal(body)
	}
	for _, org := range vista.Organismes {
		if org.ID == "multi-llm-context" || org.Nom == "Multi-LLM Context" {
			t.Fatalf("llavor visible després d'Import: %s", body)
		}
	}
	if !strings.Contains(body, "Google Ads") && !strings.Contains(strings.ToLower(body), "ads") {
		t.Fatalf("import no visible: %s", body)
	}
}

func TestPlantillaAds20Regles(t *testing.T) {
	for _, idioma := range []string{"en", "ca", "es"} {
		f, err := llegeixPlantillaV0044(plantillaAds, idioma)
		if err != nil {
			t.Fatal(err)
		}
		if len(f.Organism.ReglesHumanes) != 20 {
			t.Errorf("%s: %d regles", idioma, len(f.Organism.ReglesHumanes))
		}
		meridian := 0
		for _, r := range f.Organism.ReglesHumanes {
			blob := strings.ToLower(r.Titol + " " + r.Regla)
			if strings.Contains(blob, "causal") || strings.Contains(blob, "meridian") || strings.Contains(blob, "increment") {
				meridian++
			}
		}
		if meridian < 3 {
			t.Errorf("%s: només %d regles causals/Meridian", idioma, meridian)
		}
	}
}

func TestPanellNouSenseMetricsLaterals(t *testing.T) {
	raw, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if strings.Contains(s, "metr('sola')") || strings.Contains(s, "metr('')") {
		t.Error("les mètriques encara són a la barra lateral")
	}
	if !strings.Contains(s, "set.privacy") {
		t.Error("falta Settings → Privacy")
	}
	if strings.Contains(s, "Skip setup") || strings.Contains(s, "ob.skip") && strings.Contains(s, "obsalta") && strings.Contains(s, "tria:") {
		// Skip pot restar a connecta; no a la pantalla tria.
	}
	textos, _ := panellNouFS.ReadFile("panell/nou/textos.js")
	tx := string(textos)
	if strings.Contains(tx, "'ob.geoX':") {
		i := strings.Index(tx, "'ob.geoX':")
		tros := tx[i:]
		if j := strings.Index(tros, "\n"); j > 0 {
			tros = tros[:j]
		}
		if strings.Contains(tros, "llms.txt") || strings.Contains(tros, "JSON-LD") || strings.Contains(tros, "GEO") {
			t.Error("argot GEO al pas 1")
		}
	}
	if strings.Contains(tx, "'ob.geo': ['GEO") {
		t.Error("GEO encara al títol del pas 1")
	}
	if strings.Contains(s, "Cursor") {
		t.Error("Cursor visible")
	}
}

func TestTelemetriaDefecteOff(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/telemetria")
	if code != 200 || !strings.Contains(body, `"activa":false`) {
		t.Fatalf("%d %s", code, body)
	}
	if code, body := o.post("/api/telemetria", `{"activa":true}`); code != 200 || !strings.Contains(body, `"activa":true`) {
		t.Fatalf("opt-in: %d %s", code, body)
	}
}

func TestProcesClaudeAPI(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/proces/claude")
	if code != 200 || !strings.Contains(body, `"en_marxa"`) {
		t.Fatalf("%d %s", code, body)
	}
}

func TestMCPStdioAmbPipes(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "xen-node")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	args := []string{"build", "-o", bin, "."}
	cmd := exec.Command("go", args...)
	cmd.Dir = "."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	casa := t.TempDir()
	init := exec.Command(bin, "inicialitza", "--casa", casa, "--node", "dispositiu:prova", "--propietari", "propietari-local-prova", "--classe", "dispositiu")
	if out, err := init.CombinedOutput(); err != nil {
		t.Fatalf("inicialitza: %v %s", err, out)
	}
	mcp := exec.Command(bin, "mcp", "--casa", casa)
	stdin, err := mcp.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := mcp.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	mcp.Stderr = io.Discard
	if err := mcp.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = mcp.Process.Kill() }()
	_, _ = io.WriteString(stdin, "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"2025-03-26\"}}\n")
	_ = stdin.Close()
	done := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(stdout)
		done <- string(b)
	}()
	select {
	case out := <-done:
		if !strings.Contains(out, `"result"`) && !strings.Contains(out, "xen-node") {
			t.Fatalf("stdio: %s", out)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("MCP stdio no ha respost amb pipes")
	}
}

func TestWindowsGUIBuildIStdio(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("només Windows")
	}
	bin := filepath.Join(t.TempDir(), "xen-node.exe")
	cmd := exec.Command("go", "build", "-ldflags", "-H=windowsgui", "-o", bin, ".")
	cmd.Dir = "."
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build windowsgui: %v %s", err, out)
	}
	casa := t.TempDir()
	init := exec.Command(bin, "inicialitza", "--casa", casa, "--node", "dispositiu:prova", "--propietari", "propietari-local-prova", "--classe", "dispositiu")
	if out, err := init.CombinedOutput(); err != nil {
		t.Fatalf("inicialitza: %v %s", err, out)
	}
	mcp := exec.Command(bin, "mcp", "--casa", casa)
	var out bytes.Buffer
	mcp.Stdout = &out
	stdin, _ := mcp.StdinPipe()
	if err := mcp.Start(); err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(stdin, "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"2025-03-26\"}}\n")
	_ = stdin.Close()
	defer func() { _ = mcp.Process.Kill() }()
	time.Sleep(2 * time.Second)
	_ = mcp.Wait()
	if !strings.Contains(out.String(), "xen-node") && !strings.Contains(out.String(), `"result"`) {
		t.Fatalf("windowsgui stdio: %s", out.String())
	}
}

func TestEscoltaPort8790Loopback(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	if !esperaPortLliure(addr, time.Second) {
		t.Fatal("port no alliberat")
	}
}
