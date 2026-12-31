//go:build !js

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func plantillaTierB(nom, format string) string {
	if format == "" {
		format = formatJSONEvidencia
	}
	return `{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"` + nom + `","missio":"","plantilla_origen":"imported","regles_humanes":[{"regla":"No canviïs el preu sense evidència"}],"execucio":{"versio":1,"dominis_autoritzats":["audit.test"],"comprovacions":[],"accions":[{"id":"nota","tipus":"aplica_nota"},{"id":"exp","tipus":"exporta_artefacte","format":"` + format + `"}]}}}`
}

func shaNota(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

type entornTierB struct {
	*entornOrg
	mcp *mcpClient
	id  string
}

func nouEntornTierB(t *testing.T, format string) *entornTierB {
	t.Helper()
	o := nouEntornOrg(t)
	code, resp := o.post("/api/organismes/importa", plantillaTierB("TierB-"+format, format))
	if code != 200 {
		t.Fatalf("importa: %d %s", code, resp)
	}
	v := llegeixVistaOrg(t, resp)
	if code, body := o.post("/api/organismes/execucio", `{"id":"`+v.ID+`","actives":true}`); code != 200 {
		t.Fatalf("activar: %d %s", code, body)
	}
	if code, body := o.post("/api/organismes/actiu", `{"id":"`+v.ID+`"}`); code != 200 {
		t.Fatalf("actiu: %d %s", code, body)
	}
	c := &mcpClient{t: t, p: &portaMCP{n: o.n, bustia: o.e.bustia}, n: o.n}
	return &entornTierB{entornOrg: o, mcp: c, id: v.ID}
}

func (e *entornTierB) creaNota(t *testing.T, clau, valor string, nomes bool) {
	t.Helper()
	nl := "false"
	if nomes {
		nl = "true"
	}
	code, body := e.post("/api/memoria", `{"accio":"crea","clau":"`+clau+`","valor":"`+valor+`","nomes_lectura":`+nl+`}`)
	if code != 200 {
		t.Fatalf("crea nota: %d %s", code, body)
	}
}

func (e *entornTierB) nota(t *testing.T, clau string) entradaMemoria {
	t.Helper()
	p := &portaMCP{n: e.n, ambit: e.id}
	m, err := p.carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	ent, ok := m.Entrades[clau]
	if !ok {
		t.Fatalf("nota %s absent", clau)
	}
	return ent
}

func TestProposaSenseExecucioCompatible(t *testing.T) {
	e := nouEntornTierB(t, formatJSONEvidencia)
	p := e.mcp.ok("9x_accio_proposa", map[string]any{"agent": "grok", "accio": "obrir_pr", "resum": "proposta classica", "organisme": e.id})
	if p["estat"] != "pendent_aprovacio" {
		t.Fatalf("proposta: %v", p)
	}
	if _, ok := p["execucio"]; ok {
		t.Fatalf("sense execucio no ha de tornar el camp: %v", p)
	}
	raw, err := os.ReadFile(filepath.Join(e.casa, fitxerMCP))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"payload"`) || strings.Contains(string(raw), `"sha256"`) {
		t.Fatalf("mcp-porta.json no ha de desar la càrrega: %s", raw)
	}
	if _, err := os.Stat(filepath.Join(e.casa, fitxerExecucions)); err == nil {
		t.Fatal("sense execucio no s'ha d'escriure execucions.json")
	}
}

func TestProposaExecucioRefusos(t *testing.T) {
	e := nouEntornTierB(t, formatJSONEvidencia)
	e.creaNota(t, "client/preu", "1000 eur", true)
	ent := e.nota(t, "client/preu")
	params := map[string]any{"clau": "client/preu", "valor_nou": "1100 eur", "versio_base": ent.Versio, "sha256_base": ent.SHA256}

	if code, body := e.post("/api/organismes/execucio", `{"id":"`+e.id+`","actives":false}`); code != 200 {
		t.Fatalf("desactivar: %d %s", code, body)
	}
	if codi := e.mcp.codi("9x_accio_proposa", map[string]any{"agent": "grok", "accio": "canvi", "resum": "pujar preu", "organisme": e.id, "execucio": map[string]any{"accio": "nota", "parametres": params}}); codi != errCapacitatsInactives {
		t.Fatalf("inactiva: %s", codi)
	}
	if code, body := e.post("/api/organismes/execucio", `{"id":"`+e.id+`","actives":true}`); code != 200 {
		t.Fatalf("reactivar: %d %s", code, body)
	}

	if err := e.n.canviaEstatOrganisme(e.id, estatOrgPausat); err != nil {
		t.Fatal(err)
	}
	if codi := e.mcp.codi("9x_accio_proposa", map[string]any{"agent": "grok", "accio": "canvi", "resum": "pujar preu", "organisme": e.id, "execucio": map[string]any{"accio": "nota", "parametres": params}}); codi != errOrganismeAturat {
		t.Fatalf("pausat: %s", codi)
	}
	if err := e.n.canviaEstatOrganisme(e.id, estatOrgActiu); err != nil {
		t.Fatal(err)
	}

	e.e.ok("aprova", "--casa", e.casa, "--bustia", e.e.bustia, "--decisio", "atura_tot")
	if codi := e.mcp.codi("9x_accio_proposa", map[string]any{"agent": "grok", "accio": "canvi", "resum": "pujar preu", "organisme": e.id, "execucio": map[string]any{"accio": "nota", "parametres": params}}); codi != errAturat {
		t.Fatalf("atura tot: %s", codi)
	}
	e.e.ok("repren", "--casa", e.casa, "--bustia", e.e.bustia)

	if codi := e.mcp.codi("9x_accio_proposa", map[string]any{"agent": "grok", "accio": "canvi", "resum": "pujar preu", "organisme": e.id, "execucio": map[string]any{"accio": "no-existeix", "parametres": params}}); codi != errAccioExec {
		t.Fatalf("accio desconeguda: %s", codi)
	}
	dolent := map[string]any{"clau": "client/preu", "valor_nou": "1100 eur", "versio_base": ent.Versio, "sha256_base": ent.SHA256, "extra": 1}
	if codi := e.mcp.codi("9x_accio_proposa", map[string]any{"agent": "grok", "accio": "canvi", "resum": "pujar preu", "organisme": e.id, "execucio": map[string]any{"accio": "nota", "parametres": dolent}}); codi != errArguments {
		t.Fatalf("camp desconegut: %s", codi)
	}
	secret := map[string]any{"clau": "client/preu", "valor_nou": "token " + "sk-" + "abcdef123456" + "ABCD", "versio_base": ent.Versio, "sha256_base": ent.SHA256}
	if codi := e.mcp.codi("9x_accio_proposa", map[string]any{"agent": "grok", "accio": "canvi", "resum": "pujar preu", "organisme": e.id, "execucio": map[string]any{"accio": "nota", "parametres": secret}}); codi != errSecret {
		t.Fatalf("secret: %s", codi)
	}
}

func TestAplicaNotaNomesLecturaIHistorial(t *testing.T) {
	e := nouEntornTierB(t, formatJSONEvidencia)
	e.creaNota(t, "client/abast", "fase 1", true)
	ent := e.nota(t, "client/abast")
	if !ent.NomesLectura {
		t.Fatal("la nota havia de ser nomes_lectura")
	}
	out := e.mcp.ok("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "actualitza abast", "resum": "passar a fase 2", "organisme": e.id,
		"execucio": map[string]any{"accio": "nota", "parametres": map[string]any{
			"clau": "client/abast", "valor_nou": "fase 2", "versio_base": ent.Versio, "sha256_base": ent.SHA256,
		}},
	})
	ex, _ := out["execucio"].(map[string]any)
	if ex == nil || ex["tipus"] != tipusAplicaNota || ex["sha256"] == "" || ex["resum_efecte"] == "" {
		t.Fatalf("resposta proposa: %v", out)
	}
	sol := out["solicitud"].(string)

	rawPorta, _ := os.ReadFile(filepath.Join(e.casa, fitxerMCP))
	if strings.Contains(string(rawPorta), `"payload"`) || strings.Contains(string(rawPorta), `"valor_nou"`) || strings.Contains(string(rawPorta), `"sha256"`) {
		t.Fatalf("mcp-porta.json no ha de portar la càrrega d'execució: %s", rawPorta)
	}
	fi, err := os.Lstat(filepath.Join(e.casa, fitxerExecucions))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos execucions.json: %v", fi.Mode())
	}

	code, body := e.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"resum_efecte"`) || !strings.Contains(body, `"parametres"`) {
		t.Fatalf("el panell ha de veure metadades d'execucio: %d %s", code, body)
	}

	code, body = e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, `"estat":"feta"`) {
		t.Fatalf("aprova: %d %s", code, body)
	}
	nova := e.nota(t, "client/abast")
	if nova.Valor != "fase 2" || !nova.NomesLectura || nova.Autor != autorHuma || nova.ViaAprovacio != sol || nova.Versio != ent.Versio+1 {
		t.Fatalf("nota després d'aplicar: %+v", nova)
	}
	hist, err := e.n.carregaHistorial()
	if err != nil {
		t.Fatal(err)
	}
	trobat := false
	for _, v := range hist.Entrades {
		if v.Clau == "client/abast" && v.Valor == "fase 1" {
			trobat = true
		}
	}
	if !trobat {
		t.Fatal("manca la versió anterior a l'historial")
	}
	reg, err := e.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	org := trobaOrganisme(reg, e.id)
	if org == nil || len(org.ReglesHumanes) != 1 || org.ReglesHumanes[0].Regla != "No canviïs el preu sense evidència" {
		t.Fatalf("regles_humanes tocades: %+v", org)
	}

	st := e.mcp.ok("9x_accio_estat", map[string]any{"solicitud": sol})
	ex2, _ := st["execucio"].(map[string]any)
	if ex2 == nil || ex2["estat"] != estatFeta {
		t.Fatalf("estat execucio: %v", st)
	}
	blob, _ := json.Marshal(ex2)
	if strings.Contains(string(blob), "fase 2") {
		t.Fatalf("9x_accio_estat no ha de tornar el contingut: %s", blob)
	}

	code, body = e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, `"estat":"feta"`) {
		t.Fatalf("doble aprova: %d %s", code, body)
	}
	if e.nota(t, "client/abast").Versio != nova.Versio {
		t.Fatal("la doble aprovació ha tornat a escriure")
	}
}

func TestAplicaNotaObsoletaSecretIGuardian(t *testing.T) {
	e := nouEntornTierB(t, formatJSONEvidencia)
	e.creaNota(t, "nota/lliure", "v1", false)
	ent := e.nota(t, "nota/lliure")
	out := e.mcp.ok("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "canvi", "resum": "actualitza", "organisme": e.id,
		"execucio": map[string]any{"accio": "nota", "parametres": map[string]any{
			"clau": "nota/lliure", "valor_nou": "v2", "versio_base": ent.Versio, "sha256_base": ent.SHA256,
		}},
	})
	sol := out["solicitud"].(string)
	if code, body := e.post("/api/memoria", `{"accio":"edita","clau":"nota/lliure","valor":"v1-canviada","nomes_lectura":false}`); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	code, body := e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, `"estat":"obsoleta"`) {
		t.Fatalf("obsoleta: %d %s", code, body)
	}
	if e.nota(t, "nota/lliure").Valor != "v1-canviada" {
		t.Fatal("obsoleta no pot escriure")
	}

	e.creaNota(t, "client/preu", "1000 eur", false)
	preu := e.nota(t, "client/preu")
	reg, _ := e.n.carregaOrganismes()
	org := trobaOrganisme(reg, e.id)
	org.Governanca = &governancaOrganisme{VigilaContradiccions: punterBool(true)}
	if err := e.n.desaOrganismes(reg); err != nil {
		t.Fatal(err)
	}
	out = e.mcp.ok("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "canvi preu", "resum": "nou preu", "organisme": e.id,
		"execucio": map[string]any{"accio": "nota", "parametres": map[string]any{
			"clau": "client/preu", "valor_nou": "1500 eur", "versio_base": preu.Versio, "sha256_base": preu.SHA256,
		}},
	})
	code, body = e.post("/api/aprova", `{"solicitud":"`+out["solicitud"].(string)+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, `"error":"contradiccio_detectada"`) {
		t.Fatalf("guardian: %d %s", code, body)
	}
	if e.nota(t, "client/preu").Valor != "1000 eur" {
		t.Fatal("guardian no pot escriure")
	}

	e.creaNota(t, "nota/lliure2", "base", false)
	ent2 := e.nota(t, "nota/lliure2")
	out = e.mcp.ok("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "canvi", "resum": "filtre tardà", "organisme": e.id,
		"execucio": map[string]any{"accio": "nota", "parametres": map[string]any{
			"clau": "nota/lliure2", "valor_nou": "net", "versio_base": ent2.Versio, "sha256_base": ent2.SHA256,
		}},
	})
	sol = out["solicitud"].(string)
	f, err := e.n.carregaExecucions()
	if err != nil {
		t.Fatal(err)
	}
	secretPayload, err := jsonCanonic([]byte(`{"clau":"nota/lliure2","sha256_base":"` + ent2.SHA256 + `","valor_nou":"token ` + `sk-` + `abcdef123456` + `ABCD","versio_base":` + jsonNumber(ent2.Versio) + `}`))
	if err != nil {
		t.Fatal(err)
	}
	f.Execucions[sol].Payload = secretPayload
	f.Execucions[sol].SHA256 = sha256Hex(secretPayload)
	if err := e.n.desaExecucions(f); err != nil {
		t.Fatal(err)
	}
	code, body = e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, errSecret) {
		t.Fatalf("secret en execució: %d %s", code, body)
	}
	if e.nota(t, "nota/lliure2").Valor != "base" {
		t.Fatal("secret no pot escriure")
	}
}

func jsonNumber(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestAprovaRefusosITamper(t *testing.T) {
	e := nouEntornTierB(t, formatJSONEvidencia)
	e.creaNota(t, "n", "a", false)
	ent := e.nota(t, "n")
	prop := func() string {
		out := e.mcp.ok("9x_accio_proposa", map[string]any{
			"agent": "grok", "accio": "canvi", "resum": "actualitza", "organisme": e.id,
			"execucio": map[string]any{"accio": "nota", "parametres": map[string]any{
				"clau": "n", "valor_nou": "b", "versio_base": e.nota(t, "n").Versio, "sha256_base": e.nota(t, "n").SHA256,
			}},
		})
		return out["solicitud"].(string)
	}

	sol := prop()
	if code, body := e.post("/api/organismes/execucio", `{"id":"`+e.id+`","actives":false}`); code != 200 {
		t.Fatalf("desactivar: %d %s", code, body)
	}
	code, body := e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, errCapacitatsInactives) {
		t.Fatalf("aprova inactiva: %d %s", code, body)
	}
	if e.nota(t, "n").Valor != "a" {
		t.Fatal("no havia d'escriure")
	}
	if code, body := e.post("/api/organismes/execucio", `{"id":"`+e.id+`","actives":true}`); code != 200 {
		t.Fatalf("activar: %d %s", code, body)
	}

	sol = prop()
	if err := e.n.canviaEstatOrganisme(e.id, estatOrgPausat); err != nil {
		t.Fatal(err)
	}
	code, body = e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, errOrganismeAturat) {
		t.Fatalf("aprova pausat: %d %s", code, body)
	}
	if err := e.n.canviaEstatOrganisme(e.id, estatOrgActiu); err != nil {
		t.Fatal(err)
	}

	sol = prop()
	f, err := e.n.carregaExecucions()
	if err != nil {
		t.Fatal(err)
	}
	f.Execucions[sol].Payload = json.RawMessage(`{"clau":"n","sha256_base":"` + ent.SHA256 + `","valor_nou":"hack","versio_base":1}`)
	if err := e.n.desaExecucions(f); err != nil {
		t.Fatal(err)
	}
	code, body = e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 || !strings.Contains(body, "sha256_no_coincideix") {
		t.Fatalf("tamper: %d %s", code, body)
	}
	if e.nota(t, "n").Valor != "a" {
		t.Fatal("tamper no pot escriure")
	}

	sol = prop()
	e.e.ok("aprova", "--casa", e.casa, "--bustia", e.e.bustia, "--solicitud", sol, "--decisio", "aprova")
	e.e.ok("aprova", "--casa", e.casa, "--bustia", e.e.bustia, "--decisio", "atura_tot")
	vista := e.n.executaAccioAprovada(t.Context(), e.e.bustia, sol)
	if vista == nil || vista["estat"] != estatProposada {
		t.Fatalf("amb Atura tot no s'executa: %v", vista)
	}
	if e.nota(t, "n").Valor != "a" {
		t.Fatal("atura tot no pot escriure")
	}
}

func TestRecuperaEnCursInterrompuda(t *testing.T) {
	e := nouEntornTierB(t, formatJSONEvidencia)
	e.creaNota(t, "n", "a", false)
	ent := e.nota(t, "n")
	out := e.mcp.ok("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "canvi", "resum": "actualitza", "organisme": e.id,
		"execucio": map[string]any{"accio": "nota", "parametres": map[string]any{
			"clau": "n", "valor_nou": "b", "versio_base": ent.Versio, "sha256_base": ent.SHA256,
		}},
	})
	sol := out["solicitud"].(string)
	f, err := e.n.carregaExecucions()
	if err != nil {
		t.Fatal(err)
	}
	f.Execucions[sol].Estat = estatEnCurs
	if err := e.n.desaExecucions(f); err != nil {
		t.Fatal(err)
	}
	n2, err := obreNode(e.casa, "", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	f, err = n2.carregaExecucions()
	if err != nil {
		t.Fatal(err)
	}
	if f.Execucions[sol].Estat != estatInterrompuda {
		t.Fatalf("recuperació: %s", f.Execucions[sol].Estat)
	}
	code, body := e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
	if code != 200 {
		t.Fatalf("aprova després d'interrupció: %d %s", code, body)
	}
	if e.nota(t, "n").Valor != "a" {
		t.Fatal("una execució interrompuda no es pot reintentar sola")
	}
}

func TestExportaQuatreFormatsIFormula(t *testing.T) {
	casos := []struct {
		format string
		params map[string]any
		ext    string
		cap    string
	}{
		{formatAdsNegatives, map[string]any{"files": []map[string]any{{"campaign": "Brand", "ad_group": "Core", "keyword": "cheap", "criterion_type": "Negative", "match_type": "Exact"}}}, "csv", "Campaign,Ad group,Keyword,Criterion Type,Match type"},
		{formatAdsBids, map[string]any{"files": []map[string]any{{"campaign": "Brand", "ad_group": "Core", "keyword": "shoes", "match_type": "Phrase", "max_cpc": "1.20"}}}, "csv", "Campaign,Ad group,Keyword,Match type,Max CPC"},
		{formatSEORedirects, map[string]any{"files": []map[string]any{{"source": "/old", "target": "/new", "status_code": 301}}}, "csv", "source,target,status_code"},
		{formatJSONEvidencia, map[string]any{"titol": "prova", "evidencia": map[string]any{"k": "v"}}, "json", `"evidencia"`},
	}
	for _, c := range casos {
		e := nouEntornTierB(t, c.format)
		out := e.mcp.ok("9x_accio_proposa", map[string]any{
			"agent": "grok", "accio": "exporta", "resum": "fitxer local", "organisme": e.id,
			"execucio": map[string]any{"accio": "exp", "parametres": c.params},
		})
		sol := out["solicitud"].(string)
		code, body := e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
		if code != 200 || !strings.Contains(body, `"estat":"feta"`) {
			t.Fatalf("%s aprova: %d %s", c.format, code, body)
		}
		st := e.mcp.ok("9x_accio_estat", map[string]any{"solicitud": sol})
		ex, _ := st["execucio"].(map[string]any)
		res, _ := ex["resultat"].(map[string]any)
		fitxer, _ := res["fitxer"].(string)
		if fitxer == "" || !strings.HasPrefix(fitxer, "exports/") || !strings.HasSuffix(fitxer, "."+c.ext) {
			t.Fatalf("%s fitxer: %v", c.format, ex)
		}
		raw, err := os.ReadFile(filepath.Join(e.casa, filepath.FromSlash(fitxer)))
		if err != nil {
			t.Fatal(err)
		}
		fi, _ := os.Lstat(filepath.Join(e.casa, filepath.FromSlash(fitxer)))
		if fi.Mode().Perm() != 0o600 {
			t.Fatalf("%s permisos: %v", c.format, fi.Mode())
		}
		if c.ext == "csv" {
			if !strings.HasPrefix(string(raw), bomUTF8) || !strings.Contains(string(raw), "\r\n") || !strings.Contains(string(raw), c.cap) {
				t.Fatalf("%s csv: %q", c.format, raw)
			}
		} else if !strings.Contains(string(raw), c.cap) {
			t.Fatalf("json: %s", raw)
		}
		if strings.Contains(string(mustJSON(st)), "cheap") && c.format == formatAdsNegatives {
			t.Fatalf("estat MCP no ha de tornar el CSV: %v", st)
		}
	}

	e := nouEntornTierB(t, formatAdsNegatives)
	if codi := e.mcp.codi("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "exporta", "resum": "formula", "organisme": e.id,
		"execucio": map[string]any{"accio": "exp", "parametres": map[string]any{
			"files": []map[string]any{{"campaign": "Brand", "ad_group": "Core", "keyword": "=1+1", "criterion_type": "Negative", "match_type": "Exact"}},
		}},
	}); codi != errFormula {
		t.Fatalf("formula: %s", codi)
	}
	if codi := e.mcp.codi("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "exporta", "resum": "codi", "organisme": e.id,
		"execucio": map[string]any{"accio": "exp", "parametres": map[string]any{
			"files": []map[string]any{{"source": "/a", "target": "/b", "status_code": 301}},
		}},
	}); codi != errArguments && codi != errAccioExec {
		// format de l'acció és negatives, no redirects
		if codi != errArguments {
			t.Fatalf("format creuat: %s", codi)
		}
	}
}

func TestSanitzaIConfinamentExport(t *testing.T) {
	for _, n := range []string{"CON", "prn", "AUX", "nul", "COM1", "lpt9", "con.txt"} {
		got := sanitzaComponentCami(n)
		if !strings.HasPrefix(got, "_") {
			t.Errorf("%s -> %s", n, got)
		}
	}
	if g := sanitzaComponentCami("foo."); strings.HasSuffix(g, ".") {
		t.Errorf("punt final: %s", g)
	}
	if g := sanitzaComponentCami("a/b\\c:d"); strings.ContainsAny(g, `/\:`) {
		t.Errorf("separadors: %s", g)
	}
	if g := sanitzaComponentCami(".."); g == ".." {
		t.Fatal(".. no pot quedar")
	}

	e := nouEntornTierB(t, formatJSONEvidencia)
	rel, err := e.n.escriuExport("../etc", "exp", "solicitud1", formatJSONEvidencia, []byte("{}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rel, "/../") || strings.HasPrefix(rel, "../") || strings.Contains(rel, `\`) {
		t.Fatalf("ruta amb traversal: %s", rel)
	}
	abs := filepath.Join(e.casa, filepath.FromSlash(rel))
	if !strings.HasPrefix(abs, e.casa) {
		t.Fatalf("fora de casa: %s", abs)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Fatal(err)
	}
}

func TestDobleAprovaConcurrent(t *testing.T) {
	e := nouEntornTierB(t, formatJSONEvidencia)
	e.creaNota(t, "n", "a", false)
	ent := e.nota(t, "n")
	out := e.mcp.ok("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "canvi", "resum": "actualitza", "organisme": e.id,
		"execucio": map[string]any{"accio": "nota", "parametres": map[string]any{
			"clau": "n", "valor_nou": "b", "versio_base": ent.Versio, "sha256_base": ent.SHA256,
		}},
	})
	sol := out["solicitud"].(string)
	var wg sync.WaitGroup
	codes := make([]int, 2)
	bodies := make([]string, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i], bodies[i] = e.post("/api/aprova", `{"solicitud":"`+sol+`","decisio":"aprova"}`)
		}(i)
	}
	wg.Wait()
	if e.nota(t, "n").Versio != ent.Versio+1 {
		t.Fatalf("versio després de cursa: %d (%v %s / %s)", e.nota(t, "n").Versio, codes, bodies[0], bodies[1])
	}
}

func TestJSONCanonicDeterminista(t *testing.T) {
	a, err := jsonCanonic([]byte(`{"b":1,"a":{"z":true,"m":[2,1]}}`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := jsonCanonic([]byte(`{"a":{"m":[2,1],"z":true},"b":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) || string(a) != `{"a":{"m":[2,1],"z":true},"b":1}` {
		t.Fatalf("canonic: %s vs %s", a, b)
	}
}

func TestRedirectStatusInvalid(t *testing.T) {
	e := nouEntornTierB(t, formatSEORedirects)
	if codi := e.mcp.codi("9x_accio_proposa", map[string]any{
		"agent": "grok", "accio": "exporta", "resum": "redirect", "organisme": e.id,
		"execucio": map[string]any{"accio": "exp", "parametres": map[string]any{
			"files": []map[string]any{{"source": "/a", "target": "/b", "status_code": 200}},
		}},
	}); codi != errArguments {
		t.Fatalf("status: %s", codi)
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
