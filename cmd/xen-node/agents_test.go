//go:build !js

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitTest(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=Albert", "-c", "user.email=albert@example.com", "-c", "commit.gpgsign=false", "-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func commitTest(t *testing.T, dir, autor, correu, fitxer, contingut, missatge string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, fitxer), []byte(contingut), 0o600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, dir, "add", "--", fitxer)
	gitTest(t, dir, "-c", "user.name="+autor, "-c", "user.email="+correu, "commit", "-q", "-m", missatge)
}

func repoAmbColisio(t *testing.T, dir string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no instal·lat")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	gitTest(t, dir, "init", "-q", "-b", "main")
	commitTest(t, dir, "Claude", "noreply@anthropic.com", "panell.js", "const a = 1;\n", "claude: base del panell")
	commitTest(t, dir, "Albert", "a@example.com", "panell.js", "const a = 2;\n", "ajust del panell\n\nCo-Authored-By: Grok <grok@example.com>")
	commitTest(t, dir, "Albert", "a@example.com", "notes.md", "CONTINGUT-PRIVAT-DEL-FITXER\n", "notes")
}

func TestPanellMCPAgents(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	c := e.porta("a", true)

	p := c.ok("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "obrir_pr", "recurs": "qtorb/9xadn", "resum": "Obrir la PR del panell"})
	sol, _ := p["solicitud"].(string)
	if sol == "" {
		t.Fatalf("proposta: %v", p)
	}
	l := c.ok("9x_intent_reclama", map[string]any{"recurs": "panell.js", "agent": "grok", "proposit": "retocar el panell"})
	tok, _ := l["token"].(string)
	if tok == "" {
		t.Fatalf("lease: %v", l)
	}
	c.ok("9x_memoria_desa", map[string]any{"clau": "projecte/objectiu", "valor": "VALOR-PRIVAT-MEMORIA", "agent": "claude"})

	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	code, estat := cp.fes("GET", "/api/estat", "", "", "", "", "")
	if code != 200 {
		t.Fatalf("estat: %d %s", code, estat)
	}
	var r resum
	if err := json.Unmarshal([]byte(estat), &r); err != nil {
		t.Fatal(err)
	}
	var pend *pendentVista
	for i := range r.Pendents {
		if r.Pendents[i].ID == sol {
			pend = &r.Pendents[i]
		}
	}
	if pend == nil || pend.MCP == nil || pend.MCP.Agent != "claude" || pend.MCP.Accio != "obrir_pr" || pend.MCP.Recurs != "qtorb/9xadn" || pend.MCP.Resum != "Obrir la PR del panell" {
		t.Fatalf("proposta MCP no surt a aprovacions_pendents: %s", estat)
	}
	if r.MCP == nil || len(r.MCP.PropostesPendents) != 1 || len(r.MCP.Leases) != 1 {
		t.Fatalf("mcp: %s", estat)
	}
	if ls := r.MCP.Leases[0]; ls.Recurs != "panell.js" || ls.Agent != "grok" || ls.Proposit != "retocar el panell" || ls.Caduca == "" {
		t.Fatalf("lease: %+v", ls)
	}
	if r.MCP.MemoriaEntrades != 1 || len(r.MCP.MemoriaRecent) != 1 || r.MCP.MemoriaRecent[0].Clau != "projecte/objectiu" || r.MCP.MemoriaRecent[0].Autor != "claude" {
		t.Fatalf("memoria: %+v", r.MCP)
	}
	// Mai el token del lease, els valors de la memòria ni les claus privades.
	if strings.Contains(estat, tok) || strings.Contains(estat, "\"token\"") {
		t.Fatal("/api/estat exposa el token del lease")
	}
	if strings.Contains(estat, "VALOR-PRIVAT-MEMORIA") {
		t.Fatal("/api/estat exposa el valor de la memòria")
	}
	for _, casa := range []string{"a", "b"} {
		for _, k := range e.clausPrivades(casa) {
			if k != "" && strings.Contains(estat, k) {
				t.Fatal("/api/estat exposa una clau privada")
			}
		}
	}
	// xen-node estat (CLI) mostra el mateix.
	_, cliOut, _ := cli(t, "estat", "--casa", e.casa("a"), "--bustia", e.bustia)
	if strings.Contains(cliOut, tok) || !strings.Contains(cliOut, "\"mcp\"") {
		t.Fatalf("estat CLI: %s", cliOut)
	}

	// El panell té les seccions i el text de les propostes MCP.
	_, pag := cp.fes("GET", "/tecnic", "", "", "", "", "")
	for _, cal := range []string{"Reserves temporals", "Auditoria d'agents", "Audita un repositori Git"} {
		if !strings.Contains(pag, cal) {
			t.Errorf("falta %q a la pàgina", cal)
		}
	}
	_, js := cp.fes("GET", "/panell.js", "", "", "", "", "")
	for _, cal := range []string{"proposa ", "/api/audita", "leases_actius", "L'agent "} {
		if !strings.Contains(js, cal) {
			t.Errorf("falta %q a panell.js", cal)
		}
	}
	for _, l := range strings.Split(js, "\n") {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "//") && (strings.Contains(l, "innerHTML") || strings.Contains(l, "insertAdjacentHTML")) {
			t.Errorf("panell.js fa servir HTML dinàmic: %s", l)
		}
	}

	// Aprova des del panell: la proposta deixa d'estar pendent i surt a les recents com a aprovada.
	cos, _ := json.Marshal(map[string]string{"solicitud": sol, "decisio": "aprova"})
	if code, body := cp.fes("POST", "/api/aprova", "", "http://"+cp.host, "same-origin", "application/json", string(cos)); code != 200 {
		t.Fatalf("aprova: %d %s", code, body)
	}
	_, estat = cp.fes("GET", "/api/estat", "", "", "", "", "")
	r = resum{}
	_ = json.Unmarshal([]byte(estat), &r)
	if len(r.MCP.PropostesPendents) != 0 || len(r.MCP.PropostesRecents) != 1 || r.MCP.PropostesRecents[0].Estat != "aprovada" {
		t.Fatalf("després d'aprovar: %+v", r.MCP)
	}
	for _, p := range r.Pendents {
		if p.ID == sol && (!p.Aprovada || p.MCP == nil) {
			t.Fatalf("aprovada sense detall MCP: %+v", p)
		}
	}
}

func TestAuditaCLI(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	repo := filepath.Join(e.arrel, "repo")
	repoAmbColisio(t, repo)

	m := e.ok("audita", "--casa", e.casa("a"), "--repo", repo)
	if m["audita"] != true {
		t.Fatalf("audita: %v", m)
	}
	if fi, err := os.Stat(filepath.Join(e.casa("a"), fitxerAudita)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("audita.json: %v", err)
	}
	r := e.estat("a")
	if r.Auditoria == nil || len(r.Auditoria.Repos) != 1 || r.Auditoria.Colisions != 1 {
		t.Fatalf("auditoria: %+v", r.Auditoria)
	}
	rv := r.Auditoria.Repos[0]
	if rv.Branca != "main" || len(rv.Colisions) != 1 || rv.Colisions[0].Fitxer != "panell.js" || strings.Join(rv.Colisions[0].Agents, ",") != "claude,grok" {
		t.Fatalf("repo auditat: %+v", rv)
	}
	_, out, _ := cli(t, "estat", "--casa", e.casa("a"), "--bustia", e.bustia)
	if strings.Contains(out, "CONTINGUT-PRIVAT-DEL-FITXER") || strings.Contains(out, "const a") {
		t.Fatal("l'estat conté contingut de fitxers del repositori")
	}

	// Idempotent.
	e.ok("audita", "--casa", e.casa("a"), "--repo", repo)
	if r := e.estat("a"); len(r.Auditoria.Repos) != 1 {
		t.Fatalf("duplicat: %+v", r.Auditoria)
	}

	// Refusos: carpeta que no és Git, la carpeta privada del node, un pare que la conté, relativa.
	noGit := filepath.Join(e.arrel, "no-git")
	_ = os.Mkdir(noGit, 0o700)
	for _, dolent := range []string{noGit, e.casa("a"), e.arrel, "relatiu"} {
		if code, _, _ := cli(t, "audita", "--casa", e.casa("a"), "--repo", dolent); code == 0 {
			t.Errorf("acceptat: %s", dolent)
		}
	}
	if code, _, _ := cli(t, "audita", "--casa", e.casa("a")); code != 2 {
		t.Errorf("sense --repo: %d", code)
	}
	if r := e.estat("a"); len(r.Auditoria.Repos) != 1 {
		t.Fatalf("un refús ha canviat la llista: %+v", r.Auditoria)
	}

	// Treu.
	if m := e.ok("audita", "--casa", e.casa("a"), "--repo", repo, "--treu"); m["audita"] != false {
		t.Fatalf("treu: %v", m)
	}
	if existeix(filepath.Join(e.casa("a"), fitxerAudita)) {
		t.Fatal("audita.json encara hi és")
	}
	if r := e.estat("a"); r.Auditoria != nil {
		t.Fatalf("encara audita: %+v", r.Auditoria)
	}
	if code, _, _ := cli(t, "audita", "--casa", e.casa("a"), "--repo", repo, "--treu"); code == 0 {
		t.Error("treure un repo no auditat hauria de fallar")
	}
}

func TestPanellAudita(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	repo := filepath.Join(e.arrel, "repo")
	repoAmbColisio(t, repo)
	cp, tanca := obrePanell(t, e, "a")
	defer tanca()
	post := func(body string) (int, string) {
		return cp.fes("POST", "/api/audita", "", "http://"+cp.host, "same-origin", "application/json", body)
	}
	j, _ := json.Marshal(map[string]string{"repo": repo})
	code, body := post(string(j))
	if code != 200 {
		t.Fatalf("audita: %d %s", code, body)
	}
	var r resum
	if err := json.Unmarshal([]byte(body), &r); err != nil || r.Auditoria == nil || r.Auditoria.Colisions != 1 {
		t.Fatalf("resposta: %s", body)
	}
	if fi, err := os.Stat(filepath.Join(e.casa("a"), fitxerAudita)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("audita.json: %v", err)
	}
	for _, cas := range []struct {
		nom, host, origin, site, ctype string
		vol                            int
	}{
		{"Host estrany", "malicios.example", "http://" + cp.host, "", "application/json", 403},
		{"Origin estrany", "", "http://malicios.example", "", "application/json", 403},
		{"sense Origin", "", "", "", "application/json", 403},
		{"cross-site", "", "http://" + cp.host, "cross-site", "application/json", 403},
		{"sense JSON", "", "http://" + cp.host, "", "text/plain", 415},
	} {
		if code, _ := cp.fes("POST", "/api/audita", cas.host, cas.origin, cas.site, cas.ctype, string(j)); code != cas.vol {
			t.Errorf("%s: %d, volia %d", cas.nom, code, cas.vol)
		}
	}
	if code, _ := cp.fes("GET", "/api/audita", "", "", "", "", ""); code == 200 {
		t.Error("GET /api/audita acceptat")
	}
	for _, body := range []string{``, `{}`, `{"repo":"repo"}`, `{"repo":"` + repo + `","extra":1}`, string(j) + `{}`, `{"repo":3}`} {
		if code, resp := post(body); code != 400 {
			t.Errorf("cos %q: %d %s", body, code, resp)
		}
	}
	noGit := filepath.Join(e.arrel, "no-git")
	_ = os.Mkdir(noGit, 0o700)
	for _, dolent := range []string{noGit, e.casa("a"), e.arrel} {
		jj, _ := json.Marshal(map[string]string{"repo": dolent})
		if code, resp := post(string(jj)); code != 409 {
			t.Errorf("%s: %d %s", dolent, code, resp)
		}
	}
	jt, _ := json.Marshal(map[string]any{"repo": repo, "treu": true})
	if code, body := post(string(jt)); code != 200 || strings.Contains(body, "\"auditoria\"") {
		t.Fatalf("treu: %d %s", code, body)
	}
	if existeix(filepath.Join(e.casa("a"), fitxerAudita)) {
		t.Fatal("audita.json encara hi és")
	}
	if code, _ := post(string(jt)); code != 409 {
		t.Errorf("treure un repo no auditat: %d", code)
	}
}
