package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	fixturePath = "../../explore/testdata/graph/synthetic-v1.json"
	anchorsPath = "../../explore/testdata/graph/anchors-synthetic-v1.json"
)

func lab(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(context.Background(), args, &out, &errb)
	return code, out.String() + errb.String()
}

// L2: two runs with the same parameters give the same results.json, byte for byte.
func TestDeterministic(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	for _, dir := range []string{a, b} {
		if code, msg := lab(t, "--out", dir, "--fixture", fixturePath, "--anchors", anchorsPath, "--seeds", "4", "--cycles", "4"); code != 0 {
			t.Fatal(msg)
		}
	}
	for _, f := range []string{"results.json", "report.html"} {
		x, _ := os.ReadFile(filepath.Join(a, f))
		y, _ := os.ReadFile(filepath.Join(b, f))
		if len(x) == 0 || !bytes.Equal(x, y) {
			t.Fatalf("%s differs between two runs", f)
		}
		if fi, _ := os.Stat(filepath.Join(a, f)); fi.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode %v", f, fi.Mode())
		}
	}
	res, _ := os.ReadFile(filepath.Join(a, "results.json"))
	if !strings.Contains(string(res), `"Label":"virtual · sintètic"`) || !strings.Contains(string(res), `"RulesHash":"`) {
		t.Fatal("results.json lacks the label or the rules hash")
	}
}

// K8, K9, M8, N6: the v4 world is labelled validation, the v1, v2 and v3
// worlds development (CTO25), and the v4 run is deterministic too (L2).
func TestPurpose(t *testing.T) {
	v4, v4a := "../../explore/testdata/graph/synthetic-v4.json", "../../explore/testdata/graph/anchors-synthetic-v4.json"
	a, b, c := t.TempDir(), t.TempDir(), t.TempDir()
	for _, dir := range []string{a, b} {
		if code, msg := lab(t, "--out", dir, "--fixture", v4, "--anchors", v4a, "--seeds", "2", "--cycles", "2"); code != 0 || !strings.Contains(msg, "validació") {
			t.Fatal(msg)
		}
	}
	x, _ := os.ReadFile(filepath.Join(a, "results.json"))
	y, _ := os.ReadFile(filepath.Join(b, "results.json"))
	if len(x) == 0 || !bytes.Equal(x, y) || !strings.Contains(string(x), `"Purpose":"validació"`) {
		t.Fatal("v4 results differ between runs or lack the validation purpose")
	}
	if code, msg := lab(t, "--out", t.TempDir(), "--fixture", "../../explore/testdata/graph/synthetic-v3.json", "--anchors", "../../explore/testdata/graph/anchors-synthetic-v3.json",
		"--seeds", "1", "--cycles", "1"); code != 0 || !strings.Contains(msg, "desenvolupament") {
		t.Fatalf("v3 is not labelled development: %s", msg)
	}
	if code, msg := lab(t, "--out", t.TempDir(), "--fixture", "../../explore/testdata/graph/synthetic-v2.json", "--anchors", "../../explore/testdata/graph/anchors-synthetic-v2.json",
		"--seeds", "1", "--cycles", "1"); code != 0 || !strings.Contains(msg, "desenvolupament") {
		t.Fatalf("v2 is not labelled development: %s", msg)
	}
	if code, msg := lab(t, "--out", c, "--fixture", fixturePath, "--anchors", anchorsPath, "--seeds", "1", "--cycles", "1"); code != 0 || !strings.Contains(msg, "desenvolupament") {
		t.Fatalf("v1 is not labelled development: %s", msg)
	}
	if h, _ := os.ReadFile(filepath.Join(c, "report.html")); !strings.Contains(string(h), "dades de desenvolupament") {
		t.Fatal("the report does not say development")
	}
	if code, _ := lab(t, "--out", c, "--purpose", "producció"); code != 2 {
		t.Fatal("an unknown purpose is accepted")
	}
}

// L8 end to end: a fixture label with markup comes out escaped and the report
// stays inert.
func TestHostileLabel(t *testing.T) {
	raw, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	evil := `<script>alert(1)</script>`
	enc := strings.ReplaceAll(evil, "<", `\u003c`)
	enc = strings.ReplaceAll(enc, ">", `\u003e`)
	mod := strings.ReplaceAll(string(raw), `Entitat sintètica A1"`, enc+`"`)
	if mod == string(raw) {
		t.Fatal("label not found")
	}
	dir := t.TempDir()
	fx := filepath.Join(dir, "fixture.json")
	if err := os.WriteFile(fx, []byte(mod), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	if code, msg := lab(t, "--out", out, "--fixture", fx, "--anchors", anchorsPath, "--seeds", "1", "--cycles", "1"); code != 0 {
		t.Fatal(msg)
	}
	html, _ := os.ReadFile(filepath.Join(out, "report.html"))
	if !strings.Contains(string(html), "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatal("hostile label not in the report, escaped")
	}
	low := strings.ToLower(string(html))
	for _, bad := range []string{"<script", "<img", "<a ", "<link", "<iframe", "https://", "http://", "src=", "href=", "javascript:", "url(", "@import"} {
		if strings.Contains(low, bad) {
			t.Fatalf("report contains %q", bad)
		}
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"--out"}, {"--out", t.TempDir(), "--seeds", "0"}, {"--out", t.TempDir(), "extra"}} {
		if code, _ := lab(t, args...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if code, msg := lab(t, "--out", t.TempDir(), "--fixture", "/nonexistent"); code != 1 || strings.Contains(msg, "/nonexistent") {
		t.Errorf("missing fixture: %d %q", code, msg)
	}
	if code, _ := lab(t, "--out", t.TempDir(), "--fixture", fixturePath, "--anchors", fixturePath); code != 1 {
		t.Error("a fixture accepted as anchor file")
	}
}
