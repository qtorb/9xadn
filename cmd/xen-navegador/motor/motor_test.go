package motor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/app"
)

// fals answers as api.github.com with synthetic data.
type fals struct {
	repo   int // status of /repos/o/r
	limit  string
	paths  []string
	header http.Header
}

const hostil = `<img src=x onerror=alert(1)>`

func (f *fals) RoundTrip(r *http.Request) (*http.Response, error) {
	f.paths, f.header = append(f.paths, r.URL.Path), r.Header
	status, body := 200, `[]`
	p := strings.TrimPrefix(r.URL.Path, "/repos/o/r")
	switch {
	case p == "":
		status, body = f.repo, `{"full_name":"o/r","default_branch":"main","open_issues_count":1}`
	case p == "/actions/runs":
		body = `{"workflow_runs":[{"id":5,"name":"Dependabot","path":"dynamic/dependabot/dependabot-updates","head_branch":"main","status":"completed","conclusion":"failure","created_at":"2026-12-10T00:00:00Z","workflow_id":3}]}`
	case p == "/pulls":
		body = `[{"number":7,"title":"` + hostil + `","state":"open","draft":false,"created_at":"2026-12-01T00:00:00Z","updated_at":"2026-12-02T00:00:00Z"}]`
	case strings.HasPrefix(p, "/dependabot"):
		status, body = 401, `{}`
	}
	h := http.Header{}
	if f.limit != "" && strings.HasPrefix(p, f.limit) {
		status = 403
		h.Set("X-RateLimit-Remaining", "0")
		h.Set("X-RateLimit-Reset", "1798000000")
	}
	return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func nou(f *fals, day int) *Motor {
	return &Motor{Transport: f, Rand: bytes.NewReader(bytes.Repeat([]byte{7}, 4096)),
		Now: func() time.Time { return time.Date(2026, 12, day, 12, 0, 0, 0, time.UTC) }}
}

func TestCicle(t *testing.T) {
	ctx := context.Background()
	f := &fals{repo: 200}
	m := nou(f, 23)
	s, err := m.Comenca(ctx, "https://github.com/O/R/issues?q=1")
	if err != nil {
		t.Fatal(err)
	}
	if f.header.Get("Authorization") != "" || f.header.Get("js.fetch:redirect") != "error" ||
		f.header.Get("User-Agent") != "" || f.header.Get("X-GitHub-Api-Version") != "" {
		t.Fatal("headers", f.header)
	}
	v, err := m.Mostra(s)
	if err != nil {
		t.Fatal(err)
	}
	if v.Repo != "o/r" || v.Cicle != 1 || !v.Avui || len(v.Troballes) != 1 || v.Troballes[0].Detector != "pr_aturada" ||
		v.Troballes[0].Titol != hostil || len(v.Fallides) != 1 || v.Fallides[0] != "dependabot" {
		t.Fatalf("%+v", v)
	}
	if s, err = m.Respon(s, v.Troballes[0].Seq, "no_ara"); err != nil {
		t.Fatal(err)
	}
	if v, _ = m.Mostra(s); v.Troballes[0].Resposta != "no_ara" {
		t.Fatalf("%+v", v)
	}
	if _, err := m.Continua(ctx, s); !errors.Is(err, ErrFet) {
		t.Fatal("second cycle of the day:", err)
	}
	m2 := nou(f, 24)
	if v, _ = m2.Mostra(s); v.Avui {
		t.Fatal("day 2 not seen")
	}
	if s, err = m2.Continua(ctx, s); err != nil {
		t.Fatal(err)
	}
	v, err = m2.Mostra(s)
	if err != nil || v.Cicle != 2 || v.Mode != "agenda" || len(v.Troballes) != 0 {
		t.Fatalf("%+v %v", v, err)
	}
	// The register is a journal v2 like any other: verify replays it.
	r, _, err := obre(s)
	if err != nil {
		t.Fatal(err)
	}
	tr, _, _, err := r.LoadV2("")
	if err != nil {
		t.Fatal(err)
	}
	if rep, err := app.VerificarV2(r, tr.XenID); err != nil || rep.Cycles != 2 {
		t.Fatal(rep, err)
	}
}

func TestNoEscriuACegues(t *testing.T) {
	for _, c := range []struct {
		f    *fals
		want error
	}{
		{&fals{repo: 404}, ErrTrobat}, {&fals{repo: 500}, ErrXarxa},
		{&fals{repo: 200, limit: "/commits"}, ErrLimit},
	} {
		m := nou(c.f, 23)
		if s, err := m.Comenca(context.Background(), "o/r"); s != "" || !errors.Is(err, c.want) {
			t.Errorf("%v: %q %v", c.want, s, err)
		}
		if c.want == ErrLimit && m.Reset != "1798000000" {
			t.Error("reset", m.Reset)
		}
	}
}

func TestNetejaRepo(t *testing.T) {
	for in, want := range map[string]string{
		"golang/go": "golang/go", " https://github.com/Golang/Go.git ": "golang/go", "github.com/a/b/pulls": "a/b", "www.github.com/a/b#x": "a/b",
		"": "", "go": "", "../..": "", "a/b c": "", "https://evil.example/a/b": "", "a/..": "", "a/b%2f..": "",
	} {
		got, err := NetejaRepo(in)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
}

func TestDesatDolent(t *testing.T) {
	m := nou(&fals{repo: 200}, 23)
	s, err := m.Comenca(context.Background(), "o/r")
	if err != nil {
		t.Fatal(err)
	}
	var d desat
	_ = json.Unmarshal([]byte(s), &d)
	for h := range d.Nodes {
		d.Nodes[h] = strings.Replace(d.Nodes[h], "2", "3", 1)
	}
	bad, _ := json.Marshal(d)
	for _, x := range []string{"", "{}", "null", `{"V":1}`, string(bad)} {
		if _, err := m.Mostra(x); !errors.Is(err, ErrDesat) {
			t.Errorf("%.40q: %v", x, err)
		}
	}
}
