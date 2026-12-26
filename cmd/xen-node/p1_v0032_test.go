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

func creaOrg(t *testing.T, o *entornOrg, plantilla string) string {
	t.Helper()
	code, body := o.post("/api/organismes", `{"plantilla_id":"`+plantilla+`"}`)
	if code != 200 {
		t.Fatalf("crea %s: %d %s", plantilla, code, body)
	}
	return llegeixVistaOrg(t, body).ID
}

func entrades(r map[string]any) []map[string]any {
	out := []map[string]any{}
	xs, _ := r["entrades"].([]any)
	for _, x := range xs {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func claus(r map[string]any) string {
	ks := []string{}
	for _, e := range entrades(r) {
		ks = append(ks, e["clau"].(string))
	}
	return strings.Join(ks, ",")
}

// P1-1: encaminament MCP per organisme, leases aïllats i estat de l'organisme indicat.
func TestP1EncaminamentPerOrganisme(t *testing.T) {
	o := nouEntornOrg(t)
	pg := creaOrg(t, o, "project-guardian")
	m := o.e.porta("b", true)

	// Desa a l'inicial indicant-lo, mentre l'actiu és project-guardian.
	m.ok("9x_memoria_desa", map[string]any{"clau": "inicial/nota", "valor": "de l'inicial", "agent": "claude", "organisme": organismeInicial})
	m.ok("9x_memoria_desa", map[string]any{"clau": "pg/nota", "valor": "del guardian", "agent": "claude"})
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"organisme": organismeInicial})); k != "inicial/nota" {
		t.Fatalf("memòria inicial: %s", k)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{})); k != "pg/nota" {
		t.Fatalf("memòria activa: %s", k)
	}
	for _, eina := range []string{"9x_memoria_desa", "9x_intent_reclama", "9x_intent_allibera", "9x_accio_proposa", "9x_estat"} {
		args := map[string]any{"organisme": "no-existeix"}
		switch eina {
		case "9x_memoria_desa":
			args["clau"], args["valor"], args["agent"] = "a", "b", "claude"
		case "9x_intent_reclama":
			args["recurs"], args["agent"], args["proposit"] = "r", "claude", "p"
		case "9x_intent_allibera":
			args["recurs"], args["agent"] = "r", "claude"
		case "9x_accio_proposa":
			args["agent"], args["accio"], args["resum"] = "claude", "x", "y"
		}
		if c := m.codi(eina, args); c != errOrganismeNoTrobat {
			t.Errorf("%s organisme desconegut: %s", eina, c)
		}
		args["organisme"] = "../fora"
		if c := m.codi(eina, args); c != errOrganismeNoTrobat {
			t.Errorf("%s organisme amb ruta: %s", eina, c)
		}
	}

	// Leases aïllats: el mateix recurs en dos organismes no xoca.
	r1 := m.ok("9x_intent_reclama", map[string]any{"recurs": "docs/pla.md", "agent": "claude", "proposit": "editar", "organisme": pg})
	r2 := m.ok("9x_intent_reclama", map[string]any{"recurs": "docs/pla.md", "agent": "grok", "proposit": "editar", "organisme": organismeInicial})
	if r1["concedit"] != true || r2["concedit"] != true {
		t.Fatalf("leases per organisme: %v %v", r1, r2)
	}
	if org, _ := r2["organisme"].(map[string]any); org["id"] != organismeInicial {
		t.Fatalf("resposta amb l'organisme indicat: %v", r2)
	}
	r3 := m.ok("9x_intent_reclama", map[string]any{"recurs": "docs/pla.md", "agent": "altre", "proposit": "editar", "organisme": pg})
	if r3["conflicte"] != true {
		t.Fatalf("conflicte dins del mateix organisme: %v", r3)
	}
	st := m.ok("9x_estat", map[string]any{"organisme": organismeInicial})
	ls, _ := st["leases_actius"].([]any)
	if len(ls) != 1 || ls[0].(map[string]any)["agent"] != "grok" {
		t.Fatalf("estat leases inicial: %v", st)
	}
	if _, err := os.Lstat(filepath.Join(o.casa, "organisme-"+pg+"-leases.json")); err != nil {
		t.Fatalf("fitxer de leases propi: %v", err)
	}
	if r := m.ok("9x_intent_allibera", map[string]any{"recurs": "docs/pla.md", "agent": "grok", "organisme": organismeInicial}); r["alliberat"] != true {
		t.Fatalf("allibera inicial: %v", r)
	}
	if r := m.ok("9x_intent_allibera", map[string]any{"recurs": "docs/pla.md", "agent": "claude", "organisme": pg}); r["alliberat"] != true {
		t.Fatalf("allibera pg: %v", r)
	}

	// Estat de l'organisme indicat: pausar l'inicial bloqueja escriure-hi,
	// però no a l'actiu.
	if code, body := o.post("/api/organismes/estat", `{"id":"`+organismeInicial+`","estat":"pausat"}`); code != 200 {
		t.Fatalf("pausa: %d %s", code, body)
	}
	if c := m.codi("9x_memoria_desa", map[string]any{"clau": "x", "valor": "y", "agent": "claude", "organisme": organismeInicial}); c != errOrganismeAturat {
		t.Fatalf("desa a pausat: %s", c)
	}
	if c := m.codi("9x_intent_reclama", map[string]any{"recurs": "r", "agent": "claude", "proposit": "p", "organisme": organismeInicial}); c != errOrganismeAturat {
		t.Fatalf("reclama a pausat: %s", c)
	}
	if c := m.codi("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "enviar", "resum": "resum", "organisme": organismeInicial}); c != errOrganismeAturat {
		t.Fatalf("proposa a pausat: %s", c)
	}
	m.ok("9x_memoria_desa", map[string]any{"clau": "pg/nota2", "valor": "ok", "agent": "claude"})
}

// P1-1b: propostes i descartes per organisme, evidències i descartes a la lectura.
func TestP1PropostesDescartesIEvidencies(t *testing.T) {
	o := nouEntornOrg(t)
	pg := creaOrg(t, o, "project-guardian")
	m := o.e.porta("b", true)
	ghp := "ghp_" + "abcdefghijklmnopqrstuvwxyz0123"
	if c := m.codi("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "enviar", "resum": "r", "evidencies": []string{"token " + ghp}}); c != errSecret {
		t.Fatalf("evidència amb secret: %s", c)
	}
	pr := m.ok("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "enviar proposta", "resum": "proposta al client", "organisme": pg,
		"evidencies": []string{"He comprovat el preu desat: 1.200 EUR", "Checked the scope"}})
	sol := pr["solicitud"].(string)
	f, err := m.p.carregaPropostes()
	if err != nil {
		t.Fatal(err)
	}
	if f.Propostes[sol].OrganismeID != pg || len(f.Propostes[sol].Evidencies) != 2 {
		t.Fatalf("proposta desada: %+v", f.Propostes[sol])
	}
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"organisme_id":"`+pg+`"`) || !strings.Contains(body, "He comprovat el preu desat") {
		t.Fatalf("el panell no veu organisme i evidències: %d %s", code, body)
	}
	if err := m.n.registraDescart(sol, "claude proposa enviar proposta", "claude", "Revisa el preu abans"); err != nil {
		t.Fatal(err)
	}
	// Un descart de l'inicial.
	pr2 := m.ok("9x_accio_proposa", map[string]any{"agent": "grok", "accio": "esborrar", "resum": "esborrar notes", "organisme": organismeInicial})
	if err := m.n.registraDescart(pr2["solicitud"].(string), "grok proposa esborrar", "grok", ""); err != nil {
		t.Fatal(err)
	}
	r := m.ok("9x_memoria_llegeix", map[string]any{"organisme": pg})
	ds, _ := r["descartes"].([]any)
	if len(ds) != 1 || ds[0].(map[string]any)["reconsidera_si"] != "Revisa el preu abans" {
		t.Fatalf("descartes del guardian: %v", r["descartes"])
	}
	r = m.ok("9x_memoria_llegeix", map[string]any{"organisme": organismeInicial})
	ds, _ = r["descartes"].([]any)
	if len(ds) != 1 || ds[0].(map[string]any)["assistent"] != "grok" {
		t.Fatalf("descartes de l'inicial: %v", r["descartes"])
	}
}

// P1-2: editar nom, missió i trets declaratius.
func TestP1EditaOrganisme(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.post("/api/organismes/edita", `{"id":"`+organismeInicial+`","nom":"El meu context","missio":"Context compartit","estil":"Clar i breu","temes":["preus","terminis","preus"],"trets":["prudent"]}`)
	if code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	v := llegeixVistaOrg(t, body)
	x := v.org(organismeInicial)
	if x == nil || x.Nom != "El meu context" || x.Missio != "Context compartit" || x.Estil != "Clar i breu" || len(x.Temes) != 2 || len(x.Trets) != 1 {
		t.Fatalf("organisme editat: %+v", x)
	}
	if x.ID != organismeInicial {
		t.Fatalf("l'id no canvia")
	}
	m := o.e.porta("b", true)
	r := m.ok("9x_memoria_llegeix", map[string]any{})
	org := r["organisme"].(map[string]any)
	if org["estil"] != "Clar i breu" || org["nom"] != "El meu context" {
		t.Fatalf("MCP veu els trets: %v", org)
	}
	ghp := "ghp_" + "abcdefghijklmnopqrstuvwxyz0123"
	for _, cos := range []string{
		`{"id":"` + organismeInicial + `"}`,
		`{"id":"../x","nom":"a"}`,
		`{"id":"` + organismeInicial + `","nom":""}`,
		`{"id":"` + organismeInicial + `","nom":"` + strings.Repeat("a", 81) + `"}`,
	} {
		if code, body := o.post("/api/organismes/edita", cos); code != 400 {
			t.Errorf("edició no vàlida acceptada: %s -> %d %s", cos, code, body)
		}
	}
	if code, _ := o.post("/api/organismes/edita", `{"id":"`+organismeInicial+`","trets":["`+ghp+`"]}`); code != 400 {
		t.Errorf("tret amb secret acceptat: %d", code)
	}
	if code, _ := o.post("/api/organismes/edita", `{"id":"no-existeix","nom":"a"}`); code != 404 {
		t.Errorf("organisme inexistent: %d", code)
	}
	// Proteccions del panell: sense Origin es rebutja.
	if code, _ := o.c.fes("POST", "/api/organismes/edita", "", "", "same-origin", "application/json", `{"id":"`+organismeInicial+`","nom":"a"}`); code != 403 {
		t.Errorf("edita sense Origin: %d", code)
	}
}

// P1-3: memòria bi-temporal.
func TestP1MemoriaBiTemporal(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	ara := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	m.n.ara = func() time.Time { return ara }
	m.ok("9x_memoria_desa", map[string]any{"clau": "preu", "valor": "100", "agent": "claude", "valid_from": "2026-01-01", "valid_until": "2026-06-01"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "preu-nou", "valor": "120", "agent": "claude", "valid_from": "2026-06-01T00:00:00Z"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "antic", "valor": "x", "agent": "claude", "superseded_by": "preu-nou"})
	// Sense camps: es conserven en actualitzar.
	m.ok("9x_memoria_desa", map[string]any{"clau": "preu", "valor": "100 EUR", "agent": "claude"})

	r := m.ok("9x_memoria_llegeix", map[string]any{})
	per := map[string]map[string]any{}
	for _, e := range entrades(r) {
		per[e["clau"].(string)] = e
	}
	if len(per) != 3 || per["preu"]["caducada"] != true || per["preu"]["valor"] != "100 EUR" || per["preu"]["valid_until"] != "2026-06-01" {
		t.Fatalf("caducada marcada i conservada: %v", r)
	}
	if per["antic"]["substituida"] != true || per["preu-nou"]["caducada"] == true {
		t.Fatalf("substituida: %v", r)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"as_of": "2026-03-15"})); k != "antic,preu" {
		t.Fatalf("as_of març: %s", k)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"as_of": "2026-07-01"})); k != "antic,preu-nou" {
		t.Fatalf("as_of juliol: %s", k)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"as_of": "2025-12-31"})); k != "antic" {
		t.Fatalf("as_of abans: %s", k)
	}
	for _, args := range []map[string]any{
		{"clau": "z", "valor": "1", "agent": "claude", "valid_from": "ahir"},
		{"clau": "z", "valor": "1", "agent": "claude", "valid_until": "2026-13-01"},
		{"clau": "z", "valor": "1", "agent": "claude", "valid_from": "2026-06-01", "valid_until": "2026-01-01"},
		{"prefix": "", "as_of": "demà"},
	} {
		eina := "9x_memoria_desa"
		if _, ok := args["as_of"]; ok {
			eina = "9x_memoria_llegeix"
		}
		if c := m.codi(eina, args); c != errArguments {
			t.Errorf("%s %v: %s", eina, args, c)
		}
	}
	// Panell.
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"panell","valor":"v","valid_until":"2026-02-01"}`); code != 200 || !strings.Contains(body, `"valid_until":"2026-02-01"`) {
		t.Fatalf("panell crea amb valid_until: %d %s", code, body)
	}
	if code, _ := o.post("/api/memoria", `{"accio":"edita","clau":"panell","valid_from":"no"}`); code != 400 {
		t.Fatalf("panell data no vàlida: %d", code)
	}
	if code, body := o.post("/api/memoria", `{"accio":"edita","clau":"panell","superseded_by":"preu-nou"}`); code != 200 || !strings.Contains(body, `"superseded_by":"preu-nou"`) {
		t.Fatalf("panell superseded_by: %d %s", code, body)
	}
}

// P1-4a: paquet .9x complet (v2) i plantilla neta intacta.
func TestP1PaquetComplet(t *testing.T) {
	o := nouEntornOrg(t)
	pg := creaOrg(t, o, "project-guardian")
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "client/preu", "valor": "1.200 EUR", "agent": "claude", "projecte": "Client A", "valid_from": "2026-01-01"})
	if code, body := o.post("/api/memoria", `{"accio":"edita","clau":"client/preu","nomes_lectura":true}`); code != 200 {
		t.Fatalf("nomes lectura: %d %s", code, body)
	}
	if code, body := o.post("/api/organismes/edita", `{"id":"`+pg+`","trets":["rigorós"]}`); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	if code, body := o.post("/api/organismes/estat", `{"id":"`+pg+`","estat":"hibernat"}`); code != 200 {
		t.Fatalf("hiberna: %d %s", code, body)
	}
	code, body := o.get("/api/organismes/exporta-complet?id=" + pg)
	if code != 200 {
		t.Fatalf("exporta complet: %d %s", code, body)
	}
	var fp fitxerPaquet
	if err := json.Unmarshal([]byte(body), &fp); err != nil {
		t.Fatal(err)
	}
	if fp.Format != formatPaquet || fp.SchemaVersion != 2 || fp.Organism.Estat != estatOrgHibernat || len(fp.Organism.Memoria) != 1 || fp.Organism.Memoria[0].Projecte != "Client A" || !fp.Organism.Memoria[0].NomesLectura || fp.Organism.Memoria[0].ValidFrom != "2026-01-01" || len(fp.Organism.Trets) != 1 || len(fp.Organism.ReglesHumanes) != 3 {
		t.Fatalf("paquet: %s", body)
	}
	// La plantilla neta continua igual i sense memòria.
	code, tpl := o.get("/api/organismes/exporta?id=" + pg)
	if code != 200 || !strings.Contains(tpl, `"format": "9xadn-organism-template"`) || strings.Contains(tpl, "1.200") {
		t.Fatalf("plantilla: %d %s", code, tpl)
	}
	code, body = o.post("/api/organismes/importa", body)
	if code != 200 {
		t.Fatalf("importa paquet: %d %s", code, body)
	}
	v := llegeixVistaOrg(t, body)
	nou := v.org(v.ID)
	if nou == nil || nou.ID == pg || nou.Estat != estatOrgHibernat || len(nou.Trets) != 1 || len(nou.ReglesHumanes) != 3 {
		t.Fatalf("organisme importat: %+v", nou)
	}
	raw, err := os.ReadFile(filepath.Join(o.casa, fitxerMemoriaDe(nou.ID, "memoria")))
	if err != nil {
		t.Fatal(err)
	}
	var mf fitxerMemoriaJSON
	if err := json.Unmarshal(raw, &mf); err != nil {
		t.Fatal(err)
	}
	x := mf.Entrades["client/preu"]
	if x.Valor != "1.200 EUR" || !x.NomesLectura || x.Projecte != "Client A" || x.ValidFrom != "2026-01-01" {
		t.Fatalf("memòria importada: %+v", x)
	}
	if fi, err := os.Lstat(filepath.Join(o.casa, fitxerMemoriaDe(nou.ID, "memoria"))); err == nil && fi.Mode().Perm() != 0o600 && filepath.Separator == '/' {
		t.Fatalf("permisos: %v", fi.Mode())
	}
	// Paquets invàlids.
	dolent := strings.Replace(body, "", "", 1)
	_ = dolent
	for _, cos := range []string{
		`{"format":"9xadn-organism","schema_version":3,"organism":{"nom":"x"}}`,
		`{"format":"9xadn-organism","schema_version":2,"organism":{"nom":"x","estat":"volant"}}`,
		`{"format":"9xadn-organism","schema_version":2,"organism":{"nom":"x","memoria":[{"clau":"a","valor":"b","actualitzat":"2026-01-01T00:00:00Z","valid_from":"ahir"}]}}`,
		`{"format":"9xadn-organism","schema_version":2,"extra":1,"organism":{"nom":"x"}}`,
	} {
		if code, b := o.post("/api/organismes/importa", cos); code != 400 {
			t.Errorf("paquet invàlid acceptat: %s -> %d %s", cos, code, b)
		}
	}
	secret := `{"format":"9xadn-organism","schema_version":2,"organism":{"nom":"x","memoria":[{"clau":"a","valor":"ghp_abcdefghijklmnopqrstuvwxyz0123","actualitzat":"2026-01-01T00:00:00Z"}]}}`
	if code, _ := o.post("/api/organismes/importa", secret); code != 400 {
		t.Errorf("paquet amb secret acceptat: %d", code)
	}
}

type nodeSync struct {
	e *entorn
	c *mcpClient
}

func dosNodes(t *testing.T) (*entorn, *mcpClient, *mcpClient) {
	e := nouEntorn(t)
	e.dos()
	ca := e.porta("a", true)
	cb := e.porta("b", true)
	ara := time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)
	ca.n.ara = func() time.Time { return ara }
	cb.n.ara = func() time.Time { return ara }
	for _, c := range []*mcpClient{ca, cb} {
		if _, err := c.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
			t.Fatal(err)
		}
	}
	return e, ca, cb
}

func pols(t *testing.T, e *entorn, cs ...*mcpClient) {
	t.Helper()
	for _, c := range cs {
		if _, err := c.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
			t.Fatal(err)
		}
	}
}

func memoriaDe(t *testing.T, n *node, id string) map[string]entradaMemoria {
	t.Helper()
	p := &portaMCP{n: n, ambit: id}
	m, err := p.carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	return m.Entrades
}

func orgDe(t *testing.T, n *node, id string) *organisme {
	t.Helper()
	reg, err := n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	o := trobaOrganisme(reg, id)
	if o == nil {
		return nil
	}
	c := *o
	return &c
}

// P1-4b: sincronització E2E multi-organisme amb NomesLectura, Projecte,
// camps bi-temporals, regles humanes, làpides i respecte de la pausa.
func TestP1SyncMultiOrganisme(t *testing.T) {
	e, ca, cb := dosNodes(t)
	pg, err := ca.n.creaOrganisme("", "", "project-guardian")
	if err != nil {
		t.Fatal(err)
	}
	ca.ok("9x_memoria_desa", map[string]any{"clau": "client/preu", "valor": "1.200 EUR", "agent": "claude", "projecte": "Client A", "organisme": pg, "valid_until": "2027-01-01"})
	ca.ok("9x_memoria_desa", map[string]any{"clau": "inicial/regla", "valor": "fixa", "agent": "claude", "organisme": organismeInicial, "valid_from": "2026-01-01"})
	if err := ca.n.canviaMemoriaPanell(peticioMemoria{Accio: "edita", Clau: "inicial/regla", NomesLectura: ptrBool(true)}); err != nil {
		// el panell actua sobre l'actiu (pg); marca la inicial directament
		p := &portaMCP{n: ca.n, ambit: organismeInicial}
		mm, _ := p.carregaMemoria()
		x := mm.Entrades["inicial/regla"]
		x.NomesLectura = true
		mm.Entrades["inicial/regla"] = x
		if err := desaJSON(ca.n.casa, fitxerMemoria, mm); err != nil {
			t.Fatal(err)
		}
	}
	pols(t, e, ca, cb, ca, cb)

	if o := orgDe(t, cb.n, pg); o == nil || len(o.ReglesHumanes) != 3 || o.Nom != "Project / Client Guardian" {
		t.Fatalf("B no ha rebut l'organisme: %+v", o)
	}
	mb := memoriaDe(t, cb.n, pg)
	if x := mb["client/preu"]; x.Valor != "1.200 EUR" || x.Projecte != "Client A" || x.ValidUntil != "2027-01-01" {
		t.Fatalf("B memòria del guardian: %+v", mb)
	}
	mi := memoriaDe(t, cb.n, organismeInicial)
	if x := mi["inicial/regla"]; x.Valor != "fixa" || !x.NomesLectura || x.ValidFrom != "2026-01-01" {
		t.Fatalf("B memòria inicial amb extres: %+v", mi)
	}

	// Regles humanes i nom editats a B arriben a A.
	if err := cb.n.editaOrganisme(canvisOrganisme{ID: pg, Nom: ptrStr("Guardià ACME")}); err != nil {
		t.Fatal(err)
	}
	if err := cb.n.canviaReglaHumana(pg, "crea", "", "Nova", "Avisa'm abans d'enviar res.", ""); err != nil {
		t.Fatal(err)
	}
	pols(t, e, cb, ca, cb, ca)
	if o := orgDe(t, ca.n, pg); o == nil || o.Nom != "Guardià ACME" || len(o.ReglesHumanes) != 4 {
		t.Fatalf("A no ha rebut metadades de B: %+v", o)
	}

	// Pausa a A: la sincronització no sobreescriu l'organisme pausat.
	if err := ca.n.canviaEstatOrganisme(pg, estatOrgPausat); err != nil {
		t.Fatal(err)
	}
	if err := cb.n.editaOrganisme(canvisOrganisme{ID: pg, Nom: ptrStr("Un altre nom")}); err != nil {
		t.Fatal(err)
	}
	cb.ok("9x_memoria_desa", map[string]any{"clau": "client/nou", "valor": "remot", "agent": "grok", "organisme": pg})
	pols(t, e, cb, ca, cb, ca)
	if o := orgDe(t, ca.n, pg); o == nil || o.Nom != "Guardià ACME" || o.Estat != estatOrgPausat {
		t.Fatalf("organisme pausat sobreescrit: %+v", o)
	}
	if _, ok := memoriaDe(t, ca.n, pg)["client/nou"]; ok {
		t.Fatalf("memòria d'un organisme pausat sobreescrita")
	}
	if err := ca.n.canviaEstatOrganisme(pg, estatOrgActiu); err != nil {
		t.Fatal(err)
	}
	pols(t, e, ca, cb, ca, cb, ca)
	if _, ok := memoriaDe(t, ca.n, pg)["client/nou"]; !ok {
		t.Fatalf("després de reprendre, la memòria remota no arriba: %+v", memoriaDe(t, ca.n, pg))
	}

	// Esborrat a B: làpida; A l'esborra i no reapareix.
	if err := cb.n.eliminaOrganisme(pg); err != nil {
		t.Fatal(err)
	}
	pols(t, e, cb, ca, cb, ca, cb)
	if o := orgDe(t, ca.n, pg); o != nil {
		t.Fatalf("A no ha aplicat la làpida: %+v", o)
	}
	if o := orgDe(t, cb.n, pg); o != nil {
		t.Fatalf("l'organisme esborrat ha reaparegut a B: %+v", o)
	}
	lap, err := ca.n.carregaLapides()
	if err != nil || lap.Lapides[pg].EsborratEl == "" {
		t.Fatalf("làpida a A: %+v %v", lap, err)
	}
}

func ptrBool(b bool) *bool    { return &b }
func ptrStr(s string) *string { return &s }

var _ = perimetre.MaxMemoriaMCP
