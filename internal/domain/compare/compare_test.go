package compare

import (
	"reflect"
	"testing"

	"aadn/internal/domain/snapshot"
)

func mkEntry(product, cid, version, state, cat string) snapshot.Entry {
	return snapshot.Entry{
		Product: product, CanonicalID: cid,
		VersionDeclared: version, ClassificationState: state, Category: cat,
	}
}

func TestMultiInstanceVersionChange(t *testing.T) {
	a := snapshot.Snapshot{
		InventoryCoverage: "partial", TaxonomyVersion: "0.1",
		Entries: []snapshot.Entry{
			mkEntry("Claude Code", "claude_code", "1.0", "recognized", "coding_agent"),
			mkEntry("Claude Code", "claude_code", "1.1", "recognized", "coding_agent"),
		},
	}
	b := snapshot.Snapshot{
		InventoryCoverage: "partial", TaxonomyVersion: "0.1",
		Entries: []snapshot.Entry{
			mkEntry("Claude Code", "claude_code", "1.0", "recognized", "coding_agent"),
			mkEntry("Claude Code", "claude_code", "2.0", "recognized", "coding_agent"),
		},
	}
	d := Compare(a, b)
	if len(d.ProductsChanged) != 1 {
		t.Fatalf("expected 1 changed product, got %+v", d)
	}
	ch := d.ProductsChanged[0]
	if len(ch.InstancesOnlyInA) != 1 || ch.InstancesOnlyInA[0].Version != "1.1" {
		t.Errorf("expected onlyInA=[1.1], got %+v", ch.InstancesOnlyInA)
	}
	if len(ch.InstancesOnlyInB) != 1 || ch.InstancesOnlyInB[0].Version != "2.0" {
		t.Errorf("expected onlyInB=[2.0], got %+v", ch.InstancesOnlyInB)
	}
}

func TestAddedRemovedProducts(t *testing.T) {
	a := snapshot.Snapshot{
		InventoryCoverage: "partial",
		Entries: []snapshot.Entry{
			mkEntry("A", "a", "1", "recognized", "coding_agent"),
		},
	}
	b := snapshot.Snapshot{
		InventoryCoverage: "partial",
		Entries: []snapshot.Entry{
			mkEntry("B", "b", "1", "recognized", "coding_agent"),
		},
	}
	d := Compare(a, b)
	if !reflect.DeepEqual(d.ProductsOnlyInA, []string{"a"}) ||
		!reflect.DeepEqual(d.ProductsOnlyInB, []string{"b"}) {
		t.Fatalf("unexpected diff: %+v", d)
	}
}

func TestDeterministicOrder(t *testing.T) {
	a := snapshot.Snapshot{
		Entries: []snapshot.Entry{
			mkEntry("B", "b", "1", "recognized", "coding_agent"),
			mkEntry("A", "a", "1", "recognized", "coding_agent"),
		},
	}
	b := snapshot.Snapshot{
		Entries: []snapshot.Entry{
			mkEntry("C", "c", "1", "recognized", "coding_agent"),
		},
	}
	d1 := Compare(a, b)
	d2 := Compare(a, b)
	if !reflect.DeepEqual(d1, d2) {
		t.Fatal("compare not deterministic")
	}
}
