//go:build !js

package main

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// 1 i 2. La primera vegada: el que escriu la persona és l'única regla.
func TestComencaPrimeraVegada(t *testing.T) {
	o := nouEntornOrg(t)
	vista := func() (v struct {
		vistaOrg
		Primera bool           `json:"primera_vegada"`
		Notes   map[string]int `json:"notes"`
	}) {
		t.Helper()
		code, body := o.get("/api/organismes")
		if code != 200 || json.Unmarshal([]byte(body), &v) != nil {
			t.Fatalf("%d %s", code, body)
		}
		return v
	}
	if !vista().Primera {
		t.Fatal("una casa nova és la primera vegada")
	}
	for cos, vol := range map[string]string{
		`{"nom":"","regla":"x"}`:                                                         "peticio",
		`{"nom":"El meu context","regla":"  "}`:                                          "peticio",
		`{"nom":"El meu context","regla":"ghp_abcdef` + `ghijklmnop"}`:                   errSecret,
		`{"nom":"El meu context","regla":"` + strings.Repeat("a", maxTextRegla+1) + `"}`: "peticio",
	} {
		if code, body := o.post("/api/organismes/comenca", cos); code != 400 || !strings.Contains(body, `"codi":"`+vol+`"`) {
			t.Errorf("%.60s: %d %s", cos, code, body)
		}
	}
	if _, err := os.Lstat(filepath.Join(o.casa, fitxerOrganismes)); err == nil || !vista().Primera {
		t.Fatal("una petició refusada ha deixat rastre")
	}
	if code, body := o.post("/api/organismes/comenca", `{"nom":"El meu context","regla":" Respon-me en català. "}`); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	v := vista()
	if v.Primera || v.ActiuID != organismeInicial || len(v.Organismes) != 1 || v.Organismes[0].Nom != "El meu context" ||
		len(v.Organismes[0].ReglesHumanes) != 1 || v.Organismes[0].ReglesHumanes[0].Regla != "Respon-me en català." {
		t.Fatalf("%+v", v)
	}
	if code, body := o.post("/api/organismes/comenca", `{"nom":"Un altre","regla":"x"}`); code != http.StatusConflict {
		t.Fatalf("dues vegades: %d %s", code, body)
	}
}

func TestComencaNoTrepitjaRes(t *testing.T) {
	// Amb una nota d'abans, no és la primera vegada i les regles de sèrie es conserven.
	o := nouEntornOrg(t)
	if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"k","valor":"v"}`); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	if code, _ := o.post("/api/organismes/comenca", `{"nom":"x","regla":"y"}`); code != http.StatusConflict {
		t.Fatalf("amb una nota: %d", code)
	}
	if reg, err := o.n.carregaOrganismes(); err != nil || len(reg.Organismes[0].ReglesHumanes) != 2 {
		t.Fatalf("%+v %v", reg, err)
	}
	// Sense «regla» no en desa cap: qui comença per una nota no rep les de sèrie.
	o = nouEntornOrg(t)
	if code, body := o.post("/api/organismes/comenca", `{"nom":"x"}`); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	if reg, err := o.n.carregaOrganismes(); err != nil || len(reg.Organismes[0].ReglesHumanes) != 0 {
		t.Fatalf("%+v %v", reg, err)
	}
}

// 3. La còpia més recent, i només les que ha fet 9xADN.
func TestUltimaCopiaClient(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "claude_desktop_config.json")
	if c := ultimaCopiaClient(ruta); c != "" {
		t.Fatal(c)
	}
	escriuT(t, ruta, `{"mcpServers":{}}`)
	servidor := map[string]any{"command": "x"}
	t0 := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)
	res := connectaClientMCP("claude", ruta, servidor, t0)
	if res.Copia == "" || ultimaCopiaClient(ruta) != res.Copia {
		t.Fatalf("%+v, %s", res, ultimaCopiaClient(ruta))
	}
	res = desconnectaClientMCP("claude", ruta, t0.Add(time.Hour))
	escriuT(t, ruta+".zzz.9xadn.bak", "aliena")
	escriuT(t, ruta+".20991231-000000.bak", "aliena")
	if res.Copia == "" || ultimaCopiaClient(ruta) != res.Copia {
		t.Fatalf("%+v, %s", res, ultimaCopiaClient(ruta))
	}
}

// 4. El panell nou a "/", el d'abans a "/tecnic" i la lletra, tot del binari.
func TestPanellNouServit(t *testing.T) {
	o := nouEntornOrg(t)
	_, pag := o.get("/")
	if !strings.Contains(pag, "/nou/app.js") || strings.Contains(pag, "/panell.js") {
		t.Fatal("/ no és el panell nou")
	}
	if _, tec := o.get("/tecnic"); !strings.Contains(tec, "/panell.js") {
		t.Fatal("/tecnic no és el panell d'abans")
	}
	rutes := regexp.MustCompile(`(?:href|src)="(/nou/[^"]+)"`).FindAllStringSubmatch(pag, -1)
	if len(rutes) != len(fitxersPanellNou) {
		t.Fatalf("la pàgina demana %d fitxers i se'n serveixen %d", len(rutes), len(fitxersPanellNou))
	}
	for _, r := range append(rutes, []string{"", "/nou/inter-tight.woff2"}, []string{"", "/nou/inter-tight.OFL.txt"}, []string{"", "/favicon.svg"}, []string{"", "/favicon.ico"}) {
		if code, cos := o.get(r[1]); code != 200 || cos == "" {
			t.Errorf("%s: %d", r[1], code)
		}
	}
	if !strings.Contains(pag, `href="/favicon.svg"`) {
		t.Fatal("la pàgina no demana /favicon.svg")
	}
	res, err := http.Get(o.c.base + "/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	csp := res.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "font-src 'self'") || !strings.Contains(csp, "default-src 'none'") || strings.Contains(csp, "unsafe") {
		t.Fatal(csp)
	}
}

func TestPanellNouSenseHTMLNiRecursosExterns(t *testing.T) {
	err := fs.WalkDir(panellNouFS, "panell/nou", func(f string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if strings.HasSuffix(f, ".ico") || strings.HasSuffix(f, ".webp") {
			return nil
		}
		raw, _ := panellNouFS.ReadFile(f)
		s := strings.ReplaceAll(string(raw), "http://www.w3.org/2000/svg", "")
		net := strings.ReplaceAll(strings.ReplaceAll(s, "https://claude.ai/download", ""), "https://grok.com", "")
		for _, prohibit := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval(", "new Function", "http://", "https://", "@import", "style=", ".style.", "<script>", " onclick="} {
			if strings.Contains(net, prohibit) {
				t.Errorf("%s conté %q", f, prohibit)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPanellNouTextos(t *testing.T) {
	llegeix := func(f string) string {
		raw, err := panellNouFS.ReadFile("panell/nou/" + f)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	te, claus := map[string]bool{}, ""
	for _, m := range regexp.MustCompile(`(?m)^\s*'([\w.-]+)': \[(.*)\],$`).FindAllStringSubmatch(llegeix("i18n.js"), -1) {
		te[m[1]] = true
		claus += " " + m[1]
	}
	app := llegeix("app.js")
	for _, m := range regexp.MustCompile(`'((?:[a-z]+|x)\.[A-Za-z0-9_-]+)'`).FindAllStringSubmatch(app, -1) {
		if pre, _, _ := strings.Cut(m[1], "."); slices.Contains([]string{"act", "ai", "c", "e", "ext", "foot", "home", "mem", "nav", "ob", "org", "see", "set", "t", "tpln", "x"}, pre) && !te[m[1]] && !(strings.Contains(app, m[0]+" + ") && strings.Contains(claus, " "+m[1])) {
			t.Errorf("app.js demana %q i no hi és", m[1])
		}
	}
}

// El que el panell diu que llegeix una IA és el que el motor li dona.
func TestAccesIgualQueElMotor(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("cal node per executar acces.js")
	}
	o := nouEntornOrg(t)
	c := o.c
	notes := []struct{ clau, valor, projecte, tier string }{
		{"Preu final", "12.400 € sense IVA; abans EUR 9,50 i $3.", "Tramuntana", ""},
		{"Contacte", "Clara, clara@tramuntana.example, i 85€/hora", " TRAMUNTANA ", ""},
		{"Reunió", "Dimarts 12 de gener a les 10. 4 hores.", "Vidal", ""},
		{"Sense projecte", "1 200 euros i 5 eurs", "", ""},
		{"Arxivada", "Vell: 10 USD / EUR, a.b+c@d-e.co.uk", "Tramuntana", "archive"},
		{"Preu 50 €", "a la clau", "Vidal", ""},
		{"Espai dur", "12\u00a0€ i 12\u2009€", "Vidal", ""},
		{"Altres imports", "12.400 euros; 12.400\u00a0€; 12.400\u202f€; 15 k€; 12 400 €; 15 mil euros; 12.000-15.000 €", "Vidal", ""},
		{"Criteri", "9xADN criteri\nProjecte: Vidal\nRegla: mai menys de 100 gbp", "", ""},
	}
	for _, x := range notes {
		cos, _ := json.Marshal(map[string]any{"accio": "crea", "clau": x.clau, "valor": x.valor, "projecte": x.projecte, "tier": x.tier})
		if code, body := postMemoria(c, string(cos)); code != 200 {
			t.Fatalf("%s: %d %s", x.clau, code, body)
		}
	}
	_, mem := c.fes("GET", "/api/memoria", "", "", "same-origin", "", "")
	for _, mapa := range []string{
		`{}`,
		`{"grok-build":{}}`,
		`{"grok-build":{"projectes_permesos":["tramuntana"]}}`,
		`{"grok-build":{"projectes_permesos":["Vidal"],"amaga_imports":true}}`,
		`{"grok-build":{"amaga_imports":true,"amaga_correus":true,"nivell_maxim":"core"}}`,
		`{"*":{"amaga_correus":true},"claude-desktop":{"projectes_permesos":["Vidal"]}}`,
		`{"*":{"amaga_correus":true},"grok-build":{"amaga_imports":true}}`,
	} {
		if code, body := c.fes("POST", "/api/organismes/edita", "", "http://"+c.host, "same-origin", "application/json", `{"id":"`+organismeInicial+`","acces_assistents":`+mapa+`}`); code != 200 {
			t.Fatalf("%s: %d %s", mapa, code, body)
		}
		// El motor: tot el que rep Grok Build si demana també l'arxiu.
		r := assistentDe(&portaMCP{n: o.n, bustia: o.e.bustia}, "grok-shell").Call(t.Context(), "9x_memoria_llegeix", json.RawMessage(`{"inclou_arxiu":true}`))
		motor := []string{}
		for _, x := range r.Valor.(map[string]any)["entrades"].([]entradaLlegida) {
			motor = append(motor, x.Clau+"\n"+x.Valor)
		}
		slices.Sort(motor)
		// El panell: el mateix fitxer que fa servir el navegador.
		cmd := exec.Command(node, "-e", `
			const A = require('./panell/nou/acces.js'), [notes, mapa, ti, tc] = JSON.parse(require('fs').readFileSync(0, 'utf8'));
			const pol = A.politica(mapa, 'grok-build'), text = x => A.trossos(x, pol).map(q => q.tapa ? (q.tapa === 'import' ? ti : tc) : q.x).join('');
			const out = notes.filter(n => A.veu(n, pol)).map(n => {
				const r = text(n.clau) + '\n' + text(n.valor);
				if ((A.lectura(n, pol) === 'tapa') !== (r !== n.clau + '\n' + n.valor)) throw new Error('lectura: ' + n.clau);
				return r;
			});
			console.log(JSON.stringify(out));`)
		var vist struct {
			Notes json.RawMessage `json:"notes"`
		}
		_ = json.Unmarshal([]byte(mem), &vist)
		entrada, _ := json.Marshal([]any{vist.Notes, json.RawMessage(mapa), textImportAmagat, textCorreuAmagat})
		cmd.Stdin = strings.NewReader(string(entrada))
		raw, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v %s", mapa, err, raw)
		}
		panell := []string{}
		if err := json.Unmarshal(raw, &panell); err != nil {
			t.Fatal(err)
		}
		slices.Sort(panell)
		if !slices.Equal(motor, panell) {
			t.Errorf("%s\nmotor:  %q\npanell: %q", mapa, motor, panell)
		}
	}
}

func assistentDe(p *portaMCP, nom string) *portaObservada {
	o := &portaObservada{p: p}
	raw, _ := json.Marshal(map[string]string{"name": nom})
	o.MCPInicialitzat(raw)
	return o
}
