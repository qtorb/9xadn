package record_test

// Synthetic fixture v1 as the source: no network.

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/adapter/record"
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

type call struct {
	read   []string
	expand string
}

// What the recorder gives, a served sample gives back call for call, at no
// cost; past its limit an entity is left out and answered with nothing to show.
func TestRecordAndServe(t *testing.T) {
	d := load(t)
	a, _ := d.Peek("Q900033")
	calls := []call{
		{nil, "Q900033"}, // 2 requests
		{a.In[:3], ""},   // 1
		{nil, a.In[0]},   // 2: limit 5 reached
		{nil, a.In[1]},   // left out (would cost 2)
		{a.In[3:5], ""},  // left out
		{a.In[3:4], ""},  // still left out, not asked again
		{a.In[:2], ""},   // served: a read and the read of an expansion
		{nil, "Q900033"}, // served
	}
	rec := record.New(&fixture.Graph{D: d}, 5)
	var got [][]explore.Observation
	for i, c := range calls {
		obs, _, err := rec.Observe(context.Background(), c.read, c.expand)
		if err != nil || len(obs) != len(c.read)+min(1, len(c.expand)) {
			t.Fatalf("call %d: %v", i, err)
		}
		for _, o := range obs {
			if err := explore.ValidateObservation(o, explore.RulesV1().Langs); err != nil {
				t.Fatalf("call %d %s: %v", i, o.QID, err)
			}
		}
		got = append(got, obs)
	}
	if rec.Used != 5 {
		t.Fatalf("used %d requests, limit 5", rec.Used)
	}
	if o := got[3][0]; !o.Expanded || o.In != nil || o.Label != nil {
		t.Fatalf("an expansion left out has nothing to show: %+v", o)
	}
	if o := got[4][0]; o.Label != nil || o.Expanded {
		t.Fatalf("a read left out has nothing to show: %+v", o)
	}
	s := rec.Sample()
	s.Real, s.Source, s.Anchors, s.Note = true, "www.wikidata.org", []string{"Q900033"}, "prova sintètica"
	raw, err := record.Encode(s)
	if err != nil {
		t.Fatal(err)
	}
	back, err := record.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	served := record.Serve(back)
	for i, c := range calls {
		obs, req, err := served.Observe(context.Background(), c.read, c.expand)
		if err != nil || req != 0 {
			t.Fatalf("served call %d: %v, %d requests", i, err, req)
		}
		for j := range obs {
			if explore.ObsHash(obs[j]) != explore.ObsHash(got[i][j]) {
				t.Fatalf("served call %d differs on %s", i, obs[j].QID)
			}
		}
	}
}

type failing struct{}

func (failing) Observe(context.Context, []string, string) ([]explore.Observation, int, error) {
	return nil, 1, errors.New("fallada simulada")
}

// A failure of the source leaves the entities out; it is counted, not retried.
func TestFailureLeavesOut(t *testing.T) {
	rec := record.New(failing{}, 100)
	for range 2 {
		obs, _, err := rec.Observe(context.Background(), []string{"Q1"}, "Q2")
		if err != nil || len(obs) != 2 || obs[0].Label != nil || obs[1].Label != nil || !obs[1].Expanded {
			t.Fatalf("%v %+v", err, obs)
		}
	}
	if rec.Fails != 1 || rec.Used != 1 {
		t.Fatalf("fails %d, used %d: asked again", rec.Fails, rec.Used)
	}
}

func TestParseRejects(t *testing.T) {
	for name, raw := range map[string]string{
		"synthetic":   `{"Version":1,"Real":false,"Source":"www.wikidata.org","Anchors":["Q1"]}`,
		"other host":  `{"Version":1,"Real":true,"Source":"example.org","Anchors":["Q1"]}`,
		"unknown key": `{"Version":1,"Real":true,"Source":"www.wikidata.org","Anchors":["Q1"],"Text":"x"}`,
		"read with In": `{"Version":1,"Real":true,"Source":"www.wikidata.org","Anchors":["Q1"],
			"Read":[{"QID":"Q2","Rev":"","Day":0,"Label":null,"Desc":null,"Classes":null,"Edges":null,"In":["Q3"],"InDegree":1,"Sitelinks":null,"Wikis":0,"Expanded":false}]}`,
	} {
		if _, err := record.Parse([]byte(raw)); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

// An entity left out when read stays left out as a read, even after it is
// expanded later, so a served sample answers as the recording did.
func TestLeftOutIsStable(t *testing.T) {
	d := load(t)
	rec := record.New(&fixture.Graph{D: d}, 0)
	ctx := context.Background()
	first, _, _ := rec.Observe(ctx, []string{"Q900033"}, "")
	rec.Limit = 10
	exp, _, _ := rec.Observe(ctx, nil, "Q900033")
	again, _, _ := rec.Observe(ctx, []string{"Q900033"}, "")
	if first[0].Label != nil || again[0].Label != nil || exp[0].Label == nil || !exp[0].Expanded {
		t.Fatalf("read %+v, expanded %+v, read again %+v", first[0], exp[0], again[0])
	}
	s := rec.Sample()
	s.Real, s.Source, s.Anchors = true, "www.wikidata.org", []string{"Q900033"}
	served := record.Serve(s)
	r, _, _ := served.Observe(ctx, []string{"Q900033"}, "")
	e, _, _ := served.Observe(ctx, nil, "Q900033")
	if r[0].Label != nil || explore.ObsHash(e[0]) != explore.ObsHash(exp[0]) {
		t.Fatal("served sample differs from the recording")
	}
}
