// Package github is a font.Font on the REST API of GitHub, read only (doc 25
// §4, E13; CTO51):
//
//   - Only GET, only to https://api.github.com. The transport refuses any other
//     method, host, scheme, port or user info before connecting, and no
//     redirect is followed.
//   - Only the routes of List, only for the repositories given in Options.Repos
//     (the token is also limited to them: this is a second fence), and only
//     the query names of Params, with short plain values.
//   - Pages are asked as page=N; the Link header is only read to know whether
//     there is a next page, never followed as a URL.
//   - Every answer is bounded by MaxBody. A known ETag is sent back
//     (If-None-Match); a 304 serves the cached body and does not spend quota.
//   - The token comes from a systemd credential (TokenFromCredentials) and is
//     never written to errors, logs or recordings.
package github

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qtorb/9xadn/font"
)

// Host is the only host the adapter connects to.
const Host = "api.github.com"

// UserAgent identifies the Xen with the contact of CTO2 (GitHub requires one).
const UserAgent = "9xADN-Xen/0.1 (https://qtorb.com)"

// APIVersion is the REST API version the adapter was written against.
const APIVersion = "2022-11-28"

// MaxBody bounds one answer.
const MaxBody = 8 << 20

// Errors of the adapter. None of them carries the token or a body.
var (
	ErrMethod    = errors.New("github: only GET is allowed")
	ErrHost      = errors.New("github: only https://api.github.com is allowed")
	ErrRedirect  = errors.New("github: redirects are not followed")
	ErrRoute     = errors.New("github: route, repository or query outside the allowlist")
	ErrTooLarge  = errors.New("github: answer too large")
	ErrRateLimit = errors.New("github: rate limit, wait before reading again")
	ErrToken     = errors.New("github: the token is missing or malformed")
)

// StatusError is an answer other than 200 or 304. It carries only the code.
type StatusError struct{ Status int }

func (e *StatusError) Error() string { return "github: HTTP " + strconv.Itoa(e.Status) }

var (
	name  = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)
	num   = regexp.MustCompile(`^[0-9]{1,12}$`)
	sha   = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
	value = regexp.MustCompile(`^[A-Za-z0-9_.:+-]{1,64}$`)
)

// List is the allowlist of routes, with {o}/{r} the repository, {n} a number
// and {sha} a commit hash. Everything else is refused.
var List = []string{
	"/repos/{o}/{r}",
	"/repos/{o}/{r}/commits",
	"/repos/{o}/{r}/commits/{sha}",
	"/repos/{o}/{r}/commits/{sha}/check-runs",
	"/repos/{o}/{r}/issues",
	"/repos/{o}/{r}/issues/{n}",
	"/repos/{o}/{r}/issues/{n}/comments",
	"/repos/{o}/{r}/pulls",
	"/repos/{o}/{r}/pulls/{n}",
	"/repos/{o}/{r}/pulls/{n}/files",
	"/repos/{o}/{r}/actions/runs",
	"/repos/{o}/{r}/actions/runs/{n}",
	"/repos/{o}/{r}/actions/runs/{n}/jobs",
	"/repos/{o}/{r}/dependabot/alerts",
}

// rutaAlertes is the route Options.SenseAlertes takes off the list.
const rutaAlertes = "/repos/{o}/{r}/dependabot/alerts"

// Params is the allowlist of query names.
var Params = []string{"page", "per_page", "state", "sort", "direction", "since", "branch", "status", "sha", "event", "severity"}

// Options configure a Client.
type Options struct {
	Token     string            // fine-grained, read only (CTO51); empty: anonymous, public repos only
	Repos     []string          // OWNER/REPO the client may read
	Transport http.RoundTripper // default: a clone of http.DefaultTransport (verified TLS)
	Timeout   time.Duration     // per request; default 30 s
	Now       func() time.Time  // default time.Now
	// SenseAlertes takes the Dependabot route off the allowlist of this
	// client: a place of the beta never asks for it (B4 of doc 33).
	SenseAlertes bool
}

// Client implements font.Font.
type Client struct {
	http  *http.Client
	token string
	repos map[string]bool
	now   func() time.Time
	// senseAlertes: the Dependabot route is refused like any route off the list.
	senseAlertes bool

	mu        sync.Mutex
	etags     map[string]cached
	notBefore time.Time
	Requests  int // requests sent since the client was made
}

type cached struct {
	etag string
	body []byte
}

// String never shows the token.
func (c *Client) String() string   { return "github.Client{" + Host + "}" }
func (c *Client) GoString() string { return c.String() }

// New returns a client. It fails if the token has characters a header cannot
// carry, so that a pasted token with a newline is refused at once.
func New(o Options) (*Client, error) {
	if strings.ContainsFunc(o.Token, func(r rune) bool { return r <= ' ' || r > '~' }) || len(o.Token) > 255 {
		return nil, ErrToken
	}
	repos := map[string]bool{}
	for _, r := range o.Repos {
		owner, repo, ok := strings.Cut(r, "/")
		if !ok || !okName(owner) || !okName(repo) {
			return nil, fmt.Errorf("github: repository %q is not OWNER/REPO", r)
		}
		repos[strings.ToLower(r)] = true
	}
	rt := o.Transport
	if rt == nil {
		rt = http.DefaultTransport.(*http.Transport).Clone()
	}
	if o.Timeout <= 0 {
		o.Timeout = 30 * time.Second
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return &Client{
		http: &http.Client{
			Transport:     guard{rt},
			Timeout:       o.Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return ErrRedirect },
		},
		token: o.Token, repos: repos, now: o.Now, etags: map[string]cached{}, senseAlertes: o.SenseAlertes,
	}, nil
}

// TokenFromCredentials reads the token from the systemd credential name
// ($CREDENTIALS_DIRECTORY/name, LoadCredentialEncrypted=). The file is small,
// and only its first line is used, without spaces around it.
func TokenFromCredentials(name string) (string, error) {
	dir := os.Getenv("CREDENTIALS_DIRECTORY")
	if dir == "" || name == "" || strings.ContainsAny(name, "/\\") {
		return "", ErrToken
	}
	f, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		return "", ErrToken
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 1024))
	if err != nil {
		return "", ErrToken
	}
	line, _, _ := strings.Cut(string(b), "\n")
	tok := strings.TrimSpace(line)
	if tok == "" {
		return "", ErrToken
	}
	return tok, nil
}

func okName(s string) bool { return name.MatchString(s) && s != "." && s != ".." }

// Allowed reports whether the client may connect to u with method m.
func Allowed(m string, u *url.URL) error {
	if m != http.MethodGet {
		return ErrMethod
	}
	if u == nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || !strings.EqualFold(u.Hostname(), Host) {
		return ErrHost
	}
	return nil
}

// guard refuses, before any connection, anything but a GET to api.github.com.
type guard struct{ next http.RoundTripper }

func (g guard) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := Allowed(r.Method, r.URL); err != nil {
		return nil, err
	}
	return g.next.RoundTrip(r)
}

// Check reports whether r is in the allowlist for these repositories.
func (c *Client) Check(r font.Request) error {
	seg := strings.Split(r.Path, "/")
	if len(seg) < 4 || seg[0] != "" || seg[1] != "repos" || !okName(seg[2]) || !okName(seg[3]) || !c.repos[strings.ToLower(seg[2]+"/"+seg[3])] {
		return ErrRoute
	}
	matched := false
	for _, pattern := range List {
		p := strings.Split(pattern, "/")
		if len(p) != len(seg) || (c.senseAlertes && pattern == rutaAlertes) {
			continue
		}
		ok := true
		for i := 4; i < len(p) && ok; i++ {
			switch p[i] {
			case "{n}":
				ok = num.MatchString(seg[i])
			case "{sha}":
				ok = sha.MatchString(seg[i])
			default:
				ok = p[i] == seg[i]
			}
		}
		if ok {
			matched = true
			break
		}
	}
	if !matched {
		return ErrRoute
	}
	for k, v := range r.Query {
		if !contains(Params, k) || !value.MatchString(v) {
			return ErrRoute
		}
	}
	return nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Get implements font.Font.
func (c *Client) Get(ctx context.Context, r font.Request) (font.Response, error) {
	if err := c.Check(r); err != nil {
		return font.Response{}, err
	}
	key := r.Key()
	c.mu.Lock()
	if c.now().Before(c.notBefore) {
		c.mu.Unlock()
		return font.Response{}, ErrRateLimit
	}
	prev, known := c.etags[key]
	c.Requests++
	c.mu.Unlock()

	q := url.Values{}
	for k, v := range r.Query {
		q.Set(k, v)
	}
	u := url.URL{Scheme: "https", Host: Host, Path: r.Path, RawQuery: q.Encode()}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return font.Response{}, ErrRoute
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", APIVersion)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if known && prev.etag != "" {
		req.Header.Set("If-None-Match", prev.etag)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return font.Response{}, plain(ctx, err)
	}
	defer resp.Body.Close()
	more := hasNext(resp.Header.Get("Link"))
	switch {
	case resp.StatusCode == http.StatusNotModified && known:
		return font.Response{Body: append([]byte(nil), prev.body...), ETag: prev.etag, NotModified: true, More: more}, nil
	// A secondary limit is a 403 with Retry-After and quota left.
	case resp.StatusCode == http.StatusTooManyRequests ||
		(resp.StatusCode == http.StatusForbidden && (resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != "")):
		c.limit(resp.Header)
		return font.Response{}, ErrRateLimit
	case resp.StatusCode != http.StatusOK:
		return font.Response{}, &StatusError{resp.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxBody+1))
	if err != nil {
		return font.Response{}, plain(ctx, err)
	}
	if len(body) > MaxBody {
		return font.Response{}, ErrTooLarge
	}
	etag := resp.Header.Get("ETag")
	if len(etag) > 200 {
		etag = ""
	}
	if etag != "" {
		c.mu.Lock()
		c.etags[key] = cached{etag: etag, body: append([]byte(nil), body...)}
		c.mu.Unlock()
	}
	return font.Response{Body: body, ETag: etag, More: more}, nil
}

// plain turns a transport error into one without the URL or any header.
func plain(ctx context.Context, err error) error {
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, ErrMethod):
		return ErrMethod
	case errors.Is(err, ErrHost):
		return ErrHost
	case errors.Is(err, ErrRedirect):
		return ErrRedirect
	}
	return errors.New("github: the request failed")
}

// limit records until when the source asked to wait: Retry-After in seconds,
// else X-RateLimit-Reset (epoch seconds), else one minute.
func (c *Client) limit(h http.Header) {
	until := c.now().Add(time.Minute)
	if s, err := strconv.Atoi(strings.TrimSpace(h.Get("Retry-After"))); err == nil && s >= 0 {
		until = c.now().Add(time.Duration(s) * time.Second)
	} else if s, err := strconv.ParseInt(strings.TrimSpace(h.Get("X-RateLimit-Reset")), 10, 64); err == nil {
		until = time.Unix(s, 0)
	}
	c.mu.Lock()
	c.notBefore = until
	c.mu.Unlock()
}

// hasNext reports whether a Link header has rel="next". The URL is not used.
func hasNext(link string) bool {
	for _, part := range strings.Split(link, ",") {
		for _, attr := range strings.Split(part, ";")[1:] {
			if strings.TrimSpace(attr) == `rel="next"` {
				return true
			}
		}
	}
	return false
}
