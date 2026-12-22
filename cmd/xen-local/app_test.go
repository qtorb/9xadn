//go:build !js

package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testXen = "00000000-0000-4000-8000-000000000001"

type fake struct {
	calls []string
	out   string
	code  string
	err   error
}

func (f *fake) run(_ context.Context, args []string) ([]byte, string, error) {
	f.calls = append(f.calls, strings.Join(args, " "))
	return []byte(f.out), f.code, f.err
}

func newTest(f *fake, day string) http.Handler {
	now, _ := time.Parse(time.RFC3339, day+"T12:00:00Z")
	since, _ := time.Parse("2006-01-02", "2026-12-29")
	a := &app{host: "127.0.0.1:8129", xen: testXen, data: "/var/lib/xen", draw: "/d/s.json", blindSince: since,
		now: func() time.Time { return now }, exec: f.run, log: io.Discard}
	return a.Handler()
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

func TestOrdres(t *testing.T) {
	base := " --data /var/lib/xen --xen " + testXen
	for _, c := range []struct{ day, method, path, body, want string }{
		{"2026-12-28", "GET", "/api/xen/avui", "", "vista" + base},
		{"2026-12-29", "GET", "/api/xen/avui", "", "vista" + base + " --sorteig /d/s.json"},
		{"2026-12-22", "POST", "/api/xen/resposta", `{"proposta":7,"resposta":"si"}`, "resposta" + base + " --proposta 7 --resposta si"},
		{"2026-12-22", "POST", "/api/xen/fet", `{"proposta":7}`, "fet" + base + " --proposta 7"},
		{"2026-12-21", "POST", "/api/xen/represa", `{}`, "resume" + base + " --day 20808"},
	} {
		f := &fake{out: "{}"}
		if w := do(newTest(f, c.day), c.method, c.path, c.body, nil); w.Code != 200 || len(f.calls) != 1 || f.calls[0] != c.want {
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
		"host":        {"GET", "/api/xen/avui", "", func(r *http.Request) { r.Host = "evil.test:8129" }, 403},
		"localhost":   {"GET", "/", "", func(r *http.Request) { r.Host = "localhost:8129" }, 403},
		"origin":      {"POST", "/api/xen/resposta", ok, func(r *http.Request) { r.Header.Set("Origin", "https://evil.test") }, 403},
		"no origin":   {"POST", "/api/xen/resposta", ok, func(r *http.Request) { r.Header.Del("Origin") }, 403},
		"cross-site":  {"GET", "/api/xen/avui", "", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, 403},
		"type":        {"POST", "/api/xen/resposta", ok, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415},
		"answer":      {"POST", "/api/xen/resposta", `{"proposta":7,"resposta":"si; id"}`, nil, 400},
		"proposal":    {"POST", "/api/xen/fet", `{"proposta":0}`, nil, 400},
		"field":       {"POST", "/api/xen/fet", `{"proposta":1,"data":"/etc"}`, nil, 400},
		"no such":     {"POST", "/api/xen/pausa", `{}`, nil, 404},
		"no accounts": {"POST", "/api/entrada", `{}`, nil, 404},
	} {
		f := &fake{out: "{}"}
		if w := do(newTest(f, "2026-12-22"), c.method, c.path, c.body, c.set); w.Code != c.want || len(f.calls) != 0 {
			t.Errorf("%s: %d, %d calls", name, w.Code, len(f.calls))
		}
	}
}

func TestErrors(t *testing.T) {
	for _, c := range []struct {
		f    fake
		want int
	}{
		{fake{code: "busy"}, 503}, {fake{code: "no_proposal"}, 409}, {fake{code: "bad_draw"}, 502},
		{fake{err: errors.New("ssh")}, 502}, {fake{out: "not json"}, 502},
	} {
		if w := do(newTest(&c.f, "2026-12-22"), "GET", "/api/xen/avui", "", nil); w.Code != c.want {
			t.Errorf("%+v: %d", c.f, w.Code)
		}
	}
	if got := shortCode("banner\nxen-run: busy (lock held)\n"); got != "busy" {
		t.Errorf("shortCode = %q", got)
	}
	if got := shortCode("sudo: a password is required\n"); got != "" {
		t.Errorf("shortCode = %q", got)
	}
}

func TestApp(t *testing.T) {
	h := newTest(&fake{}, "2026-12-22")
	if w := do(h, "GET", "/", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), `<button hidden id="b-surt"`) {
		t.Errorf("index: %d", w.Code)
	}
	for _, p := range []string{"/xen.js", "/xen.css", "/api/estat"} {
		if w := do(h, "GET", p, "", nil); w.Code != 200 {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
}

func TestUs(t *testing.T) {
	good := []string{"--xen", testXen}
	for _, bad := range [][]string{
		nil, {"--xen", "x"}, append(good, "--ssh", "-oProxyCommand=id"), append(good, "--ssh", "a b"),
		append(good, "--data", "/var/lib/xen;id"), append(good, "--escolta", "0.0.0.0:8129"), append(good, "--escolta", "localhost:8129"),
		append(good, "--sorteig", "/d/s.json"), append(good, "--cec-des-de", "2026-12-29"),
		append(good, "--sorteig", "/d/s.json", "--cec-des-de", "demà"),
	} {
		if c := run(bad, io.Discard, io.Discard); c != 2 {
			t.Errorf("%q: code %d", bad, c)
		}
	}
	if got := strings.Join(sshArgs("xen", []string{"vista"}), " "); got != "-T -o BatchMode=yes -o ConnectTimeout=10 xen sudo -n -u xen /usr/local/bin/xen-run vista" {
		t.Error(got)
	}
}
