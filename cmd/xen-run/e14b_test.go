package main

// E14b through the command: the draw, resposta and fet. The output never
// says the mode of a day (CTO62).

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/projectes"
)

var proposalLine = regexp.MustCompile(`(?m)^  #(\d+) (\S+) `)

func TestProjectesDraw(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	e.github = noGitHub
	r := sh(t, e, "crea", "--data", data, "--graph", "projectes", "--font", "github:sintetic/alfa", "--font", "github:sintetic/beta")
	id := strings.SplitN(r.out, "\n", 2)[0]
	file := filepath.Join(t.TempDir(), "sorteig.json")
	r = sh(t, e, "sorteig", "--data", data, "--xen", id, "--inici", "2026-12-21", "--out", file)
	if r.code != 0 || strings.Contains(r.out, "agenda") || strings.Contains(r.out, "llista") {
		t.Fatalf("sorteig: %+v", r)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	d, err := projectes.ParseDraw(raw)
	if err != nil || d.XenID != id || d.Start != 20808 {
		t.Fatalf("draw: %+v %v", d, err)
	}
	// Made once: a second draw does not overwrite the first.
	if r := sh(t, e, "sorteig", "--data", data, "--xen", id, "--inici", "2026-12-21", "--out", file); r.code != 1 || !strings.Contains(r.errs, "exists") {
		t.Fatalf("second sorteig: %+v", r)
	}
	if again, _ := os.ReadFile(file); string(again) != string(raw) {
		t.Fatal("the draw changed")
	}
	if r := sh(t, e, "sorteig", "--data", data, "--xen", id, "--inici", "2026-02-30", "--out", filepath.Join(t.TempDir(), "x")); r.code != 2 {
		t.Fatalf("bad date: %+v", r)
	}
	if r := sh(t, e, "sorteig", "--data", data, "--xen", "00000000-0000-4000-8000-000000000000", "--inici", "2026-12-21", "--out", filepath.Join(t.TempDir(), "x")); r.code == 0 {
		t.Fatalf("sorteig of no Xen: %+v", r)
	}
	other := projectes.ModeList
	if d.Modes[0] == projectes.ModeList {
		other = projectes.ModeAgenda
	}
	rec := filepath.Join(vectorV2, "recording-1.json")
	if r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", rec, "--sorteig", file, "--mode", other); r.code != 1 || !strings.Contains(r.errs, "mode_against_draw") {
		t.Fatalf("mode against the draw: %+v", r)
	}
	if r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20822", "--gravacio", rec, "--sorteig", file); r.code != 1 || !strings.Contains(r.errs, "outside_draw") {
		t.Fatalf("outside the draw: %+v", r)
	}
	if r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", rec, "--sorteig", filepath.Join(vectorV2, "recording-1.json")); r.code != 1 || !strings.Contains(r.errs, "bad_draw") {
		t.Fatalf("a recording as draw: %+v", r)
	}
	r = sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", rec, "--sorteig", file)
	if r.code != 0 || !strings.HasPrefix(r.out, "cicle 1: ") || strings.Contains(r.out, "agenda") || strings.Contains(r.out, "llista") {
		t.Fatalf("cycle by the draw: %+v", r)
	}
	if r := sh(t, e, "verify", "--data", data, "--xen", id, "--sorteig", file); r.code != 0 || !strings.Contains(r.out, "1 cicles") {
		t.Fatalf("verify with the draw: %+v", r)
	}
	// Another draw for the same Xen, with the other mode on day 1, does not match.
	var seed uint64
	for seed = 1; projectes.NewDraw(id, 20808, seed).Modes[0] == d.Modes[0]; seed++ {
	}
	wrong := filepath.Join(t.TempDir(), "sorteig.json")
	wrongRaw := projectes.EncodeDraw(projectes.NewDraw(id, 20808, seed))
	if err := os.WriteFile(wrong, wrongRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wrong+".sha256", projectes.EncodeDigest(wrongRaw, "sorteig.json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := sh(t, e, "verify", "--data", data, "--xen", id, "--sorteig", wrong); r.code != 1 || !strings.Contains(r.errs, "verify_mismatch") {
		t.Fatalf("verify with another draw: %+v", r)
	}
}

func TestProjectesAnswer(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	e.github = noGitHub
	r := sh(t, e, "crea", "--data", data, "--graph", "projectes", "--font", "github:sintetic/alfa", "--font", "github:sintetic/beta")
	id := strings.SplitN(r.out, "\n", 2)[0]
	r = sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", filepath.Join(vectorV2, "recording-1.json"), "--mode", "llista")
	if r.code != 0 {
		t.Fatalf("cycle: %+v", r)
	}
	seq := map[string]string{}
	for _, m := range proposalLine.FindAllStringSubmatch(r.out, -1) {
		seq[m[2]] = m[1]
	}
	issue, task := seq["ci_vermell/1"], seq["alerta_dependencia/1"]
	if issue == "" || task == "" {
		t.Fatalf("proposals: %q", r.out)
	}
	for _, bad := range [][]string{
		{"resposta", "--data", data, "--xen", id, "--resposta", "si"},
		{"fet", "--data", data, "--xen", id},
		{"resposta", "--data", data, "--xen", id, "--proposta", issue, "x"},
	} {
		if r := sh(t, e, bad...); r.code != 2 {
			t.Errorf("%v: %+v", bad, r)
		}
	}
	if r := sh(t, e, "resposta", "--data", data, "--xen", id, "--proposta", issue, "--resposta", "potser"); r.code != 1 || !strings.Contains(r.errs, "bad_answer") {
		t.Fatalf("bad answer: %+v", r)
	}
	if r := sh(t, e, "resposta", "--data", data, "--xen", id, "--proposta", "1", "--resposta", "si"); r.code != 1 || !strings.Contains(r.errs, "no_proposal") {
		t.Fatalf("answer to the mode event: %+v", r)
	}
	for _, p := range []string{issue, task} {
		if r := sh(t, e, "resposta", "--data", data, "--xen", id, "--proposta", p, "--resposta", "si"); r.code != 0 || !strings.Contains(r.out, "#"+p) {
			t.Fatalf("resposta %s: %+v", p, r)
		}
	}
	if r := sh(t, e, "resposta", "--data", data, "--xen", id, "--proposta", issue, "--resposta", "soroll"); r.code != 1 || !strings.Contains(r.errs, "no_proposal") {
		t.Fatalf("second answer: %+v", r)
	}
	// An issue proposal is not marked by hand: a cycle finds its marker.
	if r := sh(t, e, "fet", "--data", data, "--xen", id, "--proposta", issue); r.code != 1 || !strings.Contains(r.errs, "no_proposal") {
		t.Fatalf("fet on an issue: %+v", r)
	}
	if r := sh(t, e, "fet", "--data", data, "--xen", id, "--proposta", task); r.code != 0 {
		t.Fatalf("fet: %+v", r)
	}
	if r := sh(t, e, "fet", "--data", data, "--xen", id, "--proposta", task); r.code != 1 || !strings.Contains(r.errs, "no_proposal") {
		t.Fatalf("second fet: %+v", r)
	}
	if r := sh(t, e, "verify", "--data", data, "--xen", id); r.code != 0 || !strings.Contains(r.out, "1 accions") {
		t.Fatalf("verify: %+v", r)
	}
	r = sh(t, e, "show", "--data", data, "--xen", id)
	if r.code != 0 || !strings.Contains(r.out, "resposta si a #"+issue) || !strings.Contains(r.out, "accio: #"+task+" fet") {
		t.Fatalf("show: %+v", r)
	}
}
