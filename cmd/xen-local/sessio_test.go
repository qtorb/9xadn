//go:build !js

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// far is a fake server: every dial is one connection to a fake xen-ordres.
type far struct {
	mu     sync.Mutex
	dials  int
	got    []string           // every order line received, in order
	greet  string             // first line; "" is the real greeting
	behave func(n int) string // what to do with the n-th order (from 1): "", "cut", "cut-after" or "silence"
	kill   func()             // ends the current connection, as a dead network would
}

func (f *far) dial() (*link, error) {
	f.mu.Lock()
	f.dials++
	f.mu.Unlock()
	inR, inW := io.Pipe()
	lines, done := make(chan []byte), make(chan struct{})
	stop := make(chan struct{})
	var once sync.Once
	end := func() { once.Do(func() { close(stop); inR.Close(); inW.Close() }) }
	f.mu.Lock()
	f.kill = end
	f.mu.Unlock()
	go func() {
		defer close(done)
		greet := f.greet
		if greet == "" {
			greet = hello
		}
		select {
		case lines <- []byte(greet + "\n"):
		case <-stop:
			return
		}
		buf := make([]byte, 0, 4096)
		one := make([]byte, 1)
		for {
			if _, err := inR.Read(one); err != nil {
				return
			}
			if one[0] != '\n' {
				buf = append(buf, one[0])
				continue
			}
			f.mu.Lock()
			f.got = append(f.got, string(buf))
			n := len(f.got)
			f.mu.Unlock()
			var o order
			_ = json.Unmarshal(buf, &o)
			buf = buf[:0]
			what := ""
			if f.behave != nil {
				what = f.behave(n)
			}
			switch what {
			case "cut": // the order arrived, the answer never will
				return
			case "silence":
				<-stop
				return
			}
			rep := `{"ok":true}`
			if o.Name == "vista" {
				rep = `{"ok":true,"vista":{"estat":"troballes"}}`
			}
			select {
			case lines <- []byte(rep + "\n"):
			case <-stop:
				return
			}
			if what == "cut-after" {
				return
			}
		}
	}()
	return &link{w: inW, lines: lines, done: done, close: end, why: func() string { return "no hi ha connexió amb el servidor" }}, nil
}

func (f *far) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.dials
}

func (f *far) orders() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.got...)
}

func newSession(f *far) (*session, *time.Time) {
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	return &session{dial: f.dial, now: func() time.Time { return now }, log: io.Discard}, &now
}

// Opening the app and answering three findings is one connection (it was
// seven: CTO review of PR 125, point 2).
func TestUnaConnexio(t *testing.T) {
	f := &far{}
	s, _ := newSession(f)
	h := (&app{host: "127.0.0.1:8129", send: s.do, log: io.Discard}).Handler()
	steps := [][3]string{{"GET", "/api/xen/avui", ""}}
	for _, p := range []string{"3", "4", "5"} {
		steps = append(steps, [3]string{"POST", "/api/xen/resposta", `{"proposta":` + p + `,"resposta":"si"}`}, [3]string{"GET", "/api/xen/avui", ""})
	}
	for _, st := range steps {
		if w := do(h, st[0], st[1], st[2], nil); w.Code != http.StatusOK {
			t.Fatalf("%s %s: %d %s", st[0], st[1], w.Code, w.Body.String())
		}
	}
	if f.count() != 1 || len(f.orders()) != 7 {
		t.Fatalf("%d connections for %d orders", f.count(), len(f.orders()))
	}
}

// If the connection is cut, a read is asked again; an answer never is.
func TestTall(t *testing.T) {
	ctx := context.Background()
	// A read: the first connection dies with the order inside; a new one answers.
	f := &far{behave: func(n int) string {
		if n == 1 {
			return "cut"
		}
		return ""
	}}
	s, _ := newSession(f)
	if r, err := s.do(ctx, order{Name: "vista"}); err != nil || !r.OK || f.count() != 2 || len(f.orders()) != 2 {
		t.Fatalf("read: %+v %v, %d dials, %q", r, err, f.count(), f.orders())
	}
	// An answer: it is sent once, and the person is told.
	f = &far{behave: func(n int) string {
		if n == 1 {
			return "cut"
		}
		return ""
	}}
	s, _ = newSession(f)
	if _, err := s.do(ctx, order{Name: "resposta", Proposal: 3, Answer: "si"}); !errors.Is(err, errCut) || f.count() != 1 || len(f.orders()) != 1 {
		t.Fatalf("answer: %v, %d dials, %q", err, f.count(), f.orders())
	}
	// The next read opens a new connection and says where things are.
	if r, err := s.do(ctx, order{Name: "vista"}); err != nil || !r.OK || f.count() != 2 {
		t.Fatalf("read after a cut answer: %+v %v, %d dials", r, err, f.count())
	}
	// A connection that ended while nobody used it: the order was never
	// sent, so sending it on a new one is not a repetition.
	f = &far{behave: func(n int) string {
		if n == 1 {
			return "cut-after"
		}
		return ""
	}}
	s, _ = newSession(f)
	if _, err := s.do(ctx, order{Name: "vista"}); err != nil {
		t.Fatal(err)
	}
	<-s.cur.done
	if r, err := s.do(ctx, order{Name: "fet", Proposal: 3}); err != nil || !r.OK || f.count() != 2 || len(f.orders()) != 2 || f.orders()[1] != `{"ordre":"fet","proposta":3}` {
		t.Fatalf("after an idle end: %+v %v, %d dials, %q", r, err, f.count(), f.orders())
	}
	// Silence: the order of the request ends it, and an answer is not sent again.
	f = &far{behave: func(int) string { return "silence" }}
	s, _ = newSession(f)
	short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if _, err := s.do(short, order{Name: "fet", Proposal: 3}); err == nil || f.count() != 1 || len(f.orders()) != 1 {
		t.Fatalf("silence: %v, %d dials, %q", err, f.count(), f.orders())
	}
}

// New connections are few: three in thirty seconds, half of what the server
// allows (ufw limit).
func TestPoquesConnexions(t *testing.T) {
	f := &far{behave: func(int) string { return "cut" }}
	s, now := newSession(f)
	ctx := context.Background()
	for i := 0; i < 4; i++ {
		_, _ = s.do(ctx, order{Name: "fet", Proposal: 1})
	}
	if _, err := s.do(ctx, order{Name: "fet", Proposal: 1}); !errors.Is(err, errSoon) || f.count() != dialMax {
		t.Fatalf("%v after %d dials", err, f.count())
	}
	*now = now.Add(dialWindow + time.Second)
	if _, err := s.do(ctx, order{Name: "fet", Proposal: 1}); errors.Is(err, errSoon) || f.count() != dialMax+1 {
		t.Fatalf("after the window: %v, %d dials", err, f.count())
	}
}

// If the key opens anything but xen-ordres (a shell, a banner), nothing is
// sent to it.
func TestNoEsXenOrdres(t *testing.T) {
	for _, greet := range []string{"Welcome to Ubuntu 24.04", "$ ", `{"xen-ordres":2}`, `{"ok":true}`} {
		f := &far{greet: greet}
		s, _ := newSession(f)
		if _, err := s.do(context.Background(), order{Name: "vista"}); !errors.Is(err, errOther) || len(f.orders()) != 0 || s.cur != nil {
			t.Errorf("%q: %v, sent %q", greet, err, f.orders())
		}
	}
}

// The two reasons ssh ends with 255 are told apart (point 4), and nothing
// ssh wrote is repeated.
func TestDiagnosi(t *testing.T) {
	ee := &exec.ExitError{}
	for errs, want := range map[string]string{
		"albert@203.0.113.7: Permission denied (publickey).":              "clau",
		"Load key \"C:\\\\Users\\\\x/.ssh/xen_app\": bad permissions":     "clau",
		"ssh: Could not resolve hostname xen-app: No such host is known.": "connexió",
		"ssh: connect to host 203.0.113.7 port 22: Connection timed out":  "connexió",
		"ssh: connect to host 203.0.113.7 port 22: Connection refused":    "connexió",
		"@@@ WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED! @@@":        "identitat",
		"something new": "codi",
	} {
		got := diagnose(errs, ee)
		if !strings.Contains(got, want) || strings.Contains(got, "203.0.113.7") || strings.Contains(got, "Users") {
			t.Errorf("%q → %q", errs, got)
		}
	}
}
