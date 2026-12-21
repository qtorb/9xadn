package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The log is «registre» to the person (CTO67, doc 27 §5). «diari» as an
// adjective («cicle diari») is fine; as a noun it must not appear in any
// output of xen-run.
var diariNom = regexp.MustCompile(`(?i)\bdiaris?\b`)

// TestNoDiariLiterals reads every string literal of the packages xen-run
// prints from (itself and app) and refuses «diari» as a noun.
func TestNoDiariLiterals(t *testing.T) {
	for _, dir := range []string{".", "../../app"} {
		names, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
					s, _ := strconv.Unquote(l.Value)
					for _, m := range diariNom.FindAllStringIndex(s, -1) {
						if !strings.HasSuffix(strings.ToLower(strings.TrimSpace(s[:m[0]])), "cicle") {
							t.Errorf("%s: %q", name, s)
						}
					}
				}
				return true
			})
		}
	}
}

// TestNoDiariOutputs runs the commands of a v1 and a v2 Xen, with their
// usage and refusal paths, and checks that no output says «diari».
func TestNoDiariOutputs(t *testing.T) {
	var all []result
	// v1
	a := t.TempDir()
	all = append(all,
		proc(t, "new", "--data", a, "--life", lifeFile(t), "--day", "1", "--rules", "v2"),
		proc(t, "anchor", "--data", a, "--xen", xen, "--qid", anchorA, "--text", anchorText),
		proc(t, "cycle", "--data", a, "--xen", xen, "--day", "1", "--fixture", fixturePth),
		proc(t, "cycle", "--data", a, "--xen", xen, "--day", "1", "--fixture", fixturePth),
		proc(t, "show", "--data", a, "--xen", xen),
		proc(t, "verify", "--data", a, "--xen", xen),
		proc(t, "pause", "--data", a, "--xen", xen, "--day", "2"),
		proc(t, "resume", "--data", a, "--xen", xen, "--day", "3"),
		proc(t, "verify", "--data", a, "--xen", "00000000-0000-4000-8000-000000000000"),
		proc(t),
		proc(t, "nores"),
		proc(t, "cycle", "--data", a),
	)
	// v2
	data := t.TempDir()
	e := at(20808, nil)
	e.github = noGitHub
	id, file, d := newDraw(t, e, data)
	rec := filepath.Join(vectorV2, "recording-1.json")
	all = append(all,
		sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", rec, "--sorteig", file),
		sh(t, e, "show", "--data", data, "--xen", id),
		sh(t, e, "show", "--data", data, "--xen", id, "--sorteig", file),
		sh(t, e, "verify", "--data", data, "--xen", id),
		sh(t, e, "verify", "--data", data, "--xen", id, "--sorteig", file),
		sh(t, e, "resposta", "--data", data, "--xen", id, "--proposta", "999", "--resposta", "si"),
		sh(t, e, "cycle", "--data", data, "--xen", id, "--day", fmt.Sprint(d.Start+20), "--gravacio", rec, "--sorteig", file),
		sh(t, e, "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--mode", "llista"),
		sh(t, e, "crea", "--data", data),
	)
	if err := os.WriteFile(file, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	all = append(all, sh(t, e, "verify", "--data", data, "--xen", id, "--sorteig", file))
	for _, r := range all {
		for _, s := range []string{r.out, r.errs} {
			for _, m := range diariNom.FindAllStringIndex(s, -1) {
				if !strings.HasSuffix(strings.ToLower(strings.TrimSpace(s[:m[0]])), "cicle") {
					t.Errorf("output says «diari»: %q", s)
				}
			}
		}
	}
}
