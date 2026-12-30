//go:build !js

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fp = "propietari-fp-0001"

type entorn struct {
	t      *testing.T
	arrel  string
	bustia string
}

func nouEntorn(t *testing.T) *entorn {
	arrel := t.TempDir()
	return &entorn{t: t, arrel: arrel, bustia: filepath.Join(arrel, "bustia")}
}

func (e *entorn) casa(n string) string { return filepath.Join(e.arrel, n) }

// cli runs one command and returns exit code, stdout and stderr.
func cli(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func (e *entorn) ok(args ...string) map[string]any {
	e.t.Helper()
	code, out, errb := cli(e.t, args...)
	if code != 0 {
		e.t.Fatalf("%v: codi %d, stderr %q, stdout %q", args, code, errb, out)
	}
	m := map[string]any{}
	if strings.TrimSpace(out) != "" {
		if err := json.Unmarshal([]byte(out), &m); err != nil {
			e.t.Fatalf("%v: sortida no JSON: %q", args, out)
		}
	}
	return m
}

func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

func (e *entorn) estat(casa string) resum {
	e.t.Helper()
	code, out, errb := cli(e.t, "estat", "--casa", e.casa(casa), "--bustia", e.bustia)
	if code != 0 {
		e.t.Fatalf("estat: %d %s", code, errb)
	}
	var r resum
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		e.t.Fatal(err)
	}
	return r
}

func (e *entorn) dos() {
	e.t.Helper()
	e.ok("inicialitza", "--casa", e.casa("a"), "--node", "nuvol:vps", "--propietari", fp, "--organs", "xarxa_24x7")
	e.ok("inicialitza", "--casa", e.casa("b"), "--node", "dispositiu:portatil", "--propietari", fp, "--organs", "fitxers_locals")
	a, b := llegeixCfg(e.t, e.casa("a")), llegeixCfg(e.t, e.casa("b"))
	e.ok("aparella", "--casa", e.casa("a"), "--node", b.Node, "--x25519", b.X25519, "--ed25519", b.Ed25519, "--bustia", e.bustia)
	e.ok("aparella", "--casa", e.casa("b"), "--node", a.Node, "--x25519", a.X25519, "--ed25519", a.Ed25519, "--classe", "nuvol", "--bustia", e.bustia)
}

func llegeixCfg(t *testing.T, casa string) config {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(casa, fitxerNode))
	if err != nil {
		t.Fatal(err)
	}
	var c config
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func primeraPendent(t *testing.T, r resum, tipus string) string {
	t.Helper()
	for _, p := range r.Pendents {
		if string(p.Tipus) == tipus && !p.Aprovada {
			return p.ID
		}
	}
	t.Fatalf("cap aprovació pendent de tipus %s: %+v", tipus, r.Pendents)
	return ""
}

func TestInicialitzaPermisosIAparellament(t *testing.T) {
	e := nouEntorn(t)
	out := e.ok("inicialitza", "--casa", e.casa("a"), "--node", "Nuvol:VPS", "--propietari", fp)
	if str(out, "node") != "nuvol:vps" || str(out, "x25519") == "" || str(out, "ed25519") == "" {
		t.Fatalf("sortida: %v", out)
	}
	for _, f := range []string{fitxerNode, fitxerX, fitxerEd, fitxerEstat} {
		fi, err := os.Stat(filepath.Join(e.casa("a"), f))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("%s té permisos %o", f, fi.Mode().Perm())
		}
	}
	// node.json never holds a private key.
	raw, _ := os.ReadFile(filepath.Join(e.casa("a"), fitxerNode))
	for _, k := range []string{fitxerX, fitxerEd} {
		priv, _ := os.ReadFile(filepath.Join(e.casa("a"), k))
		if bytes.Contains(raw, bytes.TrimSpace(priv)) {
			t.Fatalf("clau privada dins node.json")
		}
	}
	if code, _, _ := cli(t, "inicialitza", "--casa", e.casa("a"), "--node", "nuvol:vps", "--propietari", fp); code == 0 {
		t.Fatal("reinicialitzar hauria de fallar")
	}
	for _, dolent := range [][]string{
		{"inicialitza", "--casa", e.casa("x"), "--node", "tercer:algu", "--propietari", fp},
		{"inicialitza", "--casa", e.casa("x"), "--node", "nuvol:*", "--propietari", fp},
		{"inicialitza", "--casa", e.casa("x"), "--node", "nuvol:x", "--propietari", "curt"},
		{"inicialitza", "--casa", e.casa("x"), "--node", "nuvol:x", "--propietari", fp, "--classe", "public"},
	} {
		if code, _, _ := cli(t, dolent...); code == 0 {
			t.Errorf("%v hauria de fallar", dolent)
		}
	}
	if code, _, _ := cli(t, "aparella", "--casa", e.casa("a"), "--node", "dispositiu:b", "--x25519", "AAAA", "--ed25519", "AAAA"); code == 0 {
		t.Error("clau curta acceptada")
	}
	if code, _, _ := cli(t, "aparella", "--casa", e.casa("a"), "--node", "nuvol:vps", "--x25519", str(out, "x25519"), "--ed25519", str(out, "ed25519")); code == 0 {
		t.Error("aparellar-se amb si mateix acceptat")
	}
}

func TestDosNodesCLI(t *testing.T) {
	e := nouEntorn(t)
	e.dos()

	// Germinació: primer queda pendent d'aprovació.
	g := e.ok("germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "mirar la carpeta de projectes", "--organs", "fitxers_locals")
	if str(g, "resultat") != "pendent_aprovacio" || str(g, "solicitud") == "" {
		t.Fatalf("germina: %v", g)
	}
	sol := str(g, "solicitud")
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", sol, "--decisio", "aprova")
	p := e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	germ, _ := p["brots_germinats"].([]any)
	if len(germ) != 1 {
		t.Fatalf("pols del pare no ha germinat: %v", p)
	}
	brotID := germ[0].(string)

	// El .9x de la bústia no porta el propòsit en clar.
	_ = filepath.Walk(e.bustia, func(path string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() && strings.HasSuffix(path, ".9x") {
			raw, _ := os.ReadFile(path)
			if bytes.Contains(raw, []byte("projectes")) {
				t.Errorf("contingut en clar a %s", path)
			}
		}
		return nil
	})

	// El portàtil el recull i queda en quarantena esperant l'aprovació.
	pb := e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if pb["brots_rebuts"].(float64) != 1 {
		t.Fatalf("pols del fill: %v", pb)
	}
	rb := e.estat("b")
	if len(rb.Brots) != 1 || rb.Brots[0].Estat != "quarantena" || rb.Brots[0].PareID != "organisme-arrel" {
		t.Fatalf("estat fill: %+v", rb.Brots)
	}
	solAct := primeraPendent(t, rb, "activa")
	// Un altre pols no crea una segona sol·licitud.
	e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if n := len(e.estat("b").Pendents); n != 1 {
		t.Fatalf("sol·licituds duplicades: %d", n)
	}
	e.ok("aprova", "--casa", e.casa("b"), "--bustia", e.bustia, "--solicitud", solAct, "--decisio", "aprova")
	pb = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if pb["brots_activats"].(float64) != 1 || e.estat("b").Brots[0].Estat != "actiu" {
		t.Fatalf("activació: %v", pb)
	}

	// Pol·linització: el fill publica un delta i el pare l'absorbeix.
	e.ok("delta", "--casa", e.casa("b"), "--bustia", e.bustia, "--brot", brotID, "--resum", "carpeta mirada")
	pa := e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	if pa["deltes_absorbits"].(float64) != 1 {
		t.Fatalf("delta: %v", pa)
	}
	ra := e.estat("a")
	if len(ra.Brots) != 1 || len(ra.Brots[0].Coneixement) != 1 || ra.Brots[0].Coneixement[0].ResumEstat != "carpeta mirada" {
		t.Fatalf("memòria del pare: %+v", ra.Brots)
	}

	// Aturada global publicada pel pare i vista pel fill al següent pols.
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--decisio", "atura_tot")
	pb = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if pb["aturat"] != true || pb["ordres_atura_tot_noves"].(float64) != 1 {
		t.Fatalf("aturada global: %v", pb)
	}
	rb = e.estat("b")
	if !rb.Aturat || rb.Brots[0].Estat != "aturat" || rb.Cadena != "verificada" {
		t.Fatalf("estat després d'aturar: %+v", rb)
	}
	// Germinar mentre està aturat es denega.
	if code, out, _ := cli(t, "germina", "--casa", e.casa("b"), "--bustia", e.bustia, "--desti", "nuvol:vps", "--proposit", "una altra feina"); code == 0 || !strings.Contains(out, "aturada_emergencia") {
		t.Fatalf("germinar aturat: %d %s", code, out)
	}
	// Reprendre: l'ordre ja vista no torna a congelar.
	e.ok("repren", "--casa", e.casa("b"), "--bustia", e.bustia)
	pb = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if pb["aturat"] != false {
		t.Fatalf("represa desftea per l'ordre antiga: %v", pb)
	}
	if rb = e.estat("b"); rb.Aturat || rb.Brots[0].Estat != "aturat" || rb.Cadena != "verificada" {
		t.Fatalf("després de reprendre: %+v", rb)
	}

	// Apoptosi per propòsit complert: un brot terminal no canvia mai, ni amb
	// l'aturada global.
	e2 := nouEntorn(t)
	e2.dos()
	g = e2.ok("germina", "--casa", e2.casa("a"), "--bustia", e2.bustia, "--desti", "dispositiu:portatil", "--proposit", "feina curta")
	e2.ok("aprova", "--casa", e2.casa("a"), "--bustia", e2.bustia, "--solicitud", str(g, "solicitud"), "--decisio", "aprova")
	e2.ok("pols", "--casa", e2.casa("a"), "--bustia", e2.bustia)
	e2.ok("pols", "--casa", e2.casa("b"), "--bustia", e2.bustia)
	e2.ok("aprova", "--casa", e2.casa("b"), "--bustia", e2.bustia, "--solicitud", primeraPendent(t, e2.estat("b"), "activa"), "--decisio", "aprova")
	e2.ok("pols", "--casa", e2.casa("b"), "--bustia", e2.bustia)
	id := e2.estat("b").Brots[0].ID
	e2.ok("completa", "--casa", e2.casa("b"), "--brot", id)
	if e2.estat("b").Brots[0].Estat != "completat" {
		t.Fatal("no completat")
	}
	e2.ok("aprova", "--casa", e2.casa("a"), "--bustia", e2.bustia, "--decisio", "atura_tot")
	e2.ok("pols", "--casa", e2.casa("b"), "--bustia", e2.bustia)
	if rb := e2.estat("b"); !rb.Aturat || rb.Brots[0].Estat != "completat" {
		t.Fatalf("un brot completat ha canviat: %+v", rb)
	}
}

func TestGerminaAmbAprovacioExplicitaIDenegacio(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	g := e.ok("germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "feina u")
	sol := str(g, "solicitud")
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", sol, "--decisio", "aprova")
	g = e.ok("germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "feina u", "--aprovacio", sol)
	if str(g, "resultat") != "permes" || str(g, "brot") == "" {
		t.Fatalf("germina amb aprovació: %v", g)
	}
	g = e.ok("germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "feina dos")
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", str(g, "solicitud"), "--decisio", "denega")
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	if n := len(e.estat("a").Brots); n != 1 {
		t.Fatalf("una germinació denegada ha creat brot: %d", n)
	}
	// Fora del perímetre: un tercer no aparellat.
	code, out, _ := cli(t, "germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:alie", "--proposit", "feina tres")
	if code != 3 || !strings.Contains(out, "fora_perimetre") {
		t.Fatalf("tercer: %d %s", code, out)
	}
	// Secret al propòsit: denegat.
	code, out, _ = cli(t, "germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "fes servir bearer "+"abcdef"+"ghijklmnop1")
	if code != 3 || !strings.Contains(out, "clau_exposada") {
		t.Fatalf("secret: %d %s", code, out)
	}
}

// desaASafata leaves raw in the tray of node, named by its own hash, as the mailbox does.
func desaASafata(t *testing.T, bustiaDir, node, sub string, raw []byte) {
	t.Helper()
	sum := sha256.Sum256([]byte("9xadn/bustia/id|" + node))
	dir := filepath.Join(bustiaDir, sub, hex.EncodeToString(sum[:]))
	if sub != "brots" {
		dir = filepath.Join(bustiaDir, sub)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(raw)
	if err := os.WriteFile(filepath.Join(dir, hex.EncodeToString(h[:])+".9x"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestBrotIOrdreFalsificatsDescartats(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	// Un brot legítim arriba al portàtil.
	g := e.ok("germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "feina signada")
	e.ok("aprova", "--casa", e.casa("a"), "--bustia", e.bustia, "--solicitud", str(g, "solicitud"), "--decisio", "aprova")
	e.ok("pols", "--casa", e.casa("a"), "--bustia", e.bustia)
	safata := filepath.Join(e.bustia, "brots")
	var original string
	_ = filepath.Walk(safata, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			original = p
		}
		return nil
	})
	raw, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(original)
	// Alterat: un bit girat al final (cos xifrat o signatura).
	alterat := bytes.Clone(raw)
	alterat[len(alterat)-1] ^= 0x01
	desaASafata(t, e.bustia, "dispositiu:portatil", "brots", alterat)
	// Signat per un node no aparellat amb el portàtil.
	e.ok("inicialitza", "--casa", e.casa("c"), "--node", "nuvol:altre", "--propietari", fp)
	c, _ := obreNode(e.casa("c"), "", nil)
	_, b, _ := brotDeProva(t, c)
	desaASafata(t, e.bustia, "dispositiu:portatil", "brots", b)

	pb := e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if pb["brots_rebuts"].(float64) != 0 || pb["descartats"].(float64) != 2 {
		t.Fatalf("brots falsificats acceptats: %v", pb)
	}

	// Una ordre d'aturada no signada per cap node conegut no congela res.
	desaASafata(t, e.bustia, "", "ordres/atura_tot", b)
	pb = e.ok("pols", "--casa", e.casa("b"), "--bustia", e.bustia)
	if pb["aturat"] == true || pb["ordres_atura_tot_noves"].(float64) != 0 {
		t.Fatalf("ordre estranya acceptada: %v", pb)
	}
}

func TestNotificadorRemot(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	rebut := make(chan []byte, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		rebut <- b
	}))
	defer srv.Close()
	t.Setenv("XEN_NODE_NOTIFICA_URL", srv.URL+"/avisos")
	t.Setenv("XEN_NODE_NOTIFICA_HOSTS", "127.0.0.1")
	// The notifier refuses plain http unless loopback is explicitly allowed,
	// and XEN_NODE does not allow it: so this must NOT send, and must not fail.
	g := e.ok("germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "feina amb avis")
	if str(g, "resultat") != "pendent_aprovacio" || g["avis_remot"] == true {
		t.Fatalf("%v", g)
	}
	select {
	case <-rebut:
		t.Fatal("http sense TLS enviat")
	default:
	}
	t.Setenv("XEN_NODE_NOTIFICA_URL", "https://dolent.example/avisos")
	t.Setenv("XEN_NODE_NOTIFICA_HOSTS", "altre.example")
	if _, err := notificadorDe(); err != ErrNotificador {
		t.Fatalf("llista blanca: %v", err)
	}
	_ = context.Background()
}

// brotDeProva seals and signs some blocks as n, for n itself.
func brotDeProva(t *testing.T, n *node) (*node, []byte, bool) {
	t.Helper()
	raw, err := n.segellaPerTots(map[string][]byte{blocOrdre: []byte(`{"ordre":"atura_tot"}`)})
	if err != nil {
		t.Fatal(err)
	}
	return n, raw, true
}

func TestEstatColoniaPerNodeSegellatIRebuigAlteracio(t *testing.T) {
	e := nouEntorn(t)
	e.dos()

	// Dos nodes escriuen concurrentment germinacions a la mateixa bústia.
	done := make(chan error, 2)
	go func() {
		code, out, errb := cli(t, "germina", "--casa", e.casa("a"), "--bustia", e.bustia, "--desti", "dispositiu:portatil", "--proposit", "tasca secreta alpha")
		if code != 0 || !strings.Contains(out, "pendent_aprovacio") {
			done <- os.ErrInvalid
			t.Errorf("germina A: %d %s %s", code, out, errb)
			return
		}
		done <- nil
	}()
	go func() {
		code, out, errb := cli(t, "germina", "--casa", e.casa("b"), "--bustia", e.bustia, "--desti", "nuvol:vps", "--proposit", "tasca secreta beta")
		if code != 0 || !strings.Contains(out, "pendent_aprovacio") {
			done <- os.ErrInvalid
			t.Errorf("germina B: %d %s %s", code, out, errb)
			return
		}
		done <- nil
	}()
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}

	// Ambdós nodes veuen les 2 sol·licituds pendents i la cadena verificada.
	ra := e.estat("a")
	rb := e.estat("b")
	if len(ra.Pendents) != 2 || len(rb.Pendents) != 2 {
		t.Fatalf("s'han perdut sol·licituds concurrents: A=%d B=%d", len(ra.Pendents), len(rb.Pendents))
	}
	if ra.Cadena != "verificada" || rb.Cadena != "verificada" {
		t.Fatalf("cadena no verificada: A=%s B=%s", ra.Cadena, rb.Cadena)
	}

	// Cap JSON en clar dins estat/: només 2 fitxers .9x opacs.
	var fitxers9x []string
	_ = filepath.Walk(filepath.Join(e.bustia, "estat"), func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		if strings.HasSuffix(p, ".json") {
			t.Errorf("JSON en clar a estat/: %s", p)
		}
		if strings.HasSuffix(p, ".9x") {
			fitxers9x = append(fitxers9x, p)
			raw, _ := os.ReadFile(p)
			for _, prohibit := range []string{fp, "portatil", "vps", "propietari", "perimetre", "tasca secreta"} {
				if bytes.Contains(raw, []byte(prohibit)) {
					t.Errorf("text en clar %q trobat a %s", prohibit, p)
				}
			}
		}
		return nil
	})
	if len(fitxers9x) != 2 {
		t.Fatalf("esperats 2 fitxers .9x a estat/, obtinguts %d", len(fitxers9x))
	}

	// Alterar 1 bit d'un fitxer d'estat .9x fa fallar la lectura.
	orig, err := os.ReadFile(fitxers9x[0])
	if err != nil {
		t.Fatal(err)
	}
	alterat := bytes.Clone(orig)
	alterat[len(alterat)-1] ^= 0x01
	if err := os.WriteFile(fitxers9x[0], alterat, 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := cli(t, "estat", "--casa", e.casa("a"), "--bustia", e.bustia); code == 0 {
		t.Fatal("estat alterat hauria de ser rebutjat")
	}
	if err := os.WriteFile(fitxers9x[0], orig, 0o600); err != nil {
		t.Fatal(err)
	}

	// Un tercer node no aparellat deixa un fitxer d'estat .9x -> rebutjat.
	e.ok("inicialitza", "--casa", e.casa("c"), "--node", "nuvol:intrus", "--propietari", fp)
	c, err := obreNode(e.casa("c"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, rawC, _ := brotDeProva(t, c)
	hIntrus := sha256.Sum256([]byte("9xadn/bustia/id|nuvol:intrus"))
	estatPropDir := filepath.Dir(fitxers9x[0])
	if err := os.WriteFile(filepath.Join(estatPropDir, hex.EncodeToString(hIntrus[:])+".9x"), rawC, 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := cli(t, "estat", "--casa", e.casa("a"), "--bustia", e.bustia); code == 0 {
		t.Fatal("fitxer d'estat d'un signant desconegut hauria de ser rebutjat")
	}
}
