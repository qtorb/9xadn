//go:build !js

package main

import (
	"net/http"
)

// Detall de les plantilles per a la galeria i la previsualització del panell
// (v0.06.12). Només lectura: surt de les mateixes definicions que fa servir
// la creació guiada, així el que es mostra és exactament el que es desarà.
// Mai no crea ni modifica cap organisme.

type reglaDetallPlantilla struct {
	Titol    string `json:"titol,omitempty"`
	Regla    string `json:"regla"`
	Excepcio string `json:"excepcio,omitempty"`
}

type comprovacioDetallPlantilla struct {
	ID    string `json:"id"`
	Tipus string `json:"tipus"`
}

type detallPlantilla struct {
	ID             string                       `json:"id"`
	Nom            string                       `json:"nom"`
	Missio         string                       `json:"missio"`
	Regles         []reglaDetallPlantilla       `json:"regles"`
	Comprovacions  []comprovacioDetallPlantilla `json:"comprovacions"`
	Exploracio     bool                         `json:"exploracio_programada"`
	Accions        int                          `json:"accions_preparades"`
	DominisExemple bool                         `json:"dominis_exemple"`
}

func detallPlantillaPerID(id, idioma string) (*detallPlantilla, error) {
	var f *fitxerPlantilla
	switch {
	case id == plantillaMultiLLM:
		base, ok := plantillaInicialPerID(plantillaMultiLLM)
		if !ok {
			return nil, errOrgPlantilla
		}
		regles := make([]reglaPlantilla, 0, len(base.Regles))
		for _, r := range base.Regles {
			regles = append(regles, reglaPlantilla{Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio})
		}
		f = &fitxerPlantilla{Organism: organismePlantilla{Nom: nomMemoriaCompartida(idioma), Missio: base.Missio, ReglesHumanes: regles}}
	case id == plantillaPersonal:
		f = &fitxerPlantilla{Organism: organismePlantilla{Nom: nomPersonal(idioma), ReglesHumanes: []reglaPlantilla{{Regla: reglaPersonalPerDefecte(idioma)}}}}
	default:
		var err error
		f, err = plantillaAmbDomini(id, idioma, "", true)
		if err != nil {
			return nil, err
		}
	}
	d := &detallPlantilla{ID: id, Nom: f.Organism.Nom, Missio: f.Organism.Missio, Regles: []reglaDetallPlantilla{}, Comprovacions: []comprovacioDetallPlantilla{}}
	for _, r := range f.Organism.ReglesHumanes {
		d.Regles = append(d.Regles, reglaDetallPlantilla{Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio})
	}
	if ex := f.Organism.Execucio; ex != nil {
		for _, c := range ex.Comprovacions {
			d.Comprovacions = append(d.Comprovacions, comprovacioDetallPlantilla{ID: c.ID, Tipus: c.Tipus})
		}
		d.Accions = len(ex.Accions)
		d.Exploracio = ex.Exploracio != nil && ex.Exploracio.Activa
		d.DominisExemple = len(ex.DominisAutoritzats) > 0
	}
	return d, nil
}

func (p *panell) registraPlantillesDetall(m *http.ServeMux) {
	m.HandleFunc("GET /api/plantilles/detall", func(w http.ResponseWriter, r *http.Request) {
		idioma := r.URL.Query().Get("idioma")
		if idioma == "" {
			idioma = "en"
		}
		if !idiomaPlantillaValid(idioma) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": errOrgPeticio.Error(), "codi": "peticio"})
			return
		}
		out := []detallPlantilla{}
		for _, id := range []string{"integral-defense", "multi-llm-context", "seo-technical-guardian", "geo-entity-authority", "google-ads-performance", "digital-defense-explorer", "personal"} {
			d, err := detallPlantillaPerID(id, idioma)
			if err != nil {
				escriuResp(w, http.StatusConflict, map[string]string{"error": errOrgPlantilla.Error(), "codi": "no_disponible"})
				return
			}
			out = append(out, *d)
		}
		escriuResp(w, http.StatusOK, map[string]any{"ok": true, "idioma": idioma, "plantilles": out})
	})
}
