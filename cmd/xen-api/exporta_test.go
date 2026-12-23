package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestExporta: the blocks come back byte for byte as the motor sent them,
// after xen-id counted the download against the session of the request.
func TestExporta(t *testing.T) {
	r := newRig(t)
	w := r.do(req{method: "GET", path: "/api/xen/exporta", cookie: bona, remote: "203.0.113.9:4000"})
	if w.Code != 200 || w.Body.String() != blocsProva {
		t.Fatalf("status %d body %.80s", w.Code, w.Body)
	}
	h := w.Header()
	if h.Get("Cache-Control") != "no-store" || h.Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(h.Get("Content-Type"), "application/json") {
		t.Fatalf("headers %v", h)
	}
	if o := r.m.last(); len(o) != 1 || o["ordre"] != "exporta" {
		t.Fatalf("order %v", o)
	}
	want := bona + "|" + testOrigen + "|application/json|203.0.113.9|{}"
	if len(r.id.exports) != 1 || r.id.exports[0] != want {
		t.Fatalf("xen-id was asked %q", r.id.exports)
	}
	if strings.Contains(r.lg.String(), bona) || strings.Contains(r.lg.String(), testCompte) {
		t.Fatalf("log: %q", r.lg.String())
	}
	// Nothing in the request is an option of the export.
	n := r.m.count()
	for _, q := range []string{"?xen=2", "?format=json", "?frase=x"} {
		if w := r.do(get("/api/xen/exporta" + q)); w.Code != 400 {
			t.Errorf("%s: status %d", q, w.Code)
		}
	}
	if w := r.do(post("/api/xen/exporta", "{}")); w.Code != 405 {
		t.Errorf("POST: status %d", w.Code)
	}
	if w := r.do(req{method: "GET", path: "/api/xen/exporta", cookie: altra}); w.Code != 403 {
		t.Errorf("another account: status %d", w.Code)
	}
	if w := r.do(req{method: "GET", path: "/api/xen/exporta"}); w.Code != 401 {
		t.Errorf("no session: status %d", w.Code)
	}
	if r.m.count() != n || len(r.id.exports) != 1 {
		t.Fatalf("a refused request reached the motor or was counted: %d orders, %d counts", r.m.count()-n, len(r.id.exports)-1)
	}
}

// TestExportaLimit: when xen-id says no, the motor is not asked and nothing
// of the organism is sent.
func TestExportaLimit(t *testing.T) {
	r := newRig(t)
	r.id.expStatus, r.id.expEspera = 429, "1200"
	w := r.do(get("/api/xen/exporta"))
	if w.Code != 429 || code(t, w) != "massa_exportacions" || w.Header().Get("Retry-After") != "1200" {
		t.Fatalf("over the limit: %d %s %q", w.Code, w.Body, w.Header().Get("Retry-After"))
	}
	// A wait that is not a sane number is told as the whole hour.
	for _, s := range []string{"", "x", "0", "-5", "999999"} {
		r.id.expEspera = s
		if w := r.do(get("/api/xen/exporta")); w.Code != 429 || w.Header().Get("Retry-After") != "3600" {
			t.Errorf("Retry-After %q of xen-id: %d %q", s, w.Code, w.Header().Get("Retry-After"))
		}
	}
	// xen-id fails, or answers what is not expected: nothing either.
	for _, st := range []int{500, 401, 403, 404, 302} {
		r.id.expStatus, r.id.expEspera = st, ""
		if w := r.do(get("/api/xen/exporta")); w.Code != 502 || code(t, w) != "comptes" {
			t.Errorf("xen-id answers %d: %d %s", st, w.Code, w.Body)
		}
	}
	if r.m.count() != 0 {
		t.Fatalf("the motor was asked %d times without the yes of xen-id", r.m.count())
	}
	if strings.Contains(r.lg.String(), bona) {
		t.Fatalf("log: %q", r.lg.String())
	}
}

func TestExportaCodisDelMotor(t *testing.T) {
	r := newRig(t)
	for _, c := range []struct {
		reply  string
		status int
		code   string
	}{
		{`{"ok":false,"error":"busy"}`, 503, "ocupat"},
		{`{"ok":false,"error":"sorteig_actiu"}`, 409, "sorteig_actiu"},
		{`{"ok":false,"error":"sense_organisme"}`, 409, "sense_organisme"},
		{`{"ok":false,"error":"massa_gran"}`, 413, "massa_gran"},
		{`{"ok":false,"error":"refused"}`, 502, "motor"},
		{`{"ok":false,"error":"no_xen"}`, 502, "motor"},
		// An answer that is not the blocks is never passed on as if it were.
		{`{"ok":true,"vista":{"versio":1}}`, 502, "motor"},
		{`{"ok":true}`, 502, "motor"},
		{`{"ok":false}`, 502, "motor"},
		{`{"blocs":{"trajectoria":"eA=="},"ok":true}`, 502, "motor"},
		{`no és json`, 502, "motor"},
		{``, 502, "motor"},
	} {
		r.m.set("x")
		r.m.mu.Lock()
		r.m.export = c.reply
		if c.reply == "" {
			r.m.export = " " // the fake sends its default for ""
		}
		r.m.mu.Unlock()
		w := r.do(get("/api/xen/exporta"))
		if w.Code != c.status || code(t, w) != c.code {
			t.Errorf("%q: %d %s", c.reply, w.Code, w.Body)
		}
		if strings.Contains(w.Body.String(), "blocs") {
			t.Errorf("%q: blocks in a refusal", c.reply)
		}
	}
}

// avorta runs a request whose answer is expected to be broken halfway, and
// says whether it was.
func (r *rig) avorta(q req) (w *httptest.ResponseRecorder, tallada bool) {
	defer func() {
		if p := recover(); p != nil {
			if p != http.ErrAbortHandler {
				panic(p)
			}
			tallada = true
		}
	}()
	return r.do(q), false
}

// TestExportaMida: an export far bigger than any other answer passes whole;
// one over the limit breaks the connection, and is never a cut file that
// looks complete.
func TestExportaMida(t *testing.T) {
	r := newRig(t)
	gran := `{"ok":true,"blocs":{"trajectoria":"` + strings.Repeat("QUJD", 3<<18) + `"}}` // 3 MiB
	r.m.mu.Lock()
	r.m.export = gran
	r.m.mu.Unlock()
	if w := r.do(get("/api/xen/exporta")); w.Code != 200 || w.Body.String() != gran {
		t.Fatalf("3 MiB: status %d, %d bytes of %d", w.Code, w.Body.Len(), len(gran))
	}
	// As the motor writes it, with the new line of its encoder.
	r.m.mu.Lock()
	r.m.export = blocsProva + "\n"
	r.m.mu.Unlock()
	if w := r.do(get("/api/xen/exporta")); w.Code != 200 || w.Body.String() != blocsProva+"\n" {
		t.Fatalf("with a new line: status %d %q", w.Code, w.Body)
	}
	massa := `{"ok":true,"blocs":{"trajectoria":"` + strings.Repeat("QUJD", maxExporta/4) + `"}}`
	for nom, resposta := range map[string]string{
		"over the limit":         massa,
		"cut before its end":     gran[:len(gran)-2],
		"cut in the middle":      gran[:1<<20],
		"only the first bytes":   string(okExporta),
		"ends as another answer": string(okExporta) + `"trajectoria":"eA=="},"error":"x"}`,
	} {
		r.m.mu.Lock()
		r.m.export = resposta
		r.m.mu.Unlock()
		r.lg.Reset()
		if _, tallada := r.avorta(get("/api/xen/exporta")); !tallada {
			t.Errorf("%s: the answer was given as whole", nom)
		}
		if !strings.Contains(r.lg.String(), "exporta: motor: export") || len(r.lg.String()) > 200 {
			t.Errorf("%s: log %.200q", nom, r.lg.String())
		}
	}
	// Over a real connection, the browser gets an error and not a short file.
	srv := httptest.NewServer(r.h)
	defer srv.Close()
	r.m.mu.Lock()
	r.m.export = gran[:1<<20]
	r.m.mu.Unlock()
	hr, _ := http.NewRequest("GET", srv.URL+"/api/xen/exporta", nil)
	hr.AddCookie(&http.Cookie{Name: galeta, Value: bona})
	resp, err := srv.Client().Do(hr)
	if err == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	if err == nil {
		t.Fatal("a cut export ended as a good answer for the client")
	}
	// The other orders keep their small limit.
	r.m.set(`{"ok":true,"vista":{"versio":1,"x":"` + strings.Repeat("a", maxMotor) + `"}}`)
	if w := r.do(get("/api/xen/avui")); w.Code != 502 {
		t.Fatalf("a view over 1 MiB: status %d", w.Code)
	}
}

// TestExportaATrossos (S15): the export is passed on as it comes and never
// held whole. Eighteen clients that ask for 40 MiB each and do not read
// leave the memory of xen-api where it was, another download goes through
// meanwhile, and the ones that do not read are cut when their time ends.
func TestExportaATrossos(t *testing.T) {
	r := newRig(t)
	r.a.exportaTemps = 3 * time.Second
	tros := strings.Repeat("QUJD", 1<<18) // 1 MiB
	var grans atomic.Int32
	r.m.mu.Lock()
	r.m.stream = func(c net.Conn) {
		if grans.Add(1) > 18 {
			io.WriteString(c, blocsProva)
			return
		}
		io.WriteString(c, `{"ok":true,"blocs":{"trajectoria":"`)
		for range 40 {
			if _, err := io.WriteString(c, tros); err != nil {
				return
			}
		}
		io.WriteString(c, `"}}`)
	}
	r.m.mu.Unlock()
	srv := httptest.NewServer(r.h)
	defer srv.Close()
	demana := func() *http.Response {
		hr, _ := http.NewRequest("GET", srv.URL+"/api/xen/exporta", nil)
		hr.AddCookie(&http.Cookie{Name: galeta, Value: bona})
		resp, err := srv.Client().Do(hr)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	var abans, despres runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&abans)
	var lents []*http.Response
	for range 18 {
		resp := demana()
		if resp.StatusCode != 200 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if _, err := io.ReadFull(resp.Body, make([]byte, 16)); err != nil {
			t.Fatal(err)
		}
		lents = append(lents, resp)
	}
	time.Sleep(300 * time.Millisecond) // let every buffer on the way fill
	runtime.GC()
	runtime.ReadMemStats(&despres)
	if d := int64(despres.HeapAlloc) - int64(abans.HeapAlloc); d > 32<<20 {
		t.Fatalf("18 exports of 40 MiB that nobody reads hold %d MiB", d>>20)
	}
	// Nobody else waits for them.
	resp := demana()
	cos, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || resp.StatusCode != 200 || string(cos) != blocsProva {
		t.Fatalf("a download with 18 slow ones open: %v, status %d, %.60q", err, resp.StatusCode, cos)
	}
	// The slow ones are cut at their time, without their reading a byte
	// more: nothing of theirs is left running in xen-api.
	time.Sleep(r.a.exportaTemps + time.Second)
	if n := r.a.obertes.Load(); n != 0 {
		t.Fatalf("%d exports still open after their time", n)
	}
	for i, resp := range lents {
		n, err := io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if err == nil {
			t.Fatalf("slow client %d: its export ended well after %d bytes", i, n)
		}
	}
}

// A motor that starts an export and then stops sending is cut at the time
// of the export, and its client is told with a broken connection.
func TestExportaMotorAturat(t *testing.T) {
	r := newRig(t)
	r.a.exportaTemps = time.Second
	solta := make(chan struct{})
	defer close(solta)
	r.m.mu.Lock()
	r.m.stream = func(c net.Conn) {
		io.WriteString(c, `{"ok":true,"blocs":{"trajectoria":"QUJD`)
		<-solta
	}
	r.m.mu.Unlock()
	fet := make(chan bool, 1)
	go func() { _, tallada := r.avorta(get("/api/xen/exporta")); fet <- tallada }()
	select {
	case tallada := <-fet:
		if !tallada {
			t.Fatal("an export that never ended was given as whole")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("still waiting for a motor that stopped, long after the time of an export")
	}
	if !strings.Contains(r.lg.String(), "exporta: motor: export cut") {
		t.Fatalf("log %q", r.lg.String())
	}
}
