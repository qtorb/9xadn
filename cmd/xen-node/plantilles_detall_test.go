//go:build !js

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPlantillesDetall(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/plantilles/detall?idioma=ca")
	if code != 200 {
		t.Fatalf("detall: %d %s", code, body)
	}
	var res struct {
		Plantilles []detallPlantilla `json:"plantilles"`
	}
	if err := json.Unmarshal([]byte(body), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Plantilles) != 7 {
		t.Fatalf("calen 7 plantilles, n'hi ha %d", len(res.Plantilles))
	}
	byID := map[string]detallPlantilla{}
	for _, d := range res.Plantilles {
		byID[d.ID] = d
	}
	if len(byID["integral-defense"].Regles) != 8 || len(byID["integral-defense"].Comprovacions) != 4 {
		t.Fatalf("defensa integral: %+v", byID["integral-defense"])
	}
	if len(byID["personal"].Regles) != 1 || len(byID["multi-llm-context"].Regles) != 2 {
		t.Fatalf("personal/multi: %+v %+v", byID["personal"], byID["multi-llm-context"])
	}
	// El detall ha de coincidir amb el que es desa en crear.
	code, body = o.post("/api/organismes", `{"plantilla_id":"integral-defense","idioma":"ca","nom":"Defensa prova"}`)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	var creat struct {
		ID         string `json:"id"`
		Organismes []struct {
			ID     string        `json:"id"`
			Regles []reglaHumana `json:"regles_humanes"`
		} `json:"organismes"`
	}
	_ = json.Unmarshal([]byte(body), &creat)
	for _, org := range creat.Organismes {
		if org.ID == creat.ID && len(org.Regles) != len(byID["integral-defense"].Regles) {
			t.Fatalf("regles desades %d, detall %d", len(org.Regles), len(byID["integral-defense"].Regles))
		}
	}
	if code, _ := o.get("/api/plantilles/detall?idioma=fr"); code != 400 {
		t.Fatalf("idioma invàlid: %d", code)
	}
	if strings.Contains(body, "casa") {
		t.Fatal("el detall no ha de contenir rutes")
	}
}

func TestCreaAmbReglesTriades(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.post("/api/organismes", `{"plantilla_id":"integral-defense","idioma":"en","nom":"Only some","regles_incloses":[0,2]}`)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	var creat struct {
		ID         string `json:"id"`
		Organismes []struct {
			ID     string        `json:"id"`
			Regles []reglaHumana `json:"regles_humanes"`
		} `json:"organismes"`
	}
	if err := json.Unmarshal([]byte(body), &creat); err != nil {
		t.Fatal(err)
	}
	trobat := false
	for _, org := range creat.Organismes {
		if org.ID == creat.ID {
			trobat = true
			if len(org.Regles) != 2 {
				t.Fatalf("esperava 2 regles, n'hi ha %d", len(org.Regles))
			}
		}
	}
	if !trobat {
		t.Fatal("organisme creat no trobat")
	}
	for _, dolent := range []string{
		`{"plantilla_id":"integral-defense","idioma":"en","nom":"Bad","regles_incloses":[99]}`,
		`{"plantilla_id":"integral-defense","idioma":"en","nom":"Bad","regles_incloses":[1,1]}`,
		`{"plantilla_id":"integral-defense","idioma":"en","nom":"Bad","regles_incloses":[-1]}`,
	} {
		if code, body := o.post("/api/organismes", dolent); code != 400 {
			t.Fatalf("%s: %d %s", dolent, code, body)
		}
	}
	code, body = o.post("/api/organismes", `{"plantilla_id":"personal","idioma":"en","nom":"None","regles_incloses":[]}`)
	if code != 200 {
		t.Fatalf("cap regla: %d %s", code, body)
	}
}
