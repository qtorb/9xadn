package arch_test

// TestArchitecture checks the dependency rule of docs/tech/06 §2 on the imports
// of every non-test Go file, read with go/parser.

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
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

// domain lists the pure packages and the project packages each may import.
var domain = map[string][]string{
	"explore":   {},
	"font":      {},
	"projectes": {"explore"},
	"detect":    {"projectes"},
	"identitat": {},
	"model":     {},
	"vista":     {"projectes", "detect", "model"},
	"perimetre": {},
	"brot":      {"perimetre"},
}

func TestArchitecture(t *testing.T) {
	pkgs := imports(t)
	for _, need := range []string{"explore", "app", "adapter/fixture", "adapter/journal/memory", "adapter/journal/files", "adapter/clock/fixed", "cmd/xen-run", "core", "lab/graph", "cmd/xen-lab-graph", "adapter/wikidata", "adapter/record", "cmd/xen-record", "font", "adapter/github", "projectes", "detect", "identitat", "cmd/xen-id", "adapter/correu/smtp", "adapter/comptes/sqlite", "vista", "cmd/xen-motor", "cmd/xen-api",
		"model", "adapter/model/porta", "adapter/model/cap", "adapter/model/anthropic", "adapter/model/mistral", "adapter/model/socket", "cmd/xen-explica", "cmd/xen-prova-model", "perimetre", "brot", "adapter/bustia", "adapter/notifica", "adapter/fitxers", "adapter/mcp", "adapter/agents", "cmd/xen-node"} {
		if _, ok := pkgs[need]; !ok {
			t.Fatalf("package %s not found", need)
		}
	}
	for dir, list := range pkgs {
		for _, p := range list {
			own, internal := project(p)
			switch {
			// 1. The domain imports only the standard library, and no I/O, clock or network.
			// font, the port of the sources (E13), is pure in the same way, and so
			// are projectes (journal v2, E14) and detect (the detectors, CTO66),
			// which import only the domain below them.
			case domain[dir] != nil && (internal && !slices.Contains(domain[dir], own) || !internal && (forbidden(p) || strings.Contains(strings.Split(p, "/")[0], "."))):
				t.Errorf("%s imports %s", dir, p)
			// 2. app imports the domain and, to read a Life v1 in CrearXen, core (rule 5).
			case dir == "app" && internal && domain[own] == nil && own != "core":
				t.Errorf("app imports %s", p)
			// 3. An adapter imports the ports and the journal types (explore, font,
			// projectes) or the account domain (identitat, E18), never app, detect
			// or another adapter. The adapters of the model (E16) import the port
			// model, and anthropic and mistral their one door, porta. The adapters of
			// the personal perimeter and of the brots import those two pure domains
			// (perimetre, brot).
			case strings.HasPrefix(dir, "adapter/") && internal && own != "explore" && own != "font" && own != "projectes" && own != "identitat" && own != "model" &&
				own != "perimetre" && own != "brot" &&
				!(own == "adapter/model/porta" && (dir == "adapter/model/anthropic" || dir == "adapter/model/mistral")):
				t.Errorf("%s imports %s", dir, p)
			// 5. core (Life v1) knows nothing of the project.
			case dir == "core" && internal:
				t.Errorf("core imports %s", p)
			}
			// 4. cmd/… and lab/… compose; they are free.
		}
	}
	// The graph Lab contains no network code: no package it reaches in the
	// project imports net or net/… (encàrrec 04). cmd/xen-run reaches the
	// network only through adapter/wikidata (B5, encàrrec 10; before it, C10
	// of encàrrec 02 kept it without any) and adapter/github (GET to
	// api.github.com only, CTO51; E14a, BUILDER178).
	for _, root := range []struct {
		cmd  string
		need []string
	}{
		{"cmd/xen-run", []string{"app", "adapter/fixture", "adapter/journal/files", "adapter/wikidata", "adapter/github", "adapter/model/socket"}},
		{"cmd/xen-lab-graph", []string{"lab/graph", "app", "adapter/fixture", "adapter/journal/memory", "adapter/record"}},
		{"adapter/record", []string{"explore"}},
	} {
		seen := map[string]bool{}
		var walk func(dir string)
		walk = func(dir string) {
			if seen[dir] {
				return
			}
			seen[dir] = true
			if (dir == "adapter/wikidata" || dir == "adapter/github" || dir == "adapter/model/socket") && root.cmd == "cmd/xen-run" {
				return // its two doors to the network and its Unix socket to xen-explica, checked below
			}
			for _, p := range pkgs[dir] {
				if own, internal := project(p); internal {
					walk(own)
				} else if p == "net" || strings.HasPrefix(p, "net/") {
					t.Errorf("%s reaches %s through %s", root.cmd, p, dir)
				}
			}
		}
		walk(root.cmd)
		for _, need := range root.need {
			if !seen[need] {
				t.Errorf("%s does not compose %s: the closure check is not looking at it", root.cmd, need)
			}
		}
	}
	// cmd/xen-motor (E15) imports net only for its local Unix socket; nothing
	// it reaches in the project imports net, so it has no way out: no source,
	// no GitHub, no Wikidata (BUILDER229).
	{
		seen := map[string]bool{}
		var walk func(dir string)
		walk = func(dir string) {
			if seen[dir] {
				return
			}
			seen[dir] = true
			for _, p := range pkgs[dir] {
				if own, internal := project(p); internal {
					walk(own)
				} else if (p == "net" || strings.HasPrefix(p, "net/")) && dir != "cmd/xen-motor" {
					t.Errorf("cmd/xen-motor reaches %s through %s", p, dir)
				}
			}
		}
		walk("cmd/xen-motor")
		for _, need := range []string{"app", "adapter/journal/files", "vista"} {
			if !seen[need] {
				t.Errorf("cmd/xen-motor does not compose %s: the closure check is not looking at it", need)
			}
		}
		for _, p := range pkgs["cmd/xen-motor"] {
			if strings.HasPrefix(p, "net/") {
				t.Errorf("cmd/xen-motor imports %s: only net, for its Unix socket", p)
			}
		}
	}
	// E16, P8 of doc 28. cmd/xen-explica cannot reach the Xen: it imports the
	// port model and its adapters and nothing else of the project, so no
	// register (adapter/journal), no source (adapter/github) and no use case
	// (app); and it imports net only, for its Unix socket. adapter/model/socket,
	// the side of xen-run, imports net only too: xen-run gets no HTTP from
	// it. The providers are reached through adapter/model/porta alone.
	{
		seen := map[string]bool{}
		var walk func(dir string)
		walk = func(dir string) {
			if seen[dir] {
				return
			}
			seen[dir] = true
			if dir != "model" && !strings.HasPrefix(dir, "adapter/model/") && dir != "cmd/xen-explica" {
				t.Errorf("cmd/xen-explica reaches %s: only model and adapter/model/…", dir)
			}
			for _, p := range pkgs[dir] {
				if own, internal := project(p); internal {
					walk(own)
				} else if (p == "net" || strings.HasPrefix(p, "net/")) && dir != "cmd/xen-explica" && dir != "adapter/model/porta" {
					t.Errorf("cmd/xen-explica reaches %s through %s", p, dir)
				}
			}
		}
		walk("cmd/xen-explica")
		for _, need := range []string{"model", "adapter/model/porta", "adapter/model/cap", "adapter/model/anthropic", "adapter/model/mistral"} {
			if !seen[need] {
				t.Errorf("cmd/xen-explica does not compose %s: the closure check is not looking at it", need)
			}
		}
		for _, dir := range []string{"cmd/xen-explica", "adapter/model/socket"} {
			for _, p := range pkgs[dir] {
				if strings.HasPrefix(p, "net/") {
					t.Errorf("%s imports %s: only net, for its Unix socket", dir, p)
				}
			}
		}
	}
	// cmd/xen-api (E19) is the door between Caddy and the two local servers:
	// it imports no project package, so it reads no journal, no account and
	// no source; it only passes orders along (BUILDER233).
	for _, p := range pkgs["cmd/xen-api"] {
		if _, internal := project(p); internal {
			t.Errorf("cmd/xen-api imports %s: it must not import any project package", p)
		}
	}
	// cmd/xen-local (the app on the person's own computer, over SSH) carries
	// the files of the app and no other project package: it reads no journal.
	for _, p := range pkgs["cmd/xen-local"] {
		if own, internal := project(p); internal && own != "web" {
			t.Errorf("cmd/xen-local imports %s: only the files of the app", p)
		}
	}
	// cmd/xen-ordres is what the key of the app can run on the server (CTO71):
	// it imports no project package, so it reads no register itself, and no
	// net (the rule below): it only runs xen-run with one of four orders.
	if pkgs["cmd/xen-ordres"] == nil || pkgs["cmd/xen-local"] == nil {
		t.Error("cmd/xen-ordres or cmd/xen-local is not there: their rules are not looking at anything")
	}
	for _, p := range pkgs["cmd/xen-ordres"] {
		if _, internal := project(p); internal {
			t.Errorf("cmd/xen-ordres imports %s: it must not import any project package", p)
		}
	}
	// The network is imported only by adapter/wikidata, by cmd/xen-record, the
	// one command that records (encàrrec 09, CTO2), and by adapter/github, read
	// only (E13, CTO51), and by the account server (E18): cmd/xen-id, which
	// listens on loopback, and adapter/correu/smtp, its one way out. No other
	// project package imports net or net/…, cmd/xen-run included. cmd/xen-local
	// listens on loopback only. cmd/xen-navegador (the public beta) runs inside
	// the browser of the person and connects only through adapter/github: it
	// needs net/http to give it the transport of fetch.
	for dir, list := range pkgs {
		for _, p := range list {
			if (p == "net" || strings.HasPrefix(p, "net/")) && dir != "adapter/wikidata" && dir != "cmd/xen-record" && dir != "adapter/github" &&
				dir != "cmd/xen-id" && dir != "adapter/correu/smtp" && dir != "cmd/xen-motor" && dir != "cmd/xen-api" && dir != "cmd/xen-local" &&
				// E16: the door to the providers, the two ends of the socket of
				// xen-explica, and the test program with its fake providers on loopback.
				dir != "adapter/model/porta" && dir != "adapter/model/socket" && dir != "cmd/xen-explica" && dir != "cmd/xen-prova-model" &&
				dir != "cmd/xen-navegador" && dir != "cmd/xen-navegador/motor" &&
				// Protocol de Brots .9x (PR 3): the remote approval notifier (ntfy or a
				// webhook, HTTPS only), composed by the pull-first node daemon (PR 4),
				// which also serves its panel on loopback.
				dir != "adapter/notifica" && dir != "cmd/xen-node" &&
				// PR 8: the local MCP gate, which listens on loopback only.
				dir != "adapter/mcp" &&
				// v0.04.1: the anonymous opt-out usage metrics of the desktop app,
				// one HTTPS POST to the constant endpoint of Umami Cloud, composed
				// only by cmd/xen-node.
				dir != "adapter/telemetria" {
				t.Errorf("%s imports %s", dir, p)
			}
		}
	}
}

// TestOnlyXenRunChangesSources: the sources of a Xen change with the command
// xen-run fonts and nothing else (E25). No other program, and nothing of the
// app, calls the use case or builds a fonts event.
func TestOnlyXenRunChangesSources(t *testing.T) {
	allowed := map[string]bool{"app": true, "cmd/xen-run": true, "projectes": true, "vista": true}
	found := 0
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
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dir := filepath.ToSlash(filepath.Dir(path))
		uses := strings.Contains(string(raw), "CanviarFontsV2") || strings.Contains(string(raw), "KindSources")
		if uses && allowed[dir] {
			found++
		}
		if uses && !allowed[dir] {
			t.Errorf("%s changes or builds the sources of a Xen", path)
		}
		return nil
	})
	if err != nil || found == 0 {
		t.Fatalf("scan: %v, %d files found", err, found)
	}
}
