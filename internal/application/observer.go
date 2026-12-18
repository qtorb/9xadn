package application

import (
	"aadn/internal/domain/contribution"
	"aadn/internal/domain/inventory"
	"aadn/internal/domain/snapshot"
	"aadn/internal/domain/taxonomy"
	"aadn/internal/errs"
	"strings"
)

func Classify(inv inventory.Inventory, tax *taxonomy.Taxonomy) []snapshot.Entry {
	entries := make([]snapshot.Entry, 0, len(inv.Entries))
	for _, e := range inv.Entries {
		r := tax.Classify(e.Product)
		cap := inventory.Capabilities{}
		if e.CapabilitiesDeclared != nil {
			cap = *e.CapabilitiesDeclared
		}
		for _, v := range []*string{&cap.Read, &cap.Write, &cap.Execute, &cap.Connectors, &cap.Supervision, &cap.Hosting} {
			if *v == "" {
				*v = "unknown"
			}
		}
		entries = append(entries, snapshot.Entry{Product: e.Product, CanonicalID: r.CanonicalID, ClassificationState: r.State, Category: r.Category, VersionDeclared: e.VersionDeclared, CapabilitiesDeclared: &cap})
	}
	return entries
}

// Review receives an immutable representation of exactly what could be written.
func Contribute(s snapshot.Snapshot, env string, exclude []string, review func(string) bool, save func([]byte) error) error {
	c, e := contribution.Build(s, env, exclude)
	if e != nil || c.Validate() != nil {
		return errs.Invalid("revise entorno y categorías")
	}
	b, e := c.MarshalJSONIndent()
	if e != nil {
		return e
	}
	if !review(string(b)) {
		return errs.Cancel("cancelado sin escritura")
	}
	return save(b)
}

func Correct(orig snapshot.Snapshot, newID, product, category string, exclude bool) (snapshot.Snapshot, error) {
	out := []snapshot.Entry{}
	matched := 0
	for _, e := range orig.Entries {
		if strings.EqualFold(e.Product, product) {
			matched++
			if exclude {
				continue
			}
			e.ClassificationState = "user_corrected"
			e.Category = category
		}
		out = append(out, e)
	}
	if matched == 0 {
		return snapshot.Snapshot{}, errs.Invalid("producto ausente")
	}
	corrected := snapshot.Snapshot{
		Schema:            "aadn-snapshot/1",
		CapturedAt:        orig.CapturedAt,
		LocalSnapshotID:   newID,
		TaxonomyVersion:   orig.TaxonomyVersion,
		InventoryCoverage: orig.InventoryCoverage,
		Entries:           out,
		CorrectionOf:      orig.LocalSnapshotID,
	}

	return corrected, nil
}
