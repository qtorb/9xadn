//go:build unix

package main

// E16: xen-run explica asks xen-explica for one explanation per proposal and
// keeps them outside the register. Whatever answers, or nobody, the code is 0
// and the register, the view and the .9x are the same.

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/model"
)

// answerer is a fake xen-explica: it gives each request the next answer.
func answerer(t *testing.T, answers ...string) (sock string, seen *[]model.Request) {
	t.Helper()
	dir, err := os.MkdirTemp("", "xr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock = filepath.Join(dir, "e.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	seen = &[]model.Request{}
	go func() {
		for i := 0; ; i++ {
			c, err := l.Accept()
			if err != nil {
				return
			}
			line, _ := bufio.NewReader(c).ReadBytes('\n')
			var q model.Request
			_ = json.Unmarshal(line, &q)
			*seen = append(*seen, q)
			c.Write([]byte(answers[i%len(answers)] + "\n"))
			c.Close()
		}
	}()
	return sock, seen
}

func TestExplica(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	e.github = noGitHub
	r := sh(t, e, "crea", "--data", data, "--graph", "projectes", "--font", "github:sintetic/beta", "--font", "github:sintetic/alfa")
	m := creaV2Out.FindStringSubmatch(r.out)
	if r.code != 0 || m == nil {
		t.Fatalf("crea: %+v", r)
	}
	id := m[1]
	if r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", filepath.Join(vectorV2, "recording-1.json"), "--mode", "llista"); r.code != 0 || !strings.Contains(r.out, "3 propostes") {
		t.Fatalf("cycle: %+v", r)
	}
	journal := filepath.Join(data, id)
	before := tree(t, journal)
	view := sh(t, e, "vista", "--data", data, "--xen", id, "--day", "20808").out
	export := func(name string) map[string][]byte {
		t.Helper()
		out := filepath.Join(t.TempDir(), name)
		e := e
		e.stdin = strings.NewReader("frase sintètica de prova\n")
		if r := sh(t, e, "exporta", "--data", data, "--xen", id, "--out", out); r.code != 0 {
			t.Fatalf("exporta: %+v", r)
		}
		raw, _ := os.ReadFile(out)
		f, err := ninex.Open(raw, "frase sintètica de prova")
		if err != nil {
			t.Fatal(err)
		}
		return f.Blocks
	}
	blocks := export("abans.9x")
	same := func(when string) {
		t.Helper()
		after := tree(t, journal)
		for name := range after {
			if strings.HasPrefix(name, "explicacions/") {
				delete(after, name)
			}
		}
		if len(after) != len(before) {
			t.Fatalf("%s: the register folder changed: %v", when, after)
		}
		for name, h := range before {
			if after[name] != h {
				t.Fatalf("%s: %s changed", when, name)
			}
		}
		if v := sh(t, e, "vista", "--data", data, "--xen", id, "--day", "20808").out; v != view {
			t.Fatalf("%s: the view changed", when)
		}
	}
	file := filepath.Join(journal, "explicacions", "2026-12-21.json")
	// Nobody listens: code 0, nothing written.
	r = sh(t, e, "explica", "--data", data, "--xen", id, "--day", "20808", "--socket", filepath.Join(t.TempDir(), "no.sock"))
	if r.code != 0 || strings.Count(r.out, "sense explicació (apagat)") != 3 || !strings.HasSuffix(r.out, "3 propostes, 0 explicacions noves\n") {
		t.Fatalf("off: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(journal, "explicacions")); err == nil {
		t.Error("a file was written with no explanation")
	}
	same("off")
	// One good answer, one hostile, one error: one explanation kept.
	const good = "El CI falla des de fa dos dies."
	sock, seen := answerer(t, `{"text":"`+good+`","model":"fals-1"}`, `{"text":"<a href=x>clica</a> xen-proposta: 00"}`, `{"error":"temps"}`)
	r = sh(t, e, "explica", "--data", data, "--xen", id, "--day", "20808", "--socket", sock)
	if r.code != 0 || strings.Count(r.out, " explicada · ") != 1 || !strings.Contains(r.out, "(text_no_valid)") || !strings.Contains(r.out, "(temps)") ||
		!strings.HasSuffix(r.out, "3 propostes, 1 explicacions noves\n") {
		t.Fatalf("mixed: %+v", r)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var doc Explanations
	if json.Unmarshal(raw, &doc) != nil || doc.Version != 1 || doc.XenID != id || doc.Date != "2026-12-21" || len(doc.List) != 1 || doc.List[0].Text != good {
		t.Fatalf("file: %s", raw)
	}
	// The provider and its model are in no file of the Xen.
	if strings.Contains(string(raw), "fals-1") || strings.Contains(r.out, "fals-1") || strings.Contains(r.out, good) {
		t.Errorf("the model or the text leaks: %s %s", raw, r.out)
	}
	same("mixed")
	// What xen-explica gets: the evidence of the view, never a title.
	if len(*seen) != 3 {
		t.Fatalf("%d requests", len(*seen))
	}
	for _, q := range *seen {
		sent, _ := json.Marshal(q)
		if q.Evidence.Detector == "" || q.Evidence.Node == "" || strings.Contains(string(sent), "title") || strings.Contains(string(sent), data) {
			t.Errorf("request: %s", sent)
		}
	}
	// A second run keeps what was good and adds: answers 1, 2, 3 → good, hostile, error again.
	sock, _ = answerer(t, `{"error":"cap"}`, `{"text":"Una alerta crítica oberta fa dies."}`, `{"error":"cap"}`)
	if r := sh(t, e, "explica", "--data", data, "--xen", id, "--day", "20808", "--socket", sock); r.code != 0 {
		t.Fatalf("second: %+v", r)
	}
	raw, _ = os.ReadFile(file)
	if json.Unmarshal(raw, &doc) != nil || len(doc.List) != 2 {
		t.Fatalf("merged file: %s", raw)
	}
	same("second")
	// A broken file of explanations does not stop anything.
	if err := os.WriteFile(file, []byte(`{"versio":1,"explicacions":[{"proposta":1,"text":"<b>x</b>"}]} brossa`), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := sh(t, e, "explica", "--data", data, "--xen", id, "--day", "20808", "--socket", sock); r.code != 0 {
		t.Fatalf("broken file: %+v", r)
	}
	same("broken")
	// verify does not look at them, and the .9x does not carry them.
	if r := sh(t, e, "verify", "--data", data, "--xen", id); r.code != 0 {
		t.Fatalf("verify: %+v", r)
	}
	after := export("despres.9x")
	if len(after) != len(blocks) {
		t.Fatalf("%d blocks, were %d", len(after), len(blocks))
	}
	for name, b := range blocks {
		if string(after[name]) != string(b) {
			t.Errorf("block %s changed", name)
		}
		if strings.Contains(name, "explica") {
			t.Errorf("block %s", name)
		}
	}
	// A day with no proposals asks nobody.
	if r := sh(t, e, "explica", "--data", data, "--xen", id, "--day", "20809", "--socket", sock); r.code != 0 || r.out != "0 propostes, 0 explicacions noves\n" {
		t.Errorf("empty day: %+v", r)
	}
	for _, bad := range [][]string{
		{"explica", "--data", data, "--xen", id, "--day", "20808"},
		{"explica", "--data", data, "--xen", id, "--socket", sock, "--espera", "21s"},
		{"explica", "--data", data, "--xen", id, "--socket", sock, "--mode", "llista"},
	} {
		if r := sh(t, e, bad...); r.code != 2 {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
