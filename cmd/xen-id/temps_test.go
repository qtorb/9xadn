//go:build !js

package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"testing"
	"time"
)

// S6 of the independent review and BUILDER214 (CTO review of PR 181): the
// three routes that take an address from anyone answer in a fixed least
// time, with an account or without. SYNTHETIC addresses.

func TestTempsMinim(t *testing.T) {
	// The server runs with the least times; they are the ones of the note.
	a := novaAPI(nil, origenProva, log.New(io.Discard, "", 0), true)
	if a.minim["/api/entrada"] != time.Second || a.minim["/api/restabliment"] != 500*time.Millisecond || a.minim["/api/recuperacio"] != 500*time.Millisecond ||
		a.minim["/api/alta"] != 500*time.Millisecond || a.minim["/api/alta/codi"] != time.Second || len(a.minim) != 5 {
		t.Fatalf("least times of the server: %v", a.minim)
	}
	b := nouBanc(t)
	const minim = 300 * time.Millisecond
	b.a.minim = map[string]time.Duration{"/api/entrada": minim, "/api/restabliment": minim, "/api/recuperacio": minim}
	// What each request was made to wait, as the server asked for it.
	var mu sync.Mutex
	var dormit []time.Duration
	b.a.dorm = func(d time.Duration) {
		mu.Lock()
		dormit = append(dormit, d)
		mu.Unlock()
		time.Sleep(d)
	}
	des := func(ip string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set("X-Forwarded-For", ip) }
	}
	n := 0
	for i, correu := range []string{adreca, "ningu@example.org"} {
		ip := fmt.Sprintf("198.51.100.%d", 40+i)
		for _, p := range []struct{ cami, cos string }{
			{"/api/entrada", fmt.Sprintf(`{"correu":%q,"contrasenya":"no és la contrasenya"}`, correu)},
			{"/api/entrada", fmt.Sprintf(`{"correu":%q,"contrasenya":"no és la contrasenya"}`, correu)}, // inside the wait
			{"/api/restabliment", fmt.Sprintf(`{"correu":%q}`, correu)},
			{"/api/recuperacio", fmt.Sprintf(`{"correu":%q}`, correu)},
			{"/api/entrada", `{"correu":`}, // a body that cannot be read
		} {
			t0 := time.Now()
			r := b.fes("POST", p.cami, p.cos, des(ip))
			if d := time.Since(t0); d < minim {
				t.Errorf("%s for %s answered %d in %v, under the least time", p.cami, correu, r.codi, d)
			} else if d > minim+250*time.Millisecond {
				t.Errorf("%s for %s took %v: the wait was added to the work, not counted from the start", p.cami, correu, d)
			}
			n++
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(dormit) != n {
		t.Fatalf("%d waits for %d requests", len(dormit), n)
	}
	for _, d := range dormit {
		if d <= 0 || d > minim {
			t.Fatalf("a wait of %v", d)
		}
	}
	// A route outside the three is not held back.
	t0 := time.Now()
	b.fes("GET", "/api/estat", "", nil)
	if d := time.Since(t0); d >= minim {
		t.Fatalf("/api/estat took %v", d)
	}
}
