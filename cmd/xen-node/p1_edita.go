//go:build !js

package main

// v0.03.2: edició del nom, la missió i els trets declaratius d'un organisme
// digital (patró de caràcter d'ElizaOS: estil, temes i trets com a dades).
// Només el panell local (persona); cap eina MCP no arriba aquí.
//
//	POST /api/organismes/edita  {"id", "nom"?, "missio"?, "estil"?, "temes"?, "trets"?}

import (
	"strings"
)

const (
	maxEstilOrganisme = 280
	maxElementsTrets  = 20
	maxElementTret    = 80
)

func llistaTretsValida(xs []string) bool {
	if len(xs) > maxElementsTrets {
		return false
	}
	for _, x := range xs {
		if !textOrganismeValid(x, maxElementTret, false) || strings.ContainsAny(x, "\n\t") {
			return false
		}
	}
	return true
}

func netejaLlista(xs []string) []string {
	if xs == nil {
		return nil
	}
	out := make([]string, 0, len(xs))
	vist := map[string]bool{}
	for _, x := range xs {
		x = netejaText(x)
		if x == "" || vist[strings.ToLower(x)] {
			continue
		}
		vist[strings.ToLower(x)] = true
		out = append(out, x)
	}
	return out
}

// canvisOrganisme són els camps editables. nil = no es toca.
type canvisOrganisme struct {
	ID     string    `json:"id"`
	Nom    *string   `json:"nom"`
	Missio *string   `json:"missio"`
	Estil  *string   `json:"estil"`
	Temes  *[]string `json:"temes"`
	Trets  *[]string `json:"trets"`
	// AccesAssistents: nil = no es toca; {} = es treu tot l'accés per assistent.
	AccesAssistents *map[string]politicaAssistent `json:"acces_assistents"`
}

func (n *node) editaOrganisme(c canvisOrganisme) error {
	if !slugOrganismeValid(c.ID) {
		return errOrgPeticio
	}
	if c.Nom == nil && c.Missio == nil && c.Estil == nil && c.Temes == nil && c.Trets == nil && c.AccesAssistents == nil {
		return errOrgPeticio
	}
	textos := []string{}
	if c.Nom != nil {
		v := netejaText(*c.Nom)
		if !textOrganismeValid(v, maxNomOrganisme, false) {
			return errOrgPeticio
		}
		c.Nom = &v
		textos = append(textos, v)
	}
	if c.Missio != nil {
		v := netejaText(*c.Missio)
		if !textOrganismeValid(v, maxMissioOrganisme, true) {
			return errOrgPeticio
		}
		c.Missio = &v
		textos = append(textos, v)
	}
	if c.Estil != nil {
		v := netejaText(*c.Estil)
		if !textOrganismeValid(v, maxEstilOrganisme, true) {
			return errOrgPeticio
		}
		c.Estil = &v
		textos = append(textos, v)
	}
	if c.Temes != nil {
		v := netejaLlista(*c.Temes)
		if v == nil {
			v = []string{}
		}
		if !llistaTretsValida(v) {
			return errOrgPeticio
		}
		c.Temes = &v
		textos = append(textos, v...)
	}
	if c.Trets != nil {
		v := netejaLlista(*c.Trets)
		if v == nil {
			v = []string{}
		}
		if !llistaTretsValida(v) {
			return errOrgPeticio
		}
		c.Trets = &v
		textos = append(textos, v...)
	}
	if c.AccesAssistents != nil {
		m, ok := netejaAccesAssistents(*c.AccesAssistents)
		if !ok {
			return errOrgPeticio
		}
		c.AccesAssistents = &m
	}
	if teSecretOrganisme(textos...) {
		return errOrgSecret
	}
	return n.ambPanyOrganismes(func(reg *registreOrganismes) error {
		o := trobaOrganisme(reg, c.ID)
		if o == nil {
			return errOrgNoHi
		}
		if c.Nom != nil {
			o.Nom = *c.Nom
		}
		if c.Missio != nil {
			o.Missio = *c.Missio
		}
		if c.Estil != nil {
			o.Estil = *c.Estil
		}
		if c.Temes != nil {
			o.Temes = *c.Temes
			if len(o.Temes) == 0 {
				o.Temes = nil
			}
		}
		if c.AccesAssistents != nil {
			// Parteix de la governança exportada perquè els valors de sèrie de la
			// plantilla (Guardian, Sentinel) no es perdin en desar l'accés.
			g := governancaExportada(*o)
			if g == nil {
				g = &governancaOrganisme{}
			}
			g.AccesAssistents = copiaAccesAssistents(*c.AccesAssistents)
			o.Governanca = g
		}
		if c.Trets != nil {
			o.Trets = *c.Trets
			if len(o.Trets) == 0 {
				o.Trets = nil
			}
		}
		n.marcaCanviOrganisme(o)
		return nil
	})
}

// tretsOrganismeValids comprova els camps declaratius d'un organisme llegit.
func tretsOrganismeValids(o *organisme) bool {
	if !textOrganismeValid(o.Estil, maxEstilOrganisme, true) || !llistaTretsValida(o.Temes) || !llistaTretsValida(o.Trets) {
		return false
	}
	if o.NodeOrigen != "" && !textValid(o.NodeOrigen, 128, true) {
		return false
	}
	return true
}

func evidenciesVisibles(ev []string) []string {
	if len(ev) == 0 {
		return nil
	}
	out := make([]string, 0, len(ev))
	for _, s := range ev {
		out = append(out, amagaSecretRegla(s))
	}
	return out
}
