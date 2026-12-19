// Package wikidata is the Graph port on the real Wikidata (encàrrec 09, B4).
//
// It is the only package of the project that talks to the network, and only
// to the hosts of Allowed: www.wikidata.org and *.wikipedia.org (doc 14 §4.5),
// over verified TLS, also after a redirect. Every call reads its entities with
// one wbgetentities and, when it expands one, finds its incoming links with one
// haswbstatement search that joins the whitelist with | (CTO33). Requests go
// one at a time, with maxlag=5, a descriptive User-Agent and a pause between
// them; an error, a 429, a lag or a timeout is a failure of the call, never a
// retry, and a Retry-After is honoured by refusing any request until it ends.
//
// Usage policy read on 19/12/2026 (Robot policy, API Usage Guidelines, API
// rate limits, User-Agent policy): an unauthenticated client with a compliant
// User-Agent may do 200 requests per minute, one at a time; no account or
// token is required at this volume.
package wikidata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qtorb/9xadn/explore"
)

// Version names this client in the User-Agent.
const Version = "0.1"

// UserAgent identifies the Xen with the contact of CTO2.
const UserAgent = "9xADN-Xen/" + Version + " (https://qtorb.com)"

// Endpoint is the Action API of Wikidata.
const Endpoint = "https://www.wikidata.org/w/api.php"

// MaxBody bounds one response: 50 entities with every claim fit well below it.
const MaxBody = 32 << 20

// Allowed reports whether the client may connect to u: https, default port,
// no user info, and host www.wikidata.org or *.wikipedia.org.
func Allowed(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	if h == "www.wikidata.org" {
		return true
	}
	sub, ok := strings.CutSuffix(h, ".wikipedia.org")
	return ok && sub != "" && !strings.Contains(sub, ".") && strings.Trim(sub, "abcdefghijklmnopqrstuvwxyz0123456789-") == ""
}

// ErrHost is returned for any request, or redirect, outside Allowed.
var ErrHost = errors.New("wikidata: host outside the allowlist")

// ErrCallMax is returned when a call would make more requests than CallMax.
var ErrCallMax = errors.New("wikidata: more requests than the call may declare")

// ErrRetryAfter is returned while the source asked to wait.
var ErrRetryAfter = errors.New("wikidata: the source asked to wait (Retry-After)")

// guard refuses, before any connection, a request outside the allowlist.
type guard struct{ next http.RoundTripper }

func (g guard) RoundTrip(r *http.Request) (*http.Response, error) {
	if !Allowed(r.URL) {
		return nil, ErrHost
	}
	return g.next.RoundTrip(r)
}

// Options configure a Client. Zero values take the defaults.
type Options struct {
	Transport http.RoundTripper // default: a clone of http.DefaultTransport (verified TLS)
	Timeout   time.Duration     // per request; default 30 s
	Gap       time.Duration     // least time between two requests; default 1 s
	Day       int               // day stamped on the observations (the clock of the caller)
	Now       func() time.Time  // default time.Now
}

// Client implements explore.Graph on the Action API. It is safe for one cycle
// at a time; the lock only keeps its own bookkeeping consistent.
type Client struct {
	http  *http.Client
	gap   time.Duration
	day   int
	now   func() time.Time
	rules explore.Rules
	langs []string

	mu        sync.Mutex
	last      time.Time // when the last request started
	notBefore time.Time // Retry-After
	Requests  int       // every request sent since the client was made
}

// New returns a client for the accepted languages of the rules.
func New(o Options) *Client {
	rt := o.Transport
	if rt == nil {
		rt = http.DefaultTransport.(*http.Transport).Clone()
	}
	if o.Timeout <= 0 {
		o.Timeout = 30 * time.Second
	}
	if o.Gap <= 0 {
		o.Gap = time.Second
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	r := explore.RulesV1()
	return &Client{
		http: &http.Client{
			Transport: guard{rt},
			Timeout:   o.Timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 || !Allowed(req.URL) {
					return ErrHost
				}
				return nil
			},
		},
		gap: o.Gap, day: o.Day, now: o.Now, rules: r, langs: r.Langs,
	}
}

// Observe implements explore.Graph (CTO33).
func (c *Client) Observe(ctx context.Context, read []string, expand string) ([]explore.Observation, int, error) {
	ids := slices.Clone(read)
	if expand != "" {
		ids = append(ids, expand)
	}
	if len(ids) == 0 {
		return nil, 0, nil
	}
	first := ids[0]
	fail := func(q string, err error) error { return &explore.ObserveError{QID: q, Err: err} }
	if len(ids) > c.rules.BatchMax {
		return nil, 0, fail(first, errors.New("wikidata: batch above BatchMax"))
	}
	for _, q := range ids {
		if !explore.ValidQID(q) {
			return nil, 0, fail(first, errors.New("wikidata: invalid QID"))
		}
	}
	b := &budget{max: c.rules.CallMax}
	get := func(params url.Values, into any) error {
		if err := b.take(); err != nil {
			return err
		}
		sent, err := c.get(ctx, params, into)
		if !sent {
			b.used-- // refused before leaving: it costs nothing
		}
		return err
	}
	var ent entitiesResponse
	err := get(url.Values{
		"action": {"wbgetentities"}, "ids": {strings.Join(uniq(ids), "|")},
		"props": {"labels|descriptions|claims|sitelinks"}, "languages": {strings.Join(c.langs, "|")},
	}, &ent)
	if err != nil {
		return nil, b.used, fail(first, err)
	}
	out := make([]explore.Observation, 0, len(ids))
	for i, q := range ids {
		e, ok := ent.Entities[q]
		if !ok {
			return nil, b.used, fail(q, errors.New("wikidata: entity missing from the answer"))
		}
		o := c.observation(q, e)
		if i == len(ids)-1 && expand != "" {
			if o.In, o.InDegree, err = c.incoming(q, get); err != nil {
				return nil, b.used, fail(q, err)
			}
			o.Expanded = true
		}
		out = append(out, o)
	}
	return out, b.used, nil
}

// budget counts the requests of one call and refuses any beyond CallMax (G3).
type budget struct{ used, max int }

func (b *budget) take() error {
	if b.used >= b.max {
		return ErrCallMax
	}
	b.used++
	return nil
}

// incoming finds the QIDs that point to q through a whitelisted property, with
// one search (02 §3.7): at most EntrantsMax, sorted, and the total as InDegree.
func (c *Client) incoming(q string, get func(url.Values, any) error) ([]string, int, error) {
	var parts []string
	for _, p := range c.rules.Properties {
		parts = append(parts, p.PID+"="+q)
	}
	var sr searchResponse
	if err := get(url.Values{
		"action": {"query"}, "list": {"search"}, "srsearch": {"haswbstatement:" + strings.Join(parts, "|")},
		"srnamespace": {"0"}, "srlimit": {strconv.Itoa(c.rules.EntrantsMax)}, "srinfo": {"totalhits"}, "srprop": {""},
	}, &sr); err != nil {
		return nil, 0, err
	}
	var in []string
	for _, h := range sr.Query.Search {
		if explore.ValidQID(h.Title) && h.Title != q {
			in = append(in, h.Title)
		}
	}
	in = sortQIDs(in)
	in = in[:min(len(in), c.rules.EntrantsMax)]
	if len(in) == 0 {
		in = nil
	}
	return in, max(sr.Query.SearchInfo.TotalHits, len(in)), nil
}

// get sends one request, after the gap and outside any Retry-After. sent says
// whether it left.
func (c *Client) get(ctx context.Context, params url.Values, into any) (sent bool, err error) {
	c.mu.Lock()
	now := c.now()
	if now.Before(c.notBefore) {
		c.mu.Unlock()
		return false, ErrRetryAfter
	}
	wait := c.last.Add(c.gap).Sub(now)
	c.mu.Unlock()
	if wait > 0 {
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return false, ctx.Err()
		case <-t.C:
		}
	}
	c.mu.Lock()
	c.last = c.now()
	c.Requests++
	c.mu.Unlock()

	params.Set("format", "json")
	params.Set("formatversion", "2")
	params.Set("maxlag", "5")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, Endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return true, err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()
	if ra := resp.Header.Get("Retry-After"); ra != "" || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
		c.wait(ra)
	}
	if resp.StatusCode != http.StatusOK {
		return true, fmt.Errorf("wikidata: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxBody+1))
	if err != nil {
		return true, err
	}
	if len(body) > MaxBody {
		return true, errors.New("wikidata: answer too large")
	}
	var apiErr struct {
		Error *struct{ Code string } `json:"error"`
	}
	if json.Unmarshal(body, &apiErr) == nil && apiErr.Error != nil {
		return true, fmt.Errorf("wikidata: API error %q", apiErr.Error.Code)
	}
	if err := json.Unmarshal(body, into); err != nil {
		return true, errors.New("wikidata: answer is not the expected JSON")
	}
	return true, nil
}

// wait honours a Retry-After in seconds or as an HTTP date; without a usable
// value it waits 5 s, as the rate limit page asks.
func (c *Client) wait(ra string) {
	d := 5 * time.Second
	if s, err := strconv.Atoi(strings.TrimSpace(ra)); err == nil && s >= 0 {
		d = time.Duration(s) * time.Second
	} else if t, err := http.ParseTime(ra); err == nil {
		d = t.Sub(c.now())
	}
	c.mu.Lock()
	if until := c.now().Add(max(d, 5*time.Second)); until.After(c.notBefore) {
		c.notBefore = until
	}
	c.mu.Unlock()
}

type entitiesResponse struct {
	Entities map[string]entity `json:"entities"`
}

type entity struct {
	ID           string                            `json:"id"`
	Missing      bool                              `json:"missing"`
	LastRevID    int64                             `json:"lastrevid"`
	Labels       map[string]text                   `json:"labels"`
	Descriptions map[string]text                   `json:"descriptions"`
	Claims       map[string][]statement            `json:"claims"`
	Sitelinks    map[string]struct{ Title string } `json:"sitelinks"`
}

type text struct {
	Value string `json:"value"`
}

type statement struct {
	Rank     string `json:"rank"`
	Mainsnak struct {
		SnakType  string `json:"snaktype"`
		DataValue struct {
			Type  string          `json:"type"`
			Value json.RawMessage `json:"value"`
		} `json:"datavalue"`
	} `json:"mainsnak"`
}

type searchResponse struct {
	Query struct {
		SearchInfo struct {
			TotalHits int `json:"totalhits"`
		} `json:"searchinfo"`
		Search []struct {
			Title string `json:"title"`
		} `json:"search"`
	} `json:"query"`
}

// observation keeps, of entity e, only what the engine reads (minimisation):
// labels, descriptions and article titles in the accepted languages, the
// number of wikis, the direct classes and the whitelisted outgoing statements.
// A missing entity, or one Wikidata redirects, is read as an entity with
// nothing to show: it never passes the gate (BUILDER decision).
func (c *Client) observation(q string, e entity) explore.Observation {
	o := explore.Observation{QID: q, Day: c.day}
	if e.Missing || e.ID != q {
		return o
	}
	if e.LastRevID > 0 {
		o.Rev = strconv.FormatInt(e.LastRevID, 10)
	}
	o.Label, o.Desc = texts(e.Labels, c.langs), texts(e.Descriptions, c.langs)
	o.Wikis = min(len(e.Sitelinks), 10_000)
	for _, l := range c.langs {
		if s, ok := e.Sitelinks[l+"wiki"]; ok && s.Title != "" && len(s.Title) <= 255 {
			if o.Sitelinks == nil {
				o.Sitelinks = map[string]string{}
			}
			o.Sitelinks[l+"wiki"] = s.Title
		}
	}
	targets := func(pid string) []string {
		var out []string
		for _, st := range e.Claims[pid] {
			if st.Rank == "deprecated" || st.Mainsnak.SnakType != "value" || st.Mainsnak.DataValue.Type != "wikibase-entityid" {
				continue
			}
			var v struct {
				ID string `json:"id"`
			}
			if json.Unmarshal(st.Mainsnak.DataValue.Value, &v) == nil && explore.ValidQID(v.ID) && v.ID != q {
				out = append(out, v.ID)
			}
		}
		return sortQIDs(out)
	}
	classes := sortQIDs(append(targets("P31"), targets("P279")...))
	o.Classes = classes[:min(len(classes), 64)]
	if len(o.Classes) == 0 {
		o.Classes = nil
	}
	for _, p := range c.rules.Properties {
		for _, t := range targets(p.PID) {
			if len(o.Edges) < 1000 {
				o.Edges = append(o.Edges, explore.Edge{P: p.PID, Q: t})
			}
		}
	}
	return o
}

func texts(m map[string]text, langs []string) map[string]string {
	var out map[string]string
	for _, l := range langs {
		if v := m[l].Value; v != "" && len(v) <= 400 {
			if out == nil {
				out = map[string]string{}
			}
			out[l] = v
		}
	}
	return out
}

func qnum(q string) int {
	n, _ := strconv.Atoi(q[1:])
	return n
}

func sortQIDs(list []string) []string {
	out := slices.Clone(list)
	slices.SortFunc(out, func(a, b string) int { return qnum(a) - qnum(b) })
	return slices.Compact(out)
}

func uniq(list []string) []string { return sortQIDs(list) }
