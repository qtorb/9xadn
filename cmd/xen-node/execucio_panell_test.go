//go:build !js

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestVersioApp0044(t *testing.T) {
	if versioApp != "0.04.8" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.04.8 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
}

func TestPanellDiffIPreview(t *testing.T) {
	e := nouEntornTierB(t, formatAdsNegatives)
	e.creaNota(t, "client/abast", "fase 1", true)
	ent := e.nota(t, "client/abast")
	out := e.mcp.ok("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "actualitza", "resum": "el model diu una altra cosa", "organisme": e.id,
		"execucio": map[string]any{"accio": "nota", "parametres": map[string]any{
			"clau": "client/abast", "valor_nou": "fase 2 <script>alert(1)</script>", "versio_base": ent.Versio, "sha256_base": ent.SHA256,
		}},
	})
	sol := out["solicitud"].(string)

	code, body := e.get("/api/estat")
	if code != 200 {
		t.Fatalf("estat: %d %s", code, body)
	}
	var est map[string]any
	if err := json.Unmarshal([]byte(body), &est); err != nil {
		t.Fatal(err)
	}
	mcp, _ := est["mcp"].(map[string]any)
	pend, _ := mcp["propostes_pendents"].([]any)
	if len(pend) == 0 {
		t.Fatalf("sense proposta pendent: %s", body)
	}
	p0, _ := pend[0].(map[string]any)
	ex, _ := p0["execucio"].(map[string]any)
	if ex == nil {
		t.Fatalf("el panell ha de veure execucio: %s", body)
	}
	diff, _ := ex["diff"].(map[string]any)
	if diff == nil || diff["clau"] != "client/abast" || diff["ara"] != "fase 1" || diff["despres"] != "fase 2 <script>alert(1)</script>" {
		t.Fatalf("diff del motor: %v", ex)
	}
	if diff["canviada"] != false {
		t.Fatalf("la nota encara no ha canviat: %v", diff)
	}
	curt, _ := ex["sha256_curt"].(string)
	sha, _ := ex["sha256"].(string)
	if len(curt) != 12 || !strings.HasPrefix(sha, curt) {
		t.Fatalf("sha256 curt: %v", ex)
	}
	if strings.Contains(body, "el model diu una altra cosa") && diff["despres"] == "el model diu una altra cosa" {
		t.Fatal("el diff no pot sortir del resum de la IA")
	}

	st := e.mcp.ok("9x_accio_estat", map[string]any{"solicitud": sol})
	blob, _ := json.Marshal(st["execucio"])
	if strings.Contains(string(blob), `"diff"`) || strings.Contains(string(blob), "fase 2") || strings.Contains(string(blob), "<script>") {
		t.Fatalf("9x_accio_estat no ha de portar el diff ni el valor nou: %s", blob)
	}

	code, body = e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, `"estat":"feta"`) || !strings.Contains(body, `"clau":"client/abast"`) {
		t.Fatalf("aprova: %d %s", code, body)
	}
	if e.nota(t, "client/abast").Valor != "fase 2 <script>alert(1)</script>" {
		t.Fatal("la nota no s'ha actualitzat amb el valor canònic")
	}

	files := make([]map[string]any, 6)
	for i := range files {
		files[i] = map[string]any{"campaign": "Brand", "ad_group": "Core", "keyword": "k" + string(rune('a'+i)), "criterion_type": "Negative", "match_type": "Exact"}
	}
	out = e.mcp.ok("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "exporta", "resum": "csv", "organisme": e.id,
		"execucio": map[string]any{"accio": "exp", "parametres": map[string]any{"files": files}},
	})
	sol = out["solicitud"].(string)
	code, body = e.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"preview"`) || !strings.Contains(body, `"files_total":6`) {
		t.Fatalf("preview: %d %s", code, body)
	}
	if err := json.Unmarshal([]byte(body), &est); err != nil {
		t.Fatal(err)
	}
	mcp, _ = est["mcp"].(map[string]any)
	pend, _ = mcp["propostes_pendents"].([]any)
	p0, _ = pend[0].(map[string]any)
	ex, _ = p0["execucio"].(map[string]any)
	prev, _ := ex["preview"].(map[string]any)
	rows, _ := prev["files"].([]any)
	if prev["format"] != formatAdsNegatives || int(prev["files_total"].(float64)) != 6 || len(rows) != 5 {
		t.Fatalf("preview files: %v", prev)
	}

	code, body = e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, `"estat":"feta"`) || !strings.Contains(body, `"fitxer":"exports/`) || !strings.Contains(body, `"fitxer_complet"`) {
		t.Fatalf("exporta: %d %s", code, body)
	}
}

func TestPanellDiffObsoletaSiNotaCanvia(t *testing.T) {
	e := nouEntornTierB(t, formatJSONEvidencia)
	e.creaNota(t, "n", "abans", false)
	ent := e.nota(t, "n")
	e.mcp.ok("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "canvi", "resum": "x", "organisme": e.id,
		"execucio": map[string]any{"accio": "nota", "parametres": map[string]any{
			"clau": "n", "valor_nou": "despres", "versio_base": ent.Versio, "sha256_base": ent.SHA256,
		}},
	})
	if code, body := e.post("/api/memoria", `{"accio":"edita","clau":"n","valor":"mentrestant"}`); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	_, body := e.get("/api/estat")
	if !strings.Contains(body, `"canviada":true`) || !strings.Contains(body, `"ara":"mentrestant"`) || !strings.Contains(body, `"despres":"despres"`) {
		t.Fatalf("diff amb nota canviada: %s", body)
	}
}

func TestActivacioExecucioPanell(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/organismes")
	if code != 200 || strings.Contains(body, `"dominis_autoritzats"`) {
		t.Fatalf("un organisme sense execucio no ha de declarar capacitats: %d %s", code, body)
	}
	code, resp := o.post("/api/organismes/importa", plantillaTierB("AmbExec", formatJSONEvidencia))
	if code != 200 {
		t.Fatalf("importa: %d %s", code, resp)
	}
	v := llegeixVistaOrg(t, resp)
	code, body = o.get("/api/organismes")
	if code != 200 || !strings.Contains(body, `"execucio"`) || strings.Contains(body, `"execucio_actives":{"`+v.ID+`":true}`) {
		t.Fatalf("import inactiu: %s", body)
	}
	if code, body := o.post("/api/organismes/execucio", `{"id":"`+v.ID+`","actives":true}`); code != 200 {
		t.Fatalf("activar: %d %s", code, body)
	}
	if !o.n.execucioActiva(v.ID) {
		t.Fatal("havia d'estar activa")
	}
	if code, body := o.post("/api/organismes/execucio", `{"id":"`+v.ID+`","actives":false}`); code != 200 || o.n.execucioActiva(v.ID) {
		t.Fatalf("desactivar: %d %s", code, body)
	}
	_, pag := o.get("/nou/app.js")
	for _, cal := range []string{"execact", "execlater", "execsw", "detallExec", "home.badgeNote", "copiacami"} {
		if !strings.Contains(pag, cal) {
			t.Errorf("app.js no té %s", cal)
		}
	}
	_, txt := o.get("/nou/textos.js")
	for _, cal := range []string{"'home.activate'", "'home.later'", "'set.exec'", "Apply to note", "Aplica a la nota", "Aplicar a la nota"} {
		if !strings.Contains(txt, cal) {
			t.Errorf("textos.js no té %s", cal)
		}
	}
}

func TestPanellEscapaAlMotorNoAlHTML(t *testing.T) {
	raw, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if strings.Contains(s, "innerHTML") || strings.Contains(s, "insertAdjacentHTML") {
		t.Fatal("el panell no pot injectar HTML")
	}
	if !strings.Contains(s, "ex.diff.despres") || !strings.Contains(s, "ex.diff.ara") {
		t.Fatal("el panell ha de pintar el diff del motor")
	}
}
