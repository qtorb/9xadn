package main

// CLI tests over the SYNTHETIC fixture. The persistence test runs each command
// in its own process: the test binary re-executes itself (TestMain) with the
// command line in XEN_RUN_ARGS.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

const (
	xen        = "00000000-0000-4000-8000-000000000001"
	anchorA    = "Q901001"
	anchorText = "text de la curiositat que no ha de sortir als registres"
	fixturePth = "../../explore/testdata/graph/synthetic-v1.json"
)

func TestMain(m *testing.M) {
	if args := os.Getenv("XEN_RUN_ARGS"); args != "" {
		var list []string
		if err := json.Unmarshal([]byte(args), &list); err != nil {
			os.Exit(2)
		}
		os.Exit(run(context.Background(), list, os.Stdout, os.Stderr))
	}
	os.Exit(m.Run())
}

func lifeFile(t testing.TB) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "life.json")
	raw := fmt.Sprintf(`{"Version":1,"ID":%q,"Name":"Sintètic","Born":1,"DNA":[50,50,50,50,50,50,50,50,50],"Interests":[50,50,50],"Events":[]}`, xen)
	if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

type result struct {
	code      int
	out, errs string
}

// proc runs one command in a new process.
func proc(t testing.TB, args ...string) result {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	enc, _ := json.Marshal(args)
	cmd.Env = append(os.Environ(), "XEN_RUN_ARGS="+string(enc))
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

// inproc runs one command in this process.
func inproc(args ...string) result {
	var out, errb bytes.Buffer
	code := run(context.Background(), args, &out, &errb)
	return result{code, out.String(), errb.String()}
}

func must(t testing.TB, r result) string {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("exit %d: %s%s", r.code, r.out, r.errs)
	}
	return r.out
}

func tree(t testing.TB, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, _ := os.ReadFile(p)
		rel, _ := filepath.Rel(dir, p)
		out[rel] = string(b)
		return nil
	})
	return out
}

func equalTrees(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// C2: new, anchor and 3 cycles in 5 processes give the same trajectory.json
// and the same observation files as the same work in a single process.
func TestPersistAcrossProcesses(t *testing.T) {
	life := lifeFile(t)
	many := t.TempDir()
	must(t, proc(t, "new", "--data", many, "--life", life, "--day", "1"))
	must(t, proc(t, "anchor", "--data", many, "--xen", xen, "--qid", anchorA, "--text", anchorText))
	for day := 1; day <= 3; day++ {
		must(t, proc(t, "cycle", "--data", many, "--xen", xen, "--day", fmt.Sprint(day), "--fixture", fixturePth))
	}

	one := t.TempDir()
	j, err := files.Open(one)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	raw, _ := os.ReadFile(life)
	raw2, _ := os.ReadFile(fixturePth)
	d, err := fixture.Load(raw2, explore.RulesV1().Langs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.CrearXen(j, fixed.Clock(1), raw); err != nil {
		t.Fatal(err)
	}
	if err := app.Ancorar(j, xen, anchorA, anchorText); err != nil {
		t.Fatal(err)
	}
	for day := 1; day <= 3; day++ {
		if _, err := app.ExecutarCicle(context.Background(), j, &fixture.Graph{D: d}, fixed.Clock(day), xen, defaultBudget); err != nil {
			t.Fatal(err)
		}
	}
	a, b := tree(t, many), tree(t, one)
	if !equalTrees(a, b) {
		t.Fatal("five processes and one process give different files")
	}
	out := must(t, proc(t, "verify", "--data", many, "--xen", xen))
	t.Logf("synthetic: %d files identical; %s", len(a), strings.TrimSpace(out))
}

// C4 through the CLI: a second cycle on the same day writes nothing and exits
// 0; two processes at once leave one cycle and a valid journal.
func TestNoDuplicateCycles(t *testing.T) {
	dir := t.TempDir()
	must(t, inproc("new", "--data", dir, "--life", lifeFile(t), "--day", "1"))
	must(t, inproc("anchor", "--data", dir, "--xen", xen, "--qid", anchorA, "--text", anchorText))
	must(t, inproc("cycle", "--data", dir, "--xen", xen, "--day", "1", "--fixture", fixturePth))
	before := tree(t, dir)
	out := must(t, inproc("cycle", "--data", dir, "--xen", xen, "--day", "1", "--fixture", fixturePth))
	if !strings.Contains(out, "no s'ha escrit res") || !equalTrees(before, tree(t, dir)) {
		t.Fatalf("second cycle on day 1: %q", out)
	}
	var wg sync.WaitGroup
	codes, errs := make([]int, 2), make([]string, 2)
	for i := range 2 {
		wg.Go(func() {
			r := proc(t, "cycle", "--data", dir, "--xen", xen, "--day", "2", "--fixture", fixturePth)
			codes[i], errs[i] = r.code, r.errs
		})
	}
	wg.Wait()
	for i := range 2 {
		if codes[i] != 0 && !strings.Contains(errs[i], "xen-run: busy") {
			t.Fatalf("process %d: exit %d %s", i, codes[i], errs[i])
		}
	}
	j, _ := files.Open(dir)
	defer j.Close()
	tr, _, _, err := j.Load(xen)
	if err != nil {
		t.Fatal(err)
	}
	cycles := map[int]int{}
	for _, e := range tr.Events {
		cycles[e.Day] = max(cycles[e.Day], e.Cycle)
	}
	if cycles[2] != 2 || tr.Events[len(tr.Events)-1].Cycle != 2 {
		t.Fatalf("cycles by day: %v", cycles)
	}
	must(t, inproc("verify", "--data", dir, "--xen", xen))
	t.Logf("two processes on day 2: exit codes %v", codes)
}

// C9, logs: stderr carries only a code and, at most, a seq; never the anchor
// text, a label or a path.
func TestLogs(t *testing.T) {
	dir := t.TempDir()
	must(t, inproc("new", "--data", dir, "--life", lifeFile(t), "--day", "1"))
	must(t, inproc("anchor", "--data", dir, "--xen", xen, "--qid", anchorA, "--text", anchorText))
	must(t, inproc("cycle", "--data", dir, "--xen", xen, "--day", "1", "--fixture", fixturePth))
	must(t, inproc("anchor", "--data", dir, "--xen", xen, "--qid", "Q902001", "--text", anchorText))
	line := regexp.MustCompile(`^xen-run: [a-z_]+( \([^)]*\))?$`)
	var all []string
	for _, args := range [][]string{
		{"anchor", "--data", dir, "--xen", xen, "--qid", anchorA, "--text", anchorText},
		{"anchor", "--data", dir, "--xen", xen, "--qid", "Q0", "--text", anchorText},
		{"resume", "--data", dir, "--xen", xen, "--day", "2"},
		{"cycle", "--data", dir, "--xen", "00000000-0000-4000-8000-000000000009", "--day", "2", "--fixture", fixturePth},
		{"cycle", "--data", dir, "--xen", xen, "--day", "0", "--fixture", fixturePth},
		{"new", "--data", dir, "--life", lifeFile(t), "--day", "1"},
		{"new", "--data", dir, "--life", "/nonexistent", "--day", "1"},
		{"bogus"},
	} {
		r := inproc(args...)
		code, errs := r.code, r.errs
		if code == 0 {
			t.Errorf("%v: accepted", args)
		}
		for _, l := range strings.Split(strings.TrimSpace(errs), "\n") {
			if l == "" {
				continue
			}
			all = append(all, l)
			if !line.MatchString(l) && !strings.HasPrefix(l, "xen-run: busy") && !strings.HasPrefix(l, "xen-run: usage") {
				t.Errorf("%v: log line %q", args, l)
			}
			if strings.Contains(l, "curiositat") || strings.Contains(l, dir) || strings.Contains(l, "«") {
				t.Errorf("%v: data in the log: %q", args, l)
			}
		}
	}
	t.Logf("log lines: %q", all)
}

func TestShow(t *testing.T) {
	dir := t.TempDir()
	must(t, inproc("new", "--data", dir, "--life", lifeFile(t), "--day", "1"))
	must(t, inproc("anchor", "--data", dir, "--xen", xen, "--qid", anchorA, "--text", anchorText))
	for day := 1; day <= 4; day++ {
		must(t, inproc("cycle", "--data", dir, "--xen", xen, "--day", fmt.Sprint(day), "--fixture", fixturePth))
	}
	out := must(t, inproc("show", "--data", dir, "--xen", xen))
	for _, want := range []string{" pas ", " via P", " = ", "pressupost 60", "dades sintètiques"} {
		if !strings.Contains(out, want) {
			t.Errorf("show lacks %q", want)
		}
	}
	if strings.Contains(out, "TROBALLA") && !strings.Contains(out, "camí: "+anchorA) {
		t.Error("troballa without its path")
	}
	t.Logf("show, first lines:\n%s", strings.Join(strings.SplitN(out, "\n", 6)[:5], "\n"))
}
