//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestVersioApp0064(t *testing.T) {
	if versioApp != "0.06.12" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.06.12 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
	o := nouEntornOrg(t)
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"versio":"0.06.12"`) {
		t.Fatalf("GET /api/estat: %d %s", code, body)
	}
}

func TestPanellV0064ReplicaXifrada(t *testing.T) {
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{"set.replicaE2E", "set.replicaLegacy", "avis_legacy"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "innerHTML") || strings.Contains(s, "Cursor") {
		t.Fatal("innerHTML o Cursor")
	}
	tx, err := panellNouFS.ReadFile("panell/nou/i18n.js")
	if err != nil {
		t.Fatal(err)
	}
	text := string(tx)
	for _, cal := range []string{
		"Replication is end-to-end encrypted between your paired computers; the sync service only sees encrypted files.",
		"La rèplica és xifrada d’extrem a extrem entre els teus ordinadors emparellats; el servei de sincronització només veu fitxers xifrats.",
		"La réplica está cifrada de extremo a extremo entre tus ordenadores emparejados; el servicio de sincronización solo ve archivos cifrados.",
		"The other computer must update to v0.06.4 to keep replicating.",
	} {
		if !strings.Contains(text, cal) {
			t.Errorf("i18n sense %q", cal)
		}
	}
	baix := strings.ToLower(text)
	for _, p := range []string{"cursor", "open source", "worm", "gusano", "personal ai agents"} {
		if strings.Contains(baix, p) {
			t.Errorf("text prohibit %q", p)
		}
	}
	if strings.Contains(baix, " cuc") || strings.Contains(baix, "cuc ") {
		t.Error("text prohibit cuc")
	}
}
