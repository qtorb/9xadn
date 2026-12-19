package explore_test

import (
	"bytes"
	"testing"

	"github.com/qtorb/9xadn/explore"
)

// CTO39: the birth is part of the header, required, laboratori or life.
func TestBirthRequired(t *testing.T) {
	const xen = "00000000-0000-4000-8000-000000000039"
	dna := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	for _, b := range []string{explore.BirthLab, explore.BirthLife} {
		tr, err := explore.CreateBorn(xen, 1, dna, explore.RulesHashV2(), b)
		if err != nil || tr.Birth != b {
			t.Fatalf("birth %q: %v", b, err)
		}
	}
	tr, err := explore.CreateWith(xen, 1, dna, explore.RulesHashV2())
	if err != nil || tr.Birth != explore.BirthLife {
		t.Fatalf("CreateWith gives birth %q: %v", tr.Birth, err)
	}
	for _, b := range []string{"", "Life", "lab", "laboratori "} {
		if _, err := explore.CreateBorn(xen, 1, dna, explore.RulesHashV2(), b); err == nil {
			t.Fatalf("birth %q accepted", b)
		}
		bad := tr
		bad.Birth = b
		if _, err := explore.Replay(bad, explore.Store{}); err == nil {
			t.Fatalf("Replay accepts birth %q", b)
		}
	}
	raw, _ := explore.Encode(tr)
	without := bytes.Replace(raw, []byte(`"Birth":"life",`), nil, 1)
	if bytes.Equal(without, raw) {
		t.Fatal("Birth not in the canonical JSON")
	}
	if _, _, err := explore.Parse(without, nil); err == nil {
		t.Fatal("a journal without Birth parses")
	}
}
