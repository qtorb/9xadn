package main

import (
	"net/http"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

// POST /api/exportacio: what xen-api asks before it gives the organism.
func TestExportacioAPI(t *testing.T) {
	b := nouBanc(t)
	c := b.entra()
	if r := b.fes("POST", "/api/exportacio", `{}`, nil); r.codi != 401 {
		t.Fatalf("no session: %+v", r)
	}
	if r := b.fes("GET", "/api/exportacio", "", amb(c)); r.codi != 405 {
		t.Fatalf("GET: %+v", r)
	}
	if r := b.fes("POST", "/api/exportacio", `{}`, func(q *http.Request) { q.AddCookie(c); q.Header.Set("Origin", "https://altre.example") }); r.codi != 403 {
		t.Fatalf("another origin: %+v", r)
	}
	if r := b.fes("POST", "/api/exportacio", `{"compte":"x"}`, amb(c)); r.codi != 400 {
		t.Fatalf("a body with fields: %+v", r)
	}
	for i := range identitat.ExportacionsHora {
		if r := b.fes("POST", "/api/exportacio", `{}`, amb(c)); r.codi != 200 {
			t.Fatalf("download %d: %+v", i+1, r)
		}
	}
	r := b.fes("POST", "/api/exportacio", `{}`, amb(c))
	if r.codi != 429 || r.cos["error"] != "espera" || r.capc.Get("Retry-After") != "3600" {
		t.Fatalf("over the limit: %+v", r)
	}
	b.r.t += 1800
	if r := b.fes("POST", "/api/exportacio", `{}`, amb(c)); r.codi != 429 || r.capc.Get("Retry-After") != "1800" {
		t.Fatalf("half an hour later: %+v", r)
	}
	// The log of the person shows them.
	reg := b.fes("GET", "/api/registre", "", amb(c))
	if reg.codi != 200 {
		t.Fatalf("registre: %+v", reg)
	}
}
