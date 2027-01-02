//go:build !js

package main

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDecideixActualitzacioWindows(t *testing.T) {
	casos := []struct {
		nom          string
		versioActual string
		versioInst   string
		hiHaActiva   bool
		versioActiva string
		want         accioActualitzacioWindows
	}{
		{"nova contra antiga activa", "0.06.12", "0.06.11", true, "0.06.11", accioActualitzaSubstitueix},
		{"nova contra antiga aturada", "0.06.12", "0.06.11", false, "", accioActualitzaSubstitueix},
		{"registre desincronitzat amb antiga activa", "0.06.12", "0.06.12", true, "0.06.11", accioActualitzaSubstitueix},
		{"registre buit amb antiga activa", "0.06.12", "", true, "0.06.11", accioActualitzaSubstitueix},
		{"instancia activa mes nova no es tanca", "0.06.12", "0.06.11", true, "0.06.13", accioActualitzaRes},
		{"exe mes antic no baixa de versio", "0.06.11", "0.06.12", false, "", accioActualitzaObreInstallat},
		{"mateixa versio activa enfoca installada", "0.06.12", "0.06.12", true, "0.06.12", accioActualitzaObreInstallat},
		{"mateixa versio aturada obre installada", "0.06.12", "0.06.12", false, "", accioActualitzaObreInstallat},
		{"antiga sense versio al panell", "0.06.12", "0.06.12", true, "", accioActualitzaSubstitueix},
	}
	for _, c := range casos {
		got := decideixActualitzacioWindows(c.versioActual, c.versioInst, c.hiHaActiva, c.versioActiva)
		if got != c.want {
			t.Errorf("%s: got %d, want %d", c.nom, got, c.want)
		}
	}
}

func TestComparaVersioAppCasos(t *testing.T) {
	casos := []struct {
		a, b string
		want int
	}{
		{"0.06.9", "0.06.8", 1},
		{"0.06.8", "0.06.9", -1},
		{"0.06.9", "0.06.9", 0},
		{"v0.06.8", "0.06.9", -1},
		{"0.06.10", "0.06.9", 1},
		{"0.07.0", "0.06.9", 1},
		{"1.0.0", "0.99.99", 1},
		{"", "0.06.9", -1},
		{"0.04.5", "0.06.9", -1},
	}
	for _, c := range casos {
		got := comparaVersioApp(c.a, c.b)
		if got != c.want {
			t.Errorf("comparaVersioApp(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestNomExecutable9xADNSegur(t *testing.T) {
	valids := []string{
		"/usr/local/bin/xen-node",
		"/usr/local/bin/xen-node (deleted)",
		"/Applications/9xADN.app/Contents/MacOS/9xADN",
		`C:\Users\u\AppData\Local\Programs\9xADN\9xADN.exe`,
		`C:\Users\u\AppData\Local\Programs\9xADN\9xADN.exe.old`,
		`C:\Users\u\Downloads\9xADN (1).exe`,
		`C:\Users\u\Downloads\xen-node-windows-amd64 (2).exe`,
		`C:\Users\u\Downloads\xen-node-windows-amd64 (25).exe`,
		`C:\Users\u\Downloads\xen-node-windows-amd64.exe.old`,
		`C:\Users\u\Downloads\9xADN-windows-amd64.exe.old`,
		"/tmp/9xADN-macos-apple-silicon",
		"/tmp/9xADN-macos-intel",
		"/tmp/xen-node-linux-arm64",
	}
	for _, c := range valids {
		if !nomExecutable9xADN(c) {
			t.Errorf("nomExecutable9xADN(%q) ha de ser true", c)
		}
	}
	invalids := []string{
		"",
		"/usr/bin/curl",
		"/bin/bash",
		"/tmp/impostor",
		"/tmp/evil-9xadn.exe",
		"/tmp/9xadn-fake.exe",
		"/tmp/9xadn (abc).exe",
		"/tmp/9xadn (12345).exe",
		"/tmp/not-xen-node",
	}
	for _, c := range invalids {
		if nomExecutable9xADN(c) {
			t.Errorf("nomExecutable9xADN(%q) ha de ser false", c)
		}
	}
}

func TestTokenInstanciaPermisosIAutenticacio(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("b"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := n.tokenInstancia()
	if err != nil || len(tok) != midaTokenInstancia*2 {
		t.Fatalf("token invàlid: len=%d err=%v", len(tok), err)
	}
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(filepath.Join(e.casa("b"), fitxerInstanciaToken))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o600 {
			t.Fatalf("permisos token = %o, want 0600", fi.Mode().Perm())
		}
	}
	var tancat atomic.Bool
	p := &panell{n: n, bustia: e.bustia, o: opcions{Bateria: -1}, host: "127.0.0.1:18790", alTancar: func() { tancat.Store(true) }}
	mux := http.NewServeMux()
	p.registraInstancia(mux)

	// Sense token -> 403
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/relleu", strings.NewReader("{}"))
	req.RemoteAddr = "127.0.0.1:54321"
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("sense token: %d, want 403", rec.Code)
	}
	// Origen no loopback -> 403 fins i tot amb token vàlid
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/relleu", strings.NewReader("{}"))
	req.RemoteAddr = "192.168.1.50:54321"
	req.Header.Set(capcaleraRelleu, tok)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("no loopback: %d, want 403", rec.Code)
	}
	// Mètode GET -> 405
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/relleu", nil)
	req.RemoteAddr = "127.0.0.1:54321"
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/relleu: %d, want 405", rec.Code)
	}
	// Loopback + token vàlid -> 200
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/relleu", strings.NewReader("{}"))
	req.RemoteAddr = "127.0.0.1:54321"
	req.Header.Set(capcaleraRelleu, tok)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("loopback + token: %d, want 200", rec.Code)
	}
	time.Sleep(30 * time.Millisecond)
	if !tancat.Load() {
		t.Fatal("alTancar no s'ha cridat")
	}
}

func TestResolArrencadaNoMataVersioMesNova(t *testing.T) {
	ambTerminiRelleuCurt(t)
	u, casa, arrel, cmd := arrencaPanellProvaRelleu(t, "XEN_NODE_PANELL_VERSIO=0.07.0")
	reobrir, err := resolArrencadaApp(arrel, casa)
	if err != nil {
		t.Fatalf("una versió més nova no ha de donar error: %v", err)
	}
	if reobrir != u {
		t.Fatalf("cal obrir el panell de la versió més nova: got %q want %q", reobrir, u)
	}
	if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
		t.Fatal("no es pot matar mai una instància més nova")
	}
	if sondaURL(u).URL == "" {
		t.Fatal("la instància més nova ha de continuar viva")
	}
}

func TestResolArrencadaMateixaVersioEnfoca(t *testing.T) {
	ambTerminiRelleuCurt(t)
	jo, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	u, casa, arrel, cmd := arrencaPanellProvaRelleu(t, "XEN_NODE_PANELL_VERSIO="+versioApp, "XEN_NODE_PANELL_EXE="+jo)
	reobrir, err := resolArrencadaApp(arrel, casa)
	if err != nil {
		t.Fatalf("mateixa versió no ha de donar error: %v", err)
	}
	if reobrir != u {
		t.Fatalf("mateixa versió ha d'enfocar %q, got %q", u, reobrir)
	}
	if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
		t.Fatal("mateixa versió no ha de tancar la instància activa")
	}
}

func arrencaBinariAmbNomProva(t *testing.T, nomBinari string, env ...string) (u, casa, arrel string, cmd *exec.Cmd) {
	t.Helper()
	arrel = t.TempDir()
	casa = filepath.Join(arrel, "casa")
	if err := os.MkdirAll(casa, 0o700); err != nil {
		t.Fatal(err)
	}
	tok := "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	if err := os.WriteFile(filepath.Join(casa, fitxerInstanciaToken), []byte(tok+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(nomBinari), ".exe") {
		nomBinari += ".exe"
	}
	copia := filepath.Join(t.TempDir(), nomBinari)
	if err := os.WriteFile(copia, raw, 0o700); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command(copia)
	cmd.Env = append(os.Environ(),
		"XEN_NODE_PANELL_PROVA=1",
		"XEN_NODE_PANELL_TOK="+tok,
		"XEN_NODE_PANELL_EXE="+copia,
	)
	cmd.Env = append(cmd.Env, env...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
	})
	linia, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	u = "http://" + strings.TrimSpace(linia) + "/"
	if err := os.WriteFile(filepath.Join(arrel, fitxerPanellURL), []byte(u+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fi := time.Now().Add(5 * time.Second)
	for time.Now().Before(fi) {
		if sondaURL(u).URL != "" {
			return u, casa, arrel, cmd
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("el panell de prova no ha respost")
	return "", "", "", nil
}

func TestResolArrencadaVersioAntigaFallbackOS(t *testing.T) {
	vellH := terminiHandoffAntic
	vellS := terminiTancamentSuauOS
	terminiHandoffAntic = 400 * time.Millisecond
	terminiTancamentSuauOS = 1500 * time.Millisecond
	t.Cleanup(func() {
		terminiHandoffAntic = vellH
		terminiTancamentSuauOS = vellS
	})
	u, casa, arrel, cmd := arrencaBinariAmbNomProva(t, "xen-node",
		"XEN_NODE_PANELL_VERSIO=0.06.8",
		"XEN_NODE_PANELL_REFUSA=1",
	)
	reobrir, sub, err := resolArrencadaAppDetall(arrel, casa)
	if err != nil {
		t.Fatalf("la versió anterior 0.06.8 s'ha de substituir automàticament: %v", err)
	}
	if reobrir != "" {
		t.Fatalf("no s'ha de reobrir la versió anterior: %q", reobrir)
	}
	if !sub {
		t.Fatal("cal indicar que s'ha substituït la instància anterior")
	}
	fet := make(chan error, 1)
	go func() { fet <- cmd.Wait() }()
	select {
	case <-fet:
	case <-time.After(5 * time.Second):
		t.Fatal("el procés anterior no ha sortit després del fallback de SO")
	}
	if sondaURL(u).URL != "" {
		t.Fatal("el port anterior encara respon")
	}
}

func TestResolArrencadaImpostorNoEsMata(t *testing.T) {
	vellH := terminiHandoffAntic
	terminiHandoffAntic = 400 * time.Millisecond
	t.Cleanup(func() { terminiHandoffAntic = vellH })
	u, casa, arrel, cmd := arrencaBinariAmbNomProva(t, "impostor",
		"XEN_NODE_PANELL_VERSIO=0.06.7",
		"XEN_NODE_PANELL_REFUSA=1",
	)
	reobrir, _, err := resolArrencadaAppDetall(arrel, casa)
	if err == nil {
		t.Fatalf("un impostor no s'ha de matar mai ni deixar arrencar sobre el seu port (reobrir=%q)", reobrir)
	}
	if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
		t.Fatal("el procés impostor no s'ha de matar mai")
	}
	if sondaURL(u).URL == "" {
		t.Fatal("l'impostor ha de continuar viu")
	}
}

func TestTancaProcesAnticSegurNoEsMataASiMateix(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	if tancaProcesAnticSegur(srv.URL + "/") {
		t.Fatal("tancaProcesAnticSegur no pot matar mai el propi procés")
	}
}

func TestTextosInstanciaAntigaLocalitzats(t *testing.T) {
	prohibits := []string{"cursor", "worm", "cuc", "gusano", "open source"}
	vistos := map[string]bool{}
	for _, lang := range []string{"en", "ca", "es"} {
		msg, boto, cancel := textInstanciaAntiga(lang)
		sub := textInstanciaSubstituida(lang)
		port := textPortOcupat(lang)
		if msg == "" || boto == "" || cancel == "" || sub == "" || port == "" {
			t.Errorf("text buit per a %s", lang)
		}
		vistos[msg] = true
		tot := strings.ToLower(msg + " " + boto + " " + cancel + " " + sub + " " + port)
		for _, p := range prohibits {
			if strings.Contains(tot, p) {
				t.Errorf("paraula prohibida %q a idioma %s", p, lang)
			}
		}
	}
	if len(vistos) != 3 {
		t.Fatalf("EN, CA i ES han de tenir textos propis, vistos=%d", len(vistos))
	}
	// Comprova lectura de llengua des de casa
	casa := t.TempDir()
	if err := os.WriteFile(filepath.Join(casa, "telemetria-estat.json"), []byte(`{"lang":"ca"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := llenguaInstancia(casa); got != "ca" {
		t.Fatalf("llenguaInstancia = %q, want ca", got)
	}
}
