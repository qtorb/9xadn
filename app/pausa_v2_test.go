package app_test

import (
	"errors"
	"testing"

	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/projectes"
)

// A pausa stops the cycles of a Xen over projects until its represa; the
// person's answers still go in, and verify replays it all.
func TestPausaV2(t *testing.T) {
	j, id, _ := newProjectes(t, "github:sintetic/alfa", "github:sintetic/beta")
	res, err := app.CicleProjectes(ctx, j, world(t, day0), today(day0), id, projectes.ModeList)
	if err != nil || len(res.Proposals) == 0 {
		t.Fatalf("cycle 1: %+v %v", res, err)
	}
	if err := app.ReprendreV2(j, today(day0), id); !errors.Is(err, app.ErrNotPaused) {
		t.Fatalf("represa without pausa: %v", err)
	}
	if err := app.PausarV2(j, today(day0+1), id); err != nil {
		t.Fatal(err)
	}
	if err := app.PausarV2(j, today(day0+1), id); !errors.Is(err, app.ErrPaused) {
		t.Fatalf("second pausa: %v", err)
	}
	if p, err := app.PausadaV2(j, id); err != nil || !p {
		t.Fatalf("paused: %v %v", p, err)
	}
	// No cycle, and the source is not read: a source that fails on any read.
	if _, err := app.CicleProjectes(ctx, j, synth{}, today(day0+2), id, projectes.ModeAgenda); !errors.Is(err, app.ErrPaused) {
		t.Fatalf("cycle while paused: %v", err)
	}
	if err := app.RespondreV2(j, today(day0+2), id, res.Proposals[0].Seq, projectes.AnswerYes); err != nil {
		t.Fatalf("answer while paused: %v", err)
	}
	if err := app.ReprendreV2(j, today(day0+3), id); err != nil {
		t.Fatal(err)
	}
	res2, err := app.CicleProjectes(ctx, j, world(t, day0, 3), today(day0+3), id, projectes.ModeList)
	if err != nil || res2.Cycle != 2 {
		t.Fatalf("cycle after represa: %+v %v", res2, err)
	}
	rep, err := app.VerificarV2(j, id)
	if err != nil || rep.Cycles != 2 {
		t.Fatalf("verify %+v %v", rep, err)
	}
	tr, _, _, _ := j.LoadV2(id)
	var kinds []string
	for _, e := range tr.Events {
		if e.Kind == projectes.KindPause || e.Kind == projectes.KindResume {
			kinds = append(kinds, e.Kind)
			if e.Cycle != 0 {
				t.Fatalf("%s inside a cycle", e.Kind)
			}
		}
	}
	if len(kinds) != 2 {
		t.Fatalf("pausa and represa: %v", kinds)
	}
}
