//go:build !js

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestVersioApp0049(t *testing.T) {
	if versioApp != "0.06.11" {
		t.Fatalf("versioApp = %s", versioApp)
	}
	if userAgentAudit != "9xADN/0.06.11 (+https://9xadn.com)" {
		t.Fatalf("User-Agent = %s", userAgentAudit)
	}
}

func TestPlantillesV0044CarregaISubstitucio(t *testing.T) {
	vols := map[string]int{plantillaSEO: 18, plantillaGEO: 17, plantillaAds: 20, plantillaDefensa: 6, plantillaIntegral: 8}
	for _, id := range idsPlantillaV0044 {
		for _, idioma := range []string{"en", "ca", "es"} {
			f, err := llegeixPlantillaV0044(id, idioma)
			if err != nil {
				t.Fatalf("%s %s: %v", id, idioma, err)
			}
			if len(f.Organism.ReglesHumanes) != vols[id] {
				t.Errorf("%s %s: %d regles, volia %d", id, idioma, len(f.Organism.ReglesHumanes), vols[id])
			}
			for _, r := range f.Organism.ReglesHumanes {
				blob := r.Titol + " " + r.Regla + " " + r.Excepcio
				for _, tag := range []string{"[EVIDENCE]", "[HYPOTHESIS]", "[EVIDÈNCIA]", "[HIPÒTESI]", "[EVIDENCIA]", "[HIPÓTESIS]"} {
					if strings.Contains(blob, tag) {
						t.Errorf("%s %s: regla amb etiqueta crua %s", id, idioma, tag)
					}
				}
			}
			if strings.Contains(f.Organism.Missio, "[EVIDENCE]") || strings.Contains(f.Organism.Missio, "[EVIDENCIA]") || strings.Contains(f.Organism.Missio, "[EVIDÈNCIA]") {
				t.Errorf("%s %s: missió amb etiqueta crua", id, idioma)
			}
			if f.Organism.Execucio == nil || f.Organism.Governanca == nil {
				t.Fatalf("%s %s: falta execucio o governanca", id, idioma)
			}
			amb, err := plantillaAmbDomini(id, idioma, "https://YourBrand.com/path", false)
			if err != nil {
				t.Fatalf("domini %s %s: %v", id, idioma, err)
			}
			if strings.Contains(amb.Organism.Nom, "example.com") {
				t.Errorf("nom sense substituir: %s", amb.Organism.Nom)
			}
			if id != plantillaIntegral {
				for _, d := range amb.Organism.Execucio.DominisAutoritzats {
					if strings.Contains(d, "example.com") {
						t.Errorf("%s %s: domini residual %s", id, idioma, d)
					}
					if d != "yourbrand.com" && d != "www.yourbrand.com" {
						t.Errorf("%s %s: domini inesperat %s", id, idioma, d)
					}
				}
				for _, c := range amb.Organism.Execucio.Comprovacions {
					if c.Tipus == tipusWifiPosture {
						if c.URL != "" && (strings.Contains(c.URL, "example.com") || !strings.Contains(c.URL, "yourbrand.com")) {
							t.Errorf("%s %s: url %s", id, idioma, c.URL)
						}
						continue
					}
					if strings.Contains(c.URL, "example.com") || !strings.Contains(c.URL, "yourbrand.com") {
						t.Errorf("%s %s: url %s", id, idioma, c.URL)
					}
				}
			}
			sense, err := plantillaAmbDomini(id, idioma, "", true)
			if id == plantillaIntegral {
				if err != nil || sense.Organism.Execucio == nil {
					t.Fatalf("sense web %s %s: %v exec=%v", id, idioma, err, sense.Organism.Execucio)
				}
				tipus := map[string]bool{}
				for _, c := range sense.Organism.Execucio.Comprovacions {
					tipus[c.Tipus] = true
				}
				if !tipus[tipusAIProcesses] || !tipus[tipusAIPorts] || !tipus[tipusAIConnections] || !tipus[tipusWifiPosture] {
					t.Errorf("integral sense web ha de conservar els sensors locals, tinc %v", tipus)
				}
				if sense.Organism.Execucio.Exploracio != nil && sense.Organism.Execucio.Exploracio.Activa {
					t.Fatal("exploracio importada ha de restar apagada")
				}
			} else if id == plantillaDefensa {
				if err != nil || sense.Organism.Execucio == nil {
					t.Fatalf("sense web %s %s: %v exec=%v", id, idioma, err, sense.Organism.Execucio)
				}
				for _, c := range sense.Organism.Execucio.Comprovacions {
					if c.Tipus != tipusWifiPosture {
						t.Errorf("sense web ha de deixar només wifi_posture, tinc %s", c.Tipus)
					}
				}
				if sense.Organism.Execucio.Exploracio != nil && sense.Organism.Execucio.Exploracio.Activa {
					t.Fatal("exploracio importada ha de restar apagada")
				}
			} else if err != nil || sense.Organism.Execucio != nil {
				t.Fatalf("sense web %s %s: %v exec=%v", id, idioma, err, sense.Organism.Execucio)
			}
		}
	}
	if _, err := netejaDominiOnboarding("localhost"); err == nil {
		t.Fatal("localhost hauria de fallar")
	}
	if _, err := netejaDominiOnboarding("127.0.0.1"); err == nil {
		t.Fatal("IP hauria de fallar")
	}
}

func TestOnboardingCreaNoTrepitja(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.post("/api/onboarding", `{"accio":"crea","plantilla":"seo-technical-guardian","idioma":"en","domini":"yourbrand.com","permis":"allow"}`)
	if code != 200 {
		t.Fatalf("crea: %d %s", code, body)
	}
	var creat struct {
		ID string `json:"id"`
	}
	if json.Unmarshal([]byte(body), &creat) != nil || creat.ID == "" {
		t.Fatalf("id: %s", body)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	if len(reg.Organismes) != 1 || reg.Organismes[0].Nom != "yourbrand.com SEO" {
		t.Fatalf("primera vegada: %+v", reg.Organismes)
	}
	if len(reg.Organismes[0].ReglesHumanes) != 18 {
		t.Fatalf("regles SEO: %d", len(reg.Organismes[0].ReglesHumanes))
	}
	if !o.n.execucioActiva(creat.ID) {
		t.Fatal("Allow havia d'activar execucio")
	}

	abans := copiaOrganismes(reg)
	if code, body := o.post("/api/onboarding", `{"accio":"repeteix"}`); code != 200 {
		t.Fatalf("repeteix: %d %s", code, body)
	}
	code, body = o.post("/api/onboarding", `{"accio":"crea","plantilla":"personal","idioma":"en","regla":"Answer me in English, with short sentences."}`)
	if code != 200 {
		t.Fatalf("personal: %d %s", code, body)
	}
	despres, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	if len(despres.Organismes) != 2 {
		t.Fatalf("havia de crear-ne un de nou: %d", len(despres.Organismes))
	}
	if despres.Organismes[0].Nom != abans.Organismes[0].Nom || len(despres.Organismes[0].ReglesHumanes) != 18 {
		t.Fatal("Repeat the setup ha modificat l'organisme existent")
	}
}

func copiaOrganismes(reg *registreOrganismes) *registreOrganismes {
	raw, _ := json.Marshal(reg)
	var c registreOrganismes
	_ = json.Unmarshal(raw, &c)
	return &c
}

func TestOnboardingTriggerMatrix(t *testing.T) {
	t.Run("fresh", func(t *testing.T) {
		o := nouEntornOrg(t)
		v := o.n.vistaOnboarding(o.e.bustia)
		if v.Obrir != "inici" || v.Pas != pasOrganisme {
			t.Fatalf("%+v", v)
		}
	})
	t.Run("unused prior data", func(t *testing.T) {
		o := nouEntornOrg(t)
		if err := o.n.ambPanyOrganismes(func(reg *registreOrganismes) error { return nil }); err != nil {
			t.Fatal(err)
		}
		if !o.n.organismesDesats() {
			t.Fatal("calia desar la llavor")
		}
		v := o.n.vistaOnboarding(o.e.bustia)
		if v.Obrir != "inici" || v.DadesUsades {
			t.Fatalf("dades sense usar: %+v", v)
		}
	})
	t.Run("mid-flow", func(t *testing.T) {
		o := nouEntornOrg(t)
		if err := o.n.marcaOnboarding(pasConnecta, plantillaSEO, "en", "", "yourbrand.com", "allow", "", ""); err != nil {
			t.Fatal(err)
		}
		v := o.n.vistaOnboarding(o.e.bustia)
		if v.Obrir != "onboarding" || v.Pas != pasConnecta {
			t.Fatalf("%+v", v)
		}
	})
	t.Run("completed", func(t *testing.T) {
		o := nouEntornOrg(t)
		if err := o.n.completaOnboarding(); err != nil {
			t.Fatal(err)
		}
		v := o.n.vistaOnboarding(o.e.bustia)
		if v.Obrir != "inici" || v.Estat != onbCompletat {
			t.Fatalf("%+v", v)
		}
	})
	t.Run("skipped", func(t *testing.T) {
		o := nouEntornOrg(t)
		if err := o.n.saltaOnboarding(); err != nil {
			t.Fatal(err)
		}
		if !o.n.organismesDesats() {
			t.Fatal("saltar sense organisme ha de desar Multi-LLM Context")
		}
		v := o.n.vistaOnboarding(o.e.bustia)
		if v.Obrir != "inici" || v.Estat != onbSaltat {
			t.Fatalf("%+v", v)
		}
	})
	t.Run("returning user with notes", func(t *testing.T) {
		o := nouEntornOrg(t)
		if code, body := o.post("/api/memoria", `{"accio":"crea","clau":"k","valor":"v"}`); code != 200 {
			t.Fatalf("%d %s", code, body)
		}
		v := o.n.vistaOnboarding(o.e.bustia)
		if v.Obrir != "inici" || !v.DadesUsades {
			t.Fatalf("%+v", v)
		}
	})
	t.Run("returning user with custom rules", func(t *testing.T) {
		o := nouEntornOrg(t)
		if code, body := o.post("/api/organismes/comenca", `{"nom":"El meu context","regla":"Una regla meva."}`); code != 200 {
			t.Fatalf("%d %s", code, body)
		}
		v := o.n.vistaOnboarding(o.e.bustia)
		if v.Obrir != "inici" || !v.DadesUsades {
			t.Fatalf("%+v", v)
		}
	})
}

func TestReconnectDetectaCamiDesfasat(t *testing.T) {
	o := nouEntornOrg(t)
	if err := o.n.ambPanyOrganismes(func(reg *registreOrganismes) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := o.n.completaOnboarding(); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	}
	ruta, err := rutaConfigClient("claude", runtime.GOOS, home, os.Getenv("APPDATA"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	vell := filepath.Join(home, "vell", "xen-node")
	cfg := map[string]any{"mcpServers": map[string]any{"9xadn": map[string]any{"command": vell, "args": []string{"mcp"}}}}
	raw, _ := json.Marshal(cfg)
	if err := os.WriteFile(ruta, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	desfasats := o.n.clientsCamiDesfasat(o.e.bustia)
	if len(desfasats) != 1 || desfasats[0] != "claude" {
		t.Fatalf("reconnect: %v (ruta %s)", desfasats, ruta)
	}
	v := o.n.vistaOnboarding(o.e.bustia)
	if v.Obrir != "inici" || len(v.Reconnectar) != 1 || v.Reconnectar[0] != "claude" {
		t.Fatalf("%+v", v)
	}

	actual, _ := o.n.servidorMCP(o.e.bustia)["command"].(string)
	cfg["mcpServers"] = map[string]any{"9xadn": map[string]any{"command": actual, "args": []any{}}}
	raw, _ = json.Marshal(cfg)
	if err := os.WriteFile(ruta, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if n := o.n.clientsCamiDesfasat(o.e.bustia); len(n) != 0 {
		t.Fatalf("mateix camí encara desfasat: %v vs %s", n, actual)
	}
}

func TestOnboardingFitxerDesconegutIPermisos(t *testing.T) {
	o := nouEntornOrg(t)
	if err := o.n.desaOnboarding(estatOnboarding{Estat: onbEnCurs, Pas: pasWeb, Plantilla: plantillaGEO}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(filepath.Join(o.casa, fitxerOnboarding))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("perm %o", fi.Mode().Perm())
	}
	if err := os.WriteFile(filepath.Join(o.casa, fitxerOnboarding), []byte(`{"versio":1,"estat":"pending","camp_estrany":true}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := o.n.carregaOnboarding()
	if f.Estat != onbPendent {
		t.Fatalf("unknown field havia de invalidar: %+v", f)
	}
}

func TestOnboardingAPI(t *testing.T) {
	o := nouEntornOrg(t)
	code, body := o.get("/api/onboarding")
	if code != 200 || !strings.Contains(body, `"obrir":"inici"`) {
		t.Fatalf("%d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"pas","pas":"web","plantilla":"seo-technical-guardian","idioma":"en"}`); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	if code, body := o.post("/api/onboarding", `{"accio":"salta"}`); code != 200 {
		t.Fatalf("salta sense organisme previ: %d %s", code, body)
	}
	code, body = o.get("/api/onboarding")
	if code != 200 || !strings.Contains(body, `"estat":"skipped"`) || !strings.Contains(body, `"obrir":"inici"`) {
		t.Fatalf("%d %s", code, body)
	}
}

func TestPanellNouOnboardingXSS(t *testing.T) {
	raw, err := panellNouFS.ReadFile("panell/nou/app.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, prohibit := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval(", "new Function"} {
		if strings.Contains(s, prohibit) {
			t.Errorf("app.js conté %q", prohibit)
		}
	}
	if strings.Contains(s, "Cursor") {
		t.Error("el panell no pot dir Cursor")
	}
	baix := strings.ToLower(s)
	for _, prohibit := range []string{"worm", "gusano"} {
		if strings.Contains(baix, prohibit) {
			t.Errorf("app.js conté %q", prohibit)
		}
	}
	if strings.Contains(baix, " cuc") || strings.Contains(baix, "cuc ") || strings.Contains(baix, "\"cuc\"") {
		t.Error("app.js conté \"cuc\"")
	}
}
