//go:build linux

package main

// P1 (doc 31 §2, point 5): with --client the motor answers only the user of
// xen-api, as the kernel names it (SO_PEERCRED). SYNTHETIC Xen.

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/journal/files"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// startFor serves m on a new socket that answers only the user client.
func startFor(t *testing.T, m *motor, client int) (path string, log *syncBuf) {
	t.Helper()
	dir, err := os.MkdirTemp("", "xm")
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
	log = &syncBuf{}
	go serve(l, m, client, log)
	return path, log
}

func order(t *testing.T, path, raw string) Response {
	t.Helper()
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = c.Write([]byte(raw))
	c.(*net.UnixConn).CloseWrite()
	var r Response
	if err := json.NewDecoder(c).Decode(&r); err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	return r
}

func events(t *testing.T, data, id string) int {
	t.Helper()
	j, err := files.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	tr, _, _, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	return len(tr.Events)
}

func TestClientOnly(t *testing.T) {
	data, id := newXen(t)
	m := &motor{data: data, xenID: id, clock: fixed.Clock(day)}
	me := os.Getuid()

	// The user of the test is the client: orders are served.
	path, log := startFor(t, m, me)
	if r := order(t, path, `{"ordre":"vista","dia":20808}`); !r.OK || r.View == nil {
		t.Fatalf("own user: %+v", r)
	}
	if log.String() != "" {
		t.Fatalf("log of a served order: %q", log.String())
	}

	// Another user is the client: this one gets forbidden for every order,
	// nothing is read of it and nothing is written.
	path, log = startFor(t, m, me+1)
	before := events(t, data, id)
	for _, raw := range []string{`{"ordre":"vista"}`, `{"ordre":"resposta","proposta":2,"resposta":"si"}`, `{"ordre":"represa"}`, ``, `no és cap ordre`} {
		if r := order(t, path, raw); r.OK || r.Error != "forbidden" || r.View != nil {
			t.Fatalf("%q from another user: %+v", raw, r)
		}
	}
	if events(t, data, id) != before {
		t.Fatal("a refused client wrote")
	}
	want := "xen-motor: client refusat: uid " + strconv.Itoa(me) + "\n"
	if got := log.String(); got != strings.Repeat(want, 5) {
		t.Fatalf("log: %q", got)
	}
}

// A process of another user of the system that reaches the socket (as the
// motor of another Xen in the same group would) is refused by the kernel's
// word, not by what it says. Needs root, setpriv and python3 to become
// another user; skipped otherwise.
func TestClientOfAnotherUser(t *testing.T) {
	setpriv, err1 := exec.LookPath("setpriv")
	python, err2 := exec.LookPath("python3")
	if os.Getuid() != 0 || err1 != nil || err2 != nil {
		t.Skip("needs root, setpriv and python3")
	}
	data, id := newXen(t)
	m := &motor{data: data, xenID: id, clock: fixed.Clock(day)}
	const client = `import socket,sys
s=socket.socket(socket.AF_UNIX); s.connect(sys.argv[1])
s.sendall(b'{"ordre":"vista"}'); s.shutdown(socket.SHUT_WR)
sys.stdout.write(s.makefile().read())`
	askAs := func(uid, path string) string {
		t.Helper()
		// The socket is opened to everyone here, as if the other user were in
		// its group: only the peer check is left.
		if err := os.Chmod(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0o666); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(setpriv, "--reuid="+uid, "--regid="+uid, "--clear-groups", python, "-I", "-c", client, path).CombinedOutput()
		if err != nil {
			t.Fatalf("client as %s: %v: %s", uid, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	ask := func(path string) string { return askAs("65534", path) }
	// The client is root (this test): nobody is refused.
	path, log := startFor(t, m, 0)
	if got := ask(path); got != `{"ok":false,"error":"forbidden"}` {
		t.Fatalf("nobody, with root as the client: %s", got)
	}
	if got := log.String(); got != "xen-motor: client refusat: uid 65534\n" {
		t.Fatalf("log: %q", got)
	}
	// Another client that is not nobody either: nobody is still refused.
	path, _ = startFor(t, m, 60001)
	if got := ask(path); got != `{"ok":false,"error":"forbidden"}` {
		t.Fatalf("nobody, with another user as the client: %s", got)
	}
	// That other user is served by the same motor.
	if got := askAs("60001", path); !strings.HasPrefix(got, `{"ok":true,"vista":{`) {
		t.Fatalf("the client itself: %.80s", got)
	}
	// Without --client, as before P1, anyone that reaches the socket is served.
	path, _ = startFor(t, m, noClient)
	if got := ask(path); !strings.HasPrefix(got, `{"ok":true,"vista":{`) {
		t.Fatalf("no client check: %.80s", got)
	}
}

func TestClientFlag(t *testing.T) {
	data, id := newXen(t)
	base := []string{"serveix", "--data", data, "--xen", id, "--socket", filepath.Join(t.TempDir(), "m.sock")}
	for _, bad := range []string{"0", "-1", "-7", "xenapi", "1.5", "", "65534"} {
		var e bytes.Buffer
		if c := run(append(append([]string{}, base...), "--client", bad), &e); c != 2 {
			t.Errorf("--client %q: exit %d %s", bad, c, e.String())
		}
	}
}
