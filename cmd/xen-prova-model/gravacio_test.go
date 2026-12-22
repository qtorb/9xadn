//go:build unix

package main

import (
	"context"
	"crypto/rand"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/projectes"
)

// The traps of doc 28 §1: with any DNA and any order of modes, every day of
// the synthetic world gives two new proposals or more and no failed source,
// and the register verifies.
func TestRecordingAnyDNA(t *testing.T) {
	start := projectes.Day("2026-12-25T00:00:00Z")
	answers := []string{projectes.AnswerYes, projectes.AnswerLater, projectes.AnswerNoise}
	// Eight DNA with the two sources of the test, and two with each other
	// list: the whole run counts against the time limit of the CI.
	for set, repos := range [][]string{{"sintetic/alfa", "sintetic/beta"}, {"sintetic/alfa"}, {"sintetic/a", "sintetic/b", "sintetic/c"}} {
		dnas := 8
		if set > 0 {
			dnas = 2
		}
		var src []string
		for _, r := range repos {
			src = append(src, "github:"+r)
		}
		for n := 0; n < dnas; n++ {
			j, err := files.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			tr, err := app.CrearProjectes(j, rand.Reader, src)
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < recordDays; i++ {
				rec, err := Recording(repos, start, i)
				if err != nil || !rec.Synthetic {
					t.Fatal(err)
				}
				mode := []string{projectes.ModeAgenda, projectes.ModeList}[(i+n)%2]
				res, err := app.CicleProjectes(context.Background(), j, served(rec), fixed.Clock(start+i), tr.XenID, mode)
				if err != nil || res.Failures != 0 || len(res.Proposals) < 2 {
					t.Fatalf("%v DNA %v day %d %s: %d failures, %d proposals, %v", repos, tr.DNA, i+1, mode, res.Failures, len(res.Proposals), err)
				}
				for k, p := range res.Proposals {
					if err := app.RespondreV2(j, fixed.Clock(start+i), tr.XenID, p.Seq, answers[(k+n)%3]); err != nil {
						t.Fatal(err)
					}
				}
			}
			if _, err := app.VerificarV2(j, tr.XenID); err != nil {
				t.Fatal(err)
			}
			j.Close()
		}
	}
	for _, bad := range [][]string{nil, {"Sintetic/Alfa"}, {"a/b", "a/b"}, {"a"}, {"a/b/c"}, {"a/b?x"}} {
		if _, err := Recording(bad, start, 0); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}
