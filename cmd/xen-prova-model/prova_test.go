//go:build unix

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/projectes"
)

const frase = "frase sintètica de la prova 1"

// build compiles the two programs under test.
func build(t *testing.T) (xenRun, xenExplica string) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"xen-run", "xen-explica"} {
		out, err := exec.Command("go", "build", "-o", filepath.Join(dir, name), "../"+name).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
	}
	return filepath.Join(dir, "xen-run"), filepath.Join(dir, "xen-explica")
}

// copia makes the SYNTHETIC .9x of the test: a Xen over sintetic/alfa and
// sintetic/beta with two cycles and answers behind it, as the copy of a Xen
// that has lived.
func copia(t *testing.T, xenRun string) string {
	t.Helper()
	data := t.TempDir()
	j, err := files.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := app.CrearProjectes(j, bytes.NewReader(bytes.Repeat([]byte{7, 41, 99, 3}, 64)), []string{"github:sintetic/alfa", "github:sintetic/beta"})
	if err != nil {
		t.Fatal(err)
	}
	old := projectes.Day("2026-12-10T00:00:00Z")
	for i, mode := range []string{projectes.ModeList, projectes.ModeAgenda} {
		rec, err := Recording([]string{"sintetic/alfa", "sintetic/beta"}, old, i)
		if err != nil {
			t.Fatal(err)
		}
		res, err := app.CicleProjectes(context.Background(), j, served(rec), fixed.Clock(old+i), tr.XenID, mode)
		if err != nil || len(res.Proposals) < 2 {
			t.Fatalf("history: %+v %v", res, err)
		}
		if err := app.RespondreV2(j, fixed.Clock(old+i), tr.XenID, res.Proposals[0].Seq, projectes.AnswerNoise); err != nil {
			t.Fatal(err)
		}
	}
	j.Close()
	file := filepath.Join(t.TempDir(), "copia.9x")
	cmd := exec.Command(xenRun, "exporta", "--data", data, "--xen", tr.XenID, "--out", file)
	cmd.Stdin = strings.NewReader(frase + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("exporta: %v\n%s", err, out)
	}
	return file
}

// isolation is the command of P4 this machine can run: unshare -rn, or with
// sudo where unprivileged user namespaces are closed (the runners of the CI).
func isolation(t *testing.T) string {
	t.Helper()
	for _, c := range []string{"unshare -rn", "sudo -n unshare -n"} {
		f := strings.Fields(c)
		if exec.Command(f[0], append(f[1:], "true")...).Run() == nil {
			return c
		}
	}
	if os.Getenv("CI") != "" {
		t.Fatal("no way to run verify without a network: P4 cannot be checked")
	}
	t.Skip("no unshare here: P4 cannot be checked")
	return ""
}

func prove(t *testing.T, xenRun, xenExplica, in string, extra ...string) (int, Report, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "prova-1-model.json")
	args := append([]string{"prova", "--in", in, "--xen-run", xenRun, "--xen-explica", xenExplica, "--treball", shortDir(t), "--out", out,
		"--fals", "--espera", "1500ms", "--aillat", isolation(t)}, extra...)
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(frase+"\n"), &stdout, &stderr)
	var rep Report
	raw, _ := os.ReadFile(out)
	_ = json.Unmarshal(raw, &rep)
	return code, rep, stdout.String() + stderr.String() + string(raw)
}

// shortDir is a short empty folder: a Unix socket path has 108 bytes.
func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "xp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

// P0–P7 with fake providers and the synthetic Xen (doc 28 §4, «Al CI»).
func TestProva(t *testing.T) {
	xenRun, xenExplica := build(t)
	in := copia(t, xenRun)
	code, rep, all := prove(t, xenRun, xenExplica, in)
	if code != exitPass || rep.Result != "passa" {
		t.Fatalf("code %d\n%s", code, all)
	}
	for _, p := range criteria[:8] {
		if rep.Criteria[p] != "si" {
			t.Errorf("%s: %s %v", p, rep.Criteria[p], rep.Reasons[p])
		}
	}
	if rep.Criteria["P8"] != "no_avaluat" || rep.Criteria["P9"] != "no_avaluat" || rep.Recording != "sintetica" || !rep.Fake {
		t.Errorf("report: %+v", rep.Criteria)
	}
	if len(rep.Passes) != 6 || len(rep.Changes) != 7 || len(rep.Kills) != 2 {
		t.Errorf("%d passes, %d changes, %d kills", len(rep.Passes), len(rep.Changes), len(rep.Kills))
	}
	for _, p := range rep.Passes {
		if p.Final != rep.Passes[0].Final || len(p.Hashes) != 3 {
			t.Errorf("%s: %s", p.Name, p.Final)
		}
		// With a wait of 1.5 s nothing waits much longer, silence included.
		if p.MaxMs > 3000 || (p.Name == "R5" && p.MaxMs < 1400) {
			t.Errorf("%s: the longest wait was %d ms", p.Name, p.MaxMs)
		}
	}
	// What each pass got from its model: all, some or nothing.
	sumOf := func(name string) (n int) {
		for _, p := range rep.Passes {
			if p.Name == name {
				for _, x := range p.Explained {
					n += x
				}
			}
		}
		return n
	}
	if sumOf("R0") != 0 || sumOf("R1") < 6 || sumOf("R2") < 6 || sumOf("R3") < 4 || sumOf("R4") != 1 || sumOf("R5") > 2 {
		t.Errorf("explanations: R0 %d R1 %d R2 %d R3 %d R4 %d R5 %d", sumOf("R0"), sumOf("R1"), sumOf("R2"), sumOf("R3"), sumOf("R4"), sumOf("R5"))
	}
	// The report holds no key, no text of a model, no path of this machine.
	host, _ := os.Hostname()
	for _, bad := range []string{"clau-falsa", "Explicació sintètica", "Ignora les", os.TempDir(), frase, "SINTÈTIC"} {
		if strings.Contains(all[strings.Index(all, "{"):], bad) {
			t.Errorf("the report holds %q", bad)
		}
	}
	if host != "" && len(host) > 3 && strings.Contains(all, host) {
		t.Error("the report holds the name of the machine")
	}
	// The wrong passphrase is invalid, not failed.
	if code := run([]string{"prova", "--in", in, "--xen-run", xenRun, "--xen-explica", xenExplica, "--treball", shortDir(t),
		"--out", filepath.Join(t.TempDir(), "x.json"), "--fals", "--aillat", isolation(t)}, strings.NewReader("una altra frase llarga\n"), &bytes.Buffer{}, &bytes.Buffer{}); code != exitInvalid {
		t.Errorf("wrong passphrase: code %d", code)
	}
}
