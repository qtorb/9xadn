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
	ips    map[string]*comptador // by IPv4 address or IPv6 /64
	blocs  map[string]*comptador // by IPv6 /48
	ipsMax int                   // entries of each table; 0: ipsMax (tests set it)
	// minim is the least time a route takes to answer, by path, counted
	// from when the request comes in (tempsMinim in the server; none in
	// most tests). dorm is time.Sleep, or what a test puts in its place.
	minim map[string]time.Duration
	dorm  func(time.Duration)
	log   *log.Logger
	proxy bool // behind Caddy on the socket: X-Forwarded-For is trusted (escoltaA)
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
	{"POST", "/api/exportacio", false, true, (*api).exportacio},
	{"POST", "/api/contrasenya", true, true, (*api).contrasenya},
	{"POST", "/api/codis", true, true, (*api).codis},
	{"POST", "/api/codi", true, true, (*api).codi},
	{"POST", "/api/totp", true, true, (*api).totp},
	{"POST", "/api/totp/confirma", true, true, (*api).totpConfirma},
	{"POST", "/api/totp/treu", true, true, (*api).totpTreu},
	{"POST", "/api/diferida", true, true, (*api).diferida},
	{"POST", "/api/restabliment", true, false, (*api).restabliment},
	{"POST", "/api/restabliment/fi", true, false, (*api).restablimentFi},
	{"POST", "/api/recuperacio", true, false, (*api).recuperacio},
	{"POST", "/api/recuperacio/atura", true, false, (*api).recuperacioAtura},
	{"POST", "/api/recuperacio/confirma", true, false, (*api).recuperacioConfirma},
	{"POST", "/api/recuperacio/completa", true, false, (*api).recuperacioCompleta},
	// Erasing the account and its organism (B6 of doc 33).
	{"POST", "/api/esborrat", true, true, (*api).esborrat},
	{"POST", "/api/esborrat/atura", true, false, (*api).esborratAtura},
	// The owner has seen that somebody opened the journal (B8 of doc 33).
	{"POST", "/api/obertures/vistes", false, true, (*api).oberturesVistes},
	// Public sign-up (B3 of doc 33).
	{"POST", "/api/alta/estat", false, false, (*api).altaEstat},
	{"POST", "/api/alta", true, false, (*api).alta},
	{"POST", "/api/alta/codi", true, false, (*api).altaCodi},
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

// multBloc is how many times the limits of one address a whole /48 gets.
const multBloc = 4

// compta returns the counter of key in t for the window of ara, making room
// when the table is full: first by dropping the windows that are over, and
// then the oldest one. A full table never refuses a new client (S2 of the
// independent review): it forgets the client it has not seen for longest.
func compta(t map[string]*comptador, key string, ara time.Time, max int) *comptador {
	c := t[key]
	if c != nil && ara.Sub(c.inici) < finestraIPs {
		return c
	}
	if c == nil && len(t) >= max {
		var vella string
		var quan time.Time
		for k, v := range t {
			if ara.Sub(v.inici) >= finestraIPs {
				delete(t, k)
			} else if vella == "" || v.inici.Before(quan) {
				vella, quan = k, v.inici
			}
		}
		if len(t) >= max {
			delete(t, vella)
		}
	}
	c = &comptador{inici: ara}
	t[key] = c
	return c
}

// bloc is the /48 of an IPv6 key of clauIP, or "" for an IPv4 address.
func bloc(clau string) string {
	pre, ok := strings.CutSuffix(clau, "/64")
	if !ok {
		return ""
	}
	ip := net.ParseIP(pre)
	if ip == nil {
		return ""
	}
	return ip.Mask(net.CIDRMask(48, 128)).String() + "/48"
}

// limit counts the request and says whether it is over a limit. An IPv6
// address is counted twice: with its /64, and with its /48, which gets
// multBloc times as much. Whoever holds a /48 has 65,536 /64s: without the
// second count each of them would start from zero, and together they would
// fill the table. A /48 over its limit adds no /64 to the table.
func (a *api) limit(ip string, esPorta bool) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	ara := a.ara()
	max := a.ipsMax
	if max == 0 {
		max = ipsMax
	}
	if b := bloc(ip); b != "" {
		if a.blocs == nil {
			a.blocs = map[string]*comptador{}
		}
		c := compta(a.blocs, b, ara, max)
		c.totals++
		if esPorta {
			c.porta++
		}
		if c.totals > general*multBloc || esPorta && c.porta > porta*multBloc {
			return true
		}
	}
	c := compta(a.ips, ip, ara, max)
	c.totals++
	if esPorta {
		c.porta++
	}
	return c.totals > general || esPorta && c.porta > porta
}

// tempsMinim is the least time the three routes that take an address from
// anyone take to answer (S6 of the independent review, BUILDER214). With an
// account the request writes to disk; without one it does not. Under this
// time, how long the answer takes does not say which of the two it was.
var tempsMinim = map[string]time.Duration{
	"/api/entrada":      time.Second,
	"/api/restabliment": 500 * time.Millisecond,
	"/api/recuperacio":  500 * time.Millisecond,
	// The sign-up takes an address from anyone too: with an account it
	// sends one mail and without it another, and how long the answer takes
	// must not say which (CTO, with the order of B3).
	"/api/alta": 500 * time.Millisecond,
	// A wrong code and a right one differ by a slow hash and a place: the
	// time says nothing of the address, but it is levelled all the same.
	"/api/alta/codi": time.Second,
}

// tard holds the answer back until its time: nothing is written before.
type tard struct {
	http.ResponseWriter
	fins  time.Time
	dorm  func(time.Duration)
	passa bool
}

func (t *tard) espera() {
	if !t.passa {
		t.passa = true
		if d := time.Until(t.fins); d > 0 {
			t.dorm(d)
		}
	}
}

func (t *tard) WriteHeader(codi int) {
	t.espera()
	t.ResponseWriter.WriteHeader(codi)
}

func (t *tard) Write(b []byte) (int, error) {
	t.espera()
	return t.ResponseWriter.Write(b)
}

func (a *api) serveix(w http.ResponseWriter, r *http.Request, rt ruta) {
	arriba := time.Now()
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
	ip := a.ipDe(r)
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
	if d := a.minim[rt.cami]; d > 0 {
		dorm := a.dorm
		if dorm == nil {
			dorm = time.Sleep
		}
		w = &tard{ResponseWriter: w, fins: arriba.Add(d), dorm: dorm}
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
	case errors.Is(err, identitat.ErrSaturat):
		// Before ErrCredencial: too many sign-ins at once says nothing of
		// the password, and is the same for an address with no account.
		w.Header().Set("Retry-After", "5")
		escriu(w, http.StatusServiceUnavailable, map[string]string{"error": "ocupat"})
	case errors.Is(err, identitat.ErrCredencial):
		escriu(w, http.StatusUnauthorized, map[string]string{"error": "credencials"})
	case errors.Is(err, identitat.ErrSessio):
		http.SetCookie(w, &http.Cookie{Name: galeta, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
		escriu(w, http.StatusUnauthorized, map[string]string{"error": "sessio"})
	case errors.Is(err, identitat.ErrAltesTancades):
		escriu(w, http.StatusServiceUnavailable, map[string]string{"error": "altes_tancades"})
	case errors.Is(err, identitat.ErrPle):
		a.tancaAlta(w)
		escriu(w, http.StatusConflict, map[string]string{"error": "ple"})
	case errors.Is(err, identitat.ErrAltaCaducada):
		a.tancaAlta(w)
		escriu(w, http.StatusGone, map[string]string{"error": "alta_caducada"})
	case errors.Is(err, identitat.ErrAltaCodi):
		escriu(w, http.StatusUnauthorized, map[string]string{"error": "codi"})
	case errors.Is(err, identitat.ErrMenor):
		escriu(w, http.StatusBadRequest, map[string]string{"error": "menor"})
	case errors.Is(err, identitat.ErrCorreu):
		escriu(w, http.StatusBadRequest, map[string]string{"error": "correu"})
	case errors.Is(err, identitat.ErrTestimoni):
		escriu(w, http.StatusBadRequest, map[string]string{"error": "enllac"})
	case errors.As(err, &pw):
		escriu(w, http.StatusBadRequest, map[string]string{"error": "contrasenya", "motiu": pw.Motiu, "tipus": pw.Tipus})
	case errors.Is(err, identitat.ErrProtegit):
		escriu(w, http.StatusConflict, map[string]string{"error": "protegit"})
	case errors.Is(err, identitat.ErrSenseEsborrats):
		escriu(w, http.StatusServiceUnavailable, map[string]string{"error": "no_disponible"})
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
	t, segon, err := a.s.EntraSegon(p.Correu, p.Contrasenya, a.ipDe(r))
	if err != nil {
		return err
	}
	escriu(w, http.StatusOK, map[string]string{"repte": t, "segon": segon})
	return nil
}

func (a *api) segon(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Repte, Codi string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	t, err := a.s.SegonFactor(p.Repte, p.Codi, a.ipDe(r))
	if err != nil {
		return err
	}
	a.obreSessio(w, t)
	return ok(w)
}

// galetaAlta ties a sign-up in progress to the browser that started it. It
// goes only to the routes of the sign-up and lives as long as a sign-up
// can: the 15 minutes of the code.
const galetaAlta = "__Host-alta"

func (a *api) posaAlta(w http.ResponseWriter, t string, segons int) {
	http.SetCookie(w, &http.Cookie{Name: galetaAlta, Value: t, Path: "/", MaxAge: segons, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
}

func (a *api) tancaAlta(w http.ResponseWriter) { a.posaAlta(w, "", -1) }

func deAlta(r *http.Request) string {
	if c, err := r.Cookie(galetaAlta); err == nil {
		return c.Value
	}
	return ""
}

// altaEstat says whether a sign-up can start, before any data is asked.
// It is a POST like every route without a session: no GET of this server
// answers to someone who has not signed in.
func (a *api) altaEstat(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{}
	if err := llegeix(r, &p); err != nil {
		return err
	}
	e, err := a.s.AltesEstat()
	if err != nil {
		return err
	}
	escriu(w, http.StatusOK, map[string]string{"altes": e})
	return nil
}

// alta starts a sign-up. The answer is the same whether the address has an
// account or not.
func (a *api) alta(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct {
		Correu, Avis, L string
		Major           bool
	}
	if err := llegeix(r, &p); err != nil {
		return err
	}
	t, err := a.s.AltaDemana(p.Correu, p.Avis, p.L, p.Major, deAlta(r), a.ipDe(r))
	if err != nil {
		return err
	}
	a.posaAlta(w, t, 15*60)
	return ok(w)
}

// altaCodi checks the code of the mail; the password comes with it. The
// account is born here, with a session.
func (a *api) altaCodi(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Codi, Contrasenya string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	t, err := a.s.AltaCodi(deAlta(r), p.Codi, p.Contrasenya, a.ipDe(r))
	if err != nil {
		return err
	}
	a.tancaAlta(w)
	a.obreSessio(w, t)
	return ok(w)
}

func (a *api) sortida(w http.ResponseWriter, r *http.Request, s string) error {
	a.tancaSessio(w)
	if err := a.s.Surt(s, a.ipDe(r)); err != nil && !errors.Is(err, identitat.ErrSessio) {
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

// exportacio counts one download of the organism and writes it in the
// account's log (doc 31, P2 point 7). xen-api asks it with the session of
// the person before it asks the motor; nothing of the organism passes here.
func (a *api) exportacio(w http.ResponseWriter, r *http.Request, s string) error {
	var in struct{}
	if err := llegeix(r, &in); err != nil {
		return err
	}
	if err := a.s.Exportacio(s, a.ipDe(r)); err != nil {
		return err
	}
	return ok(w)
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
	if err := a.s.CanviaContrasenya(s, p.Actual, p.Codi, p.Nova, a.ipDe(r)); err != nil {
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
	c, err := a.s.RegeneraCodis(s, p.Contrasenya, p.Codi, a.ipDe(r))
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
	uri, err := a.s.NouTOTP(s, p.Contrasenya, p.Codi, a.ipDe(r))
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
	codis, err := a.s.ConfirmaTOTP(s, p.Codi, a.ipDe(r))
	if err != nil {
		return err
	}
	if codis == nil {
		codis = []string{} // a change of app: a list, with nothing in it
	}
	a.tancaSessio(w)
	escriu(w, http.StatusOK, map[string][]string{"codis": codis})
	return nil
}

// codi sends by mail the code that turning the authenticator app on asks for.
func (a *api) codi(w http.ResponseWriter, r *http.Request, s string) error {
	var p struct{}
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.CodiPerTOTP(s, a.ipDe(r)); err != nil {
		return err
	}
	return ok(w)
}

// totpTreu turns the app off, with the app itself or a recovery code.
func (a *api) totpTreu(w http.ResponseWriter, r *http.Request, s string) error {
	var p struct{ Contrasenya, Codi string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.TreuTOTP(s, p.Contrasenya, p.Codi, a.ipDe(r)); err != nil {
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
	if err := a.s.Diferida(s, p.Activa, p.Contrasenya, p.Codi, a.ipDe(r)); err != nil {
		return err
	}
	return ok(w)
}

// esborrat starts the erasure of the account and its organism, always both.
// The dates of the screens come from this answer and from /api/estat.
func (a *api) esborrat(w http.ResponseWriter, r *http.Request, s string) error {
	var p struct{ Contrasenya, Codi string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	fi, copies, err := a.s.DemanaEsborrat(s, p.Contrasenya, p.Codi, a.ipDe(r))
	if err != nil {
		return err
	}
	a.tancaSessio(w)
	escriu(w, http.StatusOK, map[string]int64{"fi": fi, "copies": copies})
	return nil
}

// esborratAtura stops it from the link of the mail or, with no token, from
// the open session.
func (a *api) esborratAtura(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Testimoni string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if p.Testimoni != "" {
		if err := a.s.AturaEsborrat(p.Testimoni, a.ipDe(r)); err != nil {
			return err
		}
		return ok(w)
	}
	c, err := r.Cookie(galeta)
	if err != nil {
		return identitat.ErrSessio
	}
	if err := a.s.AturaEsborratSessio(c.Value, a.ipDe(r)); err != nil {
		return err
	}
	return ok(w)
}

// oberturesVistes is the «Entesos» of the notice. The list is in /api/estat.
func (a *api) oberturesVistes(w http.ResponseWriter, r *http.Request, s string) error {
	var p struct{ Fins int64 }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.OberturesVistes(s, p.Fins); err != nil {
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
	if err := a.s.DemanaRestabliment(p.Correu, a.ipDe(r)); err != nil {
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
	if err := a.s.Restableix(p.Testimoni, p.Codi, p.Nova, a.ipDe(r)); err != nil {
		return err
	}
	return ok(w)
}

func (a *api) recuperacio(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Correu string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	if err := a.s.DemanaRecuperacio(p.Correu, a.ipDe(r)); err != nil {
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
		if err := a.s.AturaRecuperacio(p.Testimoni, a.ipDe(r)); err != nil {
			return err
		}
		return ok(w)
	}
	c, err := r.Cookie(galeta)
	if err != nil {
		return identitat.ErrSessio
	}
	if err := a.s.AturaRecuperacioSessio(c.Value, a.ipDe(r)); err != nil {
		return err
	}
	return ok(w)
}

func (a *api) recuperacioConfirma(w http.ResponseWriter, r *http.Request, _ string) error {
	var p struct{ Testimoni string }
	if err := llegeix(r, &p); err != nil {
		return err
	}
	t, uri, err := a.s.ConfirmaRecuperacio(p.Testimoni, a.ipDe(r))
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
	c, err := a.s.CompletaRecuperacio(p.Allibera, p.Nova, p.Codi, a.ipDe(r))
	if err != nil {
		return err
	}
	escriu(w, http.StatusOK, map[string][]string{"codis": c})
	return nil
}
