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
	if r.Version != 1 || r.Revision != 3 || r.RelSatMul != 2 || r.WikisCap != 250 {
		t.Fatalf("version %d revision %d RelSatMul %d", r.Version, r.Revision, r.RelSatMul)
	}
	if h := explore.RulesHash(); h != "321328538efa7c083ed353b638fec92df827af96ba9bff8cad1397d9078bf3ba" {
		t.Fatalf("RulesHash changed: %s", h)
	}
}

// K5 (encàrrec 05), M5 (encàrrec 06): a journal written with the hash of an
// earlier revision fails, and says which.
func TestRulesRevisionRejected(t *testing.T) {
	for rev, hash := range []string{
		"ad16ba7c05573b7f94dc9b633596eaeda0f3dff52e4cc9d551b175efa3810aa3",
		"8f789a8bf96b742fdbe812e23a38dcb28ece3e15b182bfca21272bee80e4aae5",
		"72146f9407cbbd75c6e55d88361ba154c94b222b9f2b1d61a8bbdd77635e2cce", // revision 2: before CTO33–CTO35
	} {
		tr, _ := drive(t, start(t, 1, anchorA), explore.Store{}, 1, 1)
		tr.Engine.RulesHash = hash
		var re explore.RulesRevisionError
		_, err := explore.Replay(tr, nil)
		if !errors.As(err, &re) || re.Revision != rev || !strings.Contains(err.Error(), "revision") {
			t.Fatalf("revision %d journal: %v", rev, err)
		}
		raw, _ := explore.Encode(tr)
		if _, _, err := explore.Parse(raw, nil); !errors.As(err, &re) {
			t.Fatalf("parse of a revision %d journal: %v", rev, err)
		}
	}
	// CTO26: the v2 and v2-control tables of B3b (revision 0, sequera on every
	// cycle without troballa) are an earlier revision of v2.
	for _, hash := range []string{
		"7ea276c7bbe4c46d97e79258b75f8b5a794da851dc0f2b66294bb63af156d246",
		"fbd678aad54ac6f7b240baa9dce81146a278ab42f82d94fd47176fd1ca3935bd",
	} {
		tr, _ := drive(t, startWith(t, explore.RulesHashV2(), 1, anchorA), explore.Store{}, 1, 1)
		tr.Engine.RulesHash = hash
		var re explore.RulesRevisionError
		if _, err := explore.Replay(tr, nil); !errors.As(err, &re) || re.Version != 2 || re.Revision != 0 || !strings.Contains(err.Error(), "CTO26") {
			t.Fatalf("v2 revision 0 journal: %v", err)
		}
	}
	// CTO33–CTO35: the v2 and v2-control tables of encàrrec 08 sat on v1 revision 2.
	for _, hash := range []string{
		"194a39e3a8d56f270f768ec9004388870c387e6eee6c0918d6116c144054f489",
		"11f05707b6a77bfa63066a568bb6cd89ca85beb963837e883c286f632eb4f109",
	} {
		tr, _ := drive(t, startWith(t, explore.RulesHashV2(), 1, anchorA), explore.Store{}, 1, 1)
		tr.Engine.RulesHash = hash
		var re explore.RulesRevisionError
		if _, err := explore.Replay(tr, nil); !errors.As(err, &re) || re.Version != 2 || re.Revision != 1 || !strings.Contains(err.Error(), "revision 3") {
			t.Fatalf("v2 revision 1 journal: %v", err)
		}
	}
	if r := explore.RulesV2(); r.Experiencia.Revision != 1 || explore.RulesV2Control().Experiencia.Revision != 1 {
		t.Fatal("v2 is not at revision 1 (CTO26)")
	}
	tr, _ := drive(t, start(t, 1, anchorA), explore.Store{}, 1, 1)
	tr.Engine.RulesHash = strings.Repeat("0", 64)
	if _, err := explore.Replay(tr, nil); err == nil || errors.As(err, new(explore.RulesRevisionError)) {
		t.Fatalf("an unknown hash is not an earlier revision: %v", err)
	}
}

// M2 (CTO21): relation counts up to RelSat = 2·RelacióMin and no more; below
// it, its contribution is proportional.
func TestRelationSaturates(t *testing.T) {
	p := explore.Derive(balanced())
	if p.RelSat != 2*p.RelMin || p.RelSat != 34 {
		t.Fatalf("RelSat %d, RelMin %d", p.RelSat, p.RelMin)
	}
	score := func(rel int) explore.Score {
		s := explore.Score{Rel: rel, Nov: 60, Str: 70, WRel: p.WRel, WNov: p.WNov, WStr: p.WStr, RelSat: p.RelSat}
		s.Total = s.Sum()
		return s
	}
	if a, b := score(40), score(100); a.RelEf() != 100 || b.RelEf() != 100 || a.Total != b.Total {
		t.Fatalf("Rel 40 and 100: RelEf %d, %d; Total %d, %d", a.RelEf(), b.RelEf(), a.Total, b.Total)
	}
	if s := score(17); s.RelEf() != 100*17/34 {
		t.Fatalf("Rel 17: RelEf %d", s.RelEf())
	}
	if a, b := score(10), score(20); b.RelEf() != 2*a.RelEf()+1 && b.RelEf() != 2*a.RelEf() {
		t.Fatalf("not proportional: %d, %d", a.RelEf(), b.RelEf())
	}
}

// M3 (CTO21): the breakdown of every pas carries RelSat, so the effective
// relation and the total can be rebuilt; Replay rejects a wrong RelSat or a
// total computed on the raw relation.
func TestRelationBreakdown(t *testing.T) {
	p := explore.Derive(balanced())
	var tr explore.Trajectory
	var store explore.Store
	saturated, satSeed := 0, 0
	for seed := uint64(1); seed <= 20; seed++ {
		x, st := drive(t, start(t, seed, anchorA), explore.Store{}, 1, 3)
		for _, e := range x.Events {
			if e.Score == nil {
				continue
			}
			if e.Score.RelSat != p.RelSat || e.Score.Total != e.Score.Sum() {
				t.Fatalf("seed %d seq %d: breakdown %+v", seed, e.Seq, *e.Score)
			}
			if e.Kind == explore.KindStep && e.Score.Rel > p.RelSat {
				saturated++
				if satSeed == 0 {
					satSeed, tr, store = int(seed), x, st
				}
			}
		}
	}
	if saturated == 0 {
		t.Fatal("no saturated relation in the journal: the test is vacuous")
	}
	tamper := func(name string, f func(*explore.Score)) {
		x := tr
		x.Events = slices.Clone(tr.Events)
		for i, e := range x.Events {
			if e.Kind == explore.KindStep && e.Score.Rel > p.RelSat {
				sc := *e.Score
				f(&sc)
				x.Events[i].Score = &sc
				break
			}
		}
		if _, err := explore.Replay(x, store); err == nil {
			t.Fatalf("%s: replay accepted it", name)
		}
	}
	tamper("RelSat changed", func(s *explore.Score) { s.RelSat++; s.Total = s.Sum() })
	tamper("total on the raw relation", func(s *explore.Score) {
		s.Total = (s.Rel*s.WRel + s.Nov*s.WNov + s.Str*s.WStr + s.Pref*s.WPref + s.Cont*s.WCont - s.Rep*s.WRep - s.Hub*s.WHub) / explore.Scale
		if s.Total == s.Sum() {
			s.Total++
		}
	})
	t.Logf("synthetic: %d scores with a saturated relation, breakdown rebuilt", saturated)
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
