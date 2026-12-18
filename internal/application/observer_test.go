package application

import (
	"aadn/internal/domain/snapshot"
	"aadn/internal/errs"
	"testing"
)

func TestReview(t *testing.T) {
	s := snapshot.Snapshot{CapturedAt: "2026-01-01T00:01:00+01:00", TaxonomyVersion: "0.1", InventoryCoverage: "unknown"}
	for _, allow := range []bool{false, true} {
		var shown, saved string
		e := Contribute(s, "", nil, func(body string) bool { shown = body; return allow }, func(b []byte) error { saved = string(b); return nil })
		if shown == "" || allow && (e != nil || shown != saved) || !allow && (errs.ExitCode(e) != 5 || saved != "") {
			t.Fatal(e)
		}
	}
}
