package wikidata

// Tests against a local TLS server that answers as www.wikidata.org: no
// request leaves this machine. Every entity is synthetic.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qtorb/9xadn/explore"
)

// fake is a TLS server reached through the real transport, whatever host the
// URL names, so that the guard, the redirect rule, TLS and the headers the
// transport adds are the real ones.
type fake struct {
	srv  *httptest.Server
	mu   sync.Mutex
	reqs []*http.Request
	h    func(w http.ResponseWriter, r *http.Request)
}

func newFake(t *testing.T, h func(w http.ResponseWriter, r *http.Request)) (*fake, http.RoundTripper) {
	f := &fake{h: h}
	f.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.reqs = append(f.reqs, r.Clone(context.Background()))
		f.mu.Unlock()
		f.h(w, r)
	}))
	t.Cleanup(f.srv.Close)
	tr := f.srv.Client().Transport.(*http.Transport).Clone()
	addr := f.srv.Listener.Addr().String()
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	tr.TLSClientConfig.ServerName = "example.com" // the name in httptest's certificate
	return f, tr
}

func (f *fake) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.reqs)
}

const entities = `{"entities":{
 "Q1":{"id":"Q1","lastrevid":101,"labels":{"ca":{"value":"Entitat sintètica u"},"en":{"value":"Synthetic one"}},
  "descriptions":{"ca":{"value":"prova"}},
  "claims":{"P31":[{"rank":"normal","mainsnak":{"snaktype":"value","datavalue":{"type":"wikibase-entityid","value":{"id":"Q900"}}}}],
   "P361":[{"rank":"normal","mainsnak":{"snaktype":"value","datavalue":{"type":"wikibase-entityid","value":{"id":"Q3"}}}},
           {"rank":"deprecated","mainsnak":{"snaktype":"value","datavalue":{"type":"wikibase-entityid","value":{"id":"Q4"}}}}],
   "P17":[{"rank":"normal","mainsnak":{"snaktype":"value","datavalue":{"type":"wikibase-entityid","value":{"id":"Q5"}}}}],
   "P828":[{"rank":"preferred","mainsnak":{"snaktype":"somevalue"}}]},
  "sitelinks":{"cawiki":{"title":"U"},"frwiki":{"title":"Un"},"dewiki":{"title":"Eins"},"commonswiki":{"title":"One"}}},
 "Q2":{"id":"Q2","missing":true},
 "Q7":{"id":"Q7","lastrevid":7,"labels":{"es":{"value":"Siete"}},"claims":{},"sitelinks":{}}}}`

const search = `{"query":{"searchinfo":{"totalhits":4321},"search":[{"title":"Q30"},{"title":"Q7"},{"title":"Q10"},{"title":"Property:P1"}]}}`

func api(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Query().Get("action") {
	case "wbgetentities":
		fmt.Fprint(w, entities)
	case "query":
		fmt.Fprint(w, search)
	default:
		http.Error(w, "no", http.StatusBadRequest)
	}
}

func client(rt http.RoundTripper) *Client {
	return New(Options{Transport: rt, Gap: time.Millisecond, Day: 3})
}

// G3, CTO33: one entity read and one search, at most CallMax per call; the
// reads come back without In, the expansion last with them; only what the
// engine reads is kept.
func TestObserve(t *testing.T) {
	f, rt := newFake(t, api)
	c := client(rt)
	obs, req, err := c.Observe(context.Background(), []string{"Q1", "Q2"}, "Q7")
	if err != nil || req != 2 || len(obs) != 3 || f.count() != 2 {
		t.Fatalf("%v, %d requests, %d obs, %d sent", err, req, len(obs), f.count())
	}
	for _, o := range obs {
		if err := explore.ValidateObservation(o, explore.RulesV1().Langs); err != nil {
			t.Fatalf("%s: %v", o.QID, err)
		}
	}
	one := obs[0]
	if one.Expanded || one.In != nil || one.Rev != "101" || one.Day != 3 || one.Wikis != 4 || len(one.Sitelinks) != 1 || one.Sitelinks["cawiki"] != "U" {
		t.Fatalf("read: %+v", one)
	}
	if fmt.Sprint(one.Classes) != "[Q900]" || fmt.Sprint(one.Edges) != "[{P31 Q900} {P361 Q3}]" {
		t.Fatalf("classes %v edges %v: deprecated, unknown value and non-whitelisted statements must go", one.Classes, one.Edges)
	}
	if two := obs[1]; two.QID != "Q2" || two.Label != nil || two.Expanded {
		t.Fatalf("missing entity: %+v", two)
	}
	seven := obs[2]
	if !seven.Expanded || fmt.Sprint(seven.In) != "[Q10 Q30]" || seven.InDegree != 4321 {
		t.Fatalf("expansion: %+v", seven)
	}
	get, sr := f.reqs[0].URL.Query(), f.reqs[1].URL.Query()
	if get.Get("ids") != "Q1|Q2|Q7" || get.Get("languages") != "ca|es|en" || get.Get("props") != "labels|descriptions|claims|sitelinks" || get.Get("maxlag") != "5" || get.Get("formatversion") != "2" {
		t.Fatalf("wbgetentities %v", get)
	}
	var parts []string
	for _, p := range explore.RulesV1().Properties {
		parts = append(parts, p.PID+"=Q7")
	}
	if sr.Get("srsearch") != "haswbstatement:"+strings.Join(parts, "|") || sr.Get("srlimit") != "20" || sr.Get("srinfo") != "totalhits" || sr.Get("maxlag") != "5" {
		t.Fatalf("search %v", sr)
	}
}

// G5: the User-Agent of CTO2 and gzip on every request.
func TestHeaders(t *testing.T) {
	f, rt := newFake(t, api)
	if _, _, err := client(rt).Observe(context.Background(), []string{"Q1"}, ""); err != nil {
		t.Fatal(err)
	}
	r := f.reqs[0]
	if r.Header.Get("User-Agent") != "9xADN-Xen/"+Version+" (https://qtorb.com)" || !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || r.Host != "www.wikidata.org" {
		t.Fatalf("headers %v host %s", r.Header, r.Host)
	}
}

// G5: only www.wikidata.org and *.wikipedia.org, over https on the default port.
func TestAllowed(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://www.wikidata.org/w/api.php":  true,
		"https://ca.wikipedia.org/wiki/X":     true,
		"https://WWW.WIKIDATA.ORG/w/api.php":  true,
		"http://www.wikidata.org/w/api.php":   false,
		"https://wikidata.org/w/api.php":      false,
		"https://query.wikidata.org/sparql":   false,
		"https://www.wikidata.org.evil.test/": false,
		"https://evil.test/www.wikidata.org":  false,
		"https://a.b.wikipedia.org/":          false,
		"https://wikipedia.org/":              false,
		"https://www.wikidata.org:8443/":      false,
		"https://user@www.wikidata.org/":      false,
		"https://127.0.0.1/w/api.php":         false,
		"https://evilwikipedia.org/":          false,
		"https://ca.wikipedia.org.evil.test/": false,
	} {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		if Allowed(u) != want {
			t.Errorf("%s: allowed %v", raw, !want)
		}
	}
}

// G5: a request to another host never connects, and a redirect out of the
// allowlist is not followed.
func TestNoOtherHost(t *testing.T) {
	f, rt := newFake(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://evil.test/steal", http.StatusFound)
	})
	c := client(rt)
	req, _ := http.NewRequest(http.MethodGet, "https://evil.test/", nil)
	if _, err := c.http.Do(req); !errors.Is(err, ErrHost) || f.count() != 0 {
		t.Fatalf("direct request elsewhere: %v, %d sent", err, f.count())
	}
	_, req2, err := c.Observe(context.Background(), []string{"Q1"}, "")
	var oe *explore.ObserveError
	if !errors.As(err, &oe) || !errors.Is(err, ErrHost) || req2 != 1 || f.count() != 1 {
		t.Fatalf("redirect out of the allowlist: %v, %d declared, %d sent", err, req2, f.count())
	}
	// A redirect inside the allowlist is followed (and lands on the same fake).
	g, rt2 := newFake(t, nil)
	g.h = func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/w/api.php" {
			http.Redirect(w, r, "https://www.wikidata.org/w/api2.php?"+r.URL.RawQuery, http.StatusFound)
			return
		}
		api(w, r)
	}
	if _, _, err := client(rt2).Observe(context.Background(), []string{"Q1"}, ""); err != nil || g.count() != 2 {
		t.Fatalf("redirect inside the allowlist: %v, %d sent", err, g.count())
	}
}

// A 429, a lag or any API error is a failure, never a retry; a Retry-After
// keeps every later request from leaving until it ends.
func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	f, rt := newFake(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "120")
		http.Error(w, "slow down", http.StatusTooManyRequests)
	})
	c := New(Options{Transport: rt, Gap: time.Millisecond, Now: func() time.Time { return now }})
	if _, req, err := c.Observe(context.Background(), []string{"Q1"}, "Q7"); err == nil || req != 1 || f.count() != 1 {
		t.Fatalf("429: %v, %d declared, %d sent", err, req, f.count())
	}
	now = now.Add(119 * time.Second)
	if _, req, err := c.Observe(context.Background(), []string{"Q1"}, ""); !errors.Is(err, ErrRetryAfter) || req != 0 || f.count() != 1 {
		t.Fatalf("during Retry-After: %v, %d declared, %d sent", err, req, f.count())
	}
	now = now.Add(2 * time.Second)
	f.h = api
	if _, _, err := c.Observe(context.Background(), []string{"Q1"}, ""); err != nil || f.count() != 2 {
		t.Fatalf("after Retry-After: %v, %d sent", err, f.count())
	}
	g, rt2 := newFake(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "5")
		fmt.Fprint(w, `{"error":{"code":"maxlag","info":"Waiting for a database server"}}`)
	})
	if _, _, err := client(rt2).Observe(context.Background(), []string{"Q1"}, ""); err == nil || !strings.Contains(err.Error(), "maxlag") || g.count() != 1 {
		t.Fatalf("maxlag: %v, %d sent", err, g.count())
	}
}

// G3: the client refuses a request beyond CallMax, whatever asks for it.
func TestCallMax(t *testing.T) {
	b := &budget{max: explore.RulesV1().CallMax}
	for range explore.RulesV1().CallMax {
		if err := b.take(); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.take(); !errors.Is(err, ErrCallMax) || b.used != explore.RulesV1().CallMax {
		t.Fatalf("request %d: %v", b.used+1, err)
	}
	_, rt := newFake(t, api)
	many := make([]string, explore.RulesV1().BatchMax+1)
	for i := range many {
		many[i] = fmt.Sprintf("Q%d", i+1)
	}
	if _, req, err := client(rt).Observe(context.Background(), many, ""); err == nil || req != 0 {
		t.Fatalf("batch above BatchMax: %v, %d requests", err, req)
	}
}

// Requests are serial and at least Gap apart.
func TestGap(t *testing.T) {
	_, rt := newFake(t, api)
	c := New(Options{Transport: rt, Gap: 60 * time.Millisecond})
	start := time.Now()
	if _, _, err := c.Observe(context.Background(), nil, "Q7"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Observe(context.Background(), []string{"Q1"}, ""); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d < 120*time.Millisecond || c.Requests != 3 {
		t.Fatalf("3 requests in %v (%d counted)", d, c.Requests)
	}
}
