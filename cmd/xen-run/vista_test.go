package main

// E15: xen-run vista prints the view of a day for the app; within the 14
// days of the draw it says neither the mode nor the requests (CTO62 bis).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

func TestVista(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	e.github = noGitHub
	id, file, d := newDraw(t, e, data)
	rec := filepath.Join(vectorV2, "recording-1.json")
	// The draw is random: the cycle runs on a llista day, where the vector
	// makes three proposals; noCycle is another day of the draw.
	listDay, noCycle := 0, 0
	for i, m := range d.Modes {
		if m == projectes.ModeList && listDay == 0 {
			listDay = d.Start + i
		} else if noCycle == 0 {
			noCycle = d.Start + i
		}
	}
	day := strconv.Itoa(listDay)
	e = at(listDay, nil)
	e.github = noGitHub
	if r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", day, "--gravacio", rec, "--sorteig", file); r.code != 0 {
		t.Fatalf("cycle: %+v", r)
	}
	journal := filepath.Join(data, id)
	before := tree(t, journal)
	view := func(e env, args ...string) (vista.Day, string) {
		t.Helper()
		r := sh(t, e, append([]string{"vista", "--data", data, "--xen", id}, args...)...)
		if r.code != 0 || r.errs != "" {
			t.Fatalf("vista %v: %+v", args, r)
		}
		var v vista.Day
		dec := json.NewDecoder(strings.NewReader(r.out))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("vista %v: %v\n%s", args, err, r.out)
		}
		return v, r.out
	}
	// Within the draw: findings, but no mode, requests, reads or agenda.
	v, out := view(e, "--sorteig", file)
	if !v.Blind || v.State != vista.StateFindings || len(v.Findings) != 3 || v.Agenda != nil || v.Hidden == nil ||
		v.Hidden.Until != projectes.Date(d.Start + projectes.DrawDays)[:10] || v.Mode != "" || v.Requests != nil || v.Looked != nil || v.Read != nil {
		t.Fatalf("blind view: %s", out)
	}
	first := v.Findings[0].Seq
	for _, w := range []string{"agenda", "llista", "peticions", "sintetic/beta"} {
		if strings.Contains(out, w) {
			t.Fatalf("blind view says %q: %s", w, out)
		}
	}
	// Without the draw, or after its 14 days by the clock, the view says all.
	after := at(d.Start+projectes.DrawDays, nil)
	for _, args := range [][]string{{"--day", day}, {"--day", day, "--sorteig", file}} {
		v, out = view(after, args...)
		if v.Blind || v.Agenda == nil || v.Mode == "" || v.Requests == nil || *v.Requests < 1 || v.Hidden != nil {
			t.Fatalf("view %v: %s", args, out)
		}
	}
	// The last day of the draw is still blind; a day with no cycle says so.
	if v, out = view(at(d.Start+projectes.DrawDays-1, nil), "--day", day, "--sorteig", file); !v.Blind || v.Mode != "" {
		t.Fatalf("last day of the draw: %s", out)
	}
	if v, out = view(e, "--day", strconv.Itoa(noCycle), "--sorteig", file); v.State != vista.StateNoCycle || len(v.Findings) != 0 {
		t.Fatalf("no cycle: %s", out)
	}
	// An answer shows in the view.
	if r := sh(t, e, "resposta", "--data", data, "--xen", id, "--proposta", strconv.Itoa(first), "--resposta", "si"); r.code != 0 {
		t.Fatalf("resposta: %+v", r)
	}
	before = tree(t, journal)
	if v, out = view(e, "--sorteig", file); v.Findings[0].Answer != "si" || v.ToDo != 2 {
		t.Fatalf("answered: %s", out)
	}
	// vista writes nothing.
	if after := tree(t, journal); len(before) == 0 || !equalTrees(after, before) {
		t.Fatal("vista changed the journal")
	}
	// A changed draw is refused, as by every command; so is a bad day.
	other := filepath.Join(t.TempDir(), "sorteig.json")
	if err := os.WriteFile(other, projectes.EncodeDraw(projectes.NewDraw(id, d.Start, d.Seed+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := sh(t, e, "vista", "--data", data, "--xen", id, "--sorteig", other, "--empremta", file+".sha256"); r.code != 1 || !strings.Contains(r.errs, "sorteig_no_coincideix") {
		t.Fatalf("changed draw: %+v", r)
	}
	if r := sh(t, e, "vista", "--data", data, "--xen", id, "--day", "-1"); r.code != 2 {
		t.Fatalf("bad day: %+v", r)
	}
}
