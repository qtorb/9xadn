package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/adapter/record"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/lab/graph"
)

// --sample runs CTO36 on a recorded sample without the network. The sample
// here is recorded from the synthetic v1 fixture into a temporary folder: it
// is a test of the command, never data.
func TestSample(t *testing.T) {
	raw, err := os.ReadFile("../../explore/testdata/graph/synthetic-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := fixture.Load(raw, explore.RulesV1().Langs)
	if err != nil {
		t.Fatal(err)
	}
	anchors := []string{"Q900033", "Q900091"}
	rec := record.New(&fixture.Graph{D: d}, 0)
	want, err := graph.RealT(context.Background(), graph.Config{Anchors: anchors, Seeds: 2, Cycles: 7, Budget: 60, Rules: explore.RulesHashV2(), Source: rec},
		func(int) { rec.Limit += 300 })
	if err != nil {
		t.Fatal(err)
	}
	s := rec.Sample()
	s.Real, s.Source, s.Anchors = true, "www.wikidata.org", anchors
	js, _ := record.Encode(s)
	dir := t.TempDir()
	name := filepath.Join(dir, "sample.json")
	if err := os.WriteFile(name, js, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := run(context.Background(), []string{"--sample", name, "--out", dir, "--seeds", "2"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "CTO36") || !strings.Contains(out.String(), "alarma") {
		t.Fatalf("output: %s", out.String())
	}
	b, err := os.ReadFile(filepath.Join(dir, "real.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got graph.RealResult
	if err := json.Unmarshal(b, &got); err != nil || got.RulesHash != explore.RulesHashV2() || len(got.Anchors) != 2 {
		t.Fatalf("%v %+v", err, got)
	}
	for i := range got.Anchors {
		if got.Anchors[i].T.Count != want.Anchors[i].T.Count || got.Anchors[i].T.WinsFindings != want.Anchors[i].T.WinsFindings {
			t.Fatal("the served sample gives another T than the recording")
		}
	}
}
