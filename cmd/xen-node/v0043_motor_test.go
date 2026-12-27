//go:build !js

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// senseRegles treu les regles de sèrie de l'organisme inicial.
func senseRegles(t *testing.T, n *node) {
	t.Helper()
	o, _, err := n.organismeActiu()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range o.ReglesHumanes {
		if err := n.canviaReglaHumana(o.ID, "esborra", r.ID, "", "", ""); err != nil {
			t.Fatal(err)
		}
	}
}

func assistentDe(p *portaMCP, nom string) *portaObservada {
	o := &portaObservada{p: p}
	raw, _ := json.Marshal(map[string]string{"name": nom})
	o.MCPInicialitzat(raw)
	return o
}

// 1. El que escriu la persona neix protegit, si no diu el contrari.
func TestNotaDeLaPersonaNeixProtegida(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	canvia := func(cos string) notaPanell {
		t.Helper()
		code, body := postMemoria(cp, cos)
		if code != 200 {
			t.Fatalf("%s: %d %s", cos, code, body)
		}
		return notesDe(t, body)["regla"]
	}
	desaIA := func() (map[string]any, bool) {
		m, isErr, _ := c.crida("9x_memoria_desa", map[string]any{"clau": "regla", "valor": "text de la IA", "agent": "claude"})
		return m, isErr
	}

	if n := canvia(`{"accio":"crea","clau":"regla","valor":"text meu"}`); !n.NomesLectura {
		t.Fatalf("la nota nova no neix protegida: %+v", n)
	}
	if m, isErr := desaIA(); !isErr || m["error"] != errNomesLectura {
		t.Fatalf("la IA ha pogut desar: %v", m)
	}
	if n := llegeixNotes(t, cp)["regla"]; n.Valor != "text meu" || n.Versio != 1 {
		t.Fatalf("la nota ha canviat: %+v", n)
	}

	// Amb false explícit, la IA la pot canviar.
	if n := canvia(`{"accio":"edita","clau":"regla","nomes_lectura":false}`); n.NomesLectura || n.Versio != 1 {
		t.Fatalf("false explícit no respectat en editar: %+v", n)
	}
	if m, isErr := desaIA(); isErr {
		t.Fatalf("la IA no ha pogut desar una nota oberta: %v", m)
	}

	// El mateix text no toca la protecció; un text nou la posa.
	if n := canvia(`{"accio":"edita","clau":"regla","valor":"text de la IA"}`); n.NomesLectura || n.Autor != "claude" {
		t.Fatalf("editar sense canviar el text ha tocat la nota: %+v", n)
	}
	if n := canvia(`{"accio":"edita","clau":"regla","projecte":"P"}`); n.NomesLectura {
		t.Fatalf("canviar només el projecte ha protegit la nota: %+v", n)
	}
	if n := canvia(`{"accio":"edita","clau":"regla","valor":"text meu un altre cop"}`); !n.NomesLectura || n.Autor != autorHuma {
		t.Fatalf("un text nou de la persona no queda protegit: %+v", n)
	}
	if n := canvia(`{"accio":"edita","clau":"regla","valor":"obert","nomes_lectura":false}`); n.NomesLectura {
		t.Fatalf("text nou amb false explícit: %+v", n)
	}

	canvia(`{"accio":"esborra","clau":"regla"}`)
	if n := canvia(`{"accio":"crea","clau":"regla","valor":"oberta","nomes_lectura":false}`); n.NomesLectura {
		t.Fatalf("crea amb false explícit: %+v", n)
	}
	if m, isErr := desaIA(); isErr {
		t.Fatalf("la IA no ha pogut desar una nota creada oberta: %v", m)
	}
}

// 2. Grok Build es presenta com a grok-shell.
func TestClientDeNomReconeixGrok(t *testing.T) {
	for nom, vol := range map[string]string{
		"grok-shell": "cursor", "Grok Build": "cursor", "cursor-vscode": "cursor",
		"claude-ai": "claude", "zed": "desconegut", "": "",
	} {
		if got := clientDeNom(nom); got != vol {
			t.Errorf("%q → %q, vol %q", nom, got, vol)
		}
	}
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "contacte", "valor": "anna@example.com", "agent": "claude"})
	if code, body := desaAcces(t, o, organismeInicial, map[string]any{assistentGrok: map[string]any{"amaga_correus": true}}); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	iniciaAssistent(m.p, "grok-shell")
	raw, _ := json.Marshal(m.ok("9x_memoria_llegeix", nil))
	if strings.Contains(string(raw), "anna@example.com") || !strings.Contains(string(raw), textCorreuAmagat) {
		t.Fatalf("els límits de Grok Build no s'apliquen a grok-shell: %s", raw)
	}
}

// 3. Llegir només regles també és llegir.
func TestLecturaDeNomesReglesCompta(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	senseRegles(t, c.n)
	claude := assistentDe(c.p, "claude-ai")
	lectura := func() string { return c.p.carregaActivitat().Clients["claude"].UltimaLecturaMemoria }

	claude.Call(context.Background(), "9x_memoria_llegeix", nil)
	if l := lectura(); l != "" {
		t.Fatalf("zero regles i zero notes compten com a lectura: %s", l)
	}
	if err := c.n.canviaReglaHumana(organismeInicial, "crea", "", "To", "Respon en català", ""); err != nil {
		t.Fatal(err)
	}
	if r := claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(`{"prefix":7}`)); !r.Error || lectura() != "" {
		t.Fatalf("una crida amb error compta com a lectura: %+v", r)
	}
	claude.Call(context.Background(), "9x_memoria_llegeix", nil)
	if lectura() == "" {
		t.Fatal("una regla i zero notes no compten com a lectura")
	}
}

// 4. «Verificada» demana una lectura posterior a la connexió.
func TestVerificadaDemanaLecturaDespresDeConnectar(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	e := nouEntorn(t)
	e.dos()
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	c := e.porta("a", true)
	fes := func(accio string) {
		t.Helper()
		// El nom de la còpia de seguretat té la precisió d'un segon.
		copies, _ := filepath.Glob(filepath.Join(home, "*", "*", "*.bak"))
		mes, _ := filepath.Glob(filepath.Join(home, "*", "*", "*", "*.bak"))
		for _, x := range append(copies, mes...) {
			_ = os.Remove(x)
		}
		if code, body := cp.fes("POST", "/api/mcp/"+accio, "", "http://"+cp.host, "same-origin", "application/json", `{"client":"claude"}`); code != 200 {
			t.Fatalf("%s: %d %s", accio, code, body)
		}
	}
	vista := func() clientMCPVista {
		t.Helper()
		_, body := cp.fes("GET", "/api/mcp/clients", "", "", "same-origin", "", "")
		var r struct {
			Clients []clientMCPVista `json:"clients"`
		}
		if err := json.Unmarshal([]byte(body), &r); err != nil {
			t.Fatal(err)
		}
		return r.Clients[0]
	}
	estat := func(pas, vol string) {
		t.Helper()
		if v := vista(); v.ID != "claude" || v.Estat != vol {
			t.Fatalf("%s: %+v, vol %s", pas, v, vol)
		}
	}
	claude := assistentDe(c.p, "claude-ai")
	llegeix := func() { claude.Call(context.Background(), "9x_memoria_llegeix", nil) }

	fes("connecta")
	claude.Call(context.Background(), "9x_estat", nil)
	estat("activitat sense lectura", "configurat")
	if vista().UltimaActivitat == "" {
		t.Fatal("falta ultima_activitat")
	}
	llegeix()
	estat("lectura", "verificada")
	fes("connecta") // ja connectat: no és una connexió nova
	estat("connectar un client ja connectat", "verificada")
	fes("desconnecta")
	estat("desconnectat", "no_configurat")
	if f := c.p.carregaActivitat(); len(f.ConnectatEl) != 0 {
		t.Fatalf("desconnectar no esborra connectat_el: %+v", f)
	}
	fes("connecta")
	estat("tornat a connectar", "configurat")
	claude.Call(context.Background(), "9x_estat", nil)
	estat("tornat a connectar i sense llegir", "configurat")
	llegeix()
	estat("lectura després de tornar a connectar", "verificada")

	// Instal·lació d'abans: sense connectat_el val qualsevol lectura, però
	// cal que n'hi hagi alguna.
	ruta := filepath.Join(e.casa("a"), fitxerActivitatMCP)
	antic := func(lectura string) {
		t.Helper()
		raw := fmt.Sprintf(`{"versio":%d,"clients":{"claude":{"client":"claude","metode":"tools/call","quan":"2026-12-25T10:00:00Z"%s}}}`, versioMCP, lectura)
		if err := os.WriteFile(ruta, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	antic(`,"ultima_lectura_memoria":"2026-12-25T10:00:00Z"`)
	estat("fitxer antic amb lectura", "verificada")
	antic("")
	estat("fitxer antic sense lectura", "configurat")

	// Les hores es comparen com a instants, no com a text.
	f := &fitxerActivitatJSON{
		Clients:     map[string]registreActivitat{"claude": {UltimaLecturaMemoria: "2026-12-25T10:00:00.5Z"}},
		ConnectatEl: map[string]string{"claude": "2026-12-25T10:00:00Z"},
	}
	if !f.lecturaVerificada("claude") {
		t.Error("10:00:00.5 és posterior a 10:00:00")
	}
}

// connectat_el també es saneja en llegir el fitxer.
func TestConnectatElSanejat(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	raw := fmt.Sprintf(`{"versio":%d,"clients":{},"connectat_el":{"claude":"<script>","cursor":"2026-12-27T10:00:00Z","nom-lliure":"2026-12-27T10:00:00Z"}}`, versioMCP)
	if err := os.WriteFile(filepath.Join(e.casa("a"), fitxerActivitatMCP), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	f := c.p.carregaActivitat()
	if len(f.ConnectatEl) != 1 || f.ConnectatEl["cursor"] == "" {
		t.Fatalf("connectat_el no sanejat: %+v", f.ConnectatEl)
	}
	// L'activitat dels assistents no perd l'hora de connexió.
	c.p.registraActivitat("claude", "initialize", "", "")
	if f = c.p.carregaActivitat(); f.ConnectatEl["cursor"] == "" {
		t.Fatal("registrar activitat ha esborrat connectat_el")
	}
}

// Les lectures s'anoten un cop per assistent, organisme i hora, sense contingut.
func TestLecturesAlRegistreUnCopPerHora(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	araT := time.Date(2026, 12, 27, 9, 55, 0, 0, time.UTC)
	c.n.ara = func() time.Time { return araT }
	c.ok("9x_memoria_desa", map[string]any{"clau": "nota-privada", "valor": "contingut-privat", "agent": "huma"})
	lectures := func() []string {
		t.Helper()
		f, err := c.n.carregaHarness()
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, d := range f.Decisions {
			if d.Eina == "9x_memoria_llegeix" && d.Resultat == resPermes {
				if d.Detall != "" || d.OrganismeID != organismeInicial {
					t.Errorf("entrada de lectura: %+v", d)
				}
				out = append(out, d.Agent)
			}
		}
		return out
	}
	llegeix := func(p *portaMCP, nom, args string) {
		t.Helper()
		if r := assistentDe(p, nom).Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(args)); r.Error {
			t.Fatalf("llegeix: %+v", r)
		}
	}
	for i := 0; i < 12; i++ {
		llegeix(c.p, "claude-ai", []string{`{}`, `{"clau":"nota-privada"}`, `{"cerca":"contingut-privat"}`}[i%3])
		araT = araT.Add(time.Minute) // travessa les 10:00
	}
	if l := lectures(); len(l) != 1 || l[0] != assistentClaude {
		t.Fatalf("dotze lectures de Claude: %v", l)
	}
	// Un altre assistent té la seva entrada, i un nom lliure no es desa.
	for _, nom := range []string{"grok-shell", "nom-lliure-de-client"} {
		llegeix(&portaMCP{n: c.n, bustia: c.p.bustia}, nom, `{}`)
	}
	if l := lectures(); strings.Join(l, ",") != "claude-desktop,grok-build,other" {
		t.Fatalf("lectures: %v", l)
	}
	araT = araT.Add(time.Hour)
	llegeix(c.p, "claude-ai", `{}`)
	if l := lectures(); len(l) != 4 {
		t.Fatalf("una hora després cal una entrada nova: %v", l)
	}
	raw, err := os.ReadFile(filepath.Join(e.casa("a"), fitxerHarness))
	if err != nil {
		t.Fatal(err)
	}
	f, _ := c.n.carregaHarness()
	for _, d := range f.Decisions {
		if d.Eina == "9x_memoria_llegeix" && strings.Contains(d.Detall, "privat") {
			t.Errorf("la lectura desa contingut: %+v", d)
		}
	}
	for _, prohibit := range []string{"contingut-privat", "nom-lliure", "grok-shell"} {
		if strings.Contains(string(raw), prohibit) {
			t.Errorf("el registre conté %q", prohibit)
		}
	}
}
