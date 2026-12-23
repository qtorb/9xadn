//go:build !js

package main

import (
	"context"
	"encoding/base32"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
	"github.com/qtorb/9xadn/web"
)

// TestAltaAlNavegador (B3, doc 33; lliurament 15 de Marca): the sign-up of
// the beta from the notice to the ten codes, in an emulated mobile browser
// and in a desktop one, against the real API of xen-id. Two places: the
// third visitor sees that there are none, and with the switch closed
// nobody is asked anything. The password reaches the server once, in the
// body of the request that carries the code of the mail. SYNTHETIC data.
//
// It needs Python's playwright and a Chromium; without them it is skipped,
// unless XEN_E2E is set (CI), where it must run.
func TestAltaAlNavegador(t *testing.T) {
	if err := exec.Command("python3", "-c", "import playwright").Run(); err != nil {
		if os.Getenv("XEN_E2E") != "" {
			t.Fatal("XEN_E2E is set and playwright is not installed")
		}
		t.Skip("python playwright is not installed")
	}
	k, _ := caixa.Nova(make([]byte, 32))
	r := &rellotgeSegur{t: 1798761600} // 1/1/2027
	m, comptes := fitxer.Nou(t.TempDir()), memoria.Nou()
	var obertes atomic.Bool
	obertes.Store(true)
	cfg := config(identitat.Config{})
	cfg.Places, cfg.Altes, cfg.Alerta = []string{"xen1", "b01", "b02"}, obertes.Load, "alerta@example.org"
	s := identitat.Nou(identitat.Ports{Comptes: comptes, Correu: m, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, cfg)
	a := &api{s: s, ara: func() time.Time { return time.Unix(r.Ara(), 0) }, ips: map[string]*comptador{}, log: log.New(io.Discard, "", 0), minim: map[string]time.Duration{}}

	mux := http.NewServeMux()
	for path, f := range map[string][2]string{
		"/{$}":      {"xen/index.html", "text/html; charset=utf-8"},
		"/xen.css":  {"xen/xen.css", "text/css; charset=utf-8"},
		"/xen.js":   {"xen/xen.js", "text/javascript; charset=utf-8"},
		"/beta":     {"xen/beta.html", "text/html; charset=utf-8"},
		"/beta.css": {"xen/beta.css", "text/css; charset=utf-8"},
		"/beta.js":  {"xen/beta.js", "text/javascript; charset=utf-8"},
		"/qr.mjs":   {"xen/qr.mjs", "text/javascript; charset=utf-8"},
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
	// The place of the account, as xen-api and its motor would say it (B4):
	// nothing until the page asks to be born; then «preparing» for the
	// first two questions and what the script chose after that. SYNTHETIC
	// repositories; the real routes are tested in cmd/xen-api.
	var neix struct {
		sync.Mutex
		repos     []string
		preguntes int
		final     string // the JSON of the state once it is not «preparant»
		nascut    bool
	}
	json200 := func(w http.ResponseWriter, status int, body string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
	mux.HandleFunc("GET /api/xen/avui", func(w http.ResponseWriter, _ *http.Request) {
		neix.Lock()
		defer neix.Unlock()
		if !neix.nascut {
			json200(w, 409, `{"error":"sense_organisme"}`)
			return
		}
		json200(w, 200, `{"versio":1,"estat":"res","data":"2027-01-01","agenda":{"mirat":[],"no_mirat":[]}}`)
	})
	mux.HandleFunc("POST /api/xen/neix", func(w http.ResponseWriter, q *http.Request) {
		var in struct {
			Repos []string `json:"repos"`
		}
		if json.NewDecoder(q.Body).Decode(&in) != nil || len(in.Repos) == 0 {
			json200(w, 400, `{"error":"format"}`)
			return
		}
		neix.Lock()
		defer neix.Unlock()
		neix.repos, neix.preguntes = in.Repos, 0
		json200(w, 200, `{"ok":true}`)
	})
	mux.HandleFunc("GET /api/xen/naixement", func(w http.ResponseWriter, _ *http.Request) {
		neix.Lock()
		defer neix.Unlock()
		switch {
		case neix.nascut:
			json200(w, 200, `{"estat":"a_punt","repos":["exemple/alfa"],"no_disponibles":["exemple/alfa"]}`)
		case neix.repos == nil:
			json200(w, 200, `{"estat":"sense_repos"}`)
		case neix.preguntes < 1:
			neix.preguntes++
			json200(w, 200, `{"estat":"preparant"}`)
		default:
			if strings.Contains(neix.final, "a_punt") {
				neix.nascut = true
			} else {
				neix.repos = nil
			}
			json200(w, 200, neix.final)
		}
	})
	mux.HandleFunc("GET /prova/neix", func(w http.ResponseWriter, q *http.Request) {
		neix.Lock()
		defer neix.Unlock()
		if f := q.FormValue("final"); f != "" {
			neix.final = f
		}
		if q.FormValue("reinicia") != "" {
			neix.repos, neix.nascut = nil, false
		}
		io.WriteString(w, strings.Join(neix.repos, ","))
	})
	mux.Handle("/api/", a.Handler())

	// What the script asks of the test: the code of the last sign-up mail to
	// an address, a TOTP code, the switch, and how many accounts there are.
	mux.HandleFunc("GET /prova/codi", func(w http.ResponseWriter, q *http.Request) {
		ms, _ := m.Tots()
		for i := len(ms) - 1; i >= 0; i-- {
			if ms[i].Plantilla == "alta_codi" && ms[i].A == q.FormValue("correu") {
				io.WriteString(w, ms[i].Vars["codi"])
				return
			}
		}
	})
	mux.HandleFunc("GET /prova/correus", func(w http.ResponseWriter, q *http.Request) {
		ms, _ := m.Tots()
		n := 0
		for _, x := range ms {
			if x.A == q.FormValue("correu") {
				n++
			}
		}
		fmt.Fprint(w, n)
	})
	mux.HandleFunc("GET /prova/totp", func(w http.ResponseWriter, q *http.Request) {
		sec, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(q.FormValue("secret"))
		if err != nil {
			t.Error(err)
		}
		io.WriteString(w, codiTOTP(sec, r.Ara()))
	})
	mux.HandleFunc("GET /prova/interruptor", func(_ http.ResponseWriter, q *http.Request) { obertes.Store(q.FormValue("altes") == "obertes") })
	mux.HandleFunc("GET /prova/comptes", func(w http.ResponseWriter, _ *http.Request) {
		ids, _ := comptes.Ids()
		var out []string
		for _, id := range ids {
			c, _ := comptes.Llegeix(id)
			out = append(out, id+"="+c.Placa+"/"+c.Avis)
		}
		io.WriteString(w, strings.Join(out, ","))
	})

	var mu sync.Mutex
	var urls []string
	cossos := map[string]int{}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		mu.Lock()
		urls = append(urls, fmt.Sprint(q.URL, q.Header))
		mu.Unlock()
		if q.Method == http.MethodPost {
			b, _ := io.ReadAll(io.LimitReader(q.Body, 1<<20))
			q.Body = io.NopCloser(strings.NewReader(string(b)))
			if strings.Contains(string(b), "frase sint") {
				mu.Lock()
				cossos[q.URL.Path]++
				mu.Unlock()
			}
		}
		mux.ServeHTTP(w, q)
	}))
	a.origen = "http://" + srv.Listener.Addr().String()
	srv.Start()
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "python3", "../../web/xen/alta_e2e.py", srv.URL)
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("browser: %v\n%s", err, o)
	}

	mu.Lock()
	defer mu.Unlock()
	for _, u := range urls {
		if strings.Contains(u, "frase") || strings.Contains(u, "sint") {
			t.Fatalf("a password reached the server in an address or a header: %.120s", u)
		}
	}
	for cami := range cossos {
		if cami != "/api/alta/codi" {
			t.Fatalf("a password was sent to %s", cami)
		}
	}
	if cossos["/api/alta/codi"] == 0 {
		t.Fatal("no password was seen: the check above proves nothing")
	}
	ids, _ := comptes.Ids()
	if len(ids) != 2 {
		t.Fatalf("%d accounts", len(ids))
	}
	for _, id := range ids {
		if c, _ := comptes.Llegeix(id); !identitat.PlacaAlta(c.Placa) || c.Avis != "0.2" {
			t.Fatalf("account with place %q and notice %q", c.Placa, c.Avis)
		}
	}
}
