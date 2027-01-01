//go:build !js

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCreaOrganismePlantillaAmbNomPersonalitzat(t *testing.T) {
	o := nouEntornOrg(t)
	// Crea primer organisme en blanc sense nom -> "Personal"
	code, body := o.post("/api/organismes", `{"plantilla_id":"personal","idioma":"ca"}`)
	if code != 200 {
		t.Fatalf("primer personal: %d %s", code, body)
	}
	// Crea segon organisme en blanc amb nom propi -> "Preparacionisme digital"
	code, body = o.post("/api/organismes", `{"plantilla_id":"personal","idioma":"ca","nom":"Preparacionisme digital"}`)
	if code != 200 {
		t.Fatalf("personal amb nom: %d %s", code, body)
	}
	var res struct {
		ID         string      `json:"id"`
		ActiuID    string      `json:"actiu_id"`
		Organismes []organisme `json:"organismes"`
	}
	if err := json.Unmarshal([]byte(body), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if res.ID != "preparacionisme-digital" || res.ActiuID != "preparacionisme-digital" {
		t.Fatalf("id=%q actiu=%q", res.ID, res.ActiuID)
	}
	trobat := false
	for _, org := range res.Organismes {
		if org.ID == "preparacionisme-digital" && org.Nom == "Preparacionisme digital" {
			trobat = true
		}
	}
	if !trobat {
		t.Fatalf("no s'ha desat el nom personalitzat: %+v", res.Organismes)
	}

	// Crea un tercer organisme en blanc sense nom -> s'ha de desambiguar a "Personal 2"
	code, body = o.post("/api/organismes", `{"plantilla_id":"personal","idioma":"ca"}`)
	if code != 200 {
		t.Fatalf("segon personal sense nom: %d %s", code, body)
	}
	if !strings.Contains(body, `"nom":"Personal 2"`) {
		t.Fatalf("esperava Personal 2 sense col·lisió de nom: %s", body)
	}

	// Crea un organisme des d'una plantilla guiada (integral-defense) amb nom i missió propis
	code, body = o.post("/api/organismes", `{"plantilla_id":"integral-defense","idioma":"ca","nom":"Blindatge casa","missio":"Revisar xarxa i dispositius"}`)
	if code != 200 {
		t.Fatalf("integral-defense amb nom: %d %s", code, body)
	}
	if !strings.Contains(body, `"id":"blindatge-casa"`) || !strings.Contains(body, `"nom":"Blindatge casa"`) || !strings.Contains(body, `"plantilla_origen":"integral-defense"`) {
		t.Fatalf("integral-defense personalitzat inesperat: %s", body)
	}

	// Rebutja secrets al nom
	code, body = o.post("/api/organismes", `{"plantilla_id":"personal","idioma":"ca","nom":"ghp_1234567890abcdefghijklmnop"}`)
	if code != 400 || !strings.Contains(body, `"codi":"secret_detectat"`) {
		t.Fatalf("esperava secret_detectat: %d %s", code, body)
	}

	// Rebutja nom massa llarg (> 80 runes)
	llarg := strings.Repeat("a", 85)
	code, body = o.post("/api/organismes", `{"plantilla_id":"personal","idioma":"ca","nom":"`+llarg+`"}`)
	if code != 400 {
		t.Fatalf("esperava 400 per nom llarg: %d %s", code, body)
	}
}

func TestPanellNouOrganismeCampNom(t *testing.T) {
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{"e-org-nom", "org.nameLabel", "org.namePh", "creaNom"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "innerHTML") || strings.Contains(s, "Cursor") {
		t.Fatal("app.js no pot contenir innerHTML ni Cursor")
	}
}
