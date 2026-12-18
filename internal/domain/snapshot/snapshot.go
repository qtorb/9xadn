package snapshot

import (
	"aadn/internal/domain/taxonomy"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"aadn/internal/domain/ids"
	"aadn/internal/domain/inventory"
)

type Snapshot struct {
	Schema            string  `json:"schema"`
	CapturedAt        string  `json:"captured_at"`
	LocalSnapshotID   string  `json:"local_snapshot_id"`
	TaxonomyVersion   string  `json:"taxonomy_version"`
	InventoryCoverage string  `json:"inventory_coverage"`
	Entries           []Entry `json:"entries"`
	// CorrectionOf references the snapshot this one corrects, if any.
	// A correction always creates a new snapshot; originals are immutable.
	CorrectionOf string `json:"correction_of,omitempty"`
	// Integrity is a SHA-256 checksum over the canonical body (all fields
	// except Integrity). It detects accidental corruption, not tampering.
	// It is NOT a signature.
	Integrity string `json:"integrity"`
}

type Entry struct {
	Product              string                  `json:"product"`
	CanonicalID          string                  `json:"canonical_id,omitempty"`
	ClassificationState  string                  `json:"classification_state"`
	Category             string                  `json:"category"`
	VersionDeclared      string                  `json:"version_declared,omitempty"`
	CapabilitiesDeclared *inventory.Capabilities `json:"capabilities_declared,omitempty"`
}

type body struct {
	Schema            string  `json:"schema"`
	CapturedAt        string  `json:"captured_at"`
	LocalSnapshotID   string  `json:"local_snapshot_id"`
	TaxonomyVersion   string  `json:"taxonomy_version"`
	InventoryCoverage string  `json:"inventory_coverage"`
	Entries           []Entry `json:"entries"`
	CorrectionOf      string  `json:"correction_of,omitempty"`
}

func (s Snapshot) bodyForHash() body {
	return body{
		Schema:            s.Schema,
		CapturedAt:        s.CapturedAt,
		LocalSnapshotID:   s.LocalSnapshotID,
		TaxonomyVersion:   s.TaxonomyVersion,
		InventoryCoverage: s.InventoryCoverage,
		Entries:           s.Entries,
		CorrectionOf:      s.CorrectionOf,
	}
}

func computeIntegrity(s Snapshot) (string, error) {
	b, err := json.Marshal(s.bodyForHash())
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func SortEntries(entries []Entry) {
	type keyed struct {
		key   string
		entry Entry
	}
	keys := make([]keyed, len(entries))
	for i, e := range entries {
		b, _ := json.Marshal(e)
		keys[i] = keyed{string(b), e}
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].key < keys[j].key })
	for i, k := range keys {
		entries[i] = k.entry
	}
}

func Seal(s *Snapshot) error {
	SortEntries(s.Entries)
	h, err := computeIntegrity(*s)
	if err != nil {
		return err
	}
	s.Integrity = h
	return nil
}

func (s Snapshot) Validate() error {
	if s.Schema != "aadn-snapshot/1" {
		return fmt.Errorf("schema must be aadn-snapshot/1")
	}
	if err := ids.Validate(s.LocalSnapshotID); err != nil {
		return fmt.Errorf("local_snapshot_id: %w", err)
	}
	if _, err := time.Parse(time.RFC3339, s.CapturedAt); err != nil {
		return err
	}
	if s.Entries == nil || s.TaxonomyVersion != "0.1" {
		return fmt.Errorf("taxonomy_version empty")
	}
	switch s.InventoryCoverage {
	case "complete_declared", "partial", "unknown":
	default:
		return fmt.Errorf("invalid inventory_coverage %q", s.InventoryCoverage)
	}
	if len(s.Entries) > inventory.MaxEntries {
		return fmt.Errorf("too many entries")
	}
	for idx, e := range s.Entries {
		if !taxonomy.ValidCategory(e.Category) || e.CanonicalID != "" && !taxonomy.ValidID(e.CanonicalID) || e.ClassificationState == "recognized" && e.CanonicalID == "" {
			return fmt.Errorf("invalid classification")
		}
		if err := (inventory.Inventory{Schema: "aadn-inventory/1", Coverage: s.InventoryCoverage, Entries: []inventory.Entry{{Product: e.Product, VersionDeclared: e.VersionDeclared, CapabilitiesDeclared: e.CapabilitiesDeclared}}}).Validate(); err != nil {
			return fmt.Errorf("entry %d: %w", idx, err)
		}
		switch e.ClassificationState {
		case "recognized", "user_corrected":
		case "ambiguous", "unclassified":
			if e.CanonicalID != "" || e.Category != "unknown" {
				return fmt.Errorf("inconsistent classification")
			}
		default:
			return fmt.Errorf("entry %d: invalid classification_state %q", idx, e.ClassificationState)
		}
	}
	if s.CorrectionOf != "" {
		if err := ids.Validate(s.CorrectionOf); err != nil {
			return fmt.Errorf("correction_of: %w", err)
		}
	}
	if s.Integrity == "" {
		return fmt.Errorf("integrity missing")
	}
	h, err := computeIntegrity(s)
	if err != nil {
		return err
	}
	if h != s.Integrity {
		return fmt.Errorf("integrity mismatch (file may be corrupt)")
	}
	return nil
}
