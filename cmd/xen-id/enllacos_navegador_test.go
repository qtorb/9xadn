//go:build !js

package main

import (
	"context"
	"encoding/base32"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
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

// rellotgeSegur is a clock the browser test moves while the server runs.
type rellotgeSegur struct {
	mu sync.Mutex
	t  int64
}

func (r *rellotgeSegur) Ara() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.t
}

func (r *rellotgeSegur) avanca(s int64) {
	r.mu.Lock()
	r.t += s
	r.mu.Unlock()
}

// TestEnllacosAlNavegador (B7, doc 33): the links of the mails of the
// account, in an emulated mobile browser, against the real API of xen-id and
// the real text of the mails. Opening a link asks nothing of the server; the
// token leaves the address bar and goes only in the body of a POST. The
// account is SYNTHETIC and the clock is moved by hand.
//
// It needs Python's playwright and a Chromium; without them it is skipped,
// unless XEN_E2E is set (CI), where it must run.
func TestEnllacosAlNavegador(t *testing.T) {
	if err := exec.Command("python3", "-c", "import playwright").Run(); err != nil {
		if os.Getenv("XEN_E2E") != "" {
			t.Fatal("XEN_E2E is set and playwright is not installed")
		}
		t.Skip("python playwright is not installed")
	}
	k, _ := caixa.Nova(make([]byte, 32))
	r := &rellotgeSegur{t: 1798761600} // 1/1/2027
	m := fitxer.Nou(t.TempDir())
	s := identitat.Nou(identitat.Ports{Comptes: memoria.Nou(), Correu: m, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, config(identitat.Config{}))
	uri, codis, err := s.Alta(adreca, pw)
	if err != nil {
		t.Fatal(err)
	}
	a := &api{s: s, ara: func() time.Time { return time.Unix(r.Ara(), 0) }, ips: map[string]*comptador{}, log: log.New(io.Discard, "", 0), minim: map[string]time.Duration{}}

	mux := http.NewServeMux()
	for path, f := range map[string][2]string{
		"/{$}":               {"xen/index.html", "text/html; charset=utf-8"},
		"/xen.css":           {"xen/xen.css", "text/css; charset=utf-8"},
		"/organisme.css":     {"xen/organisme.css", "text/css; charset=utf-8"},
		"/organisme.js":      {"xen/organisme.js", "text/javascript; charset=utf-8"},
		"/inter-tight.woff2": {"xen/inter-tight.woff2", "font/woff2"},
		"/xen.js":            {"xen/xen.js", "text/javascript; charset=utf-8"},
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
	mux.HandleFunc("GET /api/xen/avui", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"versio":1,"estat":"res","data":"2027-01-01","agenda":{"mirat":[],"no_mirat":[]}}`)
	})
	api := a.Handler()
	mux.Handle("/api/", api)

	var origen string
	// What the script asks of the test: the link of the last mail of a kind,
	// a TOTP code never used before, and time.
	mux.HandleFunc("GET /prova/enllac", func(w http.ResponseWriter, q *http.Request) {
		ms, err := m.Tots()
		if err != nil {
			t.Error(err)
		}
		for i := len(ms) - 1; i >= 0; i-- {
			if ms[i].Plantilla != q.FormValue("plantilla") {
				continue
			}
			_, text, err := smtp.Redacta(ms[i], origen)
			if err != nil {
				t.Error(err)
			}
			io.WriteString(w, regexp.MustCompile(regexp.QuoteMeta(origen)+`/#`+q.FormValue("tipus")+`=\S+`).FindString(text))
			return
		}
	})
	mux.HandleFunc("GET /prova/totp", func(w http.ResponseWriter, q *http.Request) {
		r.avanca(30)
		sec, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(q.FormValue("secret"))
		if err != nil {
			t.Error(err)
		}
		io.WriteString(w, codiTOTP(sec, r.Ara()))
	})
	mux.HandleFunc("GET /prova/avanca", func(w http.ResponseWriter, q *http.Request) {
		n, _ := strconv.ParseInt(q.FormValue("segons"), 10, 64)
		r.avanca(n)
		if err := s.Avisos(); err != nil {
			t.Error(err)
		}
	})

	// The token goes to the server only in the body of a POST.
	var mu sync.Mutex
	var urls []string
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		mu.Lock()
		urls = append(urls, fmt.Sprint(q.URL, q.Header))
		mu.Unlock()
		mux.ServeHTTP(w, q)
	}))
	// Known before the first request: the handlers read it.
	origen = "http://" + srv.Listener.Addr().String()
	a.origen = origen
	srv.Start()
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	secret := regexp.MustCompile(`secret=([A-Z2-7]+)`).FindStringSubmatch(uri)[1]
	cmd := exec.CommandContext(ctx, "python3", "../../web/xen/enllacos_e2e.py", srv.URL, adreca, pw, secret, codis[0], codis[1])
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("browser: %v\n%s", err, o)
	}

	ms, err := m.Tots()
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	n := 0
	for _, x := range ms {
		for _, v := range []string{"testimoni", "atura", "confirma"} {
			tok := x.Vars[v]
			if tok == "" {
				continue
			}
			n++
			for _, u := range urls {
				if strings.Contains(u, tok) {
					t.Fatalf("the token of %s reached the server in an address or a header", x.Plantilla)
				}
			}
		}
	}
	if n < 5 {
		t.Fatalf("only %d tokens were sent by mail", n)
	}
}
