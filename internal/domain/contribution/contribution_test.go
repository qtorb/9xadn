package contribution

import (
	"bytes"
	"testing"

	"aadn/internal/domain/snapshot"
)

func mkSnap(cats map[string]int, capturedAt string) snapshot.Snapshot {
	var entries []snapshot.Entry
	for cat, n := range cats {
		for i := 0; i < n; i++ {
			entries = append(entries, snapshot.Entry{
				Product: cat, ClassificationState: "recognized", Category: cat,
			})
		}
	}
	return snapshot.Snapshot{
		TaxonomyVersion:   "0.1",
		InventoryCoverage: "partial",
		CapturedAt:        capturedAt,
		Entries:           entries,
	}
}

func TestPeriodFromSnapshot(t *testing.T) {
	s := mkSnap(map[string]int{"coding_agent": 1}, "2026-11-15T10:00:00Z")
	c, err := Build(s, "desktop", nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Period != "2026-11" {
		t.Fatalf("expected 2026-11, got %q", c.Period)
	}
}

func TestBuildAndValidate(t *testing.T) {
	s := mkSnap(map[string]int{"coding_agent": 3, "unknown": 1}, "2026-12-01T00:00:00Z")
	c, err := Build(s, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.Environment != "unknown" {
		t.Errorf("expected environment unknown, got %q", c.Environment)
	}
}

func TestExcludeCategory(t *testing.T) {
	s := mkSnap(map[string]int{"coding_agent": 2, "unknown": 1}, "2026-12-01T00:00:00Z")
	c, err := Build(s, "desktop", []string{"unknown"})
	if err != nil {
		t.Fatal(err)
	}
	for _, cc := range c.Categories {
		if cc.Category == "unknown" {
			t.Fatal("unknown should have been excluded")
		}
	}
}

func TestFingerprintDeterministic(t *testing.T) {
	s := mkSnap(map[string]int{"coding_agent": 1}, "2026-12-01T00:00:00Z")
	c, _ := Build(s, "", nil)
	f1 := c.ContentFingerprint()
	c.ContributionID = "0123456789abcdef0123456789abcdef"
	f2 := c.ContentFingerprint()
	if f1 != f2 {
		t.Fatal("fingerprint must not depend on contribution_id")
	}
}

func TestRejectOversize(t *testing.T) {
	big := make([]byte, MaxBytes+1)
	for i := range big {
		big[i] = ' '
	}
	if _, err := Unmarshal(big); err == nil {
		t.Fatal("expected oversize rejection")
	}
}

func TestPeriodMismatchDetection(t *testing.T) {
	// Observation month is 2026-11; period must reflect it, not the export time.
	s := mkSnap(map[string]int{"coding_agent": 1}, "2026-11-15T10:00:00Z")
	c, err := Build(s, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Period != "2026-11" {
		t.Fatalf("period must reflect observation month, got %q", c.Period)
	}
	b, err := c.MarshalJSONIndent()
	if err != nil || bytes.Contains(b, []byte("exported_at")) {
		t.Fatal("timestamp leak")
	}
}

func FuzzContribution(f *testing.F) {
	c, _ := Build(mkSnap(map[string]int{"coding_agent": 1}, "2026-12-01T00:00:00Z"), "", nil)
	b, _ := c.MarshalJSONIndent()
	f.Add(b)
	f.Add([]byte("{}"))
	f.Fuzz(func(t *testing.T, data []byte) {
		v, e := Unmarshal(data)
		if e != nil {
			return
		}
		encoded, e := v.MarshalJSONIndent()
		if e != nil {
			t.Fatal(e)
		}
		again, e := Unmarshal(encoded)
		if e != nil || v.ContentFingerprint() != again.ContentFingerprint() {
			t.Fatal("round trip")
		}
	})
}
func TestMalformed(t *testing.T) {
	c, _ := Build(mkSnap(map[string]int{"coding_agent": 1}, "2026-12-01T00:00:00Z"), "", nil)
	b, _ := c.MarshalJSONIndent()
	for _, x := range []string{`"count":null`, `"Count":1`, `"count":1,"count":2`, `"count":1001`, `"count":1,"extra":2`, `"absent":0`} {
		bad := bytes.Replace(b, []byte(`"count": 1`), []byte(x), 1)
		if _, e := Unmarshal(bad); e == nil {
			t.Fatal(x)
		}
	}
}
