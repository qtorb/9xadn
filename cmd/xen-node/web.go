//go:build !js

package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed panell/index.html panell/panell.css panell/panell.js
var panellFS embed.FS

const maxCos = 4 << 10

// maxCosPlantilla: una plantilla .9x pot tenir fins a 64 KiB (més l'embolcall JSON).
const maxCosPlantilla = maxPlantilla + 1<<10

// maxCosMemoria: una nota pot tenir fins a 16 KiB de contingut.
const maxCosMemoria = 6*maxValorMemoria + 1<<10

// adrecaLoopback accepts only loopback bind addresses.
func adrecaLoopback(addr string) bool {
	h, _, err := net.SplitHostPort(addr)
	if err != nil || h == "" {
		return false
	}
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

type panell struct {
	n      *node
	bustia string
	o      opcions
	host   string // exact Host of every request
	log    io.Writer
	// alTancar atura el panell (botó «Tanca 9xADN»). Nil si el panell no es pot tancar des de la web.
	alTancar func()
}

func (p *panell) handler() http.Handler {
	m := http.NewServeMux()
	p.registraPanellNou(m)
	for path, f := range map[string][2]string{
		"/tecnic":     {"panell/index.html", "text/html; charset=utf-8"},
		"/panell.css": {"panell/panell.css", "text/css; charset=utf-8"},
		"/panell.js":  {"panell/panell.js", "text/javascript; charset=utf-8"},
	} {
		raw, err := panellFS.ReadFile(f[0])
		if err != nil {
			panic(err) // embedded
		}
		m.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", f[1])
			_, _ = w.Write(raw)
		})
	}
	m.HandleFunc("GET /api/estat", func(w http.ResponseWriter, r *http.Request) {
		res, err := p.n.estat(r.Context(), p.bustia)
		if err != nil {
			escriuResp(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("POST /api/pols", func(w http.ResponseWriter, r *http.Request) {
		res, err := p.n.pols(r.Context(), p.bustia, p.o)
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("POST /api/aprova", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Solicitud      string  `json:"solicitud"`
			Decisio        string  `json:"decisio"`
			ReconsiderarSi *string `json:"reconsiderar_si"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if cos.Decisio != "aprova" && cos.Decisio != "denega" {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "decisio"})
			return
		}
		condicio := ""
		if cos.ReconsiderarSi != nil {
			if cos.Decisio != "denega" {
				escriuResp(w, http.StatusBadRequest, map[string]string{"error": "reconsiderar_si només val en rebutjar", "codi": "reconsiderar_si"})
				return
			}
			c, err := reconsiderarValid(*cos.ReconsiderarSi)
			if err != nil {
				escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error(), "codi": "reconsiderar_si"})
				return
			}
			condicio = c
		}
		var resumDesc, assistentDesc string
		if cos.Decisio == "denega" {
			resumDesc, assistentDesc = p.n.dadesSolicitud(r.Context(), p.bustia, cos.Solicitud)
		}
		if err := p.n.aprova(r.Context(), p.bustia, cos.Solicitud, cos.Decisio); err != nil {
			// Reintent idempotent: si ja estava aprovada i hi ha una execució
			// Tier B, no es torna a executar; es torna l'estat desat.
			if cos.Decisio == "aprova" {
				if vista, ok := p.n.execucioDespresAprova(r.Context(), p.bustia, cos.Solicitud, true); ok {
					res := map[string]any{"ok": true, "execucio": vista}
					escriuResp(w, http.StatusOK, res)
					return
				}
			}
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		descartDesat := false
		if cos.Decisio == "denega" {
			// Memòria de descartes: accessòria; si falla, el rebuig ja és fet.
			descartDesat = p.n.registraDescart(cos.Solicitud, resumDesc, assistentDesc, condicio) == nil
		}
		// PR 11: el sí s'executa tot seguit (la còpia aprovada es fa ara), amb el mateix pols de sempre.
		res := map[string]any{"ok": true}
		if cos.Decisio == "aprova" {
			p.n.telemetriaPrimeraAprovacio()
			if vista, ok := p.n.execucioDespresAprova(r.Context(), p.bustia, cos.Solicitud, false); ok {
				res["execucio"] = vista
			}
		}
		if cos.Decisio == "denega" {
			res["descart_desat"] = descartDesat
		}
		if rp, err := p.n.pols(r.Context(), p.bustia, p.o); err == nil {
			res["pols"] = rp
			if rp.Fitxers != nil && cos.Decisio == "aprova" {
				res["copia_feta"] = rp.Fitxers.Estat == "copiat" || rp.Fitxers.Estat == "copiat_aturat"
			}
		}
		escriuResp(w, http.StatusOK, res)
	})
	// Selector visual de carpetes (PR 11): només noms de subcarpetes, només lectura.
	m.HandleFunc("GET /api/carpetes", func(w http.ResponseWriter, r *http.Request) {
		res, err := p.n.carpetesPerTriar(strings.TrimSpace(r.URL.Query().Get("ruta")))
		if err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	// Configura o treu la carpeta vigilada des del panell, amb la mateixa validació que la CLI "vigila" (configuraFitxers). Torna l'estat del panell.
	m.HandleFunc("POST /api/vigila", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Origen  string `json:"origen"`
			Desti   string `json:"desti"`
			Treu    bool   `json:"treu"`
			Defecte bool   `json:"desti_per_defecte"`
			Activa  bool   `json:"activa"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cos); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		if _, err := dec.Token(); !errors.Is(err, io.EOF) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		cos.Origen, cos.Desti = strings.TrimSpace(cos.Origen), strings.TrimSpace(cos.Desti)
		if cos.Treu {
			if cos.Origen != "" || cos.Desti != "" {
				escriuResp(w, http.StatusBadRequest, map[string]string{"error": "amb treu no es donen carpetes"})
				return
			}
		} else if cos.Activa {
			if cos.Origen != "" || cos.Desti != "" {
				escriuResp(w, http.StatusBadRequest, map[string]string{"error": "amb activa no es donen carpetes"})
				return
			}
		} else if cos.Origen == "" || (cos.Desti == "" && !cos.Defecte) || !filepath.IsAbs(cos.Origen) || (cos.Desti != "" && !filepath.IsAbs(cos.Desti)) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cal la ruta absoluta de la carpeta d'origen i de la de destí"})
			return
		}
		if !cos.Treu {
			// PR 11: des del panell, el clic explícit activa l'òrgan i la vigilància local.
			if err := p.n.activaOrganFitxers(); err != nil {
				escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			if cos.Desti == "" && cos.Defecte {
				d, err := p.n.destiPerDefecte(cos.Origen)
				if err != nil {
					escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
					return
				}
				cos.Desti = d
			}
		}
		if !cos.Activa {
			if _, err := p.n.configuraFitxers(cos.Origen, cos.Desti, cos.Treu); err != nil {
				escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
		} else if t, err := p.n.carregaFitxers(); err != nil || t == nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": ErrSenseTascaFitxers.Error()})
			return
		}

		if !cos.Treu {
			_ = p.n.asseguraVigilanciaLocal(r.Context(), p.bustia, p.o, false)
			_, _ = p.n.pols(r.Context(), p.bustia, p.o)
		}
		res, err := p.n.estat(r.Context(), p.bustia)
		if err != nil {
			escriuResp(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	// Afegeix o treu un repositori Git de l'auditoria d'agents des del panell, amb la mateixa validació que la CLI "audita".
	m.HandleFunc("POST /api/audita", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Repo string `json:"repo"`
			Treu bool   `json:"treu"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cos); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		if _, err := dec.Token(); !errors.Is(err, io.EOF) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		cos.Repo = strings.TrimSpace(cos.Repo)
		if cos.Repo == "" || !filepath.IsAbs(cos.Repo) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cal la ruta absoluta del repositori"})
			return
		}
		if _, err := p.n.configuraAudita(cos.Repo, cos.Treu); err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		res, err := p.n.estat(r.Context(), p.bustia)
		if err != nil {
			escriuResp(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("POST /api/atura-tot", func(w http.ResponseWriter, r *http.Request) {
		if err := p.n.aprova(r.Context(), p.bustia, "", "atura_tot"); err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, map[string]bool{"ok": true})
	})
	// «Tanca 9xADN» des del panell: respon primer i, un cop enviada la resposta,
	// demana l'aturada neta. Només un cop, encara que arribin diverses peticions.
	m.HandleFunc("POST /api/tanca", func(w http.ResponseWriter, r *http.Request) {
		if p.alTancar == nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "aquest panell no es pot tancar des d'aquí"})
			return
		}
		escriuResp(w, http.StatusOK, map[string]bool{"tancat": true})
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		tanca := p.alTancar
		time.AfterFunc(retardTanca, tanca)
	})
	// Altres mètodes a /api/tanca: 405 (el middleware ja ha comprovat l'origen).
	m.HandleFunc("/api/tanca", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "POST")
		escriuResp(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode"})
	})
	m.HandleFunc("POST /api/repren", func(w http.ResponseWriter, r *http.Request) {
		if err := p.n.repren(r.Context(), p.bustia); err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, map[string]bool{"ok": true})
	})
	p.registraMemoria(m)
	p.registraHistorial(m)
	p.registraClientsMCP(m)
	p.registraComptadors(m)
	p.registraDescartes(m)
	p.registraDiagnostic(m)
	p.registraAvisLectura(m)
	p.registraOrganismes(m)
	p.registraPlantillesDetall(m)
	p.registraWorkspaces(m)
	p.registraOnboarding(m)
	p.registraProcesClaude(m)
	p.registraInstancia(m)
	p.registraConsolidacio(m)
	p.registraHarness(m)
	p.registraReglesHist(m)
	p.registraTelemetria(m)
	p.registraV0047(m)
	p.registraDefensa(m)
	p.registraWindowsApp(m)
	return p.tanca(m)
}

// tanca refuses what does not come from the panel itself: another Host (DNS
// rebinding) or another site open in the same browser. Mutations are POST
// with an explicit Origin.
func (p *panell) tanca(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; font-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store, max-age=0")
		origin := r.Header.Get("Origin")
		site := r.Header.Get("Sec-Fetch-Site")
		instancia := r.URL.Path == "/api/instancia/tanca" || r.URL.Path == "/api/relleu" || r.URL.Path == "/api/finestra/mostra"
		if r.Host != p.host || (origin != "" && origin != "http://"+p.host) ||
			(strings.HasPrefix(r.URL.Path, "/api/") && site != "" && site != "same-origin") ||
			(r.Method != http.MethodGet && origin == "" && !instancia) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		if instancia && !peticioLoopback(r) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		if (r.Method == http.MethodPost || r.Method == http.MethodPatch) && r.Header.Get("Content-Type") != "application/json" {
			escriuResp(w, http.StatusUnsupportedMediaType, map[string]string{"error": "tipus"})
			return
		}
		limit := int64(maxCos)
		if r.URL.Path == "/api/memoria" {
			limit = maxCosMemoria
		}
		if r.URL.Path == "/api/organismes/importa" {
			limit = maxPaquetOrganisme + 1<<10
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

func escriuResp(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// escolta binds the panel, refusing any address that is not loopback.
func escolta(addr string) (net.Listener, error) {
	if !adrecaLoopback(addr) {
		return nil, errors.New("xen-node: el panell només escolta a loopback (127.0.0.1, localhost o [::1])")
	}
	if err := rebutjaPortReservat(addr); err != nil {
		return nil, err
	}
	return net.Listen("tcp", addr)
}

func (n *node) panell(ctx context.Context, dirBustia, addr string, o opcions, stdout, stderr io.Writer) int {
	l, err := escolta(addr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	host := l.Addr().String()
	if h, _, err := net.SplitHostPort(addr); err == nil && h == "localhost" {
		_, port, _ := net.SplitHostPort(host)
		host = net.JoinHostPort("localhost", port)
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	fmt.Fprintf(stdout, "Panell del node %s: http://%s\n", n.cfg.Node, host)
	return n.serveixPanell(ctx, dirBustia, l, host, o, stderr, false)
}

// retardTanca dona temps al navegador de rebre la resposta de /api/tanca abans de tancar les connexions.
const retardTanca = 100 * time.Millisecond

// serveixPanell serveix el panell fins que ctx s'atura. Amb fons, fa un pols
// suau periòdic (mode aplicació i, si es demana, qualsevol panell).
func (n *node) serveixPanell(ctx context.Context, dirBustia string, l net.Listener, host string, o opcions, stderr io.Writer, fons bool) int {
	defer l.Close()
	p := &panell{n: n, bustia: dirBustia, o: o, host: host, log: stderr}
	tok, _ := n.tokenInstancia()
	_ = n.desaEstatInstancia(host, tok)
	if os.Getenv("XEN_NODE_SENSE_MCP_HEAL") == "" {
		n.autoReparaCamiMCP(dirBustia, stderr)
	}
	n.comptaSessio()
	n.telemetriaArrenca()
	srv := &http.Server{
		Handler:           p.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var unCop sync.Once
	p.alTancar = func() { unCop.Do(cancel) }
	if fons || os.Getenv("XEN_NODE_POLS_FONS") != "" {
		go p.polsDeFons(ctx)
	}
	if n.explora == nil {
		n.explora = nouMotorExplora(n)
	}
	n.bustiaFons = dirBustia
	go n.bucleExploracio(ctx, n.explora)
	go n.bucleReplica(ctx.Done())
	var unCopPort sync.Once
	abansPort := func() {
		unCopPort.Do(func() {
			if o.AbansAlliberarPort != nil {
				o.AbansAlliberarPort()
			}
		})
	}
	go func() {
		<-ctx.Done()
		// Primer el fitxer, mentre encara tenim el port: cap altra
		// instància pot haver escrit la mateixa URL.
		abansPort()
		c, ccancel := context.WithTimeout(context.Background(), tempsShutdownPanell)
		defer ccancel()
		_ = srv.Shutdown(c)
	}()
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		abansPort()
		fmt.Fprintln(stderr, "xen-node: panell aturat")
		return 1
	}
	abansPort()
	return 0
}
