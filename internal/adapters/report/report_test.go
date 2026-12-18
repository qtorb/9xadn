package report

import (
	"aadn/internal/domain/aggregate"
	"aadn/internal/domain/contribution"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSuppressionAndOrder(t *testing.T) {
	var inputs []contribution.Contribution
	for i := 0; i < 11; i++ {
		c := contribution.Contribution{ContributionID: fmt.Sprintf("%032x", i), Coverage: "partial", Period: "2026-01", Environment: "desktop", Categories: []contribution.CategoryCount{{Category: "coding_agent", Count: 1}}}
		if i == 10 {
			c.Coverage = "complete_declared"
			c.Period = "2025-11"
			c.Environment = "server"
			c.Categories = []contribution.CategoryCount{{Category: "specialized_agent", Count: 937}}
		}
		inputs = append(inputs, c)
	}
	r := aggregate.Summarize(inputs, nil, "<script>alert(1)</script>")
	slices.Reverse(inputs)
	if !reflect.DeepEqual(r, aggregate.Summarize(inputs, nil, r.GeneratedAt)) {
		t.Fatal("order affected report")
	}
	j, e := json.Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	h, e := RenderHTML(r)
	if e != nil {
		t.Fatal(e)
	}
	for _, data := range []string{string(j), string(h)} {
		for _, bad := range []string{"<script>", "complete_declared", "2025-11", "server", "specialized_agent", "937", "947", "% (n="} {
			if strings.Contains(data, bad) {
				t.Fatal(bad)
			}
		}
		if !strings.Contains(data, "coding_agent") {
			t.Fatal("missing permitted cell")
		}
	}
	if !strings.Contains(string(h), "&lt;script&gt;") {
		t.Fatal("HTML not escaped")
	}
	inputs = inputs[1:]
	r = aggregate.Summarize(inputs, nil, "")
	if *r.TotalObservations != 10 || r.CategoryCounts[0].ShareStr != "100.0% (n=10)" {
		t.Fatal(r)
	}
	for i := range inputs {
		inputs[i].Categories = nil
	}
	r = aggregate.Summarize(inputs, nil, "")
	if r.Status != "sin datos" || len(r.CategoryCounts) != 0 {
		t.Fatal(r)
	}
}
