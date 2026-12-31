//go:build !js

package main

// Mode aplicació (PR 11): «xen-node» sense arguments, per a qui l'obre amb un
// doble clic. Prepara una carpeta privada per a aquest usuari (casa del node +
// bústia local), hi crea el node si encara no hi és, obre el panell local a
// loopback i l'ensenya al navegador per defecte. Si ja hi ha un panell obert
// per a aquesta carpeta, només torna a obrir el navegador. Cap ordre de la
// CLI no canvia: totes continuen demanant --casa i --bustia explícits.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

const (
	nodeAppDefecte  = "dispositiu:el-meu-pc"
	portApp         = portAppDefecte
	portsAppProva   = 20
	fitxerPanellURL = "panell.url"
	// XEN_NODE_SENSE_NAVEGADOR=1: no obre el navegador (proves, equips sense entorn gràfic).
	envSenseNavegador = "XEN_NODE_SENSE_NAVEGADOR"
	// XEN_NODE_DADES: carpeta de dades del mode aplicació (opcional).
	envDadesApp = "XEN_NODE_DADES"
)

// carpetaDadesApp tria la carpeta privada per usuari del mode aplicació.
func carpetaDadesApp() (string, error) {
	if d := strings.TrimSpace(os.Getenv(envDadesApp)); d != "" {
		return filepath.Abs(d)
	}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("LOCALAPPDATA"); d != "" && filepath.IsAbs(d) {
			return filepath.Join(d, "9xADN"), nil
		}
		if d, err := os.UserCacheDir(); err == nil {
			return filepath.Join(d, "9xADN"), nil
		}
	case "darwin":
		if d, err := os.UserConfigDir(); err == nil { // ~/Library/Application Support
			return filepath.Join(d, "9xADN"), nil
		}
	default:
		if d := os.Getenv("XDG_DATA_HOME"); d != "" && filepath.IsAbs(d) {
			return filepath.Join(d, "9xadn"), nil
		}
		if home != "" {
			return filepath.Join(home, ".local", "share", "9xadn"), nil
		}
	}
	if home != "" {
		return filepath.Join(home, ".9xadn"), nil
	}
	return "", errors.New("xen-node: no s'ha pogut trobar la carpeta personal de l'usuari")
}

type dadesApp struct {
	arrel, casa, bustia string
	creat               bool
}

func carpetaPrivada(p string) error {
	if fi, err := os.Lstat(p); err == nil {
		if !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return errors.New("xen-node: la carpeta de dades no és una carpeta segura")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(p, 0o700); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(p, 0o700)
	}
	return restringeixPrivatACL(p, true)
}

// preparaApp crea (si cal) la carpeta de dades i el node per defecte. És idempotent.
func preparaApp(arrel string) (dadesApp, error) {
	d := dadesApp{arrel: arrel, casa: filepath.Join(arrel, "casa"), bustia: filepath.Join(arrel, "bustia")}
	for _, p := range []string{arrel, d.casa, d.bustia} {
		if err := carpetaPrivada(p); err != nil {
			return d, err
		}
	}
	if _, err := os.Lstat(filepath.Join(d.casa, fitxerNode)); err == nil {
		return d, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return d, err
	}
	var r [8]byte
	if _, err := rand.Read(r[:]); err != nil {
		return d, err
	}
	if _, err := inicialitza(d.casa, nodeAppDefecte, "propietari-local-"+hex.EncodeToString(r[:]), organFitxers, "dispositiu"); err != nil {
		if errors.Is(err, ErrJaInicialitzat) {
			return d, nil // un altre doble clic l'ha creat alhora
		}
		return d, err
	}
	d.creat = true
	return d, nil
}

// urlPanellViu llegeix panell.url i comprova que hi ha un panell d'aquest node responent a loopback.
func urlPanellViu(arrel string) string {
	raw, err := llegeixPrivat(arrel, fitxerPanellURL)
	if err != nil {
		return ""
	}
	u := strings.TrimSpace(string(raw))
	host, ok := strings.CutPrefix(u, "http://")
	if !ok {
		return ""
	}
	host = strings.TrimSuffix(host, "/")
	h, _, err := net.SplitHostPort(host)
	if err != nil || (h != "127.0.0.1" && h != "::1" && h != "localhost") || !adrecaLoopback(host) {
		return ""
	}
	c := &http.Client{Timeout: 1500 * time.Millisecond, Transport: &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get("http://" + host + "/api/estat")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var e struct {
		Node string `json:"node"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&e) != nil || e.Node == "" {
		return ""
	}
	return "http://" + host + "/"
}

type instanciaVista struct {
	URL        string
	Versio     string
	Executable string
	Node       string
}

func sondaPortApp() instanciaVista {
	return sondaURL(fmt.Sprintf("http://127.0.0.1:%d/", portApp))
}

func sondaPortsApp() instanciaVista {
	for i := 0; i < portsAppProva; i++ {
		addr := fmt.Sprintf("127.0.0.1:%d", portApp+i)
		c, err := net.DialTimeout("tcp", addr, 80*time.Millisecond)
		if err != nil {
			continue
		}
		_ = c.Close()
		if vist := sondaURL("http://" + addr + "/"); vist.URL != "" {
			return vist
		}
	}
	return instanciaVista{}
}

func sondaURL(u string) instanciaVista {
	host, ok := strings.CutPrefix(strings.TrimSpace(u), "http://")
	if !ok {
		return instanciaVista{}
	}
	host = strings.TrimSuffix(host, "/")
	h, _, err := net.SplitHostPort(host)
	if err != nil || (h != "127.0.0.1" && h != "::1" && h != "localhost") || !adrecaLoopback(host) {
		return instanciaVista{}
	}
	c := &http.Client{Timeout: 1500 * time.Millisecond, Transport: &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get("http://" + host + "/api/estat")
	if err != nil {
		return instanciaVista{}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return instanciaVista{}
	}
	var e struct {
		Node       string `json:"node"`
		Versio     string `json:"versio"`
		Executable string `json:"executable"`
		Connexio   *struct {
			Executable string `json:"executable"`
		} `json:"connexio_mcp"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&e) != nil || e.Node == "" {
		return instanciaVista{}
	}
	exe := e.Executable
	if exe == "" && e.Connexio != nil {
		exe = e.Connexio.Executable
	}
	return instanciaVista{URL: "http://" + host + "/", Versio: e.Versio, Executable: exe, Node: e.Node}
}

func mateixExecutable(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	if err1 != nil || err2 != nil {
		return a == b
	}
	if ra, err := filepath.EvalSymlinks(aa); err == nil {
		aa = ra
	}
	if rb, err := filepath.EvalSymlinks(bb); err == nil {
		bb = rb
	}
	if runtime.GOOS == "windows" {
		if strings.EqualFold(strings.TrimPrefix(aa, `\\?\`), strings.TrimPrefix(bb, `\\?\`)) {
			return true
		}
		fa, errA := os.Stat(a)
		fb, errB := os.Stat(b)
		return errA == nil && errB == nil && os.SameFile(fa, fb)
	}
	return aa == bb
}

func clientHandoff() *http.Client {
	return &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func postaHandoff(panellURL, cami, capcalera, tok string) (int, bool) {
	base := strings.TrimSuffix(panellURL, "/")
	if base == "" {
		base = fmt.Sprintf("http://127.0.0.1:%d", portApp)
	}
	req, err := http.NewRequest(http.MethodPost, base+cami, strings.NewReader("{}"))
	if err != nil {
		return 0, false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(capcalera, tok)
	resp, err := clientHandoff().Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	return resp.StatusCode, true
}

func demanaTancaInstancia(casa, panellURL string) bool {
	tok := llegeixTokenCasa(casa)
	if tok == "" || !potEnviarToken(panellURL, tok) {
		return false
	}
	if codi, ok := postaHandoff(panellURL, "/api/relleu", capcaleraRelleu, tok); ok && codi == http.StatusOK {
		return true
	}
	codi, ok := postaHandoff(panellURL, "/api/instancia/tanca", capcaleraInstancia, tok)
	return ok && codi == http.StatusOK
}

// potEnviarToken no lliura el testimoni a un oient que només diu ser 9xADN.
// Cal que el port el tingui un executable d'aquest usuari, o que el panell
// demostri que ja coneix el testimoni. v0.06.6 no té el repte: el procés basta.
func potEnviarToken(panellURL, tok string) bool {
	if !urlPanellLocal(panellURL) {
		return false
	}
	if procesEscoltaDeConfianca(panellURL) {
		return true
	}
	return panellProvaToken(panellURL, tok)
}

func urlPanellLocal(u string) bool {
	host, ok := strings.CutPrefix(strings.TrimSuffix(strings.TrimSpace(u), "/"), "http://")
	if !ok {
		return false
	}
	h, _, err := net.SplitHostPort(host)
	return err == nil && (h == "127.0.0.1" || h == "::1" || h == "localhost") && adrecaLoopback(host)
}

func panellProvaToken(panellURL, tok string) bool {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return false
	}
	nonce := hex.EncodeToString(b[:])
	base := strings.TrimSuffix(panellURL, "/")
	adreca, err := adrecaPanell(panellURL)
	if err != nil {
		return false
	}
	resp, err := clientHandoff().Get(base + "/api/instancia/repte?n=" + nonce)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var e struct {
		MAC string `json:"mac"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&e) != nil {
		return false
	}
	return tokenIgual(e.MAC, macInstancia(tok, adreca, nonce))
}

func adrecaPanell(panellURL string) (string, error) {
	host, ok := strings.CutPrefix(strings.TrimSuffix(strings.TrimSpace(panellURL), "/"), "http://")
	if !ok || host == "" {
		return "", errors.New("adreça")
	}
	if _, _, err := net.SplitHostPort(host); err != nil {
		return "", err
	}
	return host, nil
}

func nomExecutable9xADN(cami string) bool {
	base := strings.ToLower(filepath.Base(cami))
	switch base {
	case "9xadn", "9xadn.exe",
		"xen-node", "xen-node.exe",
		"xen-node-windows-amd64", "xen-node-windows-amd64.exe",
		"xen-node-linux-amd64", "xen-node-linux-amd64.exe",
		"xen-node-darwin-amd64", "xen-node-darwin-arm64",
		"9xadn-macos-apple-silicon", "9xadn-macos-intel":
		return true
	}
	jo, err := os.Executable()
	return err == nil && mateixExecutable(cami, jo)
}

func executableActual() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	abs, err := filepath.Abs(exe)
	if err != nil {
		return exe
	}
	return abs
}

// Límits del costat que tanca. El sostre és la seva suma, perquè no
// es puguin separar del temps que esperen els altres costats.
const (
	tempsShutdownPanell = 5 * time.Second
	tempsFilFinestra    = 5 * time.Second
	tempsWebViewAturada = 5 * time.Second
	tempsAturadaApp     = tempsShutdownPanell + tempsFilFinestra + tempsWebViewAturada
)

// tempsEsperaAturada supera tempsAturadaApp. El fan servir el relleu,
// la instal·lació, la desinstal·lació i l'actualització. Qui tanca
// no usa aquest termini.
const tempsEsperaAturada = tempsAturadaApp + 5*time.Second

func esperaPanellMort(u string) bool {
	fi := time.Now().Add(tempsEsperaAturada)
	for time.Now().Before(fi) {
		if sondaURL(u).URL == "" {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return sondaURL(u).URL == ""
}

const msgInstanciaAntiga = "An older version of 9xADN is still running. Close it from the system tray icon near the clock (Quit), then open 9xADN again."

var errInstanciaAntiga = errors.New(msgInstanciaAntiga)

// resolArrencadaApp mira panell.url i el port 18790 ABANS de reobrir res.
// Mateixa versió i mateix binari: reobre. Versió o ruta diferent: aturada
// autenticada. Si la instància antiga no té el testimoni (p. ex. v0.04.5),
// torna errInstanciaAntiga perquè modeApp ho mostri de manera visible.
func resolArrencadaApp(arrel, casa string) (reobrir string, err error) {
	vist := instanciaVista{}
	if live := urlPanellViu(arrel); live != "" {
		vist = sondaURL(live)
	}
	if vist.URL == "" {
		vist = sondaPortApp()
	}
	if vist.URL == "" {
		vist = sondaPortsApp()
	}
	if vist.URL == "" {
		vist = sondaURL(fmt.Sprintf("http://127.0.0.1:%d/", portAppAntic))
	}
	if vist.URL == "" {
		return "", nil
	}
	jo, _ := os.Executable()
	if vist.Versio == versioApp && mateixExecutable(vist.Executable, jo) {
		return vist.URL, nil
	}
	// El procés anterior pot estar alliberant el port. Una sola sonda
	// fallida no vol dir que hagi sortit. Mai no es mata cap procés.
	// El termini supera l'aturada legítima: Shutdown (5 s) + WebView2 (5 s) + marge.
	antic, conegut := identitatProcesPanell(vist.URL)
	fi := araRelleu().Add(terminiRelleu)
	acceptada := false
	var acceptadaEn time.Time
	fallides := 0
	for {
		if demanaTancaInstancia(casa, vist.URL) {
			if !acceptada {
				acceptada = true
				acceptadaEn = araRelleu()
			}
		}
		if !conegut {
			if id, ok := identitatProcesPanell(vist.URL); ok {
				antic, conegut = id, true
			}
		}
		if sondaURL(vist.URL).URL == "" {
			fallides++
		} else {
			fallides = 0
		}
		viu := conegut && procesIdentitatViu(antic)
		portLliure := fallides >= sondesMortRelleu
		if acceptada && portLliure {
			// Tancament acceptat: el procés pot seguir tancant la finestra.
			// El port lliure, passada una gràcia curta, basta per continuar.
			if !viu || !araRelleu().Before(acceptadaEn.Add(graciaRelleuPort)) {
				return "", nil
			}
		}
		if !acceptada && portLliure && !viu {
			return "", nil
		}
		if !araRelleu().Before(fi) {
			if acceptada {
				if portLliure || sondaURL(vist.URL).URL == "" {
					return "", nil
				}
				return "", errors.New("xen-node: el port local de 9xADN no s'ha alliberat")
			}
			if sondaURL(vist.URL).URL != "" || viu {
				if comparaVersioApp(vist.Versio, versioApp) < 0 {
					return "", errInstanciaAntiga
				}
				// Tancament refusat o sense resposta, i la instància segueix:
				// no n'arranquem una segona.
				return vist.URL, nil
			}
			if portLliure && !viu {
				return "", nil
			}
			return vist.URL, nil
		}
		dormRelleu(200 * time.Millisecond)
	}
}

// sondesMortRelleu és el nombre de sondes fallides seguides per donar
// el port per alliberat. terminiRelleu supera 5 s + 5 s d'aturada legítima.
const sondesMortRelleu = 5

var (
	terminiRelleu    = tempsEsperaAturada
	graciaRelleuPort = 1 * time.Second
	araRelleu        = time.Now
	dormRelleu       = time.Sleep
)

type identitatProces struct {
	pid   uint32
	creat uint64
}

// escoltaApp agafa 127.0.0.1:18790 o el primer port lliure següent.
func escoltaApp() (net.Listener, error) {
	var err error
	for i := 0; i < portsAppProva; i++ {
		var l net.Listener
		if l, err = escolta(fmt.Sprintf("127.0.0.1:%d", portApp+i)); err == nil {
			return l, nil
		}
	}
	return nil, err
}

func senseNavegador() bool {
	if os.Getenv(envSenseNavegador) != "" {
		return true
	}
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return true
	}
	return false
}

// obreNavegador obre una URL local al navegador per defecte, sense shell.
func obreNavegador(u string) {
	if senseNavegador() || !urlExternaPermesa(u) {
		return
	}
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		c = exec.Command("open", u)
	default:
		c = exec.Command("xdg-open", u)
	}
	amagaOrdre(c)
	tanca := desvinculaSortida(c)
	defer tanca()
	if err := c.Start(); err == nil {
		go func() { _ = c.Wait() }()
	}
}

func modeApp(stdout, stderr io.Writer) int {
	return modeAppAmb(stdout, stderr, true)
}

func modeAppSafata(stdout, stderr io.Writer) int {
	return modeAppAmb(stdout, stderr, false)
}

func modeAppAmb(stdout, stderr io.Writer, mostra bool) int {
	preparaAppWindows()
	arrel, err := carpetaDadesApp()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	casa := filepath.Join(arrel, "casa")
	// El rellanç surt abans de refer ACL ni d'obrir el node: amb la finestra
	// amagada, WebView2 té fitxers oberts a la carpeta de dades.
	if runtime.GOOS == "windows" {
		if rellancat, err := resolActualitzacioWindows(arrel, casa); err != nil {
			fmt.Fprintln(stderr, err)
			mostraAvisNatiu(err.Error())
			return 1
		} else if rellancat {
			return 0
		}
	}
	if u, err := resolArrencadaApp(arrel, casa); err != nil {
		if errors.Is(err, errInstanciaAntiga) {
			avisInstanciaAntiga(stderr)
		} else {
			fmt.Fprintln(stderr, err)
			mostraAvisNatiu(err.Error())
		}
		return 1
	} else if u != "" {
		fmt.Fprintf(stdout, "9xADN ja és obert: %s\n", u)
		if mostra {
			enfocaInstancia(u, "")
		}
		return 0
	}
	d, err := preparaApp(arrel)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	// v0.06.6: a Windows, fitxers privats només per a l'usuari actual (ACL NTFS).
	restringeixArbrePrivat(d.arrel)
	n, err := obreNode(d.casa, "", stderr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if u, err := resolArrencadaApp(d.arrel, d.casa); err != nil {
		if errors.Is(err, errInstanciaAntiga) {
			avisInstanciaAntiga(stderr)
		} else {
			fmt.Fprintln(stderr, err)
			mostraAvisNatiu(err.Error())
		}
		return 1
	} else if u != "" {
		fmt.Fprintf(stdout, "9xADN ja és obert: %s\n", u)
		if mostra {
			enfocaInstancia(u, "")
		}
		return 0
	}
	l, err := escoltaApp()
	if err != nil {
		fmt.Fprintln(stderr, "xen-node: no s'ha pogut obrir el panell local:", err)
		return 1
	}
	host := l.Addr().String()
	u := "http://" + host + "/"
	// Si no es pot desar panell.url, el panell continua: el port encara
	// respon i un doble clic no té consola. Sortir aquí deixaria l'usuari
	// sense cap senyal.
	var identPanell os.FileInfo
	if err := escriuPrivat(d.arrel, fitxerPanellURL, []byte(u+"\n")); err == nil {
		// Identitat llegida del handle, no d'un Lstat mandrós. A Windows el
		// volum i l'índex no es carreguen fins al primer SameFile, i llavors
		// el camí ja pot ser el fitxer de la instància nova.
		identPanell = identitatPanellURL(d.arrel)
	}
	if d.creat {
		fmt.Fprintln(stdout, "9xADN preparat en aquest ordinador.")
	}
	fmt.Fprintf(stdout, "9xADN és obert a %s.\n", u)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	finestraMu.Lock()
	aturaApp = stop
	if runtime.GOOS != "windows" {
		mostraFinestra = func(string) { obreNavegador(u) }
	}
	finestraMu.Unlock()
	iniciaSafata(func() { enfocaInstancia(u, "") }, func() { enfocaInstancia(u, "configuracio") }, stop)
	defer aturaSafata()
	defer aturaFinestra()
	// Segona guarda: panell.url es treu a l'inici de l'aturada, abans
	// d'alliberar el port. Aquest defer només cobreix un panic; la
	// identitat del handle impedeix esborrar el fitxer de la instància nova.
	defer func() { esborraPanellSiNostre(d.arrel, identPanell) }()
	if runtime.GOOS == "windows" {
		arrencaFinestraONavegador(u, mostra)
		if navegadorFallback.Load() && mostra {
			marcaAvisNavegador(d.casa)
		}
		go func() {
			if !mostra {
				return
			}
			time.Sleep(1500 * time.Millisecond)
			if navegadorFallback.Load() {
				marcaAvisNavegador(d.casa)
			} else {
				e := llegeixEstatWindows(d.arrel)
				e.FinestraPropia = true
				_ = desaEstatWindows(d.arrel, e)
			}
		}()
	} else if mostra {
		obreNavegador(u)
	}
	codi := n.serveixPanell(ctx, d.bustia, l, host, opcions{
		Bateria:            -1,
		AbansAlliberarPort: func() { esborraPanellSiNostre(d.arrel, identPanell) },
	}, stderr, true)
	esborraPanellSiNostre(d.arrel, identPanell)
	return codi
}

// identitatPanellURL obre panell.url i desa l'Stat del handle: inode a Unix,
// índex de fitxer a Windows, més mida i hora. Un Lstat no n'hi ha prou.
func identitatPanellURL(arrel string) os.FileInfo {
	return estatFitxerObert(arrel, fitxerPanellURL)
}

func estatFitxerObert(arrel, nom string) os.FileInfo {
	if arrel == "" || nom == "" {
		return nil
	}
	root, err := os.OpenRoot(arrel)
	if err != nil {
		return nil
	}
	defer root.Close()
	f, err := root.Open(nom)
	if err != nil {
		return nil
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	return fi
}

// esborraPanellSiNostre treu panell.url només si encara és el mateix fitxer
// que aquesta instància va escriure. Un contingut igual no n'hi ha prou:
// la instància nova reutilitza el port i torna a escriure la mateixa URL.
func esborraPanellSiNostre(arrel string, nostre os.FileInfo) {
	if nostre == nil || arrel == "" {
		return
	}
	actual := estatFitxerObert(arrel, fitxerPanellURL)
	if actual == nil {
		return
	}
	if !os.SameFile(nostre, actual) {
		return
	}
	if nostre.Size() != actual.Size() || !nostre.ModTime().Equal(actual.ModTime()) {
		return
	}
	_ = os.Remove(filepath.Join(arrel, fitxerPanellURL))
}
