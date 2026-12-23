package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/github"
	"github.com/qtorb/9xadn/adapter/naixement"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// B4 of doc 33: the organism of a place of the beta. SYNTHETIC
// repositories, over the recording of the vector.

// fontBeta is the recording, with the own route of each repository answered
// as the test says, and every route asked noted.
type fontBeta struct {
	f     font.Font
	mu    sync.Mutex
	rutes []string
	arrel map[string]func(font.Response) (font.Response, error) // by "owner/name"
}

func (x *fontBeta) Get(ctx context.Context, r font.Request) (font.Response, error) {
	x.mu.Lock()
	x.rutes = append(x.rutes, r.Path)
	x.mu.Unlock()
	resp, err := x.f.Get(ctx, r)
	repo := strings.TrimPrefix(r.Path, "/repos/")
	if strings.Count(repo, "/") != 1 {
		return resp, err
	}
	if err == nil {
		resp = posa(resp, map[string]any{"private": false, "full_name": repo})
	}
	if f := x.arrel[repo]; f != nil {
		return f(resp)
	}
	return resp, err
}

func posa(resp font.Response, camps map[string]any) font.Response {
	var m map[string]any
	if json.Unmarshal(resp.Body, &m) != nil {
		m = map[string]any{}
	}
	for k, v := range camps {
		if v == nil {
			delete(m, k)
		} else {
			m[k] = v
		}
	}
	resp.Body, _ = json.Marshal(m)
	return resp
}

func (x *fontBeta) demanades(sub string) int {
	x.mu.Lock()
	defer x.mu.Unlock()
	n := 0
	for _, p := range x.rutes {
		if strings.Contains(p, sub) {
			n++
		}
	}
	return n
}

// placa is the world of a place on day d: its folder and its source.
func placa(t *testing.T, d int) (env, string, *fontBeta) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(vectorV2, "recording-1.json"))
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := font.Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	fb := &fontBeta{f: rec, arrel: map[string]func(font.Response) (font.Response, error){}}
	e := at(d, nil)
	e.githubBeta = func([]string) (font.Font, error) { return fb, nil }
	e.github = func([]string) (font.Font, error) {
		t.Error("a place used the source of the Xen #1")
		return nil, errors.New("no")
	}
	return e, t.TempDir(), fb
}

var dosRepos = []string{"sintetic/alfa", "sintetic/beta"}

// sortidaNeix is all a birth may print: counts. No node, no repository.
var sortidaNeix = regexp.MustCompile(`^organisme creat amb [1-3] fonts?\ncicle 1: \d+ peticions, \d+ fallides, (\d+) propostes, \d+ accions\n$`)

// With one repository the cycle reads it, and the recording has proposals
// for it: every run of this test has proposals to print, and none may say
// which (review of PR 213; with two repositories it depended on which one
// the cycle read).
func TestNeixBetaNoDiuNoms(t *testing.T) {
	e, data, _ := placa(t, 20808)
	if err := naixement.Demana(data, []string{"sintetic/alfa"}, 20808); err != nil {
		t.Fatal(err)
	}
	r := sh(t, e, "neix-placa", "--data", data)
	m := sortidaNeix.FindStringSubmatch(r.out)
	if r.code != 0 || m == nil || r.errs != "" {
		t.Fatalf("neix: %+v", r)
	}
	if m[1] == "0" {
		t.Fatalf("the cycle made no proposal, so this test proves nothing: %+v", r)
	}
	ed := at(20809, nil)
	ed.githubBeta = e.githubBeta
	r = sh(t, ed, "tick", "--data", data, "--beta")
	if r.code != 0 || !regexp.MustCompile(`^cicle 2: \d+ peticions, \d+ fallides, \d+ propostes, \d+ accions\n$`).MatchString(r.out) || r.errs != "" {
		t.Fatalf("tick: %+v", r)
	}
}

func TestPrintCicleBeta(t *testing.T) {
	var b strings.Builder
	printCicleBeta(&b, app.ResultV2{Cycle: 7, Requests: 4, Failures: 1,
		Proposals: []projectes.Event{{Seq: 9, Detector: "ci_vermell/1", Node: "gh:sintetic/alfa/run/20", Marker: "abc"}},
		Actions:   []projectes.Event{{Ref: 3, Node: "gh:sintetic/alfa/issue/3"}}}, 20808)
	if b.String() != "cicle 7: 4 peticions, 1 fallides, 1 propostes, 1 accions\n" {
		t.Fatalf("%q", b.String())
	}
	b.Reset()
	printCicleBeta(&b, app.ResultV2{Cycle: 7, Skipped: true}, 20808)
	if b.String() != "cicle 7 ja fet el dia 20808: no s'ha escrit res\n" {
		t.Fatalf("%q", b.String())
	}
}

func TestNeixBeta(t *testing.T) {
	e, data, fb := placa(t, 20808)
	if r := sh(t, e, "neix-placa", "--data", data); r.code != 0 || !strings.Contains(r.out, "cap sol·licitud") || len(fb.rutes) != 0 {
		t.Fatalf("with no request: %+v", r)
	}
	if err := naixement.Demana(data, dosRepos, 20808); err != nil {
		t.Fatal(err)
	}
	r := sh(t, e, "neix-placa", "--data", data)
	if r.code != 0 || !sortidaNeix.MatchString(r.out) || r.errs != "" {
		t.Fatalf("neix: %+v", r)
	}
	id, err := xenDe(data)
	if err != nil || id == "" {
		t.Fatalf("no organism: %q %v", id, err)
	}
	if est, _ := naixement.LlegeixEstat(data); naixement.Pendent(data) || est.Motiu != "" || est.Repo != "" {
		t.Fatalf("after the birth: pending=%v %+v", naixement.Pendent(data), est)
	}
	// Each repository was checked before anything was created, the first
	// cycle read, and the Dependabot route was never asked.
	if fb.demanades("/repos/sintetic/alfa") == 0 || fb.demanades("/repos/sintetic/beta") == 0 || fb.demanades("/commits") == 0 {
		t.Fatalf("routes asked: %v", fb.rutes)
	}
	if n := fb.demanades("dependabot"); n != 0 {
		t.Fatalf("the Dependabot route was asked %d times", n)
	}
	// What was written is a register like any other: it verifies.
	if r := sh(t, e, "verify", "--data", data, "--xen", id); r.code != 0 {
		t.Fatalf("verify: %+v", r)
	}
	// Nothing prints a name of a repository or a token.
	if strings.Contains(r.out+r.errs, "sintetic") {
		t.Fatalf("the output names a repository: %+v", r)
	}
	// A second request never makes a second organism.
	os.WriteFile(filepath.Join(data, naixement.FitxerSolicitud), []byte(`{"repos":["sintetic/alfa"]}`), 0o600)
	abans := len(fb.rutes)
	if r := sh(t, e, "neix-placa", "--data", data); r.code != 0 || naixement.Pendent(data) || len(fb.rutes) != abans {
		t.Fatalf("a request with an organism: %+v", r)
	}
	if id2, _ := xenDe(data); id2 != id {
		t.Fatalf("the organism changed: %s → %s", id, id2)
	}
	// The cycle of every day: the same day nothing, the next one reads.
	if r := sh(t, e, "tick", "--data", data, "--beta"); r.code != 0 || len(fb.rutes) != abans {
		t.Fatalf("tick the same day: %+v", r)
	}
	e2 := at(20809, nil)
	e2.githubBeta = e.githubBeta
	if r := sh(t, e2, "tick", "--data", data, "--beta"); r.code != 0 || !strings.Contains(r.out, "cicle 2") || len(fb.rutes) == abans {
		t.Fatalf("tick the next day: %+v", r)
	}
	if n := fb.demanades("dependabot"); n != 0 {
		t.Fatalf("the daily cycle asked the Dependabot route %d times", n)
	}
	if r := sh(t, e2, "verify", "--data", data, "--xen", id); r.code != 0 {
		t.Fatalf("verify after two cycles: %+v", r)
	}
}

func TestNeixBetaRefusa(t *testing.T) {
	noHiEs := func(font.Response) (font.Response, error) { return font.Response{}, &github.StatusError{Status: 404} }
	for nom, c := range map[string]struct {
		arrel func(font.Response) (font.Response, error)
		motiu string
	}{
		"not there": {noHiEs, naixement.MotiuNoDisponible},
		// A 403 may be a secondary limit: never «your repository is gone».
		"forbidden":   {func(font.Response) (font.Response, error) { return font.Response{}, &github.StatusError{Status: 403} }, naixement.MotiuGitHub},
		"gone by law": {func(font.Response) (font.Response, error) { return font.Response{}, &github.StatusError{Status: 451} }, naixement.MotiuNoDisponible},
		"renamed":     {func(font.Response) (font.Response, error) { return font.Response{}, github.ErrRedirect }, naixement.MotiuNoDisponible},
		"private":     {func(r font.Response) (font.Response, error) { return posa(r, map[string]any{"private": true}), nil }, naixement.MotiuNoDisponible},
		"another repo": {func(r font.Response) (font.Response, error) {
			return posa(r, map[string]any{"full_name": "altre/nom"}), nil
		}, naixement.MotiuNoDisponible},
		"no private":     {func(r font.Response) (font.Response, error) { return posa(r, map[string]any{"private": nil}), nil }, naixement.MotiuGitHub},
		"private a text": {func(r font.Response) (font.Response, error) { return posa(r, map[string]any{"private": "false"}), nil }, naixement.MotiuGitHub},
		"not JSON":       {func(r font.Response) (font.Response, error) { r.Body = []byte("<html>"); return r, nil }, naixement.MotiuGitHub},
		"GitHub is down": {func(font.Response) (font.Response, error) { return font.Response{}, &github.StatusError{Status: 502} }, naixement.MotiuGitHub},
		"rate limit":     {func(font.Response) (font.Response, error) { return font.Response{}, github.ErrRateLimit }, naixement.MotiuGitHub},
	} {
		e, data, fb := placa(t, 20808)
		fb.arrel["sintetic/beta"] = c.arrel
		if err := naixement.Demana(data, dosRepos, 20808); err != nil {
			t.Fatal(err)
		}
		r := sh(t, e, "neix-placa", "--data", data)
		est, _ := naixement.LlegeixEstat(data)
		if r.code != 0 || naixement.Pendent(data) || est.Repo != "sintetic/beta" || est.Motiu != c.motiu {
			t.Errorf("%s: %+v %+v", nom, r, est)
		}
		if id, _ := xenDe(data); id != "" {
			t.Errorf("%s: an organism was created", nom)
		}
		if fb.demanades("/commits") != 0 {
			t.Errorf("%s: a cycle read before the check ended", nom)
		}
		if strings.Contains(r.out+r.errs, "sintetic") {
			t.Errorf("%s: the output names a repository: %+v", nom, r)
		}
	}
	// A request that cannot be read is taken away too.
	e, data, _ := placa(t, 20808)
	os.WriteFile(filepath.Join(data, naixement.FitxerSolicitud), []byte(`{"repos":["../x"]}`), 0o600)
	if r := sh(t, e, "neix-placa", "--data", data); r.code != 0 || naixement.Pendent(data) {
		t.Fatalf("a bad request: %+v", r)
	}
	if est, _ := naixement.LlegeixEstat(data); est.Motiu != naixement.MotiuIntern {
		t.Fatalf("%+v", est)
	}
	// No source: the request ends too.
	e.githubBeta = func([]string) (font.Font, error) { return nil, errors.New("no credential") }
	naixement.Demana(data, dosRepos, 20808)
	if r := sh(t, e, "neix-placa", "--data", data); r.code != 0 || naixement.Pendent(data) {
		t.Fatalf("no source: %+v", r)
	}
	if est, _ := naixement.LlegeixEstat(data); est.Motiu != naixement.MotiuGitHub {
		t.Fatalf("%+v", est)
	}
}

// A repository that goes private or away after the birth is said as such.
func TestTickBetaRepoDesapareix(t *testing.T) {
	e, data, fb := placa(t, 20808)
	naixement.Demana(data, dosRepos, 20808)
	if r := sh(t, e, "neix-placa", "--data", data); r.code != 0 {
		t.Fatalf("neix: %+v", r)
	}
	if f, err := naixement.LlegeixFonts(data); err != nil || len(f.NoDisponibles) != 0 {
		t.Fatalf("after the birth: %+v %v", f, err)
	}
	dia := 20809
	tick := func() result {
		t.Helper()
		ed := at(dia, nil)
		ed.githubBeta = e.githubBeta
		dia++
		r := sh(t, ed, "tick", "--data", data, "--beta")
		if r.code != 0 {
			t.Fatalf("tick: %+v", r)
		}
		return r
	}
	// Whichever repository the cycle of the day walks from, both are known.
	for _, repo := range dosRepos {
		fb.arrel[repo] = func(font.Response) (font.Response, error) { return font.Response{}, &github.StatusError{Status: 404} }
		tick()
		if f, _ := naixement.LlegeixFonts(data); !slices.Equal(f.NoDisponibles, []string{repo}) || f.Dia != dia-1 {
			t.Fatalf("%s gone: %+v", repo, f)
		}
		delete(fb.arrel, repo)
		tick()
		if f, _ := naixement.LlegeixFonts(data); len(f.NoDisponibles) != 0 {
			t.Fatalf("%s back: %+v", repo, f)
		}
	}
	// GitHub down is not «the repository is gone».
	fb.arrel["sintetic/alfa"] = func(font.Response) (font.Response, error) { return font.Response{}, &github.StatusError{Status: 502} }
	fb.arrel["sintetic/beta"] = fb.arrel["sintetic/alfa"]
	tick()
	if f, _ := naixement.LlegeixFonts(data); len(f.NoDisponibles) != 0 {
		t.Fatalf("GitHub down: %+v", f)
	}
}

func TestTickBetaUsage(t *testing.T) {
	e, data, fb := placa(t, 20808)
	for _, args := range [][]string{
		{"tick", "--data", data, "--beta", "--xen", xen},
		{"tick", "--data", data, "--beta", "--mode", "llista"},
		{"tick", "--data", data, "--beta", "--mode", "agenda"},
		{"tick", "--data", data, "--beta", "--permet", "github:sintetic/alfa"},
		{"tick", "--data", data, "--beta", "--sorteig", "x"},
		{"neix-placa", "--data", data, "--xen", xen},
		{"neix-placa", "--data", data, "extra"},
	} {
		if r := sh(t, e, args...); r.code != 2 {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := sh(t, e, "tick", "--data", data, "--beta"); r.code != 0 || !strings.Contains(r.out, "sense organisme") || len(fb.rutes) != 0 {
		t.Fatalf("a place with no organism: %+v", r)
	}
	// An organism with more sources than a place may have is not read.
	e.github = nil
	r := sh(t, e, "crea", "--data", data, "--graph", "projectes", "--font", "github:a/a", "--font", "github:b/b", "--font", "github:c/c", "--font", "github:d/d")
	if r.code != 0 {
		t.Fatalf("crea: %+v", r)
	}
	if r := sh(t, e, "tick", "--data", data, "--beta"); r.code == 0 || len(fb.rutes) != 0 {
		t.Fatalf("four sources: %+v", r)
	}
}

// S28: before every cycle each repository must still be public. One that
// GitHub now says is private (the token should not see it, and this is the
// fence if it did), that answers under another name, that is gone or that
// GitHub does not answer for is not read: nothing under it is asked.
func TestTickBetaNoLlegeixUnPrivat(t *testing.T) {
	privat := func(r font.Response) (font.Response, error) { return posa(r, map[string]any{"private": true}), nil }
	for nom, c := range map[string]struct {
		arrel func(font.Response) (font.Response, error)
		fora  bool // the app is told the repository is no longer found
	}{
		"private": {privat, true},
		"another name": {func(r font.Response) (font.Response, error) {
			return posa(r, map[string]any{"full_name": "altre/nom"}), nil
		}, true},
		"gone":         {func(font.Response) (font.Response, error) { return font.Response{}, &github.StatusError{Status: 404} }, true},
		"no private":   {func(r font.Response) (font.Response, error) { return posa(r, map[string]any{"private": nil}), nil }, false},
		"private text": {func(r font.Response) (font.Response, error) { return posa(r, map[string]any{"private": "false"}), nil }, false},
		"GitHub down":  {func(font.Response) (font.Response, error) { return font.Response{}, &github.StatusError{Status: 502} }, false},
		"limit":        {func(font.Response) (font.Response, error) { return font.Response{}, github.ErrRateLimit }, false},
	} {
		// One repository: the cycle would read it, whatever the organism.
		e, data, fb := placa(t, 20808)
		naixement.Demana(data, []string{"sintetic/alfa"}, 20808)
		if r := sh(t, e, "neix-placa", "--data", data); r.code != 0 {
			t.Fatalf("%s: neix: %+v", nom, r)
		}
		if fb.demanades("/repos/sintetic/alfa/") == 0 {
			t.Fatalf("%s: the first cycle read nothing, so this test proves nothing", nom)
		}
		fb.mu.Lock()
		fb.rutes = nil
		fb.mu.Unlock()
		fb.arrel["sintetic/alfa"] = c.arrel
		ed := at(20809, nil)
		ed.githubBeta = e.githubBeta
		r := sh(t, ed, "tick", "--data", data, "--beta")
		if r.code != 0 || !strings.HasPrefix(r.out, "cicle 2: ") || strings.Contains(r.out+r.errs, "sintetic") {
			t.Fatalf("%s: tick: %+v", nom, r)
		}
		if n := fb.demanades("/repos/sintetic/alfa/"); n != 0 {
			t.Errorf("%s: %d requests under a repository that is not public: %v", nom, n, fb.rutes)
		}
		if n := fb.demanades("/repos/sintetic/alfa"); n != 1 {
			t.Errorf("%s: the repository itself was asked %d times, want once", nom, n)
		}
		f, err := naixement.LlegeixFonts(data)
		if err != nil || slices.Contains(f.NoDisponibles, "sintetic/alfa") != c.fora {
			t.Errorf("%s: %+v %v", nom, f, err)
		}
		id, _ := xenDe(data)
		if v := sh(t, ed, "verify", "--data", data, "--xen", id); v.code != 0 {
			t.Errorf("%s: verify: %+v", nom, v)
		}
		// Public again the day after: it is read again.
		delete(fb.arrel, "sintetic/alfa")
		ed = at(20810, nil)
		ed.githubBeta = e.githubBeta
		if r := sh(t, ed, "tick", "--data", data, "--beta"); r.code != 0 || fb.demanades("/repos/sintetic/alfa/") == 0 {
			t.Errorf("%s: public again and not read: %+v", nom, r)
		}
		if f, _ := naixement.LlegeixFonts(data); len(f.NoDisponibles) != 0 {
			t.Errorf("%s: back and still said gone: %+v", nom, f)
		}
	}
	// Two repositories, one private: the other is still read, and every
	// repository is asked for itself before anything under any of them.
	e, data, fb := placa(t, 20808)
	naixement.Demana(data, dosRepos, 20808)
	if r := sh(t, e, "neix-placa", "--data", data); r.code != 0 {
		t.Fatalf("neix: %+v", r)
	}
	fb.arrel["sintetic/beta"] = privat
	for dia := 20809; dia < 20813; dia++ {
		fb.mu.Lock()
		fb.rutes = nil
		fb.mu.Unlock()
		ed := at(dia, nil)
		ed.githubBeta = e.githubBeta
		if r := sh(t, ed, "tick", "--data", data, "--beta"); r.code != 0 {
			t.Fatalf("tick: %+v", r)
		}
		if n := fb.demanades("/repos/sintetic/beta/"); n != 0 {
			t.Fatalf("day %d: %d requests under the private one", dia, n)
		}
		if len(fb.rutes) < 2 || !slices.Equal(fb.rutes[:2], []string{"/repos/sintetic/alfa", "/repos/sintetic/beta"}) {
			t.Fatalf("day %d: the check did not come first: %v", dia, fb.rutes)
		}
		if f, _ := naixement.LlegeixFonts(data); !slices.Equal(f.NoDisponibles, []string{"sintetic/beta"}) {
			t.Fatalf("day %d: %+v", dia, f)
		}
	}
}

func TestRepoDe(t *testing.T) {
	for in, want := range map[string]string{
		"/repos/a/b": "a/b", "/repos/a/b/issues": "a/b", "/repos/a/b/actions/runs/3": "a/b",
		"/repos/a": "", "/repos/": "", "/user": "", "": "", "/x/repos/a/b": "", "repos/a/b": "",
	} {
		if got := repoDe(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
