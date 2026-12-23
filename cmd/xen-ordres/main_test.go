package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

const testXen = "00000000-0000-4000-8000-000000000001"

type fake struct {
	calls []string
	out   string
	code  string
	err   error
}

func (f *fake) run(_ context.Context, args []string) ([]byte, string, error) {
	f.calls = append(f.calls, strings.Join(args, " "))
	return []byte(f.out), f.code, f.err
}

func newTest(f *fake, day string) *server {
	now, _ := time.Parse(time.RFC3339, day+"T12:00:00Z")
	return &server{data: "/var/lib/xen", xen: testXen, now: func() time.Time { return now }, exec: f.run}
}

// The four orders, and nothing else. The view is blind by default: with no
// option at all, from 29/12 on, vista goes with the draw (CTO62 bis).
func TestOrdres(t *testing.T) {
	base := " --data /var/lib/xen --xen " + testXen
	for _, c := range []struct{ day, line, want string }{
		{"2026-12-28", `{"ordre":"vista"}`, "vista" + base},
		{"2026-12-29", `{"ordre":"vista"}`, "vista" + base + " --sorteig /var/lib/xen-sorteig/sorteig.json"},
		{"2026-12-30", `{"ordre":"vista"}`, "vista" + base + " --sorteig /var/lib/xen-sorteig/sorteig.json"},
		{"2027-06-01", `{"ordre":"vista"}`, "vista" + base + " --sorteig /var/lib/xen-sorteig/sorteig.json"},
		{"2026-12-30", `{"ordre":"resposta","proposta":7,"resposta":"si"}`, "resposta" + base + " --proposta 7 --resposta si"},
		{"2026-12-30", `{"ordre":"resposta","proposta":7,"resposta":"no_ara"}`, "resposta" + base + " --proposta 7 --resposta no_ara"},
		{"2026-12-30", `{"ordre":"fet","proposta":7}`, "fet" + base + " --proposta 7"},
		{"2026-12-21", `{"ordre":"represa"}`, "resume" + base + " --day 20808"},
	} {
		f := &fake{out: `{"a": 1}`}
		if r := newTest(f, c.day).answer([]byte(c.line + "\n")); !r.OK || r.Error != "" || len(f.calls) != 1 || f.calls[0] != c.want {
			t.Errorf("%s on %s: %+v %q", c.line, c.day, r, f.calls)
		}
	}
	for _, bad := range []string{
		``, `hola`, `{}`, `{"ordre":"verify"}`, `{"ordre":"exporta"}`, `{"ordre":"pause"}`, `{"ordre":"vista","sorteig":""}`,
		`{"ordre":"vista","proposta":1}`, `{"ordre":"vista","resposta":"si"}`, `{"ordre":"vista --sorteig /dev/null"}`,
		`{"ordre":"resposta","proposta":0,"resposta":"si"}`, `{"ordre":"resposta","proposta":-1,"resposta":"si"}`,
		`{"ordre":"resposta","proposta":7,"resposta":"si; id"}`, `{"ordre":"resposta","proposta":7}`, `{"ordre":"resposta","proposta":"7","resposta":"si"}`,
		`{"ordre":"fet"}`, `{"ordre":"fet","proposta":7,"resposta":"si"}`, `{"ordre":"represa","proposta":1}`,
		`{"ordre":"fet","proposta":7,"data":"/etc"}`, `{"ordre":"fet","proposta":7} {"ordre":"fet","proposta":8}`,
		`{"ordre":"fet","proposta":7,"xen":"00000000-0000-4000-8000-000000000002"}`,
		// E25: the sources of the Xen are not changed from the laptop.
		`{"ordre":"fonts"}`, `{"ordre":"fonts","font":"github:sintetic/gamma"}`, `{"ordre":"fonts","fonts":["github:sintetic/gamma"]}`,
		`{"ordre":"vista","font":"github:sintetic/gamma"}`,
	} {
		f := &fake{out: "{}"}
		if r := newTest(f, "2026-12-30").answer([]byte(bad + "\n")); r.Error != "format" || r.OK || len(f.calls) != 0 {
			t.Errorf("%q: %+v, %d calls", bad, r, len(f.calls))
		}
	}
}

// The colony: what it is, and five kinds of order; only with its folder.
func TestColonia(t *testing.T) {
	for line, want := range map[string]string{
		`{"ordre":"colonia"}`: "estat --data /var/lib/organisme",
		`{"ordre":"colonia-ordre","tipus":"pausa","objectiu":"75a0f028"}`:                               "ordre --data /var/lib/organisme --tipus pausa --objectiu 75a0f028",
		`{"ordre":"colonia-ordre","tipus":"retira","objectiu":"75a0f028.masover"}`:                      "ordre --data /var/lib/organisme --tipus retira --objectiu 75a0f028.masover",
		`{"ordre":"colonia-ordre","tipus":"desfes","objectiu":"f23"}`:                                   "ordre --data /var/lib/organisme --tipus desfes --objectiu f23",
		`{"ordre":"colonia-ordre","tipus":"porta","objectiu":"github:sintetic/gamma","porta":"oberta"}`: "ordre --data /var/lib/organisme --tipus porta --objectiu github:sintetic/gamma --porta oberta",
	} {
		x, f := &fake{}, &fake{out: `{"a":1}`}
		s := newTest(x, "2026-12-30")
		s.colony, s.org = "/var/lib/organisme", f.run
		if r := s.answer([]byte(line)); !r.OK || len(x.calls) != 0 || len(f.calls) != 1 || f.calls[0] != want {
			t.Errorf("%s: %+v %q", line, r, f.calls)
		}
		s.colony = ""
		if r := s.answer([]byte(line)); r.Error != "no_colony" || len(f.calls) != 1 {
			t.Errorf("%s with no folder: %+v", line, r)
		}
	}
	for _, bad := range []string{
		`{"ordre":"colonia","objectiu":"x"}`, `{"ordre":"colonia","proposta":1}`, `{"ordre":"vista","objectiu":"x"}`,
		`{"ordre":"colonia-ordre"}`, `{"ordre":"colonia-ordre","tipus":"pausa"}`, `{"ordre":"colonia-ordre","tipus":"crea","objectiu":"x"}`,
		`{"ordre":"colonia-ordre","tipus":"pausa","objectiu":"--data"}`, `{"ordre":"colonia-ordre","tipus":"pausa","objectiu":"a b"}`,
		`{"ordre":"colonia-ordre","tipus":"pausa","objectiu":"x","porta":"oberta"}`, `{"ordre":"colonia-ordre","tipus":"porta","objectiu":"x"}`,
		`{"ordre":"colonia-ordre","tipus":"porta","objectiu":"x","porta":"x"}`, `{"ordre":"colonia-ordre","tipus":"pausa","objectiu":"x","resposta":"si"}`,
	} {
		x, f := &fake{}, &fake{out: "{}"}
		s := newTest(x, "2026-12-30")
		s.colony, s.org = "/var/lib/organisme", f.run
		if r := s.answer([]byte(bad)); r.Error != "format" || len(x.calls)+len(f.calls) != 0 {
			t.Errorf("%s: %+v", bad, r)
		}
	}
}

func TestAnswers(t *testing.T) {
	for name, c := range map[string]struct {
		f    fake
		line string
		want reply
	}{
		"view":     {fake{out: "{\n \"a\": 1\n}\n"}, `{"ordre":"vista"}`, reply{OK: true, View: []byte(`{"a":1}`)}},
		"not json": {fake{out: "hola"}, `{"ordre":"vista"}`, reply{Error: "xen"}},
		"busy":     {fake{code: "busy"}, `{"ordre":"fet","proposta":1}`, reply{Error: "busy"}},
		"failed":   {fake{err: errors.New("sudo: a password is required")}, `{"ordre":"vista"}`, reply{Error: "xen"}},
		"done":     {fake{out: "resposta desada\n"}, `{"ordre":"fet","proposta":1}`, reply{OK: true}},
	} {
		r := newTest(&c.f, "2026-12-30").answer([]byte(c.line))
		if r.OK != c.want.OK || r.Error != c.want.Error || string(r.View) != string(c.want.View) {
			t.Errorf("%s: %+v", name, r)
		}
	}
	for errs, want := range map[string]string{
		"banner\nxen-run: busy (lock held)\n": "busy", "sudo: a password is required\n": "",
		"xen-run: $(id) x\n": "", "xen-run: \n": "", "organisme: ocupat\n": "ocupat",
	} {
		if got := shortCode(errs); got != want {
			t.Errorf("shortCode(%q) = %q", errs, got)
		}
	}
}

// One session: a greeting, one line per order, and the end when the other
// side closes, when a line is too long, or after the idle time.
func TestSessio(t *testing.T) {
	f := &fake{out: `{"a":1}`}
	in := strings.NewReader(`{"ordre":"vista"}` + "\n" + `{"ordre":"rm"}` + "\n" + `{"ordre":"fet","proposta":3}` + "\n")
	var out bytes.Buffer
	newTest(f, "2026-12-30").serve(in, &out, time.Minute)
	want := hello + "\n" + `{"ok":true,"vista":{"a":1}}` + "\n" + `{"error":"format"}` + "\n" + `{"ok":true}` + "\n"
	if out.String() != want || len(f.calls) != 2 {
		t.Fatalf("%q, %d calls", out.String(), len(f.calls))
	}
	// A line longer than any order ends the session without running anything.
	f = &fake{}
	out.Reset()
	newTest(f, "2026-12-30").serve(strings.NewReader(`{"ordre":"`+strings.Repeat("a", maxLine)+`"}`+"\n"+`{"ordre":"vista"}`+"\n"), &out, time.Minute)
	if out.String() != hello+"\n" || len(f.calls) != 0 {
		t.Fatalf("long line: %q, %d calls", out.String(), len(f.calls))
	}
	// Idle: it ends by itself.
	r, w := io.Pipe()
	defer w.Close()
	done := make(chan struct{})
	go func() { newTest(&fake{}, "2026-12-30").serve(r, io.Discard, 50*time.Millisecond); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("an idle session did not end")
	}
}

func TestUs(t *testing.T) {
	good := []string{"--data", "/var/lib/xen", "--xen", testXen}
	for _, bad := range [][]string{
		nil, {"--xen", testXen}, {"--data", "/var/lib/xen"}, {"--data", "/var/lib/xen;id", "--xen", testXen},
		{"--data", "relatiu", "--xen", testXen}, {"--data", "/var/lib/xen", "--xen", "x"},
		append(good, "--sorteig", "/dev/null"), append(good, "--cec-des-de", "2030-01-01"), append(good, "vista"), append(good, "--colonia", "relatiu"),
	} {
		var errs bytes.Buffer
		if c := run(bad, strings.NewReader(""), io.Discard, &errs, 1000); c != 2 {
			t.Errorf("%q: code %d", bad, c)
		}
	}
	// Not as root, whatever it is asked.
	var out, errs bytes.Buffer
	if c := run(good, strings.NewReader(`{"ordre":"vista"}`+"\n"), &out, &errs, 0); c != 1 || out.Len() != 0 {
		t.Errorf("as root: code %d, %q", c, out.String())
	}
	// With a user: the greeting, and the end at the end of the input.
	if c := run(good, strings.NewReader(""), &out, &errs, 1000); c != 0 || out.String() != hello+"\n" {
		t.Errorf("session: code %d, %q", c, out.String())
	}
}
