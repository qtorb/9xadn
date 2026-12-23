//go:build !js

package main

// Synthetic journals only: the vector v2 (sintetic/alfa, sintetic/beta).

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

const day = 20808

// newXen makes a Xen over the vector and runs one llista cycle on day.
func newXen(t *testing.T) (data, id string) {
	t.Helper()
	data = t.TempDir()
	j, err := files.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	tr, err := app.CrearProjectes(j, rand.Reader, []string{"github:sintetic/alfa", "github:sintetic/beta"})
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
	if _, err := app.CicleProjectes(context.Background(), j, f, fixed.Clock(day), tr.XenID, projectes.ModeList); err != nil {
		t.Fatal(err)
	}
	return data, tr.XenID
}

// start serves m on a new socket and returns a function that sends one raw order.
func start(t *testing.T, m *motor) (send func(string) Response, path string) {
	t.Helper()
	dir, err := os.MkdirTemp("", "xm") // short: a socket path has at most 107 bytes
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path = filepath.Join(dir, "motor.sock")
	l, err := listen(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go serve(l, m, noClient, io.Discard)
	return func(raw string) Response {
		t.Helper()
		c, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if _, err := c.Write([]byte(raw)); err != nil {
			t.Fatal(err)
		}
		c.(*net.UnixConn).CloseWrite()
		var r Response
		dec := json.NewDecoder(c)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		return r
	}, path
}

func TestOrders(t *testing.T) {
	data, id := newXen(t)
	m := &motor{data: data, xenID: id, clock: fixed.Clock(day)}
	send, path := start(t, m)
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o660 || fi.Mode().Type() != fs.ModeSocket {
		t.Fatalf("socket %v %v", fi.Mode(), err)
	}
	r := send(`{"ordre":"vista"}`)
	if !r.OK || r.View == nil || r.View.State != vista.StateFindings || len(r.View.Findings) != 3 || r.View.XenID != id {
		t.Fatalf("vista: %+v", r)
	}
	seq := r.View.Findings[0].Seq
	enc := r.View.Findings[1]
	if r := send(`{"ordre":"resposta","proposta":` + itoa(seq) + `,"resposta":"si"}`); !r.OK {
		t.Fatalf("resposta: %+v", r)
	}
	if r := send(`{"ordre":"resposta","proposta":` + itoa(seq) + `,"resposta":"no_ara"}`); r.Error != "no_proposal" {
		t.Fatalf("second resposta: %+v", r)
	}
	if r := send(`{"ordre":"resposta","proposta":` + itoa(enc.Seq) + `,"resposta":"potser"}`); r.Error != "bad_answer" {
		t.Fatalf("bad answer: %+v", r)
	}
	if r := send(`{"ordre":"resposta","proposta":` + itoa(enc.Seq) + `,"resposta":"si"}`); !r.OK {
		t.Fatalf("resposta to the encàrrec: %+v", r)
	}
	if r := send(`{"ordre":"fet","proposta":` + itoa(enc.Seq) + `}`); !r.OK {
		t.Fatalf("fet: %+v", r)
	}
	r = send(`{"ordre":"vista","dia":20808}`)
	if !r.OK || r.View.Findings[0].Answer != "si" || !r.View.Findings[1].Done || r.View.ToDo != 1 {
		t.Fatalf("vista after the answers: %+v", r.View)
	}
	if r := send(`{"ordre":"represa"}`); r.Error != "not_paused" {
		t.Fatalf("represa without pausa: %+v", r)
	}
	// Closed orders: anything else is bad_request, and writes nothing.
	j, _ := files.Open(data)
	before, _, _, _ := j.LoadV2(id)
	j.Close()
	for _, raw := range []string{
		``, `{}`, `[]`, `{"ordre":"cicle"}`, `{"ordre":"pausa"}`, `{"ordre":"importa"}`, `{"ordre":"esborra"}`,
		`{"ordre":"vista","xen":"` + id + `"}`, `{"ordre":"vista","dia":-1}`, `{"ordre":"vista","proposta":1}`,
		`{"ordre":"resposta","resposta":"si"}`, `{"ordre":"fet","proposta":1,"resposta":"si"}`,
		`{"ordre":"vista"}{"ordre":"vista"}`, `{"ordre":"vista","dia":1e3}`,
		`{"ordre":"vista","pad":"` + strings.Repeat("x", maxRequest) + `"}`,
		// E25: the sources of the Xen are not changed through the motor.
		`{"ordre":"fonts"}`, `{"ordre":"fonts","fonts":["github:sintetic/gamma"]}`, `{"ordre":"vista","font":"github:sintetic/gamma"}`,
	} {
		if r := send(raw); r.OK || r.Error != "bad_request" {
			t.Errorf("%.60s: %+v", raw, r)
		}
	}
	j, _ = files.Open(data)
	after, _, _, _ := j.LoadV2(id)
	j.Close()
	if len(after.Events) != len(before.Events) {
		t.Fatal("a refused order wrote")
	}
}

// Within the draw, the view is blind; a draw changed after its empremta stops
// the motor before its socket opens.
func TestDraw(t *testing.T) {
	data, id := newXen(t)
	dir := t.TempDir()
	draw := filepath.Join(dir, "sorteig.json")
	raw := projectes.EncodeDraw(projectes.NewDraw(id, day, 7))
	os.WriteFile(draw, raw, 0o600)
	os.WriteFile(draw+".sha256", projectes.EncodeDigest(raw, "sorteig.json"), 0o644)
	send, _ := start(t, &motor{data: data, xenID: id, draw: draw, clock: fixed.Clock(day)})
	r := send(`{"ordre":"vista"}`)
	out, _ := json.Marshal(r)
	if !r.OK || !r.View.Blind || r.View.Agenda != nil || r.View.Mode != "" || bytes.Contains(out, []byte("llista")) || bytes.Contains(out, []byte("peticions")) {
		t.Fatalf("blind view: %s", out)
	}
	send, _ = start(t, &motor{data: data, xenID: id, draw: draw, clock: fixed.Clock(day + projectes.DrawDays)})
	if r := send(`{"ordre":"vista","dia":20808}`); !r.OK || r.View.Blind || r.View.Mode != projectes.ModeList {
		t.Fatalf("after the draw: %+v", r)
	}
	os.WriteFile(draw, projectes.EncodeDraw(projectes.NewDraw(id, day, 8)), 0o600)
	var stderr bytes.Buffer
	sock := filepath.Join(dir, "m.sock")
	if c := run([]string{"serveix", "--data", data, "--xen", id, "--socket", sock, "--sorteig", draw}, &stderr); c != 1 || !strings.Contains(stderr.String(), "sorteig_no_coincideix") {
		t.Fatalf("changed draw: %d %s", c, stderr.String())
	}
	if _, err := os.Lstat(sock); err == nil {
		t.Fatal("the socket opened with a changed draw")
	}
}

func TestUsage(t *testing.T) {
	data, id := newXen(t)
	for _, args := range [][]string{
		nil, {"cicle"}, {"serveix", "--data", data, "--xen", id},
		{"serveix", "--data", data, "--xen", "no", "--socket", "s"},
		{"serveix", "--data", data, "--xen", id, "--socket", "s", "--empremta", "e"},
	} {
		var stderr bytes.Buffer
		if c := run(args, &stderr); c != 2 {
			t.Errorf("%v: %d", args, c)
		}
	}
	var stderr bytes.Buffer
	other := "00000000-0000-4000-8000-000000000001"
	if c := run([]string{"serveix", "--data", data, "--xen", other, "--socket", filepath.Join(t.TempDir(), "s")}, &stderr); c != 1 || !strings.Contains(stderr.String(), "no_xen") {
		t.Fatalf("unknown Xen: %d %s", c, stderr.String())
	}
	// A file that is not a socket is never removed.
	f := filepath.Join(t.TempDir(), "x")
	os.WriteFile(f, []byte("dada"), 0o600)
	if _, err := listen(f); err == nil {
		t.Fatal("listen over a file")
	}
	if b, _ := os.ReadFile(f); string(b) != "dada" {
		t.Fatal("the file changed")
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }
