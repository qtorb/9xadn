//go:build !js

package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func plantillaExec(nom string) string {
	return `{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"` + nom + `","missio":"","plantilla_origen":"imported","regles_humanes":[],"execucio":{"versio":1,"dominis_autoritzats":["audit.test"],"comprovacions":[{"id":"portada","tipus":"http_audit","url":"http://audit.test/","inclou":["meta","canonical","jsonld","robots","sitemap","llms","redireccions"],"desa_evidencia":true}],"accions":[{"id":"nota","tipus":"aplica_nota"},{"id":"exp","tipus":"exporta_artefacte","format":"json_evidencia"}]}}}`
}

func TestPlantillaV0043SenseExecucio(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/organismes/exporta?id=" + organismeInicial)
	if code != 200 {
		t.Fatalf("exporta: %d %s", code, body)
	}
	if strings.Contains(body, `"execucio"`) {
		t.Fatalf("una plantilla v0.04.3 no ha de portar execucio: %s", body)
	}
	code, resp := o.post("/api/organismes/importa", body)
	if code != 200 {
		t.Fatalf("importa v0.04.3: %d %s", code, resp)
	}
	if strings.Contains(resp, `"execucio"`) && strings.Contains(resp, `"dominis_autoritzats"`) {
		t.Fatalf("import v0.04.3 ha creat execucio: %s", resp)
	}
}

func TestImportExecucioInactiva(t *testing.T) {
	o := nouEntornOrg(t)
	code, resp := o.post("/api/organismes/importa", plantillaExec("AuditImport"))
	if code != 200 {
		t.Fatalf("importa: %d %s", code, resp)
	}
	v := llegeixVistaOrg(t, resp)
	org := v.org(v.ID)
	if org == nil || org.Execucio == nil || org.Execucio.Versio != 1 {
		t.Fatalf("execucio no desada: %s", resp)
	}
	if o.n.execucioActiva(v.ID) {
		t.Fatal("la importació no pot activar capacitats")
	}
	raw, _ := json.Marshal(v)
	if strings.Contains(string(raw), `"execucio_actives":{"`+v.ID+`":true}`) {
		t.Fatal("vista marca actives després d'importar")
	}
	_, exp := o.get("/api/organismes/exporta?id=" + v.ID)
	if strings.Contains(exp, `"actives"`) {
		t.Fatalf("l'exportació no pot portar actives: %s", exp)
	}
	if !strings.Contains(exp, `"execucio"`) {
		t.Fatalf("l'exportació ha de conservar la declaració: %s", exp)
	}

	code, resp = o.post("/api/organismes/execucio", `{"id":"`+v.ID+`","actives":true}`)
	if code != 200 || !o.n.execucioActiva(v.ID) {
		t.Fatalf("activar: %d %s", code, resp)
	}
	code, resp = o.post("/api/organismes/execucio", `{"id":"`+v.ID+`","actives":false}`)
	if code != 200 || o.n.execucioActiva(v.ID) {
		t.Fatalf("desactivar: %d %s", code, resp)
	}

	dolentes := []string{
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","missio":"","plantilla_origen":"imported","regles_humanes":[],"execucio":{"versio":2,"dominis_autoritzats":["audit.test"],"comprovacions":[]}}}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","missio":"","plantilla_origen":"imported","regles_humanes":[],"execucio":{"versio":1,"dominis_autoritzats":["localhost"],"comprovacions":[]}}}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","missio":"","plantilla_origen":"imported","regles_humanes":[],"execucio":{"versio":1,"dominis_autoritzats":["audit.test"],"comprovacions":[],"extra":1}}}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","missio":"","plantilla_origen":"imported","regles_humanes":[],"execucio":{"versio":1,"dominis_autoritzats":["audit.test"],"comprovacions":[{"id":"a","tipus":"webhook_autoritzat","url":"http://audit.test/","inclou":["meta"],"desa_evidencia":false}]}}}`,
		`{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"X","missio":"","plantilla_origen":"imported","regles_humanes":[],"execucio":{"versio":1,"dominis_autoritzats":["audit.test"],"comprovacions":[],"accions":[{"id":"exp","tipus":"exporta_artefacte","format":"json"}]}}}`,
	}
	for _, d := range dolentes {
		if code, resp := o.post("/api/organismes/importa", d); code != 400 {
			t.Errorf("havia de refusar (%d): %s → %s", code, d, resp)
		}
	}
}

func TestPaquetV0043Compatible(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/organismes/exporta-complet?id=" + organismeInicial)
	if code != 200 {
		t.Fatalf("paquet: %d %s", code, body)
	}
	if strings.Contains(body, `"execucio"`) {
		t.Fatalf("paquet v0.04.3 amb execucio: %s", body)
	}
	code, resp := o.post("/api/organismes/importa", body)
	if code != 200 {
		t.Fatalf("importa paquet: %d %s", code, resp)
	}
}

func TestComprovaExecutaHarness(t *testing.T) {
	html := `<html lang="en"><head><title>Site</title><meta name="description" content="hello user@example.com"></head><body><h1>H</h1></body></html>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, html)
	}))
	t.Cleanup(srv.Close)
	f := &auditFals{ips: map[string][]net.IP{"audit.test": {net.ParseIP("1.1.1.1")}}, desti: strings.TrimPrefix(srv.URL, "http://")}
	f.install(t)

	e := nouEntorn(t)
	e.dos()
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	n, err := obreNode(e.casa("a"), "", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	c := &mcpClient{t: t, p: &portaMCP{n: n, bustia: e.bustia}, n: n}

	id, err := n.importaPlantilla([]byte(plantillaExec("AuditMCP")))
	if err != nil {
		t.Fatal(err)
	}

	if codi := c.codi("9x_comprova_executa", map[string]any{"agent": "grok", "organisme": id, "comprovacio": "portada"}); codi != errCapacitatsInactives {
		t.Fatalf("inactiva: %s", codi)
	}

	if err := n.canviaExecucioActiva(id, true); err != nil {
		t.Fatal(err)
	}

	st := c.ok("9x_estat", map[string]any{"organisme": id})
	ex, _ := st["execucio"].(map[string]any)
	if ex == nil || ex["actives"] != true {
		t.Fatalf("estat sense capacitats: %v", st)
	}
	raw, _ := json.Marshal(ex)
	if strings.Contains(string(raw), "http://") {
		t.Fatalf("estat no ha de filtrar URLs: %s", raw)
	}

	out := c.ok("9x_comprova_executa", map[string]any{"agent": "grok", "organisme": id, "comprovacio": "portada"})
	if out["etiqueta"] != etiquetaEvidencia || out["dades"] != true {
		t.Fatalf("sortida: %v", out)
	}
	if out["evidencia_desada"] != true {
		t.Fatalf("evidencia no desada: %v", out)
	}
	clau, _ := out["evidencia_clau"].(string)
	if !strings.HasPrefix(clau, "evidencia/portada/") {
		t.Fatalf("clau: %s", clau)
	}

	h, err := n.carregaHarness()
	if err != nil {
		t.Fatal(err)
	}
	trobat := false
	for _, d := range h.Decisions {
		if d.Eina == "9x_comprova_executa" && d.Resultat == resPermes {
			trobat = true
			if strings.Contains(d.Detall, "hello") || strings.Contains(strings.ToLower(d.Detall), "<html") {
				t.Fatalf("el ledger no pot portar el cos: %s", d.Detall)
			}
			if !strings.Contains(d.Detall, "domini=audit.test") {
				t.Fatalf("detall: %s", d.Detall)
			}
		}
	}
	if !trobat {
		t.Fatal("manca la decisió al ledger")
	}

	if err := n.canviaEstatOrganisme(id, estatOrgPausat); err != nil {
		t.Fatal(err)
	}
	if codi := c.codi("9x_comprova_executa", map[string]any{"agent": "grok", "organisme": id, "comprovacio": "portada"}); codi != errOrganismeAturat {
		t.Fatalf("pausat: %s", codi)
	}
	if err := n.canviaEstatOrganisme(id, estatOrgActiu); err != nil {
		t.Fatal(err)
	}

	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--decisio", "atura_tot")
	if codi := c.codi("9x_comprova_executa", map[string]any{"agent": "grok", "organisme": id, "comprovacio": "portada"}); codi != errAturat {
		t.Fatalf("atura tot: %s", codi)
	}
	e.ok("repren", "--casa", e.casa("a"), "--bustia", e.bustia)

	// Llista blanca d'eines.
	reg, err := n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	org := trobaOrganisme(reg, id)
	org.Governanca = &governancaOrganisme{EinesPermeses: []string{"9x_estat"}}
	if err := n.desaOrganismes(reg); err != nil {
		t.Fatal(err)
	}
	if codi := c.codi("9x_comprova_executa", map[string]any{"agent": "grok", "organisme": id, "comprovacio": "portada"}); codi != errEinaNoPermesa {
		t.Fatalf("eina no permesa: %s", codi)
	}
	org.Governanca = &governancaOrganisme{AccesAssistents: map[string]politicaAssistent{
		assistentGrok: {AmagaCorreus: true},
	}}
	if err := n.desaOrganismes(reg); err != nil {
		t.Fatal(err)
	}
	c.p.anotaAssistentSessio("Grok Build")
	out = c.ok("9x_comprova_executa", map[string]any{"agent": "grok", "organisme": id, "comprovacio": "portada"})
	blob, _ := json.Marshal(out)
	if strings.Contains(string(blob), "user@example.com") {
		t.Fatalf("no s'ha redactat el correu: %s", blob)
	}

	// Límit 30/hora: omplim el comptador.
	n.execMu.Lock()
	n.asseguraLimitsExec()
	n.execHores[id] = n.execHores[id][:0]
	for i := 0; i < maxExecHora; i++ {
		n.execHores[id] = append(n.execHores[id], n.ara())
	}
	n.execMu.Unlock()
	if codi := c.codi("9x_comprova_executa", map[string]any{"agent": "grok", "organisme": id, "comprovacio": "portada"}); codi != errLimitExecucio {
		t.Fatalf("limit: %s", codi)
	}
}

func TestLimitConcurrentExecucio(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("a"), "", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if err := n.reservaExecucio("org"); err != nil {
		t.Fatal(err)
	}
	if err := n.reservaExecucio("org"); err != nil {
		t.Fatal(err)
	}
	if err := n.reservaExecucio("org"); err == nil {
		t.Fatal("havia de refusar la tercera concurrent")
	}
	n.alliberaExecucio("org")
	if err := n.reservaExecucio("org"); err != nil {
		t.Fatal(err)
	}
}

func TestExecActivesNoEsAlRegistre(t *testing.T) {
	o := nouEntornOrg(t)
	_, resp := o.post("/api/organismes/importa", plantillaExec("AuditLocal"))
	v := llegeixVistaOrg(t, resp)
	if _, err := os.Stat(filepath.Join(o.casa, fitxerExecActives)); err == nil {
		t.Fatal("importar no ha d'escriure activació")
	}
	if code, body := o.post("/api/organismes/execucio", `{"id":"`+v.ID+`","actives":true}`); code != 200 {
		t.Fatalf("activar: %d %s", code, body)
	}
	raw, err := os.ReadFile(filepath.Join(o.casa, fitxerOrganismes))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"actives"`) {
		t.Fatal("organismes.json no pot desar l'activació")
	}
}
