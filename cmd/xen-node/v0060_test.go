//go:build !js

package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/perimetre"
)

func init() {
	esperaMostraDefensa = 0
	resolDominisIA = func(ctx context.Context) map[string][]string {
		return map[string][]string{"203.0.113.10": {"api.openai.com"}}
	}
}

func TestPortPerDefecte18790IReservats(t *testing.T) {
	if portApp != 18790 || portAppDefecte != 18790 {
		t.Fatalf("port per defecte %d", portApp)
	}
	for _, addr := range []string{"127.0.0.1:8787", "127.0.0.1:8788", "127.0.0.1:8790", "localhost:8790", "[::1]:8787"} {
		if err := rebutjaPortReservat(addr); err == nil {
			t.Errorf("havia de rebutjar %s", addr)
		}
		if l, err := escolta(addr); err == nil {
			l.Close()
			t.Errorf("escolta(%s) ha obert", addr)
		}
	}
	l, err := escolta("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l.Close()
	e := nouEntorn(t)
	e.dos()
	if code, _, errb := cli(t, "panell", "--casa", e.casa("a"), "--bustia", e.bustia, "--addr", "127.0.0.1:8790"); code == 0 || !strings.Contains(errb, "18790") {
		t.Fatalf("panell 8790: %d %s", code, errb)
	}
	if code, _, errb := cli(t, "mcp", "--casa", e.casa("a"), "--addr", "127.0.0.1:8790"); code == 0 || !strings.Contains(strings.ToLower(errb), "reserved") {
		t.Fatalf("mcp 8790: %d %s", code, errb)
	}
	if code, _, errb := cli(t, "mcp", "--casa", e.casa("a"), "--addr", "127.0.0.1:8787"); code == 0 || !strings.Contains(strings.ToLower(errb), "reserved") {
		t.Fatalf("mcp 8787: %d %s", code, errb)
	}
}

func TestTipusDefensaValidacio(t *testing.T) {
	e := &execucioOrganisme{
		Versio: 1,
		Comprovacions: []comprovacioExecucio{
			{ID: "ai-processes", Tipus: tipusAIProcesses, DesaEvidencia: true},
			{ID: "ai-ports", Tipus: tipusAIPorts, DesaEvidencia: true},
			{ID: "ai-connections", Tipus: tipusAIConnections, DesaEvidencia: true},
		},
	}
	if !execucioValida(e) {
		t.Fatal("sensors defensius sense url havien de ser vàlids")
	}
	e.Comprovacions[0].URL = "https://example.com/"
	if execucioValida(e) {
		t.Fatal("ai_processes amb url havia de fallar")
	}
	e.Comprovacions[0].URL = ""
	e.Comprovacions[0].Inclou = []string{"meta"}
	if execucioValida(e) {
		t.Fatal("ai_processes amb inclou havia de fallar")
	}
}

func TestPlantillaIntegralV0060(t *testing.T) {
	for _, idioma := range []string{"en", "ca", "es"} {
		f, err := llegeixPlantillaV0044(plantillaIntegral, idioma)
		if err != nil {
			t.Fatalf("%s: %v", idioma, err)
		}
		if f.Organism.PlantillaOrigen != plantillaIntegral {
			t.Fatalf("%s origen %s", idioma, f.Organism.PlantillaOrigen)
		}
		if f.Organism.Governanca == nil || len(f.Organism.Governanca.EinesPermeses) != 1 || f.Organism.Governanca.EinesPermeses[0] != "9x_estat" {
			t.Fatalf("%s governanca %+v", idioma, f.Organism.Governanca)
		}
		if !f.Organism.Governanca.RequereixEvidencia {
			t.Fatalf("%s requereix_evidencia", idioma)
		}
		if f.Organism.Execucio == nil || f.Organism.Execucio.Exploracio == nil || f.Organism.Execucio.Exploracio.Activa {
			t.Fatalf("%s exploracio", idioma)
		}
		if f.Organism.Execucio.Exploracio.IntervalMinuts != 60 {
			t.Fatalf("%s interval", idioma)
		}
		if len(f.Organism.Execucio.DominisAutoritzats) != 0 {
			t.Fatalf("%s dominis", idioma)
		}
		tipus := map[string]bool{}
		for _, c := range f.Organism.Execucio.Comprovacions {
			tipus[c.Tipus] = true
			if !c.DesaEvidencia {
				t.Errorf("%s %s sense desa_evidencia", idioma, c.ID)
			}
		}
		for _, cal := range []string{tipusAIProcesses, tipusAIPorts, tipusAIConnections, tipusWifiPosture} {
			if !tipus[cal] {
				t.Errorf("%s falta %s", idioma, cal)
			}
		}
		blob := strings.ToLower(f.Organism.Missio)
		for _, r := range f.Organism.ReglesHumanes {
			blob += strings.ToLower(r.Titol + " " + r.Regla)
		}
		for _, p := range []string{"worm", "gusano", " cuc", "artex", "cursor"} {
			if strings.Contains(blob, p) {
				t.Errorf("%s text prohibit %q", idioma, p)
			}
		}
		if !strings.Contains(blob, "9xadn/0.06.12") {
			t.Errorf("%s falta User-Agent", idioma)
		}
	}
}

func TestMCPDesconegutFailClosed(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	n, err := obreNode(e.casa("a"), "", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	c := &mcpClient{t: t, p: &portaMCP{n: n, bustia: e.bustia}, n: n}
	raw := `{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"Unk","missio":"","plantilla_origen":"imported","regles_humanes":[],"governanca":{"eines_permeses":["9x_estat","9x_comprova_executa"],"requereix_evidencia":true},"execucio":{"versio":1,"dominis_autoritzats":[],"comprovacions":[{"id":"wifi-local","tipus":"wifi_posture","desa_evidencia":true}]}}}`
	id, err := n.importaPlantilla([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if err := n.canviaExecucioActiva(id, true); err != nil {
		t.Fatal(err)
	}
	codi := c.codi("9x_comprova_executa", map[string]any{"agent": "grok", "organisme": id, "comprovacio": "no-such-check"})
	if codi != errComprovacio {
		t.Fatalf("comprovació desconeguda: %s", codi)
	}
	// El default de execucio_mcp.go no pot caure a http_audit.
	src, err := os.ReadFile("execucio_mcp.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	if !strings.Contains(text, "comprovació desconeguda") || strings.Contains(text, "default:\n\t\tres, errAudit = executaHTTPAudit") {
		t.Fatal("el default de MCP encara cau a http_audit")
	}
}

func TestSecretsConfigNoSurten(t *testing.T) {
	dir := t.TempDir()
	secret := "dummy-secret-VALUE-do-not-leak-xyz"
	cred := filepath.Join(dir, ".credentials.json")
	if err := os.WriteFile(cred, []byte(`{"token":"`+secret+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(cred, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(cred, 0o600) })
	obert := false
	orig := lstatConfig
	lstatConfig = func(ruta string) (os.FileInfo, error) {
		if strings.Contains(ruta, ".credentials.json") {
			// Lstat no ha d'obrir el fitxer: si algú el llegeix, el secret sortiria.
		}
		return orig(ruta)
	}
	t.Cleanup(func() { lstatConfig = orig })
	f := lstatConfigFitxer(cred)
	if !f.Existeix {
		t.Fatal("Lstat havia de veure el fitxer tot i chmod 000")
	}
	raw, _ := json.Marshal(f)
	if strings.Contains(string(raw), secret) {
		t.Fatal("el secret ha sortit a l'inventari")
	}
	_ = obert
	casa := t.TempDir()
	n := &node{casa: casa}
	n.desaRegistreDefensa(tipusAIConnections, f.Nivell, []fitxerConfig{f})
	reg, _ := os.ReadFile(filepath.Join(casa, fitxerRegistreDef))
	if strings.Contains(string(reg), secret) {
		t.Fatal("el secret ha sortit al registre")
	}
}

func TestAppsAprovadesLocalIAlertes(t *testing.T) {
	o := nouEntornOrg(t)
	cami := filepath.Join(t.TempDir(), "ollama")
	if err := os.WriteFile(cami, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, body := o.post("/api/defensa/aprova", `{"cami":"`+cami+`","nom":"ollama","serveis":["Ollama"]}`); code != 200 {
		t.Fatalf("aprova: %d %s", code, body)
	}
	fi, err := os.Lstat(filepath.Join(o.casa, fitxerAppsAprovades))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos %o", fi.Mode().Perm())
	}
	if !o.n.carregaAppsAprovades().aprovada(o.n.workspaceActiuID(), cami, "Ollama") {
		t.Fatal("no aprovada")
	}
	sock := socketLocal{Proto: "tcp", Adreca: "0.0.0.0", Port: 11434, Proces: "ollama", Cami: cami, Exposat: true}
	trob := classificaPort(sock, []appIA{{Nom: "ollama", Cami: cami, Servei: "Ollama", Aprovada: true, Coneguda: true}})
	if trob.Nivell != nivellAlert {
		t.Fatalf("aprovar no pot silenciar exposició: %+v", trob)
	}
	if nivellConnexioIA(true, true) != nivellAlert {
		t.Fatal("una app aprovada amb exposició LAN ha de restar en alert a ai_connections")
	}
	if nivellConnexioIA(true, false) != nivellOK {
		t.Fatal("una app aprovada sense exposició pot ser ok")
	}
	if nivellConnexioIA(false, true) != nivellAlert {
		t.Fatal("exposició sense aprovació ha de ser alert")
	}
	if code, body := o.post("/api/defensa/revoca", `{"cami":"`+cami+`"}`); code != 200 {
		t.Fatalf("revoca: %d %s", code, body)
	}
	if o.n.carregaAppsAprovades().aprovada(o.n.workspaceActiuID(), cami, "Ollama") {
		t.Fatal("encara aprovada")
	}
	code, body := o.get("/api/organismes/exporta?id=" + organismeInicial)
	if code == 200 && strings.Contains(body, "ai-approved-apps") {
		t.Fatal("export no pot portar ai-approved-apps")
	}
}

func TestPanellFormatDefensaSenseRaw(t *testing.T) {
	format, err := panellNouFS.ReadFile("panell/nou/format.js")
	if err != nil {
		t.Fatal(err)
	}
	app, _ := panellNouFS.ReadFile("panell/nou/app.js")
	s := string(format) + string(app)
	if !strings.Contains(string(format), "defensaDe") || !strings.Contains(string(app), "cartaDefensa") {
		t.Fatal("falta branca defensiva")
	}
	if strings.Contains(string(app), "innerHTML") || strings.Contains(s, "Cursor") {
		t.Fatal("innerHTML o Cursor")
	}
	cmd := exec.Command("node", "-e", `
const FORMAT = require('./panell/nou/format.js');
const nota = {clau:'evidencia/ai-processes/1', valor:'[EVIDENCE] x\ntipus: ai_processes\n{"tipus":"ai_processes","nivell":"warn","coverage":"partial","apps":1,"observades":2}\n'};
const p = FORMAT.parseNota(nota);
if (p.tipus !== 'defensa') { console.error('tipus', p.tipus); process.exit(1); }
const out = JSON.stringify(p.defensa);
if (out.includes('[EVIDENCE]') || /[a-f0-9]{64}/.test(out)) { console.error(out); process.exit(1); }
`)
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("format node: %v %s", err, out)
	}
}

func TestVersioApp0060(t *testing.T) {
	if versioApp != "0.06.12" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.06.12 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
}

func TestNotesDefensaNoSincronitzenColonia(t *testing.T) {
	o := nouEntornOrg(t)
	raw := `{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"DefSync","missio":"m","plantilla_origen":"integral-defense","regles_humanes":[],"governanca":{"eines_permeses":["9x_estat"],"requereix_evidencia":true},"execucio":{"versio":1,"dominis_autoritzats":[],"comprovacions":[{"id":"ai-processes","tipus":"ai_processes","desa_evidencia":true}],"exploracio":{"activa":false,"interval_minuts":60,"comprovacions":["ai-processes"],"canvis_pendents":0}}}}`
	code, body := o.post("/api/organismes/importa", raw)
	if code != 200 {
		t.Fatalf("importa: %d %s", code, body)
	}
	v := llegeixVistaOrg(t, body)
	id := v.ID
	if id == "" || id == organismeInicial {
		t.Fatalf("id organisme: %s", body)
	}
	notaDef := etiquetaEvidence + " " + notaDefensa + "\ntipus: ai_processes\n{\"tipus\":\"ai_processes\",\"nivell\":\"warn\"}\n"
	if !o.n.desaEvidenciaOrganisme(id, "evidencia/ai-processes/1", notaDef) {
		t.Fatal("no s'ha desat la nota defensiva")
	}
	if !o.n.desaEvidenciaOrganisme(id, "nota-normal", "una nota normal") {
		// desaEvidenciaOrganisme refuses overwrite and uses evidencia path; write via memory API
	}
	p := &portaMCP{n: o.n, ambit: id}
	m, err := p.carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	if m.Entrades == nil {
		m.Entrades = map[string]entradaMemoria{}
	}
	m.Entrades["nota-normal"] = entradaMemoria{Clau: "nota-normal", Valor: "una nota normal", Autor: "huma", NodeOrigen: o.n.cfg.Node, Actualitzat: ara(o.n.ara()), Versio: 1}
	if err := desaJSON(o.n.casa, p.fitxerMemoriaActual(), m); err != nil {
		t.Fatal(err)
	}
	est := &perimetre.EstatColonia{}
	o.n.sincronitzaOrganismes(est)
	pub, ok := est.OrganismesMCP[id]
	if !ok {
		t.Fatal("l'organisme no s'ha publicat")
	}
	for _, mem := range pub.Memoria {
		if esNotaDefensa(mem.Clau, mem.Valor) {
			t.Fatalf("nota defensiva sincronitzada: %+v", mem)
		}
	}
	trobat := false
	for _, mem := range pub.Memoria {
		if mem.Clau == "nota-normal" {
			trobat = true
		}
	}
	if !trobat {
		t.Fatalf("la nota normal havia de sincronitzar-se: %+v", pub.Memoria)
	}
}

func TestPanellCopiaDefensaI18n(t *testing.T) {
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	if strings.Contains(s, "t('copied')") && strings.Contains(s, "defaprova") {
		if !strings.Contains(s, "t('def.authorized')") {
			t.Fatal("aprovar una app ha de dir Authorized")
		}
	}
	if strings.Contains(s, "def.homeAlerts', { n: 1 }") {
		t.Fatal("el recompte d'alertes d'Inici no pot ser fix")
	}
	if strings.Contains(s, "x.motiu ? p('petit suau', x.motiu)") {
		t.Fatal("el motiu del port no pot sortir en anglès cru")
	}
	if !strings.Contains(s, "motiuPort") || !strings.Contains(s, "compteNivellDefensa") {
		t.Fatal("falten motiuPort o compteNivellDefensa")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/i18n.js")
	text := string(tx)
	for _, k := range []string{"def.authorized", "def.motiuDesconegut", "def.motiuConsola"} {
		if !strings.Contains(text, k) {
			t.Errorf("falta %s", k)
		}
	}
}

func TestCollectoresLocalsNoPetan(t *testing.T) {
	n := &node{casa: t.TempDir()}
	if _, err := executaAIProcesses(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	if _, err := executaAIPorts(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	if _, err := executaAIConnections(context.Background(), n); err != nil {
		t.Fatal(err)
	}
}

func TestEscoltaLoopbackEncara(t *testing.T) {
	if adrecaLoopback("127.0.0.1:18790") != true {
		t.Fatal("18790 loopback")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ln.Close()
}
