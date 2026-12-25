//go:build !js

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func criteri(projecte, regla string) string {
	return "9xADN criteri\nProjecte: " + projecte + "\nRegla: " + regla
}

func clausLlegides(t *testing.T, m map[string]any) []string {
	t.Helper()
	var out []string
	ents, _ := m["entrades"].([]any)
	for _, e := range ents {
		x, _ := e.(map[string]any)
		out = append(out, x["clau"].(string))
	}
	return out
}

func TestProjecteDeEntrada(t *testing.T) {
	casos := []struct {
		valor, camp, vol string
	}{
		{criteri("Tramuntana", "14 dies"), "", "Tramuntana"},
		{"9xADN criteri\r\n  projecte:   RosmarOps \r\nregla: x", "", "RosmarOps"},
		{"Nota lliure\nProjecte: Fals", "", ""},
		{"Nota lliure", "Altre", "Altre"},
		{"9xADN criteri\nProjecte: Tramuntana\nRegla: x", "Altre", "Tramuntana"},
		{"9xADN criteri\nProjecte: Tramuntana\nDesconegut: x\nRegla: y", "", ""},
	}
	for _, c := range casos {
		if got := projecteDeEntrada(entradaMemoria{Valor: c.valor, Projecte: c.camp}); got != c.vol {
			t.Errorf("%q/%q: %q, vol %q", c.valor, c.camp, got, c.vol)
		}
	}
	if !coincideixProjecte(entradaMemoria{Valor: criteri("  TRAMUNTANA ", "x")}, "tramuntana") {
		t.Error("comparació sense majúscules ni espais")
	}
	if coincideixProjecte(entradaMemoria{Valor: "lliure"}, "tramuntana") {
		t.Error("una nota sense projecte no és de Tramuntana")
	}
	if !coincideixProjecte(entradaMemoria{Valor: "lliure"}, "-") || coincideixProjecte(entradaMemoria{Valor: criteri("A", "x")}, "-") {
		t.Error("filtre «sense projecte»")
	}
}

func TestMemoriaLlegeixFiltreProjecte(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	c := e.porta("a", true)
	c.ok("9x_memoria_desa", map[string]any{"clau": "criteri/tramuntana", "valor": criteri("Tramuntana", "14 dies nous"), "agent": "claude"})
	c.ok("9x_memoria_desa", map[string]any{"clau": "criteri/tramuntana-2", "valor": criteri("tramuntana", "to de veu"), "agent": "claude"})
	c.ok("9x_memoria_desa", map[string]any{"clau": "criteri/rosmarops", "valor": criteri("RosmarOps", "regla de RosmarOps: 30 dies"), "agent": "claude"})
	c.ok("9x_memoria_desa", map[string]any{"clau": "rosmarops/nota", "valor": "Nota de RosmarOps desada amb projecte", "agent": "claude", "projecte": "RosmarOps"})
	c.ok("9x_memoria_desa", map[string]any{"clau": "lliure", "valor": "Nota antiga sense projecte que parla de Tramuntana", "agent": "claude"})

	// Sense filtre: comportament de sempre, totes les entrades.
	if got := clausLlegides(t, c.ok("9x_memoria_llegeix", map[string]any{})); len(got) != 5 {
		t.Fatalf("sense filtre: %v", got)
	}
	m := c.ok("9x_memoria_llegeix", map[string]any{"projecte": "  TRAMUNTANA"})
	got := clausLlegides(t, m)
	if strings.Join(got, ",") != "criteri/tramuntana,criteri/tramuntana-2" {
		t.Fatalf("filtre Tramuntana: %v", got)
	}
	raw, _ := json.Marshal(m)
	if strings.Contains(string(raw), "RosmarOps") || strings.Contains(string(raw), "rosmarops") {
		t.Fatalf("filtració d'un altre projecte: %s", raw)
	}
	// Cerca + projecte: la cerca no pot fer sortir notes d'un altre projecte.
	m = c.ok("9x_memoria_llegeix", map[string]any{"projecte": "Tramuntana", "cerca": "rosmarops"})
	if got := clausLlegides(t, m); len(got) != 0 {
		t.Fatalf("cerca creuada: %v", got)
	}
	m = c.ok("9x_memoria_llegeix", map[string]any{"projecte": "rosmarops", "cerca": "dies"})
	if got := clausLlegides(t, m); strings.Join(got, ",") != "criteri/rosmarops" {
		t.Fatalf("rosmarops: %v", got)
	}
	if got := clausLlegides(t, c.ok("9x_memoria_llegeix", map[string]any{"projecte": "RosmarOps"})); strings.Join(got, ",") != "criteri/rosmarops,rosmarops/nota" {
		t.Fatalf("camp projecte desat: %v", got)
	}
	if got := clausLlegides(t, c.ok("9x_memoria_llegeix", map[string]any{"projecte": "-"})); strings.Join(got, ",") != "lliure" {
		t.Fatalf("sense projecte: %v", got)
	}
	if got := clausLlegides(t, c.ok("9x_memoria_llegeix", map[string]any{"projecte": "NoExisteix"})); len(got) != 0 {
		t.Fatalf("projecte inexistent: %v", got)
	}
	for _, dolent := range []any{"", "   ", "a\nb", 3, strings.Repeat("x", maxProjecte+1)} {
		if codi := c.codi("9x_memoria_llegeix", map[string]any{"projecte": dolent}); codi != errArguments {
			t.Errorf("projecte %v acceptat: %s", dolent, codi)
		}
	}
	if codi := c.codi("9x_memoria_desa", map[string]any{"clau": "x", "valor": "y", "agent": "claude", "projecte": "a\tb"}); codi != errArguments {
		t.Errorf("desa amb projecte no vàlid: %s", codi)
	}
	// Actualitzar sense «projecte» conserva el projecte desat.
	c.ok("9x_memoria_desa", map[string]any{"clau": "rosmarops/nota", "valor": "Nota canviada", "agent": "claude"})
	if got := clausLlegides(t, c.ok("9x_memoria_llegeix", map[string]any{"projecte": "RosmarOps"})); strings.Join(got, ",") != "criteri/rosmarops,rosmarops/nota" {
		t.Fatalf("projecte perdut en actualitzar: %v", got)
	}
	// El panell veu el projecte de cada nota.
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	_, body := cp.fes("GET", "/api/memoria", "", "", "same-origin", "", "")
	notes := notesDe(t, body)
	if notes["rosmarops/nota"].Projecte != "RosmarOps" || notes["criteri/tramuntana"].Projecte != "Tramuntana" || notes["lliure"].Projecte != "" {
		t.Fatalf("projecte al panell: %s", body)
	}
	// El panell pot assignar un projecte a una nota lliure.
	if code, b := postMemoria(cp, `{"accio":"edita","clau":"lliure","projecte":"Tramuntana"}`); code != 200 {
		t.Fatalf("edita projecte: %d %s", code, b)
	}
	if got := clausLlegides(t, c.ok("9x_memoria_llegeix", map[string]any{"projecte": "tramuntana"})); len(got) != 3 {
		t.Fatalf("projecte assignat des del panell: %v", got)
	}
	// Fitxer antic sense el camp «projecte»: es llegeix igual.
	n, err := obreNode(e.casa("a"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	mm, err := (&portaMCP{n: n}).carregaMemoria()
	if err != nil || len(mm.Entrades) != 5 {
		t.Fatalf("memoria.json: %v", err)
	}
}

func proposa(t *testing.T, c *mcpClient, agent, resum string) string {
	t.Helper()
	m := c.ok("9x_accio_proposa", map[string]any{"agent": agent, "accio": "escriure", "resum": resum})
	s, _ := m["solicitud"].(string)
	if s == "" {
		t.Fatalf("sense solicitud: %v", m)
	}
	return s
}

func TestDescartesReconsideraSi(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	c := e.porta("a", true)
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	post := func(body string) (int, string) {
		return cp.fes("POST", "/api/aprova", "", "http://"+cp.host, "same-origin", "application/json", body)
	}
	s1 := proposa(t, c, "claude", "Canviar la prova a 30 dies")
	cos, _ := json.Marshal(map[string]any{"solicitud": s1, "decisio": "denega", "reconsiderar_si": "  si arriben   3 peticions de clients "})
	if code, b := post(string(cos)); code != 200 || !strings.Contains(b, `"descart_desat":true`) {
		t.Fatalf("rebuig amb condició: %d %s", code, b)
	}
	s2 := proposa(t, c, "cursor", "Esborrar la nota antiga")
	if code, b := post(`{"solicitud":"` + s2 + `","decisio":"denega"}`); code != 200 {
		t.Fatalf("rebuig sense condició: %d %s", code, b)
	}
	code, body := cp.fes("GET", "/api/descartes", "", "", "same-origin", "", "")
	var vista struct {
		Descartes []descart `json:"descartes"`
	}
	if code != 200 || json.Unmarshal([]byte(body), &vista) != nil || len(vista.Descartes) != 2 {
		t.Fatalf("GET descartes: %d %s", code, body)
	}
	if vista.Descartes[0].Solicitud != s2 || vista.Descartes[0].ReconsiderarSi != "" || vista.Descartes[0].Assistent != "cursor" {
		t.Fatalf("descart sense condició: %+v", vista.Descartes[0])
	}
	d1 := vista.Descartes[1]
	if d1.Solicitud != s1 || d1.ReconsiderarSi != "si arriben 3 peticions de clients" || d1.Assistent != "claude" || !strings.Contains(d1.Resum, "Canviar la prova a 30 dies") || !horaValida(d1.Quan) {
		t.Fatalf("descart amb condició: %+v", d1)
	}
	ruta := filepath.Join(e.casa("a"), fitxerDescartes)
	if runtime.GOOS != "windows" {
		if fi, err := os.Lstat(ruta); err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("permisos: %v %v", fi, err)
		}
	}
	// Validació: massa llarg, diverses línies, aprovar amb condició, camp desconegut.
	s3 := proposa(t, c, "claude", "Tercera proposta")
	llarg, _ := json.Marshal(map[string]any{"solicitud": s3, "decisio": "denega", "reconsiderar_si": strings.Repeat("é", maxReconsiderar+1)})
	if code, _ := post(string(llarg)); code != 400 {
		t.Fatal("condició massa llarga acceptada")
	}
	if code, _ := post(`{"solicitud":"` + s3 + `","decisio":"denega","reconsiderar_si":"a\nb"}`); code != 400 {
		t.Fatal("condició amb salt de línia acceptada")
	}
	if code, _ := post(`{"solicitud":"` + s3 + `","decisio":"aprova","reconsiderar_si":"x"}`); code != 400 {
		t.Fatal("condició en aprovar acceptada")
	}
	if code, _ := post(`{"solicitud":"` + s3 + `","decisio":"denega","extra":1}`); code != 400 {
		t.Fatal("camp desconegut acceptat")
	}
	if just, err := reconsiderarValid(strings.Repeat("é", maxReconsiderar)); err != nil || just == "" {
		t.Fatal("300 caràcters haurien de ser vàlids")
	}
	// La proposta s3 continua pendent: les peticions no vàlides no han decidit res.
	if st := c.ok("9x_accio_estat", map[string]any{"solicitud": s3}); st["estat"] != "pendent_aprovacio" {
		t.Fatalf("s3: %v", st)
	}
	// Origen extern refusat.
	if code, _ := cp.fes("POST", "/api/aprova", "", "http://mal.example", "cross-site", "application/json", `{"solicitud":"`+s3+`","decisio":"denega"}`); code != 403 {
		t.Fatal("rebuig des d'un altre origen")
	}
	if code, _ := cp.fes("GET", "/api/descartes", "mal.example", "", "", "", ""); code != 403 {
		t.Fatal("GET descartes amb Host estrany")
	}
	if code, _ := cp.fes("POST", "/api/descartes", "", "http://mal.example", "cross-site", "application/json", `{"accio":"buida"}`); code != 403 {
		t.Fatal("POST descartes des d'un altre origen")
	}
	if code, _ := cp.fes("POST", "/api/descartes", "", "", "", "application/json", `{"accio":"buida"}`); code != 403 {
		t.Fatal("POST descartes sense Origin")
	}
	// Esborrar-ne un i buidar.
	pd := func(body string) (int, string) {
		return cp.fes("POST", "/api/descartes", "", "http://"+cp.host, "same-origin", "application/json", body)
	}
	if code, b := pd(`{"accio":"esborra","id":"` + d1.ID + `"}`); code != 200 || strings.Contains(b, s1) {
		t.Fatalf("esborra un descart: %d %s", code, b)
	}
	if code, _ := pd(`{"accio":"esborra","id":"nohi"}`); code != 404 {
		t.Fatal("esborrar un descart inexistent")
	}
	if code, _ := pd(`{"accio":"altra"}`); code != 400 {
		t.Fatal("acció desconeguda")
	}
	if code, b := pd(`{"accio":"buida"}`); code != 200 || !strings.Contains(b, `"total":0`) {
		t.Fatalf("buida: %d %s", code, b)
	}
	if _, err := os.Lstat(ruta); !os.IsNotExist(err) {
		t.Fatal("el fitxer de descartes buit no s'ha esborrat")
	}
}

func TestDescartesFitxerNoSegur(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("a"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(n.casa, fitxerDescartes)
	if err := os.WriteFile(ruta, []byte(`{"versio":1,"descartes":[],"farciment":"`+strings.Repeat(" ", maxDescartes)+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := n.carregaDescartes(); err == nil {
		t.Fatal("fitxer massa gran acceptat")
	}
	if err := os.WriteFile(ruta, []byte(`{"versio":1,"descartes":[],"extra":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := n.carregaDescartes(); err == nil {
		t.Fatal("camp desconegut acceptat")
	}
	if runtime.GOOS != "windows" {
		fora := filepath.Join(e.arrel, "fora-descartes.json")
		if err := os.WriteFile(fora, []byte(`{"versio":1,"descartes":[]}`), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Remove(ruta)
		if err := os.Symlink(fora, ruta); err != nil {
			t.Fatal(err)
		}
		if _, err := n.carregaDescartes(); err == nil {
			t.Fatal("enllaç simbòlic acceptat")
		}
		if err := n.registraDescart("s", "r", "claude", ""); err == nil {
			t.Fatal("escriptura sobre un enllaç")
		}
		if err := n.esborraDescart("", true); err == nil {
			t.Fatal("buidat sobre un enllaç")
		}
		if b, _ := os.ReadFile(fora); string(b) != `{"versio":1,"descartes":[]}` {
			t.Fatal("s'ha escrit a través de l'enllaç")
		}
	}
}

// desaActivitatLectura fixa l'última lectura de memòria d'un client.
func desaActivitatLectura(t *testing.T, casa, client string, quan time.Time) {
	t.Helper()
	f := fitxerActivitatJSON{Versio: versioMCP, Clients: map[string]registreActivitat{}}
	if raw, err := os.ReadFile(filepath.Join(casa, fitxerActivitatMCP)); err == nil {
		_ = json.Unmarshal(raw, &f)
		if f.Clients == nil {
			f.Clients = map[string]registreActivitat{}
		}
	}
	q := ara(quan)
	f.Clients[client] = registreActivitat{Client: client, Metode: "tools/call", Eina: "9x_memoria_llegeix", Quan: q, UltimaLecturaMemoria: q}
	if err := desaJSON(casa, fitxerActivitatMCP, f); err != nil {
		t.Fatal(err)
	}
}

func TestDiagnosticContextDoctor(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	c := e.porta("a", true)
	n, err := obreNode(e.casa("a"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	casa := e.casa("a")
	codi := func(client, projecte, clau string) diagnostic {
		t.Helper()
		d, err := n.diagnostica(client, projecte, clau)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	// 1. Cap criteri desat.
	if d := codi("claude", "", ""); d.Codi != diagNoDesat {
		t.Fatalf("buit: %+v", d)
	}
	c.ok("9x_memoria_desa", map[string]any{"clau": "criteri/tramuntana", "valor": criteri("Tramuntana", "14 dies"), "agent": "huma"})
	c.ok("9x_memoria_desa", map[string]any{"clau": "criteri/rosmarops", "valor": criteri("RosmarOps", "30 dies"), "agent": "huma"})
	if d := codi("claude", "NoExisteix", ""); d.Codi != diagNoDesat {
		t.Fatalf("projecte sense criteris: %+v", d)
	}
	// 2. L'assistent no ha llegit mai.
	if d := codi("claude", "Tramuntana", ""); d.Codi != diagSenseLect || d.UltimaLectura != "" || d.UltimaModif == "" {
		t.Fatalf("sense lectura: %+v", d)
	}
	mm, _ := (&portaMCP{n: n}).carregaMemoria()
	modif, _ := instant(mm.Entrades["criteri/tramuntana"].Actualitzat)
	// 3. Va llegir abans de l'últim canvi.
	desaActivitatLectura(t, casa, "claude", modif.Add(-time.Hour))
	if d := codi("claude", "Tramuntana", ""); d.Codi != diagAntiga || d.UltimaLectura == "" || d.UltimaModif == "" {
		t.Fatalf("versió antiga: %+v", d)
	}
	// Grok Build (client intern «cursor») no ha llegit.
	if d := codi("grok-build", "Tramuntana", ""); d.Codi != diagSenseLect || d.Assistent != "grok-build" {
		t.Fatalf("grok build: %+v", d)
	}
	// 5. Va llegir després de l'últim canvi.
	desaActivitatLectura(t, casa, "claude", modif.Add(time.Hour))
	if d := codi("claude", "Tramuntana", ""); d.Codi != diagVigent {
		t.Fatalf("vigent: %+v", d)
	}
	// 4. Dues notes al mateix projecte.
	c.ok("9x_memoria_desa", map[string]any{"clau": "criteri/tramuntana-2", "valor": criteri("tramuntana", "30 dies"), "agent": "huma"})
	d := codi("claude", "Tramuntana", "")
	if d.Codi != diagConflicte || len(d.Conflictes) != 2 {
		t.Fatalf("conflicte: %+v", d)
	}
	for _, x := range d.Conflictes {
		if !strings.HasPrefix(x.Clau, "criteri/tramuntana") {
			t.Fatalf("conflicte amb una nota d'un altre projecte: %+v", d.Conflictes)
		}
	}
	// Sense filtre de projecte, cada projecte té una o dues notes: conflicte només a Tramuntana.
	if d := codi("claude", "", ""); d.Codi != diagConflicte || len(d.Conflictes) != 2 {
		t.Fatalf("conflicte global: %+v", d)
	}
	if d := codi("claude", "RosmarOps", ""); d.Codi != diagVigent {
		t.Fatalf("RosmarOps: %+v", d)
	}
	// Una regla concreta que conviu amb una altra del mateix projecte.
	if d := codi("claude", "", "criteri/tramuntana"); d.Codi != diagConflicte || len(d.Conflictes) != 2 {
		t.Fatalf("conflicte per clau: %+v", d)
	}

	// Endpoints i proteccions d'origen.
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	code, body := cp.fes("GET", "/api/diagnostic?client=claude&projecte=Tramuntana", "", "", "same-origin", "", "")
	if code != 200 || !strings.Contains(body, `"codi":"possible_conflicte"`) || strings.Contains(body, "cursor") {
		t.Fatalf("GET diagnostic: %d %s", code, body)
	}
	if code, body := cp.fes("GET", "/api/diagnostic?client=grok-build", "", "", "same-origin", "", ""); code != 200 || !strings.Contains(body, `"codi":"sense_lectura_mcp"`) {
		t.Fatalf("GET diagnostic grok: %d %s", code, body)
	}
	for _, q := range []string{"", "?client=altre", "?client=claude&extra=1", "?client=claude&client=grok-build", "?client=claude&clau=" + strings.Repeat("a", maxClauMemoria+1)} {
		if code, body := cp.fes("GET", "/api/diagnostic"+q, "", "", "same-origin", "", ""); code != 400 {
			t.Errorf("diagnostic%s: %d %s", q, code, body)
		}
	}
	if code, _ := cp.fes("GET", "/api/diagnostic?client=claude", "mal.example", "", "", "", ""); code != 403 {
		t.Fatal("diagnostic amb Host estrany")
	}
	if code, _ := cp.fes("GET", "/api/diagnostic?client=claude", "", "http://mal.example", "cross-site", "", ""); code != 403 {
		t.Fatal("diagnostic des d'un altre origen")
	}
	if code, _ := cp.fes("POST", "/api/diagnostic", "", "http://"+cp.host, "same-origin", "application/json", "{}"); code == 200 {
		t.Fatal("POST diagnostic acceptat")
	}
}

func TestPanellProjectesDescartesDiagnosticJS(t *testing.T) {
	js, err := os.ReadFile(filepath.Join("panell", "panell.js"))
	if err != nil {
		t.Fatal(err)
	}
	html, _ := os.ReadFile(filepath.Join("panell", "index.html"))
	s := string(js)
	for _, cal := range []string{
		"Reconsidera si… (opcional)", `"Reconsider if… (optional)"`, `"Reconsiderar si… (opcional)"`,
		"Descartes i reconsideració", `"Rejected & reconsider conditions"`, `"Descartes y reconsideración"`,
		"Per què ha tornat a passar?", `"Why did this happen again?"`, `"¿Por qué ha vuelto a pasar?"`,
		`"All"`, `"Todos"`, `"No project"`, `"Sin proyecto"`, "Sense projecte",
		"/api/diagnostic?", "/api/descartes", "reconsiderar_si", "filtre-projectes",
	} {
		if !strings.Contains(s, cal) {
			t.Errorf("panell.js no conté %q", cal)
		}
	}
	if !strings.Contains(string(html), `id="f-descartes"`) {
		t.Error("index.html sense #f-descartes")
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
	}
	// Cap «Cursor» visible als textos nous.
	for _, l := range strings.Split(s, "\n") {
		if strings.Contains(l, "Cursor") && !strings.Contains(l, "cursor") {
			t.Errorf("text visible amb Cursor: %s", strings.TrimSpace(l))
		}
	}
}
