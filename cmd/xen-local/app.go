//go:build !js

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/qtorb/9xadn/web"
)

const (
	maxBody   = 4 << 10
	maxOut    = 1 << 20
	orderTime = 30 * time.Second
	xenRun    = "/usr/local/bin/xen-run"
)

// runner runs one xen-run on the server and returns its output, or the short
// code it gave on stderr.
type runner func(ctx context.Context, args []string) (out []byte, code string, err error)

type app struct {
	host       string // the exact Host of every request
	xen, data  string
	draw       string
	blindSince time.Time
	now        func() time.Time
	exec       runner
	log        io.Writer
}

// Handler serves the three files of the app and a closed list of orders.
func (a *app) Handler() http.Handler {
	m := http.NewServeMux()
	for path, f := range map[string][2]string{
		"/":        {"xen/index.html", "text/html; charset=utf-8"},
		"/xen.css": {"xen/xen.css", "text/css; charset=utf-8"},
		"/xen.js":  {"xen/xen.js", "text/javascript; charset=utf-8"},
	} {
		raw, err := web.App.ReadFile(f[0])
		if err != nil {
			panic(err) // embedded: it cannot be missing
		}
		if path == "/" {
			// There is no account here, so there is nothing to leave.
			raw = bytes.Replace(raw, []byte(`<button id="b-surt"`), []byte(`<button hidden id="b-surt"`), 1)
		}
		pattern := "GET " + path
		if path == "/" {
			pattern += "{$}"
		}
		m.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", f[1])
			_, _ = w.Write(raw)
		})
	}
	m.HandleFunc("GET /api/estat", func(w http.ResponseWriter, r *http.Request) {
		write(w, http.StatusOK, map[string]bool{"ok": true})
	})
	m.HandleFunc("GET /api/xen/avui", a.view)
	m.HandleFunc("POST /api/xen/resposta", a.answer)
	m.HandleFunc("POST /api/xen/fet", a.done)
	m.HandleFunc("POST /api/xen/represa", a.resume)
	return a.fence(m)
}

// fence refuses what does not come from the app itself: another Host (DNS
// rebinding) or another site open in the same browser.
func (a *app) fence(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		origin := r.Header.Get("Origin")
		site := r.Header.Get("Sec-Fetch-Site")
		if r.Host != a.host || (origin != "" && origin != "http://"+a.host) ||
			(strings.HasPrefix(r.URL.Path, "/api/") && site != "" && site != "same-origin") ||
			(r.Method != http.MethodGet && origin == "") {
			write(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("Content-Type") != "application/json" {
			write(w, http.StatusUnsupportedMediaType, map[string]string{"error": "tipus"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (a *app) order(w http.ResponseWriter, r *http.Request, cmd string, args ...string) ([]byte, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), orderTime)
	defer cancel()
	out, code, err := a.exec(ctx, append([]string{cmd, "--data", a.data, "--xen", a.xen}, args...))
	switch {
	case err != nil:
		fmt.Fprintf(a.log, "xen-local: no hi ha connexió amb el servidor (%v)\n", err)
		write(w, http.StatusBadGateway, map[string]string{"error": "servidor"})
	case code == "":
		return out, true
	case code == "busy" || code == "stale":
		w.Header().Set("Retry-After", "5")
		write(w, http.StatusServiceUnavailable, map[string]string{"error": "ocupat"})
	case code == "no_proposal" || code == "not_paused":
		write(w, http.StatusConflict, map[string]string{"error": code})
	default:
		fmt.Fprintf(a.log, "xen-local: %s: %s\n", cmd, code)
		write(w, http.StatusBadGateway, map[string]string{"error": "xen"})
	}
	return nil, false
}

// view is today's view. From blindSince on it goes with the draw, so that it
// is blind during the validation (CTO62 bis, BUILDER222).
func (a *app) view(w http.ResponseWriter, r *http.Request) {
	var args []string
	if a.draw != "" && !a.now().UTC().Before(a.blindSince) {
		args = []string{"--sorteig", a.draw}
	}
	out, ok := a.order(w, r, "vista", args...)
	if !ok {
		return
	}
	if !json.Valid(out) {
		write(w, http.StatusBadGateway, map[string]string{"error": "xen"})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(out)
}

func read(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || dec.More() {
		write(w, http.StatusBadRequest, map[string]string{"error": "format"})
		return false
	}
	return true
}

func (a *app) answer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Proposal int    `json:"proposta"`
		Answer   string `json:"resposta"`
	}
	if !read(w, r, &in) {
		return
	}
	if in.Proposal < 1 || (in.Answer != "si" && in.Answer != "no_ara" && in.Answer != "soroll") {
		write(w, http.StatusBadRequest, map[string]string{"error": "format"})
		return
	}
	a.send(w, r, "resposta", "--proposta", strconv.Itoa(in.Proposal), "--resposta", in.Answer)
}

func (a *app) done(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Proposal int `json:"proposta"`
	}
	if !read(w, r, &in) {
		return
	}
	if in.Proposal < 1 {
		write(w, http.StatusBadRequest, map[string]string{"error": "format"})
		return
	}
	a.send(w, r, "fet", "--proposta", strconv.Itoa(in.Proposal))
}

func (a *app) resume(w http.ResponseWriter, r *http.Request) {
	var in struct{}
	if read(w, r, &in) {
		a.send(w, r, "resume", "--day", strconv.FormatInt(a.now().Unix()/86400, 10))
	}
}

func (a *app) send(w http.ResponseWriter, r *http.Request, cmd string, args ...string) {
	if _, ok := a.order(w, r, cmd, args...); ok {
		write(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

// sshExec runs xen-run as the user xen on host, with the person's SSH config.
// BatchMode and sudo -n: it never asks for a password. Every argument is one
// that run or a handler has checked, so the server's shell has nothing to expand.
func sshExec(host string) runner {
	return func(ctx context.Context, args []string) ([]byte, string, error) {
		cmd := exec.CommandContext(ctx, "ssh", sshArgs(host, args)...)
		out, errs := &limited{max: maxOut}, &limited{max: 4 << 10}
		cmd.Stdout, cmd.Stderr = out, errs
		err := cmd.Run()
		if err == nil {
			return out.b.Bytes(), "", nil
		}
		if code := shortCode(errs.b.String()); code != "" {
			return nil, code, nil
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil, "", fmt.Errorf("ssh: codi %d", ee.ExitCode())
		}
		return nil, "", errors.New("ssh no s'ha pogut executar")
	}
}

func sshArgs(host string, args []string) []string {
	return append([]string{"-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=10", host, "sudo", "-n", "-u", "xen", xenRun}, args...)
}

// shortCode is the code of the line "xen-run: CODE (detail)", or "".
func shortCode(errs string) string {
	for line := range strings.Lines(errs) {
		if s, ok := strings.CutPrefix(line, "xen-run: "); ok {
			if f := strings.Fields(s); len(f) > 0 {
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
