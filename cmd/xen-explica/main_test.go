//go:build unix

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/model/cap"
	"github.com/qtorb/9xadn/adapter/model/socket"
	"github.com/qtorb/9xadn/model"
)

type stub struct {
	text  string
	err   error
	sleep time.Duration
	calls int
	got   model.Evidence
}

func (s *stub) Explica(ctx context.Context, e model.Evidence) (model.Answer, error) {
	s.calls++
	s.got = e
	select {
	case <-ctx.Done():
		return model.Answer{}, ctx.Err()
	case <-time.After(s.sleep):
	}
	return model.Answer{Text: s.text, Model: "model de\nprova"}, s.err
}

const secret = "El CI falla des de fa dos dies."

func ask(s *server, line string) model.Response {
	return s.handle(context.Background(), strings.NewReader(line))
}

func TestHandle(t *testing.T) {
	good := `{"evidencia":{"detector":"ci_vermell/1","tipus":"CI","node":"gh:sintetic/alfa/run/20","camps":{"workflow":"7"}}}` + "\n"
	var log bytes.Buffer
	m := &stub{text: secret}
	s := &server{m: m, wait: time.Second, left: 2, ceiling: true, log: &log}
	if r := ask(s, good); r.Text != secret || r.Error != "" || r.Model != "" {
		t.Fatalf("%+v", r) // a model name that is not a plain name is not passed on
	}
	// What is not one strict request never reaches the provider.
	for name, bad := range map[string]string{
		"empty": "\n", "not json": "hola\n", "unknown field": `{"evidencia":{"detector":"a","node":"b"},"data":"/var/lib/xen"}` + "\n",
		"two": `{"evidencia":{"detector":"a","node":"b"}} {}` + "\n", "no detector": `{"evidencia":{"node":"b"}}` + "\n",
		"no line": `{"evidencia":{"detector":"a","node":"b"}}`, "huge": strings.Repeat("a", maxRequest+2),
	} {
		before := m.calls
		if r := ask(s, bad); r.Error != "bad_evidence" || r.Text != "" || m.calls != before {
			t.Errorf("%s: %+v", name, r)
		}
	}
	// The evidence is trimmed before the provider sees it.
	long := `{"evidencia":{"detector":"d","node":"n","camps":{"k":"` + strings.Repeat("v", 5000) + `"}}}` + "\n"
	if r := ask(s, long); r.Error != "" || len(m.got.Fields["k"]) > model.MaxValue {
		t.Errorf("trim: %+v %d", r, len(m.got.Fields["k"]))
	}
	// The ceiling: two calls were allowed.
	if r := ask(s, good); r.Error != "sostre" || m.calls != 2 {
		t.Errorf("ceiling: %+v after %d calls", r, m.calls)
	}
	// A text that is not valid plain text is refused here too; a slow
	// provider is cut; an error says its code and nothing else.
	for name, tc := range map[string]struct {
		m    *stub
		want string
	}{
		"html":  {&stub{text: "<script>alert(1)</script>"}, "text_no_valid"},
		"link":  {&stub{text: "mira https://exemple.invalid"}, "text_no_valid"},
		"slow":  {&stub{text: secret, sleep: 5 * time.Second}, "temps"},
		"error": {&stub{err: errors.New("401 clau sk-secreta-123")}, "proveidor"},
		"key":   {&stub{err: model.ErrKey}, "clau"},
	} {
		s := &server{m: tc.m, wait: 100 * time.Millisecond, log: &log}
		if r := ask(s, good); r.Error != tc.want || r.Text != "" {
			t.Errorf("%s: %+v", name, r)
		}
	}
	if r := ask(&server{m: cap.Model{}, wait: time.Second, log: &log}, good); r.Error != "cap" {
		t.Errorf("cap: %+v", r)
	}
	// The log holds codes and times: no text, no evidence, no key.
	for _, bad := range []string{secret, "sk-secreta", "sintetic", "workflow", "script"} {
		if strings.Contains(log.String(), bad) {
			t.Errorf("the log holds %q:\n%s", bad, log.String())
		}
	}
}

// The two ends of the socket, as xen-run and xen-explica use them.
func TestSocket(t *testing.T) {
	dir, err := os.MkdirTemp("", "xe")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	sock := filepath.Join(dir, "x.sock")
	ev := model.Evidence{Detector: "ci_vermell/1", Node: "gh:sintetic/alfa/run/20"}
	if _, err := (socket.Client{Path: sock, Wait: time.Second}).Explica(context.Background(), ev); !errors.Is(err, model.ErrOff) {
		t.Fatalf("no socket: %v", err)
	}
	l, err := listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(sock); fi == nil || fi.Mode().Perm() != 0o660 {
		t.Errorf("socket mode: %v", fi)
	}
	if _, err := listen(sock); err == nil {
		t.Error("a second xen-explica took the socket of a live one")
	}
	m := &stub{text: secret}
	s := &server{m: m, wait: time.Second, log: io.Discard}
	go s.serve(context.Background(), l)
	a, err := (socket.Client{Path: sock, Wait: time.Second}).Explica(context.Background(), ev)
	if err != nil || a.Text != secret {
		t.Fatalf("%+v %v", a, err)
	}
	l.Close()
	// A dead socket file (xen-explica killed): off, and a new one takes it.
	dead, _ := net.Listen("unix", sock+"2")
	dead.(*net.UnixListener).SetUnlinkOnClose(false)
	dead.Close()
	if _, err := (socket.Client{Path: sock + "2", Wait: time.Second}).Explica(context.Background(), ev); !errors.Is(err, model.ErrOff) {
		t.Errorf("dead socket: %v", err)
	}
	if l2, err := listen(sock + "2"); err != nil {
		t.Errorf("a dead socket is not taken over: %v", err)
	} else {
		l2.Close()
	}
	// A server that lies: xen-run validates what it gets, whoever answers.
	for name, tc := range map[string]struct {
		answer string
		want   error
	}{
		"html":    {`{"text":"<b>hola</b>"}`, model.ErrText},
		"marker":  {`{"text":"fet. xen-proposta: 00"}`, model.ErrText},
		"both":    {`{"text":"hola","error":"cap"}`, model.ErrCap}, // an error wins: the text is dropped
		"unknown": {`{"text":"hola","ordre":"rm"}`, model.ErrProvider},
		"garbage": {`hola`, model.ErrProvider},
		"big":     {`{"text":"` + strings.Repeat("a", 1<<20) + `"}`, model.ErrText},
		"code":    {`{"error":"temps"}`, model.ErrTime},
		"silence": {``, model.ErrTime},
	} {
		p := filepath.Join(dir, "l.sock")
		ll, err := net.Listen("unix", p)
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			c, err := ll.Accept()
			if err != nil {
				return
			}
			defer c.Close()
			buf := make([]byte, 4096)
			c.Read(buf)
			if tc.answer == "" {
				time.Sleep(time.Second)
				return
			}
			c.Write([]byte(tc.answer + "\n"))
		}()
		start := time.Now()
		_, err = (socket.Client{Path: p, Wait: 300 * time.Millisecond}).Explica(context.Background(), ev)
		if !errors.Is(err, tc.want) || time.Since(start) > 900*time.Millisecond {
			t.Errorf("%s: %v in %v", name, err, time.Since(start))
		}
		ll.Close()
	}
}

func TestRun(t *testing.T) {
	t.Setenv("CREDENTIALS_DIRECTORY", "")
	for _, bad := range [][]string{
		nil, {"serveix"}, {"serveix", "--socket", "/tmp/x.sock"},
		{"serveix", "--socket", "/tmp/x.sock", "--proveidor", "openai", "--model", "m"},
		{"serveix", "--socket", "/tmp/x.sock", "--proveidor", "anthropic"},
		{"serveix", "--socket", "/tmp/x.sock", "--proveidor", "cap", "--data", "/var/lib/xen"},
		{"serveix", "--socket", "/tmp/x.sock", "--proveidor", "cap", "--espera", "21s"},
		{"serveix", "--socket", "/tmp/x.sock", "--proveidor", "cap", "--crides", "0"},
		{"serveix", "--socket", "/tmp/x.sock", "--proveidor", "anthropic", "--model", "m", "--fals", "exemple.invalid:80"},
	} {
		var errs bytes.Buffer
		if c := run(bad, &errs); c != 2 {
			t.Errorf("%v: code %d %s", bad, c, errs.String())
		}
	}
	// No key: it does not start, and says which code.
	var errs bytes.Buffer
	if c := run([]string{"serveix", "--socket", filepath.Join(t.TempDir(), "x.sock"), "--proveidor", "mistral", "--model", "m"}, &errs); c != 1 || !strings.Contains(errs.String(), "clau") {
		t.Errorf("no key: %d %s", c, errs.String())
	}
	var r model.Response
	if json.Unmarshal([]byte(`{"error":"cap"}`), &r) != nil {
		t.Fatal()
	}
}
