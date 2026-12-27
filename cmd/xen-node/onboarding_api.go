//go:build !js

package main

// API local de l'onboarding v0.04.5. Mateix middleware que la resta de /api/*.
//
//	GET  /api/onboarding
//	POST /api/onboarding  {"accio":"pas"|"crea"|"salta"|"completa"|"amaga"|"repeteix"|"claude", ...}

import (
	"net/http"
)

func (p *panell) registraOnboarding(m *http.ServeMux) {
	m.HandleFunc("GET /api/onboarding", func(w http.ResponseWriter, r *http.Request) {
		escriuResp(w, http.StatusOK, p.n.vistaOnboarding(p.bustia))
	})
	m.HandleFunc("POST /api/onboarding", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Accio     string `json:"accio"`
			Pas       string `json:"pas"`
			Plantilla string `json:"plantilla"`
			Idioma    string `json:"idioma"`
			Domini    string `json:"domini"`
			SenseWeb  bool   `json:"sense_web"`
			Permis    string `json:"permis"`
			Regla     string `json:"regla"`
			IA        string `json:"ia"`
			ExecOff   bool   `json:"exec_off"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		var err error
		extra := map[string]any{}
		switch cos.Accio {
		case "pas":
			err = p.n.marcaOnboarding(cos.Pas, cos.Plantilla, cos.Idioma, "", cos.Domini, cos.Permis, cos.IA)
			if err == nil && cos.Regla != "" {
				err = p.n.desaReglaOnboarding(cos.Regla)
			}
			if err == nil && cos.SenseWeb {
				err = p.n.marcaSenseWebOnboarding()
			}
			if err == nil && cos.ExecOff {
				err = p.n.marcaExecDescartada()
			}
		case "crea":
			var id string
			id, err = p.n.creaOrganismeOnboarding(peticioCreaOnboarding{
				Plantilla: cos.Plantilla, Idioma: cos.Idioma, Domini: cos.Domini,
				SenseWeb: cos.SenseWeb, Permis: cos.Permis, Regla: cos.Regla,
			})
			extra["id"] = id
		case "claude":
			err = p.n.desaClaudeAbans(claudeEnMarxa())
		case "salta":
			err = p.n.saltaOnboarding()
		case "completa":
			err = p.n.completaOnboarding()
		case "amaga":
			err = p.n.amagaPasOnboarding()
		case "repeteix":
			err = p.n.repeteixOnboarding()
		default:
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "accio", "codi": "peticio"})
			return
		}
		if err != nil {
			st, codi := codiErrorOrganisme(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		v := p.n.vistaOnboarding(p.bustia)
		extra["ok"] = true
		extra["onboarding"] = v
		escriuResp(w, http.StatusOK, extra)
	})
}
