package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/font"
)

// pause and resume of a Xen over projects; a paused tick reads nothing and
// does not fail the daily timer.
func TestProjectesPausa(t *testing.T) {
	data := t.TempDir()
	e := at(20808, nil)
	read := 0
	e.github = func([]string) (font.Font, error) { read++; return nil, nil }
	r := sh(t, e, "crea", "--data", data, "--graph", "projectes", "--font", "github:sintetic/alfa", "--font", "github:sintetic/beta")
	id := strings.SplitN(r.out, "\n", 2)[0]
	rec := filepath.Join(vectorV2, "recording-1.json")
	if r := sh(t, e, "resume", "--data", data, "--xen", id, "--day", "20808"); r.code != 1 || !strings.Contains(r.errs, "not_paused") {
		t.Fatalf("resume without pause: %+v", r)
	}
	// M1: without --day, a Xen over projects takes the day of the clock.
	if r := sh(t, e, "pause", "--data", data, "--xen", id, "--day", "-1"); r.code != 2 {
		t.Fatalf("pause --day -1: %+v", r)
	}
	if r := sh(t, e, "pause", "--data", data, "--xen", id); r.code != 0 || !strings.Contains(r.out, "pausa") {
		t.Fatalf("pause without --day: %+v", r)
	}
	if r := sh(t, e, "show", "--data", data, "--xen", id); !strings.Contains(r.out, "pausa · dia 20808") {
		t.Fatalf("the pause is not dated today: %+v", r)
	}
	if r := sh(t, e, "resume", "--data", data, "--xen", id); r.code != 0 {
		t.Fatalf("resume without --day: %+v", r)
	}
	if r := sh(t, e, "pause", "--data", data, "--xen", id, "--day", "20808"); r.code != 0 || !strings.Contains(r.out, "pausa") {
		t.Fatalf("pause: %+v", r)
	}
	if r := sh(t, e, "pause", "--data", data, "--xen", id, "--day", "20808"); r.code != 1 || !strings.Contains(r.errs, "paused") {
		t.Fatalf("second pause: %+v", r)
	}
	if r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20808", "--gravacio", rec, "--mode", "llista"); r.code != 1 || !strings.Contains(r.errs, "paused") {
		t.Fatalf("cycle while paused: %+v", r)
	}
	tick := []string{"tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--permet", "github:sintetic/beta", "--mode", "llista"}
	if r := sh(t, e, tick...); r.code != 0 || !strings.Contains(r.out, "pausa") || read != 0 {
		t.Fatalf("tick while paused: %+v, %d sources made", r, read)
	}
	// The fence still holds while paused.
	if r := sh(t, e, "tick", "--data", data, "--xen", id, "--permet", "github:sintetic/alfa", "--mode", "llista"); r.code != 1 || !strings.Contains(r.errs, "font_no_permesa") {
		t.Fatalf("fence while paused: %+v", r)
	}
	if r := sh(t, e, "resume", "--data", data, "--xen", id, "--day", "20809"); r.code != 0 {
		t.Fatalf("resume: %+v", r)
	}
	if r := sh(t, e, "cycle", "--data", data, "--xen", id, "--day", "20809", "--gravacio", rec, "--mode", "llista"); r.code != 0 || !strings.HasPrefix(r.out, "cicle 1: ") {
		t.Fatalf("cycle after resume: %+v", r)
	}
	if r := sh(t, e, "verify", "--data", data, "--xen", id); r.code != 0 {
		t.Fatalf("verify: %+v", r)
	}
	r = sh(t, e, "show", "--data", data, "--xen", id)
	if r.code != 0 || !strings.Contains(r.out, "pausa · dia 20808") || !strings.Contains(r.out, "represa · dia 20809") {
		t.Fatalf("show: %+v", r)
	}
	// Commands v1 that have no v2 meaning still say so.
	if r := sh(t, e, "anchor", "--data", data, "--xen", id, "--qid", "Q1", "--text", "x"); r.code != 1 || !strings.Contains(r.errs, "journal_v2") {
		t.Fatalf("anchor: %+v", r)
	}
}
