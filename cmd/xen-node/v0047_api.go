//go:build !js

package main

// API local v0.04.7: exploració programada i replicació per carpeta.

import (
	"net/http"
)

func (p *panell) registraV0047(m *http.ServeMux) {
	m.HandleFunc("GET /api/explora", func(w http.ResponseWriter, r *http.Request) {
		org, err := p.n.organismeAlWorkspaceActiu(r.URL.Query().Get("organisme"))
		if err != nil {
			st, codi := codiErrorOrganisme(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		v, err := p.n.vistaExploracio(org)
		if err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, v)
	})
	m.HandleFunc("POST /api/explora", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Organisme string `json:"organisme"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		org, err := p.n.organismeAlWorkspaceActiu(cos.Organisme)
		if err != nil {
			st, codi := codiErrorOrganisme(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		cos.Organisme = org
		if p.n.explora == nil {
			p.n.explora = nouMotorExplora(p.n)
		}
		res, err := p.n.exploraOrganisme(r.Context(), cos.Organisme, p.n.explora)
		if err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("POST /api/explora/prepara", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Organisme string `json:"organisme"`
			Domini    string `json:"domini"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		org, err := p.n.organismeAlWorkspaceActiu(cos.Organisme)
		if err != nil {
			st, codi := codiErrorOrganisme(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		if err := p.n.preparaExploracio(org, cos.Domini); err != nil {
			st, codi := codiErrorOrganisme(err)
			if st == http.StatusConflict {
				st = http.StatusBadRequest
			}
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		v, _ := p.n.vistaExploracio(org)
		escriuResp(w, http.StatusOK, v)
	})
	m.HandleFunc("POST /api/explora/config", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Organisme      string   `json:"organisme"`
			Activa         *bool    `json:"activa"`
			IntervalMinuts *int     `json:"interval_minuts"`
			Comprovacions  []string `json:"comprovacions"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		org, err := p.n.organismeAlWorkspaceActiu(cos.Organisme)
		if err != nil {
			st, codi := codiErrorOrganisme(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		cos.Organisme = org
		if err := p.n.canviaExploracio(cos.Organisme, cos.Activa, cos.IntervalMinuts, cos.Comprovacions); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		v, _ := p.n.vistaExploracio(cos.Organisme)
		escriuResp(w, http.StatusOK, v)
	})
	m.HandleFunc("POST /api/explora/vist", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Organisme string `json:"organisme"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		org, err := p.n.organismeAlWorkspaceActiu(cos.Organisme)
		if err != nil {
			st, codi := codiErrorOrganisme(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		cos.Organisme = org
		if err := p.n.marcaExploracioVista(cos.Organisme); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, map[string]any{"ok": true})
	})
	m.HandleFunc("GET /api/replica", func(w http.ResponseWriter, r *http.Request) {
		v, err := p.n.vistaReplica()
		if err != nil {
			escriuResp(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		v["dispositius_vistos"] = p.n.llistaDispositiusVistos()
		escriuResp(w, http.StatusOK, v)
	})
	m.HandleFunc("POST /api/replica", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Carpeta string `json:"carpeta"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if err := p.n.configuraCarpetaReplica(cos.Carpeta); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		v, _ := p.n.vistaReplica()
		escriuResp(w, http.StatusOK, v)
	})
	m.HandleFunc("POST /api/replica/sync", func(w http.ResponseWriter, r *http.Request) {
		var cos struct{}
		if !cosJSON(w, r, &cos) {
			return
		}
		v, err := p.n.sincronitzaReplicaManual()
		if err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, v)
	})
	m.HandleFunc("POST /api/replica/dispositiu", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			DeviceID     string `json:"device_id"`
			DeviceName   string `json:"device_name"`
			ClauPublica  string `json:"clau_publica"`
			ClauX25519   string `json:"clau_x25519"`
			LligamParell string `json:"lligam_parell"`
			Parell       string `json:"parell"`
			Autoritza    bool   `json:"autoritza"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if cos.Parell != "" {
			id, pub, x, sig, err := parseParellReplica(cos.Parell)
			if err != nil {
				escriuResp(w, http.StatusBadRequest, map[string]string{"error": "parell"})
				return
			}
			cos.DeviceID, cos.ClauPublica, cos.ClauX25519, cos.LligamParell = id, pub, x, sig
		}
		if err := p.n.autoritzaDispositiu(cos.DeviceID, cos.DeviceName, cos.ClauPublica, cos.ClauX25519, cos.LligamParell, cos.Autoritza); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		v, _ := p.n.vistaReplica()
		escriuResp(w, http.StatusOK, v)
	})
	m.HandleFunc("POST /api/replica/conflicte", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			ID      string `json:"id"`
			Decisio string `json:"decisio"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if err := p.n.resolConflicteReplica(cos.ID, cos.Decisio); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		v, _ := p.n.vistaReplica()
		escriuResp(w, http.StatusOK, v)
	})
}
