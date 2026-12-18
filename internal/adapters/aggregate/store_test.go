package aggregate

import (
	"aadn/internal/application"
	"aadn/internal/domain/aggregate"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aadn/internal/domain/contribution"
	"aadn/internal/domain/ids"
)

func mkContrib(id, period, cov string, cats map[string]int) contribution.Contribution {
	var catList []contribution.CategoryCount
	for k, v := range cats {
		catList = append(catList, contribution.CategoryCount{Category: k, Count: v})
	}
	// sort required by Validate
	for i := 1; i < len(catList); i++ {
		if catList[i-1].Category > catList[i].Category {
			catList[i-1], catList[i] = catList[i], catList[i-1]
		}
	}
	return contribution.Contribution{
		Schema: "aadn-contribution/1", ContributionID: id,
		Period:          period,
		TaxonomyVersion: "0.1", Coverage: cov,
		Environment: "desktop", Categories: catList,
	}
}

func writeContrib(t *testing.T, dir string, c contribution.Contribution) string {
	t.Helper()
	b, err := c.MarshalJSONIndent()
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), c.ContributionID+".json")
	if err := os.WriteFile(p, b, 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestImportDedupConflict(t *testing.T) {
	dir := t.TempDir()
	ws, err := NewWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := ids.New()
	c := mkContrib(id, "2026-12", "partial", map[string]int{"coding_agent": 2})
	p1 := writeContrib(t, dir, c)
	p2 := writeContrib(t, dir, c)

	conflict := mkContrib(id, "2026-12", "partial", map[string]int{"coding_agent": 5})
	p3 := writeContrib(t, dir, conflict)

	res, err := ws.ImportFiles([]string{p1, p2, p3})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Accepted) != 1 {
		t.Errorf("expected 1 accepted, got %d: %+v", len(res.Accepted), res)
	}
	if len(res.Duplicate) != 1 {
		t.Errorf("expected 1 duplicate, got %d", len(res.Duplicate))
	}
	if len(res.Rejected) != 1 {
		t.Errorf("expected 1 conflict rejected, got %d", len(res.Rejected))
	}
}

func TestSmallCohortSuppressed(t *testing.T) {
	dir := t.TempDir()
	ws, _ := NewWorkspace(dir)
	for i := 0; i < 5; i++ {
		id, _ := ids.New()
		c := mkContrib(id, "2026-12", "partial", map[string]int{"coding_agent": 1})
		if _, err := ws.ImportFiles([]string{writeContrib(t, dir, c)}); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := ws.BuildReport()
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Suppressed {
		t.Errorf("expected suppressed for < %d cohorts", aggregate.SmallCohortThreshold)
	}
	if len(rep.CategoryCounts) != 0 {
		t.Errorf("expected no categories when suppressed")
	}
}

func TestPerCellSuppression(t *testing.T) {
	dir := t.TempDir()
	ws, _ := NewWorkspace(dir)
	// 10 in 2026-12 with partial coverage (>= threshold)
	for i := 0; i < 10; i++ {
		id, _ := ids.New()
		c := mkContrib(id, "2026-12", "partial", map[string]int{"coding_agent": 1})
		if _, err := ws.ImportFiles([]string{writeContrib(t, dir, c)}); err != nil {
			t.Fatal(err)
		}
	}
	// 3 in 2026-11 with complete_declared coverage (both small)
	for i := 0; i < 3; i++ {
		id, _ := ids.New()
		c := mkContrib(id, "2026-11", "complete_declared", map[string]int{"coding_agent": 1})
		if _, err := ws.ImportFiles([]string{writeContrib(t, dir, c)}); err != nil {
			t.Fatal(err)
		}
	}

	rep, err := ws.BuildReport()
	if err != nil {
		t.Fatal(err)
	}
	if rep.Suppressed {
		t.Fatal("total cohort should not be suppressed (13 >= 10)")
	}

	if len(rep.CoverageBreakdown) != 1 || rep.CoverageBreakdown[0].Coverage != "partial" || len(rep.PeriodBreakdown) != 1 || rep.PeriodBreakdown[0].Period != "2026-12" {
		t.Fatal("unexpected breakdown")
	}
}

func TestReportReflectsLog(t *testing.T) {
	dir := t.TempDir()
	ws, _ := NewWorkspace(dir)
	id, _ := ids.New()
	c := mkContrib(id, "2026-12", "partial", map[string]int{"coding_agent": 1})
	p := writeContrib(t, dir, c)

	if _, err := ws.ImportFiles([]string{p}); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.ImportFiles([]string{p}); err != nil {
		t.Fatal(err)
	}

	rep, err := ws.BuildReport()
	if err != nil {
		t.Fatal(err)
	}
	if rep.ImportsAccepted != 1 {
		t.Errorf("ImportsAccepted=%d, want 1", rep.ImportsAccepted)
	}
	if rep.ImportsDuplicate != 1 {
		t.Errorf("ImportsDuplicate=%d, want 1", rep.ImportsDuplicate)
	}
}

func TestExcludeNotInReport(t *testing.T) {
	dir := t.TempDir()
	ws, _ := NewWorkspace(dir)
	var idsList []string
	for i := 0; i < 12; i++ {
		id, _ := ids.New()
		c := mkContrib(id, "2026-12", "partial", map[string]int{"coding_agent": 1})
		if _, err := ws.ImportFiles([]string{writeContrib(t, dir, c)}); err != nil {
			t.Fatal(err)
		}
		idsList = append(idsList, id)
	}

	if err := ws.Exclude(idsList[0]); err != nil {
		t.Fatal(err)
	}

	rep, err := ws.BuildReport()
	if err != nil {
		t.Fatal(err)
	}
	if rep.ContributionsExcluded != 1 {
		t.Errorf("expected 1 excluded, got %d", rep.ContributionsExcluded)
	}
	if rep.ContributionsActive != 11 {
		t.Errorf("expected 11 active, got %d", rep.ContributionsActive)
	}
	if rep.Suppressed {
		t.Error("expected not suppressed for 11 active contributions")
	}
}

func TestWriteErrorNoPartial(t *testing.T) {
	dir := t.TempDir()
	ws, _ := NewWorkspace(dir)

	ro := filepath.Join(dir, "contributions")
	if err := os.Chmod(ro, 0555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(ro, 0755)

	id, _ := ids.New()
	c := mkContrib(id, "2026-12", "partial", map[string]int{"coding_agent": 1})
	src := filepath.Join(t.TempDir(), id+".json")
	b, _ := c.MarshalJSONIndent()
	os.WriteFile(src, b, 0644)

	res, err := ws.ImportFiles([]string{src})
	if err == nil || len(res.Accepted) != 0 {
		t.Fatal("filesystem does not enforce read-only dir; cannot verify partial-write prevention")
	}
	entries, _ := os.ReadDir(ro)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("partial tmp file left: %s", e.Name())
		}
	}
}

func NewWorkspace(dir string) (application.Observatory, error) {
	repo, e := Open(dir)
	return application.Observatory{Store: repo, Input: ReadContribution}, e
}
func TestRollbackAndCorruption(t *testing.T) {
	dir := t.TempDir()
	ws, e := NewWorkspace(dir)
	if e != nil {
		t.Fatal(e)
	}
	id, _ := ids.New()
	p := writeContrib(t, dir, mkContrib(id, "2026-01", "partial", map[string]int{"unknown": 1}))
	if _, e := ws.ImportFiles([]string{p, p + ".missing"}); e == nil {
		t.Fatal("missing I/O error")
	}
	r, e := ws.BuildReport()
	if e != nil || r.ImportsTotal != 0 {
		t.Fatal("partial transaction")
	}
	if e := os.WriteFile(filepath.Join(dir, "contributions", "state.json"), []byte("{}"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := ws.BuildReport(); e == nil {
		t.Fatal("corrupt state accepted")
	}
}
