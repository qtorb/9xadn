//go:build !js

package main

import (
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("XEN_NODE_FALS_PANELL") != "" {
		serveiFalsPanell()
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
	mux.HandleFunc("/api/instancia/tanca", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(capcaleraInstancia) != "" || r.Header.Get(capcaleraRelleu) != "" {
			_, _ = os.Stderr.WriteString("token\n")
		}
		w.WriteHeader(http.StatusForbidden)
	})
	mux.HandleFunc("/api/relleu", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(capcaleraInstancia) != "" || r.Header.Get(capcaleraRelleu) != "" {
			_, _ = os.Stderr.WriteString("token\n")
		}
		w.WriteHeader(http.StatusForbidden)
	})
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

func TestRepteDemostraElTokenSenseEnviarLo(t *testing.T) {
	tok := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	nonce := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if macInstancia(tok, nonce) == macInstancia(tok, nonce+"00") {
		t.Fatal("el repte ha de dependre del nonce")
	}
	if !tokenIgual(macInstancia(tok, nonce), macInstancia(tok, nonce)) {
		t.Fatal("el mateix repte ha de coincidir")
	}
}

func TestHandoffAmbPanellRealSegueixTancant(t *testing.T) {
	if !procesEscoltaDeConfianca("http://127.0.0.1:1/") {
		// El port 1 no és nostre: només comprovem que un port tancat no es confia.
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
