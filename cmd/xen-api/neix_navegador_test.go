//go:build !js

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/naixement"
	"github.com/qtorb/9xadn/web"
)

// motorPlaca is the motor of a place for the browser test: the request and
// its state are the real files of adapter/naixement; the organism is only
// a flag, and the process of the place is the script of the test.
type motorPlaca struct {
	mu       sync.Mutex
	dir      string
	repos    []string // of the organism, once born
	llegit   bool     // the first cycle is over
	perduts  []string
	sap      bool // the view carries the cards of the projects
	demanats [][]string
}

func (m *motorPlaca) Open(context.Context, any) (corrent, error) { return nil, errors.New("no export") }

func (m *motorPlaca) Send(_ context.Context, order any) (motorAnswer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	raw, _ := json.Marshal(order)
	var o struct {
		Ordre string   `json:"ordre"`
		Repos []string `json:"repos"`
	}
	_ = json.Unmarshal(raw, &o)
	no := func(c string) (motorAnswer, error) { return motorAnswer{Error: c}, nil }
	switch o.Ordre {
	case "vista":
		if m.repos == nil {
			return no("sense_organisme")
		}
		estat := "sense_cicle"
		if m.llegit {
			estat = "res"
		}
		if m.sap {
			return motorAnswer{OK: true, View: json.RawMessage(vistaSap)}, nil
		}
		return motorAnswer{OK: true, View: json.RawMessage(`{"versio":1,"estat":"` + estat + `","data":"2027-01-01","agenda":{"mirat":[],"no_mirat":[]}}`)}, nil
	case "neix":
		if m.repos != nil {
			return no("ja_nascut")
		}
		switch err := naixement.Demana(m.dir, o.Repos, 1); {
		case errors.Is(err, naixement.ErrPendent):
			return no("preparant")
		case errors.Is(err, naixement.ErrMassaIntents):
			return no("massa_intents")
		case err != nil:
			return no("refused")
		}
		m.demanats = append(m.demanats, o.Repos)
		return motorAnswer{OK: true}, nil
	case "naixement":
		n := map[string]any{"estat": "sense_repos"}
		if m.repos != nil {
			n = map[string]any{"estat": "a_punt", "repos": m.repos, "no_disponibles": m.perduts}
		} else if naixement.Pendent(m.dir) {
			n["estat"] = "preparant"
		} else if e, _ := naixement.LlegeixEstat(m.dir); e.Motiu != "" {
			n = map[string]any{"estat": "error", "repo": e.Repo, "motiu": e.Motiu}
		}
		b, _ := json.Marshal(n)
		return motorAnswer{OK: true, Birth: b}, nil
	}
	return no("bad_request")
}

// vistaSap is the day after, before its cycle: a finding of yesterday that
// waits, and the card of the project, with text of the source that tries to be
// HTML. SYNTHETIC.
const vistaSap = `{"versio":1,"estat":"troballes","data":"2027-01-02","ultima":"2027-01-01","projectes":1,"per_fer":1,"fallides":[],
"trets":[1,2,3,4,5,6,7,8,9],
"troballes":[{"seq":9,"repo":"sintetic/alfa","tipus":"PR","titol":"La PR 4 no es mou des del 20/12","assumpte":"<img src=x onerror=alert(1)>","perque":"p","prova":"PR 4","enllacos":["https://github.com/sintetic/alfa/pull/4"],"accio":{"text":"t"},"resposta":"pendent","fet":false,"marca":"a","data":"2027-01-01"}],
"fitxes":[{"repo":"sintetic/alfa","url":"https://github.com/sintetic/alfa","data":"2027-01-01","commits":{"n":2},"ultim":"2027-01-01","activitat":[],"pr":{"n":1},"pr_obertes":[{"numero":4,"titol":"<img src=x onerror=alert(1)>","url":"https://github.com/sintetic/alfa/pull/4","dies":13}],"issues":3,
"ci":[{"nom":"<b>tests</b>","falla":false,"url":"https://github.com/sintetic/alfa/actions/runs/1","historia":[]}],"canvis":[{"text":"1 commit nou","url":"https://example.org/fora"}],"canvis_des":"2026-12-31","vigila":[]}]}`

// TestNeixAlNavegador (B4, doc 33; lliurament 15, B7 to B9): choosing the
// repositories and the first reading, in an emulated mobile browser and a
// desktop one, against the real handler of xen-api. SYNTHETIC data.
//
// It needs Python's playwright and a Chromium; without them it is skipped,
// unless XEN_E2E is set (CI), where it must run.
func TestNeixAlNavegador(t *testing.T) {
	if err := exec.Command("python3", "-c", "import playwright").Run(); err != nil {
		if os.Getenv("XEN_E2E") != "" {
			t.Fatal("XEN_E2E is set and playwright is not installed")
		}
		t.Skip("python playwright is not installed")
	}
	m := &motorPlaca{dir: t.TempDir()}
	a := newAPIPlaces("", map[string]motor{places[0]: m}, idMap(cookies), log.New(io.Discard, "", 0))

	mux := http.NewServeMux()
	for path, f := range map[string][2]string{
		"/{$}":               {"xen/index.html", "text/html; charset=utf-8"},
		"/xen.css":           {"xen/xen.css", "text/css; charset=utf-8"},
		"/organisme.css":     {"xen/organisme.css", "text/css; charset=utf-8"},
		"/organisme.js":      {"xen/organisme.js", "text/javascript; charset=utf-8"},
		"/inter-tight.woff2": {"xen/inter-tight.woff2", "font/woff2"},
		"/xen.js":            {"xen/xen.js", "text/javascript; charset=utf-8"},
		"/beta":              {"xen/beta.html", "text/html; charset=utf-8"},
		"/beta.css":          {"xen/beta.css", "text/css; charset=utf-8"},
		"/beta.js":           {"xen/beta.js", "text/javascript; charset=utf-8"},
		"/qr.mjs":            {"xen/qr.mjs", "text/javascript; charset=utf-8"},
	} {
		b, err := web.App.ReadFile(f[0])
		if err != nil {
			t.Fatal(err)
		}
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", f[1])
			w.Write(b)
		})
	}
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.Handle("/api/xen/", a.Handler())
	// xen-id, only what the app asks: a sign-in that always opens sessio-1.
	mux.HandleFunc("POST /api/entrada", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, `{"repte":"r","segon":"correu"}`) })
	mux.HandleFunc("POST /api/entrada/segon", func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: galeta, Value: "sessio-1", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		io.WriteString(w, `{}`)
	})
	mux.HandleFunc("GET /api/estat", func(w http.ResponseWriter, q *http.Request) {
		if c, err := q.Cookie(galeta); err != nil || cookies[c.Value] == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		io.WriteString(w, `{"Compte":"`+refs[0]+`","Placa":"b01"}`)
	})
	// The process of the place: how the request ends, the first cycle, a
	// repository that goes away, and a place emptied to start again.
	mux.HandleFunc("GET /prova/{que}", func(w http.ResponseWriter, q *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		switch q.PathValue("que") {
		case "acaba":
			if err := naixement.Acaba(m.dir, q.FormValue("repo"), q.FormValue("motiu")); err != nil {
				t.Error(err)
			}
		case "neix":
			m.repos, _ = naixement.Solicitud(m.dir)
			if err := naixement.Acaba(m.dir, "", ""); err != nil {
				t.Error(err)
			}
		case "llegeix":
			m.llegit = true
		case "perd":
			m.perduts = []string{q.FormValue("repo")}
		case "sap":
			m.sap = true
		case "buida":
			m.repos, m.llegit, m.perduts, m.sap, m.dir = nil, false, nil, false, t.TempDir()
		case "demanats":
			fmt.Fprint(w, m.demanats)
		}
	})

	srv := httptest.NewUnstartedServer(mux)
	a.origen = "http://" + srv.Listener.Addr().String()
	srv.Start()
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "python3", "../../web/xen/neix_e2e.py", srv.URL)
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("browser: %v\n%s", err, o)
	} else if !strings.HasSuffix(strings.TrimSpace(string(o)), "ok") {
		t.Fatalf("the script did not get to its end: %s", o)
	}
}
