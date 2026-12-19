package arch_test

// TestArchitecture checks the dependency rule of docs/tech/06 §2 on the imports
// of every non-test Go file, read with go/parser.

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/qtorb/9xadn/"

// forbiddenInDomain are standard packages that give I/O, a clock, the network or entropy.
var forbiddenInDomain = []string{"net", "os", "io/fs", "io/ioutil", "time", "syscall", "syscall/js", "crypto/rand", "unsafe", "runtime", "plugin", "embed"}

func imports(t *testing.T) map[string][]string {
	t.Helper()
	pkgs := map[string][]string{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || d.Name() == "node_modules" || d.Name() == "dist" || strings.HasPrefix(d.Name(), ".") && path != ".") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		dir := filepath.ToSlash(filepath.Dir(path))
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			pkgs[dir] = append(pkgs[dir], p)
		}
		if _, ok := pkgs[dir]; !ok {
			pkgs[dir] = nil
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return pkgs
}

func project(p string) (string, bool) { return strings.CutPrefix(p, module) }

// math/rand (v1) has a global source; math/rand/v2 is allowed because the
// domain's AST test only lets it build PCG generators seeded by the trajectory.
func forbidden(p string) bool {
	return p == "math/rand" || slices.ContainsFunc(forbiddenInDomain, func(f string) bool { return p == f || strings.HasPrefix(p, f+"/") })
}

func TestArchitecture(t *testing.T) {
	pkgs := imports(t)
	for _, need := range []string{"explore", "app", "adapter/fixture", "core"} {
		if _, ok := pkgs[need]; !ok {
			t.Fatalf("package %s not found", need)
		}
	}
	for dir, list := range pkgs {
		for _, p := range list {
			own, internal := project(p)
			switch {
			// 1. The domain imports only the standard library, and no I/O, clock or network.
			case dir == "explore" && (internal || forbidden(p) || strings.Contains(strings.Split(p, "/")[0], ".")):
				t.Errorf("explore imports %s", p)
			// 2. app imports explore and nothing else from the project.
			case dir == "app" && internal && own != "explore":
				t.Errorf("app imports %s", p)
			// 3. An adapter imports explore, never app or another adapter (record may wrap via the interface).
			case strings.HasPrefix(dir, "adapter/") && internal && own != "explore":
				t.Errorf("%s imports %s", dir, p)
			// 5. core (Life v1) knows nothing of the project.
			case dir == "core" && internal:
				t.Errorf("core imports %s", p)
			}
			// 4. cmd/… and lab/… compose; they are free.
		}
	}
}
