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

	"github.com/qtorb/9xadn/adapter/mcp"
	"github.com/qtorb/9xadn/perimetre"
)

func TestLecturaMemoriaDetallOrganismeIFiltre(t *testing.T) {
	ok, id, completa, _ := (&portaMCP{}).lecturaMemoriaDetall("9x_estat", nil, mcp.Result{Valor: map[string]any{"total": 1}})
	if ok || id != "" || completa {
		t.Fatalf("estat no és lectura: %v %s %v", ok, id, completa)
	}
	r := mcp.Result{Valor: map[string]any{
		"total":     1,
		"organisme": map[string]any{"id": "personal", "nom": "Secret"},
	}}
	ok, id, completa, _ = (&portaMCP{}).lecturaMemoriaDetall("9x_memoria_llegeix", nil, r)
	if !ok || id != "personal" || !completa {
		t.Fatalf("lectura neta: %v %s %v", ok, id, completa)
	}
	r.Valor.(map[string]any)["acces_aplicat"] = map[string]any{"notes_omeses": 1, "camps_redactats": 0}
	ok, id, completa, _ = (&portaMCP{}).lecturaMemoriaDetall("9x_memoria_llegeix", nil, r)
	if !ok || id != "personal" || completa {
		t.Fatalf("lectura filtrada havia de ser incompleta: %v %s %v", ok, id, completa)
	}
}

func TestLecturaOrganismeRegistreAnticIAltreOrganisme(t *testing.T) {
	o := nouEntornOrg(t)
	c := o.e.porta("b", true)
	claude := &portaObservada{p: c.p}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"claude-ai"}`))

	if r := claude.Call(context.Background(), "9x_memoria_llegeix", nil); r.Error {
		t.Fatalf("lectura inicial: %+v", r)
	}
	vista := o.n.vistaAvisLectura()
	if vista.OrganismeID == "" {
		t.Fatal("sense organisme actiu")
	}
	lec := vista.Clients["claude"]
	if !lec.Conegut || lec.Quan == "" || !lec.Completa {
		t.Fatalf("la lectura de l'organisme actiu no s'ha desat: %+v", vista)
	}
	actiu := vista.OrganismeID
	if code, body := o.post("/api/organismes/edita", `{"id":"`+actiu+`","nom":"Organisme inicial"}`); code != 200 {
		t.Fatalf("persistir inicial: %d %s", code, body)
	}

	raw, err := os.ReadFile(filepath.Join(o.casa, fitxerActivitatMCP))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "Secret") || strings.Contains(string(raw), "Projecte") {
		t.Fatalf("el registre no pot desar noms ni contingut: %s", raw)
	}

	code, body := o.post("/api/organismes", `{"plantilla_id":"personal","idioma":"ca"}`)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	var creat struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(body), &creat); err != nil || creat.ID == "" {
		t.Fatalf("id: %s", body)
	}
	if code, body := o.post("/api/organismes/actiu", `{"id":"`+creat.ID+`"}`); code != 200 {
		t.Fatalf("actiu: %d %s", code, body)
	}
	if r := claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(`{"organisme":"`+creat.ID+`"}`)); r.Error {
		t.Fatalf("lectura altre: %+v", r)
	}
	if code, body := o.post("/api/organismes/actiu", `{"id":"`+actiu+`"}`); code != 200 {
		t.Fatalf("torna actiu: %d %s", code, body)
	}
	vista = o.n.vistaAvisLectura()
	if !vista.Clients["claude"].Conegut {
		t.Fatalf("l'organisme original ha de conservar la seva lectura: %+v", vista)
	}

	// Un registre antic, sense lectures_organisme, no acredita aquest organisme.
	vell := fitxerActivitatJSON{Versio: versioMCP, Clients: map[string]registreActivitat{
		"claude": {Client: "claude", Metode: "tools/call", Eina: "9x_memoria_llegeix", Quan: "2026-12-28T12:00:00Z", UltimaLecturaMemoria: "2026-12-28T12:00:00Z"},
	}}
	if err := desaJSON(o.casa, fitxerActivitatMCP, vell); err != nil {
		t.Fatal(err)
	}
	vista = o.n.vistaAvisLectura()
	if vista.Clients["claude"].Conegut || vista.Clients["claude"].Quan != "" {
		t.Fatalf("un registre antic no pot comptar com a lectura d'aquest organisme: %+v", vista)
	}
}

func TestLecturaOrganismeFiltradaNoEsCompleta(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "preu", "valor": "Pressupost 1.200 €", "agent": "huma", "projecte": "Web"})
	if code, body := desaAcces(t, o, organismeInicial, map[string]any{
		"claude-desktop": map[string]any{"amaga_imports": true},
	}); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	claude := &portaObservada{p: m.p}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"claude-ai"}`))
	if r := claude.Call(context.Background(), "9x_memoria_llegeix", nil); r.Error {
		t.Fatalf("lectura: %+v", r)
	}
	vista := o.n.vistaAvisLectura()
	lec := vista.Clients["claude"]
	if !lec.Conegut || lec.Completa {
		t.Fatalf("una lectura filtrada no pot ser completa: %+v", lec)
	}
	if lecturaVigentOrganisme(lec, vista.UltimaModificacio) {
		t.Fatal("una lectura filtrada no pot deixar l'avís en verd")
	}
}

func TestLecturaOrganismeReglesComptenIEdicioPosterior(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/organismes/edita", `{"id":"multi-llm-context","nom":"Organisme inicial"}`); code != 200 {
		t.Fatalf("persistir: %d %s", code, body)
	}
	c := o.e.porta("b", true)
	claude := &portaObservada{p: c.p}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"claude-ai"}`))
	if r := claude.Call(context.Background(), "9x_memoria_llegeix", nil); r.Error {
		t.Fatalf("lectura de regles: %+v", r)
	}
	vista := o.n.vistaAvisLectura()
	if !lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("llegir només regles ha de comptar: %+v", vista)
	}
	time.Sleep(5 * time.Millisecond)
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Nota nova","valor":"Un fet desat."}`); code != 200 {
		t.Fatalf("nota: %d %s", code, body)
	}
	vista = o.n.vistaAvisLectura()
	if lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("una edició posterior ha de invalidar la lectura: %+v", vista)
	}
}

func TestAvisLecturaAPISenseContingut(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/avis-lectura")
	if code != 200 {
		t.Fatalf("api: %d %s", code, body)
	}
	if strings.Contains(body, "valor") || strings.Contains(body, "regla") {
		t.Fatalf("l'API no pot tornar contingut: %s", body)
	}
	var v avisLecturaVista
	if err := json.Unmarshal([]byte(body), &v); err != nil || v.OrganismeID == "" {
		t.Fatalf("vista: %s", body)
	}
}

func llegeixClaude(t *testing.T, o *entornOrg, args string) {
	t.Helper()
	c := o.e.porta("b", true)
	claude := &portaObservada{p: c.p}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"claude-ai"}`))
	var raw json.RawMessage
	if args != "" {
		raw = json.RawMessage(args)
	}
	if r := claude.Call(context.Background(), "9x_memoria_llegeix", raw); r.Error {
		t.Fatalf("lectura: %+v", r)
	}
}

func TestLecturaAmbFiltreNoEsCompletaNiEsborraLAnterior(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/organismes/edita", `{"id":"multi-llm-context","nom":"Organisme inicial"}`); code != 200 {
		t.Fatalf("persistir: %d %s", code, body)
	}
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Nota","valor":"Un fet."}`); code != 200 {
		t.Fatalf("nota: %d %s", code, body)
	}
	llegeixClaude(t, o, "")
	abans := o.n.vistaAvisLectura().Clients["claude"]
	if !abans.Completa || abans.ArxiuOmes {
		t.Fatalf("la lectura sencera ha de ser completa: %+v", abans)
	}
	time.Sleep(5 * time.Millisecond)
	llegeixClaude(t, o, `{"prefix":"Nota"}`)
	despres := o.n.vistaAvisLectura().Clients["claude"]
	if despres.Quan != abans.Quan || !despres.Completa {
		t.Fatalf("una lectura amb prefix no pot substituir la lectura completa: abans %+v després %+v", abans, despres)
	}
	llegeixClaude(t, o, `{"cerca":"fet"}`)
	llegeixClaude(t, o, `{"clau":"Nota"}`)
	llegeixClaude(t, o, `{"projecte":"Web"}`)
	llegeixClaude(t, o, `{"as_of":"2026-12-30"}`)
	final := o.n.vistaAvisLectura().Clients["claude"]
	if final.Quan != abans.Quan || !final.Completa {
		t.Fatalf("cerca, clau, projecte o as_of no poden revalidar ni esborrar: %+v", final)
	}
}

func TestLecturaNomesReglesAmbNotesNoEsCompleta(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Nota","valor":"Un fet."}`); code != 200 {
		t.Fatalf("nota: %d %s", code, body)
	}
	llegeixClaude(t, o, `{"prefix":"cap-nota-amb-aquest-prefix"}`)
	lec := o.n.vistaAvisLectura().Clients["claude"]
	if lec.Conegut && lec.Completa {
		t.Fatalf("llegir només regles amb notes a l'organisme no és una lectura completa: %+v", lec)
	}
}

func TestLecturaSenseArxiuEsDesaAPart(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Activa","valor":"Nota activa."}`); code != 200 {
		t.Fatalf("activa: %d %s", code, body)
	}
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Vella","valor":"Nota arxivada."}`); code != 200 {
		t.Fatalf("vella: %d %s", code, body)
	}
	if code, body := o.post("/api/memoria", `{"accio":"edita","clau":"Vella","tier":"archive"}`); code != 200 {
		t.Fatalf("arxiu: %d %s", code, body)
	}
	llegeixClaude(t, o, "")
	lec := o.n.vistaAvisLectura().Clients["claude"]
	if !lec.Conegut || !lec.Completa || !lec.ArxiuOmes {
		t.Fatalf("la lectura sense arxiu s'ha de desar a part: %+v", lec)
	}
	if lecturaProjecteVigent(lec, o.n.vistaAvisLectura().UltimaModificacio) {
		t.Fatal("ometre l'arxiu no pot dir que s'ha llegit el projecte")
	}
	llegeixClaude(t, o, `{"inclou_arxiu":true}`)
	lec = o.n.vistaAvisLectura().Clients["claude"]
	if !lec.Completa || lec.ArxiuOmes {
		t.Fatalf("amb l'arxiu inclòs la lectura és del projecte: %+v", lec)
	}
}

func TestEsborratInvalidaLectura(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/organismes/edita", `{"id":"multi-llm-context","nom":"Organisme inicial"}`); code != 200 {
		t.Fatalf("persistir: %d %s", code, body)
	}
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Nota","valor":"Un fet."}`); code != 200 {
		t.Fatalf("nota: %d %s", code, body)
	}
	llegeixClaude(t, o, "")
	vista := o.n.vistaAvisLectura()
	if !lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("cal una lectura vigent abans d'esborrar: %+v", vista)
	}
	time.Sleep(5 * time.Millisecond)
	if code, body := o.post("/api/memoria", `{"accio":"esborra","clau":"Nota"}`); code != 200 {
		t.Fatalf("esborra: %d %s", code, body)
	}
	vista = o.n.vistaAvisLectura()
	if lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("un esborrat ha d'invalidar la lectura: %+v", vista)
	}
}

func TestSyncImportAnticInvalidaLectura(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.post("/api/organismes", `{"plantilla_id":"personal","idioma":"ca"}`)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	var creat struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(body), &creat); err != nil || creat.ID == "" {
		t.Fatalf("id: %s", body)
	}
	if code, body := o.post("/api/organismes/actiu", `{"id":"`+creat.ID+`"}`); code != 200 {
		t.Fatalf("actiu: %d %s", code, body)
	}
	llegeixClaude(t, o, `{"organisme":"`+creat.ID+`"}`)
	// La lectura de regles d'un organisme sense notes és completa.
	vista := o.n.vistaAvisLectura()
	if !lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("lectura inicial: %+v", vista)
	}
	time.Sleep(5 * time.Millisecond)
	o.n.fusionaMemoriaOrganisme(creat.ID, perimetre.OrganismeSyncMCP{
		ID: creat.ID,
		Memoria: map[string]perimetre.MemoriaMCP{
			"remota": {Clau: "remota", Valor: "nota antiga", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-01-01T00:00:00Z", Versio: 1},
		},
	})
	vista = o.n.vistaAvisLectura()
	if lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("una nota importada amb hora antiga ha d'invalidar la lectura: %+v", vista)
	}
}

func TestTempsDesconegutNoEsVigent(t *testing.T) {
	lec := avisLecturaClient{Quan: "2026-12-30T12:00:00Z", Completa: true, Conegut: true}
	if lecturaVigentOrganisme(lec, "") {
		t.Fatal("sense hora de canvi la lectura no pot ser vigent")
	}
	if lecturaVigentOrganisme(lec, "no-es-una-hora") {
		t.Fatal("una hora de canvi il·legible no pot deixar la lectura vigent")
	}
	if lecturaVigentOrganisme(avisLecturaClient{Quan: "tampoc", Completa: true, Conegut: true}, "2026-12-30T11:00:00Z") {
		t.Fatal("una hora de lectura il·legible no pot ser vigent")
	}
}

func TestOrganismeSenseCanviUsaCreacio(t *testing.T) {
	o := nouEntornOrg(t)
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	org := trobaOrganisme(reg, reg.ActiuID)
	if org == nil || org.CreatEl == "" {
		t.Fatal("cal un organisme amb hora de creació")
	}
	org.ActualitzatEl = ""
	if err := o.n.desaOrganismes(reg); err != nil {
		t.Fatal(err)
	}
	vista := o.n.vistaAvisLectura()
	if vista.UltimaModificacio != org.CreatEl {
		t.Fatalf("sense hora de canvi cal la de creació: %q != %q", vista.UltimaModificacio, org.CreatEl)
	}
}

func TestOrganismesAbsentsNoSonVigents(t *testing.T) {
	o := nouEntornOrg(t)
	llegeixClaude(t, o, "")
	vista := o.n.vistaAvisLectura()
	if vista.UltimaModificacio != "" || lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("sense organismes.json la lectura no pot ser vigent: %+v", vista)
	}
}

func TestLecturaDOrganismeEsborratEsDescarta(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/organismes/edita", `{"id":"multi-llm-context","nom":"Organisme inicial"}`); code != 200 {
		t.Fatalf("persistir: %d %s", code, body)
	}
	vell := fitxerActivitatJSON{Versio: versioMCP, Clients: map[string]registreActivitat{
		"claude": {Client: "claude", Metode: "tools/call", Eina: "9x_memoria_llegeix", Quan: "2026-12-30T12:00:00Z", LecturesOrganisme: map[string]lecturaOrganisme{
			"multi-llm-context": {Quan: "2026-12-30T12:00:00Z", Completa: true},
			"ja-no-hi-es":       {Quan: "2026-12-30T12:01:00Z", Completa: true},
		}},
	}}
	if err := desaJSON(o.casa, fitxerActivitatMCP, vell); err != nil {
		t.Fatal(err)
	}
	act := (&portaMCP{n: o.n}).carregaActivitat()
	if _, ok := act.Clients["claude"].LecturesOrganisme["ja-no-hi-es"]; ok {
		t.Fatal("un organisme que ja no existeix no pot quedar al registre")
	}
	if _, ok := act.Clients["claude"].LecturesOrganisme["multi-llm-context"]; !ok {
		t.Fatal("l'organisme viu ha de conservar la lectura")
	}
}

func TestRegistreOrganismesNoLlegibleNoEsVigent(t *testing.T) {
	o := nouEntornOrg(t)
	llegeixClaude(t, o, "")
	if err := os.WriteFile(filepath.Join(o.casa, fitxerOrganismes), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	vista := o.n.vistaAvisLectura()
	if vista.UltimaModificacio != "" || lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("un registre il·legible no pot deixar la lectura vigent: %+v", vista)
	}
}

func TestSostreLecturesOrganisme(t *testing.T) {
	in := map[string]lecturaOrganisme{}
	for i := 0; i < maxOrganismesLlista+3; i++ {
		in["org-"+strings.Repeat("a", 0)+itoaTest(i)] = lecturaOrganisme{Quan: "2026-12-30T12:00:00Z", Completa: true}
	}
	out := lecturesOrgNetes(in)
	if len(out) != maxOrganismesLlista {
		t.Fatalf("el registre ha de conservar %d organismes i no més: %d", maxOrganismesLlista, len(out))
	}
}

func TestNotaDesadaDespresDeLaLectura(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/organismes/edita", `{"id":"multi-llm-context","nom":"Organisme inicial"}`); code != 200 {
		t.Fatalf("persistir: %d %s", code, body)
	}
	llegeixClaude(t, o, "")
	lec := o.n.vistaAvisLectura().Clients["claude"]
	tq, err := time.Parse(time.RFC3339Nano, lec.Quan)
	if err != nil {
		t.Fatal(err)
	}
	o.n.ara = func() time.Time { return tq }
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Nota","valor":"Un fet."}`); code != 200 {
		t.Fatalf("nota: %d %s", code, body)
	}
	vista := o.n.vistaAvisLectura()
	if !horaAbans(lec.Quan, vista.UltimaModificacio) {
		t.Fatalf("la nota ha de quedar estrictament després de la lectura: lectura %s canvi %s", lec.Quan, vista.UltimaModificacio)
	}
}

func itoaTest(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
