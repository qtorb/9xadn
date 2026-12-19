package explore_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func sources(t *testing.T) map[string]*ast.File {
	t.Helper()
	files, _ := filepath.Glob("*.go")
	out := map[string]*ast.File{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		out[f] = af
	}
	if len(out) == 0 {
		t.Fatal("no source files")
	}
	return out
}

// The domain imports only these standard packages: no I/O, clock, network or entropy.
// context is only named by the Graph port signature (BUILDER20); the domain never calls it.
func TestPurity(t *testing.T) {
	allowed := []string{"bytes", "cmp", "context", "crypto/sha256", "encoding/binary", "encoding/hex", "encoding/json", "errors", "io",
		"maps", "math/rand/v2", "regexp", "slices", "strconv", "strings", "unicode/utf8"}
	for name, f := range sources(t) {
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if !slices.Contains(allowed, p) || (p == "context" && name != "ports.go") {
				t.Errorf("%s imports %s", name, p)
			}
		}
	}
}

// Determinism beyond imports: no global random source, no goroutines or select,
// no mutable package state (compiled regexps only).
func TestDeterminismAST(t *testing.T) {
	for name, f := range sources(t) {
		randName := ""
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "math/rand/v2" {
				randName = "rand"
				if imp.Name != nil {
					randName = imp.Name.Name
				}
			}
		}
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, spec := range g.Specs {
				for _, v := range spec.(*ast.ValueSpec).Values {
					call, ok := v.(*ast.CallExpr)
					sel, ok2 := func() (*ast.SelectorExpr, bool) {
						if !ok {
							return nil, false
						}
						s, ok := call.Fun.(*ast.SelectorExpr)
						return s, ok
					}()
					if !ok2 || sel.X.(*ast.Ident).Name != "regexp" || sel.Sel.Name != "MustCompile" {
						t.Errorf("%s: package-level var that is not a compiled regexp", name)
					}
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.GoStmt:
				t.Errorf("%s: go statement", name)
			case *ast.SelectStmt:
				t.Errorf("%s: select statement", name)
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok && randName != "" && id.Name == randName && !slices.Contains([]string{"New", "NewPCG", "Rand"}, x.Sel.Name) {
					t.Errorf("%s: rand.%s uses a source that is not seeded by the trajectory", name, x.Sel.Name)
				}
			}
			return true
		})
	}
}

// A12: engine.go holds no number other than 0 and 1; weights and thresholds live in rules.go.
func TestNoMagicNumbers(t *testing.T) {
	ast.Inspect(sources(t)["engine.go"], func(n ast.Node) bool {
		if l, ok := n.(*ast.BasicLit); ok && (l.Kind == token.INT || l.Kind == token.FLOAT) && l.Value != "0" && l.Value != "1" {
			t.Errorf("number %s in engine.go", l.Value)
		}
		return true
	})
}
