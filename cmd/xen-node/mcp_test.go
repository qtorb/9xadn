//go:build !js

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qtorb/9xadn/perimetre"
)

// mcpClient talks to a portaMCP directly, as the transports would.
type mcpClient struct {
	t *testing.T
	p *portaMCP
	n *node
}

func (e *entorn) porta(casa string, ambBustia bool) *mcpClient {
	e.t.Helper()
	n, err := obreNode(e.casa(casa), "", io.Discard)
	if err != nil {
		e.t.Fatal(err)
	}
	b := ""
	if ambBustia {
		b = e.bustia
	}
	return &mcpClient{t: e.t, p: &portaMCP{n: n, bustia: b}, n: n}
}

func (c *mcpClient) crida(eina string, args map[string]any) (map[string]any, bool, string) {
	c.t.Helper()
	raw, _ := json.Marshal(args)
	r := c.p.Call(context.Background(), eina, raw)
	out, _ := json.Marshal(r.Valor)
	m := map[string]any{}
	_ = json.Unmarshal(out, &m)
	return m, r.Error, string(out)
}

func (c *mcpClient) ok(eina string, args map[string]any) map[string]any {
	c.t.Helper()
	m, isErr, raw := c.crida(eina, args)
	if isErr {
		c.t.Fatalf("%s %v: error %s", eina, args, raw)
	}
	return m
}

func (c *mcpClient) codi(eina string, args map[string]any) string {
	c.t.Helper()
	m, isErr, raw := c.crida(eina, args)
	if !isErr {
		c.t.Fatalf("%s %v: esperava error, %s", eina, args, raw)
	}
	s, _ := m["error"].(string)
	return s
}

func (e *entorn) clausPrivades(casa string) []string {
	e.t.Helper()
	var out []string
	for _, f := range []string{fitxerX, fitxerEd} {
		raw, err := os.ReadFile(filepath.Join(e.casa(casa), f))
		if err != nil {
			e.t.Fatal(err)
		}
		s := strings.TrimSpace(string(raw))
		out = append(out, s)
		if b, err := base64.StdEncoding.DecodeString(s); err == nil {
			out = append(out, string(b), base64.RawStdEncoding.EncodeToString(b))
		}
	}
	return out
}

func TestMCPEines(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	c := e.porta("a", true)

	noms := []string{}
	for _, tl := range c.p.Tools() {
		noms = append(noms, tl.Name)
	}
	if strings.Join(noms, ",") != "9x_estat,9x_memoria_llegeix,9x_memoria_desa,9x_intent_reclama,9x_intent_allibera,9x_accio_proposa,9x_accio_estat,9x_comprova_executa" {
		t.Fatalf("eines: %v", noms)
	}

	// Estat.
	st := c.ok("9x_estat", nil)
	if st["node"] != "nuvol:vps" || st["aturat"] != false || st["memoria_entrades"] != float64(0) && st["memoria_entrades"] != 0 {
		t.Fatalf("estat: %v", st)
	}
	stRaw, _ := json.Marshal(st)
	for _, k := range e.clausPrivades("a") {
		if strings.Contains(string(stRaw), k) {
			t.Fatal("9x_estat filtra una clau privada")
		}
	}
	if strings.Contains(string(stRaw), e.bustia) {
		t.Fatal("9x_estat mostra el camí de la bústia")
	}

	// Memòria compartida.
	d := c.ok("9x_memoria_desa", map[string]any{"clau": "projecte/objectiu", "valor": "governar els agents", "agent": "claude"})
	ent := d["entrada"].(map[string]any)
	if ent["versio"] != float64(1) || ent["autor"] != "claude" || len(ent["sha256"].(string)) != 64 {
		t.Fatalf("desa: %v", d)
	}
	d = c.ok("9x_memoria_desa", map[string]any{"clau": "projecte/objectiu", "valor": "governar els agents de tots els LLM", "agent": "grok"})
	if d["entrada"].(map[string]any)["versio"] != float64(2) {
		t.Fatalf("versió: %v", d)
	}
	c.ok("9x_memoria_desa", map[string]any{"clau": "altre", "valor": "nota", "agent": "cursor"})
	l := c.ok("9x_memoria_llegeix", map[string]any{"prefix": "projecte/"})
	if l["total"] != float64(1) {
		t.Fatalf("prefix: %v", l)
	}
	l = c.ok("9x_memoria_llegeix", map[string]any{"cerca": "NOTA"})
	if l["total"] != float64(1) {
		t.Fatalf("cerca: %v", l)
	}
	fi, err := os.Stat(filepath.Join(e.casa("a"), fitxerMemoria))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos memoria.json: %v %v", fi, err)
	}
	// La cadena del perímetre registra les escriptures i segueix verificada.
	if r := e.estat("a"); r.Cadena != "verificada" || r.Entrades < 2 {
		t.Fatalf("cadena: %+v", r)
	}

	// Secrets refusats i no persistits.
	abans, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerMemoria))
	for _, cas := range []map[string]any{
		{"clau": "api", "valor": "sk-proj-abcdefghijklmnop", "agent": "claude"},
		{"clau": "api", "valor": "ghp_abcdefghijklmnopqrstuvwxyz", "agent": "claude"},
		{"clau": "pem", "valor": "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----", "agent": "claude"},
		{"clau": "password", "valor": "hola", "agent": "claude"},
		{"clau": "db", "valor": "postgres://usuari:clau@host/db", "agent": "claude"},
		{"clau": "x", "valor": "Authorization: Bearer " + "abcdef" + "ghijklmnop", "agent": "claude"},
		{"clau": "xai", "valor": "xai-" + "1234567890" + "abcdef", "agent": "claude"},
	} {
		if codi := c.codi("9x_memoria_desa", cas); codi != errSecret {
			t.Errorf("%v: %s", cas, codi)
		}
	}
	despres, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerMemoria))
	if !bytes.Equal(abans, despres) {
		t.Fatal("un secret ha modificat la memòria")
	}
	if codi := c.codi("9x_memoria_desa", map[string]any{"clau": "x", "valor": "y", "agent": "claude", "extra": 1}); codi != errArguments {
		t.Errorf("camp desconegut: %s", codi)
	}
}

func TestMCPLeases(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	recurs := "cmd/xen-node/web.go"

	a := c.ok("9x_intent_reclama", map[string]any{"recurs": recurs, "agent": "claude", "proposit": "afegir panell"})
	if a["concedit"] != true || a["token"] == "" {
		t.Fatalf("claude: %v", a)
	}
	b := c.ok("9x_intent_reclama", map[string]any{"recurs": recurs, "agent": "grok", "proposit": "redissenyar"})
	if b["concedit"] != false || b["conflicte"] != true || b["titular"] != "claude" || b["proposit"] != "afegir panell" || b["token"] != nil {
		t.Fatalf("grok: %v", b)
	}
	r := c.ok("9x_intent_reclama", map[string]any{"recurs": recurs, "agent": "claude", "proposit": "afegir panell", "ttl_minuts": 600})
	if r["concedit"] != true || r["renovat"] != true {
		t.Fatalf("renovació: %v", r)
	}
	tok := r["token"].(string)
	// Un altre agent no pot alliberar-lo, ni el titular amb un token fals.
	if codi := c.codi("9x_intent_allibera", map[string]any{"recurs": recurs, "agent": "grok"}); codi != errNoTitular {
		t.Fatalf("allibera grok: %s", codi)
	}
	if codi := c.codi("9x_intent_allibera", map[string]any{"recurs": recurs, "agent": "claude", "token": "fals"}); codi != errNoTitular {
		t.Fatalf("token fals: %s", codi)
	}
	// L'estat mostra el lease sense el token.
	st := c.ok("9x_estat", nil)
	stRaw, _ := json.Marshal(st)
	if !strings.Contains(string(stRaw), recurs) || strings.Contains(string(stRaw), tok) {
		t.Fatalf("estat leases: %s", stRaw)
	}
	if al := c.ok("9x_intent_allibera", map[string]any{"recurs": recurs, "agent": "claude", "token": tok}); al["alliberat"] != true {
		t.Fatalf("allibera: %v", al)
	}
	if b := c.ok("9x_intent_reclama", map[string]any{"recurs": recurs, "agent": "grok", "proposit": "redissenyar"}); b["concedit"] != true {
		t.Fatalf("grok després d'alliberar: %v", b)
	}

	// Caducitat: passat el TTL, un altre agent el pot reclamar.
	ara := time.Now()
	c.n.ara = func() time.Time { return ara }
	c.ok("9x_intent_reclama", map[string]any{"recurs": "docs/a.md", "agent": "claude", "proposit": "escriure", "ttl_minuts": 0})
	ara = ara.Add(2 * time.Minute) // ttl 0 es retalla a 1 minut
	if b := c.ok("9x_intent_reclama", map[string]any{"recurs": "docs/a.md", "agent": "grok", "proposit": "revisar"}); b["concedit"] != true {
		t.Fatalf("després de caducar: %v", b)
	}
	fi, err := os.Stat(filepath.Join(e.casa("a"), fitxerLeases))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos leases.json: %v %v", fi, err)
	}
}

func TestMCPAccionsIAturada(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)

	p := c.ok("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "obrir_pr", "recurs": "qtorb/9xadn", "resum": "Obrir la PR del panell"})
	if p["estat"] != "pendent_aprovacio" || p["solicitud"] == "" {
		t.Fatalf("proposa: %v", p)
	}
	sol := p["solicitud"].(string)
	trobada := false
	for _, pd := range e.estat("a").Pendents {
		if pd.ID == sol && pd.Tipus == perimetre.TipusExecuta && !pd.Aprovada {
			trobada = true
		}
	}
	if !trobada {
		t.Fatalf("la proposta %s no surt a xen-node estat", sol)
	}
	if s := c.ok("9x_accio_estat", map[string]any{"solicitud": sol}); s["estat"] != "pendent_aprovacio" {
		t.Fatalf("estat inicial: %v", s)
	}
	// Mateixa proposta un altre cop: una sol·licitud nova, no "ja intentat".
	p2 := c.ok("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "obrir_pr", "recurs": "qtorb/9xadn", "resum": "Obrir la PR del panell"})
	if p2["solicitud"] == sol {
		t.Fatal("sol·licitud repetida")
	}
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", sol, "--decisio", "aprova")
	s := c.ok("9x_accio_estat", map[string]any{"solicitud": sol})
	if s["estat"] != "aprovada" || s["proposta"].(map[string]any)["agent"] != "claude" {
		t.Fatalf("després d'aprovar: %v", s)
	}
	sol2 := p2["solicitud"].(string)
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", sol2, "--decisio", "denega")
	if s := c.ok("9x_accio_estat", map[string]any{"solicitud": sol2}); s["estat"] != "denegada" {
		t.Fatalf("denegada: %v", s)
	}
	if codi := c.codi("9x_accio_estat", map[string]any{"solicitud": "apr-0000"}); codi != errNoTrobat {
		t.Fatalf("desconeguda: %s", codi)
	}
	if codi := c.codi("9x_accio_proposa", map[string]any{"agent": "grok", "accio": "puja", "resum": "amb " + "sk-" + "abcdef123456" + "ABCD"}); codi != errSecret {
		t.Fatalf("secret a la proposta: %s", codi)
	}

	// Cap eina no aprova: no hi ha eina d'aprovació.
	for _, tl := range c.p.Tools() {
		if strings.Contains(tl.Name, "aprova") {
			t.Fatalf("eina d'aprovació exposada: %s", tl.Name)
		}
	}

	// Atura tot.
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--decisio", "atura_tot")
	abansM, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerMemoria))
	abansL, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerLeases))
	pendents := len(e.estat("a").Pendents)
	for _, cr := range []struct {
		eina string
		args map[string]any
	}{
		{"9x_memoria_desa", map[string]any{"clau": "k", "valor": "v", "agent": "claude"}},
		{"9x_intent_reclama", map[string]any{"recurs": "x", "agent": "claude", "proposit": "p"}},
		{"9x_intent_allibera", map[string]any{"recurs": "cmd/xen-node/web.go", "agent": "grok"}},
		{"9x_accio_proposa", map[string]any{"agent": "claude", "accio": "a", "resum": "r"}},
		{"9x_accio_estat", map[string]any{"solicitud": sol}},
	} {
		if codi := c.codi(cr.eina, cr.args); codi != errAturat {
			t.Errorf("%s amb Atura tot: %s", cr.eina, codi)
		}
	}
	despresM, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerMemoria))
	despresL, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerLeases))
	if !bytes.Equal(abansM, despresM) || !bytes.Equal(abansL, despresL) || len(e.estat("a").Pendents) != pendents {
		t.Fatal("Atura tot: s'ha modificat estat")
	}
	if st := c.ok("9x_estat", nil); st["aturat"] != true {
		t.Fatalf("estat aturat: %v", st)
	}
	// Les lectures segueixen disponibles.
	c.ok("9x_memoria_llegeix", nil)

	e.ok("repren", "--casa", e.casa("a"), "--bustia", e.bustia)
	c.ok("9x_memoria_desa", map[string]any{"clau": "k", "valor": "v", "agent": "claude"})
}

func TestMCPSenseBustiaIOrdreRemota(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("b", false)
	c.ok("9x_memoria_llegeix", nil)
	if codi := c.codi("9x_memoria_desa", map[string]any{"clau": "k", "valor": "v", "agent": "claude"}); codi != errCalBustia {
		t.Fatalf("sense bústia: %s", codi)
	}
	if codi := c.codi("9x_accio_proposa", map[string]any{"agent": "claude", "accio": "a", "resum": "r"}); codi != errCalBustia {
		t.Fatalf("sense bústia: %s", codi)
	}

	// Atura tot llançat des de l'altre node: l'ordre signada és a la bústia i
	// encara no s'ha aplicat amb un pols, però la porta ja la veu.
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--decisio", "atura_tot")
	cb := e.porta("b", true)
	if codi := cb.codi("9x_intent_reclama", map[string]any{"recurs": "x", "agent": "cursor", "proposit": "p"}); codi != errAturat {
		t.Fatalf("ordre remota: %s", codi)
	}
}

func TestMCPConcurrencia(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	c := e.porta("a", true)
	var wg sync.WaitGroup
	guanya := make(chan string, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			agent := "agent" + string(rune('a'+i))
			raw, _ := json.Marshal(map[string]any{"recurs": "compartit", "agent": agent, "proposit": "p"})
			r := c.p.Call(context.Background(), "9x_intent_reclama", raw)
			if m, _ := r.Valor.(map[string]any); m["concedit"] == true {
				guanya <- agent
			}
			raw, _ = json.Marshal(map[string]any{"clau": "c" + agent, "valor": "v", "agent": agent})
			c.p.Call(context.Background(), "9x_memoria_desa", raw)
		}(i)
	}
	wg.Wait()
	close(guanya)
	n := 0
	for range guanya {
		n++
	}
	if n != 1 {
		t.Fatalf("leases concedits: %d", n)
	}
	if l := c.ok("9x_memoria_llegeix", nil); l["total"] != float64(16) {
		t.Fatalf("memòria concurrent: %v", l["total"])
	}
	if r := e.estat("a"); r.Cadena != "verificada" {
		t.Fatalf("cadena: %s", r.Cadena)
	}
}

// ---- transports through the CLI binary paths ----

func TestMCPStdioCLI(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	in := strings.Join([]string{
		"{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"2025-03-26\"}}",
		"{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}",
		"{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\"}",
		"{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"tools/call\",\"params\":{\"name\":\"9x_memoria_desa\",\"arguments\":{\"clau\":\"nota\",\"valor\":\"hola\",\"agent\":\"claude\"}}}",
		"{\"jsonrpc\":\"2.0\",\"id\":4,\"method\":\"tools/call\",\"params\":{\"name\":\"9x_estat\"}}",
	}, "\n") + "\n"
	var out, errb bytes.Buffer
	code := runStdio(t, in, &out, &errb, "mcp", "--casa", e.casa("a"), "--bustia", e.bustia)
	if code != 0 {
		t.Fatalf("codi %d: %s", code, errb.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("respostes: %q", out.String())
	}
	if !strings.Contains(lines[1], "9x_accio_estat") || !strings.Contains(lines[2], "\\\"desat\\\":true") || !strings.Contains(lines[3], "\\\"memoria_entrades\\\":1") {
		t.Fatalf("stdio: %s", out.String())
	}
	for _, k := range e.clausPrivades("a") {
		if strings.Contains(out.String(), k) {
			t.Fatal("stdio filtra una clau privada")
		}
	}
	if code, _, _ := cli(t, "mcp", "--casa", e.casa("a"), "--addr", "0.0.0.0:8792"); code != 2 {
		t.Fatalf("addr no loopback: codi %d", code)
	}
}

// runStdio runs the CLI with stdin, in-process.
func runStdio(t *testing.T, in string, out, errb io.Writer, args ...string) int {
	t.Helper()
	old := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	go func() { _, _ = io.WriteString(w, in); _ = w.Close() }()
	os.Stdin = r
	defer func() { os.Stdin = old; r.Close() }()
	return run(args, out, errb)
}

func TestMCPHTTPCLI(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	cmd := exec.Command(os.Args[0], "-test.run=TestMCPAjudant")
	cmd.Env = append(os.Environ(), "XEN_MCP_AJUDANT=1", "XEN_MCP_CASA="+e.casa("a"), "XEN_MCP_BUSTIA="+e.bustia)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	linia, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatalf("ajudant: %v %s", err, errb.String())
	}
	_, adreca, _ := strings.Cut(strings.TrimSpace(linia), "http://")
	adreca = strings.TrimSuffix(adreca, "/mcp")
	if !strings.HasPrefix(adreca, "127.0.0.1:") {
		t.Fatalf("adreça: %q", linia)
	}
	url := "http://" + adreca + "/mcp"
	crida := func(body string, h map[string]string) (int, string) {
		req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range h {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(raw)
	}
	st, body := crida("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"9x_intent_reclama\",\"arguments\":{\"recurs\":\"README.md\",\"agent\":\"cursor\",\"proposit\":\"editar\"}}}", nil)
	if st != 200 || !strings.Contains(body, "\\\"concedit\\\":true") {
		t.Fatalf("http: %d %s", st, body)
	}
	if st, _ := crida("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"ping\"}", map[string]string{"Origin": "http://evil.example"}); st != 403 {
		t.Fatalf("origin estrany: %d", st)
	}
	for _, k := range e.clausPrivades("a") {
		if strings.Contains(body, k) {
			t.Fatal("http filtra una clau privada")
		}
	}
}

// TestMCPAjudant is the HTTP server process for TestMCPHTTPCLI.
func TestMCPAjudant(t *testing.T) {
	if os.Getenv("XEN_MCP_AJUDANT") != "1" {
		t.Skip()
	}
	os.Exit(run([]string{"mcp", "--casa", os.Getenv("XEN_MCP_CASA"), "--bustia", os.Getenv("XEN_MCP_BUSTIA"), "--addr", "127.0.0.1:0"}, io.Discard, os.Stdout))
}
