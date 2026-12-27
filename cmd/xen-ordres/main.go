// Command xen-ordres is what the key of the app can do on the server, and
// the only thing (CTO71). It is the forced command of that key:
//
//	restrict,command="/usr/local/bin/xen-ordres --data /var/lib/xen --xen ID" ssh-ed25519 …
//
// One SSH connection is one session. xen-ordres greets with one line, then
// reads one order per line and answers each with one line, until the other
// side closes or half an hour passes with no order. An order is one of four
// (vista, resposta, fet, represa) and each becomes one xen-run, as the user
// xen. The Xen and its data folder are those of the command line above: the
// other side cannot name them. Whatever the client sends as an SSH command
// is ignored.
//
// The view is blind by default (CTO62 bis): from blindSince on, vista always
// goes with the draw, and no option and no order can ask for it without.
// There is no interpreter here and no root: xen-ordres refuses to run as root.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	usage = "xen-ordres: usage: --data DIR --xen ID (the forced command of the key of the app; it takes its orders from stdin)"

	sudo   = "/usr/bin/sudo"
	xenRun = "/usr/local/bin/xen-run"
	// drawFile is the draw of the validation on the server (runbook 01 §12).
	drawFile = "/var/lib/xen-sorteig/sorteig.json"

	placesDir = "/var/lib/xens" // the places of the beta

	maxLine   = 4 << 10
	maxOut    = 1 << 20
	orderTime = 30 * time.Second
	idleTime  = 30 * time.Minute
	// Hello is the first line of a session: the client sends nothing before
	// it has read it, so that orders are never typed into anything else.
	hello = `{"xen-ordres":1}`
)

// blindSince is the first UTC day on which the view goes with the draw: the
// eve of the validation (30/12/2026).
var blindSince = time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)

var (
	reXen  = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	rePath = regexp.MustCompile(`^/[A-Za-z0-9/._-]{1,200}$`)
)

// order is one line from the app. Nothing in it is free text.
type order struct {
	Name     string `json:"ordre"`
	Proposal int    `json:"proposta,omitempty"`
	Answer   string `json:"resposta,omitempty"`
}

// reply is one line back.
type reply struct {
	OK    bool            `json:"ok,omitempty"`
	View  json.RawMessage `json:"vista,omitempty"`
	Error string          `json:"error,omitempty"`
}

// runner runs one xen-run and returns its output, or the short code it gave.
type runner func(ctx context.Context, args []string) (out []byte, code string, err error)

type server struct {
	data, xen string
	now       func() time.Time
	exec      runner
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Geteuid()))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, uid int) int {
	fl := flag.NewFlagSet("xen-ordres", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	data := fl.String("data", "", "data folder of the Xen")
	xen := fl.String("xen", "", "XenID")
	if fl.Parse(args) != nil || fl.NArg() != 0 || !rePath.MatchString(*data) || !reXen.MatchString(*xen) {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	// Only the Xen #1 (doc 31, P4.7): the place of somebody else is opened
	// with xen-obre, which records it and tells its owner.
	if d := path.Clean(*data); d == placesDir || strings.HasPrefix(d, placesDir+"/") {
		fmt.Fprintln(stderr, "xen-ordres: només serveix el Xen #1")
		return 1
	}
	if uid == 0 {
		fmt.Fprintln(stderr, "xen-ordres: no s'executa com a root")
		return 1
	}
	s := &server{data: *data, xen: *xen, now: time.Now, exec: sudoExec}
	s.serve(stdin, stdout, idleTime)
	return 0
}

// argv is the xen-run of an order, or false if the order is not one of the
// four or carries a value that is not allowed.
func (s *server) argv(o order) ([]string, bool) {
	base := func(cmd string, more ...string) []string {
		return append([]string{cmd, "--data", s.data, "--xen", s.xen}, more...)
	}
	switch {
	case o.Name == "vista" && o.Proposal == 0 && o.Answer == "":
		if s.now().UTC().Before(blindSince) {
			return base("vista"), true
		}
		return base("vista", "--sorteig", drawFile), true
	case o.Name == "resposta" && o.Proposal >= 1 && (o.Answer == "si" || o.Answer == "no_ara" || o.Answer == "soroll"):
		return base("resposta", "--proposta", strconv.Itoa(o.Proposal), "--resposta", o.Answer), true
	case o.Name == "fet" && o.Proposal >= 1 && o.Answer == "":
		return base("fet", "--proposta", strconv.Itoa(o.Proposal)), true
	case o.Name == "represa" && o.Proposal == 0 && o.Answer == "":
		return base("resume", "--day", strconv.FormatInt(s.now().Unix()/86400, 10)), true
	}
	return nil, false
}

// answer does one line.
func (s *server) answer(line []byte) reply {
	var o order
	d := json.NewDecoder(bytes.NewReader(line))
	d.DisallowUnknownFields()
	if d.Decode(&o) != nil || d.More() {
		return reply{Error: "format"}
	}
	args, ok := s.argv(o)
	if !ok {
		return reply{Error: "format"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), orderTime)
	defer cancel()
	out, code, err := s.exec(ctx, args)
	switch {
	case err != nil:
		return reply{Error: "xen"}
	case code != "":
		return reply{Error: code}
	case o.Name != "vista":
		return reply{OK: true}
	case !json.Valid(out):
		return reply{Error: "xen"}
	}
	var compact bytes.Buffer
	if json.Compact(&compact, out) != nil { // one line: the view is JSON, and a line is an answer
		return reply{Error: "xen"}
	}
	return reply{OK: true, View: compact.Bytes()}
}

// serve is one session: a greeting, then one answer per order.
func (s *server) serve(in io.Reader, out io.Writer, idle time.Duration) {
	w := bufio.NewWriter(out)
	send := func(v any) bool {
		if raw, ok := v.(string); ok {
			w.WriteString(raw)
		} else {
			b, _ := json.Marshal(v)
			w.Write(b)
		}
		w.WriteByte('\n')
		return w.Flush() == nil
	}
	if !send(hello) {
		return
	}
	lines := make(chan []byte)
	go func() {
		defer close(lines)
		r := bufio.NewReaderSize(in, maxLine+1)
		for {
			line, err := r.ReadSlice('\n')
			if err != nil { // the end, or a line longer than an order can be
				return
			}
			lines <- bytes.Clone(line)
		}
	}()
	timer := time.NewTimer(idle)
	defer timer.Stop()
	for {
		select {
		case line, ok := <-lines:
			if !ok || !send(s.answer(line)) {
				return
			}
			timer.Reset(idle)
		case <-timer.C:
			return
		}
	}
}

// sudoExec runs xen-run as the user xen with nothing of this environment.
// Every argument is one that argv made.
func sudoExec(ctx context.Context, args []string) ([]byte, string, error) {
	cmd := exec.CommandContext(ctx, sudo, append([]string{"-n", "-u", "xen", xenRun}, args...)...)
	cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin", "LANG=C.UTF-8"}
	out, errs := &limited{max: maxOut}, &limited{max: 4 << 10}
	cmd.Stdout, cmd.Stderr = out, errs
	if err := cmd.Run(); err != nil {
		if code := shortCode(errs.b.String()); code != "" {
			return nil, code, nil
		}
		return nil, "", errors.New("xen-run no s'ha pogut executar")
	}
	return out.b.Bytes(), "", nil
}

var reCode = regexp.MustCompile(`^[a-z_]{1,40}$`)

// shortCode is the code of the line "xen-run: CODE (detail)", or "".
func shortCode(errs string) string {
	for line := range strings.Lines(errs) {
		if s, ok := strings.CutPrefix(line, "xen-run: "); ok {
			if f := strings.Fields(s); len(f) > 0 && reCode.MatchString(f[0]) {
				return f[0]
			}
		}
	}
	return ""
}

// limited is a buffer that refuses more than max bytes.
type limited struct {
	b   bytes.Buffer
	max int
}

func (l *limited) Write(p []byte) (int, error) {
	if l.b.Len()+len(p) > l.max {
		return 0, errors.New("massa sortida")
	}
	return l.b.Write(p)
}
