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
)

func TestLecturaMemoriaDetallOrganismeIFiltre(t *testing.T) {
	ok, id, completa := lecturaMemoriaDetall("9x_estat", mcp.Result{Valor: map[string]any{"total": 1}})
	if ok || id != "" || completa {
		t.Fatalf("estat no és lectura: %v %s %v", ok, id, completa)
	}
	r := mcp.Result{Valor: map[string]any{
		"total":     1,
		"organisme": map[string]any{"id": "personal", "nom": "Secret"},
	}}
	ok, id, completa = lecturaMemoriaDetall("9x_memoria_llegeix", r)
	if !ok || id != "personal" || !completa {
		t.Fatalf("lectura neta: %v %s %v", ok, id, completa)
	}
	r.Valor.(map[string]any)["acces_aplicat"] = map[string]any{"notes_omeses": 1, "camps_redactats": 0}
	ok, id, completa = lecturaMemoriaDetall("9x_memoria_llegeix", r)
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
