//go:build !js

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/perimetre"
)

func postMemoria(c client, body string) (int, string) {
	return c.fes("POST", "/api/memoria", "", "http://"+c.host, "same-origin", "application/json", body)
}

func notesDe(t *testing.T, body string) map[string]notaPanell {
	t.Helper()
	var r struct {
		Notes []notaPanell `json:"notes"`
	}
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatalf("resposta: %v %s", err, body)
	}
	out := map[string]notaPanell{}
	for _, n := range r.Notes {
		out[n.Clau] = n
	}
	return out
}

func TestMemoriaPanellEditableINomesLectura(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	c := e.porta("a", true)
	c.ok("9x_memoria_desa", map[string]any{"clau": "projecte/objectiu", "valor": "VALOR-PRIVAT-MEMORIA", "agent": "claude"})

	cp, tanca := obrePanell(t, e, "a")
	defer tanca()

	// Llegir el contingut: endpoint propi; /api/estat continua sense valors.
	code, body := cp.fes("GET", "/api/memoria", "", "", "same-origin", "", "")
	if code != 200 || !strings.Contains(body, "VALOR-PRIVAT-MEMORIA") {
		t.Fatalf("GET /api/memoria: %d %s", code, body)
	}
	_, estat := cp.fes("GET", "/api/estat", "", "", "", "", "")
	if strings.Contains(estat, "VALOR-PRIVAT-MEMORIA") {
		t.Fatal("/api/estat exposa el valor de la memòria")
	}

	// Crear una regla «només lectura» com a humà.
	code, body = postMemoria(cp, `{"accio":"crea","clau":"regles/to","valor":"Respon sempre en català","nomes_lectura":true}`)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	n := notesDe(t, body)["regles/to"]
	if !n.NomesLectura || n.Autor != autorHuma || n.Valor != "Respon sempre en català" {
		t.Fatalf("nota creada: %+v", n)
	}
	fi, err := os.Stat(filepath.Join(e.casa("a"), fitxerMemoria))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos memoria.json: %v %v", fi, err)
	}

	// L'assistent la llegeix i sap que és només lectura.
	l := c.ok("9x_memoria_llegeix", map[string]any{"prefix": "regles/"})
	ents, _ := l["entrades"].([]any)
	if len(ents) != 1 {
		t.Fatalf("llegeix: %v", l)
	}
	if ent := ents[0].(map[string]any); ent["nomes_lectura"] != true || ent["valor"] != "Respon sempre en català" {
		t.Fatalf("llegeix nomes_lectura: %v", ent)
	}
	l = c.ok("9x_memoria_llegeix", map[string]any{"prefix": "projecte/"})
	if ent := l["entrades"].([]any)[0].(map[string]any); ent["nomes_lectura"] != false {
		t.Fatalf("una nota normal ha de dir nomes_lectura=false: %v", ent)
	}

	// L'assistent no la pot sobreescriure.
	m, isErr, raw := c.crida("9x_memoria_desa", map[string]any{"clau": "regles/to", "valor": "Respon en anglès", "agent": "cursor"})
	if !isErr || m["error"] != errNomesLectura || !strings.Contains(raw, "només lectura") {
		t.Fatalf("desa sobre només lectura: %s", raw)
	}
	// Una nota normal sí.
	c.ok("9x_memoria_desa", map[string]any{"clau": "projecte/objectiu", "valor": "nou valor", "agent": "cursor"})

	// El propietari sí que la pot editar, i continua sent només lectura.
	code, body = postMemoria(cp, `{"accio":"edita","clau":"regles/to","valor":"Respon sempre en català i amb frases curtes"}`)
	if code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	if n := notesDe(t, body)["regles/to"]; n.Valor != "Respon sempre en català i amb frases curtes" || !n.NomesLectura || n.Autor != autorHuma || n.Versio != 2 {
		t.Fatalf("nota editada: %+v", n)
	}

	// Treure la marca: l'assistent ja la pot canviar.
	if code, body = postMemoria(cp, `{"accio":"edita","clau":"regles/to","nomes_lectura":false}`); code != 200 || notesDe(t, body)["regles/to"].NomesLectura {
		t.Fatalf("desmarca: %d %s", code, body)
	}
	c.ok("9x_memoria_desa", map[string]any{"clau": "regles/to", "valor": "lliure", "agent": "cursor"})
	// I tornar-la a marcar.
	if code, body = postMemoria(cp, `{"accio":"edita","clau":"regles/to","nomes_lectura":true}`); code != 200 || !notesDe(t, body)["regles/to"].NomesLectura {
		t.Fatalf("marca: %d %s", code, body)
	}

	// Secrets refusats també des del panell.
	for _, b := range []string{
		`{"accio":"crea","clau":"api","valor":"sk-proj-abcdefghijklmnop"}`,
		`{"accio":"crea","clau":"password","valor":"hola"}`,
		`{"accio":"edita","clau":"projecte/objectiu","valor":"ghp_abcdefghijklmnopqrstuvwxyz"}`,
	} {
		if code, body := postMemoria(cp, b); code != 400 || !strings.Contains(body, errSecret) {
			t.Errorf("secret %s: %d %s", b, code, body)
		}
	}
	// Crear una clau existent, editar-ne una que no hi és, camps desconeguts.
	if code, _ := postMemoria(cp, `{"accio":"crea","clau":"regles/to","valor":"x"}`); code != 400 {
		t.Errorf("crea existent: %d", code)
	}
	if code, _ := postMemoria(cp, `{"accio":"edita","clau":"no/hi/es","valor":"x"}`); code != 404 {
		t.Errorf("edita inexistent: %d", code)
	}
	if code, _ := postMemoria(cp, `{"accio":"crea","clau":"a","valor":"x","extra":1}`); code != 400 {
		t.Errorf("camp desconegut: %d", code)
	}

	// Proteccions d'origen: un altre lloc o un altre Host no hi poden escriure ni llegir.
	if code, _ := cp.fes("POST", "/api/memoria", "", "http://mal.example", "cross-site", "application/json", `{"accio":"esborra","clau":"regles/to"}`); code != 403 {
		t.Errorf("origen estrany: %d", code)
	}
	if code, _ := cp.fes("POST", "/api/memoria", "", "", "", "application/json", `{"accio":"esborra","clau":"regles/to"}`); code != 403 {
		t.Errorf("sense Origin: %d", code)
	}
	if code, _ := cp.fes("GET", "/api/memoria", "mal.example", "", "", "", ""); code != 403 {
		t.Errorf("Host estrany: %d", code)
	}
	if code, _ := cp.fes("GET", "/api/memoria", "", "", "cross-site", "", ""); code != 403 {
		t.Errorf("Sec-Fetch-Site cross-site: %d", code)
	}

	// Esborrar.
	code, body = postMemoria(cp, `{"accio":"esborra","clau":"regles/to"}`)
	if code != 200 {
		t.Fatalf("esborra: %d %s", code, body)
	}
	if _, ok := notesDe(t, body)["regles/to"]; ok {
		t.Fatal("la nota esborrada encara hi és")
	}
	if code, _ := postMemoria(cp, `{"accio":"esborra","clau":"regles/to"}`); code != 404 {
		t.Errorf("esborra dos cops: %d", code)
	}
}

func TestMemoriaNomesLecturaIEsborradaAmbSincronitzacio(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	ara := time.Date(2026, 12, 24, 6, 0, 0, 0, time.UTC)
	ca := e.porta("a", true)
	cb := e.porta("b", true)
	ca.n.ara = func() time.Time { return ara }
	cb.n.ara = func() time.Time { return ara }
	if _, err := ca.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}
	if _, err := cb.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}
	// B desa una nota i la comparteix.
	cb.ok("9x_memoria_desa", map[string]any{"clau": "regles/to", "valor": "versió de B", "agent": "claude"})
	cb.ok("9x_memoria_desa", map[string]any{"clau": "tmp/nota", "valor": "per esborrar", "agent": "claude"})
	if _, err := cb.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}
	if _, err := ca.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}
	// A (el propietari) fixa la regla i l'esborra l'altra.
	if err := ca.n.canviaMemoriaPanell(peticioMemoria{Accio: "edita", Clau: "regles/to", NomesLectura: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if err := ca.n.canviaMemoriaPanell(peticioMemoria{Accio: "edita", Clau: "regles/to", Valor: ptr("regla del propietari")}); err != nil {
		t.Fatal(err)
	}
	if err := ca.n.canviaMemoriaPanell(peticioMemoria{Accio: "esborra", Clau: "tmp/nota"}); err != nil {
		t.Fatal(err)
	}
	// B escriu una versió més nova de la regla i la publica.
	ara = ara.Add(time.Minute)
	cb.ok("9x_memoria_desa", map[string]any{"clau": "regles/to", "valor": "versió nova de B", "agent": "cursor"})
	if _, err := cb.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}
	if _, err := ca.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}
	m, err := ca.p.carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	if x := m.Entrades["regles/to"]; x.Valor != "regla del propietari" || !x.NomesLectura {
		t.Fatalf("la sincronització ha trepitjat un bloc només lectura: %+v", x)
	}
	if _, ok := m.Entrades["tmp/nota"]; ok {
		t.Fatal("la sincronització ha fet reaparèixer una nota esborrada pel propietari")
	}
	_ = perimetre.MaxMemoriaMCP
}

func TestMemoriaPanellFalsosPositiusIFragment(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	c0 := e.porta("a", true)
	c0.ok("9x_memoria_desa", map[string]any{"clau": "projecte/objectiu", "valor": "base", "agent": "claude"})
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()

	for _, valor := range []string{
		"La masia de l'Asia és una fantasia.",
		"Eso es demasiado.",
		"desk-top, task-list i risk-based",
		"basic plan",
		"the bearer of this letter",
	} {
		cos := `{"accio":"crea","clau":"nota/` + strings.ReplaceAll(valor[:8], " ", "_") + `","valor":"` + valor + `"}`
		if code, body := postMemoria(cp, cos); code != 200 {
			t.Errorf("nota normal refusada %q: %d %s", valor, code, body)
		}
	}

	secret := "ghp_" + strings.Repeat("A1b2", 9)
	code, body := postMemoria(cp, `{"accio":"crea","clau":"api","valor":"nota `+secret+`"}`)
	if code != 400 || !strings.Contains(body, errSecret) || !strings.Contains(body, `"fragment":"ghp_A1b2A1b2…"`) || strings.Contains(body, secret) {
		t.Fatalf("el panell ha de tornar el fragment emmascarat: %d %s", code, body)
	}
	if !strings.Contains(body, `"fragment_camp":"valor"`) || !strings.Contains(body, `"fragment_inici":5`) || !strings.Contains(body, `"fragment_llargada":40`) {
		t.Fatalf("cal la posició UTF-16 del fragment: %s", body)
	}
	url := "https://" + "usuari:contrasenya" + "@" + "exemple.test/cami"
	code, body = postMemoria(cp, `{"accio":"crea","clau":"url","valor":"`+url+`"}`)
	if code != 400 || !strings.Contains(body, `"fragment":"usuari:…@exemple.test"`) || strings.Contains(body, "contrasenya") {
		t.Fatalf("la URL no pot mostrar la contrasenya: %d %s", code, body)
	}

	c := e.porta("a", true)
	_, _, raw := c.crida("9x_memoria_desa", map[string]any{"clau": "api2", "valor": secret, "agent": "claude"})
	if strings.Contains(raw, "fragment") || strings.Contains(raw, secret) {
		t.Fatalf("MCP no pot tornar el fragment ni el secret: %s", raw)
	}
}

func ptr[T any](v T) *T { return &v }
