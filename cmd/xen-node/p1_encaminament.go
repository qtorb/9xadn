//go:build !js

package main

// v0.03.2: encaminament MCP per organisme digital. Les eines
// 9x_memoria_desa, 9x_intent_reclama, 9x_intent_allibera, 9x_accio_proposa i
// 9x_estat accepten «organisme» (opcional; per defecte, l'actiu). Els leases
// dels organismes que no són l'inicial viuen en fitxers propis
// (organisme-<id>-leases.json), i les propostes i els descartes porten
// l'identificador de l'organisme: diversos organismes no xoquen mai.

import (
	"errors"
	"strings"

	"github.com/qtorb/9xadn/adapter/mcp"
)

const (
	errOrganismeNoTrobat = "organisme_no_trobat"
	maxEvidencies        = 10
	maxEvidencia         = 300
)

// resolOrganismeMCP tria l'organisme d'una crida MCP. Buit = l'actiu.
func (p *portaMCP) resolOrganismeMCP(id string) (organisme, *mcp.Result) {
	id = strings.TrimSpace(id)
	o, err := p.organismePerLlegir(id)
	if err != nil {
		var r mcp.Result
		switch {
		case errors.Is(err, errOrgNoHi), errors.Is(err, errOrgPeticio):
			r = fallada(errOrganismeNoTrobat, "organisme digital desconegut")
		default:
			r = fallada(errNoDisponible, "no s'ha pogut llegir el registre d'organismes digitals")
		}
		return organisme{}, &r
	}
	return o, nil
}

// organismeAturatDe refusa una mutació MCP si l'organisme indicat està
// pausat o hibernat.
func (p *portaMCP) organismeAturatDe(o organisme) *mcp.Result {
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

// ambOrganismeDe posa a la resposta el resum de l'organisme indicat.
func ambOrganismeDe(r mcp.Result, o organisme) mcp.Result {
	if r.Error {
		return r
	}
	if m, ok := r.Valor.(map[string]any); ok {
		m["organisme"] = map[string]any{"id": o.ID, "nom": o.Nom, "estat": o.Estat}
	}
	return r
}

// fitxerLeasesDe torna el fitxer de leases d'un organisme. L'inicial fa
// servir leases.json (compatibilitat amb v0.02.x i v0.03.x).
func fitxerLeasesDe(id string) string {
	if id == "" || id == organismeInicial {
		return fitxerLeases
	}
	return "organisme-" + id + "-leases.json"
}

func (p *portaMCP) fitxerLeasesActual() string {
	return fitxerLeasesDe(p.n.ambitMemoria(p.ambit))
}

// organismeDeProposta torna l'organisme d'una proposta (buit = inicial).
func organismeDeProposta(pr propostaMCP) string {
	if pr.OrganismeID == "" {
		return organismeInicial
	}
	return pr.OrganismeID
}

func organismeDeDescart(d descart) string {
	if d.Organisme == "" {
		return organismeInicial
	}
	return d.Organisme
}

// evidenciesValides neteja i valida les evidències d'una proposta.
func evidenciesValides(ev []string) ([]string, string) {
	if len(ev) > maxEvidencies {
		return nil, errArguments
	}
	out := make([]string, 0, len(ev))
	for _, s := range ev {
		s = strings.Join(strings.Fields(s), " ")
		if s == "" {
			continue
		}
		if !textValid(s, maxEvidencia, false) {
			return nil, errArguments
		}
		if teSecretOrganisme(s) {
			return nil, errSecret
		}
		out = append(out, s)
	}
	return out, ""
}

// descartesPerAssistent torna els descartes recents d'un organisme, el més
// recent primer, sense secrets reals, perquè els assistents aprenguin dels
// rebutjos del propietari i de les condicions «Reconsidera si…».
func (p *portaMCP) descartesPerAssistent(orgID string, max int) []map[string]any {
	out := []map[string]any{}
	f, err := p.n.carregaDescartes()
	if err != nil {
		return out
	}
	for i := len(f.Descartes) - 1; i >= 0 && len(out) < max; i-- {
		d := f.Descartes[i]
		if organismeDeDescart(d) != orgID {
			continue
		}
		m := map[string]any{"resum": amagaSecretRegla(d.Resum), "quan": d.Quan}
		if d.Assistent != "" {
			m["assistent"] = d.Assistent
		}
		if d.ReconsiderarSi != "" {
			m["reconsidera_si"] = amagaSecretRegla(d.ReconsiderarSi)
		}
		out = append(out, m)
	}
	return out
}
