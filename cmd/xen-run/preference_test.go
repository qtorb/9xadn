package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
)

// G4 (CTO35): after a per_aqui_no, show breaks the score down with the
// preference of the group: −250 on the day of the answer, 50 less per new day
// (Oblit 2), so pref −15 two days later.
// The answer goes through app.Respondre: xen-run feedback is B5's. Synthetic.
func TestPreferenceInShow(t *testing.T) {
	dir := t.TempDir()
	cmd := func(args ...string) result { return inproc(append(args, "--data", dir)...) }
	must(t, cmd("new", "--life", lifeFile(t), "--day", "1"))
	must(t, cmd("anchor", "--xen", xen, "--qid", anchorA, "--text", anchorText))
	day := 1
	j, err := files.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	find := 0
	for ; find == 0 && day <= 6; day++ {
		must(t, cmd("cycle", "--xen", xen, "--day", strconv.Itoa(day), "--fixture", fixturePth))
		tr, _, _, err := j.Load(xen)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range tr.Events {
			if e.Kind == explore.KindFinding {
				find = e.Seq
			}
		}
	}
	if find == 0 {
		t.Fatal("no troballa in 6 synthetic cycles")
	}
	if err := app.Respondre(j, fixed.Clock(day-1), xen, find, "no"); err != app.ErrBadAnswer {
		t.Fatalf("a bad answer: %v", err)
	}
	if err := app.Respondre(j, fixed.Clock(day-1), xen, find+1, "guarda"); err != app.ErrNoFinding {
		t.Fatalf("an answer to a pas: %v", err)
	}
	if err := app.Respondre(j, fixed.Clock(day-1), xen, find, "per_aqui_no"); err != nil {
		t.Fatal(err)
	}
	for d := day; d < day+4; d++ {
		must(t, cmd("cycle", "--xen", xen, "--day", strconv.Itoa(d), "--fixture", fixturePth))
	}
	out := must(t, cmd("show", "--xen", xen))
	if !strings.Contains(out, "pref -15·") || !strings.Contains(out, `resposta "per_aqui_no"`) {
		t.Fatalf("show lacks the preference:\n%s", out)
	}
	if v := must(t, cmd("verify", "--xen", xen)); !strings.Contains(v, "verificat") {
		t.Fatal(v)
	}
}
