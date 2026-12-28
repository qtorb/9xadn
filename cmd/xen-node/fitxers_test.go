//go:build !js

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func escriuT(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}

func existeix(p string) bool { _, err := os.Lstat(p); return err == nil }

// activaFill fa néixer un brot del pare cap al fill i l'activa al fill.
func (e *entorn) activaFill(t *testing.T) {
	t.Helper()
	g := e.ok("germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "copiar la carpeta personal", "--organs", "fitxers_locals")
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", str(g, "solicitud"), "--decisio", "aprova")
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	e.ok("aprova", "--casa", e.casa("b"), "--bustia", e.bustia, "--solicitud", primeraPendent(t, e.estat("b"), "activa"), "--decisio", "aprova")
	e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	rb := e.estat("b")
	if len(rb.Brots) != 1 || rb.Brots[0].Estat != "actiu" {
		t.Fatalf("brot no actiu: %+v", rb.Brots)
	}
}

func fitxersDe(p map[string]any) map[string]any {
	m, _ := p["fitxers"].(map[string]any)
	return m
}

func TestOrganFitxersProposaAprovaCopia(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	origen, desti := filepath.Join(e.arrel, "documents"), filepath.Join(e.arrel, "copia")
	for _, d := range []string{origen, desti} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	escriuT(t, filepath.Join(origen, "notes.txt"), "les meves notes")
	escriuT(t, filepath.Join(origen, "fotos", "estiu.txt"), "foto")
	escriuT(t, filepath.Join(origen, ".env"), "TOKEN=abc")

	// Sense l'òrgan fitxers_locals, vigila es refusa.
	if code, _, _ := cli(t, "vigila", "--casa", e.casa("a"), "--origen", origen, "--desti", desti); code == 0 {
		t.Fatal("vigila acceptat sense l'òrgan")
	}
	v := e.ok("vigila", "--casa", e.casa("b"), "--origen", origen, "--desti", desti)
	if v["vigila"] != true {
		t.Fatalf("vigila: %v", v)
	}
	if fi, err := os.Stat(filepath.Join(e.casa("b"), fitxerFitxers)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("fitxers.json: %v", err)
	}
	// Carpetes solapades o la carpeta del node: refusades.
	if code, _, _ := cli(t, "vigila", "--casa", e.casa("b"), "--origen", origen, "--desti", origen); code == 0 {
		t.Fatal("origen = destí acceptat")
	}
	if code, _, _ := cli(t, "vigila", "--casa", e.casa("b"), "--origen", e.arrel, "--desti", desti); code == 0 {
		t.Fatal("carpeta del node dins l'origen acceptada")
	}

	// Sense cap brot actiu, el pols no mira ni proposa.
	p := e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if f := fitxersDe(p); f == nil || f["estat"] != "sense_brot_actiu" {
		t.Fatalf("sense brot: %v", p)
	}
	e.activaFill(t) // el pols que activa ja pot proposar

	// El pols detecta els fitxers nous i obre una aprovació; res copiat.
	p = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	f := fitxersDe(p)
	if f == nil || (f["estat"] != "proposta_nova" && f["estat"] != "proposta_pendent") || f["fitxers"].(float64) != 2 {
		t.Fatalf("proposta: %v", p)
	}
	if existeix(filepath.Join(desti, "notes.txt")) {
		t.Fatal("copiat abans de l'aprovació")
	}
	rb := e.estat("b")
	sol := primeraPendent(t, rb, "executa")
	var vista *pendentVista
	for i := range rb.Pendents {
		if rb.Pendents[i].ID == sol {
			vista = &rb.Pendents[i]
		}
	}
	if vista == nil || vista.Fitxers == nil || vista.Fitxers.Fitxers != 2 || len(vista.Fitxers.Mostra) != 2 {
		t.Fatalf("vista de la proposta: %+v", vista)
	}
	raw, _ := json.Marshal(rb)
	if bytes.Contains(raw, []byte("TOKEN")) || bytes.Contains(raw, []byte("les meves notes")) || bytes.Contains(raw, []byte(".env")) {
		t.Fatal("contingut o fitxer sensible a l'estat")
	}
	// Un altre pols no duplica la sol·licitud.
	e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	n := 0
	for _, s := range e.estat("b").Pendents {
		if s.Tipus == "executa" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("sol·licituds de còpia: %d", n)
	}

	// Aprovació i pols següent: còpia i delta.
	e.ok("aprova", "--casa", e.casa("b"), "--bustia", e.bustia, "--solicitud", sol, "--decisio", "aprova")
	if existeix(filepath.Join(desti, "notes.txt")) {
		t.Fatal("copiat només aprovant, abans del pols")
	}
	p = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	f = fitxersDe(p)
	if f == nil || f["estat"] != "copiat" || f["copiats"].(float64) != 2 {
		t.Fatalf("execució: %v", p)
	}
	b1, _ := os.ReadFile(filepath.Join(desti, "notes.txt"))
	b2, _ := os.ReadFile(filepath.Join(desti, "fotos", "estiu.txt"))
	if string(b1) != "les meves notes" || string(b2) != "foto" || existeix(filepath.Join(desti, ".env")) {
		t.Fatal("còpia incorrecta")
	}
	rb = e.estat("b")
	if rb.Fitxers == nil || len(rb.Fitxers.Copies) != 1 || rb.Fitxers.Copies[0].Copiats != 2 || rb.Cadena != "verificada" {
		t.Fatalf("estat després de copiar: %+v", rb.Fitxers)
	}
	trobat := false
	for _, k := range rb.Brots[0].Coneixement {
		if strings.HasPrefix(k.ResumEstat, "fitxers: 2 copiats") {
			trobat = true
		}
	}
	if !trobat {
		t.Fatalf("delta de la còpia no registrat: %+v", rb.Brots[0].Coneixement)
	}
	// El pare absorbeix el delta.
	pa := e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	if pa["deltes_absorbits"].(float64) < 1 {
		t.Fatalf("el pare no ha absorbit el delta: %v", pa)
	}
	// Segon pols: res a fer.
	p = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if f = fitxersDe(p); f == nil || f["estat"] != "res_a_copiar" {
		t.Fatalf("segon pols: %v", p)
	}

	// Denegar: no es copia, i la mateixa proposta no es torna a demanar.
	escriuT(t, filepath.Join(origen, "nou.txt"), "nou")
	e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	sol = primeraPendent(t, e.estat("b"), "executa")
	e.ok("aprova", "--casa", e.casa("b"), "--bustia", e.bustia, "--solicitud", sol, "--decisio", "denega")
	p = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if f = fitxersDe(p); f == nil || f["estat"] != "denegada" || existeix(filepath.Join(desti, "nou.txt")) {
		t.Fatalf("denegació: %v", p)
	}
	p = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if f = fitxersDe(p); f == nil || f["estat"] != "denegada" {
		t.Fatalf("proposta denegada repetida: %v", p)
	}

	// Atura tot: ni mirar ni copiar; un fitxer nou no genera proposta.
	escriuT(t, filepath.Join(origen, "altre.txt"), "altre")
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--decisio", "atura_tot")
	p = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if p["aturat"] != true || fitxersDe(p) != nil {
		t.Fatalf("pols aturat: %v", p)
	}
	for _, s := range e.estat("b").Pendents {
		if s.Tipus == "executa" && !s.Aprovada {
			t.Fatal("proposta creada amb la colònia aturada")
		}
	}
	if existeix(filepath.Join(desti, "altre.txt")) || existeix(filepath.Join(desti, "nou.txt")) {
		t.Fatal("copiat amb la colònia aturada")
	}
}

func TestOrganFitxersAturadaAbansDeCopiar(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	origen, desti := filepath.Join(e.arrel, "documents"), filepath.Join(e.arrel, "copia")
	_ = os.Mkdir(origen, 0o700)
	_ = os.Mkdir(desti, 0o700)
	escriuT(t, filepath.Join(origen, "a.txt"), "a")
	e.ok("vigila", "--casa", e.casa("b"), "--origen", origen, "--desti", desti)
	e.activaFill(t)
	e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	sol := primeraPendent(t, e.estat("b"), "executa")
	e.ok("aprova", "--casa", e.casa("b"), "--bustia", e.bustia, "--solicitud", sol, "--decisio", "aprova")
	// Atura tot després del sí i abans del pols que copiaria.
	e.ok("aprova", "--casa", e.casa("b"), "--bustia", e.bustia, "--decisio", "atura_tot")
	p := e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if p["aturat"] != true || existeix(filepath.Join(desti, "a.txt")) {
		t.Fatalf("ha copiat amb aturada: %v", p)
	}
	e.ok("repren", "--casa", e.casa("b"), "--bustia", e.bustia)
	p = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if f := fitxersDe(p); f == nil || f["estat"] != "sense_brot_actiu" || existeix(filepath.Join(desti, "a.txt")) {
		t.Fatalf("després de reprendre amb el brot aturat: %v", p)
	}
}

func TestOrganFitxersUnSolNode(t *testing.T) {
	e := nouEntorn(t)
	e.ok("inicialitza", "--casa", e.casa("a"), "--node", "dispositiu:unic", "--propietari", fp, "--organs", "fitxers_locals")
	origen, desti := filepath.Join(e.arrel, "documents"), filepath.Join(e.arrel, "copia")
	_ = os.Mkdir(origen, 0o700)
	_ = os.Mkdir(desti, 0o700)
	escriuT(t, filepath.Join(origen, "a.txt"), "a")
	e.ok("vigila", "--casa", e.casa("a"), "--origen", origen, "--desti", desti)
	g := e.ok("germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:unic", "--proposit", "copia local", "--organs", "fitxers_locals")
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", str(g, "solicitud"), "--decisio", "aprova")
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", primeraPendent(t, e.estat("a"), "activa"), "--decisio", "aprova")
	p := e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	if p["brots_activats"].(float64) != 1 {
		t.Fatalf("activació pròpia: %v", p)
	}
	p = e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	if f := fitxersDe(p); f == nil || (f["estat"] != "proposta_nova" && f["estat"] != "proposta_pendent") {
		t.Fatalf("proposta: %v", p)
	}
	sol := primeraPendent(t, e.estat("a"), "executa")

	// El panell mostra la proposta i no filtra claus.
	n, err := obreNode(e.casa("a"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	pn := &panell{n: n, bustia: e.bustia, host: "127.0.0.1:18790", o: opcions{Bateria: -1}}
	h := pn.handler()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18790/api/estat", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	cos := w.Body.String()
	if w.Code != 200 || !strings.Contains(cos, "a.txt") || !strings.Contains(cos, `"fitxers"`) {
		t.Fatalf("panell: %d %s", w.Code, cos)
	}
	for _, k := range []string{fitxerX, fitxerEd} {
		priv, _ := os.ReadFile(filepath.Join(e.casa("a"), k))
		if bytes.Contains([]byte(cos), bytes.TrimSpace(priv)) {
			t.Fatal("clau privada a la resposta del panell")
		}
	}
	// Aprova des del panell i fes un pols des del panell.
	post := func(path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18790"+path, strings.NewReader(body))
		r.Header.Set("Origin", "http://127.0.0.1:18790")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"copia_feta":true`) {
		t.Fatalf("aprova panell: %d %s", w.Code, w.Body.String())
	}
	if w := post("/api/pols", "{}"); w.Code != 200 || !strings.Contains(w.Body.String(), `"res_a_copiar"`) {
		t.Fatalf("pols panell: %d %s", w.Code, w.Body.String())
	}
	if b, _ := os.ReadFile(filepath.Join(desti, "a.txt")); string(b) != "a" {
		t.Fatal("no copiat")
	}
	// Host estrany: refusat.
	r := httptest.NewRequest(http.MethodGet, "http://evil.example/api/estat", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("host estrany: %d", w.Code)
	}
}
