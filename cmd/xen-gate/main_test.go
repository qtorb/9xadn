package main

// Tests with SYNTHETIC reports: the advisories and modules are made up.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var today = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func setup(t *testing.T, exceptions string) (string, func(name, body string) string) {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "excepcions.json"), []byte(exceptions), 0o600)
	os.WriteFile(filepath.Join(dir, "camins-sensibles.txt"), []byte("# comentari\ndeploy/\ngo.mod\n.github/\n"), 0o600)
	return dir, func(name, body string) string {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte(body), 0o600)
		return p
	}
}

func gate(dir string, stdin string, args ...string) (int, string) {
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb, today, dir)
	return code, out.String() + errb.String()
}

const npmHigh = `{"auditReportVersion":2,"vulnerabilities":{
 "paquet-a":{"severity":"high","via":[{"url":"https://github.com/advisories/GHSA-aaaa-bbbb-cccc"}]},
 "paquet-b":{"severity":"moderate","via":["paquet-a"]}}}`

func TestNPM(t *testing.T) {
	dir, put := setup(t, `{"Versio":1,"Excepcions":[]}`)
	if code, out := gate(dir, "", "npm", put("a.json", npmHigh)); code != 1 || !strings.Contains(out, "FALLA: paquet-a GHSA-aaaa-bbbb-cccc") || !strings.Contains(out, "avís (30 dies): paquet-b") {
		t.Fatalf("%d %s", code, out)
	}
	if code, _ := gate(dir, "", "npm", put("b.json", `{"auditReportVersion":2,"vulnerabilities":{"c":{"severity":"low","via":[]}}}`)); code != 0 {
		t.Fatal("a low vulnerability blocks")
	}
	for _, bad := range []string{`{}`, `not json`, `{"auditReportVersion":1,"vulnerabilities":{}}`} {
		if code, _ := gate(dir, "", "npm", put("c.json", bad)); code != 2 {
			t.Fatalf("%s accepted", bad)
		}
	}
}

func TestExceptions(t *testing.T) {
	ok := `{"Versio":1,"Excepcions":[{"ID":"GHSA-aaaa-bbbb-cccc","Motiu":"sense correcció; només al build","Des":"2026-12-15","Caduca":"2026-12-29","Aprovacio":"Albert: d'acord fins al 29/12"}]}`
	dir, put := setup(t, ok)
	if code, out := gate(dir, "", "npm", put("a.json", npmHigh)); code != 0 || !strings.Contains(out, "excepció: paquet-a") {
		t.Fatalf("exception not honoured: %d %s", code, out)
	}
	expired := strings.Replace(strings.Replace(ok, "2026-12-29", "2026-12-19", 1), "2026-12-15", "2026-12-10", 1)
	dir, put = setup(t, expired)
	if code, _ := gate(dir, "", "npm", put("a.json", npmHigh)); code != 1 {
		t.Fatal("an expired exception still passes")
	}
	for _, bad := range []string{
		strings.Replace(ok, "2026-12-29", "2027-01-05", 1), // longer than 14 days
		strings.Replace(ok, `"Albert: d'acord fins al 29/12"`, `" "`, 1),
		strings.Replace(ok, `"Motiu"`, `"Motiu2"`, 1),
		`{"Versio":2,"Excepcions":[]}`,
	} {
		dir, put = setup(t, bad)
		if code, _ := gate(dir, "", "npm", put("a.json", npmHigh)); code != 2 {
			t.Fatalf("malformed exceptions accepted: %s", bad)
		}
	}
}

func TestGo(t *testing.T) {
	dir, put := setup(t, `{"Versio":1,"Excepcions":[]}`)
	stream := `{"config":{"scanner_name":"govulncheck"}}
{"finding":{"osv":"GO-2026-0001","trace":[{"module":"example.com/m","package":"example.com/m/p"}]}}
{"finding":{"osv":"GO-2026-0002","trace":[{"module":"example.com/n"}]}}
{"finding":{"osv":"GO-2026-0002","trace":[{"module":"example.com/n","package":"example.com/n","function":"Parse"},{"module":"github.com/qtorb/9xadn","function":"main"}]}}`
	code, out := gate(dir, "", "go", put("g.json", stream))
	if code != 1 || !strings.Contains(out, "FALLA: GO-2026-0002 go example.com/n (cridada pel codi)") || !strings.Contains(out, "avís (30 dies): GO-2026-0001") {
		t.Fatalf("%d %s", code, out)
	}
	if code, _ := gate(dir, "", "go", put("h.json", `{"config":{}}`)); code != 0 {
		t.Fatal("a clean stream fails")
	}
	for _, bad := range []string{``, `{"finding":{"osv":"GO-1"}}`, `{`} {
		if code, _ := gate(dir, "", "go", put("i.json", bad)); code != 2 {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestRevisio(t *testing.T) {
	dir, _ := setup(t, `{"Versio":1,"Excepcions":[]}`)
	if code, _ := gate(dir, "README.md\nexplore/a.go\n", "revisio", ""); code != 0 {
		t.Fatal("a PR without sensitive paths fails")
	}
	if code, out := gate(dir, "README.md\ndeploy/xen.service\n", "revisio", "docs"); code != 1 || !strings.Contains(out, "deploy/xen.service") {
		t.Fatalf("%d %s", code, out)
	}
	if code, _ := gate(dir, ".github/workflows/check.yml\n", "revisio", "docs,"+Label); code != 0 {
		t.Fatal("the label does not pass")
	}
	if code, _ := gate(dir, "go.mod\n", "revisio", "seguretat-revisada-no"); code != 1 {
		t.Fatal("a look-alike label passes")
	}
	// After a new commit (synchronize) the label does not count (point 2).
	if code, _ := gate(dir, "deploy/x\n", "revisio", Label, "synchronize"); code != 1 {
		t.Fatal("the label passes a new commit")
	}
	if code, _ := gate(dir, "deploy/x\n", "revisio", Label, "labeled"); code != 0 {
		t.Fatal("the label does not pass on labeled")
	}
	// NUL-separated (git diff -z, the API through jq): a path with a non-ASCII
	// name, or a newline, keeps its prefix (CTO, PR 80, point 4).
	if code, out := gate(dir, "README.md\x00deploy/à.go\x00docs/a\nb\x00", "revisio", ""); code != 1 || !strings.Contains(out, "deploy/à.go") {
		t.Fatalf("NUL input: %d %s", code, out)
	}
	// A rename lists both names; the old one is sensitive (point 3).
	if code, _ := gate(dir, "docs/x.json\x00deploy/x.json\x00", "revisio", ""); code != 1 {
		t.Fatal("a rename out of a sensitive path passes")
	}
	// A path quoted by git hides its prefix: refused, not passed (point 4).
	if code, _ := gate(dir, "\"deploy/\\303\\240.go\"\n", "revisio", ""); code != 2 {
		t.Fatal("a quoted path is not refused")
	}
}

func TestDeps(t *testing.T) {
	dir, put := setup(t, `{"Versio":1,"Excepcions":[]}`)
	a := put("a.json", `{"bomFormat":"CycloneDX","components":[{"name":"x","version":"1","purl":"pkg:golang/x@1"}]}`)
	b := put("b.json", `{"bomFormat":"CycloneDX","components":[{"name":"x","version":"1","purl":"pkg:golang/x@1"},{"name":"y","version":"2"}]}`)
	if code, out := gate(dir, "", "deps", a, b); code != 0 || !strings.Contains(out, "- y@2") || strings.Contains(out, "pkg:golang/x") {
		t.Fatalf("%d %s", code, out)
	}
	if code, _ := gate(dir, "", "deps", a, put("c.json", `{}`)); code != 2 {
		t.Fatal("not an SBOM accepted")
	}
}
