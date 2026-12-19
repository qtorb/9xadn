package fixture_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

func load(t *testing.T) *fixture.Data {
	t.Helper()
	raw, err := os.ReadFile("../../explore/testdata/graph/synthetic-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := fixture.Load(raw, explore.RulesV1().Langs)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLoad(t *testing.T) {
	d := load(t)
	if n := len(d.Nodes()); n < 250 || n > 350 {
		t.Fatalf("%d nodes, expected about 300", n)
	}
	for _, q := range d.Nodes() {
		if !strings.HasPrefix(q, "Q90") {
			t.Fatalf("node %s is not a fictitious QID", q)
		}
	}
	// Only accepted languages survive (minimisation).
	o, _ := d.Peek("Q901011")
	if _, ok := o.Label["fr"]; ok || o.Sitelinks["frwiki"] != "" || o.Sitelinks["cawiki"] == "" {
		t.Fatalf("languages not filtered: %v %v", o.Label, o.Sitelinks)
	}
	if u, _ := d.Peek("Q905003"); len(u.Label) != 0 {
		t.Fatalf("node without accepted label kept %v", u.Label)
	}
	if a, _ := d.Peek("Q901010"); !strings.Contains(strings.Join(a.In, ","), "Q902033") {
		t.Fatal("the stale incoming link is missing from the fixture")
	}
}

func TestObserve(t *testing.T) {
	g := &fixture.Graph{D: load(t), FailOnCall: 3}
	batch := explore.RulesV1().BatchMax
	var many []string
	for _, q := range load(t).Nodes()[:batch+1] {
		many = append(many, q)
	}
	if obs, req, err := g.Observe(context.Background(), many, ""); err != nil || len(obs) != batch+1 || req != 2 || obs[0].Expanded || obs[0].In != nil {
		t.Fatalf("batch of %d: %d obs, %d requests, %v", batch+1, len(obs), req, err)
	}
	// CTO33: the expansion comes last, with its incoming links, and costs a search more.
	obs, req, err := g.Observe(context.Background(), []string{"Q901001"}, "Q901010")
	if err != nil || len(obs) != 2 || req != 2 || obs[0].Expanded || !obs[1].Expanded || obs[1].QID != "Q901010" || len(obs[1].In) == 0 {
		t.Fatalf("read and expand: %+v, %d requests, %v", obs, req, err)
	}
	// CTO34: Wikis follows the in-degree.
	if o, _ := load(t).Peek("Q901010"); o.Wikis != o.InDegree*explore.RulesV1().WikisCap/fixture.SyntheticDegreeCap {
		t.Fatalf("Wikis %d for in-degree %d", o.Wikis, o.InDegree)
	}
	if _, _, err := g.Observe(context.Background(), []string{"Q901001"}, ""); err == nil {
		t.Fatal("FailOnCall ignored")
	}
	if _, req, err := g.Observe(context.Background(), []string{"Q5"}, ""); err == nil || req != 1 {
		t.Fatalf("missing node: %d requests, %v", req, err)
	}
	if g.Requests != 6 || g.Calls != 4 {
		t.Fatalf("counted %d requests in %d calls", g.Requests, g.Calls)
	}
}

func TestRejectUnlabelled(t *testing.T) {
	langs := explore.RulesV1().Langs
	for _, raw := range []string{
		`{"Version":1,"Synthetic":false,"Note":"sintètic","Nodes":[]}`,
		`{"Version":1,"Synthetic":true,"Note":"real","Nodes":[]}`,
		`{"Version":1,"Synthetic":true,"Note":"sintètic","Nodes":[],"Extra":1}`,
		`{"Version":1,"Synthetic":true,"Note":"sintètic","Nodes":[{"QID":"Q1","Rev":"1","InDegree":0},{"QID":"Q1","Rev":"1","InDegree":0}]}`,
		`{"Version":1,"Synthetic":true,"Note":"sintètic","Nodes":[{"QID":"bad","Rev":"1","InDegree":0}]}`,
		`{"Version":1,"Synthetic":true,"Note":"sintètic","Nodes":[{"QID":"Q1","Rev":"1","InDegree":1,"In":[{"P":"P361","Q":"Q2"}]},{"QID":"Q2","Rev":"1","InDegree":0}]}`,
	} {
		if _, err := fixture.Load([]byte(raw), langs); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
