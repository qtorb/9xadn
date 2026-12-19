package graph

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/adapter/record"
)

// CTO36 harness on development data: T per anchor through a recorder with a
// cap, then the same over the served sample gives the same result, byte for
// byte, with no request (G6). The figures are not a criterion here.
func TestRealT(t *testing.T) {
	d := load(t)
	anchors := []string{"Q900033", "Q900091"}
	rec := record.New(&fixture.Graph{D: d}, 0)
	cfg := Config{Anchors: anchors, Seeds: 3, Cycles: 7, Budget: 60, Source: rec}
	res, err := RealT(context.Background(), cfg, func(int) { rec.Limit += 40 }) // small on purpose, so that entities are left out
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Anchors) != 2 || res.Verified == 0 || res.Anchors[0].T.MaxRequests > 60 {
		t.Fatalf("%+v", res)
	}
	first := res.Anchors
	if rec.Used > 80 || rec.Out == 0 {
		t.Fatalf("used %d of 80, %d left out: the cap is not exercised", rec.Used, rec.Out)
	}
	s := rec.Sample()
	s.Real, s.Source, s.Anchors = true, "www.wikidata.org", anchors
	raw, err := record.Encode(s)
	if err != nil {
		t.Fatal(err)
	}
	back, err := record.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	served := record.Serve(back)
	cfg.Source = served
	again, err := RealT(context.Background(), cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := range first { // served answers cost no request
		if again.Anchors[i].T.MaxRequests != 0 {
			t.Fatal("a served sample declared requests")
		}
		first[i].T.MaxRequests = 0
	}
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(again.Anchors)
	if string(a) != string(b) || served.Used != 0 {
		t.Fatalf("served sample differs from the recording:\n%s\n%s", a, b)
	}
	if again.Alarm != (again.BeatFinds < AlarmMin) {
		t.Fatal("alarm")
	}
}
