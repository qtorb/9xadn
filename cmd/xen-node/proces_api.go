//go:build !js

package main

import (
	"net/http"
)

func (p *panell) registraProcesClaude(m *http.ServeMux) {
	m.HandleFunc("GET /api/proces/claude", func(w http.ResponseWriter, r *http.Request) {
		f := p.n.carregaOnboarding()
		viu := claudeEnMarxa()
		escriuResp(w, http.StatusOK, map[string]any{
			"en_marxa":    len(viu) > 0,
			"processos":   viu,
			"abans":       f.ClaudeAbans,
			"antic_viu":   claudePIDEncaraViu(f.ClaudeAbans),
			"havia_obert": len(f.ClaudeAbans) > 0,
		})
	})
}
