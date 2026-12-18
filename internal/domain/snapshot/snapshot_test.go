package snapshot

import (
	"encoding/json"
	"sort"
	"strconv"
	"testing"
)

func TestSealVerifyRoundTrip(t *testing.T) {
	s := Snapshot{
		Schema:            "aadn-snapshot/1",
		CapturedAt:        "2026-01-01T00:00:00Z",
		LocalSnapshotID:   "0123456789abcdef0123456789abcdef",
		TaxonomyVersion:   "0.1",
		InventoryCoverage: "partial",
		Entries: []Entry{{
			Product: "Claude Code", CanonicalID: "claude_code",
			ClassificationState: "recognized", Category: "coding_agent",
		}},
	}
	if err := Seal(&s); err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestTamperedDetected(t *testing.T) {
	s := Snapshot{
		Schema: "aadn-snapshot/1", CapturedAt: "2026-01-01T00:00:00Z",
		LocalSnapshotID: "0123456789abcdef0123456789abcdef",
		TaxonomyVersion: "0.1", InventoryCoverage: "partial",
		Entries: []Entry{{Product: "X", ClassificationState: "unclassified", Category: "unknown"}},
	}
	if err := Seal(&s); err != nil {
		t.Fatal(err)
	}
	s.Entries[0].Category = "coding_agent"
	if err := s.Validate(); err == nil {
		t.Fatal("expected integrity mismatch")
	}
}

func TestCorrectionOfValidated(t *testing.T) {
	s := Snapshot{
		Schema: "aadn-snapshot/1", CapturedAt: "2026-01-01T00:00:00Z",
		LocalSnapshotID: "11111111111111111111111111111111",
		TaxonomyVersion: "0.1", InventoryCoverage: "partial",
		Entries:      []Entry{},
		CorrectionOf: "bad-id",
	}
	if err := Seal(&s); err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(); err == nil {
		t.Fatal("expected correction_of validation error")
	}
}

func BenchmarkSort(b *testing.B) {
	src := make([]Entry, 1000)
	for i := range src {
		src[i] = Entry{Product: "Codex", VersionDeclared: strconv.Itoa(999 - i)}
	}
	for _, legacy := range []bool{false, true} {
		b.Run("legacy="+strconv.FormatBool(legacy), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				data := append([]Entry(nil), src...)
				if legacy {
					sort.SliceStable(data, func(i, j int) bool {
						x, _ := json.Marshal(data[i])
						y, _ := json.Marshal(data[j])
						return string(x) < string(y)
					})
				} else {
					SortEntries(data)
				}
			}
		})
	}
}
