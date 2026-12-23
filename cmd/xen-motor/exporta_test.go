package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/projectes"
)

// folder returns every file under dir with its bytes: what an order that
// only reads must leave as it was.
func folder(t *testing.T, dir string) map[string]string {
	t.Helper()
	got := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		got[p] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// TestExporta: the order returns the blocks of the organism byte for byte,
// writes nothing, and what it returns is imported whole into an empty folder.
func TestExporta(t *testing.T) {
	data, id := newXen(t)
	before := folder(t, data)
	send, _ := start(t, &motor{data: data, xenID: id, clock: fixed.Clock(day)})
	r := send(`{"ordre":"exporta"}`)
	if !r.OK || r.Error != "" || r.View != nil {
		t.Fatalf("exporta: %+v", r.Error)
	}
	traj, err := os.ReadFile(filepath.Join(data, id, "trajectory.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Blocks[files.BlockTrajectory], traj) {
		t.Fatal("the trajectory block is not the file")
	}
	obs := 0
	for k := range r.Blocks {
		if strings.HasPrefix(k, files.BlockObsPrefix) {
			obs++
		}
	}
	if obs == 0 {
		t.Fatalf("no observation in the export: %d blocks", len(r.Blocks))
	}
	if !reflect.DeepEqual(folder(t, data), before) {
		t.Fatal("exporta wrote in the folder of the organism")
	}
	// The same blocks, as the store itself gives them.
	j, err := files.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	want, err := j.Export(id)
	j.Close()
	if err != nil || !reflect.DeepEqual(want, r.Blocks) {
		t.Fatalf("blocks differ from the store's (%v)", err)
	}
	// Into an empty folder: the same organism, the same trajectory.
	dst := t.TempDir()
	j2, err := files.Open(dst)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := j2.Import(r.Blocks)
	j2.Close()
	if err != nil || got != id {
		t.Fatalf("import: %q %v", got, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, id, "trajectory.json")); !bytes.Equal(b, traj) {
		t.Fatal("the imported trajectory differs")
	}
	// On the wire the answer starts as xen-api expects it.
	raw, _ := json.Marshal(r)
	if !bytes.HasPrefix(raw, []byte(`{"ok":true,"blocs":{`)) {
		t.Fatalf("answer starts %.40s", raw)
	}
}

// TestExportaPausat: a paused organism is exported too, and stays paused.
func TestExportaPausat(t *testing.T) {
	data, id := newXen(t)
	j, err := files.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	err = app.PausarV2(j, fixed.Clock(day), id)
	j.Close()
	if err != nil {
		t.Fatal(err)
	}
	before := folder(t, data)
	send, _ := start(t, &motor{data: data, xenID: id, clock: fixed.Clock(day)})
	if r := send(`{"ordre":"exporta"}`); !r.OK || len(r.Blocks) < 2 {
		t.Fatalf("paused: %+v", r.Error)
	}
	if !reflect.DeepEqual(folder(t, data), before) {
		t.Fatal("exporta wrote in a paused organism")
	}
}

func TestExportaRefusada(t *testing.T) {
	data, id := newXen(t)
	send, _ := start(t, &motor{data: data, xenID: id, clock: fixed.Clock(day)})
	// The order takes nothing else.
	for _, q := range []string{`{"ordre":"exporta","dia":20808}`, `{"ordre":"exporta","proposta":1}`, `{"ordre":"exporta","resposta":"si"}`, `{"ordre":"exporta","xen":"x"}`} {
		if r := send(q); r.OK || r.Error != "bad_request" || r.Blocks != nil {
			t.Errorf("%s: %+v", q, r.Error)
		}
	}
	// A cycle in progress holds the lock: busy, and no block.
	j, err := files.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := j.Lock(id)
	if err != nil {
		t.Fatal(err)
	}
	if r := send(`{"ordre":"exporta"}`); r.OK || r.Error != "busy" || r.Blocks != nil {
		t.Fatalf("with the lock held: %s %d blocks", r.Error, len(r.Blocks))
	}
	if err := unlock(); err != nil {
		t.Fatal(err)
	}
	j.Close()
	if r := send(`{"ordre":"exporta"}`); !r.OK {
		t.Fatalf("after the cycle: %s", r.Error)
	}
	// The export leaves no lock behind: a cycle can start right after.
	if j, err = files.Open(data); err != nil {
		t.Fatal(err)
	}
	unlock, err = j.Lock(id)
	if err != nil {
		t.Fatalf("the export left the lock: %v", err)
	}
	unlock()
	j.Close()
	// Too big: a clear error, never a cut answer.
	was := maxExport
	maxExport = 4096
	r := send(`{"ordre":"exporta"}`)
	maxExport = was
	if r.OK || r.Error != "massa_gran" || r.Blocks != nil {
		t.Fatalf("too big: %+v", r.Error)
	}
	if r := send(`{"ordre":"exporta"}`); !r.OK {
		t.Fatalf("after the limit is back: %+v", r.Error)
	}
	// An empty place has nothing to export.
	send, _ = start(t, &motor{data: t.TempDir(), clock: fixed.Clock(day)})
	if r := send(`{"ordre":"exporta"}`); r.OK || r.Error != "sense_organisme" || r.Blocks != nil {
		t.Fatalf("empty place: %+v", r)
	}
}

// TestExportaLimitAlFil: the limit counts what goes on the wire, so xen-api,
// which reads up to the same figure, never sees a cut answer.
func TestExportaLimitAlFil(t *testing.T) {
	data, id := newXen(t)
	send, _ := start(t, &motor{data: data, xenID: id, clock: fixed.Clock(day)})
	r := send(`{"ordre":"exporta"}`)
	raw, _ := json.Marshal(r)
	was := maxExport
	defer func() { maxExport = was }()
	maxExport = len(raw) + 64 // the count is an upper bound, a little over
	if r := send(`{"ordre":"exporta"}`); !r.OK {
		t.Fatalf("an answer of %d bytes with the limit at %d: %s", len(raw), maxExport, r.Error)
	}
	maxExport = len(raw) - 1
	if r := send(`{"ordre":"exporta"}`); r.OK || r.Error != "massa_gran" {
		t.Fatalf("an answer of %d bytes passed a limit of %d", len(raw), maxExport)
	}
}

// TestExportaSorteig: within the blind days of a draw nothing is exported;
// the register carries the mode of each cycle (CTO62 bis).
func TestExportaSorteig(t *testing.T) {
	data, id := newXen(t)
	draw := filepath.Join(t.TempDir(), "sorteig.json")
	raw := projectes.EncodeDraw(projectes.NewDraw(id, day, 7))
	os.WriteFile(draw, raw, 0o600)
	os.WriteFile(draw+".sha256", projectes.EncodeDigest(raw, "sorteig.json"), 0o644)
	for _, d := range []int{day, day + projectes.DrawDays - 1} {
		send, _ := start(t, &motor{data: data, xenID: id, draw: draw, clock: fixed.Clock(d)})
		if r := send(`{"ordre":"exporta"}`); r.OK || r.Error != "sorteig_actiu" || r.Blocks != nil {
			t.Fatalf("day %d of the draw: %+v", d-day, r.Error)
		}
	}
	send, _ := start(t, &motor{data: data, xenID: id, draw: draw, clock: fixed.Clock(day + projectes.DrawDays)})
	if r := send(`{"ordre":"exporta"}`); !r.OK || len(r.Blocks) == 0 {
		t.Fatalf("after the draw: %+v", r.Error)
	}
	// A draw that was changed gives nothing either.
	os.WriteFile(draw, projectes.EncodeDraw(projectes.NewDraw(id, day-100, 8)), 0o600)
	if r := send(`{"ordre":"exporta"}`); r.OK || r.Error != "sorteig_no_coincideix" || r.Blocks != nil {
		t.Fatalf("changed draw: %+v", r.Error)
	}
}
