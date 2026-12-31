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
	// v0.06.9: els límits d'accés del propietari no fan incompleta la lectura.
	if !ok || id != "personal" || !completa {
		t.Fatalf("els límits d'accés del propietari no han de fer incompleta la lectura: %v %s %v", ok, id, completa)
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

func TestLecturaOrganismeAmbLimitsDelPropietariEsCompleta(t *testing.T) {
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
	// v0.06.9: la IA ha llegit tot el que el propietari li deixa veure.
	if !lec.Conegut || !lec.Completa {
		t.Fatalf("una lectura amb límits del propietari ha de ser completa: %+v", lec)
	}
	if !lecturaVigentOrganisme(lec, vista.UltimaModificacio) {
		t.Fatal("una lectura amb límits del propietari ha de deixar l'avís en verd")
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

func TestReplicaImportDespresDeLecturaInvalida(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/organismes/edita", `{"id":"multi-llm-context","nom":"Organisme inicial"}`); code != 200 {
		t.Fatalf("persistir: %d %s", code, body)
	}
	var abans avisLecturaVista
	var tq time.Time
	for intent := 0; intent < 3; intent++ {
		if time.Now().UTC().Nanosecond() > 800*int(time.Millisecond) {
			time.Sleep(250 * time.Millisecond)
		}
		llegeixClaude(t, o, "")
		abans = o.n.vistaAvisLectura()
		if !lecturaVigentOrganisme(abans.Clients["claude"], abans.UltimaModificacio) {
			t.Fatalf("cal lectura vigent: %+v", abans)
		}
		var err error
		tq, err = time.Parse(time.RFC3339Nano, abans.Clients["claude"].Quan)
		if err != nil {
			t.Fatal(err)
		}
		if tq.Nanosecond() <= 800*int(time.Millisecond) {
			break
		}
	}
	if tq.Nanosecond() > 800*int(time.Millisecond) {
		t.Fatal("la lectura ha de caure prou lluny del canvi de segon")
	}
	o.n.ara = func() time.Time { return tq.Add(100 * time.Millisecond) }
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	loc := trobaOrganisme(reg, reg.ActiuID)
	pay, _ := json.Marshal(payloadReplica{Organismes: []organismeReplica{{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl,
		Notes: []entradaMemoria{{Clau: "nota-replica", Valor: "arriba tard", Autor: "replica"}},
	}}})
	if err := o.n.fusionaInstantania(&instantaniaReplica{DeviceID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee", Payload: pay}); err != nil {
		t.Fatal(err)
	}
	despres := o.n.vistaAvisLectura()
	if lecturaVigentOrganisme(despres.Clients["claude"], despres.UltimaModificacio) {
		t.Fatalf("una importació 100 ms després de la lectura no pot deixar-la vigent: %+v", despres)
	}
	mem, err := (&portaMCP{n: o.n, ambit: loc.ID}).carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	if got := mem.Entrades["nota-replica"].Actualitzat; strings.Contains(got, ".") {
		t.Fatalf("la marca de la rèplica no s'ha de canviar: %s", got)
	}

	o.n.ara = time.Now
	time.Sleep(150 * time.Millisecond)
	llegeixClaude(t, o, "")
	abans = o.n.vistaAvisLectura()
	if !lecturaVigentOrganisme(abans.Clients["claude"], abans.UltimaModificacio) {
		t.Fatalf("cal una lectura nova abans d'acceptar el conflicte: %+v", abans)
	}
	tq, err = time.Parse(time.RFC3339Nano, abans.Clients["claude"].Quan)
	if err != nil {
		t.Fatal(err)
	}
	o.n.ara = func() time.Time { return tq.Add(100 * time.Millisecond) }
	if err := o.n.aplicaConflicteReplica(conflicteReplica{OrganismeID: loc.ID, Mena: "nota", Clau: "nota-replica", Remot: "text acceptat", DeviceID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"}); err != nil {
		t.Fatal(err)
	}
	despres = o.n.vistaAvisLectura()
	if lecturaVigentOrganisme(despres.Clients["claude"], despres.UltimaModificacio) {
		t.Fatalf("acceptar una nota de rèplica no pot deixar la lectura vigent: %+v", despres)
	}
}

func TestSyncReglaRemotaAntigaInvalidaLectura(t *testing.T) {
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
	abans := o.n.vistaAvisLectura()
	if !lecturaVigentOrganisme(abans.Clients["claude"], abans.UltimaModificacio) {
		t.Fatalf("cal lectura vigent: %+v", abans)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	loc := trobaOrganisme(reg, creat.ID)
	remot := perimetre.OrganismeSyncMCP{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, PlantillaOrigen: loc.PlantillaOrigen,
		CreatEl: loc.CreatEl, ActualitzatEl: loc.ActualitzatEl, NodeOrigen: "zzzz-remot",
		ReglesHumanes: []perimetre.ReglaSyncMCP{{ID: "r-sync", Regla: "Regla remota.", ActualitzatEl: "2026-01-01T00:00:00Z"}},
	}
	if loc.NodeOrigen >= remot.NodeOrigen {
		t.Fatalf("el desempat ha de deixar guanyar el remot: %s", loc.NodeOrigen)
	}
	o.n.sincronitzaOrganismes(&perimetre.EstatColonia{OrganismesMCP: map[string]perimetre.OrganismeSyncMCP{creat.ID: remot}})
	despres := o.n.vistaAvisLectura()
	if lecturaVigentOrganisme(despres.Clients["claude"], despres.UltimaModificacio) {
		t.Fatalf("unes regles remotes amb hora antiga no poden deixar la lectura vigent: %+v", despres)
	}
	reg, _ = o.n.carregaOrganismes()
	if trobaOrganisme(reg, creat.ID).ActualitzatEl != loc.ActualitzatEl {
		t.Fatal("la sincronització no ha de canviar l'hora de conflicte")
	}
}

func TestMemoriaSenseOrganismesJsonPotSerVigent(t *testing.T) {
	o := nouEntornOrg(t)
	if _, err := os.Stat(filepath.Join(o.casa, fitxerOrganismes)); !os.IsNotExist(err) {
		t.Fatalf("la prova necessita una instal·lació sense organismes.json: %v", err)
	}
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Nota","valor":"Un fet."}`); code != 200 {
		t.Fatalf("nota: %d %s", code, body)
	}
	if _, err := os.Stat(filepath.Join(o.casa, fitxerOrganismes)); !os.IsNotExist(err) {
		t.Fatal("desar una nota no ha de crear organismes.json en aquesta prova")
	}
	llegeixClaude(t, o, "")
	vista := o.n.vistaAvisLectura()
	if !lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("amb memoria.json i sense organismes.json, una lectura sencera ha de poder ser vigent: %+v", vista)
	}
}

func TestAvisCanvisAcotatNoRevalida(t *testing.T) {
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
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	baseOrg := *trobaOrganisme(reg, reg.ActiuID)
	for i := 1; i < maxOrganismesLlista; i++ {
		o2 := baseOrg
		o2.ID = "org-" + itoaTest(i)
		o2.Nom = "Org " + itoaTest(i)
		reg.Organismes = append(reg.Organismes, o2)
	}
	if err := o.n.desaOrganismes(reg); err != nil {
		t.Fatal(err)
	}
	canvis := map[string]string{
		"multi-llm-context": ara(tq.Add(time.Second)),
		"NO VALID":          ara(tq.Add(2 * time.Second)),
		"hora-dolenta":      "no-es-una-hora",
		"ja-esborrat":       ara(tq.Add(3 * time.Second)),
	}
	for i := 1; i < maxOrganismesLlista; i++ {
		canvis["org-"+itoaTest(i)] = ara(tq.Add(time.Duration(i+4) * time.Second))
	}
	if err := desaJSON(o.casa, fitxerCanvisAvis, fitxerCanvisAvisJSON{Versio: versioMCP, Canvis: canvis}); err != nil {
		t.Fatal(err)
	}
	o.n.marcaImportacioMemoria("org-1")
	raw, err := os.ReadFile(filepath.Join(o.casa, fitxerCanvisAvis))
	if err != nil {
		t.Fatal(err)
	}
	var f fitxerCanvisAvisJSON
	if json.Unmarshal(raw, &f) != nil {
		t.Fatal(string(raw))
	}
	if _, ok := f.Canvis["NO VALID"]; ok {
		t.Fatal("un id que no és un slug no pot quedar")
	}
	if _, ok := f.Canvis["hora-dolenta"]; ok {
		t.Fatal("una hora il·legible no pot quedar")
	}
	if _, ok := f.Canvis["ja-esborrat"]; ok {
		t.Fatal("un organisme esborrat no pot quedar")
	}
	if len(f.Canvis) > maxOrganismesLlista {
		t.Fatalf("avis-canvis.json no pot passar de %d: %d", maxOrganismesLlista, len(f.Canvis))
	}
	vista := o.n.vistaAvisLectura()
	if lecturaVigentOrganisme(vista.Clients["claude"], vista.UltimaModificacio) {
		t.Fatalf("podar o expulsar no pot tornar a fer vigent una lectura antiga: %+v fitxer %s", vista, raw)
	}
	if _, ok := f.Canvis["multi-llm-context"]; !ok {
		t.Fatal("la marca que impedeix revalidar la lectura no es pot expulsar")
	}
}

func TestAvisCanvisMalmesNoRevalidaLectura(t *testing.T) {
	casos := []struct {
		nom  string
		posa func(t *testing.T, cami string)
	}{
		{"json truncat", func(t *testing.T, cami string) {
			t.Helper()
			if err := os.WriteFile(cami, []byte(`{"versio":1,"canvis":{"multi-llm-context":`), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"fitxer illegible", func(t *testing.T, cami string) {
			t.Helper()
			if err := os.Chmod(cami, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(cami, 0o600) })
		}},
	}
	for _, cas := range casos {
		t.Run(cas.nom, func(t *testing.T) {
			o := nouEntornOrg(t)
			if code, body := o.post("/api/organismes/edita", `{"id":"multi-llm-context","nom":"Organisme inicial"}`); code != 200 {
				t.Fatalf("persistir: %d %s", code, body)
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
			if code, body := o.post("/api/organismes/actiu", `{"id":"multi-llm-context"}`); code != 200 {
				t.Fatalf("actiu: %d %s", code, body)
			}
			llegeixClaude(t, o, "")
			lec := o.n.vistaAvisLectura().Clients["claude"]
			tq, err := time.Parse(time.RFC3339Nano, lec.Quan)
			if err != nil {
				t.Fatal(err)
			}
			if err := desaJSON(o.casa, fitxerCanvisAvis, fitxerCanvisAvisJSON{Versio: versioMCP, Canvis: map[string]string{
				"multi-llm-context": ara(tq.Add(time.Second)),
			}}); err != nil {
				t.Fatal(err)
			}
			abans := o.n.vistaAvisLectura()
			if lecturaVigentOrganisme(abans.Clients["claude"], abans.UltimaModificacio) {
				t.Fatalf("la marca posterior ha de deixar la lectura antiga: %+v", abans)
			}
			cami := filepath.Join(o.casa, fitxerCanvisAvis)
			cas.posa(t, cami)
			mig := o.n.vistaAvisLectura()
			if lecturaVigentOrganisme(mig.Clients["claude"], mig.UltimaModificacio) {
				t.Fatalf("amb el fitxer malmès la lectura no pot ser vigent: %+v", mig)
			}
			o.n.marcaImportacioMemoria(creat.ID)
			_ = os.Chmod(cami, 0o600)
			despres := o.n.vistaAvisLectura()
			if lecturaVigentOrganisme(despres.Clients["claude"], despres.UltimaModificacio) {
				t.Fatalf("reescriure el fitxer no pot tornar a fer vigent la lectura antiga: %+v", despres)
			}
			n2, err := obreNode(o.casa, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			reinici := n2.vistaAvisLectura()
			if lecturaVigentOrganisme(reinici.Clients["claude"], reinici.UltimaModificacio) {
				t.Fatalf("després de reiniciar, la lectura antiga no pot ser vigent: %+v", reinici)
			}
		})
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

func TestAsOfAvuiOAraEsLecturaCompleta(t *testing.T) {
	araT := time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC)
	casos := map[string]bool{
		"":                     true,
		"2026-12-31":           true,
		"2026-12-30":           false,
		"2027-01-02":           false,
		"2026-12-31T13:58:00Z": true,
		"2026-12-31T10:00:00Z": true,
		"2026-12-31T14:03:00Z": true,
		"2026-12-31T15:00:00Z": false,
		"2026-12-30T23:00:00Z": false,
		"ahir":                 false,
	}
	for s, vol := range casos {
		if got := asOfActual(s, araT); got != vol {
			t.Errorf("asOfActual(%q) = %v, vol %v", s, got, vol)
		}
	}

	o := nouEntornOrg(t)
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Nota","valor":"Un fet."}`); code != 200 {
		t.Fatalf("nota: %d %s", code, body)
	}
	avui := time.Now().Format("2006-01-02")
	llegeixClaude(t, o, `{"as_of":"`+avui+`"}`)
	lec := o.n.vistaAvisLectura().Clients["claude"]
	if !lec.Conegut || !lec.Completa {
		t.Fatalf("as_of = avui ha de ser una lectura completa: %+v", lec)
	}
}

func TestLecturaVersioAntigaNoAcreditaPeroAvisa(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"Nota","valor":"Un fet."}`); code != 200 {
		t.Fatalf("nota: %d %s", code, body)
	}
	mod, ok := o.n.ultimaModificacioOrganisme(o.n.vistaAvisLectura().OrganismeID)
	if !ok {
		t.Fatal("sense última modificació")
	}
	tm, _ := time.Parse(time.RFC3339Nano, mod)
	posterior := tm.Add(time.Second).UTC().Format(time.RFC3339Nano)
	// Registre escrit per un procés MCP ≤ 0.06.6: ultima_lectura_memoria, sense lectures_organisme.
	vell := fitxerActivitatJSON{Versio: versioMCP, Clients: map[string]registreActivitat{
		"claude": {Client: "claude", Metode: "tools/call", Eina: "9x_memoria_llegeix", Quan: posterior, UltimaLecturaMemoria: posterior},
	}}
	if err := desaJSON(o.casa, fitxerActivitatMCP, vell); err != nil {
		t.Fatal(err)
	}
	vista := o.n.vistaAvisLectura()
	c := vista.Clients["claude"]
	if c.Conegut || c.Completa {
		t.Fatalf("una lectura d'una versió antiga no pot acreditar l'organisme: %+v", c)
	}
	if !c.VersioAntiga {
		t.Fatalf("cal detectar la versió antiga: %+v", vista)
	}
	// Lectura antiga anterior a l'últim canvi: cap avís.
	abans := tm.Add(-time.Hour).UTC().Format(time.RFC3339Nano)
	vell.Clients["claude"] = registreActivitat{Client: "claude", Metode: "tools/call", Eina: "9x_memoria_llegeix", Quan: abans, UltimaLecturaMemoria: abans}
	if err := desaJSON(o.casa, fitxerActivitatMCP, vell); err != nil {
		t.Fatal(err)
	}
	if o.n.vistaAvisLectura().Clients["claude"].VersioAntiga {
		t.Fatal("una lectura antiga anterior a l'últim canvi no ha d'avisar")
	}
	// Un procés nou que ha llegit un altre organisme no és una versió antiga.
	llegeixClaude(t, o, "")
	if o.n.vistaAvisLectura().Clients["claude"].VersioAntiga {
		t.Fatal("un procés nou no és una versió antiga")
	}
}

func TestEstatMCPOmetSeccionsBuides(t *testing.T) {
	o := nouEntornOrg(t)
	c := o.e.porta("b", true)
	st := c.ok("9x_estat", nil)
	for _, k := range []string{"aturat", "brots_actius", "aprovacions_pendents", "leases_actius", "cadena"} {
		if _, hi := st[k]; hi {
			t.Errorf("9x_estat no ha de mostrar %s buit o a zero: %v", k, st)
		}
	}
	r := c.ok("9x_memoria_llegeix", nil)
	for _, k := range []string{"descartes", "descartes_nota"} {
		if _, hi := r[k]; hi {
			t.Errorf("9x_memoria_llegeix no ha de mostrar %s buit: %v", k, r)
		}
	}
}
