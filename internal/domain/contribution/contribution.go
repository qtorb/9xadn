package contribution

import (
	"aadn/internal/domain/strict"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"aadn/internal/domain/ids"
	"aadn/internal/domain/snapshot"
	"aadn/internal/domain/taxonomy"
)

const (
	MaxCategories = 20
	MaxTotalCount = 1000
	MaxBytes      = 1 << 16 // 64 KiB
)

type Contribution struct {
	Schema         string `json:"schema"`
	ContributionID string `json:"contribution_id"`
	Period         string `json:"period"`

	TaxonomyVersion string          `json:"taxonomy_version"`
	Coverage        string          `json:"coverage"`
	Environment     string          `json:"environment"`
	Categories      []CategoryCount `json:"categories"`
}

type CategoryCount struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

var validEnvironments = map[string]bool{
	"desktop":        true,
	"server":         true,
	"cloud_declared": true,
	"other":          true,
	"unknown":        true,
}

// PeriodFromSnapshot returns the UTC month derived from a snapshot's captured_at.
func PeriodFromSnapshot(s snapshot.Snapshot) (string, error) {
	t, err := time.Parse(time.RFC3339, s.CapturedAt)
	if err != nil {
		return "", fmt.Errorf("snapshot captured_at invalid: %w", err)
	}
	return t.UTC().Format("2006-01"), nil
}

// Build produces a contribution from a snapshot.
// The resulting Contribution is complete (id generated once); the caller
// previews and saves this exact object.
func Build(s snapshot.Snapshot, environment string, exclude []string) (Contribution, error) {
	if environment == "" {
		environment = "unknown"
	}
	if !validEnvironments[environment] {
		return Contribution{}, fmt.Errorf("invalid environment %q", environment)
	}

	period, err := PeriodFromSnapshot(s)
	if err != nil {
		return Contribution{}, err
	}

	excludeSet := map[string]bool{}
	for _, c := range exclude {
		if !taxonomy.ValidCategory(c) {
			return Contribution{}, fmt.Errorf("unknown exclusion")
		}
		excludeSet[c] = true
	}

	counts := map[string]int{}
	for _, e := range s.Entries {
		if excludeSet[e.Category] {
			continue
		}
		counts[e.Category]++
	}
	total := 0
	for _, v := range counts {
		total += v
	}
	if total > MaxTotalCount {
		return Contribution{}, fmt.Errorf("total observations %d > %d", total, MaxTotalCount)
	}

	cats := []CategoryCount{}
	for k, v := range counts {
		cats = append(cats, CategoryCount{Category: k, Count: v})
	}
	sort.Slice(cats, func(i, j int) bool { return cats[i].Category < cats[j].Category })

	id, err := ids.New()
	if err != nil {
		return Contribution{}, err
	}

	return Contribution{
		Schema:         "aadn-contribution/1",
		ContributionID: id,
		Period:         period,

		TaxonomyVersion: s.TaxonomyVersion,
		Coverage:        s.InventoryCoverage,
		Environment:     environment,
		Categories:      cats,
	}, nil
}

func ValidatePeriod(p string) error {
	if len(p) != 7 || p[4] != '-' {
		return fmt.Errorf("period must be YYYY-MM, got %q", p)
	}
	if _, err := time.Parse("2006-01", p); err != nil {
		return fmt.Errorf("invalid period %q: %w", p, err)
	}
	return nil
}

func (c Contribution) Validate() error {
	if c.Schema != "aadn-contribution/1" {
		return fmt.Errorf("schema must be aadn-contribution/1")
	}
	if err := ids.Validate(c.ContributionID); err != nil {
		return fmt.Errorf("contribution_id: %w", err)
	}
	if err := ValidatePeriod(c.Period); err != nil {
		return err
	}
	if c.TaxonomyVersion != "0.1" {
		return fmt.Errorf("unsupported taxonomy")
	}
	switch c.Coverage {
	case "complete_declared", "partial", "unknown":
	default:
		return fmt.Errorf("invalid coverage %q", c.Coverage)
	}
	if !validEnvironments[c.Environment] {
		return fmt.Errorf("invalid environment %q", c.Environment)
	}
	if c.Categories == nil {
		return fmt.Errorf("categories empty")
	}
	if len(c.Categories) > MaxCategories {
		return fmt.Errorf("too many categories")
	}
	seen := map[string]bool{}
	total := 0
	for _, cc := range c.Categories {
		if !taxonomy.ValidCategory(cc.Category) {
			return fmt.Errorf("invalid category %q", cc.Category)
		}
		if seen[cc.Category] {
			return fmt.Errorf("duplicate category %q", cc.Category)
		}
		seen[cc.Category] = true
		if cc.Count < 0 || cc.Count > MaxTotalCount {
			return fmt.Errorf("negative count for %q", cc.Category)
		}
		total += cc.Count
	}
	if total > MaxTotalCount {
		return fmt.Errorf("total observations %d > %d", total, MaxTotalCount)
	}
	for i := 1; i < len(c.Categories); i++ {
		if c.Categories[i-1].Category >= c.Categories[i].Category {
			return fmt.Errorf("categories not sorted")
		}
	}
	return nil
}

// ContentFingerprint hashes everything except contribution_id.
// Used to distinguish duplicate (same id, same content) from conflict (same id, different content).
func (c Contribution) ContentFingerprint() string {
	parts := []string{
		c.Schema, c.Period, c.TaxonomyVersion, c.Coverage, c.Environment,
	}
	for _, cc := range c.Categories {
		parts = append(parts, fmt.Sprintf("%s=%d", cc.Category, cc.Count))
	}
	raw := strings.Join(parts, "|")
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func Unmarshal(b []byte) (Contribution, error) {
	if len(b) > MaxBytes {
		return Contribution{}, fmt.Errorf("contribution too large: %d > %d", len(b), MaxBytes)
	}
	var c Contribution
	if err := strict.Decode(b, &c); err != nil {
		return Contribution{}, err
	}
	if err := c.Validate(); err != nil {
		return Contribution{}, err
	}
	return c, nil
}

func (c Contribution) MarshalJSONIndent() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

func (cc *CategoryCount) UnmarshalJSON(b []byte) error {
	type plain CategoryCount
	v := plain{Count: -1}
	if err := strict.Decode(b, &v); err != nil {
		return err
	}
	*cc = CategoryCount(v)
	return nil
}
