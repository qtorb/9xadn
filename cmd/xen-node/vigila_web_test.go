//go:build !js

package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func obrePanell(t *testing.T, e *entorn, casa string) (client, func()) {
	t.Helper()
	n, err := obreNode(e.casa(casa), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(nil)
	srv.Start()
	host := strings.TrimPrefix(srv.URL, "http://")
	srv.Config.Handler = (&panell{n: n, bustia: e.bustia, o: opcions{Bateria: -1}, host: host}).handler()
	return client{t: t, base: srv.URL, host: host}, srv.Close
}

func TestPanellVigila(t *testing.T) {
	e := nouEntorn(t)
	e.dos() // "a" sense fitxers_locals, "b" amb fitxers_locals
	origen, desti := filepath.Join(e.arrel, "documents"), filepath.Join(e.arrel, "copia")
	origen2, desti2 := filepath.Join(e.arrel, "fotos"), filepath.Join(e.arrel, "copia-fotos")
	for _, d := range []string{origen, desti, origen2, desti2} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	escriuT(t, filepath.Join(origen, "notes.txt"), "les meves notes")
	c, tanca := obrePanell(t, e, "b")
	defer tanca()
	post := func(body string) (int, string) {
		return c.fes("POST", "/api/vigila", "", "http://"+c.host, "same-origin", "application/json", body)
	}
	j, _ := json.Marshal(map[string]string{"origen": origen, "desti": desti})

	// Configura: torna l'estat del panell amb la carpeta vigilada i desa fitxers.json amb 0600.
	code, body := post(string(j))
	if code != 200 {
		t.Fatalf("vigila: %d %s", code, body)
	}
	var r resum
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	if r.Fitxers == nil || r.Fitxers.Origen != origen || r.Fitxers.Desti != desti {
		t.Fatalf("estat després de vigila: %s", body)
	}
	if fi, err := os.Stat(filepath.Join(e.casa("b"), fitxerFitxers)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("fitxers.json: %v", err)
	}

	// Host, Origin, Sec-Fetch-Site i tipus estranys: refusats, sense canviar res.
	bons := string(j)
	for _, cas := range []struct {
		nom, host, origin, site, ctype string
		vol                            int
	}{
		{"Host estrany", "malicios.example", "http://" + c.host, "", "application/json", 403},
		{"Origin estrany", "", "http://malicios.example", "", "application/json", 403},
		{"sense Origin", "", "", "", "application/json", 403},
		{"cross-site", "", "http://" + c.host, "cross-site", "application/json", 403},
		{"sense JSON", "", "http://" + c.host, "", "text/plain", 415},
	} {
		if code, _ := c.fes("POST", "/api/vigila", cas.host, cas.origin, cas.site, cas.ctype, bons); code != cas.vol {
			t.Errorf("%s: %d, volia %d", cas.nom, code, cas.vol)
		}
	}
	if code, _ := c.fes("GET", "/api/vigila", "", "", "", "", ""); code == 200 {
		t.Error("GET /api/vigila acceptat")
	}

	// Cossos incorrectes.
	for _, body := range []string{
		``,
		`{}`,
		`{"origen":"" + origen + ""}`,
		`{"origen":"documents","desti":"copia"}`,
		`{"treu":true,"origen":"" + origen + ""}`,
		`{"origen":"" + origen + "","desti":"" + desti + "","extra":1}`,
		string(j) + `{}`,
		`{"origen": 3}`,
	} {
		if code, resp := post(body); code != 400 {
			t.Errorf("cos %q: %d %s", body, code, resp)
		}
	}

	// Carpetes solapades, inexistents o que contenen la carpeta privada del node: refusades i no canvien la configuració.
	for _, cas := range [][2]string{{origen, origen}, {origen, filepath.Join(origen, "fotos")}, {e.arrel, desti}, {filepath.Join(e.arrel, "no-existeix"), desti}, {origen, e.casa("b")}} {
		jj, _ := json.Marshal(map[string]string{"origen": cas[0], "desti": cas[1]})
		if code, resp := post(string(jj)); code != 409 {
			t.Errorf("%v: %d %s", cas, code, resp)
		}
	}
	if r := e.estat("b"); r.Fitxers == nil || r.Fitxers.Origen != origen {
		t.Fatalf("una petició refusada ha canviat la carpeta: %+v", r.Fitxers)
	}

	// Canvia la carpeta.
	j2, _ := json.Marshal(map[string]string{"origen": origen2, "desti": desti2})
	if code, body := post(string(j2)); code != 200 || !strings.Contains(body, origen2) {
		t.Fatalf("canvi: %d %s", code, body)
	}

	// Cap resposta no porta claus privades ni continguts.
	_, estat := c.fes("GET", "/api/estat", "", "", "", "", "")
	for _, casa := range []string{"a", "b"} {
		for _, f := range []string{fitxerX, fitxerEd} {
			k, _ := os.ReadFile(filepath.Join(e.casa(casa), f))
			if bytes.Contains([]byte(estat), bytes.TrimSpace(k)) {
				t.Fatal("clau privada a /api/estat")
			}
		}
	}
	if strings.Contains(estat, "les meves notes") {
		t.Fatal("contingut d'un fitxer a l'estat")
	}

	// Treu.
	if code, body := post(`{"treu":true}`); code != 200 {
		t.Fatalf("treu: %d %s", code, body)
	}
	if existeix(filepath.Join(e.casa("b"), fitxerFitxers)) {
		t.Fatal("fitxers.json encara hi és després de treu")
	}
	if r := e.estat("b"); r.Fitxers != nil {
		t.Fatalf("encara vigilada: %+v", r.Fitxers)
	}
	if code, _ := post(`{"treu":true}`); code != 200 {
		t.Errorf("treu sense carpeta: %d", code)
	}

	// Sense l'òrgan fitxers_locals: la CLI el refusa, però des del panell (PR 11) el clic explícit l'activa
	// i deixa la vigilància local activa en un sol ordinador.
	if code, _, _ := cli(t, "vigila", "--casa", e.casa("a"), "--origen", origen, "--desti", desti); code == 0 {
		t.Fatal("la CLI vigila ha acceptat un node sense l'òrgan")
	}
	ca, tancaA := obrePanell(t, e, "a")
	defer tancaA()
	if code, body := ca.fes("POST", "/api/vigila", "", "http://"+ca.host, "same-origin", "application/json", string(j)); code != 200 || !strings.Contains(body, "fitxers_locals") {
		t.Fatalf("sense òrgan des del panell: %d %s", code, body)
	}
	if r := e.estat("a"); r.Fitxers == nil || r.Fitxers.Brot == "" {
		t.Fatalf("vigilància local no activada: %+v", r.Fitxers)
	}
	if fi, err := os.Stat(filepath.Join(e.casa("a"), fitxerFitxers)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("fitxers.json del node activat des del panell: %v", err)
	}
}

func TestPanellEmpremta(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c, tanca := obrePanell(t, e, "b")
	defer tanca()
	code, pag := c.fes("GET", "/", "", "", "", "", "")
	if code != 200 {
		t.Fatalf("GET /: %d", code)
	}
	for _, cal := range []string{"Vista visual", "Tasques", "Actualitza", "Pausa la coordinació", "Reprèn la coordinació", "Necessita la teva aprovació", "Carpetes amb còpia", "Mostra detalls tècnics", "Brots i colònia", "/panell.js", "/panell.css"} {
		if !strings.Contains(pag, cal) {
			t.Errorf("falta %q a la pàgina", cal)
		}
	}
	_, js := c.fes("GET", "/panell.js", "", "", "", "", "")
	var linies []string
	for _, l := range strings.Split(js, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "//") {
			linies = append(linies, l)
		}
	}
	jsCodi := strings.Join(linies, "\n")
	for _, prohibit := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "http://", "https://"} {
		if strings.Contains(jsCodi, prohibit) && !(prohibit == "http://" && strings.Count(jsCodi, prohibit) == strings.Count(jsCodi, "http://www.w3.org/2000/svg")) {
			t.Errorf("panell.js conté %q", prohibit)
		}
	}
	if !strings.Contains(js, "/api/vigila") {
		t.Error("panell.js no fa servir /api/vigila")
	}
	_, css := c.fes("GET", "/panell.css", "", "", "", "", "")
	for _, prohibit := range []string{"@import", "url(http", "url(//"} {
		if strings.Contains(css, prohibit) || strings.Contains(pag, prohibit) {
			t.Errorf("recurs extern: %q", prohibit)
		}
	}
	for _, f := range []string{fitxerX, fitxerEd} {
		k, _ := os.ReadFile(filepath.Join(e.casa("b"), f))
		if bytes.Contains([]byte(pag+js+css), bytes.TrimSpace(k)) {
			t.Fatal("clau privada al panell")
		}
	}
}
