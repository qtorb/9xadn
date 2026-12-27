package telemetria

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type rebut struct {
	mu   sync.Mutex
	coss [][]byte
	ua   []string
	ct   []string
}

func servidor(t *testing.T, retarda time.Duration) (*httptest.Server, *rebut) {
	t.Helper()
	r := &rebut{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if retarda > 0 {
			select {
			case <-time.After(retarda):
			case <-req.Context().Done():
				return
			}
		}
		b, _ := io.ReadAll(req.Body)
		r.mu.Lock()
		r.coss = append(r.coss, b)
		r.ua = append(r.ua, req.Header.Get("User-Agent"))
		r.ct = append(r.ct, req.Header.Get("Content-Type"))
		r.mu.Unlock()
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(s.Close)
	return s, r
}

func (r *rebut) n() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.coss)
}

func net(t *testing.T) {
	t.Helper()
	t.Setenv("DO_NOT_TRACK", "")
	os.Unsetenv("DO_NOT_TRACK")
	os.Unsetenv("XEN_TELEMETRIA")
}

func TestPerDefecteActivaOptOut(t *testing.T) {
	net(t)
	s, r := servidor(t, 0)
	c := NouAmbEndpoint(t.TempDir(), "0.04.1", s.URL)
	if e := c.EstatActual(); e.Activa || e.BloquejadaEnv || len(e.Events) != 5 {
		t.Fatalf("estat per defecte: %+v", e)
	}
	c.Envia(EventAppStart, nil)
	c.Espera()
	if r.n() != 0 {
		t.Fatalf("enviaments per defecte: %d", r.n())
	}
	if err := c.DesaPreferencia(true); err != nil {
		t.Fatal(err)
	}
	c.Envia(EventAppStart, nil)
	c.Espera()
	if r.n() != 1 {
		t.Fatalf("enviaments: %d", r.n())
	}
	var cos struct {
		Type    string `json:"type"`
		Payload struct {
			Website, Hostname, URL, Name string
			Data                         map[string]string
		} `json:"payload"`
	}
	if err := json.Unmarshal(r.coss[0], &cos); err != nil {
		t.Fatal(err)
	}
	p := cos.Payload
	if cos.Type != "event" || p.Website != WebsiteID || p.Hostname != "app.9xadn.com" || p.URL != "/app/app_start" || p.Name != "app_start" {
		t.Fatalf("payload: %s", r.coss[0])
	}
	if len(p.Data) != 3 || p.Data["version"] != "0.04.1" || p.Data["os"] != runtime.GOOS || p.Data["arch"] != runtime.GOARCH {
		t.Fatalf("data: %v", p.Data)
	}
	if !strings.HasPrefix(r.ua[0], "9xADN/0.04.1 (") || strings.Contains(r.ua[0], "Go-http-client") || r.ct[0] != "application/json" {
		t.Fatalf("capçaleres: %q %q", r.ua[0], r.ct[0])
	}
}

func TestProduccioNoEnviaDurantProves(t *testing.T) {
	net(t)
	c := Nou(t.TempDir(), "0.04.1")
	if c.endpoint != EndpointUmami || c.Activa() {
		t.Fatalf("el client de producció no pot enviar durant les proves")
	}
	buit := nou(t.TempDir(), "0.04.1", "", true)
	if buit.Activa() {
		t.Fatalf("endpoint buit ha d'estar desactivat")
	}
}

func TestDesactivarPersisteixIAtura(t *testing.T) {
	net(t)
	casa := t.TempDir()
	s, r := servidor(t, 0)
	c := NouAmbEndpoint(casa, "0.04.1", s.URL)
	if err := c.DesaPreferencia(false); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(filepath.Join(casa, FitxerPreferencia))
	if err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("fitxer: %v", err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %o", fi.Mode().Perm())
	}
	// Un client nou (reinici) manté la tria.
	c2 := NouAmbEndpoint(casa, "0.04.1", s.URL)
	if c2.EstatActual().Activa {
		t.Fatal("la desactivació no persisteix")
	}
	c2.Envia(EventAppStart, nil)
	c2.Espera()
	if r.n() != 0 {
		t.Fatalf("ha enviat estant desactivada: %d", r.n())
	}
	if err := c2.DesaPreferencia(true); err != nil {
		t.Fatal(err)
	}
	c2.Envia(EventSyncPaired, nil)
	c2.Espera()
	if r.n() != 1 {
		t.Fatalf("reactivada: %d", r.n())
	}
	entrades, _ := os.ReadDir(casa)
	for _, e := range entrades {
		if strings.HasPrefix(e.Name(), ".tmp-") {
			t.Errorf("temporal residual: %s", e.Name())
		}
	}
}

func TestVariablesEntorn(t *testing.T) {
	for _, cas := range []struct{ k, v string }{{"DO_NOT_TRACK", "1"}, {"XEN_TELEMETRIA", "0"}, {"XEN_TELEMETRIA", "false"}, {"XEN_TELEMETRIA", "FALSE"}} {
		t.Run(cas.k+"="+cas.v, func(t *testing.T) {
			net(t)
			t.Setenv(cas.k, cas.v)
			s, r := servidor(t, 0)
			c := NouAmbEndpoint(t.TempDir(), "0.04.1", s.URL)
			e := c.EstatActual()
			if e.Activa || !e.BloquejadaEnv {
				t.Fatalf("estat: %+v", e)
			}
			c.Envia(EventAppStart, nil)
			c.Espera()
			if r.n() != 0 {
				t.Fatalf("ha enviat amb %s=%s", cas.k, cas.v)
			}
		})
	}
	net(t)
	t.Setenv("DO_NOT_TRACK", "0")
	if BloquejadaEnv() {
		t.Fatal("DO_NOT_TRACK=0 no bloqueja")
	}
}

func TestEnllacSimbolicRebutjat(t *testing.T) {
	net(t)
	casa := t.TempDir()
	fora := filepath.Join(t.TempDir(), "fora.json")
	if err := os.WriteFile(fora, []byte(`{"activa":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fora, filepath.Join(casa, FitxerPreferencia)); err != nil {
		t.Skipf("sense enllaços simbòlics: %v", err)
	}
	s, r := servidor(t, 0)
	c := NouAmbEndpoint(casa, "0.04.1", s.URL)
	if _, err := c.Preferencia(); err == nil {
		t.Fatal("ha llegit a través d'un enllaç simbòlic")
	}
	if c.EstatActual().Activa {
		t.Fatal("activa amb preferència no segura")
	}
	c.Envia(EventAppStart, nil)
	c.Espera()
	if r.n() != 0 {
		t.Fatal("ha enviat amb preferència enllaçada")
	}
	if err := c.DesaPreferencia(false); err == nil {
		t.Fatal("ha escrit a través d'un enllaç simbòlic")
	}
	if fi, err := os.Lstat(filepath.Join(casa, FitxerPreferencia)); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("l'enllaç s'ha substituït: %v", err)
	}
	if raw, _ := os.ReadFile(fora); string(raw) != `{"activa":true}` {
		t.Fatalf("el fitxer enllaçat ha canviat: %s", raw)
	}
}

func TestPreferenciaMalmesaDesactiva(t *testing.T) {
	net(t)
	for _, raw := range []string{`{`, `{}`, `{"activa":"si"}`, `{"activa":true,"extra":1}`, `{"activa":true} {}`} {
		casa := t.TempDir()
		if err := os.WriteFile(filepath.Join(casa, FitxerPreferencia), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		if NouAmbEndpoint(casa, "0.04.1", "http://127.0.0.1:9").EstatActual().Activa {
			t.Errorf("activa amb preferència malmesa %q", raw)
		}
	}
}

func TestSanejamentDades(t *testing.T) {
	net(t)
	s, r := servidor(t, 0)
	c := NouAmbEndpoint(t.TempDir(), "0.04.1", s.URL)
	if err := c.DesaPreferencia(true); err != nil {
		t.Fatal(err)
	}
	secret := "Organisme secret /home/albert regla privada"
	for _, e := range []struct {
		ev string
		p  map[string]string
	}{
		{EventOrganismCreated, map[string]string{"template": secret, "nom": secret}},
		{EventOrganismCreated, map[string]string{"template": "project-guardian"}},
		{EventAssistantConnected, map[string]string{"assistant": secret}},
		{EventAssistantConnected, map[string]string{"assistant": "grok-build"}},
		{EventTemplateExported, map[string]string{"kind": secret}},
		{EventSyncPaired, map[string]string{"node": secret}},
		{"app_inventat", map[string]string{"x": secret}},
	} {
		c.Envia(e.ev, e.p)
		c.Espera()
	}
	if r.n() != 6 {
		t.Fatalf("enviaments: %d", r.n())
	}
	tot := ""
	plantilles := map[string]int{}
	for _, b := range r.coss {
		tot += string(b)
		var cos struct {
			Payload struct {
				Name string
				Data map[string]string
			} `json:"payload"`
		}
		_ = json.Unmarshal(b, &cos)
		for k := range cos.Payload.Data {
			if k != "version" && k != "os" && k != "arch" && k != "template" && k != "assistant" && k != "kind" {
				t.Errorf("camp no permès %q a %s", k, b)
			}
		}
		if cos.Payload.Name == EventOrganismCreated {
			plantilles[cos.Payload.Data["template"]]++
		}
		if cos.Payload.Name == EventTemplateExported && cos.Payload.Data["kind"] != "template" {
			t.Errorf("kind: %s", b)
		}
	}
	if strings.Contains(tot, "secret") || strings.Contains(tot, "albert") || strings.Contains(tot, "/home") || strings.Contains(tot, "inventat") {
		t.Fatalf("fuita: %s", tot)
	}
	if plantilles["custom"] != 1 || plantilles["project-guardian"] != 1 {
		t.Fatalf("plantilles: %v", plantilles)
	}
}

func TestXarxaCaigudaOLentaNoBloqueja(t *testing.T) {
	net(t)
	// Servidor tancat: connexió refusada.
	s, _ := servidor(t, 0)
	mort := s.URL
	s.Close()
	c := NouAmbEndpoint(t.TempDir(), "0.04.1", mort)
	inici := time.Now()
	c.Envia(EventAppStart, nil)
	if d := time.Since(inici); d > 200*time.Millisecond {
		t.Fatalf("Envia ha bloquejat %v", d)
	}
	c.Espera()

	// Servidor lent: no bloqueja qui crida i l'enviament acaba pel temps màxim.
	lent, _ := servidor(t, 10*time.Second)
	c = NouAmbEndpoint(t.TempDir(), "0.04.1", lent.URL)
	inici = time.Now()
	for i := 0; i < 10; i++ {
		c.Envia(EventAppStart, nil)
	}
	if d := time.Since(inici); d > 200*time.Millisecond {
		t.Fatalf("Envia ha bloquejat %v amb servidor lent", d)
	}
	inici = time.Now()
	c.EsperaEnviaments(TempsMaxim + time.Second)
	if d := time.Since(inici); d > TempsMaxim+2*time.Second {
		t.Fatalf("els enviaments han trigat %v", d)
	}
}
