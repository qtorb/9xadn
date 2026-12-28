//go:build !js

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestModeAppInicialitza(t *testing.T) {
	arrel := filepath.Join(t.TempDir(), "dades")
	d, err := preparaApp(arrel)
	if err != nil || !d.creat {
		t.Fatalf("preparaApp: %+v %v", d, err)
	}
	n, err := obreNode(d.casa, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if n.cfg.Node != nodeAppDefecte || !n.teOrganFitxers() || len(n.cfg.Propietari) < 8 {
		t.Fatalf("node per defecte: %+v", n.cfg)
	}
	if runtime.GOOS != "windows" {
		for _, p := range []string{arrel, d.casa, d.bustia} {
			if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o700 {
				t.Errorf("%s: permisos %v %v", p, fi, err)
			}
		}
		for _, f := range []string{fitxerNode, fitxerX, fitxerEd, fitxerEstat} {
			if fi, err := os.Stat(filepath.Join(d.casa, f)); err != nil || fi.Mode().Perm() != 0o600 {
				t.Errorf("%s: permisos %v %v", f, fi, err)
			}
		}
	}
	abans, _ := os.ReadFile(filepath.Join(d.casa, fitxerX))
	d2, err := preparaApp(arrel)
	if err != nil || d2.creat {
		t.Fatalf("segona execució: %+v %v", d2, err)
	}
	despres, _ := os.ReadFile(filepath.Join(d.casa, fitxerX))
	if string(abans) != string(despres) {
		t.Fatal("la segona execució ha recreat les claus")
	}
	if _, err := n.estat(context.Background(), d.bustia); err != nil {
		t.Fatalf("estat del node del mode aplicació: %v", err)
	}
	t.Setenv(envDadesApp, arrel)
	if got, err := carpetaDadesApp(); err != nil || got != arrel {
		t.Fatalf("carpetaDadesApp: %s %v", got, err)
	}
}

func TestModeAppSegonaInstancia(t *testing.T) {
	arrel := filepath.Join(t.TempDir(), "dades")
	if u := urlPanellViu(arrel); u != "" {
		t.Fatal("url sense fitxer")
	}
	d, err := preparaApp(arrel)
	if err != nil {
		t.Fatal(err)
	}
	// URL externa o no loopback: mai s'obre.
	for _, dolenta := range []string{"http://example.com:18790/", "https://127.0.0.1:18790/", "http://10.0.0.1:18790/", "javascript:alert(1)"} {
		_ = os.WriteFile(filepath.Join(arrel, fitxerPanellURL), []byte(dolenta), 0o600)
		if u := urlPanellViu(arrel); u != "" {
			t.Errorf("acceptada %q -> %q", dolenta, u)
		}
	}
	_ = os.WriteFile(filepath.Join(arrel, fitxerPanellURL), []byte("http://127.0.0.1:1/\n"), 0o600)
	if u := urlPanellViu(arrel); u != "" {
		t.Fatal("port mort acceptat")
	}
	_ = d
}

func TestAjudaCLI(t *testing.T) {
	for _, a := range []string{"--help", "-h", "ajuda"} {
		code, out, _ := cli(t, a)
		if code != 0 || !strings.Contains(out, "xen-node: ús:") {
			t.Errorf("%s: %d %q", a, code, out)
		}
	}
	// Sense arguments ara és el mode aplicació (doble clic), que serveix el panell
	// fins que s'atura: no es pot cridar run() sense arguments des d'una prova.
	// El mode aplicació es prova a TestModeApp* amb peces cancel·lables.
}

func TestUnSolPCVigilaIAprovaCopia(t *testing.T) {
	e := nouEntorn(t)
	e.ok("inicialitza", "--casa", e.casa("a"), "--node", "dispositiu:unic", "--propietari", fp) // sense l'òrgan
	home := filepath.Join(e.arrel, "home")
	origen := filepath.Join(home, "Documents")
	_ = os.MkdirAll(origen, 0o700)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	escriuT(t, filepath.Join(origen, "a.txt"), "a")
	c, tanca := obrePanell(t, e, "a")
	defer tanca()
	j, _ := json.Marshal(map[string]any{"origen": origen, "desti_per_defecte": true})
	code, body := c.fes("POST", "/api/vigila", "", "http://"+c.host, "same-origin", "application/json", string(j))
	if code != 200 {
		t.Fatalf("vigila: %d %s", code, body)
	}
	var r resum
	_ = json.Unmarshal([]byte(body), &r)
	if r.Fitxers == nil || r.Fitxers.Brot == "" || r.Fitxers.Proposta == nil || r.Fitxers.Proposta.Estat != "pendent" {
		t.Fatalf("la proposta no surt sense germina ni pols manual: %s", body)
	}
	desti := r.Fitxers.Desti
	if filepath.Base(desti) != nomCopiesDefecte {
		t.Fatalf("destí per defecte: %s", desti)
	}
	sol := r.Fitxers.Proposta.Solicitud
	code, body = c.fes("POST", "/api/aprova", "", "http://"+c.host, "same-origin", "application/json", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, `"copia_feta":true`) {
		t.Fatalf("aprova: %d %s", code, body)
	}
	if b, _ := os.ReadFile(filepath.Join(desti, "a.txt")); string(b) != "a" {
		t.Fatal("la còpia no s'ha fet en aprovar")
	}

	// Atura tot: tornar a activar no reactiva res.
	c.fes("POST", "/api/atura-tot", "", "http://"+c.host, "same-origin", "application/json", "{}")
	if code, body := c.fes("POST", "/api/vigila", "", "http://"+c.host, "same-origin", "application/json", `{"activa":true}`); code != 200 {
		t.Fatalf("activa aturat: %d %s", code, body)
	}
	if r := e.estat("a"); !r.Aturat || (r.Fitxers != nil && r.Fitxers.Brot != "") {
		t.Fatalf("activat mentre estava aturat: %+v", r.Fitxers)
	}
}

func TestCarpetesSeguretat(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	home := filepath.Join(e.arrel, "home")
	for _, d := range []string{"Documents", "Escriptori", ".secreta", "Documents/feina", "Documents/.git"} {
		_ = os.MkdirAll(filepath.Join(home, d), 0o700)
	}
	_ = os.MkdirAll(e.casa("b"), 0o700)
	_ = os.Symlink(e.arrel, filepath.Join(home, "Documents", "enllac"))
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	c, tanca := obrePanell(t, e, "b")
	defer tanca()
	code, body := c.fes("GET", "/api/carpetes", "", "", "same-origin", "", "")
	if code != 200 || !strings.Contains(body, "Documents") || !strings.Contains(body, "Escriptori") || !strings.Contains(body, "La teva carpeta personal") {
		t.Fatalf("suggerits: %d %s", code, body)
	}
	code, body = c.fes("GET", "/api/carpetes?ruta="+filepath.Join(home, "Documents"), "", "", "same-origin", "", "")
	if code != 200 || !strings.Contains(body, "feina") || strings.Contains(body, ".git") || strings.Contains(body, "enllac") {
		t.Fatalf("subcarpetes: %d %s", code, body)
	}
	code, body = c.fes("GET", "/api/carpetes?ruta="+home, "", "", "same-origin", "", "")
	if code != 200 || strings.Contains(body, ".secreta") {
		t.Fatalf("oculta: %d %s", code, body)
	}
	for _, dolenta := range []string{e.casa("b"), "relativa", filepath.Join(home, "no-existeix")} {
		if code, body := c.fes("GET", "/api/carpetes?ruta="+dolenta, "", "", "same-origin", "", ""); code != 400 {
			t.Errorf("%s: %d %s", dolenta, code, body)
		}
	}
	if code, _ := c.fes("GET", "/api/carpetes", "malicios.example", "", "", "", ""); code != http.StatusForbidden {
		t.Errorf("host estrany: %d", code)
	}
	if code, _ := c.fes("GET", "/api/carpetes", "", "http://malicios.example", "", "", ""); code != http.StatusForbidden {
		t.Errorf("origin estrany: %d", code)
	}
	if code, _ := c.fes("GET", "/api/carpetes", "", "", "cross-site", "", ""); code != http.StatusForbidden {
		t.Errorf("cross-site: %d", code)
	}
	if code, _ := c.fes("POST", "/api/carpetes", "", "http://"+c.host, "", "application/json", "{}"); code == 200 {
		t.Error("POST acceptat")
	}
}

func TestConnexioMCPSenseSecrets(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c, tanca := obrePanell(t, e, "b")
	defer tanca()
	_, body := c.fes("GET", "/api/estat", "", "", "", "", "")
	var r resum
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	if r.ConnexioMCP == nil || r.ConnexioMCP.Casa == "" || r.ConnexioMCP.Bustia != e.bustia || len(r.ConnexioMCP.Arguments) != 5 || r.ConnexioMCP.Arguments[0] != "mcp" {
		t.Fatalf("connexio_mcp: %+v", r.ConnexioMCP)
	}
	for _, f := range []string{fitxerX, fitxerEd} {
		k, _ := os.ReadFile(filepath.Join(e.casa("b"), f))
		if strings.Contains(body, strings.TrimSpace(string(k))) {
			t.Fatal("clau privada a connexio_mcp")
		}
	}
}
