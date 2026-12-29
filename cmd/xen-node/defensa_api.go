//go:build !js

package main

// API local del panell per a les troballes defensives i la llista d'apps
// aprovades. El middleware Host/Origin del panell ja cobreix aquestes rutes.
// MCP no pot llegir aquestes dades ni modificar ai-approved-apps.

import (
	"encoding/json"
	"net/http"
)

func (p *panell) registraDefensa(m *http.ServeMux) {
	m.HandleFunc("GET /api/defensa", func(w http.ResponseWriter, r *http.Request) {
		org, err := p.n.organismeAlWorkspaceActiu(r.URL.Query().Get("organisme"))
		if err != nil {
			st, codi := codiErrorOrganisme(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		escriuResp(w, http.StatusOK, p.n.vistaDefensa(org))
	})
	m.HandleFunc("POST /api/defensa/aprova", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Cami    string   `json:"cami"`
			Nom     string   `json:"nom"`
			Serveis []string `json:"serveis"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if err := p.n.aprovaAppIA(cos.Cami, cos.Nom, cos.Serveis); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, map[string]any{"ok": true, "aprovades": p.n.vistaAppsAprovades()})
	})
	m.HandleFunc("POST /api/defensa/revoca", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Cami string `json:"cami"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if err := p.n.revocaAppIA(cos.Cami); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		escriuResp(w, http.StatusOK, map[string]any{"ok": true, "aprovades": p.n.vistaAppsAprovades()})
	})
}

func (n *node) vistaDefensa(orgID string) map[string]any {
	out := map[string]any{
		"organisme":  orgID,
		"aprovades":  n.vistaAppsAprovades(),
		"processos":  rawOrNil(n.darrerDetallDefensa(tipusAIProcesses)),
		"ports":      rawOrNil(n.darrerDetallDefensa(tipusAIPorts)),
		"connexions": rawOrNil(n.darrerDetallDefensa(tipusAIConnections)),
	}
	nivell := nivellUnchecked
	cobertura := coberturaCompleta
	for _, t := range []string{tipusAIProcesses, tipusAIPorts, tipusAIConnections} {
		raw := n.darrerDetallDefensa(t)
		if len(raw) == 0 {
			continue
		}
		var m map[string]any
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		if s, _ := m["nivell"].(string); s != "" {
			nivell = pujaNivell(nivell, s)
		}
		if s, _ := m["coverage"].(string); s == coberturaParcial {
			cobertura = coberturaParcial
			if nivell == nivellOK {
				nivell = nivellPartial
			}
		}
	}
	if cobertura == coberturaParcial && nivell == nivellOK {
		nivell = nivellPartial
	}
	out["nivell"] = nivell
	out["coverage"] = cobertura
	return out
}

func rawOrNil(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	return v
}

func desaResultatDefensa(n *node, tipus string, v any) {
	if n == nil || v == nil {
		return
	}
	nivell := nivellOK
	switch x := v.(type) {
	case *resultatProcessos:
		nivell = x.Nivell
	case *resultatPorts:
		nivell = x.Nivell
	case *resultatConnexions:
		nivell = x.Nivell
	}
	n.desaRegistreDefensa(tipus, nivell, v)
}
