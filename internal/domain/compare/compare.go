package compare

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"

	"aadn/internal/domain/snapshot"
)

// Diff is the result of comparing two snapshots.
type Diff struct {
	CoverageA        string        `json:"coverage_a"`
	CoverageB        string        `json:"coverage_b"`
	TaxonomyVersionA string        `json:"taxonomy_version_a"`
	TaxonomyVersionB string        `json:"taxonomy_version_b"`
	ProductsOnlyInA  []string      `json:"products_only_in_a"`
	ProductsOnlyInB  []string      `json:"products_only_in_b"`
	ProductsChanged  []ProductDiff `json:"products_changed"`
}

// ProductDiff describes what changed for one product key.
type ProductDiff struct {
	Key              string       `json:"key"`
	Product          string       `json:"product"`
	StateA           string       `json:"state_a,omitempty"`
	StateB           string       `json:"state_b,omitempty"`
	CategoryA        string       `json:"category_a,omitempty"`
	CategoryB        string       `json:"category_b,omitempty"`
	CountA           int          `json:"count_a"`
	CountB           int          `json:"count_b"`
	InstancesOnlyInA []InstanceFP `json:"instances_only_in_a,omitempty"`
	InstancesOnlyInB []InstanceFP `json:"instances_only_in_b,omitempty"`
}

// InstanceFP identifies one specific instance (version + capabilities).
type InstanceFP struct {
	Version     string `json:"version,omitempty"`
	Fingerprint string `json:"fingerprint"`
}

func keyOf(e snapshot.Entry) string {
	if e.CanonicalID != "" {
		return e.CanonicalID
	}
	return "product:" + e.Product
}

func instanceFP(e snapshot.Entry) InstanceFP {
	var capb string
	if e.CapabilitiesDeclared != nil {
		b, _ := json.Marshal(e.CapabilitiesDeclared)
		capb = string(b)
	}
	raw := e.ClassificationState + "|" + e.Category + "|" + e.VersionDeclared + "|" + capb
	sum := sha256.Sum256([]byte(raw))
	return InstanceFP{
		Version:     e.VersionDeclared,
		Fingerprint: hex.EncodeToString(sum[:]),
	}
}

func aggregate(s snapshot.Snapshot) map[string][]snapshot.Entry {
	m := map[string][]snapshot.Entry{}
	for _, e := range s.Entries {
		k := keyOf(e)
		m[k] = append(m[k], e)
	}
	for k := range m {
		sort.SliceStable(m[k], func(i, j int) bool {
			return instanceFP(m[k][i]).Fingerprint < instanceFP(m[k][j]).Fingerprint
		})
	}
	return m
}

func multisetDiff(a, b []InstanceFP) (onlyA, onlyB []InstanceFP) {
	aSet := map[string]int{}
	bSet := map[string]int{}
	for _, x := range a {
		aSet[x.Fingerprint]++
	}
	for _, x := range b {
		bSet[x.Fingerprint]++
	}
	keys := map[string]bool{}
	for k := range aSet {
		keys[k] = true
	}
	for k := range bSet {
		keys[k] = true
	}
	var sortedKeys []string
	for k := range keys {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)
	for _, k := range sortedKeys {
		ca, cb := aSet[k], bSet[k]
		if ca > cb {
			for i := 0; i < ca-cb; i++ {
				onlyA = append(onlyA, InstanceFP{Fingerprint: k, Version: findVersion(a, k)})
			}
		} else if cb > ca {
			for i := 0; i < cb-ca; i++ {
				onlyB = append(onlyB, InstanceFP{Fingerprint: k, Version: findVersion(b, k)})
			}
		}
	}
	sort.Slice(onlyA, func(i, j int) bool { return onlyA[i].Fingerprint < onlyA[j].Fingerprint })
	sort.Slice(onlyB, func(i, j int) bool { return onlyB[i].Fingerprint < onlyB[j].Fingerprint })
	return
}

func findVersion(list []InstanceFP, fp string) string {
	for _, x := range list {
		if x.Fingerprint == fp {
			return x.Version
		}
	}
	return ""
}

func Compare(a, b snapshot.Snapshot) Diff {
	am := aggregate(a)
	bm := aggregate(b)

	d := Diff{
		CoverageA:        a.InventoryCoverage,
		CoverageB:        b.InventoryCoverage,
		TaxonomyVersionA: a.TaxonomyVersion,
		TaxonomyVersionB: b.TaxonomyVersion,
	}

	allKeys := map[string]bool{}
	for k := range am {
		allKeys[k] = true
	}
	for k := range bm {
		allKeys[k] = true
	}
	var keys []string
	for k := range allKeys {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		ea, inA := am[k]
		eb, inB := bm[k]

		if !inA && inB {
			d.ProductsOnlyInB = append(d.ProductsOnlyInB, k)
			continue
		}
		if inA && !inB {
			d.ProductsOnlyInA = append(d.ProductsOnlyInA, k)
			continue
		}

		aFPs := make([]InstanceFP, len(ea))
		for i, e := range ea {
			aFPs[i] = instanceFP(e)
		}
		bFPs := make([]InstanceFP, len(eb))
		for i, e := range eb {
			bFPs[i] = instanceFP(e)
		}
		onlyA, onlyB := multisetDiff(aFPs, bFPs)

		stateChanged := ea[0].ClassificationState != eb[0].ClassificationState
		catChanged := ea[0].Category != eb[0].Category

		if len(onlyA) > 0 || len(onlyB) > 0 || stateChanged || catChanged {
			d.ProductsChanged = append(d.ProductsChanged, ProductDiff{
				Key:              k,
				Product:          ea[0].Product,
				StateA:           ea[0].ClassificationState,
				StateB:           eb[0].ClassificationState,
				CategoryA:        ea[0].Category,
				CategoryB:        eb[0].Category,
				CountA:           len(ea),
				CountB:           len(eb),
				InstancesOnlyInA: onlyA,
				InstancesOnlyInB: onlyB,
			})
		}
	}
	return d
}
