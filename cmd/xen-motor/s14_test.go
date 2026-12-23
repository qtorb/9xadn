//go:build linux

package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/system"
)

// S14 and S16 of the independent review (issue 167). SYNTHETIC organisms.

// The check at start asks the organism of the place, by its name.
func TestArrenca(t *testing.T) {
	data, id := newXen(t)
	if err := (&motor{data: data, clock: system.Clock{}}).arrenca(); err != nil {
		t.Fatalf("a place that has an organism: %v", err)
	}
	if err := (&motor{data: data, xenID: id, clock: system.Clock{}}).arrenca(); err != nil {
		t.Fatalf("with --xen: %v", err)
	}
	if err := (&motor{data: t.TempDir(), clock: system.Clock{}}).arrenca(); err != nil {
		t.Fatalf("an empty place: %v", err)
	}
	// A register that cannot be shown: the motor does not start over it.
	if err := os.WriteFile(filepath.Join(data, id, "trajectory.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := (&motor{data: data, clock: system.Clock{}}).arrenca(); err == nil {
		t.Fatal("a broken register passed the check at start")
	}
	// Two organisms: no order may choose between them.
	two := t.TempDir()
	for range 2 {
		d, x := newXen(t)
		if err := os.Rename(filepath.Join(d, x), filepath.Join(two, x)); err != nil {
			t.Fatal(err)
		}
	}
	if err := (&motor{data: two, clock: system.Clock{}}).arrenca(); err == nil {
		t.Fatal("two organisms passed the check at start")
	}
}

// arrencaMotor runs the real start of the motor of a place and waits for
// its socket.
func arrencaMotor(t *testing.T, data string, client int) (sock string, atura func() int) {
	t.Helper()
	dir, err := os.MkdirTemp("", "xm")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock = filepath.Join(dir, "motor.sock")
	done := make(chan int, 1)
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)
	var e bytes.Buffer
	go func() {
		done <- runCtx(ctx, []string{"serveix", "--data", data, "--socket", sock, "--client", strconv.Itoa(client)}, &e)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if c, err := net.Dial("unix", sock); err == nil {
			c.Close()
			break
		}
		select {
		case c := <-done:
			t.Fatalf("the motor did not start: exit %d: %s", c, e.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("no socket")
		}
		time.Sleep(10 * time.Millisecond)
	}
	return sock, func() int { stop(); return <-done }
}

// The motor of a place that already has an organism starts, answers the
// view, and starts again after it is stopped: a restart of the server must
// not leave every place down (S14).
func TestRunPlaceAmbOrganisme(t *testing.T) {
	data, _ := newXen(t)
	// As root (never a client) the client is another user: the start is
	// the same, and the answer to this one is forbidden.
	client, root := os.Getuid(), os.Getuid() == 0
	if root {
		client = 60001
	}
	for i := range 2 {
		sock, atura := arrencaMotor(t, data, client)
		got := dial(t, sock, `{"ordre":"vista"}`)
		if root && got != `{"ok":false,"error":"forbidden"}` || !root && (!strings.HasPrefix(got, `{"ok":true,"vista":{`) || strings.Contains(got, "sense_organisme")) {
			t.Fatalf("start %d: %s", i+1, got)
		}
		if c := atura(); c != 0 {
			t.Fatalf("start %d: exit %d", i+1, c)
		}
	}
}

// Who is not the client never takes one of the connections of the client:
// with twenty strangers holding their connections open, the client is
// answered at once (S16).
func TestRefusatsNoOcupen(t *testing.T) {
	data, id := newXen(t)
	dir, err := os.MkdirTemp("", "xm")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock := filepath.Join(dir, "motor.sock")
	l, err := listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	// The first twenty connections are of another user; the ones after, of
	// the client.
	const estranys = 20
	var n atomic.Int32
	peer := func(net.Conn) (int, error) {
		if n.Add(1) <= estranys {
			return 4242, nil
		}
		return 1000, nil
	}
	var lg bytes.Buffer
	go serveAmb(l, &motor{data: data, xenID: id, clock: system.Clock{}}, 1000, &lg, peer)
	var cs []net.Conn
	for range estranys {
		c, err := net.Dial("unix", sock)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		cs = append(cs, c) // held open, nothing sent
	}
	// The client, with all of them still open.
	res := make(chan string, 1)
	go func() { res <- dial(t, sock, `{"ordre":"vista"}`) }()
	select {
	case got := <-res:
		if !strings.HasPrefix(got, `{"ok":true,"vista":{`) {
			t.Fatalf("the client: %s", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the client waited behind the refused connections")
	}
	// The first eight strangers are told «forbidden» when they finish; the
	// others were closed at once, with nothing parsed.
	forbidden, closed := 0, 0
	for _, c := range cs {
		c.Write([]byte(`{"ordre":"vista"}`))
		c.(*net.UnixConn).CloseWrite()
		c.SetReadDeadline(time.Now().Add(3 * time.Second))
		b, err := io.ReadAll(c)
		if err != nil {
			t.Fatalf("a refused connection was left open: %v", err)
		}
		switch strings.TrimSpace(string(b)) {
		case `{"ok":false,"error":"forbidden"}`:
			forbidden++
		case "":
			closed++
		default:
			t.Fatalf("a stranger was answered: %s", b)
		}
	}
	if forbidden != maxConns || closed != estranys-maxConns {
		t.Fatalf("%d told forbidden and %d closed, want %d and %d", forbidden, closed, maxConns, estranys-maxConns)
	}
	if got := strings.Count(lg.String(), "client refusat: uid 4242"); got != estranys {
		t.Fatalf("%d lines in the log for %d refused", got, estranys)
	}
}
