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
	"regexp"
	"strings"
	"time"

	"github.com/qtorb/9xadn/web"
)

const (
	maxBody   = 4 << 10
	orderTime = 40 * time.Second // above the 30 s xen-ordres gives one xen-run
)

// reGoal is the same as in cmd/xen-ordres, which has the last word.
var reGoal = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,199}$`)

// sender sends one order to xen-ordres on the server and returns its line.
type sender func(ctx context.Context, o order) (reply, error)

type app struct {
	host string // the exact Host of every request
	send sender
	log  io.Writer
}

// Handler serves the files of the app and of the colony, and a closed list of orders.
func (a *app) Handler() http.Handler {
	m := http.NewServeMux()
	for path, f := range map[string][2]string{
		"/":        {"xen/index.html", "text/html; charset=utf-8"},
		"/xen.css": {"xen/xen.css", "text/css; charset=utf-8"},
		"/xen.js":  {"xen/xen.js", "text/javascript; charset=utf-8"},

		"/colonia/":            {"colonia/index.html", "text/html; charset=utf-8"},
		"/colonia/colonia.css": {"colonia/colonia.css", "text/css; charset=utf-8"},
		"/colonia/font.js":     {"colonia/font.js", "text/javascript; charset=utf-8"},
		"/colonia/colonia.js":  {"colonia/colonia.js", "text/javascript; charset=utf-8"},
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
		if strings.HasSuffix(path, "/") {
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
	m.HandleFunc("GET /api/colonia", func(w http.ResponseWriter, r *http.Request) { a.show(w, r, "colonia") })
	m.HandleFunc("POST /api/colonia/ordre", a.colony)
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

// order sends one of the four orders. Which Xen, which data folder and
// whether the view is blind are the server's to say (xen-ordres), not the
// app's: there is nothing here that could open the view without the draw.
func (a *app) order(w http.ResponseWriter, r *http.Request, o order) (reply, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), orderTime)
	defer cancel()
	rep, err := a.send(ctx, o)
	code := rep.Error
	switch {
	case errors.Is(err, errSoon):
		w.Header().Set("Retry-After", "10")
		write(w, http.StatusServiceUnavailable, map[string]string{"error": "ocupat"})
	case err != nil:
		fmt.Fprintf(a.log, "xen-local: %s: %v\n", o.Name, err)
		write(w, http.StatusBadGateway, map[string]string{"error": "servidor"})
	case code == "":
		return rep, true
	case code == "busy" || code == "stale":
		w.Header().Set("Retry-After", "5")
		write(w, http.StatusServiceUnavailable, map[string]string{"error": "ocupat"})
	case code == "no_proposal" || code == "not_paused" || code == "no_colony" || code == "sense_colonia":
		write(w, http.StatusConflict, map[string]string{"error": code})
	default:
		fmt.Fprintf(a.log, "xen-local: %s: %s\n", o.Name, code)
		write(w, http.StatusBadGateway, map[string]string{"error": "xen"})
	}
	return reply{}, false
}

// view is today's view, as the server gives it.
func (a *app) view(w http.ResponseWriter, r *http.Request) { a.show(w, r, "vista") }

// show is the JSON of one of the two orders that only read.
func (a *app) show(w http.ResponseWriter, r *http.Request, name string) {
	rep, ok := a.order(w, r, order{Name: name})
	if !ok {
		return
	}
	if len(rep.View) == 0 || !json.Valid(rep.View) {
		write(w, http.StatusBadGateway, map[string]string{"error": "xen"})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(rep.View)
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
	a.act(w, r, order{Name: "resposta", Proposal: in.Proposal, Answer: in.Answer})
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
	a.act(w, r, order{Name: "fet", Proposal: in.Proposal})
}

// colony leaves one order for the colony: the server checks it again, and the
// organism answers it on its next pass.
func (a *app) colony(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind string `json:"tipus"`
		Goal string `json:"objectiu"`
		Door string `json:"porta"`
	}
	if !read(w, r, &in) {
		return
	}
	door := in.Door == ""
	switch in.Kind {
	case "pausa", "repren", "retira", "desfes":
	case "porta":
		door = in.Door == "oberta" || in.Door == "tancada"
	default:
		door = false
	}
	if !door || !reGoal.MatchString(in.Goal) {
		write(w, http.StatusBadRequest, map[string]string{"error": "format"})
		return
	}
	a.act(w, r, order{Name: "colonia-ordre", Kind: in.Kind, Goal: in.Goal, Door: in.Door})
}

func (a *app) resume(w http.ResponseWriter, r *http.Request) {
	var in struct{}
	if read(w, r, &in) {
		a.act(w, r, order{Name: "represa"})
	}
}

func (a *app) act(w http.ResponseWriter, r *http.Request, o order) {
	if _, ok := a.order(w, r, o); ok {
		write(w, http.StatusOK, map[string]bool{"ok": true})
	}
}
