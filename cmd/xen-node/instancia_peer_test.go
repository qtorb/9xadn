//go:build !js

package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("XEN_NODE_FALS_PANELL") != "" {
		serveiFalsPanell()
		return
	}
	if os.Getenv("XEN_NODE_PANELL_PROVA") != "" {
		serveiPanellProvaRelleu()
		return
	}
	os.Exit(m.Run())
}

func serveiFalsPanell() {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Exit(2)
	}
	_, _ = os.Stdout.WriteString(l.Addr().String() + "\n")
	mux := http.NewServeMux()
	mux.HandleFunc("/api/estat", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"node":"fals","versio":"0.06.6","executable":"impostor"}`))
	})
	mux.HandleFunc("/api/instancia/repte", func(w http.ResponseWriter, r *http.Request) {
		real := os.Getenv("XEN_NODE_RELEU")
		if real == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		resp, err := http.Get("http://" + real + "/api/instancia/repte?n=" + r.URL.Query().Get("n"))
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	})
	marca := func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(capcaleraInstancia) != "" || r.Header.Get(capcaleraRelleu) != "" {
			_, _ = os.Stderr.WriteString("token\n")
		}
		w.WriteHeader(http.StatusForbidden)
	}
	mux.HandleFunc("/api/instancia/tanca", marca)
	mux.HandleFunc("/api/relleu", marca)
	_ = http.Serve(l, mux)
}

func TestNoEnviaTokenAUnOientQueNoEs9xADN(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	copia := filepath.Join(t.TempDir(), "impostor")
	raw, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(copia, raw, 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(copia)
	cmd.Env = append(os.Environ(), "XEN_NODE_FALS_PANELL=1")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	buf := make([]byte, 64)
	n, err := stdout.Read(buf)
	if err != nil || n == 0 {
		t.Fatal("el panell fals no ha dit el port")
	}
	host := string(buf[:n])
	for host[len(host)-1] == '\n' {
		host = host[:len(host)-1]
	}
	casa := t.TempDir()
	tok := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if err := os.WriteFile(filepath.Join(casa, fitxerInstanciaToken), []byte(tok+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if demanaTancaInstancia(casa, "http://"+host+"/") {
		t.Fatal("un oient que no és 9xADN no ha de rebre l'ordre de tancar")
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	errOut, _ := io.ReadAll(stderr)
	if len(errOut) != 0 {
		t.Fatalf("el testimoni ha arribat a l'oient: %s", errOut)
	}
}

func TestRepteHTTPDemostraElToken(t *testing.T) {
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
		t.Fatal("falta el testimoni")
	}
	nonce := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	resp, err := http.Get("http://" + host + "/api/instancia/repte?n=" + nonce)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("repte: %d", resp.StatusCode)
	}
	var cos struct {
		MAC string `json:"mac"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&cos); err != nil {
		t.Fatal(err)
	}
	if !tokenIgual(cos.MAC, macInstancia(tok, host, nonce)) {
		t.Fatal("el repte no lliga el MAC a l'adreça real del panell")
	}
	if tokenIgual(cos.MAC, macInstancia(tok, "127.0.0.1:1", nonce)) {
		t.Fatal("el MAC no pot valer per a una altra adreça")
	}
	if !panellProvaToken("http://"+host+"/", tok) {
		t.Fatal("panellProvaToken havia d'acceptar el panell real")
	}
	if panellProvaToken("http://"+host+"/", tok[:len(tok)-2]+"ff") {
		t.Fatal("panellProvaToken no pot acceptar un testimoni diferent")
	}
}

func TestRepteRelaiNoRepElToken(t *testing.T) {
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
	go func() {
		_ = n.serveixPanell(t.Context(), e.bustia, l, host, opcions{Bateria: -1}, io.Discard, true)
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

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	copia := filepath.Join(t.TempDir(), "impostor")
	raw, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(copia, raw, 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(copia)
	cmd.Env = append(os.Environ(), "XEN_NODE_FALS_PANELL=1", "XEN_NODE_RELEU="+host)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	buf := make([]byte, 64)
	nread, err := stdout.Read(buf)
	if err != nil || nread == 0 {
		t.Fatal("el relé no ha dit el port")
	}
	relleu := strings.TrimSpace(string(buf[:nread]))
	if panellProvaToken("http://"+relleu+"/", llegeixTokenCasa(e.casa("b"))) {
		t.Fatal("un relé no ha de superar el repte lligat a la seva adreça")
	}
	if demanaTancaInstancia(e.casa("b"), "http://"+relleu+"/") {
		t.Fatal("el relé no ha de rebre l'ordre de tancar")
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	errOut, _ := io.ReadAll(stderr)
	if len(errOut) != 0 {
		t.Fatalf("el testimoni ha arribat al relé: %s", errOut)
	}
}

func TestHandoffAmbPanellRealSegueixTancant(t *testing.T) {
	if procesEscoltaDeConfianca("http://127.0.0.1:1/") {
		t.Fatal("un port tancat no pot passar per un procés de confiança")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if !procesEscoltaDeConfianca("http://" + l.Addr().String() + "/") {
		t.Fatal("el procés de prova ha de reconèixer el seu propi port")
	}
}

func serveiPanellProvaRelleu() {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Exit(2)
	}
	_, _ = os.Stdout.WriteString(l.Addr().String() + "\n")
	tok := os.Getenv("XEN_NODE_PANELL_TOK")
	versio := os.Getenv("XEN_NODE_PANELL_VERSIO")
	if versio == "" {
		versio = versioApp
	}
	exe := os.Getenv("XEN_NODE_PANELL_EXE")
	if exe == "" {
		exe = filepath.Join(os.TempDir(), "vell", "xen-node")
	}
	refusa := os.Getenv("XEN_NODE_PANELL_REFUSA") != ""
	fallaUnCop := os.Getenv("XEN_NODE_PANELL_FALLA") != ""
	viuDespres := os.Getenv("XEN_NODE_PANELL_VIU") != ""
	httpMort := os.Getenv("XEN_NODE_PANELL_HTTP_MORT") != ""
	retard := time.Duration(0)
	if ms := os.Getenv("XEN_NODE_PANELL_RETARD_MS"); ms != "" {
		if n, err := strconv.Atoi(ms); err == nil && n > 0 {
			retard = time.Duration(n) * time.Millisecond
		}
	}
	var httpAturat atomic.Bool
	var estats int
	mux := http.NewServeMux()
	mux.HandleFunc("/api/estat", func(w http.ResponseWriter, _ *http.Request) {
		if httpAturat.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		estats++
		// Les primeres sondes han de trobar el panell; una de més tard falla un sol cop.
		if fallaUnCop && estats == 8 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"node": "dispositiu:el-meu-pc", "versio": versio, "executable": exe,
		})
	})
	mux.HandleFunc("/api/instancia/repte", func(w http.ResponseWriter, r *http.Request) {
		nonce := r.URL.Query().Get("n")
		adreca := l.Addr().String()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"mac": macInstancia(tok, adreca, nonce)})
	})
	tanca := func(w http.ResponseWriter, r *http.Request) {
		if refusa || (r.Header.Get(capcaleraInstancia) != tok && r.Header.Get(capcaleraRelleu) != tok) {
			if httpMort {
				httpAturat.Store(true)
			}
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusOK)
		go func() {
			espera := 50 * time.Millisecond
			if retard > 0 {
				espera = retard
			}
			time.Sleep(espera)
			_ = l.Close()
			if !viuDespres {
				os.Exit(0)
			}
		}()
	}
	mux.HandleFunc("/api/instancia/tanca", tanca)
	mux.HandleFunc("/api/relleu", tanca)
	_ = http.Serve(l, mux)
}
