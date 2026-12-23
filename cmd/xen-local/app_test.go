//go:build !js

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fake struct {
	calls []string
	rep   reply
	err   error
}

func (f *fake) send(_ context.Context, o order) (reply, error) {
	raw, _ := json.Marshal(o)
	f.calls = append(f.calls, string(raw))
	return f.rep, f.err
}

func newTest(f *fake) http.Handler {
	return (&app{host: "127.0.0.1:8129", send: f.send, log: io.Discard}).Handler()
}

func do(h http.Handler, method, path, body string, set func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:8129"
	if method == "POST" {
		r.Header.Set("Origin", "http://127.0.0.1:8129")
		r.Header.Set("Content-Type", "application/json")
	}
	if set != nil {
		set(r)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// The lines are those cmd/xen-ordres tests on its side (TestOrdres there).
func TestOrdres(t *testing.T) {
	for _, c := range []struct{ method, path, body, want string }{
		{"GET", "/api/xen/avui", "", `{"ordre":"vista"}`},
		{"POST", "/api/xen/resposta", `{"proposta":7,"resposta":"si"}`, `{"ordre":"resposta","proposta":7,"resposta":"si"}`},
		{"POST", "/api/xen/fet", `{"proposta":7}`, `{"ordre":"fet","proposta":7}`},
		{"POST", "/api/xen/represa", `{}`, `{"ordre":"represa"}`},
		{"GET", "/api/colonia", "", `{"ordre":"colonia"}`},
		{"POST", "/api/colonia/ordre", `{"tipus":"desfes","objectiu":"f23"}`, `{"ordre":"colonia-ordre","tipus":"desfes","objectiu":"f23"}`},
		{"POST", "/api/colonia/ordre", `{"tipus":"porta","objectiu":"github:a/b","porta":"tancada"}`, `{"ordre":"colonia-ordre","tipus":"porta","objectiu":"github:a/b","porta":"tancada"}`},
	} {
		f := &fake{rep: reply{OK: true, View: []byte(`{"a":1}`)}}
		if w := do(newTest(f), c.method, c.path, c.body, nil); w.Code != 200 || len(f.calls) != 1 || f.calls[0] != c.want {
			t.Errorf("%s: %d %q", c.path, w.Code, f.calls)
		}
	}
}

func TestRefusa(t *testing.T) {
	ok := `{"proposta":7,"resposta":"si"}`
	for name, c := range map[string]struct {
		method, path, body string
		set                func(*http.Request)
		want               int
	}{
		"host":          {"GET", "/api/xen/avui", "", func(r *http.Request) { r.Host = "evil.test:8129" }, 403},
		"localhost":     {"GET", "/", "", func(r *http.Request) { r.Host = "localhost:8129" }, 403},
		"origin":        {"POST", "/api/xen/resposta", ok, func(r *http.Request) { r.Header.Set("Origin", "https://evil.test") }, 403},
		"no origin":     {"POST", "/api/xen/resposta", ok, func(r *http.Request) { r.Header.Del("Origin") }, 403},
		"cross-site":    {"GET", "/api/xen/avui", "", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, 403},
		"type":          {"POST", "/api/xen/resposta", ok, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415},
		"answer":        {"POST", "/api/xen/resposta", `{"proposta":7,"resposta":"si; id"}`, nil, 400},
		"proposal":      {"POST", "/api/xen/fet", `{"proposta":0}`, nil, 400},
		"field":         {"POST", "/api/xen/fet", `{"proposta":1,"data":"/etc"}`, nil, 400},
		"no blind":      {"GET", "/api/xen/avui?sorteig=", "", nil, 200},
		"colony origin": {"POST", "/api/colonia/ordre", `{"tipus":"pausa","objectiu":"x"}`, func(r *http.Request) { r.Header.Set("Origin", "https://evil.test") }, 403},
		"colony kind":   {"POST", "/api/colonia/ordre", `{"tipus":"crea","objectiu":"x"}`, nil, 400},
		"colony goal":   {"POST", "/api/colonia/ordre", `{"tipus":"pausa","objectiu":"-x"}`, nil, 400},
		"colony door":   {"POST", "/api/colonia/ordre", `{"tipus":"porta","objectiu":"x"}`, nil, 400},
		"no such":       {"POST", "/api/xen/pausa", `{}`, nil, 404},
		"no accounts":   {"POST", "/api/entrada", `{}`, nil, 404},
	} {
		f := &fake{rep: reply{OK: true, View: []byte(`{}`)}}
		w := do(newTest(f), c.method, c.path, c.body, c.set)
		if w.Code != c.want || (c.want != 200 && len(f.calls) != 0) || (c.want == 200 && (len(f.calls) != 1 || f.calls[0] != `{"ordre":"vista"}`)) {
			t.Errorf("%s: %d, calls %q", name, w.Code, f.calls)
		}
	}
}

func TestErrors(t *testing.T) {
	for _, c := range []struct {
		f    fake
		want int
	}{
		{fake{rep: reply{Error: "busy"}}, 503}, {fake{rep: reply{Error: "no_proposal"}}, 409}, {fake{rep: reply{Error: "bad_draw"}}, 502},
		{fake{err: errCut}, 502}, {fake{err: errSoon}, 503}, {fake{rep: reply{OK: true, View: []byte("not json")}}, 502}, {fake{rep: reply{OK: true}}, 502},
	} {
		if w := do(newTest(&c.f), "GET", "/api/xen/avui", "", nil); w.Code != c.want {
			t.Errorf("%+v: %d", c.f, w.Code)
		}
	}
}

func TestApp(t *testing.T) {
	h := newTest(&fake{})
	if w := do(h, "GET", "/", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), `<button hidden id="b-surt"`) {
		t.Errorf("index: %d", w.Code)
	}
	for _, p := range []string{"/xen.js", "/xen.css", "/colonia/", "/colonia/colonia.css", "/colonia/font.js", "/colonia/colonia.js", "/api/estat"} {
		if w := do(h, "GET", p, "", nil); w.Code != 200 {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
}

// No option names the Xen, its folder or the draw any more: none can open
// the view without the draw (CTO review of PR 125, point 1).
func TestUs(t *testing.T) {
	for _, bad := range [][]string{
		{"--ssh", "-oProxyCommand=id"}, {"--ssh", "a b"}, {"--ssh", ""}, {"--escolta", "0.0.0.0:8129"}, {"--escolta", "localhost:8129"},
		{"--sorteig", "/d/s.json"}, {"--cec-des-de", "2030-01-01"}, {"--sorteig", ""}, {"--xen", "00000000-0000-4000-8000-000000000001"},
		{"--data", "/var/lib/xen"}, {"vista"},
	} {
		if c := run(bad, io.Discard, io.Discard); c != 2 {
			t.Errorf("%q: code %d", bad, c)
		}
	}
	got := strings.Join(sshArgs("xen-app"), " ")
	if got != "-T -a -x -o BatchMode=yes -o ClearAllForwardings=yes -o ConnectTimeout=10 -o ServerAliveInterval=15 -o ServerAliveCountMax=2 -- xen-app" {
		t.Error(got)
	}
}
