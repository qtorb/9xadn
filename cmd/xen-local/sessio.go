//go:build !js

package main

// One SSH connection for the whole life of the app (CTO review of PR 125):
// the server limits new connections (ufw limit, 6 in 30 s), and one per
// order would reach that by answering three findings.
//
// The other end is xen-ordres, the forced command of the key of the app
// (CTO71): it greets with one line, and then answers one line per order.
// If the connection is cut, a read (vista) is asked again on a new one; an
// answer is never sent twice, because nobody knows whether the first one
// arrived.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	hello     = `{"xen-ordres":1}` // the first line of xen-ordres
	helloTime = 20 * time.Second
	maxReply  = 2 << 20
	// At most dialMax new connections in dialWindow: half of what the
	// server allows, so the daily copy and the administration keep theirs.
	dialMax    = 3
	dialWindow = 30 * time.Second
)

// order and reply are the lines of xen-ordres (cmd/xen-ordres/main.go).
type order struct {
	Name     string `json:"ordre"`
	Proposal int    `json:"proposta,omitempty"`
	Answer   string `json:"resposta,omitempty"`
	Kind     string `json:"tipus,omitempty"`
	Goal     string `json:"objectiu,omitempty"`
	Door     string `json:"porta,omitempty"`
}

type reply struct {
	OK    bool            `json:"ok,omitempty"`
	View  json.RawMessage `json:"vista,omitempty"`
	Error string          `json:"error,omitempty"`
}

var (
	errSoon  = errors.New("massa connexions noves: espera uns segons")
	errCut   = errors.New("la connexió s'ha tallat")
	errOther = errors.New("a l'altra banda no hi ha xen-ordres")
)

// link is one open connection.
type link struct {
	w     io.Writer
	lines <-chan []byte   // one per line of the other side
	done  <-chan struct{} // closed when the other side has ended
	close func()
	why   func() string // what went wrong, once done
}

type dialer func() (*link, error)

type session struct {
	mu    sync.Mutex
	dial  dialer
	now   func() time.Time
	cur   *link
	dials []time.Time
	log   io.Writer
}

func (s *session) drop() {
	if s.cur != nil {
		s.cur.close()
		s.cur = nil
	}
}

func (s *session) connect(ctx context.Context) error {
	now := s.now()
	if n := len(s.dials); n >= dialMax && now.Sub(s.dials[n-dialMax]) < dialWindow {
		return errSoon
	}
	s.dials = append(s.dials, now)
	if len(s.dials) > dialMax {
		s.dials = s.dials[len(s.dials)-dialMax:]
	}
	l, err := s.dial()
	if err != nil {
		return err
	}
	// Nothing is sent before the greeting: if the key opened anything else
	// than xen-ordres, it gets no line from here.
	t := time.NewTimer(helloTime)
	defer t.Stop()
	select {
	case line := <-l.lines:
		if string(bytes.TrimSpace(line)) == hello {
			s.cur = l
			return nil
		}
		l.close()
		return errOther
	case <-l.done:
		l.close()
		return errors.New(l.why())
	case <-t.C:
		l.close()
		return errors.New("el servidor no respon")
	case <-ctx.Done():
		l.close()
		return ctx.Err()
	}
}

// ask sends one order on the open connection and waits for its line.
func (l *link) ask(ctx context.Context, o order) (reply, error) {
	raw, _ := json.Marshal(o)
	if _, err := l.w.Write(append(raw, '\n')); err != nil {
		return reply{}, errCut
	}
	select {
	case line := <-l.lines:
		var r reply
		d := json.NewDecoder(bytes.NewReader(line))
		d.DisallowUnknownFields()
		if d.Decode(&r) != nil || d.More() || r.OK == (r.Error != "") {
			return reply{}, errOther
		}
		return r, nil
	case <-l.done:
		return reply{}, errCut
	case <-ctx.Done():
		return reply{}, ctx.Err()
	}
}

// do sends one order, opening the connection if there is none.
func (s *session) do(ctx context.Context, o order) (reply, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for attempt := 0; ; attempt++ {
		if s.cur != nil {
			select {
			case <-s.cur.done: // it ended while idle: nothing of this order was sent
				s.drop()
			default:
			}
		}
		if s.cur == nil {
			if err := s.connect(ctx); err != nil {
				return reply{}, err
			}
		}
		r, err := s.cur.ask(ctx, o)
		if err == nil {
			return r, nil
		}
		// After a failure the connection is not trusted: a late line would
		// be taken for the answer to the next order.
		s.drop()
		if (o.Name != "vista" && o.Name != "colonia") || attempt > 0 || ctx.Err() != nil {
			return reply{}, err // an answer is never sent twice
		}
	}
}

// sshDial opens ssh to host with no command: the key decides what runs.
func sshDial(host string) dialer {
	return func() (*link, error) {
		cmd := exec.Command("ssh", sshArgs(host)...)
		in, err := cmd.StdinPipe()
		if err != nil {
			return nil, errors.New("ssh no s'ha pogut executar")
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			return nil, errors.New("ssh no s'ha pogut executar")
		}
		errs := &limited{max: 4 << 10}
		cmd.Stderr = errs
		if err := cmd.Start(); err != nil {
			return nil, errors.New("ssh no s'ha pogut executar: és instal·lat?")
		}
		lines, done := make(chan []byte), make(chan struct{})
		stop := make(chan struct{})
		var once sync.Once
		var waitErr error
		go func() {
			defer close(done)
			r := bufio.NewReaderSize(out, 64<<10)
			for {
				line, err := readLine(r, maxReply)
				if err != nil {
					break
				}
				select {
				case lines <- line:
				case <-stop:
				}
			}
			waitErr = cmd.Wait()
		}()
		return &link{
			w: in, lines: lines, done: done,
			close: func() {
				once.Do(func() {
					close(stop)
					_ = in.Close()
					_ = cmd.Process.Kill()
				})
			},
			why: func() string { return diagnose(errs.String(), waitErr) },
		}, nil
	}
}

func readLine(r *bufio.Reader, limit int) ([]byte, error) {
	var out []byte
	for {
		part, err := r.ReadSlice('\n')
		out = append(out, part...)
		if err == nil {
			return out, nil
		}
		if !errors.Is(err, bufio.ErrBufferFull) || len(out) > limit {
			return nil, io.ErrUnexpectedEOF
		}
	}
}

// sshArgs: no terminal, no agent forwarding, no X11, no forwardings, never a
// question; and a connection that notices in half a minute that it is dead.
func sshArgs(host string) []string {
	return []string{"-T", "-a", "-x", "-o", "BatchMode=yes", "-o", "ClearAllForwardings=yes", "-o", "ConnectTimeout=10",
		"-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=2", "--", host}
}

// diagnose says, in words for the person, why ssh ended: the key or the
// network. What ssh wrote is not shown: it can carry names of the machine.
func diagnose(errs string, wait error) string {
	low := strings.ToLower(errs)
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(low, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("permission denied", "too many authentication failures", "no such identity", "bad permissions", "unprotected private key"):
		return "la clau de l'app no s'accepta: no hi és, no és la del servidor o s'ha de carregar a l'agent"
	case has("host key verification failed", "remote host identification has changed"):
		return "la identitat del servidor no és la coneguda: no s'hi connecta"
	case has("could not resolve", "timed out", "connection refused", "network is unreachable", "no route to host", "connection reset", "connection closed", "broken pipe"):
		return "no hi ha connexió amb el servidor"
	}
	var ee *exec.ExitError
	if errors.As(wait, &ee) {
		return "ssh ha acabat amb el codi " + itoa(ee.ExitCode())
	}
	return "ssh ha acabat"
}

func itoa(v int) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// limited is a buffer that keeps at most max bytes, for one writer and
// readers of any goroutine.
type limited struct {
	mu  sync.Mutex
	b   bytes.Buffer
	max int
}

func (l *limited) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if room := l.max - l.b.Len(); room > 0 {
		l.b.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func (l *limited) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}
