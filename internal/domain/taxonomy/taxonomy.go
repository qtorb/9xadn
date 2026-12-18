package taxonomy

import (
	"aadn/internal/domain/strict"
	"fmt"
	"regexp"
	"strings"
)

type Taxonomy struct {
	Version string `json:"version"`
	Rules   []Rule `json:"rules"`
}

type Rule struct {
	ID          string   `json:"id"`
	Names       []string `json:"names"`
	Category    string   `json:"category"`
	RuleVersion string   `json:"rule_version"`
	Notes       string   `json:"notes"`
	Source      string   `json:"source"`
}

type Result struct {
	CanonicalID string
	Category    string
	State       string
	RuleVersion string
}

var validCategories = map[string]bool{
	"coding_agent":      true,
	"orchestrator":      true,
	"general_agent":     true,
	"specialized_agent": true,
	"hosted_external":   true,
	"related_tool":      true,
	"unknown":           true,
}

func ValidCategory(c string) bool { return validCategories[c] }

func Parse(b []byte) (*Taxonomy, error) {
	var t Taxonomy
	if err := strict.Decode(b, &t); err != nil {
		return nil, err
	}
	if t.Version != "0.1" || len(t.Rules) == 0 || len(t.Rules) > 100 {
		return nil, fmt.Errorf("unsupported taxonomy")
	}
	seen := map[string]bool{}
	for _, r := range t.Rules {
		if !ValidID(r.ID) || r.RuleVersion == "" || r.Notes == "" || r.Source == "" {
			return nil, fmt.Errorf("rule id empty")
		}
		if seen[r.ID] {
			return nil, fmt.Errorf("duplicate rule id %q", r.ID)
		}
		seen[r.ID] = true
		if !ValidCategory(r.Category) {
			return nil, fmt.Errorf("invalid category %q in rule %q", r.Category, r.ID)
		}
		if len(r.Names) == 0 {
			return nil, fmt.Errorf("rule %q has no names", r.ID)
		}
	}
	return &t, nil
}

func (t *Taxonomy) Classify(product string) Result {
	n := normalize(product)
	var matches []Rule
	for _, r := range t.Rules {
		for _, name := range r.Names {
			if n == normalize(name) {
				matches = append(matches, r)
				break
			}
		}
	}
	if len(matches) == 0 {
		return Result{Category: "unknown", State: "unclassified"}
	}
	if len(matches) > 1 {
		return Result{Category: "unknown", State: "ambiguous"}
	}
	r := matches[0]
	return Result{CanonicalID: r.ID, Category: r.Category, State: "recognized", RuleVersion: r.RuleVersion}
}

func normalize(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

var code = regexp.MustCompile("^[a-z0-9_]{1,64}$")

func ValidID(id string) bool { return code.MatchString(id) }
