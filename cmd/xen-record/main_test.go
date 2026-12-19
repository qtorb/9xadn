package main

// A synthetic Wikidata in memory behind the real client: no network.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/record"
)

// fakeWD is a small synthetic graph: entity n points to 3n+1, 3n+2 and 3n+3
// through whitelisted properties, and is pointed to by n/3.
type fakeWD struct {
	labels map[string]string
	sent   int
	hosts  map[string]bool
}

func (f *fakeWD) RoundTrip(r *http.Request) (*http.Response, error) {
	f.sent++
	f.hosts[r.URL.Host] = true
	q := r.URL.Query()
	var body any
	switch q.Get("action") {
	case "wbgetentities":
		ents := map[string]any{}
		for _, id := range strings.Split(q.Get("ids"), "|") {
			n, _ := strconv.Atoi(id[1:])
			label := f.labels[id]
			if label == "" {
				label = "entitat sintètica " + id
			}
			claim := func(t int) []any {
				return []any{map[string]any{"rank": "normal", "mainsnak": map[string]any{"snaktype": "value",
					"datavalue": map[string]any{"type": "wikibase-entityid", "value": map[string]any{"id": "Q" + strconv.Itoa(t)}}}}}
			}
			ents[id] = map[string]any{"id": id, "lastrevid": 100 + n,
				"labels":       map[string]any{"en": map[string]string{"value": label}, "ca": map[string]string{"value": label}},
				"descriptions": map[string]any{"en": map[string]string{"value": "sintètic"}, "ca": map[string]string{"value": "sintètic"}},
				"sitelinks":    map[string]any{"enwiki": map[string]string{"title": label}, "cawiki": map[string]string{"title": label}},
				"claims":       map[string]any{"P361": claim(3*n + 1), "P366": claim(3*n + 2), "P921": claim(3*n + 3), "P31": claim(5)},
			}
		}
		body = map[string]any{"entities": ents}
	case "query":
		s := q.Get("srsearch")
		id := s[strings.LastIndex(s, "=")+1:]
		n, _ := strconv.Atoi(id[1:])
		hits := []any{}
		if n > 3 {
			hits = append(hits, map[string]string{"title": "Q" + strconv.Itoa(n/3)})
		}
		body = map[string]any{"query": map[string]any{"searchinfo": map[string]int{"totalhits": len(hits)}, "search": hits}}
	default:
		return nil, fmt.Errorf("unexpected request")
	}
	raw, _ := json.Marshal(body)
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(raw)), Request: r}, nil
}

func newFake() *fakeWD {
	l := map[string]string{}
	for _, a := range Anchors {
		l[a.QID] = a.Label
	}
	return &fakeWD{labels: l, hosts: map[string]bool{}}
}

func su(f *fakeWD) setup {
	return setup{Transport: f, Gap: time.Nanosecond, Seeds: 2, Now: func() time.Time { return time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC) }}
}

func TestRecord(t *testing.T) {
	f := newFake()
	out := filepath.Join(t.TempDir(), "wd-sample-v1.json")
	var so, se bytes.Buffer
	if code := run(context.Background(), []string{"--out", out}, &so, &se, su(f)); code != 0 {
		t.Fatalf("exit %d: %s", code, se.String())
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	s, err := record.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if s.Requests > Cap || f.sent != s.Requests || len(f.hosts) != 1 || !f.hosts["www.wikidata.org"] || len(s.Anchors) != 5 || s.Day != 20806 {
		t.Fatalf("requests %d (sent %d), hosts %v, anchors %v, day %d", s.Requests, f.sent, f.hosts, s.Anchors, s.Day)
	}
	t.Log(so.String())
	if !strings.Contains(so.String(), "alarma") || strings.Contains(so.String(), "Paris") {
		t.Fatalf("output: %s", so.String())
	}
	// Recorded once: never overwritten.
	if code := run(context.Background(), []string{"--out", out}, io.Discard, &se, su(newFake())); code != 1 {
		t.Fatal("an existing sample was overwritten")
	}
}

func TestLabelMismatch(t *testing.T) {
	f := newFake()
	f.labels["Q7378"] = "Elephantidae"
	out := filepath.Join(t.TempDir(), "s.json")
	var se bytes.Buffer
	if code := run(context.Background(), []string{"--out", out}, io.Discard, &se, su(f)); code != 1 || !strings.Contains(se.String(), "etiqueta_no_coincideix Q7378") {
		t.Fatalf("exit %d: %s", code, se.String())
	}
	if _, err := os.Stat(out); err == nil || f.sent != 1 {
		t.Fatalf("recorded after a label mismatch (%d requests)", f.sent)
	}
}
