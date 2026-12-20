package main

// CTO39, CTO64: xen-run crea, each run in its own process as on the VPS.

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/core"
	"github.com/qtorb/9xadn/explore"
)

var creaOut = regexp.MustCompile(`^([0-9a-f-]{36})\nADN a l'atzar: ((?:\d+ ){8}\d+) · dia (\d+)\n$`)

func crea(t *testing.T, cmd, dir string) (string, string) {
	t.Helper()
	out := must(t, proc(t, cmd, "--data", dir, "--name", "Sintètic", "--rules", "v2"))
	m := creaOut.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("%s output: %q", cmd, out)
	}
	return m[1], m[2]
}

func TestCrea(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	idA, dnaA := crea(t, "crea", a)
	idB, dnaB := crea(t, "neix", b) // hidden alias until F1
	if idA == idB || dnaA == dnaB {
		t.Fatal("two births in different folders gave the same ID or DNA")
	}
	for _, v := range strings.Fields(dnaA) {
		if len(v) > 3 || (len(v) == 3 && v != "100") {
			t.Fatalf("DNA value %s out of 0..100", v)
		}
	}
	raw, err := os.ReadFile(filepath.Join(a, idA, "life.json"))
	if err != nil {
		t.Fatal(err)
	}
	life, _, err := core.Parse(string(raw), 100000)
	if err != nil || life.ID != idA || ints(life.DNA) != dnaA {
		t.Fatalf("life.json: %v", err)
	}
	show := must(t, proc(t, "show", "--data", a, "--xen", idA))
	if !strings.Contains(show, "Xen "+idA+" · motor explore/2") || strings.Contains(show, "laboratori") {
		t.Fatalf("show: %q", show)
	}
	// CTO64: the frozen Birth field is never shown, and no output speaks of
	// being born, rituals or pets.
	exp := must(t, proc(t, "show", "--data", a, "--xen", idA, "--experiencia"))
	usage := inproc()
	for _, text := range []string{show, exp, usage.errs, must(t, proc(t, "crea", "--data", t.TempDir(), "--name", "Sintètic", "--rules", "v2"))} {
		for _, w := range []string{"naix", "néix", "neix", "nascut", "ritual", "mascota", "laboratori"} {
			if strings.Contains(strings.ToLower(text), w) {
				t.Fatalf("output says %q: %q", w, text)
			}
		}
	}
	// A second birth in the same folder is refused and writes nothing.
	before := tree(t, a)
	r := proc(t, "crea", "--data", a, "--name", "Un altre", "--rules", "v2")
	if r.code != 1 || !strings.HasPrefix(r.errs, "xen-run: exists") || r.out != "" {
		t.Fatalf("second birth: %+v", r)
	}
	if !equalTrees(before, tree(t, a)) {
		t.Fatal("a refused birth changed the folder")
	}
}

func ints(v []int) string {
	s := make([]string, len(v))
	for i, x := range v {
		s[i] = strconv.Itoa(x)
	}
	return strings.Join(s, " ")
}

// No option gives the DNA, a seed or the day, and --name and --rules are
// required: each of these is a usage error that writes nothing.
func TestCreaOptions(t *testing.T) {
	dir := t.TempDir()
	for _, extra := range [][]string{
		{"--dna", "1,2,3,4,5,6,7,8,9"}, {"--seed", "4"}, {"--llavor", "4"}, {"--day", "3"}, {"--life", "x.json"},
		{"--xen", xen}, {"--budget", "1"}, {"--fixture", "x"}, {"--interessos", "1,2,3"}, {"extra"},
	} {
		args := append([]string{"crea", "--data", dir, "--name", "Sintètic", "--rules", "v2"}, extra...)
		if r := inproc(args...); r.code != 2 || r.out != "" {
			t.Fatalf("%v accepted: %+v", extra, r)
		}
	}
	for _, args := range [][]string{
		{"crea", "--data", dir, "--rules", "v2"},
		{"crea", "--data", dir, "--name", "Sintètic"},
		{"crea", "--data", dir, "--name", "Sintètic", "--rules", "v3"},
	} {
		if r := inproc(args...); r.code != 2 {
			t.Fatalf("%v: %+v", args, r)
		}
	}
	if r := inproc("crea", "--data", dir, "--name", " ", "--rules", "v2"); r.code != 1 || !strings.HasPrefix(r.errs, "xen-run: bad_name") {
		t.Fatalf("empty name: %+v", r)
	}
	if got := tree(t, dir); len(got) != 0 {
		t.Fatalf("refused births wrote %v", got)
	}
	if es, _ := os.ReadDir(dir); len(es) != 0 {
		t.Fatal("refused births left a folder")
	}
}

// new records Birth = life.
func TestNewBirthLife(t *testing.T) {
	dir := t.TempDir()
	must(t, inproc("new", "--data", dir, "--life", lifeFile(t), "--day", "1", "--rules", "v2"))
	raw, _ := os.ReadFile(filepath.Join(dir, xen, "trajectory.json"))
	tr, _, err := explore.Parse(raw, nil)
	if err != nil || tr.Birth != explore.BirthLife {
		t.Fatalf("birth %q: %v", tr.Birth, err)
	}
}
