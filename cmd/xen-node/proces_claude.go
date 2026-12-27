//go:build !js

package main

// Inspecció de només lectura dels processos de Claude Desktop. No mata cap
// procés: només llista PID i hora d'arrencada.

import (
	"net/http"
)

type procesClaude struct {
	PID   int    `json:"pid"`
	Start uint64 `json:"start"`
}

var llistaProcessosClaude = llistaProcessosClaudeOS

func mateixProces(a, b procesClaude) bool {
	return a.PID == b.PID && a.Start == b.Start
}

func procesEncaraViu(vells, ara []procesClaude) bool {
	for _, v := range vells {
		for _, a := range ara {
			if mateixProces(v, a) {
				return true
			}
		}
	}
	return false
}

func (p *panell) registraProcesClaude(m *http.ServeMux) {
	m.HandleFunc("GET /api/proces-claude", func(w http.ResponseWriter, r *http.Request) {
		ara := llistaProcessosClaude()
		f := p.n.carregaOnboarding()
		escriuResp(w, http.StatusOK, map[string]any{
			"processos":    ara,
			"des_connecta": f.ClaudePIDs,
			"antic_viu":    procesEncaraViu(f.ClaudePIDs, ara),
			"n_hi_havia":   len(f.ClaudePIDs) > 0,
			"en_marxa":     len(ara) > 0,
		})
	})
}
