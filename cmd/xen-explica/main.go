//go:build unix

// Command xen-explica is the explainer of a Xen (E16, doc 25 §2, doc 28 §2.2;
// CTO52): a separate process that listens on a local Unix socket, receives
// the evidence of one finding and answers a short plain text made by an AI
// model, or a code when it has none.
//
//	xen-explica serveix --socket PATH --proveidor cap|anthropic|mistral [--model NOM] [--crides N] [--espera D] [--fals 127.0.0.1:PORT]
//
// It has no data folder and no option to get one: it cannot read or write
// a register, a source or an account. It imports only the port (model) and
// its adapters, never adapter/journal, adapter/github or app (arch_test,
// P8). Its only way out is the provider chosen, through adapter/model/porta:
// POST to one host and one path.
//
//   - The evidence is trimmed again here and goes to the model marked as
//     untrusted data. The answer is validated (model.Valida) before it leaves.
//   - One explanation takes at most --espera (default and ceiling: 20 s).
//   - A run asks its provider at most --crides times (default 60): the
//     spending ceiling. After that it answers "sostre" until it is restarted.
//   - The key is read once from the systemd credential anthropic-key or
//     mistral-key. With --fals (a fake provider on loopback, for the tests of
//     the port) no credential is read and the key sent is a fixed fake one.
//   - It logs one line per call to stderr: the code or the model and the
//     milliseconds. Never the evidence, the text or the key.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/qtorb/9xadn/adapter/model/anthropic"
	"github.com/qtorb/9xadn/adapter/model/cap"
	"github.com/qtorb/9xadn/adapter/model/mistral"
	"github.com/qtorb/9xadn/adapter/model/porta"
	"github.com/qtorb/9xadn/model"
)

const (
	maxRequest   = 16 << 10 // bytes of one request
	maxConns     = 2        // explanations at once
	defaultCalls = 60
	maxCalls     = 10000
)

const usage = "xen-explica: usage: serveix --socket PATH --proveidor cap|anthropic|mistral [--model NOM] [--crides N] [--espera D] [--fals 127.0.0.1:PORT]"

func main() { os.Exit(run(os.Args[1:], os.Stderr)) }

func run(args []string, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "serveix" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	fl := flag.NewFlagSet("serveix", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	sock := fl.String("socket", "", "path of the Unix socket")
	prov := fl.String("proveidor", "", "cap, anthropic or mistral")
	name := fl.String("model", "", "name of the model at the provider")
	calls := fl.Int("crides", defaultCalls, "ceiling of calls to the provider in this run")
	wait := fl.Duration("espera", porta.MaxWait, "the most one explanation may take")
	fake := fl.String("fals", "", "fake provider on loopback (tests of the port only)")
	if fl.Parse(args[1:]) != nil || fl.NArg() != 0 || *sock == "" || *calls < 1 || *calls > maxCalls || *wait <= 0 || *wait > porta.MaxWait {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	m, err := provider(*prov, *name, *fake, *wait)
	if err != nil {
		if errors.Is(err, errUsage) {
			fmt.Fprintln(stderr, usage)
			return 2
		}
		fmt.Fprintf(stderr, "xen-explica: %s\n", model.Code(err))
		return 1
	}
	l, err := listen(*sock)
	if err != nil {
		fmt.Fprintln(stderr, "xen-explica: socket")
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); l.Close() }()
	// cap asks nobody: it has nothing to spend.
	s := &server{m: m, wait: *wait, left: int64(*calls), ceiling: *prov != "cap", log: stderr}
	fmt.Fprintf(stderr, "xen-explica: escolta · proveïdor %s\n", *prov)
	s.serve(ctx, l)
	os.Remove(*sock)
	return 0
}

var errUsage = errors.New("usage")

// provider builds the one Model of this run.
func provider(prov, name, fake string, wait time.Duration) (model.Model, error) {
	if prov == "cap" {
		if name != "" || fake != "" {
			return nil, errUsage
		}
		return cap.Model{}, nil
	}
	if (prov != "anthropic" && prov != "mistral") || model.Name(name) == "" {
		return nil, errUsage
	}
	cred := map[string]string{"anthropic": anthropic.Credential, "mistral": mistral.Credential}[prov]
	key := porta.FakeKey
	if fake == "" {
		var err error
		if key, err = porta.Key(cred); err != nil {
			return nil, err
		}
	}
	var m model.Model
	var err error
	if prov == "anthropic" {
		m, err = anthropic.New(anthropic.Options{Key: key, Model: name, Fake: fake, Wait: wait})
	} else {
		m, err = mistral.New(mistral.Options{Key: key, Model: name, Fake: fake, Wait: wait})
	}
	if err != nil {
		return nil, errUsage
	}
	return m, nil
}

// listen opens the socket 0660. A socket left by a dead xen-explica is
// removed; one that somebody still answers on, and any other file at the
// path, is not touched.
func listen(path string) (net.Listener, error) {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode().Type() != fs.ModeSocket {
			return nil, errors.New("the path exists and is not a socket")
		}
		if c, err := net.DialTimeout("unix", path, time.Second); err == nil {
			c.Close()
			return nil, errors.New("another xen-explica listens there")
		}
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	}
	old := syscall.Umask(0o117)
	l, err := net.Listen("unix", path)
	syscall.Umask(old)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o660); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

type server struct {
	m       model.Model
	wait    time.Duration
	left    int64 // calls the provider may still get
	ceiling bool
	mu      sync.Mutex // one line of the log at a time
	log     io.Writer
}

func (s *server) logf(format string, a ...any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(s.log, format, a...)
}

func (s *server) serve(ctx context.Context, l net.Listener) {
	slots := make(chan struct{}, maxConns)
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		slots <- struct{}{}
		go func() {
			defer func() { <-slots }()
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(s.wait + 2*time.Second))
			_ = json.NewEncoder(c).Encode(s.handle(ctx, c))
		}()
	}
}

// handle answers one request. It reads one line: the client keeps its side
// open to wait for the answer.
func (s *server) handle(ctx context.Context, r io.Reader) model.Response {
	raw, err := readLine(r)
	if err != nil {
		return s.fail(model.ErrEvidence, 0)
	}
	var q model.Request
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil || d.More() {
		return s.fail(model.ErrEvidence, 0)
	}
	e, err := model.Trim(q.Evidence)
	if err != nil {
		return s.fail(err, 0)
	}
	if s.ceiling && atomic.AddInt64(&s.left, -1) < 0 {
		return s.fail(model.ErrCeiling, 0)
	}
	ctx, cancel := context.WithTimeout(ctx, s.wait)
	defer cancel()
	start := time.Now()
	a, err := s.m.Explica(ctx, e)
	ms := time.Since(start).Milliseconds()
	if err != nil {
		if ctx.Err() != nil {
			err = model.ErrTime
		}
		return s.fail(err, ms)
	}
	// The adapter validated the text; it is checked once more at the door.
	text, err := model.Valida(a.Text)
	if err != nil {
		return s.fail(err, ms)
	}
	s.logf("xen-explica: ok · model %s · %d ms\n", model.Name(a.Model), ms)
	return model.Response{Text: text, Model: model.Name(a.Model)}
}

func (s *server) fail(err error, ms int64) model.Response {
	code := model.Code(err)
	s.logf("xen-explica: %s · %d ms\n", code, ms)
	return model.Response{Error: code}
}

// readLine reads up to the first line break, at most maxRequest bytes.
func readLine(r io.Reader) ([]byte, error) {
	var out []byte
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)
		if i := bytes.IndexByte(out, '\n'); i >= 0 {
			return out[:i], nil
		}
		if len(out) > maxRequest {
			return nil, errors.New("too long")
		}
		if err != nil {
			return nil, err
		}
	}
}
