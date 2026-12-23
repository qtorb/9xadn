package main

import (
	"strings"
	"testing"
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

// TestExportaMida: an export far bigger than any other answer passes whole;
// one over the limit is an error, never a cut file.
func TestExportaMida(t *testing.T) {
	r := newRig(t)
	gran := `{"ok":true,"blocs":{"trajectoria":"` + strings.Repeat("QUJD", 3<<18) + `"}}` // 3 MiB
	r.m.mu.Lock()
	r.m.export = gran
	r.m.mu.Unlock()
	if w := r.do(get("/api/xen/exporta")); w.Code != 200 || w.Body.String() != gran {
		t.Fatalf("3 MiB: status %d, %d bytes of %d", w.Code, w.Body.Len(), len(gran))
	}
	massa := `{"ok":true,"blocs":{"trajectoria":"` + strings.Repeat("QUJD", maxExporta/4) + `"}}`
	r.m.mu.Lock()
	r.m.export = massa
	r.m.mu.Unlock()
	w := r.do(get("/api/xen/exporta"))
	if w.Code != 502 || code(t, w) != "motor" || w.Body.Len() > 100 {
		t.Fatalf("over the limit: status %d, %d bytes", w.Code, w.Body.Len())
	}
	// The other orders keep their small limit.
	r.m.set(`{"ok":true,"vista":{"versio":1,"x":"` + strings.Repeat("a", maxMotor) + `"}}`)
	if w := r.do(get("/api/xen/avui")); w.Code != 502 {
		t.Fatalf("a view over 1 MiB: status %d", w.Code)
	}
}

// TestExportaAlhora: no more than exportsAlhora are held in memory. One more
// is told to come back, before xen-id counts it.
func TestExportaAlhora(t *testing.T) {
	r := newRig(t)
	for range exportsAlhora {
		r.a.exports <- struct{}{}
	}
	w := r.do(get("/api/xen/exporta"))
	if w.Code != 503 || code(t, w) != "ocupat" || w.Header().Get("Retry-After") != "5" {
		t.Fatalf("with every slot taken: %d %s", w.Code, w.Body)
	}
	if len(r.id.exports) != 0 || r.m.count() != 0 {
		t.Fatal("a request with no slot was counted or reached the motor")
	}
	<-r.a.exports
	if w := r.do(get("/api/xen/exporta")); w.Code != 200 {
		t.Fatalf("with one slot free: %d", w.Code)
	}
	// The slot is given back, also after a refusal.
	r.id.expStatus = 429
	r.do(get("/api/xen/exporta"))
	if len(r.a.exports) != exportsAlhora-1 {
		t.Fatalf("%d slots taken after two requests ended", len(r.a.exports))
	}
}
