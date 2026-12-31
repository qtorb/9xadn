//go:build !js

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/mcp"
)

func desaAcces(t *testing.T, o *entornOrg, id string, m map[string]any) (int, string) {
	t.Helper()
	raw, _ := json.Marshal(map[string]any{"id": id, "acces_assistents": m})
	return o.post("/api/organismes/edita", string(raw))
}

func iniciaAssistent(p *portaMCP, nom string) {
	o := &portaObservada{p: p}
	raw, _ := json.Marshal(map[string]string{"name": nom})
	o.MCPInicialitzat(raw)
}

func fitxersMemoria(t *testing.T, casa string) map[string]string {
	t.Helper()
	out := map[string]string{}
	_ = filepath.WalkDir(casa, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		raw, _ := os.ReadFile(p)
		out[p] = string(raw)
		return nil
	})
	return out
}

func TestAccesAssistentsPerDefecteSenseCanvis(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "preu", "valor": "Pressupost 1.200 € per a anna@example.com", "agent": "claude", "projecte": "Web"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "vella", "valor": "antiga", "agent": "claude", "tier": "archive"})
	abans, _ := json.Marshal(senseHores(m.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})))
	iniciaAssistent(m.p, "claude-ai")
	despres, _ := json.Marshal(senseHores(m.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})))
	if string(abans) != string(despres) || strings.Contains(string(despres), "acces_aplicat") {
		t.Fatalf("sense política la lectura ha canviat:\n%s\n%s", abans, despres)
	}
	if !strings.Contains(string(despres), "1.200 €") {
		t.Fatalf("import amagat sense política: %s", despres)
	}
}

func TestAccesAssistentsFiltreIRedaccio(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "core-web", "valor": "Oferta de 1.200 € i €1,200, 900.50€, $500, 1200 EUR, 500 USD. Contacte: anna@example.com", "agent": "claude", "projecte": "Web"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "core-altre", "valor": "Projecte intern 300 €", "agent": "claude", "projecte": "Intern"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "arxiu-web", "valor": "Històric web", "agent": "claude", "projecte": "web", "tier": "archive"})
	if code, body := desaAcces(t, o, organismeInicial, map[string]any{
		"claude-desktop": map[string]any{"nivell_maxim": "core", "projectes_permesos": []string{" WEB "}, "amaga_imports": true, "amaga_correus": true},
		"*":              map[string]any{"amaga_correus": true},
	}); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	abans := fitxersMemoria(t, o.casa)

	// Claude: regla exacta.
	iniciaAssistent(m.p, "claude-ai")
	r := m.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})
	raw, _ := json.Marshal(r)
	if k := claus(r); k != "core-web" {
		t.Fatalf("claude claus: %s", k)
	}
	for _, prohibit := range []string{"1.200", "€1,200", "900.50", "$500", "1200 EUR", "500 USD", "anna@example.com", "300 €"} {
		if strings.Contains(string(raw), prohibit) {
			t.Fatalf("claude veu %q: %s", prohibit, raw)
		}
	}
	if !strings.Contains(string(raw), textImportAmagat) || !strings.Contains(string(raw), textCorreuAmagat) {
		t.Fatalf("sense marques de redacció: %s", raw)
	}
	aa, _ := r["acces_aplicat"].(map[string]any)
	if aa == nil || aa["assistent"] != "claude-desktop" || aa["notes_omeses"] != float64(2) || aa["camps_redactats"].(float64) < 7 {
		t.Fatalf("acces_aplicat: %v", r["acces_aplicat"])
	}
	// v0.06.9: arxiu_total 0 no surt; si surt, ha de ser 0.
	if v, hi := r["arxiu_total"]; hi && v != float64(0) {
		t.Fatalf("arxiu_total filtrat: %v", r["arxiu_total"])
	}
	// Cerca: no es pot endevinar l'import.
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"cerca": "1.200"})); k != "" {
		t.Fatalf("cerca revela import: %s", k)
	}

	// Grok Build (client intern «cursor»): cau a «*», només correus.
	g := &mcpClient{t: t, p: &portaMCP{n: m.n, bustia: m.p.bustia}, n: m.n}
	iniciaAssistent(g.p, "Cursor")
	rg := g.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})
	rawg, _ := json.Marshal(rg)
	if k := claus(rg); k != "arxiu-web,core-altre,core-web" {
		t.Fatalf("grok claus: %s", k)
	}
	if strings.Contains(string(rawg), "anna@example.com") || !strings.Contains(string(rawg), "1.200 €") {
		t.Fatalf("grok redacció: %s", rawg)
	}

	// Disc intacte.
	despres := fitxersMemoria(t, o.casa)
	for p, c := range abans {
		if strings.Contains(p, "harness-decisions") || strings.Contains(p, "mcp-activitat") || strings.Contains(p, "comptador") {
			continue
		}
		if despres[p] != c {
			t.Fatalf("la lectura ha modificat %s", p)
		}
	}
	for p, c := range despres {
		if strings.Contains(c, "1.200 €") && strings.Contains(p, "memoria") {
			goto trobat
		}
	}
	t.Fatalf("la memòria desada ha perdut l'import")
trobat:

	// Coverage Ledger: lectura_filtrada amb recomptes i sense valors.
	led, err := os.ReadFile(filepath.Join(o.casa, fitxerHarness))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(led), reglaLecturaFiltrada) || !strings.Contains(string(led), "notes_omeses=2") {
		t.Fatalf("ledger sense lectura_filtrada: %s", led)
	}
	for _, prohibit := range []string{"1.200", "anna@example.com", "900.50"} {
		if strings.Contains(string(led), prohibit) {
			t.Fatalf("ledger filtra %q", prohibit)
		}
	}
	if fi, _ := os.Lstat(filepath.Join(o.casa, fitxerHarness)); fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos ledger: %v", fi.Mode())
	}
}

func TestAccesAssistentsGrokExacteIAmbigu(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "a", "valor": "core", "agent": "claude"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "b", "valor": "arxiu", "agent": "claude", "tier": "archive"})
	if code, body := desaAcces(t, o, organismeInicial, map[string]any{"grok-build": map[string]any{"nivell_maxim": "core"}}); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	iniciaAssistent(m.p, "grok-build")
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})); k != "a" {
		t.Fatalf("grok: %s", k)
	}
	c := &mcpClient{t: t, p: &portaMCP{n: m.n, bustia: m.p.bustia}, n: m.n}
	iniciaAssistent(c.p, "claude")
	if k := claus(c.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})); k != "a,b" {
		t.Fatalf("claude sense regla: %s", k)
	}
	// Mateixa porta HTTP: Claude i Grok → identitat ambigua → la més restrictiva.
	iniciaAssistent(c.p, "Grok")
	r := c.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})
	if k := claus(r); k != "a" {
		t.Fatalf("ambigu: %s", k)
	}
}

func TestAccesAssistentsValidacio(t *testing.T) {
	o := nouEntornOrg(t)
	for _, dolent := range []map[string]any{
		{"chatgpt": map[string]any{"nivell_maxim": "core"}},
		{"claude-desktop": map[string]any{"nivell_maxim": "archive"}},
		{"claude-desktop": map[string]any{"projectes_permesos": make([]string, 21)}},
		{"claude-desktop": map[string]any{"projectes_permesos": []string{strings.Repeat("x", 500)}}},
		{strings.Repeat("a", 300): map[string]any{}},
	} {
		if code, body := desaAcces(t, o, organismeInicial, dolent); code != 400 {
			t.Fatalf("acceptat %v: %d %s", dolent, code, body)
		}
	}
	// Claus duplicades després de normalitzar.
	if code, _ := o.post("/api/organismes/edita", `{"id":"multi-llm-context","acces_assistents":{"other":{},"Other":{}}}`); code != 400 {
		t.Fatalf("duplicat: %d", code)
	}
	// Origen extern refusat.
	code, _ := o.c.fes("POST", "/api/organismes/edita", "", "http://evil.example", "cross-site", "application/json", `{"id":"multi-llm-context","acces_assistents":{}}`)
	if code == 200 {
		t.Fatalf("origen extern acceptat")
	}
	if code, body := desaAcces(t, o, organismeInicial, map[string]any{"*": map[string]any{"nivell_maxim": "tot"}}); code != 200 {
		t.Fatalf("tot: %d %s", code, body)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	if g := trobaOrganisme(reg, organismeInicial).Governanca; g == nil || len(g.AccesAssistents) != 1 || g.AccesAssistents["*"].NivellMaxim != "" {
		t.Fatalf("desat: %+v", g)
	}
	if code, _ := desaAcces(t, o, organismeInicial, map[string]any{}); code != 200 {
		t.Fatalf("buida")
	}
}

func TestAccesAssistentsExportImport(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := desaAcces(t, o, organismeInicial, map[string]any{
		"grok-build": map[string]any{"nivell_maxim": "core", "projectes_permesos": []string{"Web"}, "amaga_imports": true},
	}); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	for _, ruta := range []string{"/api/organismes/exporta?id=", "/api/organismes/exporta-complet?id="} {
		code, body := o.get(ruta + organismeInicial)
		if code != 200 || !strings.Contains(body, `"acces_assistents"`) || !strings.Contains(body, `"grok-build"`) {
			t.Fatalf("export %s: %d %s", ruta, code, body)
		}
		code, resp := o.post("/api/organismes/importa", body)
		if code != 200 {
			t.Fatalf("import %s: %d %s", ruta, code, resp)
		}
		var v vistaOrg
		_ = json.Unmarshal([]byte(resp), &v)
		nou := trobaOrganisme(&registreOrganismes{Organismes: v.Organismes}, v.ID)
		if nou == nil || nou.Governanca == nil {
			t.Fatalf("import sense governança: %s", resp)
		}
		p, ok := nou.Governanca.AccesAssistents["grok-build"]
		if !ok || p.NivellMaxim != "core" || !p.AmagaImports || len(p.ProjectesPermesos) != 1 || p.ProjectesPermesos[0] != "Web" {
			t.Fatalf("import perd acces_assistents: %+v", nou.Governanca)
		}
	}
	// Plantilla amb clau desconeguda: refusada.
	dolenta := `{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","missio":"","plantilla_origen":"imported","regles_humanes":[],"governanca":{"acces_assistents":{"chatgpt":{}}}}}`
	if _, err := llegeixPlantilla([]byte(dolenta)); err == nil {
		t.Fatalf("plantilla amb clau desconeguda acceptada")
	}
	bona := strings.Replace(dolenta, `"chatgpt"`, `"other"`, 1)
	if _, err := llegeixPlantilla([]byte(bona)); err != nil {
		t.Fatalf("plantilla vàlida refusada: %v", err)
	}
}

func TestAccesAssistentsNormalitza(t *testing.T) {
	for nom, vol := range map[string]string{"claude-ai": "claude-desktop", "Claude Desktop": "claude-desktop", "grok": "grok-build", "cursor-vscode": "grok-build", "": "other", "zed": "other"} {
		if got := normalitzaAssistentAcces(nom); got != vol {
			t.Errorf("%q → %q, vol %q", nom, got, vol)
		}
	}
	e := politicaEfectiva{politicaAssistent: politicaAssistent{AmagaImports: true, AmagaCorreus: true}, hi: true}
	for _, s := range []string{"1.200 €", "€1,200", "900.50€", "$1,200", "1200 EUR", "500 USD", "900 EUR/USD"} {
		if v, n := e.redacta("Preu: " + s + "."); n != 1 || v != "Preu: "+textImportAmagat+"." {
			t.Errorf("import %q → %q (%d)", s, v, n)
		}
	}
	if v, _ := e.redacta("versió 3 del 2026"); v != "versió 3 del 2026" {
		t.Errorf("número sense moneda redactat: %q", v)
	}
	if v, n := e.redacta("escriu a pere.puig+x@sub.example.org si us plau"); n != 1 || v != "escriu a "+textCorreuAmagat+" si us plau" {
		t.Errorf("correu → %q", v)
	}
	_ = context.Background()
	_ = mcp.Result{}
}

// senseHores treu les marques de temps, que poden variar entre lectures.
func senseHores(m map[string]any) map[string]any {
	var treu func(v any)
	treu = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			delete(x, "actualitzat")
			delete(x, "actualitzat_el")
			for _, y := range x {
				treu(y)
			}
		case []any:
			for _, y := range x {
				treu(y)
			}
		}
	}
	raw, _ := json.Marshal(m)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	treu(out)
	return out
}
