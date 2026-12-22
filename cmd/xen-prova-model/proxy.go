//go:build unix

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/qtorb/9xadn/model"
)

// backend is one xen-explica started by the test.
type backend struct {
	cmd      *exec.Cmd
	provider string // cap, anthropic, mistral or hostil
	sock     string
	done     chan struct{}
}

// stop ends it in order (SIGTERM), as a restart of the service would.
func (b *backend) stop() {
	if b == nil || b.cmd.Process == nil {
		return
	}
	_ = b.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-b.done:
	case <-time.After(5 * time.Second):
		_ = b.cmd.Process.Kill()
		<-b.done
	}
}

// kill switches it off at once (SIGKILL): nothing is closed in order.
func (b *backend) kill() {
	if b == nil || b.cmd.Process == nil {
		return
	}
	_ = b.cmd.Process.Kill()
	<-b.done
}

// call is one explanation seen by the proxy.
type call struct {
	provider string
	ok       bool
	model    string
	ms       int64
}

// proxy stands between xen-run explica and xen-explica: xen-run dials the
// socket of the proxy, and each connection is passed on to the backend of
// the moment. It lets the test act at an exact point, with no hook in the
// programs under test: after the first explanation of a run and before the
// second (point b of doc 28 §1), and it counts what each provider answered.
type proxy struct {
	path string
	l    *net.UnixListener

	run     sync.Mutex // held while a connection is served and its hook runs
	mu      sync.Mutex
	backend *backend
	after   func() // runs once, after the first connection served
	calls   []call
	done    chan struct{}
}

func newProxy(path string) (*proxy, error) {
	_ = os.Remove(path)
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	p := &proxy{path: path, l: l, done: make(chan struct{})}
	go p.loop()
	return p, nil
}

func (p *proxy) set(b *backend) {
	p.mu.Lock()
	p.backend = b
	p.mu.Unlock()
}

func (p *proxy) afterFirst(f func()) {
	p.mu.Lock()
	p.after = f
	p.mu.Unlock()
}

// loop serves one connection at a time, as xen-run explica makes them.
func (p *proxy) loop() {
	defer close(p.done)
	for {
		c, err := p.l.Accept()
		if err != nil {
			return
		}
		p.run.Lock()
		p.serve(c)
		c.Close()
		p.mu.Lock()
		f := p.after
		p.after = nil
		p.mu.Unlock()
		if f != nil {
			f()
		}
		p.run.Unlock()
	}
}

func (p *proxy) serve(c net.Conn) {
	p.mu.Lock()
	b := p.backend
	p.mu.Unlock()
	if b == nil {
		return
	}
	_ = c.SetDeadline(time.Now().Add(40 * time.Second))
	req, err := readLine(c)
	if err != nil {
		return
	}
	start := time.Now()
	out := call{provider: b.provider}
	defer func() {
		out.ms = time.Since(start).Milliseconds()
		p.mu.Lock()
		p.calls = append(p.calls, out)
		p.mu.Unlock()
	}()
	up, err := net.DialTimeout("unix", b.sock, 2*time.Second)
	if err != nil {
		return
	}
	defer up.Close()
	_ = up.SetDeadline(time.Now().Add(40 * time.Second))
	if _, err := up.Write(append(req, '\n')); err != nil {
		return
	}
	raw, _ := io.ReadAll(io.LimitReader(up, 64<<10))
	var r model.Response
	if json.Unmarshal(raw, &r) == nil && r.Error == "" && r.Text != "" {
		out.ok, out.model = true, r.Model
	}
	_, _ = c.Write(raw)
}

// off closes the proxy as a killed xen-explica leaves its socket: the file
// stays and nobody listens (stale true), or the file is gone.
func (p *proxy) off(stale bool) {
	p.l.SetUnlinkOnClose(!stale)
	p.l.Close()
}

func (p *proxy) wait() { <-p.done }

// settle returns when no connection is being served and no hook is running.
func (p *proxy) settle() {
	p.run.Lock()
	p.run.Unlock() //nolint:staticcheck // only the wait matters
}

func (p *proxy) taken() []call {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]call(nil), p.calls...)
}

func readLine(r io.Reader) ([]byte, error) {
	var out []byte
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)
		if i := bytes.IndexByte(out, '\n'); i >= 0 {
			return out[:i], nil
		}
		if len(out) > 32<<10 {
			return nil, errors.New("too long")
		}
		if err != nil {
			return nil, err
		}
	}
}
