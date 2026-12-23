//go:build !js

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Synthetic test values: no real account, session or host.
const (
	testOrigen = "https://xen.example.test"
	bona       = "sessio-sintetica-bona"
	altra      = "sessio-sintetica-d-un-altre-compte"
	trencada   = "sessio-sintetica-estat-sense-compte"
	testCompte = "0123456789abcdef" // synthetic Compte.Ref of this Xen's account
	altreRef   = "fedcba9876543210"
)

// fakeID is xen-id: 200 for the good session, 401 for any other.
type fakeID struct {
	mu     sync.Mutex
	status int // forced status, if not 0
	// What POST /api/exportacio answers (0 is 200) and what it received.
	expStatus int
	expEspera string
	exports   []string // cookie|origin|content type|xff|body

	xff    []string
	cookie []string
}

func (f *fakeID) server(t *testing.T) *httptest.Server {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Method == http.MethodPost && r.URL.Path == "/api/exportacio" {
			c, _ := r.Cookie(galeta)
			v := ""
			if c != nil {
				v = c.Value
			}
			b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<10))
			f.exports = append(f.exports, strings.Join([]string{v, r.Header.Get("Origin"), r.Header.Get("Content-Type"), r.Header.Get("X-Forwarded-For"), string(b)}, "|"))
			if f.expEspera != "" {
				w.Header().Set("Retry-After", f.expEspera)
			}
			if f.expStatus != 0 {
				w.WriteHeader(f.expStatus)
			}
			io.WriteString(w, `{"ok":true}`)
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != "/api/estat" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		f.xff = append(f.xff, r.Header.Get("X-Forwarded-For"))
		c, err := r.Cookie(galeta)
		if err == nil {
			f.cookie = append(f.cookie, c.Value)
		}
		switch {
		case f.status != 0:
			w.WriteHeader(f.status)
		case err == nil && c.Value == bona:
			io.WriteString(w, `{"Compte":"`+testCompte+`","Correu":"sintetic@example.test"}`)
		case err == nil && c.Value == altra:
			io.WriteString(w, `{"Compte":"`+altreRef+`"}`)
		case err == nil && c.Value == trencada:
			io.WriteString(w, `{"Correu":"sintetic@example.test"}`)
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

// fakeMotor listens on a Unix socket and answers what reply says.
type fakeMotor struct {
	mu     sync.Mutex
	orders []map[string]any
	reply  string
	export string // the answer to exporta; "" is one small block
	// stream, when set, answers exporta by writing to the connection itself.
	stream func(c net.Conn)
}

const blocsProva = `{"ok":true,"blocs":{"trajectoria":"eyJ4IjoxfQ=="}}`

func (f *fakeMotor) listen(t *testing.T) string {
	dir, err := os.MkdirTemp("", "xa")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, "m.sock")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			raw, _ := io.ReadAll(io.LimitReader(c, 4<<10))
			var o map[string]any
			_ = json.Unmarshal(raw, &o)
			f.mu.Lock()
			f.orders = append(f.orders, o)
			reply, stream := f.reply, f.stream
			if o["ordre"] == "exporta" {
				if reply = f.export; reply == "" {
					reply = blocsProva
				}
			} else {
				stream = nil
			}
			f.mu.Unlock()
			go func() {
				defer c.Close()
				if stream != nil {
					stream(c)
					return
				}
				io.WriteString(c, reply)
			}()
		}
	}()
	return path
}

func (f *fakeMotor) set(reply string) {
	f.mu.Lock()
	f.reply = reply
	f.mu.Unlock()
}

func (f *fakeMotor) last() map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.orders) == 0 {
		return nil
	}
	return f.orders[len(f.orders)-1]
}

func (f *fakeMotor) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.orders)
}

type rig struct {
	a  *api
	h  http.Handler
	id *fakeID
	m  *fakeMotor
	lg *bytes.Buffer
}

func newRig(t *testing.T) *rig {
	id := &fakeID{}
	m := &fakeMotor{reply: `{"ok":true,"vista":{"versio":1,"estat":"res"}}`}
	ids := id.server(t)
	path := m.listen(t)
	lg := &bytes.Buffer{}
	a := newAPI(testOrigen, testCompte, newIDClient(ids.URL), motorClient{path: path}, log.New(lg, "", 0))
	return &rig{a: a, h: a.Handler(), id: id, m: m, lg: lg}
}

type req struct {
	method, path, body string
	cookie, origin, ct string
	remote, xff        string
}

func (r *rig) do(q req) *httptest.ResponseRecorder {
	hr := httptest.NewRequest(q.method, q.path, strings.NewReader(q.body))
	if q.cookie != "" {
		hr.AddCookie(&http.Cookie{Name: galeta, Value: q.cookie})
	}
	if q.origin != "" {
		hr.Header.Set("Origin", q.origin)
	}
	if q.ct != "" {
		hr.Header.Set("Content-Type", q.ct)
	}
	if q.remote != "" {
		hr.RemoteAddr = q.remote
	}
	if q.xff != "" {
		hr.Header.Set("X-Forwarded-For", q.xff)
	}
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, hr)
	return w
}

func post(path, body string) req {
	return req{method: "POST", path: path, body: body, cookie: bona, origin: testOrigen, ct: "application/json"}
}

func get(path string) req { return req{method: "GET", path: path, cookie: bona} }

func code(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var v struct{ Error string }
	_ = json.Unmarshal(w.Body.Bytes(), &v)
	return v.Error
}

func TestAvuiPassesTheViewThrough(t *testing.T) {
	r := newRig(t)
	r.m.set(`{"ok":true,"vista":{"versio":1,"estat":"troballes","troballes":[{"seq":3}]}}`)
	w := r.do(get("/api/xen/avui"))
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var v map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || v["estat"] != "troballes" {
		t.Fatalf("view not passed through: %s", w.Body)
	}
	if o := r.m.last(); o["ordre"] != "vista" || o["dia"] != nil {
		t.Fatalf("order %v", o)
	}
	w = r.do(get("/api/xen/avui?dia=7"))
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	if o := r.m.last(); o["ordre"] != "vista" || o["dia"] != float64(7) {
		t.Fatalf("order %v", o)
	}
}

func TestAvuiRejectsBadQueries(t *testing.T) {
	r := newRig(t)
	for _, q := range []string{"?dia=0", "?dia=-1", "?dia=01", "?dia=x", "?dia=1&dia=2", "?dia=1&mode=llista", "?altre=1", "?dia=1000001", "?dia=+3"} {
		w := r.do(get("/api/xen/avui" + q))
		if w.Code != 400 || code(t, w) != "format" {
			t.Errorf("%s: status %d %s", q, w.Code, w.Body)
		}
	}
	if r.m.count() != 0 {
		t.Fatalf("a bad query reached the motor")
	}
}

func TestOrders(t *testing.T) {
	r := newRig(t)
	r.m.set(`{"ok":true}`)
	cases := []struct {
		path, body string
		want       map[string]any
	}{
		{"/api/xen/resposta", `{"proposta":4,"resposta":"si"}`, map[string]any{"ordre": "resposta", "proposta": float64(4), "resposta": "si"}},
		{"/api/xen/resposta", `{"proposta":4,"resposta":"no_ara"}`, map[string]any{"ordre": "resposta", "proposta": float64(4), "resposta": "no_ara"}},
		{"/api/xen/resposta", `{"proposta":4,"resposta":"soroll"}`, map[string]any{"ordre": "resposta", "proposta": float64(4), "resposta": "soroll"}},
		{"/api/xen/fet", `{"proposta":9}`, map[string]any{"ordre": "fet", "proposta": float64(9)}},
		{"/api/xen/represa", `{}`, map[string]any{"ordre": "represa"}},
	}
	for _, c := range cases {
		w := r.do(post(c.path, c.body))
		if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"ok":true}` {
			t.Fatalf("%s: status %d %s", c.path, w.Code, w.Body)
		}
		got, _ := json.Marshal(r.m.last())
		want, _ := json.Marshal(c.want)
		if !bytes.Equal(got, want) {
			t.Fatalf("%s: order %s, want %s", c.path, got, want)
		}
	}
}

func TestBadBodies(t *testing.T) {
	r := newRig(t)
	cases := []struct{ path, body string }{
		{"/api/xen/resposta", `{"proposta":4,"resposta":"pendent"}`},
		{"/api/xen/resposta", `{"proposta":0,"resposta":"si"}`},
		{"/api/xen/resposta", `{"proposta":4}`},
		{"/api/xen/resposta", `{"proposta":4,"resposta":"si","ordre":"represa"}`},
		{"/api/xen/resposta", `{"proposta":4,"resposta":"si"}{"proposta":5,"resposta":"si"}`},
		{"/api/xen/resposta", `[]`},
		{"/api/xen/fet", `{"proposta":"4"}`},
		{"/api/xen/fet", `{}`},
		{"/api/xen/represa", ``},
		{"/api/xen/represa", `{"ordre":"vista"}`},
		{"/api/xen/fet", `{"proposta":1,"x":"` + strings.Repeat("a", maxBody) + `"}`},
	}
	for _, c := range cases {
		w := r.do(post(c.path, c.body))
		if w.Code != 400 || code(t, w) != "format" {
			t.Errorf("%s %.40s: status %d %s", c.path, c.body, w.Code, w.Body)
		}
	}
	if r.m.count() != 0 {
		t.Fatalf("a bad body reached the motor: %v", r.m.last())
	}
}

func TestSession(t *testing.T) {
	r := newRig(t)
	for _, q := range []req{
		{method: "GET", path: "/api/xen/avui"},
		{method: "GET", path: "/api/xen/avui", cookie: "una-altra"},
		{method: "POST", path: "/api/xen/represa", body: `{}`, origin: testOrigen, ct: "application/json"},
		{method: "POST", path: "/api/xen/represa", body: `{}`, origin: testOrigen, ct: "application/json", cookie: "una-altra"},
	} {
		w := r.do(q)
		if w.Code != 401 || code(t, w) != "sessio" {
			t.Errorf("%s %s cookie %q: status %d", q.method, q.path, q.cookie, w.Code)
		}
	}
	if r.m.count() != 0 {
		t.Fatalf("an order without a session reached the motor")
	}
	// xen-id down or failing: 502, and no order.
	r.id.mu.Lock()
	r.id.status = http.StatusInternalServerError
	r.id.mu.Unlock()
	if w := r.do(get("/api/xen/avui")); w.Code != 502 || code(t, w) != "comptes" {
		t.Fatalf("xen-id failing: status %d", w.Code)
	}
	// A redirect from xen-id is not followed and is not a session.
	r.id.mu.Lock()
	r.id.status = http.StatusFound
	r.id.mu.Unlock()
	if w := r.do(get("/api/xen/avui")); w.Code != 502 {
		t.Fatalf("redirect: status %d", w.Code)
	}
	if r.m.count() != 0 {
		t.Fatalf("an order reached the motor while xen-id failed")
	}
	// The cookie is never logged.
	if strings.Contains(r.lg.String(), bona) || strings.Contains(r.lg.String(), "una-altra") {
		t.Fatalf("a session value reached the log: %q", r.lg.String())
	}
}

// TestClientIPGoesToXenID checks which address goes on to xen-id (E21b):
// behind the socket, the last X-Forwarded-For entry, whole (not its /64);
// on loopback, always the peer, whatever the header says.
func TestClientIPGoesToXenID(t *testing.T) {
	r := newRig(t)
	r.a.proxy = true
	q := get("/api/xen/avui")
	q.remote = "@"
	for _, xff := range []string{"203.0.113.9, 198.51.100.7", "2001:db8:1:2:3::4", "no-ip"} {
		q.xff = xff
		if w := r.do(q); w.Code != 200 {
			t.Fatalf("status %d", w.Code)
		}
	}
	q.xff = ""
	if w := r.do(q); w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	r.a.proxy = false
	q.remote = "127.0.0.1:5000" // loopback: its X-Forwarded-For is not trusted
	q.xff = "198.51.100.8"
	if w := r.do(q); w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	r.id.mu.Lock()
	defer r.id.mu.Unlock()
	if want := []string{"198.51.100.7", "2001:db8:1:2:3::4", "", "", "127.0.0.1"}; strings.Join(r.id.xff, "|") != strings.Join(want, "|") {
		t.Fatalf("xen-id saw %q, want %q", r.id.xff, want)
	}
	if len(r.id.cookie) != 5 {
		t.Fatalf("xen-id saw cookies %v", r.id.cookie)
	}
}

// TestRateLimitIPv6 checks that the requests of one /64 share the limit,
// whatever address of it each one comes from (E21b, BUILDER249).
func TestRateLimitIPv6(t *testing.T) {
	r := newRig(t)
	r.a.proxy = true
	ara := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	r.a.ara = func() time.Time { return ara }
	q := req{method: "GET", path: "/api/xen/avui", remote: "@", cookie: bona}
	for i := 0; i < perMinut; i++ {
		q.xff = fmt.Sprintf("2001:db8:7:8:%x::1", i+1)
		if w := r.do(q); w.Code != 200 {
			t.Fatalf("request %d: status %d", i, w.Code)
		}
	}
	q.xff = "2001:db8:7:8:ffff:ffff:ffff:ffff"
	if w := r.do(q); w.Code != 429 {
		t.Fatalf("same /64 over the limit: status %d", w.Code)
	}
	q.xff = "2001:db8:7:9::1"
	if w := r.do(q); w.Code != 200 {
		t.Fatalf("another /64: status %d", w.Code)
	}
}

// TestUnixSockets runs xen-api on a Unix socket, with xen-id behind
// another one, as deployed (E21b): the request goes through both sockets
// and the client's address reaches xen-id.
func TestUnixSockets(t *testing.T) {
	dir, err := os.MkdirTemp("", "xs")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	id := &fakeID{}
	idl, err := net.Listen("unix", filepath.Join(dir, "id.sock"))
	if err != nil {
		t.Fatal(err)
	}
	ids := httptest.NewUnstartedServer(nil)
	ids.Listener.Close()
	ids.Listener = idl
	ids.Config.Handler = id.server(t).Config.Handler
	ids.Start()
	t.Cleanup(ids.Close)
	m := &fakeMotor{reply: `{"ok":true,"vista":{"versio":1,"estat":"res"}}`}
	mpath := m.listen(t)
	l, proxy, err := escoltaA("unix:" + filepath.Join(dir, "api.sock"))
	if err != nil || !proxy {
		t.Fatalf("escolta: %v %v", proxy, err)
	}
	fi, err := os.Stat(filepath.Join(dir, "api.sock"))
	if err != nil || fi.Mode().Perm() != 0o660 {
		t.Fatalf("socket mode: %v %v", fi.Mode(), err)
	}
	a := newAPI(testOrigen, testCompte, newIDClient("unix:"+filepath.Join(dir, "id.sock")), motorClient{path: mpath}, log.New(io.Discard, "", 0))
	a.proxy = proxy
	srv := &http.Server{Handler: a.Handler()}
	go srv.Serve(l)
	t.Cleanup(func() { srv.Close() })
	c := &http.Client{Transport: unixTransport(filepath.Join(dir, "api.sock"))}
	hr, _ := http.NewRequest("GET", "http://app/api/xen/avui", nil)
	hr.AddCookie(&http.Cookie{Name: galeta, Value: bona})
	hr.Header.Set("X-Forwarded-For", "203.0.113.77")
	resp, err := c.Do(hr)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"estat":"res"`) {
		t.Fatalf("status %d %s", resp.StatusCode, body)
	}
	id.mu.Lock()
	defer id.mu.Unlock()
	if strings.Join(id.xff, " ") != "203.0.113.77" {
		t.Fatalf("xen-id saw %v", id.xff)
	}
}

func TestEscolta(t *testing.T) {
	for _, bad := range []string{"0.0.0.0:8080", "192.0.2.1:8080", "localhost:8080", "unix:rel/a.sock", "unix:/tmp/../tmp/a.sock"} {
		if l, _, err := escoltaA(bad); err == nil {
			l.Close()
			t.Errorf("%s: opened", bad)
		}
	}
	l, proxy, err := escoltaA("127.0.0.1:0")
	if err != nil || proxy {
		t.Fatalf("loopback: %v %v", proxy, err)
	}
	l.Close()
	file := filepath.Join(t.TempDir(), "fitxer")
	os.WriteFile(file, []byte("x"), 0o600)
	if _, _, err := escoltaA("unix:" + file); err == nil {
		t.Fatal("a file that is not a socket was opened")
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal("the file was removed")
	}
	for addr, want := range map[string]bool{
		"unix:/run/xen-id/id.sock": true, "http://127.0.0.1:8081": true, "unix:id.sock": false,
		"http://192.0.2.1:8081": false, "https://127.0.0.1:8081": false, "http://127.0.0.1:8081/x": false,
	} {
		if _, ok := idAdreca(addr); ok != want {
			t.Errorf("idAdreca(%s) = %v", addr, ok)
		}
	}
}

func TestOriginAndType(t *testing.T) {
	r := newRig(t)
	q := post("/api/xen/represa", `{}`)
	for _, o := range []string{"", "https://altre.example.test", "http://xen.example.test", testOrigen + "/", "null"} {
		q.origin = o
		if w := r.do(q); w.Code != 403 || code(t, w) != "origen" {
			t.Errorf("origin %q: status %d", o, w.Code)
		}
	}
	q = post("/api/xen/represa", `{}`)
	for _, ct := range []string{"", "text/plain", "application/x-www-form-urlencoded", "multipart/form-data", "application/jsonx"} {
		q.ct = ct
		if w := r.do(q); w.Code != 415 {
			t.Errorf("type %q: status %d", ct, w.Code)
		}
	}
	q.ct = "application/json; charset=utf-8"
	if w := r.do(q); w.Code != 200 {
		t.Fatalf("json with charset: status %d", w.Code)
	}
	g := get("/api/xen/avui")
	g.origin = "https://altre.example.test"
	if w := r.do(g); w.Code != 403 {
		t.Fatalf("GET from another origin: status %d", w.Code)
	}
	if r.m.count() != 1 {
		t.Fatalf("motor saw %d orders, want 1", r.m.count())
	}
}

func TestMethodsAndRoutes(t *testing.T) {
	r := newRig(t)
	for _, q := range []req{
		{method: "POST", path: "/api/xen/avui", cookie: bona, origin: testOrigen, ct: "application/json", body: `{}`},
		{method: "GET", path: "/api/xen/resposta", cookie: bona},
		{method: "PUT", path: "/api/xen/represa", cookie: bona, origin: testOrigen, ct: "application/json", body: `{}`},
		{method: "OPTIONS", path: "/api/xen/represa", origin: testOrigen},
	} {
		if w := r.do(q); w.Code != 405 {
			t.Errorf("%s %s: status %d", q.method, q.path, w.Code)
		}
	}
	for _, p := range []string{"/", "/api/xen", "/api/xen/vista", "/api/estat", "/api/xen/avui/", "/api/entrada"} {
		if w := r.do(get(p)); w.Code != 404 {
			t.Errorf("%s: status %d", p, w.Code)
		}
	}
	// E25: no route changes the sources of the Xen, with any method.
	for _, p := range []string{"/api/xen/fonts", "/api/fonts", "/api/xen/font"} {
		for _, q := range []req{get(p), post(p, `{"fonts":["github:sintetic/gamma"]}`)} {
			if w := r.do(q); w.Code != 404 {
				t.Errorf("%s %s: status %d", q.method, p, w.Code)
			}
		}
	}
	if r.m.count() != 0 {
		t.Fatalf("a wrong route reached the motor")
	}
}

// The list of routes is closed: the ones of the app, no other (BUILDER234).
func TestRutes(t *testing.T) {
	var got []string
	for _, rt := range rutes {
		got = append(got, rt.metode+" "+rt.cami)
	}
	want := "GET /api/xen/avui|POST /api/xen/resposta|POST /api/xen/fet|POST /api/xen/represa|GET /api/xen/exporta|GET /api/xen/naixement|POST /api/xen/neix"
	if strings.Join(got, "|") != want {
		t.Fatalf("routes %v", got)
	}
}

func TestHeaders(t *testing.T) {
	r := newRig(t)
	for _, q := range []req{get("/api/xen/avui"), {method: "GET", path: "/api/xen/avui"}, get("/no")} {
		w := r.do(q)
		h := w.Header()
		if h.Get("Cache-Control") != "no-store" || h.Get("X-Content-Type-Options") != "nosniff" ||
			h.Get("Referrer-Policy") != "no-referrer" || !strings.HasPrefix(h.Get("Content-Security-Policy"), "default-src 'none'") {
			t.Errorf("%s: headers %v", q.path, h)
		}
		if h.Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s: CORS header", q.path)
		}
		if !strings.HasPrefix(h.Get("Content-Type"), "application/json") {
			t.Errorf("%s: content type %q", q.path, h.Get("Content-Type"))
		}
	}
}

func TestMotorCodes(t *testing.T) {
	r := newRig(t)
	cases := []struct {
		reply  string
		status int
		code   string
	}{
		{`{"ok":false,"error":"busy"}`, 503, "ocupat"},
		{`{"ok":false,"error":"no_proposal"}`, 409, "no_proposal"},
		{`{"ok":false,"error":"not_paused"}`, 409, "not_paused"},
		{`{"ok":false,"error":"bad_answer"}`, 400, "format"},
		{`{"ok":false,"error":"bad_request"}`, 400, "format"},
		{`{"ok":false,"error":"sense_organisme"}`, 409, "sense_organisme"},
		{`{"ok":false,"error":"no_xen"}`, 502, "motor"},
		{`{"ok":false,"error":"refused"}`, 502, "motor"},
		{`{"ok":false}`, 502, "motor"},
		{`no és json`, 502, "motor"},
		{``, 502, "motor"},
		{`{"ok":true,"vista":` + strings.Repeat(" ", maxMotor) + `{}}`, 502, "motor"},
	}
	for _, c := range cases {
		r.m.set(c.reply)
		w := r.do(post("/api/xen/fet", `{"proposta":2}`))
		if w.Code != c.status || code(t, w) != c.code {
			t.Errorf("%.40q: status %d %s, want %d %s", c.reply, w.Code, code(t, w), c.status, c.code)
		}
		if c.status == 503 && w.Header().Get("Retry-After") == "" {
			t.Errorf("busy without Retry-After")
		}
	}
	// A view order whose answer carries no view is a motor fault.
	r.m.set(`{"ok":true}`)
	if w := r.do(get("/api/xen/avui")); w.Code != 502 {
		t.Fatalf("view without view: status %d", w.Code)
	}
	// The motor's codes are logged; nothing of the request is.
	if strings.Contains(r.lg.String(), bona) {
		t.Fatalf("the session reached the log")
	}
}

func TestMotorAbsent(t *testing.T) {
	ids := (&fakeID{}).server(t)
	lg := &bytes.Buffer{}
	a := newAPI(testOrigen, testCompte, newIDClient(ids.URL), motorClient{path: filepath.Join(t.TempDir(), "cap.sock")}, log.New(lg, "", 0))
	w := httptest.NewRecorder()
	hr := httptest.NewRequest("GET", "/api/xen/avui", nil)
	hr.AddCookie(&http.Cookie{Name: galeta, Value: bona})
	a.Handler().ServeHTTP(w, hr)
	if w.Code != 502 || code(t, w) != "motor" {
		t.Fatalf("status %d %s", w.Code, w.Body)
	}
}

func TestRateLimit(t *testing.T) {
	r := newRig(t)
	ara := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	r.a.ara = func() time.Time { return ara }
	q := req{method: "GET", path: "/api/xen/avui", remote: "192.0.2.1:1", cookie: bona}
	for i := 0; i < perMinut; i++ {
		if w := r.do(q); w.Code != 200 {
			t.Fatalf("request %d: status %d", i, w.Code)
		}
	}
	w := r.do(q)
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatalf("over the limit: status %d", w.Code)
	}
	q2 := q
	q2.remote = "192.0.2.2:1"
	if w := r.do(q2); w.Code != 200 {
		t.Fatalf("another IP: status %d", w.Code)
	}
	ara = ara.Add(time.Minute)
	if w := r.do(q); w.Code != 200 {
		t.Fatalf("after a minute: status %d", w.Code)
	}
	r.id.mu.Lock()
	n := len(r.id.xff)
	r.id.mu.Unlock()
	if n != perMinut+2 {
		t.Fatalf("xen-id saw %d checks, want %d: a limited request must not reach it", n, perMinut+2)
	}
}

func TestFlags(t *testing.T) {
	bad := [][]string{
		nil,
		{"altre"},
		{"serveix"},
		{"serveix", "--escolta", "0.0.0.0:8080", "--origen", testOrigen, "--id", "http://127.0.0.1:8081", "--motor", "/run/m.sock", "--compte", testCompte},
		{"serveix", "--escolta", "localhost:8080", "--origen", testOrigen, "--id", "http://127.0.0.1:8081", "--motor", "/run/m.sock", "--compte", testCompte},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", "http://xen.example.test", "--id", "http://127.0.0.1:8081", "--motor", "/run/m.sock", "--compte", testCompte},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen + "/app", "--id", "http://127.0.0.1:8081", "--motor", "/run/m.sock", "--compte", testCompte},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen, "--id", "http://192.0.2.1:8081", "--motor", "/run/m.sock", "--compte", testCompte},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen, "--id", "https://127.0.0.1:8081", "--motor", "/run/m.sock", "--compte", testCompte},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen, "--id", "http://127.0.0.1:8081/x", "--motor", "/run/m.sock", "--compte", testCompte},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen, "--id", "http://u:p@127.0.0.1:8081", "--motor", "/run/m.sock", "--compte", testCompte},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen, "--id", "http://127.0.0.1:8081", "--compte", testCompte},
		// --compte missing, or not the form of a reference (BUILDER259).
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen, "--id", "http://127.0.0.1:8081", "--motor", "/run/m.sock"},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen, "--id", "http://127.0.0.1:8081", "--motor", "/run/m.sock", "--compte", "0123456789ABCDEF"},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen, "--id", "http://127.0.0.1:8081", "--motor", "/run/m.sock", "--compte", "albert@example.test"},
		{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen, "--id", "http://127.0.0.1:8081", "--motor", "/run/m.sock", "--compte", testCompte, "extra"},
	}
	for _, a := range bad {
		var e bytes.Buffer
		if c := run(a, &e); c != 2 {
			t.Errorf("%v: exit %d", a, c)
		}
	}
}

// TestCompte: each Xen is served only to its own account (BUILDER259, the
// CTO's condition before the first tester). A live session of another
// account gets 403 and sends no order; an answer of xen-id with no account
// is an error (502), never a pass.
func TestCompte(t *testing.T) {
	r := newRig(t)
	for _, q := range []req{
		{method: "GET", path: "/api/xen/avui", cookie: altra},
		{method: "POST", path: "/api/xen/represa", body: `{}`, origin: testOrigen, ct: "application/json", cookie: altra},
		{method: "POST", path: "/api/xen/resposta", body: `{"proposta":1,"resposta":"si"}`, origin: testOrigen, ct: "application/json", cookie: altra},
	} {
		if w := r.do(q); w.Code != 403 || code(t, w) != "compte" {
			t.Errorf("%s %s of another account: status %d", q.method, q.path, w.Code)
		}
	}
	if w := r.do(req{method: "GET", path: "/api/xen/avui", cookie: trencada}); w.Code != 502 || code(t, w) != "comptes" {
		t.Errorf("estat with no account: status %d", w.Code)
	}
	if r.m.count() != 0 {
		t.Fatalf("an order of another account reached the motor")
	}
	if strings.Contains(r.lg.String(), altreRef) || strings.Contains(r.lg.String(), testCompte) {
		t.Fatalf("an account reference reached the log: %q", r.lg.String())
	}
	if w := r.do(req{method: "GET", path: "/api/xen/avui", cookie: bona}); w.Code != 200 {
		t.Fatalf("own account: status %d", w.Code)
	}
}
