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
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	maxBody  = 4 << 10 // a request of the app
	maxMotor = 1 << 20 // an answer of the motor
	// maxExporta is the most the answer to exporta may weigh on the wire:
	// the limit of the motor (about 32 MiB of organism in base64), which
	// answers massa_gran before it sends more.
	maxExporta = 44 << 20
	// exportaTemps is how long an export may take from the order to its
	// last byte at the client, under the server's WriteTimeout. A client
	// that does not read is cut then.
	exportaTemps = 25 * time.Second
	// exportaTros is the buffer an export is passed on with: the answer of
	// the motor is never held whole (S15 of the independent review).
	exportaTros = 32 << 10
	galeta      = "__Host-xen-sessio"
	perMinut    = 120 // requests per IP and minute
	ipsMax      = 10000
	motorTemps  = 10 * time.Second
	idTemps     = 5 * time.Second
)

// sessions checks a session cookie with xen-id.
type sessions interface {
	// Compte is the account of the session: its reference (Compte.Ref of
	// identitat), or "" when the session is not alive, and the place the
	// account holds, or "" when it holds none. esborrant: the account and
	// its organism are being erased.
	Compte(ctx context.Context, cookie, ip string) (compte, placa string, esborrant bool, err error)
	// Exportacio asks xen-id to count one download of the organism against
	// the account of the session and to write it in its log. segons > 0
	// means the account is over its limit and how long it has to wait.
	Exportacio(ctx context.Context, cookie, ip, origen string) (segons int, err error)
}

// motor sends one order to xen-motor and returns its raw answer.
type motor interface {
	Send(ctx context.Context, order any) (motorAnswer, error)
	// Open sends an order and returns the connection its answer comes
	// by, for the export to be passed on as it arrives.
	Open(ctx context.Context, order any) (corrent, error)
}

// corrent is the answer of the motor, still to be read.
type corrent interface {
	io.ReadCloser
	SetReadDeadline(time.Time) error
}

type motorAnswer struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	View  json.RawMessage `json:"vista,omitempty"`
	Birth json.RawMessage `json:"naixement,omitempty"`
}

type api struct {
	exportaTemps time.Duration // exportaTemps, shorter in tests
	obertes      atomic.Int32  // exports being passed on now
	places       bool          // xens is keyed by place (the closed list), not by account
	proxy        bool          // behind Caddy on the socket: X-Forwarded-For is trusted (escoltaA)
	origen       string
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
	return &api{origen: origen, xens: xens, id: id, log: lg, ara: time.Now, ips: map[string]*comptador{}, exportaTemps: exportaTemps}
}

// ruta is one route. The list is closed (TestRutes): one per order of the
// motor that the app needs, and no other (BUILDER234).
type ruta struct {
	metode, cami string
	f            func(a *api, m motor, r *http.Request) (any, error)
}

// obertesEsborrant are the only routes open while an account is being erased
// (B6). Both only read the place of the account.
var obertesEsborrant = map[string]bool{
	"/api/xen/exporta":   true,
	"/api/xen/naixement": true, // whether there ever was an organism to download (B4)
}

var rutes = []ruta{
	{"GET", "/api/xen/avui", (*api).avui},
	{"POST", "/api/xen/resposta", (*api).resposta},
	{"POST", "/api/xen/fet", (*api).fet},
	{"POST", "/api/xen/represa", (*api).represa},
	{"GET", "/api/xen/exporta", (*api).exporta},
	{"GET", "/api/xen/naixement", (*api).naixement},
	{"POST", "/api/xen/neix", (*api).neix},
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
	compte, placa, esborrant, err := a.id.Compte(r.Context(), c.Value, fwd)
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
	// While it is being erased (B6, doc 33) the organism is paused and can
	// only be downloaded. No route out of obertesEsborrant reaches its
	// motor: nothing starts it again nor writes in its place.
	if esborrant && !obertesEsborrant[rt.cami] {
		escriu(w, http.StatusConflict, map[string]string{"error": "esborrat"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	v, err := rt.f(a, m, r)
	var e errHTTP
	switch {
	case err == nil:
		if f, ok := v.(*flux); ok {
			defer f.r.Close()
			a.obertes.Add(1)
			defer a.obertes.Add(-1)
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			// A client that does not read is cut at the same time.
			_ = http.NewResponseController(w).SetWriteDeadline(f.fins)
			w.WriteHeader(http.StatusOK)
			if err := f.passa(w); err != nil {
				// The answer has started and has no length: the only way
				// to say that it is not whole is to break the connection,
				// so that the browser never takes a cut file for a good one.
				a.log.Printf("exporta: %v", err)
				panic(http.ErrAbortHandler)
			}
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

// ordre sends an order and maps the motor's code to an answer. propis are
// the codes that only this order may get, with their answers.
func (a *api) ordre(m motor, r *http.Request, order any, propis ...errHTTP) (motorAnswer, error) {
	ctx, cancel := context.WithTimeout(r.Context(), motorTemps)
	defer cancel()
	ans, err := m.Send(ctx, order)
	if err != nil {
		return motorAnswer{}, err
	}
	for _, e := range propis {
		if ans.Error == e.code {
			return motorAnswer{}, e
		}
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

// errRefusada is the no of a motor that does not take the orders of a place
// of the beta: the one of Xen #1, or a folder that it cannot trust.
var errRefusada = errHTTP{status: http.StatusForbidden, code: "refused"}

// naixement says where the place of the session is on its way to an
// organism (B4, doc 33): sense_repos, preparant, a_punt or error, as the
// motor wrote it.
func (a *api) naixement(m motor, r *http.Request) (any, error) {
	if len(r.URL.Query()) != 0 {
		return nil, errFormat
	}
	ans, err := a.ordre(m, r, struct {
		Order string `json:"ordre"`
	}{"naixement"}, errRefusada)
	if err != nil {
		return nil, err
	}
	if len(ans.Birth) == 0 {
		return nil, errors.New("motor: no naixement")
	}
	return ans.Birth, nil
}

// repoRe is the closed form of a repository, owner/name in lowercase: the
// one of adapter/naixement, which this command cannot import (BUILDER233).
// TestReposNets passes the same table through both.
var repoRe = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9]|-[a-z0-9]){0,38}/[a-z0-9._-]{1,100}$`)

// reposNets returns the canonical list, in lowercase, sorted and none twice,
// or nil if it is not 1 to 3 names owner/name. It takes no address: the
// screen turns what a person pastes into a name.
func reposNets(list []string) []string {
	var out []string
	for _, s := range list {
		s = strings.ToLower(s)
		_, nom, _ := strings.Cut(s, "/")
		if !repoRe.MatchString(s) || nom == "." || nom == ".." {
			return nil
		}
		out = append(out, s)
	}
	slices.Sort(out)
	out = slices.Compact(out)
	if len(out) > 3 {
		return nil
	}
	return out
}

// neix asks for the organism of the place of the session, with 1 to 3
// public repositories. The list goes to the motor in its canonical form,
// and the motor checks it again. An ok means that the request is left, not
// that the organism is there: naixement says how it goes.
func (a *api) neix(m motor, r *http.Request) (any, error) {
	var in struct {
		Repos []string `json:"repos"`
	}
	if err := llegeix(r, &in); err != nil {
		return nil, err
	}
	repos := reposNets(in.Repos)
	if repos == nil {
		return nil, errFormat
	}
	// The motor counts the requests of a place by UTC day.
	ara := a.ara().UTC()
	dema := time.Date(ara.Year(), ara.Month(), ara.Day()+1, 0, 0, 0, 0, time.UTC)
	if _, err := a.ordre(m, r, struct {
		Order string   `json:"ordre"`
		Repos []string `json:"repos"`
	}{"neix", repos}, errRefusada,
		errHTTP{status: http.StatusConflict, code: "ja_nascut"},
		errHTTP{status: http.StatusConflict, code: "preparant"},
		errHTTP{status: http.StatusTooManyRequests, code: "massa_intents", espera: int(dema.Sub(ara)/time.Second) + 1},
	); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

// flux is an export on its way: what was read of it to know that it is
// one, and the connection the rest comes by.
type flux struct {
	cap  []byte
	r    corrent
	fins time.Time // the motor and the client have until then
}

// passa copies the export to the client in pieces of exportaTros. It is an
// error if the motor sends more than maxExporta, if the connection breaks,
// or if what came does not end as the answer of the motor ends: a motor
// that dies halfway must not leave a file that looks complete.
func (f *flux) passa(w io.Writer) error {
	if _, err := w.Write(f.cap); err != nil {
		return err
	}
	buf := make([]byte, exportaTros)
	total, cua := len(f.cap), []byte(nil)
	for {
		n, err := f.r.Read(buf)
		if total += n; total > maxExporta {
			return errors.New("motor: export over the limit")
		}
		if n > 0 {
			cua = append(cua, buf[:n]...)
			if len(cua) > 4 {
				cua = cua[len(cua)-4:]
			}
			if _, werr := w.Write(buf[:n]); werr != nil {
				return werr
			}
		}
		if err == io.EOF {
			break
		} else if err != nil {
			return errors.New("motor: export cut")
		}
	}
	if !bytes.HasSuffix(bytes.TrimRight(cua, "\n"), []byte("}}")) {
		return errors.New("motor: export without its end")
	}
	return nil
}

// okExporta is how the motor's answer to exporta starts when it carries the
// blocks. Anything else is a short error, read as any other answer.
var okExporta = []byte(`{"ok":true,"blocs":{`)

// exporta passes on the blocks of the organism of the session, for its
// browser to seal them with a phrase that never leaves the page (doc 31,
// P2). xen-id is asked first: it counts the download against the account
// (6 an hour) and writes it in its log, and a no gives nothing. The blocks
// go to the client as they come from the motor, never held whole: a client
// that reads slowly keeps a buffer of exportaTros and the motor of its own
// place, and nothing of anybody else (S15).
func (a *api) exporta(m motor, r *http.Request) (any, error) {
	if len(r.URL.Query()) != 0 {
		return nil, errFormat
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
	inici := a.ara()
	ctx, cancel := context.WithTimeout(r.Context(), motorTemps)
	defer cancel()
	f, err := m.Open(ctx, struct {
		Order string `json:"ordre"`
	}{"exporta"})
	if err != nil {
		return nil, err
	}
	cap := make([]byte, len(okExporta))
	n, _ := io.ReadFull(f, cap)
	if bytes.Equal(cap[:n], okExporta) {
		// The motor had motorTemps to start; the rest, with the client
		// reading, has until exportaTemps from the order.
		fins := inici.Add(a.exportaTemps)
		_ = f.SetReadDeadline(fins)
		return &flux{cap: cap, r: f, fins: fins}, nil
	}
	defer f.Close()
	rest, err := io.ReadAll(io.LimitReader(f, maxMotor))
	raw := append(cap[:n], rest...)
	var ans motorAnswer
	if err != nil || len(raw) > maxMotor || json.Unmarshal(raw, &ans) != nil || ans.OK || ans.Error == "" {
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

func (m motorClient) Open(ctx context.Context, order any) (corrent, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", m.path)
	if err != nil {
		return nil, err
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(dl)
	}
	if err := json.NewEncoder(c).Encode(order); err != nil {
		c.Close()
		return nil, err
	}
	if uc, ok := c.(*net.UnixConn); ok {
		_ = uc.CloseWrite()
	}
	return c, nil
}

func (m motorClient) Send(ctx context.Context, order any) (motorAnswer, error) {
	c, err := m.Open(ctx, order)
	if err != nil {
		return motorAnswer{}, err
	}
	defer c.Close()
	raw, err := io.ReadAll(io.LimitReader(c, maxMotor+1))
	if err != nil || len(raw) > maxMotor {
		return motorAnswer{}, errors.New("motor: answer unreadable or too big")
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

func (c idClient) Compte(ctx context.Context, cookie, ip string) (compte, placa string, esborrant bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api/estat", nil)
	if err != nil {
		return "", "", false, err
	}
	req.AddCookie(&http.Cookie{Name: galeta, Value: cookie})
	// xen-id counts its limits by the client's IP, as Caddy gave it. With
	// no address the header goes empty, and xen-id groups such requests.
	if ip != "" {
		req.Header.Set("X-Forwarded-For", ip)
	}
	resp, err := c.c.Do(req)
	if err != nil {
		return "", "", false, err
	}
	defer resp.Body.Close()
	body := io.LimitReader(resp.Body, 64<<10)
	switch resp.StatusCode {
	case http.StatusOK:
		var v struct {
			Compte, Placa string
			Esborrat      int64 // when it will be erased; 0 or absent: it will not
		}
		if err := json.NewDecoder(body).Decode(&v); err != nil {
			return "", "", false, errors.New("xen-id: estat il·legible")
		}
		if !refCompte(v.Compte) {
			return "", "", false, errors.New("xen-id: estat sense compte")
		}
		if v.Placa != "" && !nomPlaca(v.Placa) {
			return "", "", false, errors.New("xen-id: estat amb una plaça que no ho és")
		}
		return v.Compte, v.Placa, v.Esborrat != 0, nil
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		_, _ = io.Copy(io.Discard, body)
		return "", "", false, nil
	}
	_, _ = io.Copy(io.Discard, body)
	return "", "", false, errors.New("xen-id: status " + strconv.Itoa(resp.StatusCode))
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
