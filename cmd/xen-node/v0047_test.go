//go:build !js

package main

import (
	"strings"
	"testing"
)

func TestPlantillaDefensaV0047(t *testing.T) {
	for _, idioma := range []string{"en", "ca", "es"} {
		f, err := llegeixPlantillaV0044(plantillaDefensa, idioma)
		if err != nil {
			t.Fatalf("%s: %v", idioma, err)
		}
		if f.Organism.Execucio == nil || f.Organism.Execucio.Exploracio == nil {
			t.Fatalf("%s: falta exploracio", idioma)
		}
		if f.Organism.Execucio.Exploracio.Activa {
			t.Fatalf("%s: exploracio havia de venir apagada", idioma)
		}
		tipus := map[string]bool{}
		for _, c := range f.Organism.Execucio.Comprovacions {
			tipus[c.Tipus] = true
		}
		if !tipus[tipusWifiPosture] || !tipus[tipusWebLaunchAudit] {
			t.Fatalf("%s: falten sensors %v", idioma, tipus)
		}
		blob := f.Organism.Missio
		for _, r := range f.Organism.ReglesHumanes {
			blob += r.Regla
		}
		baix := strings.ToLower(blob)
		for _, p := range []string{"worm", "gusano", " cuc"} {
			if strings.Contains(baix, p) {
				t.Errorf("%s text prohibit %q", idioma, p)
			}
		}
	}
}

func TestPanellV0047Textos(t *testing.T) {
	raw, err := panellNouFS.ReadFile("panell/nou/textos.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, k := range []string{"set.explore", "set.replica", "ob.def", "Grok Build"} {
		if k == "Grok Build" {
			app, _ := panellNouFS.ReadFile("panell/nou/app.js")
			if !strings.Contains(string(app), "Grok Build") {
				t.Fatal("el panell ha de dir Grok Build")
			}
			continue
		}
		if !strings.Contains(s, k) {
			t.Errorf("falta %s", k)
		}
	}
	if strings.Contains(s, "Cursor") {
		t.Error("textos no poden dir Cursor")
	}
}

func TestExecucioWifiSenseDomini(t *testing.T) {
	e := &execucioOrganisme{
		Versio: 1,
		Comprovacions: []comprovacioExecucio{
			{ID: "wifi-local", Tipus: tipusWifiPosture, DesaEvidencia: true},
		},
	}
	if !execucioValida(e) {
		t.Fatal("wifi_posture sense domini havia de ser vàlid")
	}
	e.Comprovacions[0].Tipus = tipusWebLaunchAudit
	e.Comprovacions[0].URL = "https://example.com/"
	if execucioValida(e) {
		t.Fatal("web_launch_audit sense domini havia de fallar")
	}
}
