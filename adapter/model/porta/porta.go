// Package porta is the one door of the Xen to the providers of AI models
// (E16, doc 28 §2.1; CTO52). The adapters anthropic and mistral build their
// requests and read their answers; only this package touches the network:
//
//   - Only POST, only to the route of Routes for the provider, over https,
//     on the default port, with no user info and no query. The transport
//     refuses anything else before connecting.
//   - No redirect is followed and no proxy of the environment is used.
//   - Every answer is bounded by MaxBody.
//   - The key comes from a systemd credential (Key) and travels only in the
//     headers the adapter gives. Errors are fixed codes of package model:
//     they never carry the key, the URL, a header or a byte of the answer.
//
// A fake provider for the tests of the port (doc 28 §3, R5, and the CI) is
// reached with Options.Fake: plain http to a loopback IP and port, the same
// route. A client made with Fake must be given FakeKey, never a credential
// (BUILDER264): New refuses any other key, so a real key cannot be sent to
// anything but its provider.
package porta

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/qtorb/9xadn/model"
)

// Routes is the closed list of providers: host and the one path asked there.
var Routes = map[string]string{
	"api.anthropic.com": "/v1/messages",
	"api.mistral.ai":    "/v1/chat/completions",
}

const (
	MaxBody    = 256 << 10 // bytes of an answer
	MaxRequest = 64 << 10  // bytes of a request
	MaxWait    = 20 * time.Second
	FakeKey    = "clau-falsa-de-prova" // the only key a fake provider is sent
)

var (
	ErrMethod = errors.New("porta: only POST is allowed")
	ErrHost   = errors.New("porta: host, scheme or path not allowed")
	ErrConfig = errors.New("porta: bad options")
)

// Options configure a Client.
type Options struct {
	Host string        // a key of Routes
	Key  string        // the provider's key; FakeKey with Fake
	Fake string        // "127.0.0.1:PORT" of a fake provider, for tests of the port only
	Wait time.Duration // the most one call may take; 0 or more than MaxWait: MaxWait
}

// Client posts to one provider.
type Client struct {
	url  string
	hc   *http.Client
	wait time.Duration
}

// fakeAddr reports whether s is a loopback IP literal with a port.
func fakeAddr(s string) bool {
	ap, err := netip.ParseAddrPort(s)
	return err == nil && ap.Addr().IsLoopback() && ap.Port() != 0 && ap.String() == s
}

// Allowed reports whether a client of host (with its fake, if any) may send
// m to u.
func Allowed(m string, u *url.URL, host, fake string) error {
	if m != http.MethodPost {
		return ErrMethod
	}
	path, ok := Routes[host]
	if u == nil || !ok || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != path || u.RawPath != "" {
		return ErrHost
	}
	if fake != "" {
		if !fakeAddr(fake) || u.Scheme != "http" || u.Host != fake {
			return ErrHost
		}
		return nil
	}
	if u.Scheme != "https" || u.Port() != "" || u.Host != host {
		return ErrHost
	}
	return nil
}

type guard struct {
	next       http.RoundTripper
	host, fake string
}

func (g guard) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := Allowed(r.Method, r.URL, g.host, g.fake); err != nil {
		return nil, err
	}
	return g.next.RoundTrip(r)
}

// New makes the client of one provider.
func New(o Options) (*Client, error) {
	path, ok := Routes[o.Host]
	if !ok || o.Key == "" || strings.ContainsAny(o.Key, "\r\n") {
		return nil, ErrConfig
	}
	base := "https://" + o.Host
	if o.Fake != "" {
		if !fakeAddr(o.Fake) || o.Key != FakeKey {
			return nil, ErrConfig
		}
		base = "http://" + o.Fake
	} else if o.Key == FakeKey {
		return nil, ErrConfig
	}
	wait := o.Wait
	if wait <= 0 || wait > MaxWait {
		wait = MaxWait
	}
	tr := &http.Transport{
		Proxy:                  nil, // never a proxy of the environment
		DialContext:            (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		TLSHandshakeTimeout:    5 * time.Second,
		ResponseHeaderTimeout:  wait,
		MaxResponseHeaderBytes: 16 << 10,
		DisableCompression:     true,
		ForceAttemptHTTP2:      true,
	}
	return &Client{
		url:  base + path,
		wait: wait,
		hc: &http.Client{
			Transport:     guard{tr, o.Host, o.Fake},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// Post sends body with the headers given and returns the body of a 200
// answer. Any other status is an error of package model, by its class.
func (c *Client) Post(ctx context.Context, header map[string]string, body []byte) ([]byte, error) {
	if len(body) > MaxRequest {
		return nil, model.ErrEvidence
	}
	ctx, cancel := context.WithTimeout(ctx, c.wait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return nil, model.ErrProvider
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "9xADN-Xen/0.1 (https://qtorb.com)")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		if timedOut(ctx, err) {
			return nil, model.ErrTime
		}
		return nil, model.ErrProvider // never the *url.Error: it is not for a log
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxBody+1))
	switch {
	case err != nil && timedOut(ctx, err):
		return nil, model.ErrTime
	case err != nil:
		return nil, model.ErrProvider
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, model.ErrKey
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, model.ErrLimit
	case resp.StatusCode != http.StatusOK:
		return nil, model.ErrProvider
	case len(raw) > MaxBody:
		return nil, model.ErrText
	}
	return raw, nil
}

// timedOut says whether a failed call ran out of time: by the context or by
// a limit of the client, which can fire a moment before it.
func timedOut(ctx context.Context, err error) bool {
	var ne net.Error
	return ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout())
}

// Key reads a provider's key from the systemd credential name
// ($CREDENTIALS_DIRECTORY/name): the first line of a small file.
func Key(name string) (string, error) {
	dir := os.Getenv("CREDENTIALS_DIRECTORY")
	if dir == "" || name == "" || strings.ContainsAny(name, "/\\") {
		return "", model.ErrKey
	}
	f, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		return "", model.ErrKey
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 1024))
	if err != nil {
		return "", model.ErrKey
	}
	line, _, _ := strings.Cut(string(b), "\n")
	key := strings.TrimSpace(line)
	if key == "" || key == FakeKey {
		return "", model.ErrKey
	}
	return key, nil
}
