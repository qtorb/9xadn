package main

// E14a through the command, with the SYNTHETIC recordings of the vector v2.

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/font"
)

var creaV2Out = regexp.MustCompile(`^([0-9a-f-]{36})\nADN a l'atzar: (?:\d+ ){8}\d+ · 2 fonts: github:sintetic/alfa github:sintetic/beta\n$`)

const vectorV2 = "../../app/testdata/trajectory-v2"

// noGitHub is a source that must not be used.
func noGitHub([]string) (font.Font, error) { return nil, errors.New("no network in tests") }

func TestProjectesCommands(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	e.github = noGitHub
	r := sh(t, e, "crea", "--data", data, "--graph", "projectes", "--font", "github:sintetic/beta", "--font", "github:Sintetic/alfa")
	m := creaV2Out.FindStringSubmatch(r.out)
	if r.code != 0 || m == nil {
		t.Fatalf("crea: %+v", r)
	}
	id := m[1]
	// A folder holds one Xen.
	if r := sh(t, e, "crea", "--data", data, "--graph", "projectes", "--font", "github:sintetic/alfa"); r.code != 1 || !strings.Contains(r.errs, "exists") {
		t.Fatalf("second crea: %+v", r)
	}
	for _, bad := range [][]string{
		{"crea", "--data", t.TempDir(), "--graph", "wikidata", "--font", "github:a/b"},
		{"crea", "--data", t.TempDir(), "--graph", "projectes"},
		{"crea", "--data", t.TempDir(), "--graph", "projectes", "--font", "github:a/b", "--name", "x"},
		{"cycle", "--data", data, "--xen", id, "--gravacio", "x.json", "--mode", "llista"},
		{"cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", "x.json"},
		{"tick", "--data", data, "--xen", id, "--mode", "llista"},
		{"tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa"},
	} {
		if r := sh(t, e, bad...); r.code != 2 {
			t.Errorf("%v: %+v", bad, r)
		}
	}
	if r := sh(t, e, "crea", "--data", t.TempDir(), "--graph", "projectes", "--font", "gitlab:a/b"); r.code != 1 || !strings.Contains(r.errs, "bad_font") {
		t.Errorf("gitlab: %+v", r)
	}
	r = sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", filepath.Join(vectorV2, "recording-1.json"), "--mode", "llista")
	if r.code != 0 || !strings.HasPrefix(r.out, "cicle 1: 14 peticions, 1 fallides, 3 propostes\n") || !strings.Contains(r.out, "ci_vermell/1 gh:sintetic/alfa/run/20 · xen-proposta: ") {
		t.Fatalf("cycle: %+v", r)
	}
	if r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", filepath.Join(vectorV2, "recording-1.json"), "--mode", "llista"); r.code != 0 || !strings.Contains(r.out, "ja fet") {
		t.Fatalf("cycle again: %+v", r)
	}
	if r := sh(t, e, "verify", "--data", data, "--xen", id); r.code != 0 || !strings.Contains(r.out, "1 cicles") || !strings.Contains(r.out, "3 propostes") {
		t.Fatalf("verify: %+v", r)
	}
	r = sh(t, e, "show", "--data", data, "--xen", id)
	if r.code != 0 || !strings.Contains(r.out, "graf projectes") || strings.Contains(r.out, "llista") || !strings.Contains(r.out, "font_fallida gh:sintetic/beta no_gravat") {
		t.Fatalf("show: %+v", r)
	}
	for _, text := range []string{"PR sintètica", "Issue sintètica", "parser.go", "paquet-sintetic"} {
		if strings.Contains(r.out, text) {
			t.Errorf("show prints %q", text)
		}
	}
	// Commands of v1 refuse a journal v2 by name.
	if r := sh(t, e, "feedback", "--data", data, "--xen", id, "--troballa", "2", "--resposta", "segueix"); r.code != 1 || !strings.Contains(r.errs, "journal_v2") {
		t.Errorf("feedback: %+v", r)
	}
	// tick reads the source of env: here it fails before any cycle.
	if r := sh(t, e, "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--mode", "llista"); r.code != 1 || !strings.Contains(r.errs, "font_no_permesa") {
		t.Errorf("tick outside --permet: %+v", r)
	}
	if r := sh(t, e, "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:Sintetic/Beta", "--mode", "llista"); r.code != 1 || !strings.Contains(r.errs, "font_unavailable") {
		t.Errorf("tick: %+v", r)
	}
}

// tick with a source: the recording stands in for api.github.com.
func TestProjectesTick(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	raw, err := os.ReadFile(filepath.Join(vectorV2, "recording-1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	e.github = func(repos []string) (font.Font, error) {
		asked = repos
		f, _, err := font.Load(raw)
		return f, err
	}
	r := sh(t, e, "crea", "--data", data, "--graph", "projectes", "--font", "github:sintetic/alfa", "--font", "github:sintetic/beta")
	id := strings.SplitN(r.out, "\n", 2)[0]
	e.anonymous = func() bool { return true }
	r = sh(t, e, "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:sintetic/beta", "--mode", "llista")
	if r.code != 0 || !strings.Contains(r.out, "3 propostes") || strings.Join(asked, " ") != "sintetic/alfa sintetic/beta" {
		t.Fatalf("tick: %+v %v", r, asked)
	}
	if !strings.Contains(r.errs, "sense_token") {
		t.Fatalf("tick without token did not say so: %q", r.errs)
	}
	var out bytes.Buffer
	if c := runWith(context.Background(), []string{"tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:sintetic/beta", "--mode", "llista"}, &out, &out, e); c != 0 || !strings.Contains(out.String(), "ja fet") {
		t.Fatalf("tick again: %d %q", c, out.String())
	}
}

// A Xen over projects moves with a .9x like a v1 one (E17): the same bytes,
// and it continues with the same cycle on the other machine.
func TestProjectesMigrate(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	out := must(t, proc(t, "crea", "--data", a, "--graph", "projectes", "--font", "github:sintetic/alfa", "--font", "github:sintetic/beta"))
	id := strings.SplitN(out, "\n", 2)[0]
	must(t, proc(t, "cycle", "--data", a, "--xen", id, "--day", "20808", "--gravacio", filepath.Join(vectorV2, "recording-1.json"), "--mode", "llista"))
	file := filepath.Join(t.TempDir(), "xen.9x")
	must(t, procIn(t, frase+"\n", "exporta", "--data", a, "--xen", id, "--out", file))
	raw, _ := os.ReadFile(file)
	if !bytes.HasPrefix(raw, []byte("9X02")) || bytes.Contains(raw, []byte("sintetic/alfa")) {
		t.Fatal("the .9x is not 9X02 or shows a source in clear")
	}
	out = must(t, procIn(t, frase, "importa", "--data", b, "--in", file))
	if !strings.HasPrefix(out, id+"\n") || !equalTrees(tree(t, a), tree(t, b)) {
		t.Fatalf("import: %q", out)
	}
	for _, d := range []string{a, b} {
		must(t, proc(t, "cycle", "--data", d, "--xen", id, "--day", "20809", "--gravacio", filepath.Join(vectorV2, "recording-2.json"), "--mode", "llista"))
	}
	if !equalTrees(tree(t, a), tree(t, b)) {
		t.Fatal("after one more cycle the two folders differ")
	}
	must(t, proc(t, "verify", "--data", b, "--xen", id))
}
