//go:build !js

package main

// v0.04.5: plantilles v0044 reals (SEO, GEO, Google Ads) en EN/CA/ES,
// incrustades al binari. Només dades: es validen amb el mateix lector
// estricte que una plantilla importada. El domini example.com es substitueix
// pel que escriu la persona, després de sanejar-lo.

import (
	"embed"
	"encoding/json"
	"strings"
)

//go:embed plantilles/*.json
var plantillesV0044FS embed.FS

const (
	plantillaSEO      = "seo-technical-guardian"
	plantillaGEO      = "geo-entity-authority"
	plantillaAds      = "google-ads-performance"
	plantillaDefensa  = "digital-defense-explorer"
	plantillaIntegral = "integral-defense"
	plantillaPersonal = "personal"
	plantillaMultiLLM = "multi-llm-context"
)

func plantillaOnboardingValida(id string) bool {
	return plantillaV0044Valida(id) || id == plantillaMultiLLM
}

var idsPlantillaV0044 = []string{plantillaSEO, plantillaGEO, plantillaAds, plantillaDefensa, plantillaIntegral}

func plantillaV0044Valida(id string) bool {
	for _, x := range idsPlantillaV0044 {
		if x == id {
			return true
		}
	}
	return id == plantillaPersonal
}

func idiomaPlantillaValid(idioma string) bool {
	return idioma == "en" || idioma == "ca" || idioma == "es"
}

func nomFitxerPlantillaV0044(id, idioma string) string {
	ver := "v0044"
	if id == plantillaDefensa {
		ver = "v0047"
	}
	if id == plantillaIntegral {
		ver = "v0060"
		return "plantilles/" + id + "." + ver + "." + idioma + ".9x-template.json"
	}
	if idioma == "en" {
		return "plantilles/" + id + "." + ver + ".9x-template.json"
	}
	return "plantilles/" + id + "." + ver + "." + idioma + ".9x-template.json"
}

func llegeixPlantillaV0044(id, idioma string) (*fitxerPlantilla, error) {
	if !plantillaV0044Valida(id) || id == plantillaPersonal || !idiomaPlantillaValid(idioma) {
		return nil, errOrgPeticio
	}
	raw, err := plantillesV0044FS.ReadFile(nomFitxerPlantillaV0044(id, idioma))
	if err != nil {
		return nil, errOrgPlantilla
	}
	return llegeixPlantilla(raw)
}

// netejaDominiOnboarding treu esquema, camí i espais, i valida el domini
// amb les mateixes regles que dominis_autoritzats.
func netejaDominiOnboarding(s string) (string, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	if i := strings.IndexAny(s, "/:?#"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimPrefix(s, "www.")
	if s == "" || !dominiExecValid(s) {
		return "", errOrgPeticio
	}
	return s, nil
}

func apexDomini(d string) string {
	return strings.TrimPrefix(d, "www.")
}

func substitueixDominiExecucio(e *execucioOrganisme, domini string) {
	if e == nil {
		return
	}
	apex := apexDomini(domini)
	www := "www." + apex
	for i, d := range e.DominisAutoritzats {
		switch d {
		case "www.example.com":
			e.DominisAutoritzats[i] = www
		case "example.com":
			e.DominisAutoritzats[i] = apex
		}
	}
	for i := range e.Comprovacions {
		u := e.Comprovacions[i].URL
		u = strings.ReplaceAll(u, "www.example.com", www)
		u = strings.ReplaceAll(u, "example.com", apex)
		e.Comprovacions[i].URL = u
	}
}

func nomOrganismeDomini(domini, mena string) string {
	apex := apexDomini(domini)
	switch mena {
	case plantillaSEO:
		return apex + " SEO"
	case plantillaGEO:
		return apex + " GEO"
	case plantillaAds:
		return apex + " Google Ads"
	case plantillaDefensa:
		return apex + " Defense"
	case plantillaIntegral:
		return "Integral Defense"
	}
	return apex
}

func nomPersonal(idioma string) string {
	switch idioma {
	case "ca":
		return "Personal"
	case "es":
		return "Personal"
	}
	return "Personal"
}

// plantillaAmbDomini carrega la plantilla v0044, hi posa el domini i la
// torna a validar. Si senseWeb, treu el bloc execucio.
func plantillaAmbDomini(id, idioma, domini string, senseWeb bool) (*fitxerPlantilla, error) {
	f, err := llegeixPlantillaV0044(id, idioma)
	if err != nil {
		return nil, err
	}
	if senseWeb || domini == "" {
		if id == plantillaIntegral && f.Organism.Execucio != nil {
			e := copiaExecucio(f.Organism.Execucio)
			e.DominisAutoritzats = []string{}
			if e.Exploracio != nil {
				e.Exploracio.Activa = false
			}
			f.Organism.Execucio = e
			return f, nil
		}
		if id == plantillaDefensa && f.Organism.Execucio != nil {
			e := copiaExecucio(f.Organism.Execucio)
			e.DominisAutoritzats = nil
			comps := e.Comprovacions[:0]
			for _, c := range e.Comprovacions {
				if c.Tipus == tipusWifiPosture {
					c.URL = ""
					comps = append(comps, c)
				}
			}
			e.Comprovacions = comps
			if e.Exploracio != nil {
				e.Exploracio.Activa = false
				ids := e.Exploracio.Comprovacions[:0]
				for _, cid := range e.Exploracio.Comprovacions {
					if trobaComprovacio(e, cid) != nil {
						ids = append(ids, cid)
					}
				}
				e.Exploracio.Comprovacions = ids
			}
			if len(e.Comprovacions) == 0 {
				f.Organism.Execucio = nil
			} else {
				f.Organism.Execucio = e
			}
			return f, nil
		}
		f.Organism.Execucio = nil
		return f, nil
	}
	if id == plantillaIntegral {
		if f.Organism.Execucio != nil {
			e := copiaExecucio(f.Organism.Execucio)
			e.DominisAutoritzats = []string{}
			if e.Exploracio != nil {
				e.Exploracio.Activa = false
			}
			f.Organism.Execucio = e
		}
		return f, nil
	}
	d, err := netejaDominiOnboarding(domini)
	if err != nil {
		return nil, err
	}
	substitueixDominiExecucio(f.Organism.Execucio, d)
	f.Organism.Nom = nomOrganismeDomini(d, id)
	raw, err := json.Marshal(f)
	if err != nil {
		return nil, errOrgPlantilla
	}
	return llegeixPlantilla(raw)
}

// v0.06.5: la plantilla «Memoria compartida» (multi-llm-context) crea
// l'organisme amb el nom de la plantilla en l'idioma triat, no amb el nom
// intern «Multi-LLM Context». L'identificador continua sent multi-llm-context.
func nomMemoriaCompartida(idioma string) string {
	switch idioma {
	case "ca":
		return "Memòria compartida"
	case "es":
		return "Memoria compartida"
	}
	return "Shared memory"
}
