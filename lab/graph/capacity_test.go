package graph

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

func loadFile(t testing.TB, name string) *fixture.Data {
	t.Helper()
	raw, err := os.ReadFile("../../explore/testdata/graph/" + name)
	if err != nil {
		t.Fatal(err)
	}
	d, err := fixture.Load(raw, explore.RulesV1().Langs)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// K6 (CTO20, doc 16 §4.4) and M6 (CTO23, doc 17 §4): the synthetic worlds v2
// (development since encàrrec 06) and v3 (validation) meet C-a … C-d, and
// their anchor files follow the anchor rule. Random baseline only; the engine
// never runs here. Figures are synthetic.
func TestCapacityV2(t *testing.T) { capacity(t, "v2") }

func TestCapacityV3(t *testing.T) { capacity(t, "v3") }

// N4 (CTO25, doc 18): the v4 validation world, fixed before any engine run on it.
func TestCapacityV4(t *testing.T) { capacity(t, "v4") }

func capacity(t *testing.T, world string) {
	d := loadFile(t, "synthetic-"+world+".json")
	raw, err := os.ReadFile("../../explore/testdata/graph/anchors-synthetic-" + world + ".json")
	if err != nil {
		t.Fatal(err)
	}
	anchors, err := ParseAnchors(raw)
	if err != nil {
		t.Fatal(err)
	}
	if want := PickAnchors(d, []string{"Q93", "Q94", "Q95"}); !slices.Equal(anchors, want) {
		t.Fatalf("anchor file %v, the rule gives %v", anchors, want)
	}
	rep, err := Capacity(context.Background(), d, anchors)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range rep.Anchors {
		t.Logf("%s %s: C-a %d sets (≥ %d) · C-b random finds in %d‰ of cycles (≤ %d, seeds 501–530) · C-c %d of %d nearby nodes = %d‰ (≤ %d)",
			world, a.Anchor, a.Sets, CapMinSets, a.Random, CapMaxRandom, a.Static, a.Near, a.StaticPerM, CapMaxStatic)
	}
	t.Logf("%s C-d: %d of %d entities are gate traps = %d‰ (≥ %d)", world, rep.Traps, rep.Entities, rep.TrapsPerM, CapMinTraps)
	if !rep.Passed {
		t.Fatalf("%s capacity: C-a %v C-b %v C-c %v C-d %v", world, rep.CA, rep.CB, rep.CC, rep.CD)
	}
}
