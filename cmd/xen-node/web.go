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
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed panell/index.html panell/panell.css panell/panell.js
var panellFS embed.FS

const maxCos = 4 << 10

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
}

func (p *panell) handler() http.Handler {
	m := http.NewServeMux()
	for path, f := range map[string][2]string{
		"/":           {"panell/index.html", "text/html; charset=utf-8"},
		"/panell.css": {"panell/panell.css", "text/css; charset=utf-8"},
		"/panell.js":  {"panell/panell.js", "text/javascript; charset=utf-8"},
	} {
		raw, err := panellFS.ReadFile(f[0])
		if err != nil {
			panic(err) // embedded
		}
		pattern := "GET " + path
		if path == "/" {
			pattern += "{$}"
		}
		m.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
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
			Solicitud string `json:"solicitud"`
			Decisio   string `json:"decisio"`
		}
		if err := json.NewDecoder(r.Body).Decode(&cos); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		if cos.Decisio != "aprova" && cos.Decisio != "denega" {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "decisio"})
			return
		}
		if err := p.n.aprova(r.Context(), p.bustia, cos.Solicitud, cos.Decisio); err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, map[string]bool{"ok": true})
	})
	// Configura o treu la carpeta vigilada des del panell, amb la mateixa validació que la CLI "vigila" (configuraFitxers). Torna l'estat del panell.
	m.HandleFunc("POST /api/vigila", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Origen string `json:"origen"`
			Desti  string `json:"desti"`
			Treu   bool   `json:"treu"`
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
		} else if cos.Origen == "" || cos.Desti == "" || !filepath.IsAbs(cos.Origen) || !filepath.IsAbs(cos.Desti) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cal la ruta absoluta de la carpeta d'origen i de la de destí"})
			return
		}
		if _, err := p.n.configuraFitxers(cos.Origen, cos.Desti, cos.Treu); err != nil {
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
	m.HandleFunc("POST /api/repren", func(w http.ResponseWriter, r *http.Request) {
		if err := p.n.repren(r.Context(), p.bustia); err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, map[string]bool{"ok": true})
	})
	return p.tanca(m)
}

// tanca refuses what does not come from the panel itself: another Host (DNS
// rebinding) or another site open in the same browser. Mutations are POST
// with an explicit Origin.
func (p *panell) tanca(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		origin := r.Header.Get("Origin")
		site := r.Header.Get("Sec-Fetch-Site")
		if r.Host != p.host || (origin != "" && origin != "http://"+p.host) ||
			(strings.HasPrefix(r.URL.Path, "/api/") && site != "" && site != "same-origin") ||
			(r.Method != http.MethodGet && origin == "") {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("Content-Type") != "application/json" {
			escriuResp(w, http.StatusUnsupportedMediaType, map[string]string{"error": "tipus"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxCos)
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
	return net.Listen("tcp", addr)
}

func (n *node) panell(ctx context.Context, dirBustia, addr string, o opcions, stdout, stderr io.Writer) int {
	l, err := escolta(addr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	defer l.Close()
	host := l.Addr().String()
	if h, _, err := net.SplitHostPort(addr); err == nil && h == "localhost" {
		_, port, _ := net.SplitHostPort(host)
		host = net.JoinHostPort("localhost", port)
	}
	p := &panell{n: n, bustia: dirBustia, o: o, host: host, log: stderr}
	srv := &http.Server{
		Handler:           p.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()
	fmt.Fprintf(stdout, "Panell del node %s: http://%s\n", n.cfg.Node, host)
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(stderr, "xen-node: panell aturat")
		return 1
	}
	return 0
}
