//go:build !js

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type entornOrg struct {
	e    *entorn
	n    *node
	c    client
	casa string
}

func nouEntornOrg(t *testing.T) *entornOrg {
	t.Helper()
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("b"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(nil)
	srv.Start()
	host := strings.TrimPrefix(srv.URL, "http://")
	p := &panell{n: n, bustia: e.bustia, o: opcions{Bateria: -1}, host: host}
	srv.Config.Handler = p.handler()
	t.Cleanup(srv.Close)
	return &entornOrg{e: e, n: n, c: client{t: t, base: srv.URL, host: host}, casa: e.casa("b")}
}

func (o *entornOrg) post(path, body string) (int, string) {
	return o.c.fes("POST", path, "", "http://"+o.c.host, "same-origin", "application/json", body)
}

func (o *entornOrg) get(path string) (int, string) {
	return o.c.fes("GET", path, "", "", "same-origin", "", "")
}

type vistaOrg struct {
	ActiuID    string      `json:"actiu_id"`
	Organismes []organisme `json:"organismes"`
	Plantilles []struct {
		ID string `json:"id"`
	} `json:"plantilles"`
	ID   string `json:"id"`
	Codi string `json:"codi"`
}

func llegeixVistaOrg(t *testing.T, body string) vistaOrg {
	t.Helper()
	var v vistaOrg
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("resposta: %v %s", err, body)
	}
	return v
}

func (v vistaOrg) org(id string) *organisme {
	for i := range v.Organismes {
		if v.Organismes[i].ID == id {
			return &v.Organismes[i]
		}
	}
	return nil
}

func comprova0600(t *testing.T, ruta string) {
	t.Helper()
	fi, err := os.Lstat(ruta)
	if err != nil {
		t.Fatalf("%s: %v", ruta, err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Errorf("%s: permisos %o, esperava 0600", ruta, fi.Mode().Perm())
	}
}

func TestOrganismesSembraICompatibilitat(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"nota-antiga","valor":"hola"}`); code != 200 {
		t.Fatalf("crea nota: %d %s", code, body)
	}
	code, body := o.get("/api/organismes")
	if code != 200 {
		t.Fatalf("GET organismes: %d %s", code, body)
	}
	v := llegeixVistaOrg(t, body)
	if v.ActiuID != organismeInicial || len(v.Organismes) != 1 || v.Organismes[0].Nom != "Multi-LLM Context" || v.Organismes[0].Estat != "actiu" || v.Organismes[0].PlantillaOrigen != organismeInicial {
		t.Fatalf("sembra: %s", body)
	}
	if len(v.Plantilles) != 3 {
		t.Fatalf("plantilles: %s", body)
	}
	if _, err := os.Lstat(filepath.Join(o.casa, fitxerOrganismes)); !os.IsNotExist(err) {
		t.Fatalf("la lectura no ha d'escriure el registre: %v", err)
	}
	_, body = o.get("/api/memoria")
	if !strings.Contains(body, "nota-antiga") {
		t.Fatalf("memòria antiga: %s", body)
	}
	code, body = o.post("/api/organismes", `{"plantilla_id":"project-guardian"}`)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	v = llegeixVistaOrg(t, body)
	if v.ID != "project-guardian" || v.ActiuID != "project-guardian" || len(v.org("project-guardian").ReglesHumanes) != 3 {
		t.Fatalf("crea project-guardian: %s", body)
	}
	comprova0600(t, filepath.Join(o.casa, fitxerOrganismes))
	_, body = o.get("/api/memoria")
	if strings.Contains(body, "nota-antiga") {
		t.Fatalf("l'organisme nou veu la memòria de l'inicial: %s", body)
	}
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"nota-projecte","valor":"preu 100"}`); code != 200 {
		t.Fatalf("nota projecte: %d %s", code, body)
	}
	comprova0600(t, filepath.Join(o.casa, "organisme-project-guardian-memoria.json"))
	if code, body := o.post("/api/organismes/actiu", `{"id":"multi-llm-context"}`); code != 200 {
		t.Fatalf("activa: %d %s", code, body)
	}
	_, body = o.get("/api/memoria")
	if !strings.Contains(body, "nota-antiga") || strings.Contains(body, "nota-projecte") {
		t.Fatalf("memòria inicial: %s", body)
	}
	// Mateixa plantilla un altre cop: identificador diferent.
	_, body = o.post("/api/organismes", `{"plantilla_id":"project-guardian"}`)
	if v := llegeixVistaOrg(t, body); v.ID != "project-guardian-2" {
		t.Fatalf("duplicat: %s", body)
	}
	// En blanc amb nom amb accents i caràcters de ruta.
	_, body = o.post("/api/organismes", `{"nom":"../../Café Àlpha","missio":"Prova"}`)
	v = llegeixVistaOrg(t, body)
	if v.ID != "cafe-alpha" || v.org("cafe-alpha").PlantillaOrigen != "custom" {
		t.Fatalf("nom net: %s", body)
	}
	if code, _ := o.post("/api/organismes", `{"nom":"   "}`); code != 400 {
		t.Errorf("nom buit: %d", code)
	}
	if code, _ := o.post("/api/organismes", `{"plantilla_id":"no-existeix"}`); code != 400 {
		t.Errorf("plantilla desconeguda: %d", code)
	}
	if code, body := o.post("/api/organismes", `{"nom":"Clau","missio":"ghp_abcdefghijklmnopqrstuvwxyz"}`); code != 400 || !strings.Contains(body, errSecret) {
		t.Errorf("secret a la missió: %d %s", code, body)
	}
}

func TestOrganismesEstatsIEsborrat(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/organismes/elimina", `{"id":"multi-llm-context"}`); code != 409 || !strings.Contains(body, "ultim_organisme") {
		t.Fatalf("esborra l'últim: %d %s", code, body)
	}
	o.post("/api/organismes", `{"plantilla_id":"personal-sentinel"}`)
	for _, estat := range []string{"pausat", "hibernat", "actiu"} {
		code, body := o.post("/api/organismes/estat", `{"id":"personal-sentinel","estat":"`+estat+`"}`)
		v := llegeixVistaOrg(t, body)
		if code != 200 || v.org("personal-sentinel").Estat != estat {
			t.Fatalf("estat %s: %d %s", estat, code, body)
		}
	}
	if code, _ := o.post("/api/organismes/estat", `{"id":"personal-sentinel","estat":"mort"}`); code != 400 {
		t.Errorf("estat invàlid: %d", code)
	}
	if code, _ := o.post("/api/organismes/estat", `{"id":"no-hi-es","estat":"pausat"}`); code != 404 {
		t.Errorf("estat inexistent: %d", code)
	}
	code, body := o.c.fes("DELETE", "/api/organismes?id=personal-sentinel", "", "http://"+o.c.host, "same-origin", "", "")
	v := llegeixVistaOrg(t, body)
	if code != 200 || len(v.Organismes) != 1 || v.ActiuID != organismeInicial {
		t.Fatalf("DELETE: %d %s", code, body)
	}
	if _, err := os.Lstat(filepath.Join(o.casa, "organisme-personal-sentinel-memoria.json")); !os.IsNotExist(err) {
		t.Errorf("la memòria de l'organisme esborrat continua: %v", err)
	}
	if code, _ := o.post("/api/organismes/elimina", `{"id":"personal-sentinel"}`); code != 404 {
		t.Errorf("esborra inexistent: %d", code)
	}
}

func TestOrganismesSlugIEnllacos(t *testing.T) {
	for _, id := range []string{"", "../x", "a/b", "A-b", "-abc", "a.b", strings.Repeat("a", 49), "a b", "a\\b", "con:", "~/x"} {
		if slugOrganismeValid(id) {
			t.Errorf("slug acceptat: %q", id)
		}
	}
	for _, id := range []string{"a", "multi-llm-context", "0abc", strings.Repeat("a", 48)} {
		if !slugOrganismeValid(id) {
			t.Errorf("slug refusat: %q", id)
		}
	}
	o := nouEntornOrg(t)
	for _, body := range []string{`{"id":"../x"}`, `{"id":"a/b"}`, `{"id":""}`, `{"id":"..\\\\x"}`} {
		if code, resp := o.post("/api/organismes/actiu", body); code != 400 {
			t.Errorf("actiu %s: %d %s", body, code, resp)
		}
		if code, resp := o.post("/api/organismes/elimina", body); code != 400 {
			t.Errorf("elimina %s: %d %s", body, code, resp)
		}
	}
	for _, id := range []string{"..%2Fx", "..%2F..%2Fetc", "a%2Fb", ""} {
		if code, _ := o.get("/api/organismes/exporta?id=" + id); code != 400 {
			t.Errorf("exporta %q: %d", id, code)
		}
	}
	if code, _ := o.get("/api/organismes/no-existeix/exporta-plantilla"); code != 404 {
		t.Errorf("exporta inexistent: %d", code)
	}
	if runtime.GOOS == "windows" {
		return
	}
	// Registre enllaçat: no es llegeix ni s'hi escriu a sobre.
	fora := filepath.Join(t.TempDir(), "fora.json")
	if err := os.WriteFile(fora, []byte(`{"versio":1,"actiu_id":"multi-llm-context","organismes":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fora, filepath.Join(o.casa, fitxerOrganismes)); err != nil {
		t.Fatal(err)
	}
	if code, _ := o.get("/api/organismes"); code == 200 {
		t.Errorf("registre enllaçat llegit")
	}
	if code, _ := o.post("/api/organismes", `{"nom":"Nou"}`); code == 200 {
		t.Errorf("registre enllaçat sobreescrit")
	}
	if raw, _ := os.ReadFile(fora); !strings.Contains(string(raw), `"organismes":[]`) {
		t.Errorf("el fitxer enllaçat ha canviat: %s", raw)
	}
	if fi, err := os.Lstat(filepath.Join(o.casa, fitxerOrganismes)); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("l'enllaç s'ha substituït: %v", err)
	}
}

func TestOrganismesRegistreMassaGranOMalmes(t *testing.T) {
	o := nouEntornOrg(t)
	ruta := filepath.Join(o.casa, fitxerOrganismes)
	if err := os.WriteFile(ruta, []byte("{no json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _ := o.get("/api/organismes"); code == 200 {
		t.Errorf("registre malmès acceptat")
	}
	gran := `{"versio":1,"actiu_id":"multi-llm-context","organismes":[],"x":"` + strings.Repeat("a", maxOrganismes) + `"}`
	if err := os.WriteFile(ruta, []byte(gran), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _ := o.post("/api/organismes", `{"nom":"Nou"}`); code == 200 {
		t.Errorf("registre massa gran sobreescrit")
	}
	if fi, _ := os.Lstat(ruta); fi.Size() != int64(len(gran)) {
		t.Errorf("el registre massa gran ha canviat")
	}
}

func TestOrganismesPlantillesExportaImporta(t *testing.T) {
	o := nouEntornOrg(t)
	o.post("/api/organismes", `{"plantilla_id":"project-guardian"}`)
	o.post("/api/memoria", `{"accio":"crea","clau":"nota-privada-xyz","valor":"contingut privat abc"}`)
	o.post("/api/organismes/regles", `{"accio":"crea","titol":"Preu","regla":"Mai per sota de 100","excepcio":"Clients antics"}`)
	code, body := o.get("/api/organismes/project-guardian/exporta-plantilla")
	if code != 200 {
		t.Fatalf("exporta: %d %s", code, body)
	}
	var f fitxerPlantilla
	if err := json.Unmarshal([]byte(body), &f); err != nil {
		t.Fatal(err)
	}
	if f.Format != formatPlantilla || f.SchemaVersion != 1 || f.Organism.Nom != "Project / Client Guardian" || len(f.Organism.ReglesHumanes) != 4 {
		t.Fatalf("plantilla: %s", body)
	}
	for _, prohibit := range []string{"nota-privada-xyz", "contingut privat abc", "historial", "comptador", o.casa, `"id"`, "creat_el"} {
		if strings.Contains(body, prohibit) {
			t.Errorf("la plantilla conté %q: %s", prohibit, body)
		}
	}
	code2, body2 := o.get("/api/organismes/exporta?id=project-guardian")
	if code2 != 200 || senseDataExportacio(body2) != senseDataExportacio(body) {
		t.Errorf("exporta per query: %d", code2)
	}
	// Importa: col·lisió d'identificador → project-guardian-2.
	code, resp := o.post("/api/organismes/importa", body)
	v := llegeixVistaOrg(t, resp)
	if code != 200 || v.ID != "project-guardian-2" || v.ActiuID != "project-guardian-2" || len(v.org("project-guardian-2").ReglesHumanes) != 4 {
		t.Fatalf("importa: %d %s", code, resp)
	}
	if v.org("project-guardian-2").Estat != "actiu" {
		t.Errorf("importat no actiu")
	}
	_, resp = o.post("/api/organismes/importa", `{"plantilla":`+body+`}`)
	if v := llegeixVistaOrg(t, resp); v.ID != "project-guardian-3" {
		t.Errorf("importa embolcallat: %s", resp)
	}
	// Esquemes invàlids.
	for _, dolent := range []string{
		`{}`,
		`{"format":"altre","schema_version":1,"organism":{"nom":"X"}}`,
		`{"format":"9xadn-organism-template","schema_version":2,"organism":{"nom":"X"}}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X"},"memoria":[]}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","notes":[]}}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":""}}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","plantilla_origen":"rar"}}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","regles_humanes":[{"regla":""}]}}`,
		`no json`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X"}} {}`,
	} {
		if code, resp := o.post("/api/organismes/importa", dolent); code != 400 {
			t.Errorf("plantilla invàlida acceptada (%d): %s → %s", code, dolent, resp)
		}
	}
	// Secrets.
	for _, secret := range []string{
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","regles_humanes":[{"regla":"token ghp_abcdefghijklmnopqrstuvwxyz"}]}}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"sk-proj-abcdefghijklmnop"}}`,
	} {
		if code, resp := o.post("/api/organismes/importa", secret); code != 400 || !strings.Contains(resp, errSecret) {
			t.Errorf("secret importat (%d): %s", code, resp)
		}
	}
	// Massa gran.
	gran := `{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","missio":"` + strings.Repeat("a", 70<<10) + `"}}`
	if code, resp := o.post("/api/organismes/importa", gran); code != http.StatusRequestEntityTooLarge {
		t.Errorf("plantilla gran: %d %s", code, resp)
	}
	mig := `{"format":"9xadn-organism-template","schema_version":1,"exported_at":"","organism":{"nom":"X","missio":"` + strings.Repeat("a", 65<<10) + `"}}`
	if code, resp := o.post("/api/organismes/importa", mig); code != http.StatusRequestEntityTooLarge {
		t.Errorf("plantilla de 65 KiB: %d %s", code, resp)
	}
}

func TestOrganismesExportaNoFiltraSecrets(t *testing.T) {
	o := nouEntornOrg(t)
	// Una regla amb secret escrita directament al registre (p. ex. manipulada).
	reg := `{"versio":1,"actiu_id":"multi-llm-context","organismes":[{"id":"multi-llm-context","nom":"Multi-LLM Context","missio":"m","estat":"actiu","plantilla_origen":"multi-llm-context","regles_humanes":[{"id":"r1","regla":"ghp_abcdefghijklmnopqrstuvwxyz","actualitzat_el":"2026-12-26T00:00:00Z"}],"creat_el":"2026-12-26T00:00:00Z","actualitzat_el":"2026-12-26T00:00:00Z"}]}`
	if err := os.WriteFile(filepath.Join(o.casa, fitxerOrganismes), []byte(reg), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, body := o.get("/api/organismes/exporta?id=multi-llm-context"); code != 400 || strings.Contains(body, "ghp_") {
		t.Errorf("exporta amb secret: %d %s", code, body)
	}
}

func TestOrganismesAPISeguretat(t *testing.T) {
	o := nouEntornOrg(t)
	c := o.c
	for _, ruta := range []string{"/api/organismes", "/api/organismes/actiu", "/api/organismes/estat", "/api/organismes/regles", "/api/organismes/elimina", "/api/organismes/importa"} {
		if code, _ := c.fes("POST", ruta, "", "", "same-origin", "application/json", `{}`); code != 403 {
			t.Errorf("%s sense Origin: %d", ruta, code)
		}
		if code, _ := c.fes("POST", ruta, "", "http://malicios.example", "cross-site", "application/json", `{}`); code != 403 {
			t.Errorf("%s Origin estrany: %d", ruta, code)
		}
		if code, _ := c.fes("POST", ruta, "", "http://"+c.host, "same-origin", "text/plain", `{}`); code != 415 {
			t.Errorf("%s tipus: %d", ruta, code)
		}
		if code, _ := c.fes("POST", ruta, "malicios.example", "http://"+c.host, "same-origin", "application/json", `{}`); code != 403 {
			t.Errorf("%s Host estrany: %d", ruta, code)
		}
	}
	if code, _ := c.fes("DELETE", "/api/organismes?id=x", "", "", "", "", ""); code != 403 {
		t.Errorf("DELETE sense Origin")
	}
	if code, _ := c.fes("GET", "/api/organismes", "malicios.example", "", "", "", ""); code != 403 {
		t.Errorf("GET Host estrany")
	}
	if code, _ := c.fes("GET", "/api/organismes", "", "", "cross-site", "", ""); code != 403 {
		t.Errorf("GET cross-site")
	}
	if code, _ := o.post("/api/organismes", `{"nom":"X","extra":1}`); code != 400 {
		t.Errorf("camp desconegut: %d", code)
	}
	if code, _ := o.post("/api/organismes", `{"nom":"`+strings.Repeat("a", 5000)+`"}`); code != 400 && code != 413 {
		t.Errorf("cos gran: %d", code)
	}
}

func TestOrganismesReglesHumanesNomesPanell(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.post("/api/organismes/regles", `{"accio":"crea","titol":"Pregunta'm","regla":"Pregunta abans de canviar una regla","excepcio":"Mai"}`)
	v := llegeixVistaOrg(t, body)
	// v0.03.1: l'inicial neix amb les 2 regles humanes de sèrie.
	if code != 200 || len(v.org(organismeInicial).ReglesHumanes) != 3 {
		t.Fatalf("crea regla: %d %s", code, body)
	}
	rid := v.org(organismeInicial).ReglesHumanes[2].ID
	if code, body := o.post("/api/organismes/regles", `{"accio":"edita","id":"`+rid+`","regla":"Pregunta sempre"}`); code != 200 || !strings.Contains(body, "Pregunta sempre") {
		t.Fatalf("edita regla: %d %s", code, body)
	}
	if code, _ := o.post("/api/organismes/regles", `{"accio":"crea","regla":"ghp_abcdefghijklmnopqrstuvwxyz"}`); code != 400 {
		t.Errorf("regla amb secret: %d", code)
	}
	if code, _ := o.post("/api/organismes/regles", `{"accio":"crea","regla":""}`); code != 400 {
		t.Errorf("regla buida: %d", code)
	}
	if code, _ := o.post("/api/organismes/regles", `{"accio":"esborra","id":"no-hi"}]`); code != 400 {
		t.Errorf("json dolent: %d", code)
	}

	m := o.e.porta("b", true)
	r := m.ok("9x_memoria_llegeix", map[string]any{})
	org, _ := r["organisme"].(map[string]any)
	if org["id"] != organismeInicial || org["estat"] != "actiu" {
		t.Fatalf("organisme a la lectura: %v", r)
	}
	regles, _ := r["regles_humanes"].([]any)
	if len(regles) != 3 {
		t.Fatalf("regles_humanes: %v", r)
	}
	if rr, _ := regles[2].(map[string]any); rr["read_only"] != true || rr["regla"] != "Pregunta sempre" {
		t.Fatalf("regla llegida: %v", regles[0])
	}
	// Cap eina MCP no pot canviar les regles humanes.
	for _, args := range []map[string]any{
		{"clau": "regles_humanes", "valor": "canviat", "agent": "claude"},
		{"clau": "x", "valor": "y", "agent": "claude", "regles_humanes": []any{}},
		{"clau": "x", "valor": "y", "agent": "claude", "organisme": organismeInicial},
	} {
		if _, isErr, _ := m.crida("9x_memoria_desa", args); isErr && args["clau"] == "regles_humanes" {
			t.Errorf("desar una nota normal amb clau regles_humanes no hauria de fallar: %v", args)
		}
	}
	_, body = o.get("/api/organismes")
	v = llegeixVistaOrg(t, body)
	if rs := v.org(organismeInicial).ReglesHumanes; len(rs) != 3 || rs[2].Regla != "Pregunta sempre" {
		t.Fatalf("les regles humanes han canviat des de MCP: %s", body)
	}
	if _, isErr, _ := m.crida("9x_memoria_desa", map[string]any{"clau": "x", "valor": "y", "agent": "claude", "regles_humanes": []any{}}); !isErr {
		t.Errorf("argument regles_humanes acceptat")
	}
	if code, body := o.post("/api/organismes/regles", `{"accio":"esborra","id":"`+rid+`"}`); code != 200 || strings.Contains(body, "Pregunta sempre") {
		t.Fatalf("esborra regla: %d %s", code, body)
	}
}

func TestOrganismesMCPPausatIHibernat(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "a", "valor": "b", "agent": "claude"})
	for _, estat := range []string{"pausat", "hibernat"} {
		if code, body := o.post("/api/organismes/estat", `{"id":"multi-llm-context","estat":"`+estat+`"}`); code != 200 {
			t.Fatalf("estat: %d %s", code, body)
		}
		for _, eina := range []struct {
			nom  string
			args map[string]any
		}{
			{"9x_memoria_desa", map[string]any{"clau": "nova", "valor": "v", "agent": "claude"}},
			{"9x_intent_reclama", map[string]any{"recurs": "f.txt", "agent": "claude", "proposit": "editar"}},
			{"9x_accio_proposa", map[string]any{"agent": "claude", "accio": "escriure", "resum": "canvi"}},
		} {
			res, isErr, raw := m.crida(eina.nom, eina.args)
			if !isErr || res["error"] != errOrganismeAturat || !strings.Contains(raw, estat) {
				t.Errorf("%s amb organisme %s: %s", eina.nom, estat, raw)
			}
		}
		r := m.ok("9x_memoria_llegeix", map[string]any{})
		if org, _ := r["organisme"].(map[string]any); org["estat"] != estat {
			t.Errorf("lectura amb %s: %v", estat, r)
		}
	}
	o.post("/api/organismes/estat", `{"id":"multi-llm-context","estat":"actiu"}`)
	m.ok("9x_memoria_desa", map[string]any{"clau": "nova", "valor": "v", "agent": "claude"})

	// Lectura d'un altre organisme.
	o.post("/api/organismes", `{"plantilla_id":"personal-sentinel"}`)
	r := m.ok("9x_memoria_llegeix", map[string]any{"organisme": organismeInicial})
	if org, _ := r["organisme"].(map[string]any); org["id"] != organismeInicial {
		t.Errorf("lectura demanada: %v", r)
	}
	if ents, _ := r["entrades"].([]any); len(ents) != 2 {
		t.Errorf("memòria de l'inicial des d'un altre actiu: %v", r)
	}
	r = m.ok("9x_memoria_llegeix", map[string]any{})
	if ents, _ := r["entrades"].([]any); len(ents) != 0 {
		t.Errorf("l'organisme nou té memòria aliena: %v", r)
	}
	if regles, _ := r["regles_humanes"].([]any); len(regles) != 3 {
		t.Errorf("regles de la plantilla: %v", r)
	}
	if codi := m.codi("9x_memoria_llegeix", map[string]any{"organisme": "../x"}); codi != errOrganismeNoTrobat {
		t.Errorf("organisme amb ruta: %s", codi)
	}
}

func senseDataExportacio(s string) string {
	var m map[string]any
	_ = json.Unmarshal([]byte(s), &m)
	delete(m, "exported_at")
	raw, _ := json.Marshal(m)
	return string(raw)
}
