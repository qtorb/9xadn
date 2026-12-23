package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// TestExportaClientLent: the answer to exporta goes to xen-api, which
// passes it on at the pace of a browser for up to 25 seconds. The motor
// itself, with a SYNTHETIC organism too big for the buffers of the socket
// and a client that takes 12 seconds to read it, gives it whole. With the
// 10 seconds of every other order it would be cut (review of PR 201).
func TestExportaClientLent(t *testing.T) {
	if testing.Short() {
		t.Skip("12 seconds of a slow client")
	}
	t.Parallel()
	data, id := newXen(t)
	j, err := files.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../app/testdata/trajectory-v2/recording-1.json")
	if err != nil {
		t.Fatal(err)
	}
	f, _, err := font.Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	const cicles = 80
	for d := day + 1; d <= day+cicles; d++ {
		if _, err := app.CicleProjectes(context.Background(), j, f, fixed.Clock(d), id, projectes.ModeList); err != nil {
			t.Fatal(err)
		}
	}
	want, err := j.Export(id)
	j.Close()
	if err != nil {
		t.Fatal(err)
	}
	_, path := start(t, &motor{data: data, xenID: id, clock: fixed.Clock(day + cicles)})
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Write([]byte(`{"ordre":"exporta"}`)); err != nil {
		t.Fatal(err)
	}
	c.(*net.UnixConn).CloseWrite()
	// A little at first, like a browser that has started the download, and
	// then nothing until past the 10 seconds.
	cap := make([]byte, 1024)
	if _, err := io.ReadFull(c, cap); err != nil {
		t.Fatal(err)
	}
	time.Sleep(connTimeout + 2*time.Second)
	resta, err := io.ReadAll(c)
	if err != nil {
		t.Fatal(err)
	}
	tot := append(cap, resta...)
	// Big enough that the motor could not have written it all at once: if
	// it fits in the buffers, this test proves nothing.
	if len(tot) < 300<<10 {
		t.Fatalf("the answer is only %d bytes: too small to keep the motor writing", len(tot))
	}
	var r Response
	if err := json.Unmarshal(tot, &r); err != nil {
		t.Fatalf("cut answer (%d bytes): %v", len(tot), err)
	}
	if !r.OK || !reflect.DeepEqual(r.Blocks, want) {
		t.Fatalf("the export differs: ok=%v, %d blocks of %d", r.OK, len(r.Blocks), len(want))
	}
}

// Every other order keeps the 10 seconds: a client that sends nothing is
// dropped then, and not at the 30 of an export.
func TestOrdreSenseExportaTalla(t *testing.T) {
	if testing.Short() {
		t.Skip("10 seconds of a silent client")
	}
	t.Parallel()
	data, id := newXen(t)
	_, path := start(t, &motor{data: data, xenID: id, clock: fixed.Clock(day)})
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	// Half an order and nothing more.
	if _, err := c.Write([]byte(`{"ordre":"expo`)); err != nil {
		t.Fatal(err)
	}
	t0 := time.Now()
	c.SetReadDeadline(t0.Add(connTimeout + 5*time.Second))
	b, err := io.ReadAll(c)
	if d := time.Since(t0); err != nil || d < connTimeout-time.Second || d > connTimeout+3*time.Second {
		t.Fatalf("a silent client was dropped after %v: %v", d, err)
	}
	var r Response
	if json.Unmarshal(b, &r); r.OK || r.Blocks != nil {
		t.Fatalf("answer to half an order: %s", b)
	}
}
