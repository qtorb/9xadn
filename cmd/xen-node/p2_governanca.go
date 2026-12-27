//go:build !js

package main

// v0.04.0: governança declarativa per organisme digital (només dades, mai
// codi). Cada organisme pot limitar les eines MCP que accepta, exigir
// evidències a les propostes, vigilar contradiccions amb decisions desades
// (Project / Client Guardian) i vigilar carpetes i secrets (Personal
// Sentinel). Els valors per defecte depenen de la plantilla d'origen quan
// l'organisme no té governança desada.

import (
	"slices"
	"strings"
)

type governancaOrganisme struct {
	// EinesPermeses: buit = totes les eines MCP permeses.
	EinesPermeses []string `json:"eines_permeses,omitempty"`
	// RequereixEvidencia: 9x_accio_proposa exigeix almenys una evidència.
	RequereixEvidencia bool `json:"requereix_evidencia,omitempty"`
	// VigilaContradiccions: nil = per defecte (true a project-guardian).
	VigilaContradiccions *bool `json:"vigila_contradiccions,omitempty"`
	// VigilaCarpetesISecrets: nil = per defecte (true a personal-sentinel).
	VigilaCarpetesISecrets *bool `json:"vigila_carpetes_i_secrets,omitempty"`
	// AccesAssistents: accés mínim per assistent a 9x_memoria_llegeix.
	AccesAssistents map[string]politicaAssistent `json:"acces_assistents,omitempty"`
}

const (
	errEinaNoPermesa      = "politica_eina_no_permesa"
	errEvidenciaRequerida = "evidencia_requerida"
	errContradiccio       = "contradiccio_detectada"
	maxEinesPermeses      = 16
)

var einesMCP = []string{"9x_estat", "9x_memoria_llegeix", "9x_memoria_desa", "9x_intent_reclama", "9x_intent_allibera", "9x_accio_proposa", "9x_accio_estat", "9x_comprova_executa"}

func governancaValida(g *governancaOrganisme) bool {
	if g == nil {
		return true
	}
	if len(g.EinesPermeses) > maxEinesPermeses {
		return false
	}
	vist := map[string]bool{}
	for _, e := range g.EinesPermeses {
		if !slices.Contains(einesMCP, e) || vist[e] {
			return false
		}
		vist[e] = true
	}
	return accesAssistentsValid(g.AccesAssistents)
}

// netejaGovernanca normalitza una governança importada. Torna false si no és vàlida.
func netejaGovernanca(g *governancaOrganisme) bool {
	if g == nil {
		return true
	}
	out := make([]string, 0, len(g.EinesPermeses))
	for _, e := range g.EinesPermeses {
		e = strings.TrimSpace(e)
		if e != "" && !slices.Contains(out, e) {
			out = append(out, e)
		}
	}
	if len(out) == 0 {
		out = nil
	}
	g.EinesPermeses = out
	m, ok := netejaAccesAssistents(g.AccesAssistents)
	if !ok {
		return false
	}
	g.AccesAssistents = m
	return governancaValida(g)
}

func copiaGovernanca(g *governancaOrganisme) *governancaOrganisme {
	if g == nil {
		return nil
	}
	c := *g
	c.EinesPermeses = slices.Clone(g.EinesPermeses)
	if g.VigilaContradiccions != nil {
		v := *g.VigilaContradiccions
		c.VigilaContradiccions = &v
	}
	if g.VigilaCarpetesISecrets != nil {
		v := *g.VigilaCarpetesISecrets
		c.VigilaCarpetesISecrets = &v
	}
	c.AccesAssistents = copiaAccesAssistents(g.AccesAssistents)
	return &c
}

func punterBool(v bool) *bool { return &v }

// governancaPerDefecte és la governança de sèrie d'una plantilla.
func governancaPerDefecte(origen string) *governancaOrganisme {
	switch origen {
	case "project-guardian":
		return &governancaOrganisme{VigilaContradiccions: punterBool(true)}
	case "personal-sentinel":
		return &governancaOrganisme{VigilaCarpetesISecrets: punterBool(true)}
	}
	return nil
}

func (o organisme) einaPermesa(eina string) bool {
	if o.Governanca == nil || len(o.Governanca.EinesPermeses) == 0 {
		return true
	}
	return slices.Contains(o.Governanca.EinesPermeses, eina)
}

func (o organisme) requereixEvidencia() bool {
	return o.Governanca != nil && o.Governanca.RequereixEvidencia
}

func (o organisme) vigilaContradiccions() bool {
	if o.Governanca != nil && o.Governanca.VigilaContradiccions != nil {
		return *o.Governanca.VigilaContradiccions
	}
	return o.PlantillaOrigen == "project-guardian"
}

func (o organisme) vigilaCarpetesISecrets() bool {
	if o.Governanca != nil && o.Governanca.VigilaCarpetesISecrets != nil {
		return *o.Governanca.VigilaCarpetesISecrets
	}
	return o.PlantillaOrigen == "personal-sentinel"
}

// ---- nivells de memòria core / archive ----

const (
	tierCore    = "core"
	tierArchive = "archive"
)

func tierDe(x entradaMemoria) string {
	if x.Tier == tierArchive {
		return tierArchive
	}
	return tierCore
}

// normalitzaTier valida un tier rebut. Torna el valor desat ("" = core) i si és vàlid.
func normalitzaTier(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", tierCore:
		return "", true
	case tierArchive:
		return tierArchive, true
	}
	return "", false
}

// governancaExportada és la governança que surt en una plantilla: la desada
// o, si no n'hi ha, la de sèrie de la plantilla d'origen.
func governancaExportada(o organisme) *governancaOrganisme {
	if o.Governanca != nil {
		return copiaGovernanca(o.Governanca)
	}
	return governancaPerDefecte(o.PlantillaOrigen)
}

// governancaImportada tria la governança d'un organisme importat.
func governancaImportada(g *governancaOrganisme, origen string) *governancaOrganisme {
	if g != nil {
		return copiaGovernanca(g)
	}
	return governancaPerDefecte(origen)
}
