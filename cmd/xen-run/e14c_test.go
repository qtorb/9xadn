package main

// E14c (CTO62 bis): the draw is hidden until the 13/1 behind its empremta,
// and within its 14 days no output says the mode or the requests.

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

var requestsOut = regexp.MustCompile(`\d+ peticions`)

func newDraw(t *testing.T, e env, data string) (id, file string, d projectes.Draw) {
	t.Helper()
	r := sh(t, e, "crea", "--data", data, "--graph", "projectes", "--font", "github:sintetic/alfa", "--font", "github:sintetic/beta")
	id = strings.SplitN(r.out, "\n", 2)[0]
	file = filepath.Join(t.TempDir(), "sorteig.json")
	if r := sh(t, e, "sorteig", "--data", data, "--xen", id, "--inici", "2026-12-21", "--out", file); r.code != 0 || !strings.Contains(r.out, "empremta: "+file+".sha256") {
		t.Fatalf("sorteig: %+v", r)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if d, err = projectes.ParseDraw(raw); err != nil {
		t.Fatal(err)
	}
	return id, file, d
}

func TestDrawEmpremta(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	e.github = noGitHub
	id, file, d := newDraw(t, e, data)
	for name, want := range map[string]os.FileMode{file: 0o600, file + ".sha256": 0o644} {
		if fi, err := os.Stat(name); err != nil || fi.Mode().Perm() != want {
			t.Fatalf("%s: %v %v", name, fi.Mode(), err)
		}
	}
	raw, _ := os.ReadFile(file)
	sum, _ := os.ReadFile(file + ".sha256")
	if string(sum) != string(projectes.EncodeDigest(raw, "sorteig.json")) || !regexp.MustCompile(`^[0-9a-f]{64}  sorteig\.json\n$`).Match(sum) {
		t.Fatalf("empremta %q", sum)
	}
	// sha256sum -c checks the revealed file (step 6 of the runbook).
	if path, err := exec.LookPath("sha256sum"); err == nil {
		c := exec.Command(path, "-c", "sorteig.json.sha256")
		c.Dir = filepath.Dir(file)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("sha256sum -c: %v %s", err, out)
		}
	}
	// No second draw, not even beside a lost draw file.
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if r := sh(t, e, "sorteig", "--data", data, "--xen", id, "--inici", "2026-12-21", "--out", file); r.code != 1 || !strings.Contains(r.errs, "exists") {
		t.Fatalf("second sorteig: %+v", r)
	}
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	// (a) A draw changed after its empremta: the other mode on day 1, a
	// well-formed draw of the same Xen, refused by every command.
	var seed uint64
	for seed = 1; projectes.NewDraw(id, 20808, seed).Modes[0] == d.Modes[0]; seed++ {
	}
	changed := filepath.Join(t.TempDir(), "sorteig.json")
	if err := os.WriteFile(changed, projectes.EncodeDraw(projectes.NewDraw(id, 20808, seed)), 0o600); err != nil {
		t.Fatal(err)
	}
	rec := filepath.Join(vectorV2, "recording-1.json")
	stale := file + ".sha256"
	for _, args := range [][]string{
		{"cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", rec, "--sorteig", changed, "--empremta", stale},
		{"cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", rec, "--sorteig", changed}, // no empremta beside it
		{"tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:sintetic/beta", "--sorteig", changed, "--empremta", stale},
		{"verify", "--data", data, "--xen", id, "--sorteig", changed, "--empremta", stale},
	} {
		if r := sh(t, e, args...); r.code != 1 || !strings.Contains(r.errs, "sorteig_no_coincideix") {
			t.Errorf("%v: %+v", args[0], r)
		}
	}
	// Even paused, tick refuses a changed draw: it must not wait for the represa.
	if r := sh(t, e, "pause", "--data", data, "--xen", id, "--day", "20808"); r.code != 0 {
		t.Fatalf("pause: %+v", r)
	}
	if r := sh(t, e, "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:sintetic/beta", "--sorteig", changed, "--empremta", stale); r.code != 1 || !strings.Contains(r.errs, "sorteig_no_coincideix") {
		t.Fatalf("paused tick with a changed draw: %+v", r)
	}
	if r := sh(t, e, "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:sintetic/beta", "--sorteig", file); r.code != 0 || !strings.Contains(r.out, "pausa") {
		t.Fatalf("paused tick: %+v", r)
	}
	if r := sh(t, e, "resume", "--data", data, "--xen", id, "--day", "20808"); r.code != 0 {
		t.Fatalf("resume: %+v", r)
	}
	// A damaged empremta, and --empremta without --sorteig.
	bad := filepath.Join(t.TempDir(), "x.sha256")
	if err := os.WriteFile(bad, []byte(strings.ToUpper(string(sum))), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := sh(t, e, "verify", "--data", data, "--xen", id, "--sorteig", file, "--empremta", bad); r.code != 1 || !strings.Contains(r.errs, "sorteig_no_coincideix") {
		t.Fatalf("damaged empremta: %+v", r)
	}
	if r := sh(t, e, "verify", "--data", data, "--xen", id, "--empremta", stale); r.code != 2 {
		t.Fatalf("--empremta alone: %+v", r)
	}
	// The draw with the empremta in the repo, named by --empremta, works.
	repo := filepath.Join(t.TempDir(), "validacio")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "sorteig.sha256"), sum, 0o644); err != nil {
		t.Fatal(err)
	}
	if r := sh(t, e, "verify", "--data", data, "--xen", id, "--sorteig", file, "--empremta", filepath.Join(repo, "sorteig.sha256")); r.code != 0 {
		t.Fatalf("verify with the empremta of the repo: %+v", r)
	}
}

// (b) and (c): within the 14 days, in both modes, no output says the mode or
// the requests; outside, a cycle says its requests as before.
func TestDrawBlind(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	raw, err := os.ReadFile(filepath.Join(vectorV2, "recording-1.json"))
	if err != nil {
		t.Fatal(err)
	}
	e.github = func([]string) (font.Font, error) {
		f, _, err := font.Load(raw)
		return f, err
	}
	id, file, d := newDraw(t, e, data)
	firstOf := func(m string) int {
		for i, x := range d.Modes {
			if x == m {
				return d.Start + i
			}
		}
		t.Fatalf("no %s day", m)
		return 0
	}
	rec := filepath.Join(vectorV2, "recording-1.json")
	days := []int{firstOf(projectes.ModeAgenda), firstOf(projectes.ModeList)}
	if days[0] > days[1] {
		days[0], days[1] = days[1], days[0]
	}
	blind := func(what string, r result) {
		t.Helper()
		all := r.out + r.errs
		if r.code != 0 || strings.Contains(all, "agenda") || strings.Contains(all, "llista") || strings.Contains(all, "peticions") || requestsOut.MatchString(all) {
			t.Fatalf("%s says the mode or the requests: %+v", what, r)
		}
	}
	// One day by cycle (a recording), the other by tick (the clock).
	r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", strconv.Itoa(days[0]), "--gravacio", rec, "--sorteig", file)
	blind("cycle", r)
	if !strings.HasPrefix(r.out, "cicle 1: ") || !strings.Contains(r.out, " fallides, ") {
		t.Fatalf("cycle: %+v", r)
	}
	e2 := at(days[1], nil)
	e2.github = e.github
	r = sh(t, e2, "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:sintetic/beta", "--sorteig", file)
	blind("tick", r)
	if !strings.HasPrefix(r.out, "cicle 2: ") {
		t.Fatalf("tick: %+v", r)
	}
	blind("show", sh(t, e, "show", "--data", data, "--xen", id))
	// Within the 14 days, show --sorteig gives a failed source's code, not its node.
	r = sh(t, e, "show", "--data", data, "--xen", id, "--sorteig", file)
	blind("show --sorteig", r)
	if !strings.Contains(r.out, "font_fallida no_gravat") || strings.Contains(r.out, "font_fallida gh:") {
		t.Fatalf("show --sorteig within the draw: %+v", r)
	}
	after := at(d.Start+projectes.DrawDays, nil)
	if r := sh(t, after, "show", "--data", data, "--xen", id, "--sorteig", file); r.code != 0 || !strings.Contains(r.out, "font_fallida gh:sintetic/") {
		t.Fatalf("show --sorteig after the draw: %+v", r)
	}
	// Within the 14 days --mode with --sorteig is refused the same way,
	// whichever mode it names: the answer is no oracle of the draw.
	var first result
	for i, m := range []string{projectes.ModeAgenda, projectes.ModeList} {
		r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", strconv.Itoa(days[1]+1), "--gravacio", rec, "--sorteig", file, "--mode", m)
		if r.code != 1 || !strings.Contains(r.errs, "bad_flags") || r.out != "" {
			t.Fatalf("--mode %s with --sorteig: %+v", m, r)
		}
		if i == 0 {
			first = r
		} else if r.errs != first.errs {
			t.Fatalf("the refusal depends on the mode: %q, %q", first.errs, r.errs)
		}
		e3 := at(days[1]+1, nil)
		e3.github = e.github
		r = sh(t, e3, "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:sintetic/beta", "--sorteig", file, "--mode", m)
		if r.code != 1 || r.errs != first.errs {
			t.Fatalf("tick --mode %s with --sorteig: %+v", m, r)
		}
	}
	// (c) After the 14 days, with --mode, the requests are said again.
	r = sh(t, e, "cycle", "--data", data, "--xen", id, "--day", strconv.Itoa(d.Start+projectes.DrawDays), "--gravacio", rec, "--sorteig", file, "--mode", "llista")
	if r.code != 0 || !requestsOut.MatchString(r.out) {
		t.Fatalf("cycle after the draw: %+v", r)
	}
	// verify within the draw says neither the events nor the nodes; from the
	// day after the draw, by the clock, it says them again.
	r = sh(t, e, "verify", "--data", data, "--xen", id, "--sorteig", file)
	blind("verify", r)
	if !strings.Contains(r.out, "3 cicles") || strings.Contains(r.out, "esdeveniments") || strings.Contains(r.out, "nodes") {
		t.Fatalf("verify within the draw: %+v", r)
	}
	last := at(d.Start+projectes.DrawDays-1, nil)
	if r := sh(t, last, "verify", "--data", data, "--xen", id, "--sorteig", file); r.code != 0 || strings.Contains(r.out, "esdeveniments") {
		t.Fatalf("verify on the last day of the draw: %+v", r)
	}
	after = at(d.Start+projectes.DrawDays, nil)
	if r := sh(t, after, "verify", "--data", data, "--xen", id, "--sorteig", file); r.code != 0 || !strings.Contains(r.out, "3 cicles") || !strings.Contains(r.out, "esdeveniments") {
		t.Fatalf("verify after the draw: %+v", r)
	}
}
