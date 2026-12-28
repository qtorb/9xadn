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

func (r *rebut) ultim() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.coss) == 0 {
		return nil
	}
	return r.coss[len(r.coss)-1]
}

func net(t *testing.T) {
	t.Helper()
	t.Setenv("DO_NOT_TRACK", "")
	os.Unsetenv("DO_NOT_TRACK")
	os.Unsetenv("XEN_TELEMETRIA")
	os.Unsetenv("XEN_TELEMETRY_CHANNEL")
}

func payload(t *testing.T, raw []byte) (string, map[string]string) {
	t.Helper()
	var cos struct {
		Type    string `json:"type"`
		Payload struct {
			Website, Hostname, URL, Name string
			Data                         map[string]string
		} `json:"payload"`
	}
	if err := json.Unmarshal(raw, &cos); err != nil {
		t.Fatal(err)
	}
	return cos.Payload.Name, cos.Payload.Data
}

func TestPerDefecteActivaOptOut(t *testing.T) {
	net(t)
	s, r := servidor(t, 0)
	casa := t.TempDir()
	c := NouAmbEndpoint(casa, "0.04.9", s.URL)
	if e := c.EstatActual(); !e.Activa || e.BloquejadaEnv || len(e.Events) != 10 {
		t.Fatalf("estat per defecte: %+v", e)
	}
	c.Envia(EventAppFirstRun, nil)
	c.Espera()
	if r.n() != 1 {
		t.Fatalf("enviaments: %d", r.n())
	}
	nom, d := payload(t, r.ultim())
	if nom != EventAppFirstRun {
		t.Fatalf("nom: %s", nom)
	}
	if d["version"] != "0.04.9" || d["os"] != runtime.GOOS || d["arch"] != runtime.GOARCH || d["channel"] != "dev" || d["lang"] != "en" {
		t.Fatalf("data: %v", d)
	}
	if len(d) != 5 {
		t.Fatalf("propietats extra: %v", d)
	}
	raw, err := os.ReadFile(filepath.Join(casa, FitxerDarrer))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(raw)) != strings.TrimSpace(string(r.ultim())) {
		t.Fatalf("last-telemetry.json no coincideix: %s vs %s", raw, r.ultim())
	}
	fi, _ := os.Lstat(filepath.Join(casa, FitxerDarrer))
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos last-telemetry: %o", fi.Mode().Perm())
	}
	if !strings.HasPrefix(r.ua[0], "9xADN/0.04.9 (") || strings.Contains(r.ua[0], "Go-http-client") || r.ct[0] != "application/json" {
		t.Fatalf("capçaleres: %q %q", r.ua[0], r.ct[0])
	}
}

func TestProduccioNoEnviaDurantProves(t *testing.T) {
	net(t)
	c := Nou(t.TempDir(), "0.04.9")
	if c.endpoint != EndpointUmami || c.Activa() {
		t.Fatalf("el client de producció no pot enviar durant les proves")
	}
	buit := nou(t.TempDir(), "0.04.9", "", true)
	if buit.Activa() {
		t.Fatalf("endpoint buit ha d'estar desactivat")
	}
}

func TestDesactivarPersisteixIAtura(t *testing.T) {
	net(t)
	casa := t.TempDir()
	s, r := servidor(t, 0)
	c := NouAmbEndpoint(casa, "0.04.9", s.URL)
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
	c2 := NouAmbEndpoint(casa, "0.04.9", s.URL)
	if c2.EstatActual().Activa {
		t.Fatal("la desactivació no persisteix")
	}
	c2.Envia(EventAppFirstRun, nil)
	c2.Espera()
	if r.n() != 0 {
		t.Fatalf("ha enviat estant desactivada: %d", r.n())
	}
	if _, err := os.Lstat(filepath.Join(casa, FitxerDarrer)); err == nil {
		t.Fatal("ha escrit last-telemetry.json amb opt-out")
	}
	if err := c2.DesaPreferencia(true); err != nil {
		t.Fatal(err)
	}
	c2.Envia(EventFirstApproval, nil)
	c2.Espera()
	if r.n() != 1 {
		t.Fatalf("reactivada: %d", r.n())
	}
}

func TestZeroEnviamentEnOptOutNiTanSolsOptOut(t *testing.T) {
	net(t)
	s, r := servidor(t, 0)
	c := NouAmbEndpoint(t.TempDir(), "0.04.9", s.URL)
	if err := c.DesaPreferencia(false); err != nil {
		t.Fatal(err)
	}
	c.Arrenca()
	c.Envia(EventError, map[string]string{"area": "startup", "code": "other"})
	c.Espera()
	if r.n() != 0 {
		t.Fatalf("opt-out ha enviat: %d", r.n())
	}
}

func TestVariablesEntorn(t *testing.T) {
	for _, cas := range []struct{ k, v string }{{"DO_NOT_TRACK", "1"}, {"XEN_TELEMETRIA", "0"}, {"XEN_TELEMETRIA", "false"}, {"XEN_TELEMETRIA", "FALSE"}} {
		t.Run(cas.k+"="+cas.v, func(t *testing.T) {
			net(t)
			t.Setenv(cas.k, cas.v)
			s, r := servidor(t, 0)
			c := NouAmbEndpoint(t.TempDir(), "0.04.9", s.URL)
			e := c.EstatActual()
			if e.Activa || !e.BloquejadaEnv {
				t.Fatalf("estat: %+v", e)
			}
			c.Envia(EventAppFirstRun, nil)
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
	c := NouAmbEndpoint(casa, "0.04.9", s.URL)
	if _, err := c.Preferencia(); err == nil {
		t.Fatal("ha llegit a través d'un enllaç simbòlic")
	}
	if c.EstatActual().Activa {
		t.Fatal("activa amb preferència no segura")
	}
	c.Envia(EventAppFirstRun, nil)
	c.Espera()
	if r.n() != 0 {
		t.Fatal("ha enviat amb preferència enllaçada")
	}
	if err := c.DesaPreferencia(false); err == nil {
		t.Fatal("ha escrit a través d'un enllaç simbòlic")
	}
}

func TestPreferenciaMalmesaDesactiva(t *testing.T) {
	net(t)
	for _, raw := range []string{`{`, `{}`, `{"activa":"si"}`, `{"activa":true,"extra":1}`, `{"activa":true} {}`} {
		casa := t.TempDir()
		if err := os.WriteFile(filepath.Join(casa, FitxerPreferencia), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		if NouAmbEndpoint(casa, "0.04.9", "http://127.0.0.1:9").EstatActual().Activa {
			t.Errorf("activa amb preferència malmesa %q", raw)
		}
	}
}

func TestLlistaTancadaRebutja(t *testing.T) {
	net(t)
	s, r := servidor(t, 0)
	c := NouAmbEndpoint(t.TempDir(), "0.04.9", s.URL)
	secret := "Organisme secret /home/albert regla privada timeout from disk"
	casos := []struct {
		ev string
		p  map[string]string
	}{
		{"app_start", nil},
		{"app_inventat", map[string]string{"x": secret}},
		{EventOrganismCreated, map[string]string{"origin": "template", "template": secret}},
		{EventOrganismCreated, map[string]string{"origin": "template", "template": "seo", "nom": secret}},
		{EventOrganismCreated, map[string]string{"origin": "scratch", "template": "none", "path": "/tmp/x"}},
		{EventMCPConnectFailed, map[string]string{"assistant": "claude_desktop", "code": secret}},
		{EventMCPConnected, map[string]string{"assistant": "claude-desktop"}},
		{EventError, map[string]string{"area": "mcp", "code": "other", "msg": secret}},
		{EventError, map[string]string{"area": "startup", "code": secret}},
		{EventAppDay, map[string]string{"age": "99"}},
		{EventExplorationRun, map[string]string{"sensor": "wifi_posture", "result": "ok", "ssid": "HomeNet"}},
		{EventAppFirstRun, map[string]string{"first_run_date": "2026-12-28"}},
	}
	for _, e := range casos {
		c.Envia(e.ev, e.p)
		c.Espera()
	}
	if r.n() != 0 {
		t.Fatalf("ha enviat esdeveniments fora de llista: %d %s", r.n(), r.ultim())
	}
	c.Envia(EventOrganismCreated, map[string]string{"origin": "template", "template": "seo"})
	c.Espera()
	c.Envia(EventMCPConnected, map[string]string{"assistant": "grok_build"})
	c.Espera()
	c.Envia(EventError, map[string]string{"area": "sensor", "code": "ssrf_blocked"})
	c.Espera()
	if r.n() != 3 {
		t.Fatalf("vàlids: %d", r.n())
	}
	tot := ""
	for _, b := range r.coss {
		tot += string(b)
		_, d := payload(t, b)
		for k, v := range d {
			if strings.Contains(v, "secret") || strings.Contains(v, "/") || strings.Contains(v, "albert") {
				t.Errorf("valor prohibit %s=%s", k, v)
			}
		}
	}
	if strings.Contains(tot, "secret") || strings.Contains(tot, "albert") || strings.Contains(tot, "/home") || strings.Contains(tot, "HomeNet") {
		t.Fatalf("fuita: %s", tot)
	}
}

func TestCanalInternal(t *testing.T) {
	net(t)
	s, r := servidor(t, 0)
	casa := t.TempDir()
	t.Setenv("XEN_TELEMETRY_CHANNEL", "internal")
	c := NouAmbEndpoint(casa, "0.04.9", s.URL)
	c.Envia(EventFirstApproval, nil)
	c.Espera()
	_, d := payload(t, r.ultim())
	if d["channel"] != "internal" {
		t.Fatalf("channel env: %v", d)
	}

	net(t)
	casa2 := t.TempDir()
	if err := os.WriteFile(filepath.Join(casa2, FitxerIntern), []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s2, r2 := servidor(t, 0)
	c2 := NouAmbEndpoint(casa2, "0.04.9", s2.URL)
	c2.Envia(EventFirstApproval, nil)
	c2.Espera()
	_, d2 := payload(t, r2.ultim())
	if d2["channel"] != "internal" {
		t.Fatalf("channel fitxer: %v", d2)
	}
}

func TestCubEdat(t *testing.T) {
	casos := []struct{ desde, avui, vol string }{
		{"2026-12-28", "2026-12-28", "0"},
		{"2026-12-27", "2026-12-28", "1"},
		{"2026-12-26", "2026-12-28", "2-6"},
		{"2026-12-22", "2026-12-28", "2-6"},
		{"2026-12-21", "2026-12-28", "7-29"},
		{"2026-11-29", "2026-12-28", "7-29"},
		{"2026-11-28", "2026-12-28", "30+"},
		{"2026-01-01", "2026-12-28", "30+"},
	}
	for _, c := range casos {
		if got := CubEdat(c.desde, c.avui); got != c.vol {
			t.Errorf("%s → %s: %s (vol %s)", c.desde, c.avui, got, c.vol)
		}
	}
}

func TestArrencaFirstRunIAppDay(t *testing.T) {
	net(t)
	s, r := servidor(t, 0)
	casa := t.TempDir()
	c := NouAmbEndpoint(casa, "0.04.9", s.URL)
	c.ara = func() time.Time { return time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC) }
	c.Arrenca()
	c.Espera()
	if r.n() != 2 {
		t.Fatalf("primera arrencada: %d", r.n())
	}
	noms := map[string]int{}
	for _, b := range r.coss {
		n, d := payload(t, b)
		noms[n]++
		if strings.Contains(string(b), "2026-12-28") || strings.Contains(string(b), "first_run_date") {
			t.Fatalf("ha enviat la data: %s", b)
		}
		if n == EventAppDay && d["age"] != "0" {
			t.Fatalf("age: %v", d)
		}
	}
	if noms[EventAppFirstRun] != 1 || noms[EventAppDay] != 1 {
		t.Fatalf("noms: %v", noms)
	}
	c.Arrenca()
	c.Espera()
	if r.n() != 2 {
		t.Fatalf("segona arrencada el mateix dia: %d", r.n())
	}
	c.ara = func() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) }
	c.Arrenca()
	c.Espera()
	if r.n() != 3 {
		t.Fatalf("dia següent: %d", r.n())
	}
	n, d := payload(t, r.ultim())
	if n != EventAppDay || d["age"] != "1" {
		t.Fatalf("D1: %s %v", n, d)
	}
}

func TestPrimeraAprovacioUnCop(t *testing.T) {
	net(t)
	s, r := servidor(t, 0)
	c := NouAmbEndpoint(t.TempDir(), "0.04.9", s.URL)
	c.MarcaPrimeraAprovacio()
	c.MarcaPrimeraAprovacio()
	c.Espera()
	if r.n() != 1 {
		t.Fatalf("first_approval: %d", r.n())
	}
}

func TestXarxaCaigudaOLentaNoBloqueja(t *testing.T) {
	net(t)
	s, _ := servidor(t, 0)
	mort := s.URL
	s.Close()
	c := NouAmbEndpoint(t.TempDir(), "0.04.9", mort)
	inici := time.Now()
	c.Envia(EventAppFirstRun, nil)
	if d := time.Since(inici); d > 200*time.Millisecond {
		t.Fatalf("Envia ha bloquejat %v", d)
	}
	c.Espera()

	lent, _ := servidor(t, 10*time.Second)
	c = NouAmbEndpoint(t.TempDir(), "0.04.9", lent.URL)
	inici = time.Now()
	for i := 0; i < 10; i++ {
		c.Envia(EventAppFirstRun, nil)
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
