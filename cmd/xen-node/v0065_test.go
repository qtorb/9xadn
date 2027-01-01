//go:build !js

package main

// v0.06.5: nom localitzat de «Memoria compartida», una fila per dispositiu a
// Réplica i text llegible dels canvis pendents de la rèplica.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersioApp0065(t *testing.T) {
	if versioApp != "0.06.10" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.06.10 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
}

func nomsEsperatsMemoriaCompartida() map[string]string {
	return map[string]string{"en": "Shared memory", "ca": "Memòria compartida", "es": "Memoria compartida"}
}

func TestV0065MemoriaCompartidaNomLocalitzatOnboarding(t *testing.T) {
	for idioma, nom := range nomsEsperatsMemoriaCompartida() {
		o := nouEntornOrg(t)
		body, _ := json.Marshal(map[string]any{"accio": "crea", "plantilla": "multi-llm-context", "idioma": idioma, "sense_web": true})
		if code, resp := o.post("/api/onboarding", string(body)); code != 200 {
			t.Fatalf("%s: crea: %d %s", idioma, code, resp)
		}
		reg, err := o.n.carregaOrganismes()
		if err != nil || len(reg.Organismes) != 1 {
			t.Fatalf("%s: registre: %+v %v", idioma, reg, err)
		}
		got := reg.Organismes[0]
		if got.Nom != nom {
			t.Errorf("%s: nom = %q, volia %q", idioma, got.Nom, nom)
		}
		if got.ID != "multi-llm-context" || got.PlantillaOrigen != "multi-llm-context" {
			t.Errorf("%s: id = %q origen = %q; l'identificador no ha de dependre de l'idioma", idioma, got.ID, got.PlantillaOrigen)
		}
	}
}

func TestV0065MemoriaCompartidaNomLocalitzatNouOrganisme(t *testing.T) {
	for idioma, nom := range nomsEsperatsMemoriaCompartida() {
		o := nouEntornOrg(t)
		// Primer un organisme qualsevol, perquè el registre ja existeixi.
		if code, resp := o.post("/api/organismes", `{"plantilla_id":"google-ads-performance","idioma":"en"}`); code != 200 {
			t.Fatalf("%s: prepara: %d %s", idioma, code, resp)
		}
		body, _ := json.Marshal(map[string]any{"plantilla_id": "multi-llm-context", "idioma": idioma})
		code, resp := o.post("/api/organismes", string(body))
		if code != 200 {
			t.Fatalf("%s: crea: %d %s", idioma, code, resp)
		}
		reg, err := o.n.carregaOrganismes()
		if err != nil {
			t.Fatal(err)
		}
		trobat := false
		for _, org := range reg.Organismes {
			if org.PlantillaOrigen != "multi-llm-context" {
				continue
			}
			trobat = true
			if org.Nom != nom {
				t.Errorf("%s: nom = %q, volia %q", idioma, org.Nom, nom)
			}
			if org.ID != "multi-llm-context" {
				t.Errorf("%s: id = %q", idioma, org.ID)
			}
		}
		if !trobat {
			t.Fatalf("%s: no s'ha creat l'organisme: %s", idioma, resp)
		}
	}
}

// Les altres plantilles ja porten el nom en l'idioma triat.
func TestV0065AltresPlantillesNomLocalitzat(t *testing.T) {
	for _, plantilla := range []string{"integral-defense", "seo-technical-guardian", "geo-entity-authority", "google-ads-performance"} {
		noms := map[string]string{}
		for _, idioma := range []string{"en", "ca", "es"} {
			f, err := plantillaAmbDomini(plantilla, idioma, "", true)
			if err != nil {
				t.Fatalf("%s %s: %v", plantilla, idioma, err)
			}
			if strings.TrimSpace(f.Organism.Nom) == "" {
				t.Errorf("%s %s: nom buit", plantilla, idioma)
			}
			noms[idioma] = f.Organism.Nom
		}
		if plantilla != "integral-defense" && noms["en"] == noms["ca"] {
			t.Errorf("%s: el nom en català és igual que en anglès: %q", plantilla, noms["ca"])
		}
		if plantilla != "integral-defense" && noms["en"] == noms["es"] {
			t.Errorf("%s: el nom en castellà és igual que en anglès: %q", plantilla, noms["es"])
		}
	}
	for idioma, nom := range map[string]string{"en": "Integral Defense", "ca": "Defensa integral", "es": "Defensa integral"} {
		f, err := plantillaAmbDomini("integral-defense", idioma, "", true)
		if err != nil || f.Organism.Nom != nom {
			t.Errorf("integral-defense %s: %+v %v", idioma, f, err)
		}
	}
}

func TestV0065ReplicaUnaFilaPerDispositiu(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	jo, err := o.n.carregaIdentitatDispositiu()
	if err != nil {
		t.Fatal(err)
	}
	peer := nouPeerProva(t, "bbbbbbbb-cccc-4ddd-8eee-ffffffffffff")
	peer.autoritza(t, o.n, "")
	// Carpetes a la carpeta compartida: la pròpia, la de l'altre ordinador i
	// una d'un ordinador encara no autoritzat.
	for _, id := range []string{jo.DeviceID, peer.ID, "cccccccc-dddd-4eee-8fff-000000000000"} {
		if err := os.MkdirAll(filepath.Join(syncDir, carpetaReplica, id), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// Entrada duplicada del mateix dispositiu al fitxer de configuració.
	cfg, err := o.n.carregaConfigReplica()
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range cfg.DispositiusAutoritzats {
		if d.DeviceID == peer.ID {
			cfg.DispositiusAutoritzats = append(cfg.DispositiusAutoritzats, d)
		}
	}
	if err := o.n.desaConfigReplica(cfg); err != nil {
		t.Fatal(err)
	}
	vistos := o.n.llistaDispositiusVistos()
	compta := map[string]int{}
	for _, d := range vistos {
		compta[d.DeviceID]++
		if d.DeviceID == jo.DeviceID {
			t.Errorf("aquest ordinador no ha de sortir a la llista: %+v", d)
		}
	}
	if compta[peer.ID] != 1 {
		t.Errorf("l'ordinador aparellat surt %d cops: %+v", compta[peer.ID], vistos)
	}
	if compta["cccccccc-dddd-4eee-8fff-000000000000"] != 1 {
		t.Errorf("l'ordinador vist i no autoritzat surt %d cops: %+v", compta["cccccccc-dddd-4eee-8fff-000000000000"], vistos)
	}
	if len(vistos) != 2 {
		t.Errorf("llista = %+v", vistos)
	}
	code, body := o.get("/api/replica")
	if code != 200 {
		t.Fatalf("GET /api/replica: %d", code)
	}
	var v struct {
		Vistos []dispositiuAutoritzat `json:"dispositius_vistos"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	for _, d := range v.Vistos {
		if d.DeviceID == jo.DeviceID {
			t.Errorf("GET /api/replica llista aquest ordinador: %s", body)
		}
	}
	if len(v.Vistos) != 2 {
		t.Errorf("GET /api/replica dispositius_vistos = %+v", v.Vistos)
	}
	// La configuració no canvia: aquest ordinador continua autoritzat per a ell mateix.
	cfg, _ = o.n.carregaConfigReplica()
	propi := false
	for _, d := range cfg.DispositiusAutoritzats {
		if d.DeviceID == jo.DeviceID && d.Autoritzat {
			propi = true
		}
	}
	if !propi {
		t.Error("la llista no pot treure aquest ordinador de la configuració")
	}
}

func TestV0065ConflictePortaElTextDeLaRegla(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	reg, _ := o.n.carregaOrganismes()
	loc := trobaOrganisme(reg, reg.ActiuID)
	peer := nouPeerProva(t, "bbbbbbbb-cccc-4ddd-8eee-ffffffffffff")
	peer.autoritza(t, o.n, "pc-b")
	nova := "Respon sempre en català, si us plau."
	regles := append([]reglaHumana{}, loc.ReglesHumanes...)
	regles = append(regles, reglaHumana{ID: "rh-ba75e3329fcd", Regla: nova, ActualitzatEl: "2026-12-29T00:00:00Z"})
	pay := payloadReplica{Organismes: []organismeReplica{{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl,
		ReglesHumanes: regles,
	}}}
	rawPay, _ := json.Marshal(pay)
	desaSnapXifrat(t, peer, o.n, syncDir, instantaniaReplica{Versio: 1, DeviceID: peer.ID, DeviceName: "pc-b", Revisio: 2, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay})
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 1 {
		t.Fatalf("import: %d %v", n, err)
	}
	_, body := o.get("/api/replica")
	var v struct {
		Conflictes []conflicteReplica `json:"conflictes"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Conflictes) != 1 || v.Conflictes[0].Remot != nova || v.Conflictes[0].Clau != "rh-ba75e3329fcd" {
		t.Fatalf("conflictes = %+v", v.Conflictes)
	}
	app, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(app)
	for _, cal := range []string{"function textConflicteReplica(c)", "textConflicteReplica(c)", "function dispositiusReplica()"} {
		if !strings.Contains(s, cal) {
			t.Errorf("app.js sense %s", cal)
		}
	}
	if strings.Contains(s, "$"+"{c.mena}: $"+"{c.clau}") {
		t.Error("el conflicte encara es mostra amb l'identificador")
	}
	if strings.Contains(s, "innerHTML") {
		t.Error("innerHTML")
	}
}
