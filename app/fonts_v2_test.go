package app_test

// E25 (doc 30): the sources of a Xen change with one fonts event. SYNTHETIC
// repositories only; the vector v2 is not touched.

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// asked is a source that keeps the path of every request.
type asked struct {
	src   font.Font
	paths []string
}

func (a *asked) Get(c context.Context, q font.Request) (font.Response, error) {
	a.paths = append(a.paths, q.Path)
	return a.src.Get(c, q)
}

func (a *asked) repos() []string {
	seen := map[string]bool{}
	for _, p := range a.paths {
		parts := strings.Split(strings.TrimPrefix(p, "/repos/"), "/")
		seen[parts[0]+"/"+parts[1]] = true
	}
	return slices.Sorted(maps.Keys(seen))
}

// four is the world of day d+after with four repos: gamma is a copy of alfa
// (it has findings) and delta one of beta (quiet).
func four(t testing.TB, d, after int) synth {
	w := world(t, d, after)
	out := maps.Clone(w)
	maps.Copy(out, rename(t, w, "sintetic/alfa", "sintetic/gamma"))
	maps.Copy(out, rename(t, w, "sintetic/beta", "sintetic/delta"))
	return out
}

func verified(t *testing.T, j app.JournalV2, id, when string) {
	t.Helper()
	if _, err := app.VerificarV2(j, id); err != nil {
		t.Fatalf("verify %s: %v", when, err)
	}
}

// F1, F2, F3 and F7: from two sources to three (two come in, one leaves).
func TestFontsChange(t *testing.T) {
	j, id, dir := newProjectes(t, "github:sintetic/alfa", "github:sintetic/beta")
	// An empty register is not changed: its anchors would look like crea's.
	if _, _, _, err := app.CanviarFontsV2(j, today(day0), id, []string{"github:sintetic/gamma"}); !errors.Is(err, app.ErrNoCycleYet) {
		t.Fatalf("fonts on an empty register: %v", err)
	}
	res, err := app.CicleLlista(ctx, j, world(t, day0), today(day0), id)
	if err != nil || len(res.Proposals) != 3 {
		t.Fatalf("cycle 1: %+v %v", res, err)
	}
	verified(t, j, id, "before")
	for _, bad := range [][]string{nil, {"gitlab:a/b"}, {"github:a/b", "github:a"}, make([]string, 21)} {
		if _, _, _, err := app.CanviarFontsV2(j, today(day0), id, bad); !errors.Is(err, app.ErrNoSources) {
			t.Errorf("fonts %v: %v", bad, err)
		}
	}
	// The same list, in another order and case: nothing is written.
	was := dump(t, dir)
	before, after, changed, err := app.CanviarFontsV2(j, today(day0), id, []string{"github:Sintetic/Beta", "github:sintetic/alfa"})
	if err != nil || changed || !slices.Equal(before, after) || !bytes.Equal(was, dump(t, dir)) {
		t.Fatalf("same list: %v %v %v %v", before, after, changed, err)
	}
	// Two come in and one leaves, without reading any source.
	want := []string{"github:sintetic/beta", "github:sintetic/delta", "github:sintetic/gamma"}
	before, after, changed, err = app.CanviarFontsV2(j, today(day0), id, []string{"github:sintetic/gamma", "github:Sintetic/Delta", "github:sintetic/beta", "github:sintetic/beta"})
	if err != nil || !changed || !slices.Equal(before, []string{"github:sintetic/alfa", "github:sintetic/beta"}) || !slices.Equal(after, want) {
		t.Fatalf("fonts: %v %v %v %v", before, after, changed, err)
	}
	tr, store, _, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	ev := tr.Events[len(tr.Events)-1]
	if ev.Kind != projectes.KindSources || ev.Cycle != 0 || !slices.Equal(ev.Sources, want) {
		t.Fatalf("event %+v", ev)
	}
	// The header keeps the sources of crea; each new repo has its anchor,
	// with the seq of the event, and the one that left keeps its own.
	wantAnchors := []projectes.Anchor{
		{Seq: 1, ID: "gh:sintetic/alfa", Text: "sintetic/alfa", By: "person"},
		{Seq: 1, ID: "gh:sintetic/beta", Text: "sintetic/beta", By: "person"},
		{Seq: ev.Seq, ID: "gh:sintetic/delta", Text: "sintetic/delta", By: "person"},
		{Seq: ev.Seq, ID: "gh:sintetic/gamma", Text: "sintetic/gamma", By: "person"},
	}
	if !slices.Equal(tr.Sources, []string{"github:sintetic/alfa", "github:sintetic/beta"}) || !slices.Equal(tr.Anchors, wantAnchors) {
		t.Fatalf("header: %v %+v", tr.Sources, tr.Anchors)
	}
	if s, err := projectes.Validate(tr, store); err != nil || !slices.Equal(s.Sources, want) {
		t.Fatalf("state: %v %v", s.Sources, err)
	}
	verified(t, j, id, "after fonts")

	// F3: an old proposal of the repo that left is still answered and done.
	alert := res.Proposals[1]
	if projectes.RepoOf(alert.Node) != "gh:sintetic/alfa" || alert.Template != projectes.TemplateTask {
		t.Fatalf("proposal %+v", alert)
	}
	if err := app.RespondreV2(j, today(day0), id, alert.Seq, "si"); err != nil {
		t.Fatal(err)
	}
	if err := app.FetV2(j, today(day0), id, alert.Seq); err != nil {
		t.Fatal(err)
	}
	if err := app.RespondreV2(j, today(day0), id, res.Proposals[0].Seq, "soroll"); err != nil {
		t.Fatal(err)
	}
	verified(t, j, id, "after the answers")

	// F2: the next cycles never ask the repo that left; llista reads the three.
	src := &asked{src: four(t, day0, 1)}
	r2, err := app.CicleProjectes(ctx, j, src, today(day0+1), id, projectes.ModeList)
	if err != nil || r2.Skipped {
		t.Fatalf("llista: %+v %v", r2, err)
	}
	if got := src.repos(); !slices.Equal(got, []string{"sintetic/beta", "sintetic/delta", "sintetic/gamma"}) {
		t.Fatalf("llista asked %v", got)
	}
	found := false
	for _, p := range r2.Proposals {
		if projectes.RepoOf(p.Node) == "gh:sintetic/alfa" {
			t.Fatalf("proposal of the repo that left: %+v", p)
		}
		found = found || projectes.RepoOf(p.Node) == "gh:sintetic/gamma"
	}
	if !found {
		t.Fatalf("no proposal of the new repo: %+v", r2.Proposals)
	}
	verified(t, j, id, "after llista")
	src = &asked{src: four(t, day0, 2)}
	r3, err := app.CicleProjectes(ctx, j, src, today(day0+2), id, projectes.ModeAgenda)
	if err != nil || r3.Skipped || len(src.paths) == 0 {
		t.Fatalf("agenda: %+v %v", r3, err)
	}
	if slices.Contains(src.repos(), "sintetic/alfa") {
		t.Fatalf("agenda asked %v", src.repos())
	}
	// The agenda starts at a repo in force, and the day after at another one:
	// the repo whose last agenda cycle is the oldest goes first (never is
	// oldest), so a new repo waits for no one that already had its turn.
	tr, _, _, _ = j.LoadV2(id)
	first := projectes.AgendaAnchor(tr, slices.IndexFunc(tr.Events, func(e projectes.Event) bool { return e.Cycle == r3.Cycle }))
	src = &asked{src: four(t, day0, 3)}
	r4, err := app.CicleProjectes(ctx, j, src, today(day0+3), id, projectes.ModeAgenda)
	if err != nil || r4.Skipped || slices.Contains(src.repos(), "sintetic/alfa") {
		t.Fatalf("agenda 2: %+v %v %v", r4, err, src.repos())
	}
	tr, _, _, _ = j.LoadV2(id)
	second := projectes.AgendaAnchor(tr, slices.IndexFunc(tr.Events, func(e projectes.Event) bool { return e.Cycle == r4.Cycle }))
	inForce := []string{"gh:sintetic/beta", "gh:sintetic/delta", "gh:sintetic/gamma"}
	if !slices.Contains(inForce, first) || !slices.Contains(inForce, second) || first == second {
		t.Fatalf("agenda started at %s and then at %s", first, second)
	}
	verified(t, j, id, "after agenda")

	// F7: a repo that leaves and comes back gets no second anchor.
	for _, list := range [][]string{
		{"github:sintetic/alfa", "github:sintetic/beta", "github:sintetic/delta"}, // alfa back, gamma out
		{"github:sintetic/alfa", "github:sintetic/gamma"},                         // gamma back
		{"github:sintetic/alfa", "github:sintetic/beta"},                          // as crea made it
	} {
		if _, _, changed, err := app.CanviarFontsV2(j, today(day0+3), id, list); err != nil || !changed {
			t.Fatalf("fonts %v: %v %v", list, changed, err)
		}
		tr, _, _, err := j.LoadV2(id)
		if err != nil || !slices.Equal(tr.Anchors, wantAnchors) {
			t.Fatalf("anchors after %v: %+v %v", list, tr.Anchors, err)
		}
	}
	verified(t, j, id, "after leaving and coming back")
}

// F4: within the days of the validation fonts is always refused and the
// register stays the same, byte for byte.
func TestFontsFrozen(t *testing.T) {
	if projectes.Date(app.FreezeFirst) != "2026-12-30T00:00:00Z" || projectes.Date(app.FreezeLast) != "2027-01-12T00:00:00Z" {
		t.Fatalf("freeze %s to %s", projectes.Date(app.FreezeFirst), projectes.Date(app.FreezeLast))
	}
	j, id, dir := newProjectes(t, "github:sintetic/alfa", "github:sintetic/beta")
	// A paused Xen changes its sources too.
	if err := app.PausarV2(j, today(day0), id); err != nil {
		t.Fatal(err)
	}
	lists := [][]string{{"github:sintetic/alfa"}, {"github:sintetic/alfa", "github:sintetic/gamma"}}
	n := 0
	change := func(day int) error {
		n++
		_, _, _, err := app.CanviarFontsV2(j, today(day), id, lists[n%2])
		return err
	}
	if err := change(app.FreezeFirst - 1); err != nil {
		t.Fatalf("29/12: %v", err)
	}
	was := dump(t, dir)
	for day := app.FreezeFirst; day <= app.FreezeLast; day++ {
		if err := change(day); !errors.Is(err, app.ErrSourcesFrozen) {
			t.Fatalf("%s: %v", projectes.Date(day), err)
		}
		// The same list is refused too: the answer does not say what is there.
		if _, _, _, err := app.CanviarFontsV2(j, today(day), id, lists[(n+1)%2]); !errors.Is(err, app.ErrSourcesFrozen) {
			t.Fatalf("%s, same list: %v", projectes.Date(day), err)
		}
	}
	if !bytes.Equal(was, dump(t, dir)) {
		t.Fatal("a refused fonts changed the register")
	}
	if err := change(app.FreezeLast + 1); err != nil {
		t.Fatalf("13/1: %v", err)
	}

	// A clock set back does not open the door: the event would carry the last
	// day of the register, which is within the validation.
	j2, id2, dir2 := newProjectes(t, "github:sintetic/alfa", "github:sintetic/beta")
	if err := app.PausarV2(j2, today(app.FreezeFirst), id2); err != nil {
		t.Fatal(err)
	}
	was = dump(t, dir2)
	if _, _, _, err := app.CanviarFontsV2(j2, today(app.FreezeFirst-1), id2, lists[0]); !errors.Is(err, app.ErrSourcesFrozen) {
		t.Fatalf("clock set back: %v", err)
	}
	// Nor a register that already went past it, with the clock inside.
	j3, id3, dir3 := newProjectes(t, "github:sintetic/alfa", "github:sintetic/beta")
	if err := app.PausarV2(j3, today(app.FreezeLast+1), id3); err != nil {
		t.Fatal(err)
	}
	was3 := dump(t, dir3)
	if _, _, _, err := app.CanviarFontsV2(j3, today(app.FreezeLast), id3, lists[0]); !errors.Is(err, app.ErrSourcesFrozen) {
		t.Fatalf("clock inside, register after: %v", err)
	}
	if !bytes.Equal(was, dump(t, dir2)) || !bytes.Equal(was3, dump(t, dir3)) {
		t.Fatal("a refused fonts changed the register")
	}
}
