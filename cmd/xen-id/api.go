//go:build !js

package main

// The HTTP API of the account server (doc 20 §4, doc 21 §4.2–4.3). JSON
// with a closed schema, 64 KB at most, behind Caddy on 127.0.0.1. Every
// state-changing request must come from the app's exact origin; the
// session is a __Host- cookie, HttpOnly, Secure and SameSite=Strict.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qtorb/9xadn/identitat"
)

const (
	maxCos      = 64 << 10
	galeta      = "__Host-xen-sessio"
	sessioEdat  = 30 * 24 * 3600
	porta       = 30  // sign-in and link requests per IP and minute
	general     = 300 // any request per IP and minute
	ipsMax      = 10000
	finestraIPs = time.Minute
)

// api holds the service and the per-IP limits, which live in memory: they
// protect the process, and a restart resets them (BUILDER211).
type api struct {
	s      *identitat.Servei
	origen string
	ara    func() time.Time
	mu     sync.Mutex
	ips    map[string]*comptador
	log    *log.Logger
}

type comptador struct {
	inici         time.Time
	porta, totals int
}

// ruta is one route of the API. The list is closed: TestRutes checks it,
// so that no route can release a recovery outside the state machine.
type ruta struct {
	metode, cami string
	porta        bool // counts against the sign-in limit
	sessio       bool // needs the session cookie
	f            func(a *api, w http.ResponseWriter, r *http.Request, sessio string) error
}

var rutes = []ruta{
	{"POST", "/api/entrada", true, false, (*api).entrada},
	{"POST", "/api/entrada/segon", true, false, (*api).segon},
	{"POST", "/api/sortida", false, true, (*api).sortida},
	{"GET", "/api/estat", false, true, (*api).estat},
	{"GET", "/api/registre", false, true, (*api).registre},
	{"POST", "/api/contrasenya", true, true, (*api).contrasenya},
	{"POST", "/api/codis", true, true, (*api).codis},
	{"POST", "/api/totp", true, true, (*api).totp},
	{"POST", "/api/totp/confirma", true, true, (*api).totpConfirma},
	{"POST", "/api/diferida", true, true, (*api).diferida},
	{"POST", "/api/restabliment", true, false, (*api).restabliment},
	{"POST", "/api/restabliment/fi", true, false, (*api).restablimentFi},
	{"POST", "/api/recuperacio", true, false, (*api).recuperacio},
	{"POST", "/api/recuperacio/atura", true, false, (*api).recuperacioAtura},
	{"POST", "/api/recuperacio/confirma", true, false, (*api).recuperacioConfirma},
	{"POST", "/api/recuperacio/completa", true, false, (*api).recuperacioCompleta},
}

func (a *api) Handler() http.Handler {
	m := http.NewServeMux()
	for _, rt := range rutes {
		rt := rt
		m.HandleFunc(rt.cami, func(w http.ResponseWriter, r *http.Request) { a.serveix(w, r, rt) })
	}
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		capcaleres(w)
		escriu(w, http.StatusNotFound, map[string]string{"error": "no_trobat"})
	})
	return m
}

func capcaleres(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Resource-Policy", "same-site")
	h.Set("Cache-Control", "no-store")
}

func escriu(w http.ResponseWriter, codi int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codi)
	_ = json.NewEncoder(w).Encode(v)
}

// ipDe is the client's address: the last X-Forwarded-For entry when the
// request comes from Caddy on loopback, else the peer address.
func ipDe(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		if xff := r.Header.Values("X-Forwarded-For"); len(xff) > 0 {
			parts := strings.Split(xff[len(xff)-1], ",")
			if c := net.ParseIP(strings.TrimSpace(parts[len(parts)-1])); c != nil {
				return c.String()
			}
		}
	}
	return host
}

// limit counts the request and says whether it is over a limit.
func (a *api) limit(ip string, esPorta bool) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	ara := a.ara()
	c := a.ips[ip]
	if c == nil || ara.Sub(c.inici) >= finestraIPs {
		if c == nil && len(a.ips) >= ipsMax {
			for k, v := range a.ips {
				if ara.Sub(v.inici) >= finestraIPs {
					delete(a.ips, k)
				}
			}
			if len(a.ips) >= ipsMax {
				return true
			}
		}
		c = &comptador{inici: ara}
		a.ips[ip] = c
	}
	c.totals++
	if esPorta {
		c.porta++
	}
	return c.totals > general || esPorta && c.porta > porta
}

func (a *api) serveix(w http.ResponseWriter, r *http.Request, rt ruta) {
	capcaleres(w)
	origen := r.Header.Get("Origin")
	if origen != "" && origen == a.origen {
		w.Header().Set("Access-Control-Allow-Origin", a.origen)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	w.Header().Add("Vary", "Origin")
	if r.Method == http.MethodOptions && origen == a.origen && rt.metode == http.MethodPost {
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Max-Age", "600")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != rt.metode {
		w.Header().Set("Allow", rt.metode)
		escriu(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode"})
		return
	}
	ip := ipDe(r)
	if a.limit(ip, rt.porta) {
		w.Header().Set("Retry-After", "60")
		escriu(w, http.StatusTooManyRequests, map[string]string{"error": "massa_peticions"})
		return
	}
	if rt.metode == http.MethodPost {
		// CSRF: SameSite=Strict and, on top, the exact origin (doc 21 §4.2).
		if origen != a.origen {
			escriu(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" && !strings.HasPrefix(ct, "application/json;") {
			escriu(w, http.StatusUnsupportedMediaType, map[string]string{"error": "tipus"})
			return
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCos)
	sessio := ""
	if rt.sessio {
		c, err := r.Cookie(galeta)
		if err != nil {
			escriu(w, http.StatusUnauthorized, map[string]string{"error": "sessio"})
			return
		}
		sessio = c.Value
	}
	if err := rt.f(a, w, r, sessio); err != nil {
		a.error(w, r, err)
	}
}

// error maps the domain's errors to answers that say no more than needed.
func (a *api) error(w http.ResponseWriter, r *http.Request, err error) {
	var espera identitat.ErrEspera
	var pw identitat.ErrContrasenya
	var mida *http.MaxBytesError
	switch {
	case errors.As(err, &espera):
		s := max(espera.Fins-a.ara().Unix(), 1)
		w.Header().Set("Retry-After", strconv.FormatInt(s, 10))
		escriu(w, http.StatusTooManyRequests, map[string]any{"error": "espera", "segons": s})
	case errors.Is(err, identitat.ErrCredencial):
		escriu(w, http.StatusUnauthorized, map[string]string{"error": "credencials"})
	case errors.Is(err, identitat.ErrSessio):
		http.SetCookie(w, &http.Cookie{Name: galeta, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
		escriu(w, http.StatusUnauthorized, map[string]string{"error": "sessio"})
	case errors.Is(err, identitat.ErrTestimoni):
		escriu(w, http.StatusBadRequest, map[string]string{"error": "enllac"})
	case errors.As(err, &pw):
		escriu(w, http.StatusBadRequest, map[string]string{"error": "contrasenya", "motiu": pw.Motiu})
	case errors.Is(err, identitat.ErrEstat):
		escriu(w, http.StatusConflict, map[string]string{"error": "estat"})
	case errors.As(err, &mida):
		escriu(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "mida"})
	case errors.Is(err, errPeticio):
		escriu(w, http.StatusBadRequest, map[string]string{"error": "peticio"})
	default:
		// Domain and store errors carry no secrets; the request body is never logged.
		a.log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		escriu(w, http.StatusInternalServerError, map[string]string{"error": "intern"})
	}
}

var errPeticio = errors.New("petició mal formada")

// llegeix decodes exactly one JSON object with only the known fields.
func llegeix(r *http.Request, v any) error {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		var mida *http.MaxBytesError
		if errors.As(err, &mida) {
			return err
		}
		return errPeticio
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return errPeticio
	}
	if _, err := d.Token(); err != io.EOF {
		return errPeticio
	}
	return nil
}

func (a *api) obreSessio(w http.ResponseWriter, t string) {
	http.SetCookie(w, &http.Cookie{Name: galeta, Value: t, Path: "/", MaxAge: sessioEdat, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
}

func (a *api) tancaSessio(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: galeta, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
}

func ok(w http.ResponseWriter) error {
	escriu(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

func (a *api) entrada(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Correu, Contrasenya string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	t, err := a.s.Entra(p.Correu, p.Contrasenya, ipDe(r))
	if err != nil {
		return err
	}
	escriu(w, http.StatusOK, map[string]string{"repte": t})
	return nil
}

func (a *api) segon(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Repte, Codi string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	t, err := a.s.SegonFactor(p.Repte, p.Codi, ipDe(r))
	if err != nil {
		return err
	}
	a.obreSessio(w, t)
	return ok(w)
}

func (a *api) sortida(w http.ResponseWriter, r *http.Request, s string) error {
	a.tancaSessio(w)
	if err := a.s.Surt(s, ipDe(r)); err != nil && !errors.Is(err, identitat.ErrSessio) {
		return err
	}
	return ok(w)
}

func (a *api) estat(w http.ResponseWriter, _ *http.Request, s string) error {
	v, err := a.s.Sessio(s)
	if err != nil {
		return err
	}
	escriu(w, http.StatusOK, v)
	return nil
}

func (a *api) registre(w http.ResponseWriter, _ *http.Request, s string) error {
	r, err := a.s.Registre(s)
	if err != nil {
		return err
	}
	escriu(w, http.StatusOK, r)
	return nil
}

func (a *api) contrasenya(w http.ResponseWriter, r *http.Request, s string) error {
	var p struct{ Actual, Codi, Nova string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.CanviaContrasenya(s, p.Actual, p.Codi, p.Nova, ipDe(r)); err != nil {
		return err
	}
	a.tancaSessio(w)
	return ok(w)
}

func (a *api) codis(w http.ResponseWriter, r *http.Request, s string) error {
	var p struct{ Contrasenya, Codi string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	c, err := a.s.RegeneraCodis(s, p.Contrasenya, p.Codi, ipDe(r))
	if err != nil {
		return err
	}
	a.tancaSessio(w)
	escriu(w, http.StatusOK, map[string][]string{"codis": c})
	return nil
}

func (a *api) totp(w http.ResponseWriter, r *http.Request, s string) error {
	var p struct{ Contrasenya, Codi string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	uri, err := a.s.NouTOTP(s, p.Contrasenya, p.Codi, ipDe(r))
	if err != nil {
		return err
	}
	escriu(w, http.StatusOK, map[string]string{"uri": uri})
	return nil
}

func (a *api) totpConfirma(w http.ResponseWriter, r *http.Request, s string) error {
	var p struct{ Codi string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.ConfirmaTOTP(s, p.Codi, ipDe(r)); err != nil {
		return err
	}
	a.tancaSessio(w)
	return ok(w)
}

func (a *api) diferida(w http.ResponseWriter, r *http.Request, s string) error {
	var p struct {
		Activa            bool
		Contrasenya, Codi string
	}
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.Diferida(s, p.Activa, p.Contrasenya, p.Codi, ipDe(r)); err != nil {
		return err
	}
	return ok(w)
}

// The same 202 whether the address has an account or not.
func (a *api) restabliment(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Correu string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.DemanaRestabliment(p.Correu, ipDe(r)); err != nil {
		return err
	}
	escriu(w, http.StatusAccepted, map[string]bool{"ok": true})
	return nil
}

func (a *api) restablimentFi(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Testimoni, Codi, Nova string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.Restableix(p.Testimoni, p.Codi, p.Nova, ipDe(r)); err != nil {
		return err
	}
	return ok(w)
}

func (a *api) recuperacio(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Correu string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.DemanaRecuperacio(p.Correu, ipDe(r)); err != nil {
		return err
	}
	escriu(w, http.StatusAccepted, map[string]bool{"ok": true})
	return nil
}

// recuperacioAtura stops a recovery from a mail link, or, with no token,
// from the open session.
func (a *api) recuperacioAtura(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Testimoni string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if p.Testimoni != "" {
		if err := a.s.AturaRecuperacio(p.Testimoni, ipDe(r)); err != nil {
			return err
		}
		return ok(w)
	}
	c, err := r.Cookie(galeta)
	if err != nil {
		return identitat.ErrSessio
	}
	if err := a.s.AturaRecuperacioSessio(c.Value, ipDe(r)); err != nil {
		return err
	}
	return ok(w)
}

func (a *api) recuperacioConfirma(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Testimoni string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	t, uri, err := a.s.ConfirmaRecuperacio(p.Testimoni, ipDe(r))
	if err != nil {
		return err
	}
	escriu(w, http.StatusOK, map[string]string{"allibera": t, "uri": uri})
	return nil
}

func (a *api) recuperacioCompleta(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Allibera, Nova, Codi string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	c, err := a.s.CompletaRecuperacio(p.Allibera, p.Nova, p.Codi, ipDe(r))
	if err != nil {
		return err
	}
	escriu(w, http.StatusOK, map[string][]string{"codis": c})
	return nil
}
