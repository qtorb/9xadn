//go:build !js

package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestVersioApp0063(t *testing.T) {
	if versioApp != "0.06.10" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.06.10 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
	o := nouEntornOrg(t)
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"versio":"0.06.10"`) {
		t.Fatalf("GET /api/estat: %d %s", code, body)
	}
}

func TestMarcaPanellV0063(t *testing.T) {
	css, err := panellNouFS.ReadFile("panell/nou/style.css")
	if err != nil {
		t.Fatal(err)
	}
	full := string(css)
	for _, cal := range []string{"--brand: #00a39a", "--brand-dark: #00756e", "--brand-hover: #00635c", "--brand-active: #005a54", "--brand-light: #e6f6f4", ".marca-9x", ".org-card"} {
		if !strings.Contains(full, cal) {
			t.Errorf("css sense %s", cal)
		}
	}
	if strings.Contains(full, "#0f766e") {
		t.Fatal("el panell nou encara usa l'accent antic")
	}
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{"marcaEnllac", "marca-9x", "'9x'", "/nou/img/", "org.startMemory", "VISTA_ORG", "shared-memory"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "innerHTML") || strings.Contains(s, "Cursor") {
		t.Fatal("innerHTML o Cursor")
	}
	svg, err := panellNouFS.ReadFile("panell/nou/favicon.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), "#00A39A") || strings.Contains(string(svg), "#0F766E") {
		t.Fatal("favicon.svg no és el 9x turquesa")
	}
}

func TestImatgesOrganismeServides(t *testing.T) {
	o := nouEntornOrg(t)
	for _, nom := range []string{"shared-memory", "integral-defense", "seo-technical-guardian", "google-ads-performance", "geo-entity-authority", "start-blank"} {
		res, err := http.Get(o.c.base + "/nou/img/" + nom + ".webp")
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || len(raw) < 1000 {
			t.Fatalf("%s: %d len=%d", nom, res.StatusCode, len(raw))
		}
		if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "image/webp") {
			t.Fatalf("%s Content-Type = %s", nom, ct)
		}
	}
}
