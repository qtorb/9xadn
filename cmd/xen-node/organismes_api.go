//go:build !js

package main

// API del panell per al creador i gestor d'organismes digitals. Passa pel
// mateix middleware que la resta de /api/* (només loopback, Host exacte,
// mateix origen, Origin explícit a les mutacions, JSON).
//
//	GET    /api/organismes                 { actiu_id, organismes, plantilles, primera_vegada, notes }
//	POST   /api/organismes/comenca         {"nom", "regla"?} (només la primera vegada; si no, 409)
//	POST   /api/organismes                 {"nom", "missio", "plantilla_id"}
//	POST   /api/organismes/actiu           {"id"}
//	POST   /api/organismes/estat           {"id", "estat"}
//	POST   /api/organismes/regles          {"organisme", "accio": "crea"|"edita"|"esborra", "id", "titol", "regla", "excepcio"}
//	POST   /api/organismes/elimina         {"id"}
//	DELETE /api/organismes?id=<slug>
//	GET    /api/organismes/exporta?id=<slug>          baixa <slug>.9x-template.json
//	GET    /api/organismes/{id}/exporta-plantilla     igual
//	POST   /api/organismes/importa         la plantilla .9x (o {"plantilla": {...}})

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func (n *node) vistaOrganismes() (map[string]any, error) {
	deixa, err := n.pany()
	if err != nil {
		return nil, err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return nil, err
	}
	actives := map[string]bool{}
	if f, err := n.carregaExecActives(); err == nil {
		for id, v := range f.Actives {
			if v {
				actives[id] = true
			}
		}
	}
	wsID := workspacePersonal
	if ws, err := n.carregaWorkspaces(); err == nil && ws.ActiuID != "" {
		wsID = ws.ActiuID
	}
	return map[string]any{"actiu_id": reg.ActiuID, "workspace_id": wsID, "organismes": reg.Organismes, "plantilles": plantillesInicials(), "primera_vegada": n.primeraVegada(), "notes": n.notesPerOrganisme(reg), "execucio_actives": actives}, nil
}

func codiErrorOrganisme(err error) (int, string) {
	switch {
	case errors.Is(err, errOrgNoHi):
		return http.StatusNotFound, "no_trobat"
	case errors.Is(err, errOrgSecret):
		return http.StatusBadRequest, errSecret
	case errors.Is(err, errOrgUltim):
		return http.StatusConflict, "ultim_organisme"
	case errors.Is(err, errOrgMassa), errors.Is(err, errOrgReglesTop):
		return http.StatusConflict, "limit_assolit"
	case errors.Is(err, errOrgGran):
		return http.StatusRequestEntityTooLarge, "massa_gran"
	case errors.Is(err, errOrgPlantilla), errors.Is(err, errOrgPaquet):
		return http.StatusBadRequest, "plantilla_no_valida"
	case errors.Is(err, errOrgPeticio):
		return http.StatusBadRequest, "peticio"
	case errors.Is(err, errOrgComencat):
		return http.StatusConflict, "ja_comencat"
	case errors.Is(err, errOrgCapAlWorkspace):
		return http.StatusConflict, "sense_organisme"
	}
	return http.StatusConflict, "no_disponible"
}

func (p *panell) responOrganismes(w http.ResponseWriter, err error, extra map[string]any) {
	p.responOrganismesText(w, err, extra)
}

func (p *panell) responOrganismesText(w http.ResponseWriter, err error, extra map[string]any, camps ...campSecret) {
	if err != nil {
		st, codi := codiErrorOrganisme(err)
		if codi == errSecret {
			escriuResp(w, st, respSecretPanell(err, camps...))
			return
		}
		escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
		return
	}
	res, err := p.n.vistaOrganismes()
	if err != nil {
		escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'ha pogut llegir el registre d'organismes digitals", "codi": "no_disponible"})
		return
	}
	res["ok"] = true
	for k, v := range extra {
		res[k] = v
	}
	escriuResp(w, http.StatusOK, res)
}

func (p *panell) exportaOrganisme(w http.ResponseWriter, id string) {
	slug, raw, err := p.n.exportaPlantilla(id)
	if err != nil {
		st, codi := codiErrorOrganisme(err)
		escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+slug+`.9x-template.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (p *panell) eliminaOrganismeHTTP(w http.ResponseWriter, id string) {
	p.responOrganismes(w, p.n.eliminaOrganisme(id), nil)
}

func (p *panell) registraOrganismes(m *http.ServeMux) {
	m.HandleFunc("GET /api/organismes", func(w http.ResponseWriter, r *http.Request) {
		res, err := p.n.vistaOrganismes()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'ha pogut llegir el registre d'organismes digitals", "codi": "no_disponible"})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("POST /api/organismes", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Nom         string `json:"nom"`
			Missio      string `json:"missio"`
			PlantillaID string `json:"plantilla_id"`
			WorkspaceID string `json:"workspace_id"`
			Idioma      string `json:"idioma"`
			// ReglesIncloses: índexs (base 0) de les regles de la plantilla que
			// es desen. Absent = totes. Només per a plantilles guiades.
			ReglesIncloses []int `json:"regles_incloses"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if err := p.n.workspaceExisteix(cos.WorkspaceID); err != nil {
			st, codi := codiErrorWorkspace(err)
			if errors.Is(err, errWsNoHi) || errors.Is(err, errWsPeticio) {
				st = http.StatusBadRequest
			}
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		var id string
		var err error
		if cos.ReglesIncloses != nil && !plantillaCreaGuiada(cos.PlantillaID) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": errOrgPeticio.Error(), "codi": "peticio"})
			return
		}
		if plantillaCreaGuiada(cos.PlantillaID) {
			id, err = p.n.creaOrganismePlantillaAmbRegles(cos.PlantillaID, cos.Idioma, cos.Nom, cos.Missio, cos.ReglesIncloses)
		} else {
			id, err = p.n.creaOrganisme(cos.Nom, cos.Missio, cos.PlantillaID)
		}
		if err == nil && cos.WorkspaceID != "" {
			if err = p.n.mouOrganismeWorkspace(id, cos.WorkspaceID); err != nil {
				st, codi := codiErrorWorkspace(err)
				escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
				return
			}
		}
		if err == nil {
			p.n.telemetriaOrganismeCreat(cos.PlantillaID)
		}
		p.responOrganismesText(w, err, map[string]any{"id": id}, campSecret{"nom", cos.Nom}, campSecret{"missio", cos.Missio})
	})
	m.HandleFunc("POST /api/organismes/comenca", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Nom   string  `json:"nom"`
			Regla *string `json:"regla"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		regla := ""
		if cos.Regla != nil {
			regla = *cos.Regla
		}
		p.responOrganismesText(w, p.n.comencaOrganisme(cos.Nom, cos.Regla), nil, campSecret{"nom", cos.Nom}, campSecret{"regla", regla})
	})
	m.HandleFunc("POST /api/organismes/edita", func(w http.ResponseWriter, r *http.Request) {
		var cos canvisOrganisme
		if !cosJSON(w, r, &cos) {
			return
		}
		camps := []campSecret{}
		if cos.Nom != nil {
			camps = append(camps, campSecret{"nom", *cos.Nom})
		}
		if cos.Missio != nil {
			camps = append(camps, campSecret{"missio", *cos.Missio})
		}
		if cos.Estil != nil {
			camps = append(camps, campSecret{"estil", *cos.Estil})
		}
		if cos.Temes != nil {
			for _, t := range *cos.Temes {
				camps = append(camps, campSecret{"temes", t})
			}
		}
		if cos.Trets != nil {
			for _, t := range *cos.Trets {
				camps = append(camps, campSecret{"trets", t})
			}
		}
		p.responOrganismesText(w, p.n.editaOrganisme(cos), nil, camps...)
	})
	m.HandleFunc("GET /api/organismes/exporta-complet", func(w http.ResponseWriter, r *http.Request) {
		p.exportaOrganismeComplet(w, r.URL.Query().Get("id"))
	})
	m.HandleFunc("POST /api/organismes/actiu", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			ID string `json:"id"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		p.responOrganismes(w, p.n.activaOrganisme(cos.ID), nil)
	})
	m.HandleFunc("POST /api/organismes/estat", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			ID    string `json:"id"`
			Estat string `json:"estat"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		p.responOrganismes(w, p.n.canviaEstatOrganisme(cos.ID, cos.Estat), nil)
	})
	m.HandleFunc("POST /api/organismes/regles", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Organisme string `json:"organisme"`
			Accio     string `json:"accio"`
			ID        string `json:"id"`
			Titol     string `json:"titol"`
			Regla     string `json:"regla"`
			Excepcio  string `json:"excepcio"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		p.responOrganismesText(w, p.n.canviaReglaHumana(cos.Organisme, cos.Accio, cos.ID, cos.Titol, cos.Regla, cos.Excepcio), nil, campSecret{"titol", cos.Titol}, campSecret{"regla", cos.Regla}, campSecret{"excepcio", cos.Excepcio})
	})
	m.HandleFunc("POST /api/organismes/elimina", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			ID string `json:"id"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		p.eliminaOrganismeHTTP(w, cos.ID)
	})
	m.HandleFunc("DELETE /api/organismes", func(w http.ResponseWriter, r *http.Request) {
		p.eliminaOrganismeHTTP(w, r.URL.Query().Get("id"))
	})
	m.HandleFunc("GET /api/organismes/exporta", func(w http.ResponseWriter, r *http.Request) {
		p.exportaOrganisme(w, r.URL.Query().Get("id"))
	})
	m.HandleFunc("GET /api/organismes/{id}/exporta-plantilla", func(w http.ResponseWriter, r *http.Request) {
		p.exportaOrganisme(w, r.PathValue("id"))
	})
	m.HandleFunc("POST /api/organismes/execucio", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			ID      string `json:"id"`
			Actives bool   `json:"actives"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		p.responOrganismes(w, p.n.canviaExecucioActiva(cos.ID, cos.Actives), nil)
	})
	m.HandleFunc("POST /api/organismes/importa", func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			var gran *http.MaxBytesError
			if errors.As(err, &gran) {
				escriuResp(w, http.StatusRequestEntityTooLarge, map[string]string{"error": errOrgGran.Error(), "codi": "massa_gran"})
				return
			}
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos", "codi": "peticio"})
			return
		}
		if len(raw) > maxPaquetOrganisme {
			escriuResp(w, http.StatusRequestEntityTooLarge, map[string]string{"error": errOrgGran.Error(), "codi": "massa_gran"})
			return
		}
		// Accepta la plantilla directament o embolcallada: {"plantilla": {...}}
		// o {"plantilla": "<text json>"}.
		var embolcall struct {
			Plantilla json.RawMessage `json:"plantilla"`
		}
		cos := raw
		if json.Unmarshal(raw, &embolcall) == nil && len(embolcall.Plantilla) > 0 {
			cos = embolcall.Plantilla
			var text string
			if json.Unmarshal(cos, &text) == nil {
				cos = []byte(text)
			}
		}
		var id string
		err = nil
		if esPaquetComplet(cos) {
			id, err = p.n.importaPaquet(cos)
		} else {
			if len(cos) > maxPlantilla {
				escriuResp(w, http.StatusRequestEntityTooLarge, map[string]string{"error": errOrgGran.Error(), "codi": "massa_gran"})
				return
			}
			id, err = p.n.importaPlantilla(cos)
		}
		if err == nil {
			p.n.telemetriaOrganismeCreat("custom")
		}
		p.responOrganismesText(w, err, map[string]any{"id": id}, campSecret{"plantilla", string(cos)})
	})
}
