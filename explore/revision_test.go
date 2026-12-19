package explore_test

// Encàrrec 05: v1 revision 1 (CTO18, CTO19). Synthetic fixture v1; figures are synthetic.

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/explore"
)

// The rules changed identity: the revision is part of the hashed table.
func TestRulesRevision(t *testing.T) {
	r := explore.RulesV1()
	if r.Version != 1 || r.Revision != 1 {
		t.Fatalf("version %d revision %d", r.Version, r.Revision)
	}
	if h := explore.RulesHash(); h != "8f789a8bf96b742fdbe812e23a38dcb28ece3e15b182bfca21272bee80e4aae5" {
		t.Fatalf("RulesHash changed: %s", h)
	}
}

// K5: a journal written with the hash of revision 0 fails, and says why.
func TestRulesRevision0Rejected(t *testing.T) {
	tr, _ := drive(t, start(t, 1, anchorA), explore.Store{}, 1, 1)
	tr.Engine.RulesHash = "ad16ba7c05573b7f94dc9b633596eaeda0f3dff52e4cc9d551b175efa3810aa3"
	_, err := explore.Replay(tr, nil)
	if !errors.As(err, new(explore.RulesRevision0Error)) || !strings.Contains(err.Error(), "revision 0") {
		t.Fatalf("revision 0 journal: %v", err)
	}
	raw, _ := explore.Encode(tr)
	if _, _, err := explore.Parse(raw, nil); !errors.As(err, new(explore.RulesRevision0Error)) {
		t.Fatalf("parse of a revision 0 journal: %v", err)
	}
	tr.Engine.RulesHash = strings.Repeat("0", 64)
	if _, err := explore.Replay(tr, nil); err == nil || errors.As(err, new(explore.RulesRevision0Error)) {
		t.Fatalf("an unknown hash is not revision 0: %v", err)
	}
}

// K2: the first pas of every cycle leaves from the active anchor, and Replay
// rejects a journal whose cycle continues from where the previous one ended.
func TestCycleStartsAtAnchor(t *testing.T) {
	cycles, checked := 0, 0
	for _, a := range []string{"Q901001", "Q902001", "Q903001"} {
		for seed := uint64(1); seed <= 10; seed++ {
			tr, store := drive(t, start(t, seed, a), explore.Store{}, 1, 7)
			cycle := 0
			for _, e := range tr.Events {
				if e.Cycle != cycle {
					cycle = e.Cycle
					cycles++
					if e.Kind == explore.KindStep {
						checked++
						if e.From != a {
							t.Fatalf("seed %d anchor %s cycle %d starts at %s", seed, a, cycle, e.From)
						}
					}
				}
			}
			if _, err := explore.Replay(tr, store); err != nil {
				t.Fatal(err)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no cycle starts with a pas: the test is vacuous")
	}

	// A cycle 2 that continues from the last node of cycle 1 is invalid.
	rejected := 0
	for seed := uint64(1); seed <= 10; seed++ {
		tr, store := drive(t, start(t, seed, anchorA), explore.Store{}, 1, 2)
		last, first := "", -1
		for i, e := range tr.Events {
			if e.Cycle == 1 && e.Kind == explore.KindStep {
				last = e.To
			}
			if e.Cycle == 2 && first < 0 {
				first = i
			}
		}
		if last == "" || first < 0 || tr.Events[first].Kind != explore.KindStep {
			continue
		}
		tr.Events[first].From = last
		if _, err := explore.Replay(tr, store); err == nil || !strings.Contains(err.Error(), "pas") {
			t.Fatalf("seed %d: a cycle continuing from %s replays: %v", seed, last, err)
		}
		rejected++
	}
	if rejected == 0 {
		t.Fatal("no journal to tamper: the test is vacuous")
	}
	t.Logf("synthetic: %d cycles, %d start with a pas from the anchor; %d continued cycles rejected", cycles, checked, rejected)
}

// K3: the novelty of an unvisited node is measured against the anchors and the
// troballes only. Every recorded pas is recomputed, and at least one pas must
// have a novelty that the nodes walked through would have changed.
func TestNoveltyBase(t *testing.T) {
	d := load(t)
	classes := func(q string) []string { o, _ := d.Peek(q); return o.Classes }
	recomputed, differs := 0, 0
	for _, a := range []string{"Q901001", "Q902001", "Q903001"} {
		for seed := uint64(1); seed <= 10; seed++ {
			tr, _ := drive(t, start(t, seed, a), explore.Store{}, 1, 7)
			base, visited := []string{a}, map[string]bool{a: true}
			for _, e := range tr.Events {
				switch e.Kind {
				case explore.KindStep:
					want, old := 0, 0
					if !visited[e.To] {
						want, old = explore.Scale-nearest(classes(e.To), base, classes), explore.Scale-nearest(classes(e.To), keys(visited), classes)
					}
					if e.Score.Nov != want {
						t.Fatalf("seed %d anchor %s seq %d: Nov %d, want %d", seed, a, e.Seq, e.Score.Nov, want)
					}
					recomputed++
					if want != old {
						differs++
					}
					visited[e.To] = true
				case explore.KindFinding:
					base = append(base, e.To)
				}
			}
		}
	}
	if differs == 0 {
		t.Fatal("no pas where the walked-through nodes would change novelty: the test is vacuous")
	}
	t.Logf("synthetic: %d pas recomputed, %d with a novelty the walked-through nodes would have lowered", recomputed, differs)
}

func nearest(cls []string, base []string, classes func(string) []string) int {
	near := 0
	for _, q := range base {
		near = max(near, jaccard(cls, classes(q)))
	}
	return near
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func jaccard(a, b []string) int {
	a, b = slices.Compact(slices.Sorted(slices.Values(a))), slices.Compact(slices.Sorted(slices.Values(b)))
	inter := 0
	for _, k := range a {
		if slices.Contains(b, k) {
			inter++
		}
	}
	return explore.Scale * inter / max(1, len(a)+len(b)-inter)
}
