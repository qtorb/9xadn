package main

import (
	"context"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/naixement"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

// placaVista is what the motor of the place shows on day d.
func placaVista(t *testing.T, data string, d int) (projectes.Trajectory, vista.Day) {
	t.Helper()
	id, err := xenDe(data)
	if err != nil || id == "" {
		t.Fatalf("%q %v", id, err)
	}
	j, err := files.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	tr, store, _, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	return tr, vista.Build(tr, store, vista.Options{Day: d, Placa: true})
}

// Day one reads every repository chosen, within the budget. Day two is an
// agenda, and what was found on day one is still there, also before the
// cycle, for seven days.
func TestPrimerDiaTots(t *testing.T) {
	const d = 20808
	e, data, fb := placa(t, d)
	if err := naixement.Demana(data, dosRepos, d); err != nil {
		t.Fatal(err)
	}
	if r := sh(t, e, "neix-placa", "--data", data); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	// 1 check and at most 10 reads for each repository: 33 for the 3 of a
	// place, 1,650 for 50 places in one hour, of the 5,000 of the token.
	if n := len(fb.rutes); n > 11*len(dosRepos) {
		t.Fatalf("%d requests: %v", n, fb.rutes)
	}
	_, v := placaVista(t, data, d)
	if v.Mode != projectes.ModeList || *v.Looked != 2 || len(v.Cards) != 2 || v.Cards[0].Date == "" || v.Cards[1].Date == "" {
		t.Fatalf("day one: %+v", v)
	}
	found := v.ToDo
	if found == 0 {
		t.Fatal("the recording has no finding: this test proves nothing")
	}
	if _, v = placaVista(t, data, d+1); v.State != vista.StateFindings || v.ToDo != found || v.Last != v.Findings[0].Date {
		t.Fatalf("day two, before the cycle: %+v", v)
	}
	e2 := at(d+1, nil)
	e2.githubBeta = e.githubBeta
	if r := sh(t, e2, "tick", "--data", data, "--beta"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if _, v = placaVista(t, data, d+1); v.Mode != projectes.ModeAgenda || v.Cycle != 2 || v.ToDo < found || *v.Looked != 1 {
		t.Fatalf("day two: %+v", v)
	}
	last := func(day int) bool {
		_, v := placaVista(t, data, day)
		for _, f := range v.Findings {
			if f.Date == "2026-12-21" {
				return true
			}
		}
		return false
	}
	if !last(d+7) || last(d+8) {
		t.Fatal("a finding of day one waits seven days, and no more")
	}
}

// The runs GitHub makes by itself are not the CI of the project.
func TestPlacaSenseDinamics(t *testing.T) {
	o := &observa{f: fontFunc(func(font.Request) font.Response {
		return font.Response{Body: []byte(`{"workflow_runs":[{"id":1,"path":"dynamic/pages/pages-build-deployment"},{"id":2,"path":".github/workflows/ci.yml"}]}`)}
	}), repos: map[string]bool{}, estat: map[string]bool{}, comprovat: true}
	r, err := o.Get(context.Background(), font.Request{Path: "/repos/a/b/actions/runs"})
	if err != nil || strings.Contains(string(r.Body), "dynamic/") || !strings.Contains(string(r.Body), "ci.yml") {
		t.Fatalf("%s %v", r.Body, err)
	}
}

type fontFunc func(font.Request) font.Response

func (f fontFunc) Get(_ context.Context, r font.Request) (font.Response, error) { return f(r), nil }
