package main

// E17 through the CLI, each command in its own process: a SYNTHETIC Xen is
// exported to a .9x, imported into another folder, checked with verify and
// continued in both folders, which stay byte for byte the same.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const frase = "frase sintètica de la prova E17"

// procIn runs one command in a new process with stdin.
func procIn(t testing.TB, stdin string, args ...string) result {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	enc, _ := json.Marshal(args)
	cmd.Env = append(os.Environ(), "XEN_RUN_ARGS="+string(enc))
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return result{code, out.String(), errb.String()}
}

var journalVersion = regexp.MustCompile(`registre ([0-9a-f]{64})`)

func TestMigrate(t *testing.T) {
	for _, rules := range []string{"v1", "v2"} {
		t.Run(rules, func(t *testing.T) {
			a, b := t.TempDir(), t.TempDir()
			must(t, proc(t, "new", "--data", a, "--life", lifeFile(t), "--day", "1", "--rules", rules))
			must(t, proc(t, "anchor", "--data", a, "--xen", xen, "--qid", anchorA, "--text", anchorText))
			for day := 1; day <= 3; day++ {
				must(t, proc(t, "cycle", "--data", a, "--xen", xen, "--day", fmt.Sprint(day), "--fixture", fixturePth))
			}
			file := filepath.Join(t.TempDir(), "xen.9x")
			out := must(t, procIn(t, frase+"\n", "exporta", "--data", a, "--xen", xen, "--out", file))
			exported := journalVersion.FindStringSubmatch(out)
			if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o600 {
				t.Fatalf("the .9x is not 0600: %v", err)
			}
			raw, _ := os.ReadFile(file)
			if !bytes.HasPrefix(raw, []byte("9X02")) || bytes.Contains(raw, []byte(anchorText)) {
				t.Fatal("the .9x is not 9X02 or shows the anchor text")
			}

			out = must(t, procIn(t, frase, "importa", "--data", b, "--in", file))
			imported := journalVersion.FindStringSubmatch(out)
			if exported == nil || imported == nil || exported[1] != imported[1] || !strings.HasPrefix(out, xen+"\n") {
				t.Fatalf("versions: %q", out)
			}
			if !equalTrees(tree(t, a), tree(t, b)) {
				t.Fatal("the imported folder is not byte for byte the original")
			}
			must(t, proc(t, "verify", "--data", b, "--xen", xen))

			// Continue on both machines: still the same bytes.
			for _, d := range []string{a, b} {
				must(t, proc(t, "cycle", "--data", d, "--xen", xen, "--day", "4", "--fixture", fixturePth))
			}
			if !equalTrees(tree(t, a), tree(t, b)) {
				t.Fatal("after one more cycle the two folders differ")
			}
			must(t, proc(t, "verify", "--data", b, "--xen", xen))

			// And back: export from b, import into a third folder.
			back := filepath.Join(t.TempDir(), "back.9x")
			must(t, procIn(t, frase, "exporta", "--data", b, "--xen", xen, "--out", back))
			c := t.TempDir()
			must(t, procIn(t, frase, "importa", "--data", c, "--in", back))
			if !equalTrees(tree(t, a), tree(t, c)) {
				t.Fatal("the round trip differs")
			}
		})
	}
}

func TestPortableRefusals(t *testing.T) {
	a := t.TempDir()
	must(t, proc(t, "new", "--data", a, "--life", lifeFile(t), "--day", "1"))
	file := filepath.Join(t.TempDir(), "xen.9x")
	must(t, procIn(t, frase, "exporta", "--data", a, "--xen", xen, "--out", file))
	before, _ := os.ReadFile(file)

	cases := []struct {
		stdin string
		args  []string
		code  int
		err   string
	}{
		{frase, []string{"exporta", "--data", a, "--xen", xen, "--out", file}, 1, "exists"},
		{"curta", []string{"exporta", "--data", a, "--xen", xen, "--out", file + "2"}, 1, "bad_passphrase"},
		{"", []string{"importa", "--data", t.TempDir(), "--in", file}, 1, "bad_passphrase"},
		{"una altra frase prou llarga", []string{"importa", "--data", t.TempDir(), "--in", file}, 1, "locked"},
		{frase, []string{"importa", "--data", a, "--in", file}, 1, "exists"},
		{frase, []string{"exporta", "--data", a, "--xen", xen, "--out", file + "3", "--frase", frase}, 2, "usage"},
		{frase, []string{"importa", "--data", a, "--in", file, "--xen", xen}, 2, "usage"},
		{frase, []string{"importa", "--data", t.TempDir(), "--in", "../../adapter/ninex/testdata/v1.9x"}, 1, "locked"},
	}
	for _, c := range cases {
		r := procIn(t, c.stdin, c.args...)
		if r.code != c.code || !strings.Contains(r.errs, c.err) {
			t.Fatalf("%v: exit %d %q", c.args, r.code, r.errs)
		}
		if strings.Contains(r.errs, frase) || strings.Contains(r.out, frase) {
			t.Fatal("the passphrase is in the output")
		}
	}
	if after, _ := os.ReadFile(file); !bytes.Equal(before, after) {
		t.Fatal("an existing .9x was overwritten")
	}
	for _, f := range []string{file + "2", file + "3"} {
		if _, err := os.Stat(f); err == nil {
			t.Fatalf("%s was written", f)
		}
	}
	// A 9X01 of the PWA opens, but has a Life and no journal.
	var v struct {
		V1 struct{ Pass string } `json:"v1"`
	}
	raw, _ := os.ReadFile("../../adapter/ninex/testdata/vectors.json")
	json.Unmarshal(raw, &v)
	r := procIn(t, v.V1.Pass, "importa", "--data", t.TempDir(), "--in", "../../adapter/ninex/testdata/v1.9x")
	if r.code != 1 || !strings.Contains(r.errs, "only_life") {
		t.Fatalf("9X01: exit %d %q", r.code, r.errs)
	}
}
