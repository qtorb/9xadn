//go:build !js

package main

import (
	"bytes"
	"context"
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
)

const (
	maxBody  = 4 << 10 // a request of the app
	maxMotor = 1 << 20 // an answer of the motor
	// maxExporta is the most the answer to exporta may weigh on the wire:
	// the limit of the motor (about 32 MiB of organism in base64), which
	// answers massa_gran before it sends more.
	maxExporta = 44 << 20
	// exportsAlhora is how many exports are held in memory at once.
	exportsAlhora = 2
	galeta        = "__Host-xen-sessio"
	perMinut      = 120 // requests per IP and minute
	ipsMax        = 10000
	motorTemps    = 10 * time.Second
	idTemps       = 5 * time.Second
)

// sessions checks a session cookie with xen-id.
type sessions interface {
	// Compte is the account of the session: its reference (Compte.Ref of
	// identitat), or "" when the session is not alive, and the place the
	// account holds, or "" when it holds none.
	Compte(ctx context.Context, cookie, ip string) (compte, placa string, err error)
	// Exportacio asks xen-id to count one download of the organism against
	// the account of the session and to write it in its log. segons > 0
	// means the account is over its limit and how long it has to wait.
	Exportacio(ctx context.Context, cookie, ip, origen string) (segons int, err error)
}

// motor sends one order to xen-motor and returns its raw answer.
type motor interface {
	Send(ctx context.Context, order any) (motorAnswer, error)
	// Raw sends an order and returns the answer as it came, up to max
	// bytes: the export is passed on without being read.
	Raw(ctx context.Context, order any, max int) ([]byte, error)
}

type motorAnswer struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	View  json.RawMessage `json:"vista,omitempty"`
}

type api struct {
	exports chan struct{} // one slot per export held in memory
	places  bool          // xens is keyed by place (the closed list), not by account
	proxy   bool          // behind Caddy on the socket: X-Forwarded-For is trusted (escoltaA)
	origen  string
	// xens is the closed list «account → motor of its Xen» (BUILDER259, P1).
	// An account that is not in it gets 403 and no socket is opened.
	xens map[string]motor
	id   sessions
	log  *log.Logger
	ara  func() time.Time
	mu   sync.Mutex
	ips  map[string]*comptador // by IPv4 address or IPv6 /64
	// blocs counts by IPv6 /48; ipsMax bounds each table (0: ipsMax; tests set it).
	blocs  map[string]*comptador
	ipsMax int
}

type comptador struct {
	inici time.Time
	n     int
}

// newAPI serves one Xen to its one account.
func newAPI(origen, compte string, id sessions, m motor, lg *log.Logger) *api {
	return newAPIXens(origen, map[string]motor{compte: m}, id, lg)
}

// newAPIPlaces serves each place of xens to the account that holds it, and
// to no other.
func newAPIPlaces(origen string, xens map[string]motor, id sessions, lg *log.Logger) *api {
	a := newAPIXens(origen, xens, id, lg)
	a.places = true
	return a
}

func newAPIXens(origen string, xens map[string]motor, id sessions, lg *log.Logger) *api {
	return &api{origen: origen, xens: xens, id: id, log: lg, ara: time.Now, ips: map[string]*comptador{}, exports: make(chan struct{}, exportsAlhora)}
}

// ruta is one route. The list is closed (TestRutes): one per order of the
// motor that the app needs, and no other (BUILDER234).
type ruta struct {
	metode, cami string
	f            func(a *api, m motor, r *http.Request) (any, error)
}

var rutes = []ruta{
	{"GET", "/api/xen/avui", (*api).avui},
	{"POST", "/api/xen/resposta", (*api).resposta},
	{"POST", "/api/xen/fet", (*api).fet},
	{"POST", "/api/xen/represa", (*api).represa},
	{"GET", "/api/xen/exporta", (*api).exporta},
}

func (a *api) Handler() http.Handler {
	m := http.NewServeMux()
	for _, rt := range rutes {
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

func (a *api) limit(ip string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	ara := a.ara()
	max := a.ipsMax
	if max == 0 {
		max = ipsMax
	}
	// An IPv6 address is counted with its /48 too, which gets multBloc
	// times as much: whoever holds a /48 has 65,536 /64s (S2). A /48 over
	// its limit adds no /64 to the table.
	if b := bloc(ip); b != "" {
		if a.blocs == nil {
			a.blocs = map[string]*comptador{}
		}
		c := compta(a.blocs, b, ara, max)
		if c.n++; c.n > perMinut*multBloc {
			return true
		}
	}
	c := compta(a.ips, ip, ara, max)
	c.n++
	return c.n > perMinut
}

// errHTTP is an answer with a status and a short code.
type errHTTP struct {
	status int
	code   string
	espera int // seconds for Retry-After, when the answer is to wait
}

func (e errHTTP) Error() string { return e.code }

func (a *api) serveix(w http.ResponseWriter, r *http.Request, rt ruta) {
	capcaleres(w)
	origen := r.Header.Get("Origin")
	if r.Method != rt.metode {
		w.Header().Set("Allow", rt.metode)
		escriu(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode"})
		return
	}
	ip := a.client(r)
	if a.limit(clauIP(ip)) {
		w.Header().Set("Retry-After", "60")
		escriu(w, http.StatusTooManyRequests, map[string]string{"error": "massa_peticions"})
		return
	}
	// The app and the API share their origin behind Caddy: no CORS. A POST
	// must still carry the exact origin, on top of SameSite=Strict.
	if rt.metode == http.MethodPost {
		if origen != a.origen {
			escriu(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" && !strings.HasPrefix(ct, "application/json;") {
			escriu(w, http.StatusUnsupportedMediaType, map[string]string{"error": "tipus"})
			return
		}
	} else if origen != "" && origen != a.origen {
		escriu(w, http.StatusForbidden, map[string]string{"error": "origen"})
		return
	}
	c, err := r.Cookie(galeta)
	if err != nil || c.Value == "" {
		escriu(w, http.StatusUnauthorized, map[string]string{"error": "sessio"})
		return
	}
	fwd := ""
	if ip != nil {
		fwd = ip.String()
	}
	compte, placa, err := a.id.Compte(r.Context(), c.Value, fwd)
	if err != nil {
		a.log.Printf("xen-id: %v", err)
		escriu(w, http.StatusBadGateway, map[string]string{"error": "comptes"})
		return
	}
	if compte == "" {
		escriu(w, http.StatusUnauthorized, map[string]string{"error": "sessio"})
		return
	}
	// The Xen comes out of the session, never out of the request: xen-id
	// says which place the account holds, and the closed list says which
	// motor that place is (B1, doc 33). A live session of an account with
	// no place, or with a place that is not in the list, gets nothing and
	// sends no order (BUILDER259). With one Xen only, the key is the account.
	key := compte
	if a.places {
		key = placa
	}
	m, ok := a.xens[key]
	if !ok || key == "" {
		a.log.Printf("compte: sessió d'un compte sense plaça a la llista")
		escriu(w, http.StatusForbidden, map[string]string{"error": "compte"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	v, err := rt.f(a, m, r)
	var e errHTTP
	switch {
	case err == nil:
		if b, ok := v.(cru); ok {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Content-Length", strconv.Itoa(len(b)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(b)
			return
		}
		escriu(w, http.StatusOK, v)
	case errors.As(err, &e):
		if e.status == http.StatusServiceUnavailable {
			w.Header().Set("Retry-After", "5")
		}
		if e.espera > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(e.espera))
		}
		escriu(w, e.status, map[string]string{"error": e.code})
	default:
		a.log.Printf("motor: %v", err)
		escriu(w, http.StatusBadGateway, map[string]string{"error": "motor"})
	}
}

var errFormat = errHTTP{status: http.StatusBadRequest, code: "format"}

// llegeix decodes one JSON object with exactly the fields of v.
func llegeix(r *http.Request, v any) error {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return errFormat
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || dec.More() {
		return errFormat
	}
	return nil
}

// ordre sends an order and maps the motor's code to an answer.
func (a *api) ordre(m motor, r *http.Request, order any) (motorAnswer, error) {
	ctx, cancel := context.WithTimeout(r.Context(), motorTemps)
	defer cancel()
	ans, err := m.Send(ctx, order)
	if err != nil {
		return motorAnswer{}, err
	}
	switch ans.Error {
	case "":
		if !ans.OK {
			return motorAnswer{}, errors.New("motor: not ok and no code")
		}
		return ans, nil
	case "busy":
		return motorAnswer{}, errHTTP{status: http.StatusServiceUnavailable, code: "ocupat"}
	// sense_organisme: the place of the account is still empty (B1, doc 33).
	// It is a state of the account, not a failure of the motor.
	case "no_proposal", "not_paused", "sense_organisme":
		return motorAnswer{}, errHTTP{status: http.StatusConflict, code: ans.Error}
	case "bad_answer", "bad_request":
		return motorAnswer{}, errFormat
	}
	return motorAnswer{}, errors.New("motor: " + ans.Error)
}

// avui is the view of a day: ?dia=N, or today. The view passes through as
// the motor wrote it; the API does not read it.
func (a *api) avui(m motor, r *http.Request) (any, error) {
	q := r.URL.Query()
	day := 0
	for k, v := range q {
		if k != "dia" || len(v) != 1 {
			return nil, errFormat
		}
		n, err := strconv.Atoi(v[0])
		if err != nil || n < 1 || n > 1_000_000 || strconv.Itoa(n) != v[0] {
			return nil, errFormat
		}
		day = n
	}
	ans, err := a.ordre(m, r, struct {
		Order string `json:"ordre"`
		Day   int    `json:"dia,omitempty"`
	}{"vista", day})
	if err != nil {
		return nil, err
	}
	if len(ans.View) == 0 {
		return nil, errors.New("motor: no view")
	}
	return ans.View, nil
}

func (a *api) resposta(m motor, r *http.Request) (any, error) {
	var in struct {
		Proposal int    `json:"proposta"`
		Answer   string `json:"resposta"`
	}
	if err := llegeix(r, &in); err != nil {
		return nil, err
	}
	if in.Proposal < 1 || (in.Answer != "si" && in.Answer != "no_ara" && in.Answer != "soroll") {
		return nil, errFormat
	}
	if _, err := a.ordre(m, r, struct {
		Order    string `json:"ordre"`
		Proposal int    `json:"proposta"`
		Answer   string `json:"resposta"`
	}{"resposta", in.Proposal, in.Answer}); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func (a *api) fet(m motor, r *http.Request) (any, error) {
	var in struct {
		Proposal int `json:"proposta"`
	}
	if err := llegeix(r, &in); err != nil {
		return nil, err
	}
	if in.Proposal < 1 {
		return nil, errFormat
	}
	if _, err := a.ordre(m, r, struct {
		Order    string `json:"ordre"`
		Proposal int    `json:"proposta"`
	}{"fet", in.Proposal}); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func (a *api) represa(m motor, r *http.Request) (any, error) {
	var in struct{}
	if err := llegeix(r, &in); err != nil {
		return nil, err
	}
	if _, err := a.ordre(m, r, struct {
		Order string `json:"ordre"`
	}{"represa"}); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

// cru is an answer of the motor passed on byte for byte.
type cru []byte

// okExporta is how the motor's answer to exporta starts when it carries the
// blocks. Anything else is a short error, read as any other answer.
var okExporta = []byte(`{"ok":true,"blocs":{`)

// exporta passes on the blocks of the organism of the session, for its
// browser to seal them with a phrase that never leaves the page (doc 31,
// P2). xen-id is asked first: it counts the download against the account
// (6 an hour) and writes it in its log, and a no gives nothing. At most
// exportsAlhora are held in memory; one more is told to come back.
func (a *api) exporta(m motor, r *http.Request) (any, error) {
	if len(r.URL.Query()) != 0 {
		return nil, errFormat
	}
	select {
	case a.exports <- struct{}{}:
		defer func() { <-a.exports }()
	default:
		return nil, errHTTP{status: http.StatusServiceUnavailable, code: "ocupat"}
	}
	c, err := r.Cookie(galeta)
	if err != nil {
		return nil, errHTTP{status: http.StatusUnauthorized, code: "sessio"}
	}
	fwd := ""
	if ip := a.client(r); ip != nil {
		fwd = ip.String()
	}
	segons, err := a.id.Exportacio(r.Context(), c.Value, fwd, a.origen)
	if err != nil {
		a.log.Printf("xen-id: %v", err)
		return nil, errHTTP{status: http.StatusBadGateway, code: "comptes"}
	}
	if segons > 0 {
		return nil, errHTTP{status: http.StatusTooManyRequests, code: "massa_exportacions", espera: segons}
	}
	ctx, cancel := context.WithTimeout(r.Context(), motorTemps)
	defer cancel()
	raw, err := m.Raw(ctx, struct {
		Order string `json:"ordre"`
	}{"exporta"}, maxExporta)
	if err != nil {
		return nil, err
	}
	if bytes.HasPrefix(raw, okExporta) {
		return cru(raw), nil
	}
	var ans motorAnswer
	if len(raw) > maxMotor || json.Unmarshal(raw, &ans) != nil || ans.OK || ans.Error == "" {
		return nil, errors.New("motor: exporta: answer unreadable")
	}
	switch ans.Error {
	case "busy":
		return nil, errHTTP{status: http.StatusServiceUnavailable, code: "ocupat"}
	case "sense_organisme", "sorteig_actiu":
		return nil, errHTTP{status: http.StatusConflict, code: ans.Error}
	case "massa_gran":
		return nil, errHTTP{status: http.StatusRequestEntityTooLarge, code: ans.Error}
	}
	return nil, errors.New("motor: " + ans.Error)
}

// motorClient talks to xen-motor: one connection per order.
type motorClient struct{ path string }

func (m motorClient) Raw(ctx context.Context, order any, max int) ([]byte, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", m.path)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(dl)
	}
	if err := json.NewEncoder(c).Encode(order); err != nil {
		return nil, err
	}
	if uc, ok := c.(*net.UnixConn); ok {
		_ = uc.CloseWrite()
	}
	raw, err := io.ReadAll(io.LimitReader(c, int64(max)+1))
	if err != nil || len(raw) > max {
		return nil, errors.New("motor: answer unreadable or too big")
	}
	return raw, nil
}

func (m motorClient) Send(ctx context.Context, order any) (motorAnswer, error) {
	raw, err := m.Raw(ctx, order, maxMotor)
	if err != nil {
		return motorAnswer{}, err
	}
	var ans motorAnswer
	if err := json.Unmarshal(raw, &ans); err != nil {
		return motorAnswer{}, err
	}
	return ans, nil
}

// idClient asks xen-id whether a session is live: GET /api/estat with the
// cookie. No proxy, no redirects, a short deadline; only the status is read.
type idClient struct {
	base string
	c    *http.Client
}

func newIDClient(addr string) idClient {
	tr := &http.Transport{Proxy: nil, MaxIdleConns: 4, IdleConnTimeout: time.Minute}
	base := addr
	if path, ok := strings.CutPrefix(addr, "unix:"); ok {
		tr, base = unixTransport(path), "http://xen-id"
	}
	return idClient{base: base, c: &http.Client{
		Timeout:       idTemps,
		Transport:     tr,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c idClient) Compte(ctx context.Context, cookie, ip string) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api/estat", nil)
	if err != nil {
		return "", "", err
	}
	req.AddCookie(&http.Cookie{Name: galeta, Value: cookie})
	// xen-id counts its limits by the client's IP, as Caddy gave it. With
	// no address the header goes empty, and xen-id groups such requests.
	if ip != "" {
		req.Header.Set("X-Forwarded-For", ip)
	}
	resp, err := c.c.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	body := io.LimitReader(resp.Body, 64<<10)
	switch resp.StatusCode {
	case http.StatusOK:
		var v struct{ Compte, Placa string }
		if err := json.NewDecoder(body).Decode(&v); err != nil {
			return "", "", errors.New("xen-id: estat il·legible")
		}
		if !refCompte(v.Compte) {
			return "", "", errors.New("xen-id: estat sense compte")
		}
		if v.Placa != "" && !nomPlaca(v.Placa) {
			return "", "", errors.New("xen-id: estat amb una plaça que no ho és")
		}
		return v.Compte, v.Placa, nil
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		_, _ = io.Copy(io.Discard, body)
		return "", "", nil
	}
	_, _ = io.Copy(io.Discard, body)
	return "", "", errors.New("xen-id: status " + strconv.Itoa(resp.StatusCode))
}

func (c idClient) Exportacio(ctx context.Context, cookie, ip, origen string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/exportacio", strings.NewReader("{}"))
	if err != nil {
		return 0, err
	}
	req.AddCookie(&http.Cookie{Name: galeta, Value: cookie})
	req.Header.Set("Content-Type", "application/json")
	// xen-id takes a POST only from the origin of the app: xen-api speaks
	// for the person whose session it carries, and says so.
	req.Header.Set("Origin", origen)
	if ip != "" {
		req.Header.Set("X-Forwarded-For", ip)
	}
	resp, err := c.c.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	defer io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	switch resp.StatusCode {
	case http.StatusOK:
		return 0, nil
	case http.StatusTooManyRequests:
		n, err := strconv.Atoi(resp.Header.Get("Retry-After"))
		if err != nil || n < 1 || n > 3600 {
			n = 3600
		}
		return n, nil
	}
	return 0, errors.New("xen-id: exportacio: status " + strconv.Itoa(resp.StatusCode))
}

// nomPlaca is the form of a place: a lowercase letter and up to seven
// lowercase letters or digits (b01 … b50, and the one of Xen #1).
func nomPlaca(s string) bool {
	if len(s) < 1 || len(s) > 8 || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z') {
			return false
		}
	}
	return true
}

// refCompte is the form of Compte.Ref in identitat: 16 lowercase hex digits.
func refCompte(s string) bool {
	if len(s) != 16 {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}
