package projectes_test

// E25: the anchors are a function of the sources of crea and the fonts
// events, and Validate accepts no other.

import (
	"slices"
	"testing"

	"github.com/qtorb/9xadn/projectes"
)

func TestAnchorsOfSources(t *testing.T) {
	tr, store, _ := vector(t)
	// The vector, made before E25, has exactly the anchors of its sources.
	if !slices.Equal(tr.Anchors, projectes.Anchors(tr.Sources, tr.Events)) {
		t.Fatalf("vector anchors %+v", tr.Anchors)
	}
	last := tr.Events[len(tr.Events)-1]
	add := func(tr projectes.Trajectory, src ...string) projectes.Trajectory {
		n := len(tr.Events)
		tr.Events = append(slices.Clone(tr.Events), projectes.Event{Seq: n + 1, Day: last.Day, Kind: projectes.KindSources, Sources: src})
		return tr
	}
	// alfa and beta at crea; gamma comes in and alfa leaves; alfa comes back.
	next := add(tr, "github:sintetic/beta", "github:sintetic/gamma")
	next = add(next, "github:sintetic/alfa", "github:sintetic/gamma")
	seq := last.Seq + 1
	want := []projectes.Anchor{
		{Seq: 1, ID: "gh:sintetic/alfa", Text: "sintetic/alfa", By: "person"},
		{Seq: 1, ID: "gh:sintetic/beta", Text: "sintetic/beta", By: "person"},
		{Seq: seq, ID: "gh:sintetic/gamma", Text: "sintetic/gamma", By: "person"},
	}
	got := projectes.Anchors(next.Sources, next.Events)
	if !slices.Equal(got, want) {
		t.Fatalf("anchors %+v", got)
	}
	// Without the anchor of the new repo the journal is refused; with it, valid.
	if _, err := projectes.Validate(next, store); err == nil {
		t.Fatal("a repo without its anchor was accepted")
	}
	next.Anchors = got
	s, err := projectes.Validate(next, store)
	if err != nil || !slices.Equal(s.Sources, []string{"github:sintetic/alfa", "github:sintetic/gamma"}) {
		t.Fatalf("valid journal refused: %v %v", s.Sources, err)
	}
	// The header still says the sources of crea.
	if !slices.Equal(next.Sources, tr.Sources) {
		t.Fatal("fonts changed the sources of the header")
	}
	for name, anchors := range map[string][]projectes.Anchor{
		"none added":        want[:2],
		"another seq":       {want[0], want[1], {Seq: seq + 1, ID: "gh:sintetic/gamma", Text: "sintetic/gamma", By: "person"}},
		"seq of crea":       {want[0], want[1], {Seq: 1, ID: "gh:sintetic/gamma", Text: "sintetic/gamma", By: "person"}},
		"twice":             {want[0], want[1], want[2], {Seq: seq + 1, ID: "gh:sintetic/alfa", Text: "sintetic/alfa", By: "person"}},
		"one never a font":  {want[0], want[1], want[2], {Seq: seq + 1, ID: "gh:sintetic/delta", Text: "sintetic/delta", By: "person"}},
		"another order":     {want[1], want[0], want[2]},
		"one of crea gone":  {want[1], want[2]},
		"not by the person": {want[0], want[1], {Seq: seq, ID: "gh:sintetic/gamma", Text: "sintetic/gamma", By: "xen"}},
	} {
		bad := next
		bad.Anchors = anchors
		if _, err := projectes.Validate(bad, store); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// An anchor that no fonts event explains is refused in the vector too.
	bad := tr
	bad.Anchors = append(slices.Clone(tr.Anchors), projectes.Anchor{Seq: 2, ID: "gh:sintetic/gamma", Text: "sintetic/gamma", By: "person"})
	if _, err := projectes.Validate(bad, store); err == nil {
		t.Error("an anchor without its fonts event was accepted")
	}

	// The draw: a fonts event within its days is reported, outside it is not.
	d := projectes.NewDraw(tr.XenID, last.Day, 1)
	if seq := projectes.CheckDrawSources(next, d); seq != last.Seq+1 {
		t.Errorf("fonts inside the draw: seq %d", seq)
	}
	for _, start := range []int{last.Day + 1, last.Day - projectes.DrawDays} {
		if seq := projectes.CheckDrawSources(next, projectes.NewDraw(tr.XenID, start, 1)); seq != 0 {
			t.Errorf("fonts outside the draw that starts on %d: seq %d", start, seq)
		}
	}
	if seq := projectes.CheckDrawSources(tr, d); seq != 0 {
		t.Errorf("no fonts event: seq %d", seq)
	}
}
