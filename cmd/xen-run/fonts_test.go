package main

// E25 (doc 30) through the command: fonts, the sources in force in tick,
// identitat with a copy from before, the .9x and the dates of the validation.
// SYNTHETIC repositories and the recordings of the vector v2, untouched.

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		t.Fatal(err)
	}
}

func treeBytes(t *testing.T, dir string) []byte {
	t.Helper()
	var out []byte
	files := tree(t, dir)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		out = append(append(out, name...), files[name]...)
	}
	return out
}

func TestFontsCommand(t *testing.T) {
	const frase = "frase sintètica de l'encàrrec 25\n"
	const yes, no = "conté l'altre registre com a prefix exacte: sí\n", "conté l'altre registre com a prefix exacte: no\n"
	data := t.TempDir()
	rec, err := os.ReadFile(filepath.Join(vectorV2, "recording-1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var calls [][]string
	e := at(20808, nil)
	e.github = func(repos []string) (font.Font, error) {
		calls = append(calls, repos)
		f, _, err := font.Load(rec)
		return f, err
	}
	run := func(e env, stdin string, args ...string) result {
		t.Helper()
		e.stdin = strings.NewReader(stdin)
		return sh(t, e, args...)
	}
	ok := func(r result) string {
		t.Helper()
		if r.code != 0 {
			t.Fatalf("exit %d: %s%s", r.code, r.out, r.errs)
		}
		return r.out
	}
	ident := func(dir, id string, extra ...string) ([]string, string, int) {
		t.Helper()
		stdin := ""
		if len(extra) > 0 && strings.HasSuffix(extra[len(extra)-1], ".9x") {
			stdin = frase
		}
		r := run(e, stdin, append([]string{"identitat", "--data", dir, "--xen", id}, extra...)...)
		g := identitatOut.FindStringSubmatch(r.out)
		if g == nil {
			t.Fatalf("identitat: %+v", r)
		}
		return g[1:], r.out[len(g[0]):], r.code
	}
	id := strings.SplitN(ok(run(e, "", "crea", "--data", data, "--graph", "projectes", "--font", "github:sintetic/alfa", "--font", "github:sintetic/beta")), "\n", 2)[0]
	fonts := func(e env, list ...string) result {
		t.Helper()
		args := []string{"fonts", "--data", data, "--xen", id}
		for _, s := range list {
			args = append(args, "--font", s)
		}
		return run(e, "", args...)
	}
	if r := fonts(e, "github:sintetic/gamma"); r.code != 1 || !strings.Contains(r.errs, "registre_buit") {
		t.Fatalf("fonts on an empty register: %+v", r)
	}
	r := ok(run(e, "", "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", filepath.Join(vectorV2, "recording-1.json"), "--mode", "llista"))
	if !strings.Contains(r, "3 propostes") {
		t.Fatalf("cycle 1: %s", r)
	}
	ok(run(e, "", "verify", "--data", data, "--xen", id)) // F1, before

	// Copies from before the change, and a fork of the register.
	keep := t.TempDir()
	oldJSON, old9x, fork := filepath.Join(keep, "abans.json"), filepath.Join(keep, "abans.9x"), filepath.Join(keep, "fork")
	raw, _ := os.ReadFile(filepath.Join(data, id, "trajectory.json"))
	if err := os.WriteFile(oldJSON, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	ok(run(e, frase, "exporta", "--data", data, "--xen", id, "--out", old9x))
	copyTree(t, data, fork)
	ok(run(e, "", "pause", "--data", fork, "--xen", id, "--day", "20808"))
	before, _, _ := ident(data, id)

	// The command line of fonts is --data, --xen and --font, and nothing else.
	for _, bad := range [][]string{
		{"fonts", "--data", data, "--xen", id},
		{"fonts", "--data", data, "--font", "github:sintetic/beta"},
		{"fonts", "--data", data, "--xen", id, "--font", "github:sintetic/beta", "--day", "20808"},
		{"fonts", "--data", data, "--xen", id, "--font", "github:sintetic/beta", "--sorteig", "x.json"},
		{"fonts", "--data", data, "--xen", id, "--font", "github:sintetic/beta", "--mode", "llista"},
		{"fonts", "--data", data, "--xen", id, "--font", "github:sintetic/beta", "--force"},
		{"fonts", "--data", data, "--xen", id, "--font", "github:sintetic/beta", "extra"},
	} {
		if r := run(e, "", bad...); r.code != 2 {
			t.Errorf("%v: %+v", bad[3:], r)
		}
	}
	if r := fonts(e, "gitlab:a/b"); r.code != 1 || !strings.Contains(r.errs, "bad_font") {
		t.Errorf("gitlab: %+v", r)
	}
	// F1: two come in and one leaves. No source is read.
	calls = nil
	r = ok(fonts(e, "github:sintetic/beta", "github:Sintetic/Gamma", "github:sintetic/delta"))
	if r != "fonts abans: github:sintetic/alfa github:sintetic/beta\nfonts després: github:sintetic/beta github:sintetic/delta github:sintetic/gamma\n" || calls != nil {
		t.Fatalf("fonts: %q, sources asked: %v", r, calls)
	}
	was := treeBytes(t, data)
	if r := ok(fonts(e, "github:sintetic/gamma", "github:sintetic/delta", "github:sintetic/beta")); !strings.Contains(r, "les mateixes; no s'ha escrit res") || !bytes.Equal(was, treeBytes(t, data)) {
		t.Fatalf("the same list: %q", r)
	}
	ok(run(e, "", "verify", "--data", data, "--xen", id)) // F1, after
	if r := ok(run(e, "", "show", "--data", data, "--xen", id)); !strings.Contains(r, " fonts: github:sintetic/beta github:sintetic/delta github:sintetic/gamma\n") {
		t.Errorf("show: %s", r)
	}

	// F6: the header hash is the same, and the copies from before are still a
	// prefix; the fork is not.
	after, _, _ := ident(data, id)
	if after[1] != before[1] || after[2] == before[2] {
		t.Fatalf("identitat: %v, was %v", after, before)
	}
	for _, old := range []string{oldJSON, old9x} {
		if _, rest, c := ident(data, id, "--conte", old); rest != yes || c != 0 {
			t.Errorf("F6: --conte %s: %q %d", filepath.Base(old), rest, c)
		}
	}
	if _, rest, c := ident(data, id, "--conte", filepath.Join(fork, id, "trajectory.json")); rest != no || c != 1 {
		t.Errorf("F6: --conte of a fork: %q %d", rest, c)
	}
	// A copy that claims an anchor the register added later is not a prefix:
	// the same events as before, with the anchors of now.
	var now, then projectes.Trajectory
	raw, _ = os.ReadFile(filepath.Join(data, id, "trajectory.json"))
	if now, _, err = projectes.Parse(raw, nil); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(oldJSON)
	if then, _, err = projectes.Parse(raw, nil); err != nil {
		t.Fatal(err)
	}
	if !holds(now, then) {
		t.Fatal("holds refuses the copy from before")
	}
	forged := then
	forged.Anchors = now.Anchors[:3]
	later := now
	later.Anchors = append(append([]projectes.Anchor{}, now.Anchors[:2]...), projectes.Anchor{Seq: then.Events[len(then.Events)-1].Seq, ID: "gh:sintetic/delta", Text: "sintetic/delta", By: "person"})
	swapped := now
	swapped.Anchors = []projectes.Anchor{now.Anchors[1], now.Anchors[0], now.Anchors[2], now.Anchors[3]}
	other := then
	other.Sources = []string{"github:sintetic/alfa"}
	for name, pair := range map[string][2]projectes.Trajectory{
		"copy with a later anchor":     {then, forged},
		"anchor not after the copy":    {later, then},
		"anchors in another order":     {swapped, then},
		"another header":               {now, other},
		"the other way round (longer)": {then, now},
	} {
		if holds(pair[0], pair[1]) {
			t.Errorf("holds accepts: %s", name)
		}
	}

	// F3: an old proposal of the repo that left is answered.
	shown := ok(run(e, "", "show", "--data", data, "--xen", id))
	ref := ""
	for _, line := range strings.Split(shown, "\n") {
		if f := strings.Fields(line); len(f) > 2 && strings.HasPrefix(f[2], "gh:sintetic/alfa/") && strings.HasPrefix(f[0], "#") {
			ref = strings.TrimPrefix(f[0], "#")
			break
		}
	}
	ok(run(e, "", "resposta", "--data", data, "--xen", id, "--proposta", ref, "--resposta", "soroll"))
	ok(run(e, "", "verify", "--data", data, "--xen", id))

	// F5 and F2: tick with the service list of before is refused before any
	// request; with the new one it asks for the three repos in force.
	next := at(20809, nil)
	next.github = e.github
	calls = nil
	if r := run(next, "", "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:sintetic/beta", "--mode", "llista"); r.code != 1 || !strings.Contains(r.errs, "font_no_permesa") || calls != nil {
		t.Fatalf("F5: %+v, sources asked: %v", r, calls)
	}
	allow := []string{"--permet", "github:sintetic/beta", "--permet", "github:sintetic/gamma", "--permet", "github:sintetic/delta"}
	ok(run(next, "", append([]string{"tick", "--data", data, "--xen", id, "--mode", "llista"}, allow...)...))
	if len(calls) != 1 || strings.Join(calls[0], " ") != "sintetic/beta sintetic/delta sintetic/gamma" {
		t.Fatalf("F2: tick asked for %v", calls)
	}
	// One more --permet than sources is fine: it is opened before and closed after.
	third := at(20810, nil)
	third.github = e.github
	ok(run(third, "", append([]string{"tick", "--data", data, "--xen", id, "--mode", "agenda", "--permet", "github:sintetic/alfa"}, allow...)...))
	ok(run(third, "", "verify", "--data", data, "--xen", id)) // F1, after a cycle in each mode

	// F8: a .9x exported after the change is imported in an empty folder with
	// the same hash, and verifies there.
	new9x, b := filepath.Join(keep, "despres.9x"), filepath.Join(keep, "importat")
	here, _, _ := ident(data, id)
	ok(run(third, frase, "exporta", "--data", data, "--xen", id, "--out", new9x))
	if r := ok(run(third, frase, "importa", "--data", b, "--in", new9x)); !strings.Contains(r, here[2]) {
		t.Fatalf("F8: importa: %s", r)
	}
	there, _, _ := ident(b, id)
	if strings.Join(there, " ") != strings.Join(here, " ") || !equalTrees(tree(t, data), tree(t, b)) {
		t.Fatalf("F8: %v, was %v", there, here)
	}
	ok(run(third, "", "verify", "--data", b, "--xen", id))
	if _, rest, _ := ident(b, id, "--conte", old9x); rest != yes {
		t.Errorf("F8: the imported register does not hold the copy from before: %q", rest)
	}

	// F4: the days of the validation. 29/12 works; from 30/12 to 12/1 it is
	// refused whatever the command line, and nothing changes; 13/1 works.
	lists := [][]string{{"github:sintetic/beta"}, {"github:sintetic/beta", "github:sintetic/gamma"}}
	if r := fonts(at(app.FreezeFirst-1, nil), lists[0]...); r.code != 0 {
		t.Fatalf("F4, 29/12: %+v", r)
	}
	was = treeBytes(t, data)
	t.Setenv("XEN_FONTS", "1")
	t.Setenv("XEN_SORTEIG", "cap")
	for _, day := range []int{app.FreezeFirst, app.FreezeFirst + 7, app.FreezeLast} {
		in := at(day, nil)
		for _, list := range lists {
			if r := fonts(in, list...); r.code != 1 || !strings.Contains(r.errs, "fonts_congelades") {
				t.Fatalf("F4, %s, %v: %+v", projectes.Date(day), list, r)
			}
		}
		for _, extra := range [][]string{{"--day", "20816"}, {"--sorteig", "x.json"}, {"--mode", "llista"}, {"--force"}, {"--empremta", "x"}, {"--permet", "github:sintetic/beta"}} {
			args := append([]string{"fonts", "--data", data, "--xen", id, "--font", "github:sintetic/delta"}, extra...)
			if r := run(in, "", args...); r.code == 0 {
				t.Fatalf("F4, %s, %v: %+v", projectes.Date(day), extra, r)
			}
		}
	}
	if !bytes.Equal(was, treeBytes(t, data)) {
		t.Fatal("F4: a refused fonts changed the register")
	}
	if r := fonts(at(app.FreezeLast+1, nil), lists[1]...); r.code != 0 {
		t.Fatalf("F4, 13/1: %+v", r)
	}
	ok(run(at(app.FreezeLast+1, nil), "", "verify", "--data", data, "--xen", id))
}

// F4, second fence: a fonts event written by another program within the 14
// days of the draw fails verify --sorteig.
func TestFontsInsideDraw(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	e.github = noGitHub
	id, draw, d := newDraw(t, e, data)
	rec := filepath.Join(vectorV2, "recording-1.json")
	if r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", rec, "--sorteig", draw); r.code != 0 {
		t.Fatalf("cycle: %+v", r)
	}
	if r := sh(t, e, "verify", "--data", data, "--xen", id, "--sorteig", draw); r.code != 0 {
		t.Fatalf("verify before: %+v", r)
	}
	// By hand, through the journal: the command would refuse the real dates.
	j, err := files.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	tr, _, version, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	ev := projectes.Event{Seq: len(tr.Events) + 1, Day: d.Start + 1, Kind: projectes.KindSources, Sources: []string{"github:sintetic/alfa", "github:sintetic/gamma"}}
	if _, err := j.AppendV2(id, version, []projectes.Event{ev}, nil); err != nil {
		t.Fatal(err)
	}
	j.Close()
	r := sh(t, e, "verify", "--data", data, "--xen", id, "--sorteig", draw)
	if r.code != 1 || !strings.Contains(r.errs, "verify_mismatch") || !strings.Contains(r.errs, "fonts dins dels 14 dies") {
		t.Fatalf("verify --sorteig with a fonts inside the draw: %+v", r)
	}
	// The register itself is well formed: without the draw, verify passes.
	if r := sh(t, e, "verify", "--data", data, "--xen", id); r.code != 0 {
		t.Fatalf("verify without the draw: %+v", r)
	}
}

// The service file of the Xen #1 (deploy/xen-v2.conf): both tick lines, the
// one in force and the one of the draw, allow the same three sources, and
// xen-run takes the command line as it is written.
func TestServiceFile(t *testing.T) {
	raw, err := os.ReadFile("../../deploy/xen-v2.conf")
	if err != nil {
		t.Fatal(err)
	}
	want := "github:qtorb/9xadn github:qtorb/masover-lab github:qtorb/rosmarops"
	lines, active := 0, 0
	for _, line := range strings.Split(string(raw), "\n") {
		cmd, ok := strings.CutPrefix(strings.TrimPrefix(line, "# "), "ExecStart=/usr/local/bin/xen-run ")
		if !ok {
			continue
		}
		lines++
		if !strings.HasPrefix(line, "#") {
			active++
		}
		args := strings.Fields(cmd)
		var allow []string
		for i, a := range args {
			if a == "--permet" {
				allow = append(allow, args[i+1])
			}
		}
		if strings.Join(allow, " ") != want {
			t.Errorf("--permet of %q: %v", line, allow)
		}
		// With an empty data folder the command line is read whole and the
		// Xen is not found: a wrong flag would be a usage error (2) instead.
		for i, a := range args {
			switch a {
			case "${XEN_DATA}":
				args[i] = t.TempDir()
			case "${XEN_ID}":
				args[i] = "00000000-0000-4000-8000-000000000001"
			}
		}
		e := at(20808, nil)
		e.github = noGitHub
		if r := sh(t, e, args...); r.code != 1 || strings.Contains(r.errs, "usage") {
			t.Errorf("%q: %+v", line, r)
		}
	}
	if lines != 2 || active != 1 {
		t.Fatalf("%d tick lines, %d in force", lines, active)
	}
}
