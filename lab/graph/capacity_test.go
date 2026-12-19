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

// The twins worlds of B3b (encàrrec 03, doc 16 §5.1), fixed before any engine
// run on them: the anchor file follows the anchor rule on the normal world,
// R is an island apart from S, S is the same in both files, and C-a … C-d hold
// on the normal world for R and S, and on the barren world for S (R is barren
// by design, so C-a cannot hold there) with C-d. Random baseline only; the
// engine never runs here. Figures are synthetic.
func TestCapacityTwins(t *testing.T) { capacityTwins(t, "v2") }

// G5 (CTO28): the twins validation worlds v3, the same checks.
func TestCapacityTwinsV3(t *testing.T) { capacityTwins(t, "v3") }

func capacityTwins(t *testing.T, v string) {
	normal, barren := loadFile(t, "twins-"+v+".json"), loadFile(t, "twins-"+v+"-erm.json")
	raw, err := os.ReadFile("../../explore/testdata/graph/anchors-twins-" + v + ".json")
	if err != nil {
		t.Fatal(err)
	}
	anchors, err := ParseAnchors(raw)
	if err != nil {
		t.Fatal(err)
	}
	if want := PickAnchors(normal, []string{"Q93", "Q94"}); !slices.Equal(anchors, want) || len(anchors) != 2 {
		t.Fatalf("anchor file %v, the rule gives %v", anchors, want)
	}
	if err := sameIsland(TwinsConfig{Normal: normal, Barren: barren, AnchorR: anchors[0], AnchorS: anchors[1]}); err != nil {
		t.Fatal(err)
	}
	if got := PickAnchors(barren, []string{"Q93"}); len(got) != 0 {
		t.Fatalf("barren R still has an anchor candidate: %v", got)
	}
	for _, w := range []struct {
		name    string
		d       *fixture.Data
		anchors []string
	}{{"twins-" + v, normal, anchors}, {"twins-" + v + "-erm", barren, anchors[1:]}} {
		rep, err := Capacity(context.Background(), w.d, w.anchors)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range rep.Anchors {
			t.Logf("%s %s: C-a %d sets (≥ %d) · C-b random finds in %d‰ of cycles (≤ %d, seeds 501–530) · C-c %d of %d nearby nodes = %d‰ (≤ %d)",
				w.name, a.Anchor, a.Sets, CapMinSets, a.Random, CapMaxRandom, a.Static, a.Near, a.StaticPerM, CapMaxStatic)
		}
		t.Logf("%s C-d: %d of %d entities are gate traps = %d‰ (≥ %d)", w.name, rep.Traps, rep.Entities, rep.TrapsPerM, CapMinTraps)
		if !rep.Passed {
			t.Errorf("%s capacity: C-a %v C-b %v C-c %v C-d %v", w.name, rep.CA, rep.CB, rep.CC, rep.CD)
		}
	}
}
