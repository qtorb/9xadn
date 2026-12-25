//go:build !js

package main

// Integració MCP dels organismes digitals: lectura de les regles humanes
// (read_only) i bloqueig d'escriptures quan l'organisme actiu està pausat o
// hibernat. Cap eina MCP no pot canviar regles_humanes: els arguments es
// descodifiquen estrictament i cap eina no escriu organismes.json.

import (
	"github.com/qtorb/9xadn/adapter/mcp"
)

const errOrganismeAturat = "organisme_no_actiu"

func (p *portaMCP) organismePerLlegir(id string) (organisme, error) {
	reg, err := p.n.carregaOrganismes()
	if err != nil {
		return organisme{}, err
	}
	if id == "" {
		return *trobaOrganisme(reg, reg.ActiuID), nil
	}
	if !slugOrganismeValid(id) {
		return organisme{}, errOrgPeticio
	}
	o := trobaOrganisme(reg, id)
	if o == nil {
		return organisme{}, errOrgNoHi
	}
	return *o, nil
}

type reglaLlegida struct {
	ID            string `json:"id"`
	Titol         string `json:"titol,omitempty"`
	Regla         string `json:"regla"`
	Excepcio      string `json:"excepcio,omitempty"`
	ActualitzatEl string `json:"actualitzat_el,omitempty"`
	ReadOnly      bool   `json:"read_only"`
}

func reglesLlegides(rs []reglaHumana) []reglaLlegida {
	out := make([]reglaLlegida, 0, len(rs))
	for _, r := range rs {
		out = append(out, reglaLlegida{ID: r.ID, Titol: amaga(r.Titol), Regla: amaga(r.Regla), Excepcio: amaga(r.Excepcio), ActualitzatEl: r.ActualitzatEl, ReadOnly: true})
	}
	return out
}

// organismeAturat refusa una escriptura MCP si l'organisme actiu està pausat
// o hibernat, o si el registre no es pot llegir de manera segura.
func (p *portaMCP) organismeAturat() *mcp.Result {
	o, _, err := p.n.organismeActiu()
	if err != nil {
		r := fallada(errNoDisponible, "no s'ha pogut llegir el registre d'organismes digitals")
		return &r
	}
	switch o.Estat {
	case estatOrgPausat:
		r := fallada(errOrganismeAturat, "l'organisme digital «"+o.Nom+"» està pausat: el propietari l'ha pausat des del panell de 9xADN. No es pot desar, reservar ni proposar res fins que el torni a activar")
		return &r
	case estatOrgHibernat:
		r := fallada(errOrganismeAturat, "l'organisme digital «"+o.Nom+"» està hibernat: el propietari l'ha hibernat des del panell de 9xADN. No es pot desar, reservar ni proposar res fins que el torni a activar")
		return &r
	}
	return nil
}
