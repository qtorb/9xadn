//go:build !js

package main

// Integració MCP dels organismes digitals: lectura de les regles humanes
// (read_only) i bloqueig d'escriptures quan l'organisme actiu està pausat o
// hibernat. Cap eina MCP no pot canviar regles_humanes: els arguments es
// descodifiquen estrictament i cap eina no escriu organismes.json.

import (
	"github.com/qtorb/9xadn/adapter/mcp"
	"github.com/qtorb/9xadn/perimetre"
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

// amagaSecretRegla amaga una regla humana només si conté un valor de secret
// real (prefixos de token coneguts, URL amb credencials, claus PEM…), amb
// el mateix criteri que teSecretOrganisme en desar-la. A diferència
// d'amaga(), no amaga frases normals que parlen de «password» o «token»:
// la regla principal de Personal Sentinel («Never copy passwords, tokens or
// keys…») ha d'arribar intacta als assistents.
func amagaSecretRegla(s string) string {
	if perimetre.ConteSecret(s) {
		return "[amagat]"
	}
	return s
}

func reglesLlegides(rs []reglaHumana) []reglaLlegida {
	out := make([]reglaLlegida, 0, len(rs))
	for _, r := range rs {
		out = append(out, reglaLlegida{ID: r.ID, Titol: amagaSecretRegla(r.Titol), Regla: amagaSecretRegla(r.Regla), Excepcio: amagaSecretRegla(r.Excepcio), ActualitzatEl: r.ActualitzatEl, ReadOnly: true})
	}
	return out
}

// organismeMCP és el resum de l'organisme digital actiu que acompanya les
// respostes de les eines MCP (v0.03.1), perquè cada assistent sàpiga sempre
// sobre quin organisme treballa i en quin estat és.
func (p *portaMCP) organismeMCP() map[string]any {
	o, _, _ := p.n.organismeActiu()
	return map[string]any{"id": o.ID, "nom": o.Nom, "estat": o.Estat}
}

// ambOrganismeMCP afegeix «organisme» a una resposta correcta.
func (p *portaMCP) ambOrganismeMCP(r mcp.Result) mcp.Result {
	if r.Error {
		return r
	}
	if m, ok := r.Valor.(map[string]any); ok {
		m["organisme"] = p.organismeMCP()
	}
	return r
}

// memoriaInicialCongelada diu si la sincronització amb la colònia no ha de
// tocar la memòria de l'organisme inicial: si és pausat o hibernat, o si
// s'ha esborrat del registre (no ha de reaparèixer per culpa d'un parell).
// Si el registre no es pot llegir de manera segura, tampoc no es toca.
func (n *node) memoriaInicialCongelada() bool {
	reg, err := n.carregaOrganismes()
	if err != nil {
		return true
	}
	o := trobaOrganisme(reg, organismeInicial)
	if o == nil {
		return true
	}
	return o.Estat == estatOrgPausat || o.Estat == estatOrgHibernat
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
