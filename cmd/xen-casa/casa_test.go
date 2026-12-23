//go:build !js

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/system"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/app"
)

const frase = "una frase sintètica llarga"

var arxiu = ninex.Archive{}

var ctx = context.Background()

// fals is a synthetic api.github.com; every request must be an anonymous GET.
type fals struct {
	t     *testing.T
	calls int
	fail  int // status for every request but the repo, 0: none
	down  bool
}

func (f *fals) RoundTrip(r *http.Request) (*http.Response, error) {
	f.calls++
	if r.Method != http.MethodGet || r.URL.Host != "api.github.com" || r.Header.Get("Authorization") != "" {
		f.t.Errorf("%s %s, authorization %q", r.Method, r.URL.Host, r.Header.Get("Authorization"))
	}
	if f.down {
		return nil, errors.New("down")
	}
	status, body, h := 200, "[]", http.Header{}
	switch p := strings.TrimPrefix(r.URL.Path, "/repos/sintetic/alfa"); {
	case !strings.HasPrefix(r.URL.Path, "/repos/sintetic/alfa"):
		status, body = 404, "{}"
	case p == "":
		body = `{"full_name":"sintetic/alfa","default_branch":"main","open_issues_count":1}`
	case f.fail != 0:
		status = f.fail
		h.Set("X-RateLimit-Remaining", "0")
	case p == "/actions/runs":
		body = `{"workflow_runs":[]}`
	case p == "/pulls":
		body = `[{"number":7,"title":"<img src=x>","state":"open","draft":false,"created_at":"2026-12-01T00:00:00Z","updated_at":"2026-12-02T00:00:00Z"}]`
	case strings.HasPrefix(p, "/pulls/"), strings.HasPrefix(p, "/commits/"), strings.HasPrefix(p, "/dependabot"):
		status, body = 401, "{}"
	}
	return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

type maquina struct {
	*casa
	gh *fals
}

func nova(t *testing.T, day *int) maquina {
	t.Helper()
	gh := &fals{t: t}
	c := &casa{dir: t.TempDir(), transport: gh, clock: system.Clock{Now: func() time.Time { return time.Unix(int64(*day)*86400+3600, 0) }}}
	if err := c.prepara(); err != nil {
		t.Fatal(err)
	}
	return maquina{c, gh}
}

func be(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (m maquina) mira(t *testing.T, want bool) Estat {
	t.Helper()
	ran, err := m.cicle(ctx)
	if err != nil || ran != want {
		t.Fatalf("cicle: ran %v, %v", ran, err)
	}
	e, err := m.estat()
	be(t, err)
	return e
}

func (m maquina) verifica(t *testing.T) {
	t.Helper()
	be(t, m.amb(func(j *files.Journal, id string) error { _, err := app.VerificarV2(j, id); return err }))
}

func TestNeixIMira(t *testing.T) {
	day := 20810
	m := nova(t, &day)
	for _, c := range []struct {
		in   []string
		want error
	}{
		{nil, errRepos},
		{[]string{"no-es-cap-repo"}, errRepos},
		{[]string{"a/b", "a/c", "a/d", "a/e"}, errRepos},
		{[]string{"sintetic/alfa", "sintetic/privat"}, errTrobat},
	} {
		if err := m.neix(ctx, c.in); !errors.Is(err, c.want) {
			t.Fatalf("%v: %v", c.in, err)
		}
	}
	if e, err := m.estat(); err != nil || e.Viu {
		t.Fatalf("something was made: %+v %v", e, err)
	}
	be(t, m.neix(ctx, []string{"https://github.com/Sintetic/Alfa"}))
	if err := m.neix(ctx, []string{"sintetic/alfa"}); !errors.Is(err, errHiEs) {
		t.Fatalf("a second one: %v", err)
	}
	e := m.mira(t, true)
	if e.Cicles != 1 || !e.AvuiFet || len(e.Vista.Findings) != 1 {
		t.Fatalf("%+v", e)
	}
	be(t, m.respon(e.Vista.Findings[0].Seq, "no_ara"))
	calls := m.gh.calls
	m.mira(t, false) // once a day
	if m.gh.calls != calls {
		t.Fatal("it read twice in a day")
	}
	day++
	if e := m.mira(t, true); e.Cicles != 2 {
		t.Fatalf("%+v", e)
	}
	be(t, m.atura())
	day++
	m.mira(t, false)
	m.verifica(t)
}

// A network that is down or a spent quota is not the cycle of the day.
func TestSenseGitHubNoDesaRes(t *testing.T) {
	day := 20810
	m := nova(t, &day)
	be(t, m.neix(ctx, []string{"sintetic/alfa"}))
	m.gh.down = true
	if _, err := m.cicle(ctx); !errors.Is(err, errXarxa) {
		t.Fatal(err)
	}
	m.gh.down, m.gh.fail = false, 403
	if _, err := m.cicle(ctx); !errors.Is(err, errLimit) {
		t.Fatal(err)
	}
	if e, _ := m.estat(); e.Cicles != 0 {
		t.Fatalf("%+v", e)
	}
	m.gh.fail = 0
	m.mira(t, true)
}

// There and back: it lives a day in each machine, and only one is awake.
func TestDAnadaITornada(t *testing.T) {
	day := 20810
	a, b := nova(t, &day), nova(t, &day)
	be(t, a.neix(ctx, []string{"sintetic/alfa"}))
	a.mira(t, true)
	if _, err := a.marxa("curta"); !errors.Is(err, errCurta) {
		t.Fatal(err)
	}
	if e, _ := a.estat(); e.EnPausa {
		t.Fatal("paused by a refused passphrase")
	}
	anada, err := a.marxa(frase)
	be(t, err)
	if e, _ := a.estat(); !e.EnPausa || e.Fora == "" {
		t.Fatalf("%+v", e)
	}
	for _, c := range []struct {
		raw   []byte
		frase string
		want  error
	}{{anada, "una altra frase llarga", errTancat}, {append(bytes.Clone(anada[:len(anada)-1]), anada[len(anada)-1]^1), frase, errTancat}, {[]byte("res"), frase, errFitxer}} {
		if err := b.arriba(c.raw, c.frase); !errors.Is(err, c.want) {
			t.Fatalf("%v, want %v", err, c.want)
		}
	}
	if e, _ := b.estat(); e.Viu {
		t.Fatal("a refused file left something")
	}
	be(t, b.arriba(anada, frase))
	b.mira(t, false) // the day was already lived in a
	day++
	a.mira(t, false)
	if e := b.mira(t, true); e.Cicles != 2 || e.EnPausa {
		t.Fatalf("%+v", e)
	}
	// While b is awake an old file cannot replace it.
	if err := b.arriba(anada, frase); !errors.Is(err, errAquiViu) {
		t.Fatal(err)
	}
	tornada, err := b.marxa(frase)
	be(t, err)
	// Nor when it is paused: it would lose a day of life.
	if err := b.arriba(anada, frase); !errors.Is(err, errCamins) {
		t.Fatal(err)
	}
	be(t, a.arriba(tornada, frase))
	day++
	if e := a.mira(t, true); e.Cicles != 3 || e.Fora != "" {
		t.Fatalf("%+v", e)
	}
	a.verifica(t)
	if old, _ := os.ReadDir(a.path(dirArxiu)); len(old) != 1 {
		t.Fatalf("archive: %v", old)
	}
}

// Awake in both: their lives part, and they are never joined.
func TestDosCaminsNoSAjunten(t *testing.T) {
	day := 20810
	a, b := nova(t, &day), nova(t, &day)
	be(t, a.neix(ctx, []string{"sintetic/alfa"}))
	f, err := a.marxa(frase)
	be(t, err)
	be(t, b.arriba(f, frase))
	be(t, a.desperta())
	day++
	a.mira(t, true)
	be(t, a.atura())
	day++
	b.mira(t, true)
	g, err := b.marxa(frase)
	be(t, err)
	if err := a.arriba(g, frase); !errors.Is(err, errCamins) {
		t.Fatal(err)
	}
	// Another organism is never replaced.
	c := nova(t, &day)
	be(t, c.neix(ctx, []string{"sintetic/alfa"}))
	be(t, c.atura())
	if err := c.arriba(g, frase); !errors.Is(err, errAltre) {
		t.Fatal(err)
	}
	// A copy of one that is awake (the app of the account gives them) is refused.
	be(t, c.desperta())
	d := nova(t, &day)
	var viva []byte
	be(t, c.amb(func(j *files.Journal, id string) error {
		_, err := app.Exportar(j, arxiu, id, frase, func(x []byte) error { viva = x; return nil })
		return err
	}))
	if err := d.arriba(viva, frase); !errors.Is(err, errDespert) {
		t.Fatal(err)
	}
}

// A cut before the last rename of an arrival is finished at the next start.
func TestArribadaTallada(t *testing.T) {
	day := 20810
	a := nova(t, &day)
	be(t, a.neix(ctx, []string{"sintetic/alfa"}))
	be(t, os.Rename(a.path(dirViu), a.path(dirNou)))
	be(t, a.prepara())
	if e, err := a.estat(); err != nil || !e.Viu {
		t.Fatalf("%+v %v", e, err)
	}
	be(t, os.MkdirAll(a.path(dirNou, "tros"), 0o700))
	be(t, a.prepara())
	if _, err := os.Stat(a.path(dirNou)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a cut arrival stays")
	}
}

func TestBloqueigVell(t *testing.T) {
	day := 20810
	a := nova(t, &day)
	be(t, a.neix(ctx, []string{"sintetic/alfa"}))
	id, _ := quin(a.path(dirViu))
	lock := a.path(dirViu, id, "lock")
	be(t, os.WriteFile(lock, []byte("{}"), 0o600))
	a.treuBloqueig("windows")
	if _, err := os.Stat(lock); err != nil {
		t.Fatal("a recent lock was removed")
	}
	old := time.Now().Add(-time.Hour)
	be(t, os.Chtimes(lock, old, old))
	a.treuBloqueig("windows")
	if _, err := os.Stat(lock); err == nil {
		t.Fatal("an old lock stays")
	}
}

func TestPorta(t *testing.T) {
	day := 20810
	m := nova(t, &day)
	const host = "127.0.0.1:8130"
	h := (&porta{c: m.casa, host: host}).handler()
	do := func(method, path, body string, set ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
		if method == "POST" {
			r.Header.Set("Origin", "http://"+host)
			r.Header.Set("Content-Type", "application/json")
		}
		for i := 0; i < len(set); i += 2 {
			if set[i] == "Host" {
				r.Host = set[i+1]
			} else {
				r.Header.Set(set[i], set[i+1])
			}
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, p := range []string{"/", "/casa.js", "/casa.css", "/api/estat"} {
		if w := do("GET", p, ""); w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'") {
			t.Fatalf("%s: %d", p, w.Code)
		}
	}
	neix := `{"repos":["sintetic/alfa"]}`
	for _, set := range [][]string{{"Host", "evil.example:8130"}, {"Origin", "https://evil.example"}, {"Origin", ""}, {"Sec-Fetch-Site", "cross-site"}} {
		if w := do("POST", "/api/neix", neix, set...); w.Code != 403 {
			t.Fatalf("%v: %d", set, w.Code)
		}
	}
	if w := do("POST", "/api/neix", neix, "Content-Type", "text/plain"); w.Code != 415 {
		t.Fatal(w.Code)
	}
	if w := do("POST", "/api/neix", neix); w.Code != 200 || !strings.Contains(w.Body.String(), `"cicles":1`) {
		t.Fatal(w.Code, w.Body)
	}
	w := do("POST", "/api/marxa", `{"frase":"`+frase+`"}`)
	if w.Code != 200 || !bytes.HasPrefix(w.Body.Bytes(), []byte("9X02")) {
		t.Fatal(w.Code)
	}
	body, _ := json.Marshal(map[string]string{"frase": frase, "fitxer": base64.StdEncoding.EncodeToString(w.Body.Bytes())})
	if w := do("POST", "/api/arriba", string(body)); w.Code != 200 || !strings.Contains(w.Body.String(), `"en_pausa":false`) {
		t.Fatal(w.Code, w.Body)
	}
}

func TestNomesLoopback(t *testing.T) {
	for _, a := range []string{"0.0.0.0:1", ":1", "192.168.1.2:1", "exemple:1"} {
		if c := run(ctx, []string{"--data", t.TempDir(), "--sense-navegador", "--escolta", a}, io.Discard, io.Discard); c != 2 {
			t.Errorf("%s: %d", a, c)
		}
	}
}
