package graph

import (
	"context"
	"os"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

// G4 (CTO35, 02 §5.2): after a synthetic per_aqui_no to a troballa, the
// relation group of the pas that reached it is taken less often in the next
// AdaptAfter cycles, in ≥ 25 of 30 seeds; without feedback every Pref is 0.
// Validation world v4. The criterion is reported, as T and R5 (BUILDER42).
func TestAdaptation(t *testing.T) {
	raw, err := os.ReadFile("../../explore/testdata/graph/synthetic-v4.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := fixture.Load(raw, explore.RulesV1().Langs)
	if err != nil {
		t.Fatal(err)
	}
	ar, err := os.ReadFile("../../explore/testdata/graph/anchors-synthetic-v4.json")
	if err != nil {
		t.Fatal(err)
	}
	anchors, err := ParseAnchors(ar)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Adaptation(context.Background(), d, anchors, 30, 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 30 || !res.PlainZero {
		t.Fatalf("incomplete or a Pref without feedback: %d rows, plain zero %v", len(res.Rows), res.PlainZero)
	}
	t.Logf("%s: adaptation %v: group lower after per_aqui_no in %d of 30 (need %d); %d seeds without troballa in %d cycles; without feedback every Pref 0: %v",
		Label, res.Passed, res.Lowered, res.Need, res.NoTroballa, AdaptFirstMax, res.PlainZero)
	for _, r := range res.Rows {
		t.Logf("seed %d anchor %s group %q: with %d‰, without %d‰", r.Seed, r.Anchor, r.Group, r.With, r.Plain)
	}
}
