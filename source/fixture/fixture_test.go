package fixture_test

import (
	"os"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/source/fixture"
)

func TestLoad(t *testing.T) {
	raw, err := os.ReadFile("../../explore/testdata/graph/synthetic-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	g, err := fixture.Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(g.Nodes()); n < 250 || n > 350 {
		t.Fatalf("%d nodes, expected about 300", n)
	}
	for _, q := range g.Nodes() {
		if !strings.HasPrefix(q, "Q90") {
			t.Fatalf("node %s is not a fictitious QID", q)
		}
	}
	src := &fixture.Source{G: g, FailOnCall: 2}
	if _, err := src.Get("Q901001"); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Get("Q901001"); err == nil {
		t.Fatal("FailOnCall ignored")
	}
	if _, err := src.Get("Q5"); err != fixture.ErrNotFound {
		t.Fatalf("missing node: %v", err)
	}
}

func TestRejectUnlabelled(t *testing.T) {
	for _, raw := range []string{
		`{"Version":1,"Synthetic":false,"Note":"sintètic","Nodes":[]}`,
		`{"Version":1,"Synthetic":true,"Note":"real","Nodes":[]}`,
		`{"Version":1,"Synthetic":true,"Note":"sintètic","Nodes":[],"Extra":1}`,
		`{"Version":1,"Synthetic":true,"Note":"sintètic","Nodes":[{"QID":"Q1","Rev":"1"},{"QID":"Q1","Rev":"1"}]}`,
		`{"Version":1,"Synthetic":true,"Note":"sintètic","Nodes":[{"QID":"bad","Rev":"1"}]}`,
	} {
		if _, err := fixture.Load([]byte(raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
