package porta

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qtorb/9xadn/model"
)

func TestAllowed(t *testing.T) {
	const a, m = "api.anthropic.com", "api.mistral.ai"
	ok := []struct{ method, url, host, fake string }{
		{"POST", "https://api.anthropic.com/v1/messages", a, ""},
		{"POST", "https://api.mistral.ai/v1/chat/completions", m, ""},
		{"POST", "http://127.0.0.1:4000/v1/messages", a, "127.0.0.1:4000"},
		{"POST", "http://[::1]:4000/v1/chat/completions", m, "[::1]:4000"},
	}
	for _, c := range ok {
		u, _ := url.Parse(c.url)
		if err := Allowed(c.method, u, c.host, c.fake); err != nil {
			t.Errorf("%v: %v", c, err)
		}
	}
	bad := []struct{ method, url, host, fake string }{
		{"GET", "https://api.anthropic.com/v1/messages", a, ""},
		{"PUT", "https://api.anthropic.com/v1/messages", a, ""},
		{"POST", "http://api.anthropic.com/v1/messages", a, ""},
		{"POST", "https://api.anthropic.com:8443/v1/messages", a, ""},
		{"POST", "https://api.anthropic.com:443/v1/messages", a, ""},
		{"POST", "https://x@api.anthropic.com/v1/messages", a, ""},
		{"POST", "https://api.anthropic.com/v1/messages?x=1", a, ""},
		{"POST", "https://api.anthropic.com/v1/files", a, ""},
		{"POST", "https://api.anthropic.com/v1/messages/../files", a, ""},
		{"POST", "https://api.anthropic.com.exemple.invalid/v1/messages", a, ""},
		{"POST", "https://API.anthropic.com/v1/messages", a, ""},
		{"POST", "https://api.mistral.ai/v1/messages", a, ""},
		{"POST", "https://api.anthropic.com/v1/chat/completions", m, ""},
		{"POST", "https://exemple.invalid/v1/messages", "exemple.invalid", ""},
		{"POST", "https://127.0.0.1:4000/v1/messages", a, "127.0.0.1:4000"},
		{"POST", "http://127.0.0.1:4001/v1/messages", a, "127.0.0.1:4000"},
		{"POST", "http://10.0.0.1:4000/v1/messages", a, "10.0.0.1:4000"},
		{"POST", "http://localhost:4000/v1/messages", a, "localhost:4000"},
		{"POST", "http://exemple.invalid:80/v1/messages", a, "exemple.invalid:80"},
		{"POST", "https://api.anthropic.com/v1/messages", a, "127.0.0.1:4000"},
	}
	for _, c := range bad {
		u, _ := url.Parse(c.url)
		if err := Allowed(c.method, u, c.host, c.fake); err == nil {
			t.Errorf("%v allowed", c)
		}
	}
}

// A real key is never given to a fake provider, and the fake key is never
// sent to a real one.
func TestNewKeys(t *testing.T) {
	for _, o := range []Options{
		{Host: "api.anthropic.com", Key: "sk-real", Fake: "127.0.0.1:4000"},
		{Host: "api.anthropic.com", Key: FakeKey},
		{Host: "api.anthropic.com", Key: ""},
		{Host: "api.anthropic.com", Key: "a\nb"},
		{Host: "exemple.invalid", Key: "k"},
		{Host: "api.anthropic.com", Key: FakeKey, Fake: "exemple.invalid:80"},
		{Host: "api.anthropic.com", Key: FakeKey, Fake: "0.0.0.0:80"},
	} {
		if _, err := New(o); !errors.Is(err, ErrConfig) {
			t.Errorf("%+v accepted", o)
		}
	}
	t.Setenv("CREDENTIALS_DIRECTORY", "")
	if _, err := Key("anthropic-key"); !errors.Is(err, model.ErrKey) {
		t.Error("key without credentials")
	}
	dir := t.TempDir()
	t.Setenv("CREDENTIALS_DIRECTORY", dir)
	if _, err := Key("../x"); !errors.Is(err, model.ErrKey) {
		t.Error("key outside the folder")
	}
}

func fakeServer(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return strings.TrimPrefix(s.URL, "http://")
}

func TestPost(t *testing.T) {
	var hits atomic.Int64
	addr := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.Header.Get("X-Case") {
		case "ok":
			if r.Method != "POST" || r.URL.Path != "/v1/messages" || r.Header.Get("Content-Type") != "application/json" {
				w.WriteHeader(400)
			}
			w.Write([]byte(`{"ok":true}`))
		case "redirect":
			http.Redirect(w, r, "/v1/messages", http.StatusTemporaryRedirect)
		case "big":
			w.Write([]byte(strings.Repeat("a", MaxBody+1)))
		case "401":
			w.WriteHeader(401)
			w.Write([]byte("la clau clau-falsa-de-prova no val"))
		case "429":
			w.WriteHeader(429)
		case "500":
			w.WriteHeader(500)
		case "slow":
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
			}
		}
	})
	c, err := New(Options{Host: "api.anthropic.com", Key: FakeKey, Fake: addr, Wait: 300 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]error{"ok": nil, "redirect": model.ErrProvider, "big": model.ErrText, "401": model.ErrKey,
		"429": model.ErrLimit, "500": model.ErrProvider, "slow": model.ErrTime} {
		before := hits.Load()
		raw, err := c.Post(context.Background(), map[string]string{"X-Case": name, "x-api-key": FakeKey}, []byte(`{}`))
		if !errors.Is(err, want) || (want == nil && string(raw) != `{"ok":true}`) {
			t.Errorf("%s: %q %v", name, raw, err)
		}
		if err != nil && (strings.Contains(err.Error(), FakeKey) || strings.Contains(err.Error(), addr)) {
			t.Errorf("%s: the error says too much: %v", name, err)
		}
		if hits.Load() != before+1 {
			t.Errorf("%s: %d requests (a redirect was followed or the call repeated)", name, hits.Load()-before)
		}
	}
	if _, err := c.Post(context.Background(), nil, make([]byte, MaxRequest+1)); !errors.Is(err, model.ErrEvidence) {
		t.Error("too large a request")
	}
	// A closed port: an error code, not the URL.
	dead, _ := New(Options{Host: "api.mistral.ai", Key: FakeKey, Fake: "127.0.0.1:1"})
	if _, err := dead.Post(context.Background(), nil, []byte(`{}`)); !errors.Is(err, model.ErrProvider) || strings.Contains(err.Error(), "127.0.0.1") {
		t.Errorf("dead: %v", err)
	}
}
