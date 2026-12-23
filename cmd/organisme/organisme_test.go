package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/colonia"
)

type crida struct{ metode, ruta, cos string }

// prepara deixa una colònia amb un repo local, el seu remot i un GitHub fals.
func prepara(t *testing.T) (*casa, *cau, *[]crida, string) {
	t.Helper()
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_SYSTEM": "/dev/null",
		"GIT_AUTHOR_NAME": "p", "GIT_AUTHOR_EMAIL": "p@example.com", "GIT_COMMITTER_NAME": "p", "GIT_COMMITTER_EMAIL": "p@example.com",
		"ORGANISME_BRANQUES": "si", "ORGANISME_CAP": "", "ORGANISME_PEU": "", "ORGANISME_COMMIT": ""} {
		t.Setenv(k, v)
	}
	dir, remot := t.TempDir(), t.TempDir()
	c := &cau{dir: filepath.Join(dir, "cau")}
	d := c.ruta("ana/un")
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
	fes := func(dir string, args ...string) string {
		t.Helper()
		out, err := git(dir, args...)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return out
	}
	fes(remot, "init", "-q", "--bare")
	fes(d, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(d, "a.md"), []byte("promesa\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fes(d, "add", "a.md")
	fes(d, "commit", "-q", "-m", "x")
	fes(d, "remote", "add", "origin", remot)
	fes(d, "push", "-q", "origin", "main")

	var crides []crida
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		crides = append(crides, crida{r.Method, r.URL.Path, string(b)})
		_ = json.NewEncoder(w).Encode(map[string]string{"html_url": "https://github.com" + strings.TrimPrefix(r.URL.Path, "/repos") + "/7"})
	}))
	t.Cleanup(srv.Close)
	k := &casa{dir: dir, gh: &github{"", srv.URL, srv.Client()}, ara: func() time.Time { return time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC) }}
	if err := k.crea("cuida", "ana", "ana/un", []string{"ana/un"}); err != nil {
		t.Fatal(err)
	}
	k.ter = colonia.Territori{Repos: []colonia.Repo{{Nom: "ana/un", Porta: "llegible", Branca: "main", Commit: fes(d, "rev-parse", "HEAD")}}}
	return k, c, &crides, remot
}

func troballa(eds ...colonia.Edicio) colonia.Troballa {
	return colonia.Troballa{Regla: colonia.Regla{ID: "r-1", Titol: "t", Fes: "f", Origen: "o", Obre: "ana/un", Edicions: eds}}
}

func TestActua(t *testing.T) {
	k, c, crides, remot := prepara(t)
	bona := colonia.Edicio{Cami: "a.md", Vell: "promesa", Nou: "fet"}

	on, err := k.actua(troballa(bona), c)
	if err != nil || len(*crides) != 1 || (*crides)[0].ruta != "/repos/ana/un/pulls" {
		t.Fatal(on, err, *crides)
	}
	if s, _ := git(remot, "show", "organisme/r-1:a.md"); s != "fet" {
		t.Errorf("la branca porta %q", s)
	}
	if s, _ := git(remot, "show", "main:a.md"); s != "promesa" {
		t.Error("ha tocat la branca principal")
	}
	if s, _ := c.Text("ana/un", "a.md"); s != "promesa\n" {
		t.Error("el cau no ha quedat com era")
	}

	t.Setenv("ORGANISME_BRANQUES", "no")
	if _, err := k.actua(troballa(bona), c); err != nil || (*crides)[1].ruta != "/repos/ana/un/issues" || !strings.Contains((*crides)[1].cos, "+fet") {
		t.Error("sense branques, el canvi ha d'anar dins la incidència", err)
	}

	n := len(*crides)
	if _, err := k.actua(troballa(colonia.Edicio{Cami: "../../../colonia.json", Vell: "cuida", Nou: "x"}), c); err == nil {
		t.Error("ha editat fora del repo")
	}
	k.ter.Repos[0].Public = true
	if _, err := k.actua(troballa(), c); err == nil {
		t.Error("ha escrit en un repo públic")
	}
	k.ter.Repos[0].Public = false
	k.col.Portes = nil
	if _, err := k.actua(troballa(), c); err == nil {
		t.Error("ha escrit amb la porta tancada")
	}
	if len(*crides) != n {
		t.Error("ha cridat GitHub sense permís")
	}
}

func TestOrdres(t *testing.T) {
	k, _, crides, _ := prepara(t)
	k.anota(k.col.ID, "obre", "r-1", "https://github.com/ana/un/issues/7", "t")
	envia := func(tipus, objectiu string, dades map[string]string) ordre {
		t.Helper()
		o := ordre{ID: "o" + tipus, Quan: "x", Tipus: tipus, Objectiu: objectiu, Dades: dades, Estat: "pendent"}
		if err := k.desaOrdre(o); err != nil {
			t.Fatal(err)
		}
		if err := k.obeeix(); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(k.dirOrdres(), o.ID+".json"))
		if err := json.Unmarshal(b, &o); err != nil {
			t.Fatal(err)
		}
		return o
	}
	for _, p := range []struct {
		tipus, objectiu string
		dades           map[string]string
		estat           string
	}{
		{"pausa", k.col.ID, nil, "feta"},
		{"repren", k.col.ID, nil, "feta"},
		{"retira", k.col.ID, nil, "refusada"},
		{"crea", "", map[string]string{"proposit": "x"}, "refusada"},
		{"porta", "github:pau/un", map[string]string{"porta": "oberta"}, "refusada"},
		{"porta", "github:ana/un", map[string]string{"porta": "tancada"}, "feta"},
		{"desfes", "f2", nil, "feta"},
		{"desfes", "f2", nil, "refusada"},
		{"esborra", "", nil, "refusada"},
	} {
		if o := envia(p.tipus, p.objectiu, p.dades); o.Estat != p.estat || o.Resposta == "" {
			t.Errorf("%s %s: %+v", p.tipus, p.objectiu, o)
		}
	}
	if len(k.col.Portes) != 0 {
		t.Error("la porta segueix oberta")
	}
	if len(*crides) != 1 || (*crides)[0].metode != "PATCH" || (*crides)[0].ruta != "/repos/ana/un/issues/7" {
		t.Errorf("desfer: %+v", *crides)
	}
	// El camí de la web: demanar no toca res fins que el cicle obeeix.
	if k.demana("esborra", "x", "") != errCodi("tipus_desconegut") || k.demana("porta", "github:ana/un", "") != errCodi("ordre_incompleta") {
		t.Error("ha acceptat una ordre dolenta")
	}
	if err := k.demana("pausa", k.col.ID, ""); err != nil || k.col.Pausa {
		t.Error("demanar no ha de pausar", err)
	}
	var b strings.Builder
	if err := k.ensenya(&b); err != nil || !strings.Contains(b.String(), `"estat":"pendent"`) {
		t.Error("l'ordre pendent no es veu", err)
	}
	if err := k.cicle(true); err != nil || !k.col.Pausa || len(*crides) != 1 {
		t.Error("el cicle ha d'obeir la pausa abans de mirar res", err)
	}
	// Una altra màquina, amb la mateixa carpeta, continua on era.
	altra := &casa{dir: k.dir, ara: k.ara}
	if err := altra.obre(); err != nil || altra.col.ID != k.col.ID || len(altra.reg) != len(k.reg) {
		t.Error("no continua", err)
	}
}
