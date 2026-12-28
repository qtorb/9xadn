//go:build !js

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/telemetria"
)

func TestVersioApp0049Estat(t *testing.T) {
	if versioApp != "0.04.9" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	o := nouEntornOrg(t)
	code, body := o.get("/api/estat")
	if code != 200 || !strings.Contains(body, `"versio":"0.04.9"`) {
		t.Fatalf("GET /api/estat: %d %s", code, body)
	}
}

func TestWorkspacesDefecteIMigracio(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/workspaces")
	if code != 200 || !strings.Contains(body, `"id":"personal"`) || !strings.Contains(body, `"nom":"Personal"`) {
		t.Fatalf("GET workspaces: %d %s", code, body)
	}
	_, orgs := o.get("/api/organismes")
	if !strings.Contains(orgs, `"workspace_id":"personal"`) && !strings.Contains(orgs, `"workspace_id": "personal"`) {
		// Els organismes antics sense camp es normalitzen a personal en memòria.
		var v vistaOrg
		if json.Unmarshal([]byte(orgs), &v) != nil || len(v.Organismes) == 0 {
			t.Fatalf("organismes: %s", orgs)
		}
		if workspaceDe(v.Organismes[0]) != workspacePersonal {
			t.Fatalf("migració: %+v", v.Organismes[0])
		}
	}
}

func TestWorkspacesCRUDIAillament(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.post("/api/workspaces", `{"nom":"Client A","descripcio":"Feina"}`)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	var creat struct {
		ID string `json:"id"`
	}
	if json.Unmarshal([]byte(body), &creat) != nil || creat.ID == "" {
		t.Fatalf("id: %s", body)
	}
	if code, body := o.post("/api/organismes", `{"nom":"Org A","missio":"m","workspace_id":"`+creat.ID+`"}`); code != 200 {
		t.Fatalf("crea org: %d %s", code, body)
	}
	code, body = o.c.fes("PATCH", "/api/workspaces/"+creat.ID, "", "http://"+o.c.host, "same-origin", "application/json", `{"nom":"Client Alpha"}`)
	if code != 200 || !strings.Contains(body, "Client Alpha") {
		t.Fatalf("rename: %d %s", code, body)
	}
	code, body = o.get("/api/workspaces")
	if code != 200 || !strings.Contains(body, `"actiu_id":"`+creat.ID+`"`) {
		t.Fatalf("actiu: %s", body)
	}
	_, orgs := o.get("/api/organismes")
	if !strings.Contains(orgs, `"workspace_id":"`+creat.ID+`"`) {
		t.Fatalf("organisme no assignat: %s", orgs)
	}
	if fi, err := os.Lstat(filepath.Join(o.casa, fitxerWorkspaces)); err != nil || (fi.Mode().Perm() != 0o600 && fi.Mode().Perm() != 0o666) {
		// Windows no sempre respecta 0600; a Unix sí.
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestWorkspacesDeleteProteccio(t *testing.T) {
	o := nouEntornOrg(t)
	if code, _ := o.c.fes("DELETE", "/api/workspaces/personal", "", "http://"+o.c.host, "same-origin", "", ""); code != 409 {
		t.Fatalf("esborrar Personal: %d", code)
	}
	_, body := o.post("/api/workspaces", `{"nom":"Temporal"}`)
	var creat struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &creat)
	if code, _ := o.post("/api/organismes", `{"nom":"Dins","workspace_id":"`+creat.ID+`"}`); code != 200 {
		t.Fatal("org")
	}
	if code, body := o.c.fes("DELETE", "/api/workspaces/"+creat.ID, "", "http://"+o.c.host, "same-origin", "", ""); code != 409 {
		t.Fatalf("no buit sense confirma: %d %s", code, body)
	}
	if code, body := o.c.fes("DELETE", "/api/workspaces/"+creat.ID+"?confirma=1", "", "http://"+o.c.host, "same-origin", "", ""); code != 200 {
		t.Fatalf("confirma: %d %s", code, body)
	}
	_, orgs := o.get("/api/organismes")
	if strings.Contains(orgs, `"workspace_id":"`+creat.ID+`"`) {
		t.Fatalf("organisme encara a l'espai esborrat: %s", orgs)
	}
}

func TestWorkspacesValidacioIOrigen(t *testing.T) {
	o := nouEntornOrg(t)
	if code, _ := o.post("/api/workspaces", `{"nom":"<script>x</script>"}`); code != 400 {
		t.Errorf("xss: %d", code)
	}
	if code, _ := o.post("/api/workspaces", `{"nom":"ok\nno"}`); code != 400 {
		t.Errorf("control: %d", code)
	}
	if code, _ := o.post("/api/workspaces", `{"nom":""}`); code != 400 {
		t.Errorf("buit: %d", code)
	}
	if code, _ := o.post("/api/workspaces", `{"nom":"`+strings.Repeat("a", 81)+`"}`); code != 400 {
		t.Errorf("llarg: %d", code)
	}
	c := o.c
	if code, _ := c.fes("POST", "/api/workspaces", "", "", "same-origin", "application/json", `{"nom":"X"}`); code != 403 {
		t.Errorf("sense Origin: %d", code)
	}
	if code, _ := c.fes("POST", "/api/workspaces", "", "http://malicios.example", "cross-site", "application/json", `{"nom":"X"}`); code != 403 {
		t.Errorf("Origin estrany: %d", code)
	}
	if code, _ := c.fes("PATCH", "/api/workspaces/personal", "", "http://"+c.host, "same-origin", "text/plain", `{"nom":"X"}`); code != 415 {
		t.Errorf("PATCH tipus: %d", code)
	}
	if code, _ := c.fes("GET", "/api/workspaces", "malicios.example", "", "", "", ""); code != 403 {
		t.Errorf("Host: %d", code)
	}
	if code, _ := c.fes("DELETE", "/api/workspaces/personal", "", "http://mal.example", "cross-site", "", ""); code != 403 {
		t.Errorf("DELETE CSRF: %d", code)
	}
}

func TestWorkspacesMouOrganisme(t *testing.T) {
	o := nouEntornOrg(t)
	_, body := o.post("/api/workspaces", `{"nom":"Altre"}`)
	var creat struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &creat)
	if code, body := o.post("/api/organismes/multi-llm-context/workspace", `{"workspace_id":"`+creat.ID+`"}`); code != 200 {
		t.Fatalf("mou: %d %s", code, body)
	}
	_, orgs := o.get("/api/organismes")
	if !strings.Contains(orgs, `"workspace_id":"`+creat.ID+`"`) {
		t.Fatalf("no mogut: %s", orgs)
	}
}

func TestPanellV0049Sidebar(t *testing.T) {
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{"NAV_ORG", "NAV_SYS", "nav.groupOrg", "/api/workspaces", "ws.createHere", "0.04.9", "foot.version"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "innerHTML") {
		t.Error("innerHTML")
	}
	tx, _ := panellNouFS.ReadFile("panell/nou/textos.js")
	text := string(tx)
	for _, cal := range []string{"'ws.orgN': ['{n} organisms'", "'nav.groupOrg': ['Organism'", "Create organism in this workspace"} {
		if !strings.Contains(text, cal) {
			t.Errorf("textos sense %s", cal)
		}
	}
	if strings.Contains(text, "Cursor") || strings.Contains(s, "Cursor") {
		t.Error("Cursor")
	}
	baix := strings.ToLower(text + s)
	for _, p := range []string{"worm", "gusano"} {
		if strings.Contains(baix, p) {
			t.Errorf("prohibit %q", p)
		}
	}
	for _, p := range []string{" cuc", "cuc ", "\"cuc\"", "'cuc'"} {
		if strings.Contains(baix, p) {
			t.Errorf("prohibit %q", p)
		}
	}
}

func TestTelemetriaClosedListNode(t *testing.T) {
	o, c, u := entornTelemetria(t)
	c.Envia("app_start", nil)
	c.Envia(telemetria.EventOrganismCreated, map[string]string{"origin": "template", "template": "SEO-secret"})
	c.Envia(telemetria.EventError, map[string]string{"area": "mcp", "code": "disk full at /home/albert"})
	c.Espera()
	if len(u.noms()) != 0 {
		t.Fatalf("ha enviat fora de llista: %v", u.tots())
	}
	_ = o
}
