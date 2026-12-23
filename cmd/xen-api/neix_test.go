//go:build !js

package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/naixement"
	"github.com/qtorb/9xadn/web"
)

// B4 (doc 33): choosing the repositories and being born. SYNTHETIC names.

func TestNaixement(t *testing.T) {
	r := newRig(t)
	for _, n := range []string{
		`{"estat":"sense_repos"}`,
		`{"estat":"preparant","repos":["sintetic/alfa"]}`,
		`{"estat":"a_punt","repos":["sintetic/alfa","sintetic/beta"],"no_disponibles":["sintetic/beta"]}`,
		`{"estat":"error","repo":"sintetic/alfa","motiu":"no_disponible"}`,
	} {
		r.m.set(`{"ok":true,"naixement":` + n + `}`)
		if w := r.do(get("/api/xen/naixement")); w.Code != 200 || strings.TrimSpace(w.Body.String()) != n {
			t.Fatalf("status %d %s, want %s", w.Code, w.Body, n)
		}
		if got, _ := json.Marshal(r.m.last()); string(got) != `{"ordre":"naixement"}` {
			t.Fatalf("order %s", got)
		}
	}
	before := r.m.count()
	if w := r.do(get("/api/xen/naixement?placa=b02")); w.Code != 400 || r.m.count() != before {
		t.Fatalf("with a query: status %d", w.Code)
	}
	for reply, want := range map[string]string{
		`{"ok":false,"error":"refused"}`:     "403 refused",
		`{"ok":false,"error":"busy"}`:        "503 ocupat",
		`{"ok":false,"error":"bad_request"}`: "400 format", // a motor older than B4
		`{"ok":true}`:                        "502 motor",
	} {
		r.m.set(reply)
		w := r.do(get("/api/xen/naixement"))
		if got := strings.TrimSpace(strings.Join([]string{itoa(w.Code), code(t, w)}, " ")); got != want {
			t.Errorf("%s: %s, want %s", reply, got, want)
		}
	}
}

func TestNeix(t *testing.T) {
	r := newRig(t)
	r.m.set(`{"ok":true}`)
	// The motor takes only the canonical list: lowercase, sorted, none twice.
	for body, want := range map[string][]any{
		`{"repos":["Sintetic/Beta","sintetic/alfa","sintetic/beta"]}`: {"sintetic/alfa", "sintetic/beta"},
		`{"repos":["sintetic/c","sintetic/b","sintetic/a"]}`:          {"sintetic/a", "sintetic/b", "sintetic/c"},
	} {
		w := r.do(post("/api/xen/neix", body))
		if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"ok":true}` {
			t.Fatalf("%s: status %d %s", body, w.Code, w.Body)
		}
		o := r.m.last()
		if got, _ := o["repos"].([]any); o["ordre"] != "neix" || len(o) != 2 || !slices.Equal(got, want) {
			t.Fatalf("%s: order %v", body, o)
		}
	}
	before := r.m.count()
	for _, body := range []string{
		`{}`, `{"repos":[]}`, `{"repos":null}`, `{"repos":"sintetic/alfa"}`, `[]`, ``,
		`{"repos":["sintetic"]}`, `{"repos":["sintetic/alfa/beta"]}`, `{"repos":["sintetic/.."]}`,
		`{"repos":["https://github.com/sintetic/alfa"]}`, `{"repos":["https://example.org/sintetic/alfa"]}`, `{"repos":["sintetic/alfa\n"," /"]}`,
		`{"repos":["s/a","s/b","s/c","s/d"]}`, `{"repos":["sintetic/alfa"],"placa":"b02"}`,
		`{"repos":["sintetic/alfa"]}{"repos":["sintetic/beta"]}`,
	} {
		if w := r.do(post("/api/xen/neix", body)); w.Code != 400 || code(t, w) != "format" {
			t.Errorf("%s: status %d %s", body, w.Code, w.Body)
		}
	}
	// The same fences as every other POST.
	q := post("/api/xen/neix", `{"repos":["sintetic/alfa"]}`)
	q.origin = "https://altre.example.test"
	if w := r.do(q); w.Code != 403 || code(t, w) != "origen" {
		t.Errorf("another origin: status %d", w.Code)
	}
	q.origin, q.cookie = testOrigen, "una-altra"
	if w := r.do(q); w.Code != 401 {
		t.Errorf("no session: status %d", w.Code)
	}
	if r.m.count() != before {
		t.Fatalf("a refused request reached the motor: %v", r.m.last())
	}
}

// The local form of the names and the one the motor checks are the same.
func TestReposNets(t *testing.T) {
	o39, n100 := strings.Repeat("a", 39), strings.Repeat("n", 100)
	for _, list := range [][]string{
		nil, {}, {""}, {"sintetic/alfa"}, {"Sintetic/ALFA", "sintetic/alfa"},
		{"s/c", "s/b", "s/a"}, {"s/a", "s/b", "s/c", "s/d"}, {"s/a", "s/b", "s/c", "S/A"},
		{"sintetic"}, {"sintetic/"}, {"/alfa"}, {"s/a/b"}, {"s/."}, {"s/.."}, {"s/..."}, {"s/.github"}, {"s/a_b-c.d"},
		{"-s/a"}, {"s-/a"}, {"s--s/a"}, {"s-s/a"}, {"s_s/a"}, {"s.s/a"}, {"s/à"}, {"s/a b"}, {"s/a?b"}, {"s/a%2fb"}, {"s/a\x00"}, {"\u212a/a"},
		{o39 + "/" + n100}, {o39 + "a/a"}, {"s/" + n100 + "n"}, {"sintetic/alfa", "no"},
		{"http://github.com/s/a"}, {"https://example.org/s/a"},
	} {
		want, err := naixement.Repos(list)
		if err != nil {
			want = nil
		}
		if got := reposNets(list); !slices.Equal(got, want) {
			t.Errorf("%q: %q, and naixement.Repos says %q", list, got, want)
		}
	}
	// On purpose narrower: no address and no spaces around.
	for _, s := range []string{"https://github.com/s/a", "github.com/s/a", "https://github.com/s/a/tree/main", " s/a", "s/a\n"} {
		if got := reposNets([]string{s}); got != nil {
			t.Errorf("%q: %q", s, got)
		}
	}
}

func TestNeixCodis(t *testing.T) {
	r := newRig(t)
	r.a.ara = func() time.Time { return time.Date(2027, 1, 1, 21, 30, 0, 0, time.UTC) }
	for reply, want := range map[string]string{
		"bad_request":   "400 format",
		"ja_nascut":     "409 ja_nascut",
		"preparant":     "409 preparant",
		"massa_intents": "429 massa_intents 9001", // until the next UTC day
		"refused":       "403 refused",
		"busy":          "503 ocupat 5",
		"una_altra":     "502 motor",
	} {
		r.m.set(`{"ok":false,"error":"` + reply + `"}`)
		w := r.do(post("/api/xen/neix", `{"repos":["sintetic/alfa"]}`))
		if got := strings.TrimSpace(strings.Join([]string{itoa(w.Code), code(t, w), w.Header().Get("Retry-After")}, " ")); got != want {
			t.Errorf("%s: %s, want %s", reply, got, want)
		}
	}
	// These codes are of neix only: from another order they are a fault.
	for _, c := range []string{"ja_nascut", "preparant", "massa_intents", "refused"} {
		r.m.set(`{"ok":false,"error":"` + c + `"}`)
		if w := r.do(get("/api/xen/avui")); w.Code != 502 {
			t.Errorf("avui with %s: status %d", c, w.Code)
		}
	}
	if strings.Contains(r.lg.String(), "sintetic/") {
		t.Fatalf("the name of a repository reached the log: %s", r.lg)
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// The sign-up cannot open without the address of the privacy policy, in any
// language, and stores the version of the policy in place (CTO, review of PR
// 204; docs/builder/53).
func TestBetaPolitica(t *testing.T) {
	raw, err := web.App.ReadFile("xen/beta.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(raw)
	m := regexp.MustCompile(`(?m)^  politica: \{ ca: '([^']*)', es: '([^']*)', en: '([^']*)' \},$`).FindStringSubmatch(js)
	want := []string{"https://9xadn.com/ca/privacitat/beta/", "https://9xadn.com/es/privacidad/beta/", "https://9xadn.com/en/privacy/beta/"}
	if m == nil || !slices.Equal(m[1:], want) {
		t.Errorf("the addresses of the policy: %q", m)
	}
	if strings.Contains(js, `"m":`) {
		t.Error("the notice has dates marked as pending")
	}
	if !strings.Contains(js, "const POLITICA_VERSIO = 'politica-0.5';") {
		t.Error("the version of the policy is not politica-0.5")
	}
}
