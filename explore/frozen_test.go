package explore_test

// CTO13 (encàrrec 10, last step): frozen test vectors. Two journals written
// once with the rules of this sprint and kept in Git: a v2 journal with ajust,
// feedback, and read and expanded observations, and a v2-control journal with
// activa_experiencia. They must always parse, replay and encode back byte for
// byte; their SHA-256 is fixed here, so they cannot be rewritten in silence.
// Synthetic fixture v1.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/qtorb/9xadn/explore"
)

var frozen = map[string]string{
	"v2.json":             "ee3d772bf3f73f5ee60e9a90716856ca4264046a66ccce93105720bb41738ae2",
	"v2-obs.json":         "c6317d0e1b1f379cb5b49ec28fa9ab465298c4becfa6a2227b9efcd165f24f5a",
	"v2-control.json":     "6b40d5d5b8ce03954eaad84063334cf7c5ce6579e39d2db32e0c44964b0a4f1f",
	"v2-control-obs.json": "93ef2d54259a90cc9093642ac3d507b4e7d4c10e21192f9718037a73dd61f261",
}

func frozenDir() string { return filepath.Join("testdata", "frozen") }

// writeFrozen builds the vectors. It runs only with XEN_FROZEN_WRITE=1, once.
func writeFrozen(t *testing.T) {
	tr, store := v2run(t)
	s, err := explore.Replay(tr, store)
	if err != nil {
		t.Fatal(err)
	}
	find := tr.Events[slices.IndexFunc(tr.Events, func(e explore.Event) bool { return e.Kind == explore.KindFinding })]
	last := tr.Events[len(tr.Events)-1]
	fb, err := explore.Feedback(s, last.Day, find.Seq, "per_aqui_no")
	if err != nil {
		t.Fatal(err)
	}
	tr.Events = append(tr.Events, fb)
	tr, store = drive(t, tr, store, last.Day+1, 2)
	put(t, "v2", tr, store)

	ctl, cstore := drive(t, startWith(t, explore.RulesHashV2Control(), 4, anchorA), explore.Store{}, 1, 4)
	cs, err := explore.Replay(ctl, cstore)
	if err != nil {
		t.Fatal(err)
	}
	cl := ctl.Events[len(ctl.Events)-1]
	act, err := explore.Activate(cs, cl.Day)
	if err != nil {
		t.Fatal(err)
	}
	ctl.Events = append(ctl.Events, act)
	ctl, cstore = drive(t, ctl, cstore, cl.Day+1, 4)
	put(t, "v2-control", ctl, cstore)
}

func put(t *testing.T, name string, tr explore.Trajectory, store explore.Store) {
	raw, err := explore.Encode(tr)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(frozenDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(frozenDir(), name+".json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(frozenDir(), name+"-obs.json"), encodeObs(t, store), 0o644); err != nil {
		t.Fatal(err)
	}
}

// encodeObs is the observations sorted by hash, one JSON array.
func encodeObs(t *testing.T, store explore.Store) []byte {
	obs := make([]explore.Observation, 0, len(store))
	for _, h := range slices.Sorted(maps.Keys(store)) {
		obs = append(obs, store[h])
	}
	raw, err := json.MarshalIndent(obs, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestFrozenVectors(t *testing.T) {
	if os.Getenv("XEN_FROZEN_WRITE") == "1" {
		writeFrozen(t)
	}
	read := func(name string) []byte {
		raw, err := os.ReadFile(filepath.Join(frozenDir(), name))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(raw)
		if got := hex.EncodeToString(sum[:]); got != frozen[name] {
			t.Fatalf("%s changed: SHA-256 %s (frozen: CTO13)", name, got)
		}
		return raw
	}
	for _, c := range []struct {
		name  string
		rules string
		kinds []string
	}{
		{"v2", explore.RulesHashV2(), []string{explore.KindAdjust, explore.KindFeedback, explore.KindFinding}},
		{"v2-control", explore.RulesHashV2Control(), []string{explore.KindActivate, explore.KindAdjust}},
	} {
		raw, ob := read(c.name+".json"), read(c.name+"-obs.json")
		var obs []explore.Observation
		d := json.NewDecoder(bytes.NewReader(ob))
		d.DisallowUnknownFields()
		if err := d.Decode(&obs); err != nil {
			t.Fatal(err)
		}
		store := explore.Store{}
		for _, o := range obs {
			store[explore.ObsHash(o)] = o
		}
		tr, _, err := explore.Parse(raw, store)
		if err != nil {
			t.Fatalf("%s does not replay: %v", c.name, err)
		}
		if tr.Engine.RulesHash != c.rules {
			t.Fatalf("%s: rules %s", c.name, tr.Engine.RulesHash)
		}
		for _, k := range c.kinds {
			if count(tr, k) == 0 {
				t.Fatalf("%s has no %s", c.name, k)
			}
		}
		read, expanded := 0, 0
		for _, o := range obs {
			if o.Expanded {
				expanded++
			} else {
				read++
			}
		}
		if read == 0 || expanded == 0 {
			t.Fatalf("%s: %d read and %d expanded observations", c.name, read, expanded)
		}
		again, err := explore.Encode(tr)
		if err != nil || !bytes.Equal(again, raw) || !bytes.Equal(encodeObs(t, store), ob) {
			t.Fatalf("%s does not encode back byte for byte", c.name)
		}
	}
}
