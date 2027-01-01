//go:build !js

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func getJSON(t *testing.T, o *entornOrg, path string) map[string]any {
	t.Helper()
	code, body := o.get(path)
	if code != 200 {
		t.Fatalf("GET %s: %d %s", path, code, body)
	}
	m := map[string]any{}
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("GET %s: %v %s", path, err, body)
	}
	return m
}

func llista(m map[string]any, k string) []map[string]any {
	out := []map[string]any{}
	xs, _ := m[k].([]any)
	for _, x := range xs {
		if mm, ok := x.(map[string]any); ok {
			out = append(out, mm)
		}
	}
	return out
}

func TestP2Versio(t *testing.T) {
	if versioApp != "0.06.11" {
		t.Fatalf("versioApp = %s", versioApp)
	}
}

// Core / archive: per defecte només core + arxiu_total; l'arxiu surt amb
// inclou_arxiu o amb una cerca. El tier viatja al paquet .9x complet i al panell.
func TestP2CoreArchive(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "activa", "valor": "visible", "agent": "claude"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "vella", "valor": "arxivada", "agent": "claude", "tier": "archive"})
	if c := m.codi("9x_memoria_desa", map[string]any{"clau": "x", "valor": "y", "agent": "claude", "tier": "tebi"}); c != errArguments {
		t.Fatalf("tier invàlid: %s", c)
	}
	r := m.ok("9x_memoria_llegeix", map[string]any{})
	if k := claus(r); k != "activa" || r["arxiu_total"] != float64(1) {
		t.Fatalf("lectura per defecte: %s %v", k, r["arxiu_total"])
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})); k != "activa,vella" {
		t.Fatalf("inclou_arxiu: %s", k)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"cerca": "arxivada"})); k != "vella" {
		t.Fatalf("cerca inclou arxiu: %s", k)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"prefix": "vel"})); k != "vella" {
		t.Fatalf("prefix inclou arxiu: %s", k)
	}
	r = m.ok("9x_memoria_llegeix", map[string]any{"clau": "vella"})
	if k := claus(r); k != "vella" || entrades(r)[0]["tier"] != "archive" {
		t.Fatalf("clau exacta: %s %v", k, r)
	}
	// Sobreescriure sense tier conserva l'arxiu.
	m.ok("9x_memoria_desa", map[string]any{"clau": "vella", "valor": "arxivada 2", "agent": "claude"})
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{})); k != "activa" {
		t.Fatalf("tier conservat: %s", k)
	}

	// Panell: tier visible i editable.
	pm := getJSON(t, o, "/api/memoria")
	trobat := false
	for _, n := range llista(pm, "notes") {
		if n["clau"] == "vella" && n["tier"] == "archive" {
			trobat = true
		}
	}
	if !trobat {
		t.Fatalf("panell sense tier: %v", pm)
	}
	if code, body := o.post("/api/memoria", `{"accio":"edita","clau":"activa","tier":"archive"}`); code != 200 {
		t.Fatalf("panell tier: %d %s", code, body)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{})); k != "" {
		t.Fatalf("després d'arxivar des del panell: %s", k)
	}

	// Paquet .9x complet.
	code, body := o.get("/api/organismes/exporta-complet?id=" + organismeInicial)
	if code != 200 || !strings.Contains(body, `"tier": "archive"`) {
		t.Fatalf("paquet sense tier: %d %s", code, body)
	}
	if code, body := o.post("/api/organismes/importa", body); code != 200 {
		t.Fatalf("importa paquet: %d %s", code, body)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})); k != "activa,vella" {
		t.Fatalf("tier importat: %s", k)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{})); k != "" {
		t.Fatalf("tier importat (core): %s", k)
	}
}

// Consolidació determinista: detecció de caducades, duplicades, substituïdes
// i rebutjos repetits; només canvia quan la persona aplica.
func TestP2Consolidacio(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	id := organismeInicial
	m.ok("9x_memoria_desa", map[string]any{"clau": "oferta", "valor": "caducada", "agent": "claude", "valid_until": "2020-01-01"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "a-dup", "valor": "Mateix  valor", "agent": "claude"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "b-dup", "valor": "mateix valor", "agent": "claude"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "decisio-nova", "valor": "fem servir B", "agent": "claude"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "antiga", "valor": "fem servir A", "agent": "claude", "superseded_by": "decisio-nova"})
	for i := 0; i < 2; i++ {
		if err := o.n.desaDescartesDirecte("Enviar el butlletí", ""); err != nil {
			t.Fatal(err)
		}
	}
	res := getJSON(t, o, "/api/organismes/consolidacio?id="+id)
	tipus := map[string]map[string]any{}
	for _, p := range llista(res, "propostes") {
		tipus[p["tipus"].(string)+":"+camp(p, "clau")] = p
	}
	for _, k := range []string{"caducada:oferta", "duplicada:b-dup", "substituida:antiga", "rebuig_repetit:"} {
		if _, ok := tipus[k]; !ok {
			t.Fatalf("falta proposta %s: %v", k, res)
		}
	}
	// No ha canviat res.
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{"inclou_arxiu": true})); !strings.Contains(k, "oferta") {
		t.Fatalf("consolidació ha mutat: %s", k)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{})); strings.Contains(k, "oferta") == false {
		t.Fatalf("oferta hauria de seguir a core: %s", k)
	}

	pid := tipus["caducada:oferta"]["id"].(string)
	if code, body := o.post("/api/organismes/consolidacio/aplica", `{"id":"`+id+`","proposta":"`+pid+`","accio":"aplica"}`); code != 200 {
		t.Fatalf("aplica: %d %s", code, body)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{})); strings.Contains(k, "oferta") {
		t.Fatalf("oferta no arxivada: %s", k)
	}
	pid = tipus["duplicada:b-dup"]["id"].(string)
	if code, body := o.post("/api/organismes/consolidacio/aplica", `{"id":"`+id+`","proposta":"`+pid+`","accio":"descarta"}`); code != 200 || strings.Contains(body, pid) {
		t.Fatalf("descarta: %d %s", code, body)
	}
	if k := claus(m.ok("9x_memoria_llegeix", map[string]any{})); !strings.Contains(k, "b-dup") {
		t.Fatalf("descartar no ha de canviar: %s", k)
	}
	pid = tipus["rebuig_repetit:"]["id"].(string)
	if code, body := o.post("/api/organismes/consolidacio/aplica", `{"id":"`+id+`","proposta":"`+pid+`","accio":"aplica"}`); code != 200 {
		t.Fatalf("aplica regla: %d %s", code, body)
	}
	r := m.ok("9x_memoria_llegeix", map[string]any{})
	raw, _ := json.Marshal(r["regles_humanes"])
	if !strings.Contains(string(raw), "Do not repeat this rejected proposal: Enviar el butllet") {
		t.Fatalf("regla des de rebutjos: %s", raw)
	}
	if code, _ := o.post("/api/organismes/consolidacio/aplica", `{"id":"`+id+`","proposta":"`+pid+`","accio":"aplica"}`); code != 404 {
		t.Fatalf("proposta ja aplicada: %d", code)
	}
}

func camp(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

func (n *node) desaDescartesDirecte(resum, cond string) error {
	f, err := n.carregaDescartes()
	if err != nil {
		return err
	}
	f.Descartes = append(f.Descartes, descart{ID: idReglaNou(), Resum: resum, Quan: ara(n.ara()), ReconsiderarSi: cond})
	return n.desaDescartes(f)
}

// Coverage Ledger: decisions registrades amb la regla exacta, API de lectura,
// fitxer 0600 i sense secrets.
func TestP2CoverageLedger(t *testing.T) {
	o := nouEntornOrg(t)
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "fixa", "valor": "v1", "agent": "claude"})
	if code, body := o.post("/api/memoria", `{"accio":"edita","clau":"fixa","nomes_lectura":true}`); code != 200 {
		t.Fatalf("nomes lectura: %d %s", code, body)
	}
	m.codi("9x_memoria_desa", map[string]any{"clau": "fixa", "valor": "v2", "agent": "grok"})
	m.codi("9x_memoria_desa", map[string]any{"clau": "tok", "valor": "ghp_" + strings.Repeat("a", 36), "agent": "grok"})
	m.ok("9x_intent_reclama", map[string]any{"recurs": "r", "agent": "claude", "proposit": "p"})
	m.ok("9x_intent_reclama", map[string]any{"recurs": "r", "agent": "grok", "proposit": "p"})
	m.ok("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "enviar", "resum": "resum", "evidencies": []string{"preu comprovat"}})
	if code, body := o.post("/api/organismes/estat", `{"id":"`+organismeInicial+`","estat":"hibernat"}`); code != 200 {
		t.Fatalf("hiberna: %d %s", code, body)
	}
	m.codi("9x_memoria_desa", map[string]any{"clau": "z", "valor": "z", "agent": "claude"})

	res := getJSON(t, o, "/api/harness-decisions?limit=50")
	regles := map[string]bool{}
	for _, d := range llista(res, "decisions") {
		regles[camp(d, "regla")] = true
		if camp(d, "quan") == "" || camp(d, "organisme_id") != organismeInicial {
			t.Errorf("decisió incompleta: %v", d)
		}
	}
	for _, r := range []string{reglaOK, reglaReadOnly, reglaSecret, reglaLeaseConflicte, reglaAprovacioHumana, reglaOrgHibernat} {
		if !regles[r] {
			t.Errorf("falta regla %s al ledger: %v", r, regles)
		}
	}
	raw, _ := json.Marshal(res)
	if strings.Contains(string(raw), "ghp_") {
		t.Fatalf("secret al ledger: %s", raw)
	}
	fi, err := os.Lstat(filepath.Join(o.casa, fitxerHarness))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos ledger: %v %v", fi, err)
	}
	if code, _ := o.get("/api/harness-decisions?organisme=../x"); code != 400 {
		t.Fatalf("organisme invàlid: %d", code)
	}
	if code, _ := o.get("/api/harness-decisions?limit=0"); code != 400 {
		t.Fatalf("limit invàlid: %d", code)
	}
	// Filtre per organisme.
	if n := len(llista(getJSON(t, o, "/api/harness-decisions?organisme=altre"), "decisions")); n != 0 {
		t.Fatalf("filtre organisme: %d", n)
	}
}

// Historial de versions de regles humanes: editar i esborrar desen Abans/Ara.
func TestP2HistorialRegles(t *testing.T) {
	o := nouEntornOrg(t)
	v := llegeixVistaOrg(t, func() string { _, b := o.get("/api/organismes"); return b }())
	var rid string
	for _, org := range v.Organismes {
		if org.ID == organismeInicial && len(org.ReglesHumanes) > 0 {
			rid = org.ReglesHumanes[0].ID
		}
	}
	if rid == "" {
		t.Fatal("sense regles de sèrie")
	}
	if code, body := o.post("/api/organismes/regles", `{"organisme":"`+organismeInicial+`","accio":"edita","id":"`+rid+`","regla":"Ask me before changing anything saved."}`); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	if code, body := o.post("/api/organismes/regles", `{"organisme":"`+organismeInicial+`","accio":"esborra","id":"`+rid+`"}`); code != 200 {
		t.Fatalf("esborra: %d %s", code, body)
	}
	res := getJSON(t, o, "/api/organismes/regles-historial?organisme="+organismeInicial)
	cs := llista(res, "canvis")
	if len(cs) != 2 || cs[0]["accio"] != "esborrada" || cs[1]["accio"] != "editada" {
		t.Fatalf("historial: %v", res)
	}
	ara1, _ := cs[1]["ara"].(map[string]any)
	if camp(ara1, "regla") != "Ask me before changing anything saved." || cs[0]["ara"] != nil {
		t.Fatalf("abans/ara: %v", cs)
	}
	abans, _ := cs[1]["abans"].(map[string]any)
	if !strings.Contains(camp(abans, "regla"), "Before changing") {
		t.Fatalf("abans: %v", abans)
	}
	fi, err := os.Lstat(filepath.Join(o.casa, fitxerReglesHist))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos historial: %v", err)
	}
}

// Project / Client Guardian: contradiccions amb decisions actives, evidència
// requerida i eines permeses; la governança viatja a la plantilla .9x.
func TestP2ProjectGuardian(t *testing.T) {
	o := nouEntornOrg(t)
	pg := creaOrg(t, o, "project-guardian")
	m := o.e.porta("b", true)
	m.ok("9x_memoria_desa", map[string]any{"clau": "projecte/preu", "valor": "1200 EUR", "agent": "claude"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "projecte/preu", "valor": "1200  eur", "agent": "claude"})
	r, isErr, raw := m.crida("9x_memoria_desa", map[string]any{"clau": "projecte/preu", "valor": "900 EUR", "agent": "grok"})
	if !isErr || r["error"] != errContradiccio || r["valor_actual"] != "1200  eur" {
		t.Fatalf("contradicció: %s", raw)
	}
	if k := entrades(m.ok("9x_memoria_llegeix", map[string]any{"clau": "projecte/preu"})); len(k) != 1 || k[0]["valor"] != "1200  eur" {
		t.Fatalf("valor canviat malgrat la contradicció: %v", k)
	}
	m.ok("9x_memoria_desa", map[string]any{"clau": "projecte/preu", "valor": "900 EUR", "agent": "grok", "superseded_by": "projecte/preu-nou"})
	// Claus que no són decisions es poden canviar.
	m.ok("9x_memoria_desa", map[string]any{"clau": "notes", "valor": "a", "agent": "claude"})
	m.ok("9x_memoria_desa", map[string]any{"clau": "notes", "valor": "b", "agent": "claude"})
	// L'organisme inicial no vigila contradiccions.
	m.ok("9x_memoria_desa", map[string]any{"clau": "preu", "valor": "1", "agent": "claude", "organisme": organismeInicial})
	m.ok("9x_memoria_desa", map[string]any{"clau": "preu", "valor": "2", "agent": "claude", "organisme": organismeInicial})

	led := getJSON(t, o, "/api/harness-decisions?organisme="+pg)
	ok := false
	for _, d := range llista(led, "decisions") {
		if d["regla"] == reglaGuardian {
			ok = true
		}
	}
	if !ok {
		t.Fatalf("guardian_contradiccio no registrat: %v", led)
	}

	// Governança explícita: evidència requerida i eines permeses.
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	opg := trobaOrganisme(reg, pg)
	opg.Governanca = &governancaOrganisme{RequereixEvidencia: true, EinesPermeses: []string{"9x_memoria_llegeix", "9x_accio_proposa"}, VigilaContradiccions: punterBool(true)}
	if err := o.n.desaOrganismes(reg); err != nil {
		t.Fatal(err)
	}
	if c := m.codi("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "enviar", "resum": "r", "organisme": pg}); c != errEvidenciaRequerida {
		t.Fatalf("evidència requerida: %s", c)
	}
	m.ok("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "enviar", "resum": "r", "organisme": pg, "evidencies": []string{"preu comprovat"}})
	if c := m.codi("9x_memoria_desa", map[string]any{"clau": "x", "valor": "y", "agent": "claude", "organisme": pg}); c != errEinaNoPermesa {
		t.Fatalf("eina no permesa: %s", c)
	}
	m.ok("9x_memoria_llegeix", map[string]any{"organisme": pg})
	led = getJSON(t, o, "/api/harness-decisions?organisme="+pg)
	vistes := map[string]bool{}
	for _, d := range llista(led, "decisions") {
		vistes[camp(d, "regla")] = true
	}
	if !vistes[reglaEinaNoPermesa] || !vistes[reglaEvidencia] {
		t.Fatalf("ledger política: %v", vistes)
	}

	// Plantilla .9x amb governança, i importació.
	code, body := o.get("/api/organismes/exporta?id=" + pg)
	if code != 200 || !strings.Contains(body, `"requereix_evidencia": true`) {
		t.Fatalf("plantilla sense governança: %d %s", code, body)
	}
	if code, body := o.post("/api/organismes/importa", body); code != 200 {
		t.Fatalf("importa plantilla: %d %s", code, body)
	}
	reg, _ = o.n.carregaOrganismes()
	imp := trobaOrganisme(reg, reg.ActiuID)
	if imp.Governanca == nil || !imp.Governanca.RequereixEvidencia {
		t.Fatalf("governança no importada: %+v", imp.Governanca)
	}
	// Plantilla amb eina desconeguda: refusada.
	dolenta := strings.Replace(body, `"9x_accio_proposa"`, `"9x_esborra_tot"`, 1)
	if code, _ := o.post("/api/organismes/importa", dolenta); code == 200 {
		t.Fatal("governança amb eina desconeguda acceptada")
	}
}

// Personal Sentinel: bloqueja propostes de còpia amb secrets dins de fitxers
// de text i respecta la pausa del sentinella.
func TestP2PersonalSentinel(t *testing.T) {
	o := nouEntornOrg(t)
	ps := creaOrg(t, o, "personal-sentinel")
	e := o.e
	origen, desti := filepath.Join(e.arrel, "documents"), filepath.Join(e.arrel, "copia")
	for _, d := range []string{origen, desti} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	e.activaFill(t)
	e.ok("vigila", "--casa", e.casa("b"), "--origen", origen, "--desti", desti)
	escriuT(t, filepath.Join(origen, "config.txt"), "desplegament\ntoken: ghp_"+strings.Repeat("b", 36)+"\n")
	r := e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if fx := fitxersDe(r); fx != nil && fx["proposta"] != nil {
		t.Fatalf("proposta amb secret: %v", r)
	}
	tf, _ := o.n.carregaFitxers()
	if tf.Proposta != nil {
		t.Fatalf("proposta desada amb secret: %+v", tf.Proposta)
	}
	led := getJSON(t, o, "/api/harness-decisions?organisme="+ps)
	ok := false
	for _, d := range llista(led, "decisions") {
		if d["regla"] == reglaSecret && d["eina"] == "fitxers_locals" {
			ok = true
		}
		if strings.Contains(camp(d, "detall"), "ghp_") {
			t.Fatal("secret al ledger")
		}
	}
	if !ok {
		t.Fatalf("alerta secret_detectat: %v", led)
	}

	// Fitxer net: es proposa.
	if err := os.Remove(filepath.Join(origen, "config.txt")); err != nil {
		t.Fatal(err)
	}
	escriuT(t, filepath.Join(origen, "notes.txt"), "notes netes")
	// Sentinella pausat: cap proposta.
	if code, body := o.post("/api/organismes/estat", `{"id":"`+ps+`","estat":"pausat"}`); code != 200 {
		t.Fatalf("pausa: %d %s", code, body)
	}
	e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if tf, _ := o.n.carregaFitxers(); tf.Proposta != nil {
		t.Fatalf("proposta amb sentinella pausat: %+v", tf.Proposta)
	}
	if code, body := o.post("/api/organismes/estat", `{"id":"`+ps+`","estat":"actiu"}`); code != 200 {
		t.Fatalf("activa: %d %s", code, body)
	}
	e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if tf, _ := o.n.carregaFitxers(); tf.Proposta == nil {
		t.Fatal("el fitxer net hauria de proposar-se")
	}
}
