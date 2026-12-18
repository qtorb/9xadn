package inventory

import (
	"fmt"
	"unicode/utf8"

	"strings"
	"unicode"

	"aadn/internal/domain/taxonomy"
)

const (
	MaxEntries    = 1000
	MaxBytes      = 1 << 20
	MaxProductLen = 128
	MaxVersionLen = 64
)

type Inventory struct {
	Schema   string  `json:"schema"`
	Coverage string  `json:"coverage"`
	Entries  []Entry `json:"entries"`
}

type Entry struct {
	Product              string        `json:"product"`
	VersionDeclared      string        `json:"version_declared,omitempty"`
	CategoryDeclared     string        `json:"category_declared,omitempty"`
	CapabilitiesDeclared *Capabilities `json:"capabilities_declared,omitempty"`
}

type Capabilities struct {
	Read        string `json:"read,omitempty"`
	Write       string `json:"write,omitempty"`
	Execute     string `json:"execute,omitempty"`
	Connectors  string `json:"connectors,omitempty"`
	Supervision string `json:"supervision,omitempty"`
	Hosting     string `json:"hosting,omitempty"`
}

func hasControl(s string) bool {
	for _, r := range s {
		if r == '\n' || r == '\r' || unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func ValidateProduct(s string) error {
	if strings.TrimSpace(s) == "" {
		return fmt.Errorf("product empty")
	}
	if utf8.RuneCountInString(s) > MaxProductLen {
		return fmt.Errorf("product too long (%d > %d)", len(s), MaxProductLen)
	}
	if hasControl(s) {
		return fmt.Errorf("product contains control character")
	}
	return nil
}

func ValidateVersion(s string) error {
	if utf8.RuneCountInString(s) > MaxVersionLen {
		return fmt.Errorf("version_declared too long")
	}
	if hasControl(s) {
		return fmt.Errorf("version_declared contains control character")
	}
	return nil
}

func (i Inventory) Validate() error {
	if i.Schema != "aadn-inventory/1" {
		return fmt.Errorf("schema must be aadn-inventory/1")
	}
	switch i.Coverage {
	case "complete_declared", "partial", "unknown":
	default:
		return fmt.Errorf("invalid coverage %q", i.Coverage)
	}
	if i.Entries == nil {
		return fmt.Errorf("entries required")
	}
	if len(i.Entries) > MaxEntries {
		return fmt.Errorf("too many entries: %d > %d", len(i.Entries), MaxEntries)
	}
	for idx, e := range i.Entries {
		if err := ValidateProduct(e.Product); err != nil {
			return fmt.Errorf("entry %d: %w", idx, err)
		}
		if err := ValidateVersion(e.VersionDeclared); err != nil {
			return fmt.Errorf("entry %d: %w", idx, err)
		}
		if e.CategoryDeclared != "" && !taxonomy.ValidCategory(e.CategoryDeclared) {
			return fmt.Errorf("entry %d: invalid category_declared %q", idx, e.CategoryDeclared)
		}
		if e.CapabilitiesDeclared != nil {
			c := e.CapabilitiesDeclared
			for name, v := range map[string]string{
				"read":        c.Read,
				"write":       c.Write,
				"execute":     c.Execute,
				"connectors":  c.Connectors,
				"supervision": c.Supervision,
				"hosting":     c.Hosting,
			} {
				if v != "" && v != "yes" && v != "no" && v != "unknown" {
					return fmt.Errorf("entry %d: capability %s=%q invalid", idx, name, v)
				}
			}
		}
	}
	return nil
}
