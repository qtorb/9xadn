//go:build !js

package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type respHistorial struct {
	Historial  []versioVista `json:"historial"`
	Esborrades []versioVista `json:"esborrades"`
	Total      int           `json:"total"`
}

func cosCrit(accio, regla string) string {
	b, _ := json.Marshal(map[string]any{"accio": accio, "clau": "criteri/tramuntana", "valor": criteri("Tramuntana", regla)})
	return string(b)
}

func getHistorial(t *testing.T, c client, clau string) respHistorial {
	t.Helper()
	p := "/api/memoria/historial"
	if clau != "" {
		p += "?clau=" + url.QueryEscape(clau)
	}
	code, body := c.fes("GET", p, "", "", "same-origin", "", "")
	if code != 200 {
		t.Fatalf("GET %s: %d %s", p, code, body)
	}
	var r respHistorial
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func postRestaura(c client, body string) (int, string) {
	return c.fes("POST", "/api/memoria/restaura", "", "http://"+c.host, "same-origin", "application/json", body)
}

func llegeixNotes(t *testing.T, c client) map[string]notaPanell {
	t.Helper()
	code, body := c.fes("GET", "/api/memoria", "", "", "same-origin", "", "")
	if code != 200 {
		t.Fatalf("GET /api/memoria: %d %s", code, body)
	}
	return notesDe(t, body)
}

func TestMemoriaVersionadaPanellIMCP(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c, tanca := obrePanell(t, e, "a")
	defer tanca()
	mcpC := e.porta("a", true)

	// Compatibilitat: memoria.json antic sense historial.
	if code, body := postMemoria(c, cosCrit("crea", "14 dies")); code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	if n := llegeixNotes(t, c)["criteri/tramuntana"]; n.Versions != 0 {
		t.Fatalf("nota nova amb versions: %d", n.Versions)
	}
	if _, err := os.Stat(filepath.Join(e.casa("a"), fitxerHistorial)); !os.IsNotExist(err) {
		t.Fatal("no s'ha de crear historial sense canvis")
	}

	// Edició des del panell → versió 1.
	if code, body := postMemoria(c, cosCrit("edita", "21 dies")); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	h := getHistorial(t, c, "criteri/tramuntana")
	if len(h.Historial) != 1 || h.Historial[0].Versio != 1 || h.Historial[0].Motiu != "actualitzada" || !strings.Contains(h.Historial[0].Valor, "14 dies") || h.Historial[0].Autor != autorHuma {
		t.Fatalf("historial després d'editar: %+v", h.Historial)
	}

	// Desar exactament el mateix contingut no duplica (i, sense canviar el
	// text, la protecció no es toca: la nota creada des del panell és protegida).
	postMemoria(c, cosCrit("edita", "21 dies"))
	if h := getHistorial(t, c, "criteri/tramuntana"); len(h.Historial) != 1 {
		t.Fatalf("desat idèntic ha duplicat: %+v", h.Historial)
	}
	if n := llegeixNotes(t, c)["criteri/tramuntana"]; !n.NomesLectura {
		t.Fatalf("editar sense canviar el text ha tret la protecció: %+v", n)
	}
	postMemoria(c, `{"accio":"edita","clau":"criteri/tramuntana","nomes_lectura":false}`)

	// Només lectura canviat → versions 2 (desmarcar) i 3 (tornar a marcar).
	postMemoria(c, `{"accio":"edita","clau":"criteri/tramuntana","nomes_lectura":true}`)
	h = getHistorial(t, c, "criteri/tramuntana")
	if len(h.Historial) != 3 || h.Historial[0].Versio != 3 || h.Historial[0].NomesLectura {
		t.Fatalf("canvi de només lectura: %+v", h.Historial)
	}
	postMemoria(c, `{"accio":"edita","clau":"criteri/tramuntana","nomes_lectura":false}`)

	// MCP: mateix contingut no desa versió; contingut nou sí.
	mcpC.ok("9x_memoria_desa", map[string]any{"clau": "criteri/tramuntana", "valor": criteri("Tramuntana", "21 dies"), "agent": "claude"})
	abans := len(getHistorial(t, c, "criteri/tramuntana").Historial)
	mcpC.ok("9x_memoria_desa", map[string]any{"clau": "criteri/tramuntana", "valor": criteri("Tramuntana", "21 dies"), "agent": "claude"})
	if n := len(getHistorial(t, c, "criteri/tramuntana").Historial); n != abans {
		t.Fatalf("MCP idèntic ha desat versió: %d → %d", abans, n)
	}
	mcpC.ok("9x_memoria_desa", map[string]any{"clau": "criteri/tramuntana", "valor": criteri("Tramuntana", "30 dies"), "agent": "grok"})
	h = getHistorial(t, c, "criteri/tramuntana")
	if len(h.Historial) != abans+1 || h.Historial[0].Versio != abans+1 {
		t.Fatalf("MCP edició: %+v", h.Historial)
	}
	// 9x_memoria_llegeix continua tornant el valor vigent.
	l := mcpC.ok("9x_memoria_llegeix", map[string]any{"prefix": "criteri/tramuntana"})
	raw, _ := json.Marshal(l)
	if !strings.Contains(string(raw), "30 dies") || strings.Contains(string(raw), "historial") {
		t.Fatalf("lectura MCP: %s", raw)
	}

	// Projecte canviat des del panell.
	postMemoria(c, `{"accio":"crea","clau":"lliure","valor":"nota","projecte":"A"}`)
	postMemoria(c, `{"accio":"edita","clau":"lliure","projecte":"B"}`)
	if h := getHistorial(t, c, "lliure"); len(h.Historial) != 1 || h.Historial[0].Projecte != "A" {
		t.Fatalf("canvi de projecte: %+v", h.Historial)
	}

	// GET /api/memoria exposa el nombre de versions.
	notes := llegeixNotes(t, c)
	if notes["criteri/tramuntana"].Versions != len(h.Historial) {
		t.Fatalf("versions a GET /api/memoria: %d, vol %d", notes["criteri/tramuntana"].Versions, len(h.Historial))
	}

	// Esborrar → versió amb motiu esborrada, recuperable.
	postMemoria(c, `{"accio":"esborra","clau":"lliure"}`)
	tot := getHistorial(t, c, "")
	trobada := false
	for _, v := range tot.Esborrades {
		if v.Clau == "lliure" && v.Valor == "nota" && v.Projecte == "B" && !v.Existeix {
			trobada = true
		}
	}
	if !trobada {
		t.Fatalf("nota esborrada no recuperable: %+v", tot.Esborrades)
	}
	hl := getHistorial(t, c, "lliure")
	if len(hl.Historial) != 2 || hl.Historial[0].Motiu != "esborrada" {
		t.Fatalf("historial de la nota esborrada: %+v", hl.Historial)
	}
	code, body := postRestaura(c, fmt.Sprintf(`{"clau":"lliure","versio":%d}`, hl.Historial[0].Versio))
	if code != 200 {
		t.Fatalf("restaura esborrada: %d %s", code, body)
	}
	if n, ok := llegeixNotes(t, c)["lliure"]; !ok || n.Valor != "nota" || n.Projecte != "B" {
		t.Fatalf("nota esborrada no recuperada: %+v", n)
	}

	// Permisos 0600.
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(filepath.Join(e.casa("a"), fitxerHistorial))
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("permisos historial: %v", err)
		}
	}
}

func TestMemoriaVersionadaRestauraReversible(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c, tanca := obrePanell(t, e, "a")
	defer tanca()
	postMemoria(c, `{"accio":"crea","clau":"r","valor":"v1","projecte":"P1","nomes_lectura":true}`)
	postMemoria(c, `{"accio":"edita","clau":"r","valor":"v2","projecte":"P2","nomes_lectura":false}`)
	// Valor explícit de nomes_lectura: es respecta (sense ell, un text nou
	// escrit per la persona deixaria la nota protegida).
	postMemoria(c, `{"accio":"edita","clau":"r","valor":"v3","nomes_lectura":false}`)
	h := getHistorial(t, c, "r")
	if len(h.Historial) != 2 || h.Historial[1].Valor != "v1" {
		t.Fatalf("historial: %+v", h.Historial)
	}
	code, body := postRestaura(c, `{"clau":"r","versio":1}`)
	if code != 200 {
		t.Fatalf("restaura: %d %s", code, body)
	}
	n := llegeixNotes(t, c)["r"]
	if n.Valor != "v1" || n.Projecte != "P1" || !n.NomesLectura {
		t.Fatalf("restauració incompleta: %+v", n)
	}
	h = getHistorial(t, c, "r")
	if len(h.Historial) != 3 || h.Historial[0].Motiu != "restaurada" || h.Historial[0].Valor != "v3" || h.Historial[0].Versio != 3 {
		t.Fatalf("l'estat anterior no s'ha desat en restaurar: %+v", h.Historial)
	}
	// Desfer la restauració.
	if code, body := postRestaura(c, `{"clau":"r","versio":3}`); code != 200 {
		t.Fatalf("desfés: %d %s", code, body)
	}
	if n := llegeixNotes(t, c)["r"]; n.Valor != "v3" || n.Projecte != "P2" || n.NomesLectura {
		t.Fatalf("desfer restauració: %+v", n)
	}
	// Restaurar la versió vigent: sense canvis.
	h = getHistorial(t, c, "r")
	for _, v := range h.Historial {
		if v.Valor == "v3" && v.Projecte == "P2" && !v.NomesLectura {
			if code, _ := postRestaura(c, fmt.Sprintf(`{"clau":"r","versio":%d}`, v.Versio)); code != 409 {
				t.Fatalf("restaurar la vigent: %d", code)
			}
		}
	}
	if code, _ := postRestaura(c, `{"clau":"r","versio":99}`); code != 404 {
		t.Fatalf("versió inexistent: %d", code)
	}
	if code, _ := postRestaura(c, `{"clau":"r","versio":0}`); code != 400 {
		t.Fatalf("versió 0: %d", code)
	}
}

func TestMemoriaVersionadaLimits(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("a"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 30; i++ {
		n.afegeixVersio(entradaMemoria{Clau: "k", Valor: fmt.Sprint(i), Actualitzat: ara(n.ara())}, motiuActualitzada)
	}
	f, err := n.carregaHistorial()
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Entrades) != maxVersionsPerClau || f.Entrades[0].Valor != "10" || f.Entrades[len(f.Entrades)-1].Versio != 30 {
		t.Fatalf("límit per clau: %d %+v", len(f.Entrades), f.Entrades[0])
	}
	for i := 0; i < 250; i++ {
		n.afegeixVersio(entradaMemoria{Clau: fmt.Sprintf("c%d", i), Valor: "x"}, motiuActualitzada)
	}
	f, _ = n.carregaHistorial()
	if len(f.Entrades) != maxVersionsTotal {
		t.Fatalf("límit total: %d", len(f.Entrades))
	}
	// Límit de mida: valors grans.
	gran := strings.Repeat("a", 16<<10)
	for i := 0; i < 40; i++ {
		n.afegeixVersio(entradaMemoria{Clau: fmt.Sprintf("g%d", i%5), Valor: gran}, motiuActualitzada)
	}
	fi, err := os.Stat(filepath.Join(n.casa, fitxerHistorial))
	if err != nil || fi.Size() > maxHistorial {
		t.Fatalf("mida historial: %v %v", fi, err)
	}
	if f, err = n.carregaHistorial(); err != nil || len(f.Entrades) == 0 {
		t.Fatalf("historial després de podar per mida: %v", err)
	}
}

func TestMemoriaVersionadaSeguretat(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c, tanca := obrePanell(t, e, "a")
	defer tanca()
	postMemoria(c, `{"accio":"crea","clau":"s","valor":"1"}`)
	postMemoria(c, `{"accio":"edita","clau":"s","valor":"2"}`)
	ruta := filepath.Join(e.casa("a"), fitxerHistorial)

	// Camps desconeguts i cos mal format.
	for _, cos := range []string{`{"clau":"s","versio":1,"extra":1}`, `{"clau":"s","versio":"1"}`, `{"clau":"s","versio":1}{}`, `no json`, `{"clau":"s","versio":1,"farciment":"` + strings.Repeat("x", 5000) + `"}`} {
		if code, body := postRestaura(c, cos); code != 400 {
			t.Errorf("cos %q: %d %s", retalla(cos, 60), code, body)
		}
	}
	// Origen creuat.
	if code, _ := c.fes("POST", "/api/memoria/restaura", "", "http://maliciós.example", "cross-site", "application/json", `{"clau":"s","versio":1}`); code != 403 {
		t.Errorf("POST origen creuat: %d", code)
	}
	if code, _ := c.fes("POST", "/api/memoria/restaura", "", "", "", "application/json", `{"clau":"s","versio":1}`); code != 403 {
		t.Errorf("POST sense Origin: %d", code)
	}
	if code, _ := c.fes("GET", "/api/memoria/historial", "", "http://maliciós.example", "cross-site", "", ""); code != 403 {
		t.Errorf("GET origen creuat: %d", code)
	}
	if code, _ := c.fes("GET", "/api/memoria/historial", "maliciós.example", "", "", "", ""); code != 403 {
		t.Errorf("GET Host estrany: %d", code)
	}

	n, err := obreNode(e.casa("a"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	bo, _ := os.ReadFile(ruta)
	// JSON malmès i camps desconeguts.
	for _, dolent := range []string{`{no json`, `{"versio":1,"entrades":[],"extra":1}`, `{"versio":2,"entrades":[]}`} {
		if err := os.WriteFile(ruta, []byte(dolent), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := n.carregaHistorial(); err == nil {
			t.Errorf("historial malmès acceptat: %s", dolent)
		}
		if code, _ := c.fes("GET", "/api/memoria/historial", "", "", "same-origin", "", ""); code != 409 {
			t.Errorf("GET amb historial malmès: %d", code)
		}
		// La memòria continua funcionant i no se sobreescriu l'historial malmès.
		if code, body := postMemoria(c, `{"accio":"edita","clau":"s","valor":"3"}`); code != 200 {
			t.Errorf("edició amb historial malmès: %d %s", code, body)
		}
		if b, _ := os.ReadFile(ruta); string(b) != dolent {
			t.Errorf("historial malmès sobreescrit")
		}
		postMemoria(c, `{"accio":"edita","clau":"s","valor":"2"}`)
	}
	// Massa gran.
	if err := os.WriteFile(ruta, []byte(`{"versio":1,"entrades":[],"x":"`+strings.Repeat(" ", maxHistorial)+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := n.carregaHistorial(); err == nil {
		t.Error("historial > 256 KiB acceptat")
	}
	if err := os.WriteFile(ruta, bo, 0o600); err != nil {
		t.Fatal(err)
	}
	// Enllaç simbòlic.
	if runtime.GOOS != "windows" {
		fora := filepath.Join(e.arrel, "fora-historial.json")
		if err := os.WriteFile(fora, bo, 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Remove(ruta)
		if err := os.Symlink(fora, ruta); err != nil {
			t.Fatal(err)
		}
		if _, err := n.carregaHistorial(); err == nil {
			t.Error("enllaç simbòlic acceptat")
		}
		n.afegeixVersio(entradaMemoria{Clau: "s", Valor: "z"}, motiuActualitzada)
		if code, body := postMemoria(c, `{"accio":"edita","clau":"s","valor":"4"}`); code != 200 {
			t.Errorf("edició amb historial enllaçat: %d %s", code, body)
		}
		if code, _ := postRestaura(c, `{"clau":"s","versio":1}`); code == 200 {
			// restaurar pot fallar perquè l'historial no es pot llegir: correcte.
		}
		if b, _ := os.ReadFile(fora); string(b) != string(bo) {
			t.Error("s'ha escrit a través de l'enllaç")
		}
		if fi, err := os.Lstat(ruta); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Error("l'enllaç s'ha substituït")
		}
	}
}

func TestPanellMemoriaVersionadaJS(t *testing.T) {
	js, err := os.ReadFile(filepath.Join("panell", "panell.js"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(js)
	for _, cal := range []string{
		`"hist.button": { ca: "Historial ({n})"`, `en: "History ({n})"`, `es: "Historial ({n})"`,
		`ca: "Restaura aquesta versió", es: "Restaurar esta versión", en: "Restore this version"`,
		`ca: "Abans"`, `es: "Antes", en: "Before"`, `ca: "Ara", es: "Ahora", en: "Now"`,
		`ca: "Notes esborrades ({n})"`, `en: "Deleted notes ({n})"`,
		`"usage.title": { ca: "Ús local", es: "Uso local", en: "Local usage" }`, `te("summary", "usage.title")`,
		"/api/memoria/historial", "/api/memoria/restaura", "calaixHistorial(x)", "seccioEsborrades()",
	} {
		if !strings.Contains(s, cal) {
			t.Errorf("panell.js no conté %q", cal)
		}
	}
	if strings.Contains(s, `el("summary", "Ús local")`) {
		t.Error("«Ús local» encara sense traducció semàntica")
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
		if strings.Contains(l, "Cursor") {
			t.Errorf("text amb Cursor: %s", strings.TrimSpace(l))
		}
	}
}
