//go:build !js

package main

// v0.04.0: comportament real de les plantilles.
//
//   - Política d'eines per organisme (eines_permeses): una eina MCP no
//     llistada es refusa amb politica_eina_no_permesa.
//   - Project / Client Guardian (vigila_contradiccions): sobreescriure una
//     decisió activa de preu, cost, abast, termini o decisió amb un valor
//     diferent, sense superseded_by, es refusa amb contradiccio_detectada i
//     es demana a l'assistent que proposi el canvi amb 9x_accio_proposa i
//     evidències (aprovació humana).

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/adapter/mcp"
)

// einaPermesaPerOrganisme aplica eines_permeses de l'organisme destinatari.
func (p *portaMCP) einaPermesaPerOrganisme(name string, args json.RawMessage) *mcp.Result {
	if !slices.Contains(einesMCP, name) {
		return nil
	}
	var in struct {
		Organisme string `json:"organisme"`
	}
	_ = json.Unmarshal(args, &in)
	o, err := p.organismePerLlegir(strings.TrimSpace(in.Organisme))
	if err != nil || o.einaPermesa(name) {
		return nil
	}
	r := fallada(errEinaNoPermesa, "l'organisme digital «"+o.Nom+"» no permet l'eina "+name+": el propietari ha limitat les eines MCP d'aquest organisme des de la seva governança")
	return &r
}

var paraulesDecisio = []string{"preu", "price", "cost", "abast", "scope", "decisio", "decisió", "decision", "termini", "deadline", "precio", "alcance", "decisión"}

func clauDeDecisio(clau string) bool {
	k := strings.ToLower(clau)
	for _, w := range paraulesDecisio {
		if strings.Contains(k, w) {
			return true
		}
	}
	return false
}

func normalitzaValor(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// contradiccioGuardian refusa sobreescriure una decisió activa amb un valor diferent.
func (p *portaMCP) contradiccioGuardian(m *fitxerMemoriaJSON, prev entradaMemoria, clau, valor string, supersededBy *string) *mcp.Result {
	if !clauDeDecisio(clau) || normalitzaValor(prev.Valor) == normalitzaValor(valor) {
		return nil
	}
	araT := p.n.ara()
	if caducadaA(prev, araT) || prev.SupersededBy != "" || tierDe(prev) == tierArchive {
		return nil
	}
	if supersededBy != nil && strings.TrimSpace(*supersededBy) != "" {
		return nil
	}
	existent := prev.Valor
	if teSecret(existent) {
		existent = "[amagat]"
	}
	existent = retalla(existent, 300)
	// Decisions actives relacionades (mateixa família de claus), com a evidència.
	relacionades := []string{}
	for _, k := range slices.Sorted(maps.Keys(m.Entrades)) {
		if k != clau && clauDeDecisio(k) && len(relacionades) < 5 {
			relacionades = append(relacionades, k)
		}
	}
	detall := "contradicció detectada pel Project / Client Guardian: la decisió desada «" + clau + "» diu «" + existent + "» i vols desar-hi un valor diferent. No s'ha canviat res. Si el canvi és necessari, proposa'l al propietari amb 9x_accio_proposa indicant el valor actual, el nou valor i les evidències; o, si la decisió ja ha estat substituïda, torna-ho a desar indicant «superseded_by»."
	r := fallada(errContradiccio, detall)
	if mm, ok := r.Valor.(map[string]any); ok {
		mm["clau"] = clau
		mm["valor_actual"] = existent
		if len(relacionades) > 0 {
			mm["decisions_relacionades"] = relacionades
		}
	}
	return &r
}
