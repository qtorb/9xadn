//go:build !js

package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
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
	"github.com/qtorb/9xadn/adapter/correu/smtp"
	"github.com/qtorb/9xadn/identitat"
	"github.com/qtorb/9xadn/web"
)

// TestAltaAlNavegador (doc 53): the short sign-up, the sign-in with a code
// of the mail and a new password from its link, in an emulated mobile
// browser and in a desktop one, against the real API of xen-id. Two places:
// the third visitor sees that there are none, and with the switch closed
// nobody is asked anything. The password goes only in the body of the
// requests that need it. SYNTHETIC data.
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
		"/{$}":               {"xen/index.html", "text/html; charset=utf-8"},
		"/xen.css":           {"xen/xen.css", "text/css; charset=utf-8"},
		"/organisme.css":     {"xen/organisme.css", "text/css; charset=utf-8"},
		"/organisme.js":      {"xen/organisme.js", "text/javascript; charset=utf-8"},
		"/inter-tight.woff2": {"xen/inter-tight.woff2", "font/woff2"},
		"/xen.js":            {"xen/xen.js", "text/javascript; charset=utf-8"},
		"/beta":              {"xen/beta.html", "text/html; charset=utf-8"},
		"/beta.css":          {"xen/beta.css", "text/css; charset=utf-8"},
		"/beta.js":           {"xen/beta.js", "text/javascript; charset=utf-8"},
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
	mux.HandleFunc("GET /api/xen/avui", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"versio":1,"estat":"res","data":"2027-01-01","agenda":{"mirat":[],"no_mirat":[]}}`)
	})
	mux.Handle("/api/", a.Handler())

	// What the script asks of the test: the code and the link of the last mail
	// of a kind, a minute on the clock, the switch, and how many accounts there are.
	mux.HandleFunc("GET /prova/codi", func(w http.ResponseWriter, q *http.Request) {
		plantilla := q.FormValue("plantilla")
		if plantilla == "" {
			plantilla = "alta_codi"
		}
		ms, _ := m.Tots()
		for i := len(ms) - 1; i >= 0; i-- {
			if ms[i].Plantilla == plantilla && ms[i].A == q.FormValue("correu") {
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
	mux.HandleFunc("GET /prova/enllac", func(w http.ResponseWriter, q *http.Request) {
		ms, _ := m.Tots()
		for i := len(ms) - 1; i >= 0; i-- {
			if ms[i].Plantilla != q.FormValue("plantilla") {
				continue
			}
			_, text, err := smtp.Redacta(ms[i], a.origen)
			if err != nil {
				t.Error(err)
			}
			io.WriteString(w, regexp.MustCompile(regexp.QuoteMeta(a.origen)+`/#`+q.FormValue("tipus")+`=\S+`).FindString(text))
			return
		}
	})
	mux.HandleFunc("GET /prova/avanca", func(http.ResponseWriter, *http.Request) { r.avanca(60) })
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
		if cami != "/api/alta/codi" && cami != "/api/entrada" && cami != "/api/restabliment/fi" {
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
		if c, _ := comptes.Llegeix(id); !identitat.PlacaAlta(c.Placa) || c.Avis != "politica-0.5" || c.TOTP != nil {
			t.Fatalf("account with place %q and notice %q", c.Placa, c.Avis)
		}
	}
}
