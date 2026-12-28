//go:build !js

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/telemetria"
)

type umamiFals struct {
	mu   sync.Mutex
	coss []string
}

func (u *umamiFals) tots() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string(nil), u.coss...)
}

func (u *umamiFals) noms() []string {
	var out []string
	for _, b := range u.tots() {
		var c struct {
			Payload struct{ Name string } `json:"payload"`
		}
		_ = json.Unmarshal([]byte(b), &c)
		out = append(out, c.Payload.Name)
	}
	return out
}

func entornTelemetria(t *testing.T) (*entornOrg, *telemetria.Client, *umamiFals) {
	t.Helper()
	t.Setenv("DO_NOT_TRACK", "")
	os.Unsetenv("DO_NOT_TRACK")
	os.Unsetenv("XEN_TELEMETRIA")
	u := &umamiFals{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		u.mu.Lock()
		u.coss = append(u.coss, string(b))
		u.mu.Unlock()
	}))
	t.Cleanup(s.Close)
	o := nouEntornOrg(t)
	c := telemetria.NouAmbEndpoint(o.casa, versioApp, s.URL)
	o.n.tel = c
	return o, c, u
}

func esperaN(t *testing.T, c *telemetria.Client, u *umamiFals, n int) []string {
	t.Helper()
	c.Espera()
	noms := u.noms()
	if len(noms) != n {
		t.Fatalf("esdeveniments: %v (esperats %d)", noms, n)
	}
	return noms
}

func TestTelemetriaAPIEstatIToggle(t *testing.T) {
	o, c, u := entornTelemetria(t)
	code, body := o.get("/api/telemetria")
	var e telemetria.Estat
	if code != 200 || json.Unmarshal([]byte(body), &e) != nil || !e.Activa || e.BloquejadaEnv || len(e.Events) != 10 {
		t.Fatalf("GET: %d %s", code, body)
	}
	if code, body := o.post("/api/telemetria", `{"activa":false}`); code != 200 || !strings.Contains(body, `"activa":false`) {
		t.Fatalf("POST off: %d %s", code, body)
	}
	if _, err := os.Lstat(filepath.Join(o.casa, telemetria.FitxerPreferencia)); err != nil {
		t.Fatal(err)
	}
	if code, body := o.get("/api/telemetria"); code != 200 || !strings.Contains(body, `"activa":false`) {
		t.Fatalf("GET després d'apagar: %d %s", code, body)
	}
	if code, _ := o.post("/api/organismes", `{"nom":"Privat","missio":"secret","plantilla_id":"personal-sentinel"}`); code != 200 {
		t.Fatalf("crea: %d", code)
	}
	esperaN(t, c, u, 0)
	if _, err := os.Lstat(filepath.Join(o.casa, telemetria.FitxerDarrer)); err == nil {
		t.Fatal("opt-out ha escrit last-telemetry.json")
	}
	if code, _ := o.post("/api/telemetria", `{"activa":true}`); code != 200 {
		t.Fatalf("POST on: %d", code)
	}
	if code, _ := o.post("/api/telemetria", `{}`); code != 400 {
		t.Errorf("POST sense activa: %d", code)
	}
	if code, _ := o.post("/api/telemetria", `{"activa":true,"extra":1}`); code != 400 {
		t.Errorf("POST camp desconegut: %d", code)
	}
}

func TestTelemetriaAPISeguretat(t *testing.T) {
	o, _, _ := entornTelemetria(t)
	c := o.c
	if code, _ := c.fes("POST", "/api/telemetria", "", "", "same-origin", "application/json", `{"activa":false}`); code != 403 {
		t.Errorf("POST sense Origin: %d", code)
	}
	if code, _ := c.fes("POST", "/api/telemetria", "", "http://malicios.example", "cross-site", "application/json", `{"activa":false}`); code != 403 {
		t.Errorf("POST Origin estrany: %d", code)
	}
	if code, _ := c.fes("POST", "/api/telemetria", "", "http://"+c.host, "cross-site", "application/json", `{"activa":false}`); code != 403 {
		t.Errorf("POST cross-site: %d", code)
	}
	if code, _ := c.fes("POST", "/api/telemetria", "malicios.example", "http://"+c.host, "same-origin", "application/json", `{"activa":false}`); code != 403 {
		t.Errorf("POST Host estrany: %d", code)
	}
	if code, _ := c.fes("POST", "/api/telemetria", "", "http://"+c.host, "same-origin", "text/plain", `{"activa":false}`); code != 415 {
		t.Errorf("POST tipus: %d", code)
	}
	if code, _ := c.fes("GET", "/api/telemetria", "malicios.example", "", "", "", ""); code != 403 {
		t.Errorf("GET Host estrany: %d", code)
	}
	if code, _ := c.fes("GET", "/api/telemetria", "", "", "cross-site", "", ""); code != 403 {
		t.Errorf("GET cross-site: %d", code)
	}
	if _, err := os.Lstat(filepath.Join(o.casa, telemetria.FitxerPreferencia)); err == nil {
		t.Errorf("una petició rebutjada ha desat la preferència")
	}
}

func TestTelemetriaAPIEnllacSimbolic(t *testing.T) {
	o, _, _ := entornTelemetria(t)
	fora := filepath.Join(t.TempDir(), "fora.json")
	if err := os.WriteFile(fora, []byte(`{"activa":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fora, filepath.Join(o.casa, telemetria.FitxerPreferencia)); err != nil {
		t.Skipf("sense enllaços simbòlics: %v", err)
	}
	if code, body := o.get("/api/telemetria"); code != 200 || !strings.Contains(body, `"activa":false`) {
		t.Errorf("GET amb enllaç: %d %s", code, body)
	}
	if code, _ := o.post("/api/telemetria", `{"activa":false}`); code != 409 {
		t.Errorf("POST amb enllaç: %d", code)
	}
	if raw, _ := os.ReadFile(fora); string(raw) != `{"activa":true}` {
		t.Errorf("fitxer enllaçat modificat: %s", raw)
	}
}

func TestTelemetriaEsdevenimentsOrganismes(t *testing.T) {
	o, c, u := entornTelemetria(t)
	if code, body := o.post("/api/organismes", `{"nom":"El meu client secret","missio":"Missió privada","plantilla_id":"project-guardian"}`); code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	noms := esperaN(t, c, u, 1)
	if noms[0] != "organism_created" || !strings.Contains(u.tots()[0], `"origin":"template"`) || !strings.Contains(u.tots()[0], `"template":"custom"`) {
		t.Fatalf("crea: %v", u.tots())
	}
	if code, _ := o.post("/api/organismes", `{"nom":"Nom personal","missio":"Una altra missió"}`); code != 200 {
		t.Fatalf("crea custom: %d", code)
	}
	esperaN(t, c, u, 2)
	if !strings.Contains(u.tots()[1], `"origin":"scratch"`) || !strings.Contains(u.tots()[1], `"template":"none"`) {
		t.Fatalf("custom: %s", u.tots()[1])
	}
	if code, _ := o.post("/api/organismes", `{"nom":""}`); code == 200 {
		t.Fatalf("creació invàlida acceptada")
	}
	esperaN(t, c, u, 2)
	if code, _ := o.get("/api/organismes/exporta?id=multi-llm-context"); code != 200 {
		t.Fatalf("exporta plantilla: %d", code)
	}
	if code, _ := o.get("/api/organismes/exporta-complet?id=multi-llm-context"); code != 200 {
		t.Fatalf("exporta paquet: %d", code)
	}
	esperaN(t, c, u, 2)
	tot := strings.Join(u.tots(), "\n")
	for _, privat := range []string{"secret", "Missi", "personal", o.casa, "nom-personal", "El meu"} {
		if strings.Contains(tot, privat) {
			t.Errorf("fuita de %q: %s", privat, tot)
		}
	}
	for _, b := range u.tots() {
		if !strings.Contains(b, `"hostname":"app.9xadn.com"`) || !strings.Contains(b, `"version":"`+versioApp+`"`) {
			t.Errorf("payload: %s", b)
		}
		if strings.Contains(b, `"install`) || strings.Contains(b, o.casa) {
			t.Errorf("identificador o ruta: %s", b)
		}
	}
	raw, err := os.ReadFile(filepath.Join(o.casa, telemetria.FitxerDarrer))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"organism_created"`) {
		t.Fatalf("last-telemetry.json: %s", raw)
	}
}

func TestTelemetriaEntornBloqueja(t *testing.T) {
	o, c, u := entornTelemetria(t)
	t.Setenv("DO_NOT_TRACK", "1")
	if code, body := o.get("/api/telemetria"); code != 200 || !strings.Contains(body, `"bloquejada_env":true`) || !strings.Contains(body, `"activa":false`) {
		t.Fatalf("GET: %d %s", code, body)
	}
	if code, _ := o.post("/api/organismes", `{"nom":"X","plantilla_id":"multi-llm-context"}`); code != 200 {
		t.Fatal("crea")
	}
	esperaN(t, c, u, 0)
}

func TestTelemetriaProduccioMaiDurantProves(t *testing.T) {
	o := nouEntornOrg(t)
	c := o.n.telemetria()
	if c == nil || c.Activa() {
		t.Fatal("la telemetria de producció no pot estar activa durant les proves")
	}
}

func TestTelemetriaServidorCaigutNoBloqueja(t *testing.T) {
	o, _, _ := entornTelemetria(t)
	mort := httptest.NewServer(http.NotFoundHandler())
	mort.Close()
	o.n.tel = telemetria.NouAmbEndpoint(o.casa, versioApp, mort.URL)
	inici := time.Now()
	if code, _ := o.post("/api/organismes", `{"nom":"X","plantilla_id":"multi-llm-context"}`); code != 200 {
		t.Fatalf("crea: %d", code)
	}
	if d := time.Since(inici); d > 2*time.Second {
		t.Fatalf("la creació ha trigat %v", d)
	}
}

func TestTelemetriaAssistentNormalitzat(t *testing.T) {
	for in, want := range map[string]string{"claude": "claude_desktop", "cursor": "grok_build", "altra-cosa": "", "": ""} {
		if got := assistentTelemetria(in); got != want {
			t.Errorf("%q: %s", in, got)
		}
	}
}

func TestTelemetriaPanellMostraInterruptor(t *testing.T) {
	for _, f := range []string{"panell/index.html", "panell/panell.js"} {
		raw, err := panellFS.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		if !strings.Contains(s, "telemetria") && !strings.Contains(s, "telemetry") {
			t.Errorf("%s sense interruptor de mètriques", f)
		}
		if strings.Contains(s, "No envia telemetria") || strings.Contains(s, "sends no telemetry") {
			t.Errorf("%s encara diu que no envia telemetria", f)
		}
	}
	js, _ := panellFS.ReadFile("panell/panell.js")
	if !strings.Contains(string(js), "Anonymous usage metrics (version, OS, 10 closed events") {
		t.Error("falta el text en anglès")
	}
}

func TestTelemetriaCanalInternalFitxer(t *testing.T) {
	o, c, u := entornTelemetria(t)
	if err := os.WriteFile(filepath.Join(o.casa, telemetria.FitxerIntern), []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.Envia(telemetria.EventFirstApproval, nil)
	noms := esperaN(t, c, u, 1)
	if noms[0] != "first_approval" || !strings.Contains(u.tots()[0], `"channel":"internal"`) {
		t.Fatalf("channel: %v", u.tots())
	}
}
