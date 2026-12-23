//go:build !js

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
)

// B1 (doc 33 §1): the motor of a place starts with the place empty, and
// takes the XenID from its folder, not from an option. All SYNTHETIC.

func TestEmptyPlace(t *testing.T) {
	data := t.TempDir()
	m := &motor{data: data, clock: fixed.Clock(day)}
	send, _ := start(t, m)
	for _, o := range []string{`{"ordre":"vista"}`, `{"ordre":"resposta","proposta":1,"resposta":"si"}`, `{"ordre":"fet","proposta":1}`, `{"ordre":"represa"}`} {
		if r := send(o); r.OK || r.Error != "sense_organisme" || r.View != nil {
			t.Errorf("%s on an empty place: %+v", o, r)
		}
	}
	// No order leaves anything in the folder of an empty place.
	if es, err := os.ReadDir(data); err != nil || len(es) != 0 {
		t.Fatalf("the empty place has files: %v %v", es, err)
	}
	// A bad order is still a bad order.
	if r := send(`{"ordre":"vista","xen":"un-altre"}`); r.Error != "bad_request" {
		t.Errorf("unknown field: %+v", r)
	}
	// An organism is born in the folder: the same motor, not restarted,
	// serves it at the next order.
	born, id := newXen(t)
	if err := os.Rename(filepath.Join(born, id), filepath.Join(data, id)); err != nil {
		t.Fatal(err)
	}
	r := send(`{"ordre":"vista"}`)
	if !r.OK || r.View == nil {
		t.Fatalf("after the birth: %+v", r)
	}
	want := (&motor{data: data, xenID: id, placa: true, clock: fixed.Clock(day)}).handle(strings.NewReader(`{"ordre":"vista"}`))
	// Only a place has the cards: with --xen the view is the one of always.
	named := (&motor{data: data, xenID: id, clock: fixed.Clock(day)}).handle(strings.NewReader(`{"ordre":"vista"}`))
	if len(r.View.Cards) == 0 || strings.Contains(mustJSON(t, named), "fitxes") {
		t.Fatalf("cards: place %d, named %s", len(r.View.Cards), mustJSON(t, named))
	}
	if a, b := mustJSON(t, r), mustJSON(t, want); a != b {
		t.Fatalf("the view of the place is not the one of its Xen:\n%s\n%s", a, b)
	}
	// Files that are not a XenID are not an organism.
	os.WriteFile(filepath.Join(data, "sollicitud.json"), []byte("{}"), 0o600)
	os.Mkdir(filepath.Join(data, "no-es-un-xen"), 0o700)
	if r := send(`{"ordre":"vista"}`); !r.OK {
		t.Fatalf("with other files in the folder: %+v", r)
	}
	// Two organisms in one place: no order chooses between them.
	other, id2 := newXen(t)
	if err := os.Rename(filepath.Join(other, id2), filepath.Join(data, id2)); err != nil {
		t.Fatal(err)
	}
	if r := send(`{"ordre":"vista"}`); r.OK || r.Error != "refused" {
		t.Fatalf("two organisms: %+v", r)
	}
	// The place is emptied (B6): back to sense_organisme.
	os.RemoveAll(filepath.Join(data, id))
	os.RemoveAll(filepath.Join(data, id2))
	if r := send(`{"ordre":"vista"}`); r.Error != "sense_organisme" {
		t.Fatalf("after emptying: %+v", r)
	}
}

func TestTrobaXen(t *testing.T) {
	if _, err := trobaXen(filepath.Join(t.TempDir(), "no-hi-es")); err != errBuida {
		t.Fatalf("missing folder: %v", err)
	}
	f := filepath.Join(t.TempDir(), "fitxer")
	os.WriteFile(f, nil, 0o600)
	if _, err := trobaXen(f); err == nil || err == errBuida {
		t.Fatalf("a file as the folder: %v", err)
	}
}

// run, without --xen: starts on an empty folder, refuses a draw, and with
// --xen an empty folder is still an error, as before.
func TestRunPlace(t *testing.T) {
	data := t.TempDir()
	var e bytes.Buffer
	if c := run([]string{"serveix", "--data", data, "--socket", "s", "--sorteig", "sorteig.json"}, &e); c != 2 {
		t.Errorf("a draw without --xen: exit %d %s", c, e.String())
	}
	e.Reset()
	if c := run([]string{"serveix", "--data", data, "--xen", "00000000-0000-4000-8000-000000000001", "--socket", filepath.Join(t.TempDir(), "s")}, &e); c != 1 || !strings.Contains(e.String(), "no_xen") {
		t.Errorf("--xen on an empty folder: exit %d %s", c, e.String())
	}
	// Two organisms when the motor starts: it does not start.
	two := t.TempDir()
	for range 2 {
		d, id := newXen(t)
		if err := os.Rename(filepath.Join(d, id), filepath.Join(two, id)); err != nil {
			t.Fatal(err)
		}
	}
	e.Reset()
	if c := run([]string{"serveix", "--data", two, "--socket", filepath.Join(t.TempDir(), "s"), "--client", "60001"}, &e); c != 1 {
		t.Errorf("two organisms at start: exit %d %s", c, e.String())
	}
	// The motor of a place never starts without --client: it would answer
	// to whoever reaches the socket. No socket is opened.
	e.Reset()
	noSock := filepath.Join(t.TempDir(), "s")
	// (With a deadline: if it did start, the test fails and does not hang.)
	curt, para := context.WithTimeout(context.Background(), 2*time.Second)
	defer para()
	if c := runCtx(curt, []string{"serveix", "--data", data, "--socket", noSock}, &e); c != 2 || !strings.Contains(e.String(), "sense --client") {
		t.Errorf("a place without --client: exit %d %s", c, e.String())
	}
	if _, err := os.Stat(noSock); err == nil {
		t.Error("a place without --client opened its socket")
	}
	// The real start on an empty place: the socket opens and answers its
	// client. As root (never a client) the client is another user, and the
	// answer to this one is forbidden.
	client, want := os.Getuid(), `{"ok":false,"error":"sense_organisme"}`
	if client == 0 {
		client, want = 60001, `{"ok":false,"error":"forbidden"}`
	}
	dir, err := os.MkdirTemp("", "xm")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock := filepath.Join(dir, "motor.sock")
	done := make(chan int, 1)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() {
		done <- runCtx(ctx, []string{"serveix", "--data", data, "--socket", sock, "--client", strconv.Itoa(client)}, &bytes.Buffer{})
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(sock); err == nil {
			break
		}
		select {
		case c := <-done:
			t.Fatalf("the motor of an empty place did not start: exit %d", c)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("no socket")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := dial(t, sock, `{"ordre":"vista"}`); got != want {
		t.Fatalf("empty place: %s", got)
	}
	stop()
	if c := <-done; c != 0 {
		t.Fatalf("exit %d", c)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// dial sends one raw order to the socket at path and returns the raw answer.
func dial(t *testing.T, path, order string) string {
	t.Helper()
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Write([]byte(order)); err != nil {
		t.Fatal(err)
	}
	c.(*net.UnixConn).CloseWrite()
	b, err := io.ReadAll(c)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}
