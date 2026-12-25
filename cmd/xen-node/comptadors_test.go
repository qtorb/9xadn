//go:build !js

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCriteriEstructuratDesatICompatible(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	c := e.porta("a", true)
	// Nota antiga en text lliure, desada per un assistent.
	c.ok("9x_memoria_desa", map[string]any{"clau": "projecte/objectiu", "valor": "Nota antiga en text lliure", "agent": "claude"})

	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	valor := "9xADN criteri\nProjecte: Tramuntana\nRegla: 14 dies de prova només per a clients nous\nExcepció: Els clients actuals mantenen 30 dies"
	cos, _ := json.Marshal(map[string]any{"accio": "crea", "clau": "criteri/tramuntana", "valor": valor, "nomes_lectura": true})
	if code, body := postMemoria(cp, string(cos)); code != 200 {
		t.Fatalf("crea criteri: %d %s", code, body)
	}
	code, body := cp.fes("GET", "/api/memoria", "", "", "same-origin", "", "")
	notes := notesDe(t, body)
	if code != 200 || notes["criteri/tramuntana"].Valor != valor || !notes["criteri/tramuntana"].NomesLectura {
		t.Fatalf("criteri desat: %d %s", code, body)
	}
	if notes["projecte/objectiu"].Valor != "Nota antiga en text lliure" {
		t.Fatal("la nota antiga ha canviat")
	}
	// L'assistent llegeix el criteri sencer, amb l'excepció, per memoria_llegeix.
	m := c.ok("9x_memoria_llegeix", map[string]any{"prefix": "criteri/"})
	raw, _ := json.Marshal(m)
	r := string(raw)
	if !strings.Contains(r, "Excepció: Els clients actuals mantenen 30 dies") || !strings.Contains(r, "Regla: 14 dies") {
		t.Fatalf("memoria_llegeix no torna el criteri sencer: %s", r)
	}
	// Només lectura: l'assistent no el pot sobreescriure.
	if r := c.codi("9x_memoria_desa", map[string]any{"clau": "criteri/tramuntana", "valor": "canvi", "agent": "claude"}); r != "nomes_lectura" {
		t.Fatalf("només lectura no respectat: %s", r)
	}
}

type vistaC struct {
	DiesActius              int      `json:"dies_actius"`
	SessionsIniciades       int      `json:"sessions_iniciades"`
	LecturesSessioPosterior int      `json:"lectures_sessio_posterior"`
	AssistentsVerificats    int      `json:"assistents_verificats"`
	Assistents              []string `json:"assistents"`
	CriterisDesats          int      `json:"criteris_desats"`
	ResumsCopiats           int      `json:"resums_copiats"`
}

func llegeixC(t *testing.T, cp client) vistaC {
	t.Helper()
	code, body := cp.fes("GET", "/api/comptadors", "", "", "same-origin", "", "")
	var v vistaC
	if code != 200 || json.Unmarshal([]byte(body), &v) != nil {
		t.Fatalf("GET comptadors: %d %s", code, body)
	}
	if strings.Contains(body, "cursor") {
		t.Fatalf("els comptadors mostren «cursor»: %s", body)
	}
	return v
}

func postC(cp client, path, body string) (int, string) {
	return cp.fes("POST", path, "", "http://"+cp.host, "same-origin", "application/json", body)
}

func TestComptadorsLocals(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	casa := e.casa("a")
	n, err := obreNode(casa, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	dia1 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)
	araT := dia1
	n.ara = func() time.Time { return araT }

	n.comptaSessio()
	n.comptaSessio()
	n.comptaDesat() // primer desat: 20 de desembre
	n.comptaCridaMCP("claude")
	n.comptaCridaMCP("claude")
	n.comptaLecturaMCP("claude") // mateix dia: no és sessió posterior
	araT = dia1.AddDate(0, 0, 1)
	n.comptaSessio() // mateix dia? no, dia següent
	n.comptaLecturaMCP("cursor")
	n.comptaLecturaMCP("desconegut")
	n.comptaResumCopiat()

	f, err := n.carregaComptadors()
	if err != nil {
		t.Fatal(err)
	}
	if len(f.DiesActius) != 2 || f.DiesActius[0] != "2026-12-20" || f.DiesActius[1] != "2026-12-21" {
		t.Fatalf("dies actius: %v", f.DiesActius)
	}
	if f.SessionsIniciades != 3 || f.CriterisDesats != 1 || f.LecturesSessioPosterior != 2 || len(f.AssistentsVerificats) != 2 || f.ResumsCopiats != 1 {
		t.Fatalf("comptadors: %+v", f)
	}
	ruta := filepath.Join(casa, fitxerComptadors)
	if runtime.GOOS != "windows" {
		fi, err := os.Lstat(ruta)
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("permisos: %v %v", fi, err)
		}
	}
	raw, _ := os.ReadFile(ruta)
	for _, prohibit := range []string{"Tramuntana", "projecte", "valor"} {
		if strings.Contains(string(raw), prohibit) {
			t.Fatalf("el fitxer de comptadors conté %q", prohibit)
		}
	}

	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	v := llegeixC(t, cp)
	if v.DiesActius != 2 || v.SessionsIniciades != 3 || v.AssistentsVerificats != 2 || !strings.Contains(strings.Join(v.Assistents, ","), "grok-build") {
		t.Fatalf("vista: %+v", v)
	}
	if code, body := postC(cp, "/api/comptadors/copia", `{"fet":true}`); code != 200 {
		t.Fatalf("copia: %d %s", code, body)
	}
	if v := llegeixC(t, cp); v.ResumsCopiats != 2 {
		t.Fatalf("resums copiats: %+v", v)
	}
	if code, _ := postC(cp, "/api/comptadors/copia", `{"fet":true,"text":"x"}`); code != 400 {
		t.Fatal("camp desconegut acceptat")
	}
	if code, _ := postC(cp, "/api/comptadors/reinicia", `{"confirma":false}`); code != 400 {
		t.Fatal("reinici sense confirmació")
	}
	// Origen extern: refusat pel middleware de loopback/mateix origen.
	if code, _ := cp.fes("POST", "/api/comptadors/reinicia", "", "http://mal.example", "cross-site", "application/json", `{"confirma":true}`); code != 403 {
		t.Fatal("reinici des d'un altre origen")
	}
	if code, _ := cp.fes("POST", "/api/comptadors/reinicia", "", "", "", "application/json", `{"confirma":true}`); code != 403 {
		t.Fatal("reinici sense Origin")
	}
	if code, _ := cp.fes("GET", "/api/comptadors", "mal.example", "", "", "", ""); code != 403 {
		t.Fatal("GET amb Host estrany")
	}
	if code, _ := cp.fes("POST", "/api/comptadors", "", "http://"+cp.host, "same-origin", "application/json", "{}"); code == 200 {
		t.Fatal("POST a /api/comptadors acceptat")
	}
	if code, body := postC(cp, "/api/comptadors/reinicia", `{"confirma":true}`); code != 200 {
		t.Fatalf("reinici: %d %s", code, body)
	}
	if v := llegeixC(t, cp); v.DiesActius != 0 || v.SessionsIniciades != 0 || v.CriterisDesats != 0 || v.ResumsCopiats != 0 || v.LecturesSessioPosterior != 0 || v.AssistentsVerificats != 0 {
		t.Fatalf("després del reinici: %+v", v)
	}
}

func TestComptadorsFitxerNoSegur(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	casa := e.casa("a")
	n, err := obreNode(casa, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(casa, fitxerComptadors)
	// Massa gran.
	if err := os.WriteFile(ruta, []byte(`{"versio":1,"dies_actius":["`+strings.Repeat(" ", maxComptadors)+`"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := n.carregaComptadors(); err == nil {
		t.Fatal("fitxer massa gran acceptat")
	}
	n.comptaSessio() // no ha de petar ni sobreescriure? escriuPrivat sobreescriu un fitxer regular
	// Mal format.
	if err := os.WriteFile(ruta, []byte(`{"versio":1,"extra":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := n.carregaComptadors(); err == nil {
		t.Fatal("camp desconegut acceptat")
	}
	if runtime.GOOS != "windows" {
		fora := filepath.Join(e.arrel, "fora.json")
		if err := os.WriteFile(fora, []byte(`{"versio":1}`), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Remove(ruta)
		if err := os.Symlink(fora, ruta); err != nil {
			t.Fatal(err)
		}
		if _, err := n.carregaComptadors(); err == nil {
			t.Fatal("enllaç simbòlic acceptat")
		}
		n.comptaSessio()
		if err := n.reiniciaComptadors(); err == nil {
			t.Fatal("reinici sobre un enllaç")
		}
		if fi, err := os.Lstat(ruta); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Fatal("l'enllaç s'ha substituït")
		}
		if b, _ := os.ReadFile(fora); string(b) != `{"versio":1}` {
			t.Fatal("s'ha escrit a través de l'enllaç")
		}
	}
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	if runtime.GOOS != "windows" {
		if code, _ := cp.fes("GET", "/api/comptadors", "", "", "same-origin", "", ""); code != 409 {
			t.Fatalf("GET amb enllaç: %d", code)
		}
	}
}

func TestPanellCriterisIComptadorsJS(t *testing.T) {
	js, err := os.ReadFile(filepath.Join("panell", "panell.js"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(js)
	for _, cal := range []string{"+ Nou criteri", "Copia resum en Markdown", "/api/comptadors", "9xADN criteri", "Desat només al teu ordinador · No s'envia enlloc", `"+ New rule"`, `"Copy Markdown summary"`, `"Local usage"`, `"+ Nuevo criterio"`} {
		if !strings.Contains(s, cal) {
			t.Errorf("panell.js no conté %q", cal)
		}
	}
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "//") {
			continue
		}
		for _, prohibit := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "eval("} {
			if strings.Contains(l, prohibit) {
				t.Errorf("panell.js conté %q", prohibit)
			}
		}
	}
}
