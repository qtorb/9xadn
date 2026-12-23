package github

// Tests with a fake transport: no request leaves the machine. The repository
// and the data are SYNTHETIC.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/font"
)

const token = "github_pat_SYNTHETIC0000000000000000000000000000"

type fake struct {
	sent []*http.Request
	h    func(r *http.Request) *http.Response
}

func (f *fake) RoundTrip(r *http.Request) (*http.Response, error) {
	f.sent = append(f.sent, r)
	if f.h == nil {
		return answer(200, `[]`, nil), nil
	}
	return f.h(r), nil
}

func answer(status int, body string, h http.Header) *http.Response {
	if h == nil {
		h = http.Header{}
	}
	return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body))}
}

func client(t *testing.T, f *fake) *Client {
	t.Helper()
	c, err := New(Options{Token: token, Repos: []string{"qtorb/sintetic"}, Transport: f})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func req(path string, q ...string) font.Request {
	m := map[string]string{}
	for i := 0; i+1 < len(q); i += 2 {
		m[q[i]] = q[i+1]
	}
	return font.Request{Path: path, Query: m}
}

// E13: any method but GET fails before connecting, whoever builds the request.
func TestOnlyGET(t *testing.T) {
	f := &fake{}
	g := guard{f}
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "TRACE", "CONNECT", "get", "PROPFIND"} {
		r, _ := http.NewRequest(m, "https://api.github.com/repos/qtorb/sintetic/issues", nil)
		if _, err := g.RoundTrip(r); !errors.Is(err, ErrMethod) {
			t.Fatalf("%s: %v", m, err)
		}
		c := client(t, f)
		if _, err := c.http.Do(r); !errors.Is(err, ErrMethod) {
			t.Fatalf("%s through the client: %v", m, err)
		}
	}
	if len(f.sent) != 0 {
		t.Fatalf("%d requests reached the transport", len(f.sent))
	}
	// The client has no method that could write: only Get, Check and String.
	var exported []string
	ty := reflect.TypeOf(&Client{})
	for i := 0; i < ty.NumMethod(); i++ {
		exported = append(exported, ty.Method(i).Name)
	}
	if fmt.Sprint(exported) != "[Check Get GoString String]" {
		t.Fatalf("methods of Client: %v", exported)
	}
}

func TestOnlyHost(t *testing.T) {
	f := &fake{}
	for _, u := range []string{
		"http://api.github.com/repos/qtorb/sintetic", "https://github.com/qtorb/sintetic",
		"https://api.github.com.evil.example/repos", "https://api.github.com:8443/repos",
		"https://user:pw@api.github.com/repos", "https://uploads.github.com/repos",
	} {
		r, _ := http.NewRequest("GET", u, nil)
		if _, err := (guard{f}).RoundTrip(r); !errors.Is(err, ErrHost) {
			t.Fatalf("%s: %v", u, err)
		}
	}
	if len(f.sent) != 0 {
		t.Fatal("a request reached the transport")
	}
}

func TestNoRedirect(t *testing.T) {
	for _, to := range []string{"https://api.github.com/repositories/1/issues", "https://evil.example/x"} {
		f := &fake{h: func(*http.Request) *http.Response {
			return answer(301, "", http.Header{"Location": {to}})
		}}
		if _, err := client(t, f).Get(context.Background(), req("/repos/qtorb/sintetic/issues")); !errors.Is(err, ErrRedirect) {
			t.Fatalf("redirect to %s: %v", to, err)
		}
		if len(f.sent) != 1 {
			t.Fatalf("redirect to %s followed", to)
		}
	}
}

func TestRoutes(t *testing.T) {
	c := client(t, &fake{})
	for _, ok := range []font.Request{
		req("/repos/qtorb/sintetic"), req("/repos/QTORB/Sintetic/issues", "state", "open", "per_page", "100"),
		req("/repos/qtorb/sintetic/commits/0123abc/check-runs"), req("/repos/qtorb/sintetic/actions/runs/123/jobs"),
		req("/repos/qtorb/sintetic/dependabot/alerts", "state", "open"), req("/repos/qtorb/sintetic/pulls/7/files"),
		req("/repos/qtorb/sintetic/commits", "since", "2026-12-20T00:00:00Z"),
	} {
		if err := c.Check(ok); err != nil {
			t.Fatalf("%s refused: %v", ok.Key(), err)
		}
	}
	for _, bad := range []font.Request{
		req("/repos/qtorb/altre/issues"), req("/user"), req("/repos/qtorb/sintetic/contents/README.md"),
		req("/repos/qtorb/sintetic/../altre/issues"), req("/repos/qtorb/sintetic/issues/x"), req("/repos/qtorb/sintetic/issues/1/../2"),
		req("/repos/qtorb/sintetic/actions/secrets"), req("/repos/qtorb/sintetic/hooks"), req("repos/qtorb/sintetic"),
		req("/repos/qtorb/sintetic/issues", "access_token", "x"), req("/repos/qtorb/sintetic/issues", "state", "open&x=1"),
		req("/repos/qtorb/sintetic/issues", "state", "o pen"), req("/repos/qtorb/sintetic/commits/ZZZ"),
		req("/repos/qtorb/sintetic/issues?x=1"), req("/repos/qtorb/sintetic//issues"),
	} {
		if err := c.Check(bad); !errors.Is(err, ErrRoute) {
			t.Fatalf("%q accepted: %v", bad.Key(), err)
		}
		if _, err := c.Get(context.Background(), bad); !errors.Is(err, ErrRoute) {
			t.Fatalf("%q fetched: %v", bad.Key(), err)
		}
	}
}

// The token goes only in the Authorization header, and never in errors, the
// text of the client or a recording.
func TestTokenNeverShown(t *testing.T) {
	calls := 0
	f := &fake{h: func(r *http.Request) *http.Response {
		calls++
		if r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("User-Agent") != UserAgent || r.URL.Query().Has("access_token") {
			t.Fatalf("headers: %v", r.Header)
		}
		switch calls {
		case 1:
			return answer(500, token, nil)
		case 2:
			return answer(200, strings.Repeat("x", MaxBody+1), nil)
		}
		return answer(200, `[{"title":"sintètic"}]`, nil)
	}}
	c := client(t, f)
	var texts []string
	for i := 0; i < 3; i++ {
		_, err := c.Get(context.Background(), req("/repos/qtorb/sintetic/issues"))
		texts = append(texts, fmt.Sprint(err))
	}
	rec := font.NewRecorder(c)
	rec.Get(context.Background(), req("/repos/qtorb/sintetic/pulls"))
	raw, _ := json.Marshal(rec.Recording(Host, "sintètic", true))
	texts = append(texts, fmt.Sprintf("%v %+v %#v %s", c, c, c, raw))
	for _, s := range texts {
		if strings.Contains(s, token) || strings.Contains(s, "github_pat") {
			t.Fatalf("the token shows: %.200s", s)
		}
	}
	for _, bad := range []string{token + "\n", "a b", "tok\x00", strings.Repeat("a", 256)} {
		if _, err := New(Options{Token: bad}); !errors.Is(err, ErrToken) {
			t.Fatalf("token %q accepted", bad)
		}
	}
}

func TestTokenFromCredentials(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "github"), []byte(token+"\n"), 0o600)
	t.Setenv("CREDENTIALS_DIRECTORY", dir)
	if got, err := TokenFromCredentials("github"); err != nil || got != token {
		t.Fatalf("token: %v", err)
	}
	for _, n := range []string{"", "../github", "absent"} {
		if _, err := TokenFromCredentials(n); !errors.Is(err, ErrToken) {
			t.Fatalf("%q: %v", n, err)
		}
	}
	t.Setenv("CREDENTIALS_DIRECTORY", "")
	if _, err := TokenFromCredentials("github"); !errors.Is(err, ErrToken) {
		t.Fatal("no credentials directory accepted")
	}
}

func TestETag(t *testing.T) {
	f := &fake{h: func(r *http.Request) *http.Response {
		if r.Header.Get("If-None-Match") == `W/"e1"` {
			return answer(304, "", nil)
		}
		return answer(200, `[{"n":1}]`, http.Header{"Etag": {`W/"e1"`}})
	}}
	c := client(t, f)
	a, err := c.Get(context.Background(), req("/repos/qtorb/sintetic/issues"))
	if err != nil || a.NotModified {
		t.Fatal(err)
	}
	b, err := c.Get(context.Background(), req("/repos/qtorb/sintetic/issues"))
	if err != nil || !b.NotModified || !bytes.Equal(a.Body, b.Body) || len(f.sent) != 2 {
		t.Fatalf("304: %+v %v", b, err)
	}
}

// Pages are asked as page=N; a Link to another host is never followed.
func TestPages(t *testing.T) {
	f := &fake{h: func(r *http.Request) *http.Response {
		switch r.URL.Query().Get("page") {
		case "1":
			return answer(200, `[1,2]`, http.Header{"Link": {`<https://evil.example/next>; rel="next", <https://evil.example/last>; rel="last"`}})
		case "2":
			return answer(200, `[3]`, nil)
		}
		t.Fatalf("asked %s", r.URL)
		return nil
	}}
	items, err := font.All(context.Background(), client(t, f), req("/repos/qtorb/sintetic/issues", "per_page", "2"), 5)
	if err != nil || len(items) != 3 {
		t.Fatalf("%d items, %v", len(items), err)
	}
	for _, r := range f.sent {
		if r.URL.Host != Host {
			t.Fatalf("followed %s", r.URL)
		}
	}
	if _, err := font.All(context.Background(), client(t, f), req("/repos/qtorb/sintetic/issues"), 1); !errors.Is(err, font.ErrTooManyPages) {
		t.Fatalf("page limit: %v", err)
	}
}

func TestRateLimit(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	f := &fake{h: func(*http.Request) *http.Response {
		return answer(403, `{}`, http.Header{"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {fmt.Sprint(now.Unix() + 60)}})
	}}
	c, _ := New(Options{Repos: []string{"qtorb/sintetic"}, Transport: f, Now: func() time.Time { return now }})
	for i := 0; i < 2; i++ {
		if _, err := c.Get(context.Background(), req("/repos/qtorb/sintetic")); !errors.Is(err, ErrRateLimit) {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if len(f.sent) != 1 {
		t.Fatalf("%d requests while waiting", len(f.sent))
	}
	now = now.Add(61 * time.Second)
	c.Get(context.Background(), req("/repos/qtorb/sintetic"))
	if len(f.sent) != 2 {
		t.Fatal("no request after the wait")
	}
}

// A secondary limit is a 403 with Retry-After and quota left: it is a wait,
// not «forbidden» (review of PR 213). A 403 with neither stays a 403.
func TestSecondaryLimit(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	h := http.Header{"Retry-After": {"30"}, "X-Ratelimit-Remaining": {"4990"}}
	f := &fake{h: func(*http.Request) *http.Response { return answer(403, `{}`, h) }}
	c, _ := New(Options{Repos: []string{"qtorb/sintetic"}, Transport: f, Now: func() time.Time { return now }})
	for i := 0; i < 2; i++ {
		if _, err := c.Get(context.Background(), req("/repos/qtorb/sintetic")); !errors.Is(err, ErrRateLimit) {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if len(f.sent) != 1 {
		t.Fatalf("%d requests while waiting", len(f.sent))
	}
	now = now.Add(31 * time.Second)
	h = http.Header{"X-Ratelimit-Remaining": {"4990"}}
	var s *StatusError
	if _, err := c.Get(context.Background(), req("/repos/qtorb/sintetic")); !errors.As(err, &s) || s.Status != 403 {
		t.Fatalf("a plain 403: %v", err)
	}
	if len(f.sent) != 2 {
		t.Fatal("no request after the wait")
	}
}

// A recording served again gives the same answers without the network.
func TestRecordAndServe(t *testing.T) {
	f := &fake{h: func(r *http.Request) *http.Response {
		if strings.HasSuffix(r.URL.Path, "/pulls") {
			return answer(404, "", nil)
		}
		return answer(200, `[{"number":1,"title":"sintètic"}]`, nil)
	}}
	rec := font.NewRecorder(client(t, f))
	ctx := context.Background()
	a, _ := rec.Get(ctx, req("/repos/qtorb/sintetic/issues", "state", "open"))
	_, errA := rec.Get(ctx, req("/repos/qtorb/sintetic/pulls"))
	raw, _ := json.Marshal(rec.Recording(Host, "SINTÈTIC", true))
	served, meta, err := font.Load(raw)
	if err != nil || !meta.Synthetic || len(meta.Entries) != 2 {
		t.Fatal(err)
	}
	b, _ := served.Get(ctx, req("/repos/qtorb/sintetic/issues", "state", "open"))
	_, errB := served.Get(ctx, req("/repos/qtorb/sintetic/pulls"))
	if !bytes.Equal(a.Body, b.Body) || fmt.Sprint(errA) != fmt.Sprint(errB) {
		t.Fatal("the recording does not serve what the source gave")
	}
	if _, err := served.Get(ctx, req("/repos/qtorb/sintetic/commits")); !errors.Is(err, font.ErrNotRecorded) {
		t.Fatalf("unknown request: %v", err)
	}
	if len(f.sent) != 2 {
		t.Fatalf("%d requests", len(f.sent))
	}
}

// B4 of doc 33: a client of a place of the beta cannot ask for the
// Dependabot alerts, whatever the cycle asks; every other route stays.
func TestSenseAlertes(t *testing.T) {
	f := &fake{}
	c, err := New(Options{Token: token, Repos: []string{"qtorb/sintetic"}, Transport: f, SenseAlertes: true})
	if err != nil {
		t.Fatal(err)
	}
	alertes := req("/repos/qtorb/sintetic/dependabot/alerts", "state", "open")
	if err := c.Check(alertes); !errors.Is(err, ErrRoute) {
		t.Fatalf("the route of the alerts: %v", err)
	}
	if _, err := c.Get(context.Background(), alertes); !errors.Is(err, ErrRoute) || c.Requests != 0 {
		t.Fatalf("the route of the alerts was asked: %v, %d requests", err, c.Requests)
	}
	for _, p := range List {
		if p == rutaAlertes {
			continue
		}
		p = strings.NewReplacer("{o}", "qtorb", "{r}", "sintetic", "{n}", "7", "{sha}", "abcdef1").Replace(p)
		if err := c.Check(req(p)); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	// A client without the option still has it: the Xen #1 does not change.
	if err := client(t, f).Check(alertes); err != nil {
		t.Fatalf("without the option: %v", err)
	}
}
