//go:build !js

package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

// FuzzPeticions sends arbitrary bodies to every POST route: the server
// answers, never panics, and never answers 500 (doc 21 §1.6, C2).
func FuzzPeticions(f *testing.F) {
	for _, s := range []string{`{}`, `{"correu":"a@b.c","contrasenya":"x"}`, `{"testimoni":"` + strings.Repeat("A", 43) + `"}`, `[]`, `null`, `{"codi":1}`, "\x00", `{"Correu":"a@b.c","correu":"x@y.z"}`} {
		f.Add(0, s)
	}
	k, _ := caixa.Nova(make([]byte, 32))
	r := &rellotgeProva{1798761600}
	s := identitat.Nou(identitat.Ports{Comptes: memoria.Nou(), Correu: fitxer.Nou(f.TempDir()), Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, identitat.Config{UnSolCompte: true})
	if _, _, err := s.Alta(adreca, pw); err != nil {
		f.Fatal(err)
	}
	a := &api{s: s, origen: origenProva, ara: func() time.Time { return time.Unix(r.t, 0) }, ips: map[string]*comptador{}, log: log.New(io.Discard, "", 0)}
	h := a.Handler()
	var post []string
	for _, rt := range rutes {
		if rt.metode == "POST" {
			post = append(post, rt.cami)
		}
	}
	f.Fuzz(func(t *testing.T, i int, cos string) {
		r.t += 61 // a new minute: the per-IP limit does not hide the handlers
		cami := post[(i%len(post)+len(post))%len(post)]
		req := httptest.NewRequest("POST", cami, strings.NewReader(cos))
		req.Header.Set("Origin", origenProva)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: galeta, Value: "x"})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code >= 500 {
			t.Fatalf("%s %q: %d %s", cami, cos, w.Code, w.Body.String())
		}
	})
}
