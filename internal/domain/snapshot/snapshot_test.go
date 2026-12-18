package snapshot

import (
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
