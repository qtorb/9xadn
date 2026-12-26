//go:build !js

package main

// v0.04.0: consolidació local determinista (patró «dreaming» de Letta AI)
// sota aprovació humana. Un analitzador en Go pur, sense cap model, revisa la
// memòria i els descartes d'un organisme i proposa:
//
//  1. entrades core amb valid_until passat → passar a l'arxiu;
//  2. valors duplicats en claus diferents → arxivar el duplicat;
//  3. entrades core substituïdes (superseded_by apunta a una clau activa) → arxiu;
//  4. rebutjos repetits (≥ 2 descartes amb el mateix resum o «reconsidera_si»)
//     → promoure'ls a regla humana read_only.
//
// Mai no modifica res tot sol: només mostra propostes al panell, on la
// persona prem Aplica o Descarta.
//
//	GET  /api/organismes/consolidacio?id=<slug>
//	POST /api/organismes/consolidacio/aplica  {"id", "proposta", "accio": "aplica"|"descarta"}

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
)

const (
	fitxerConsolDescartades = "consolidacio-descartades.json"
	maxConsolDescartades    = 64 << 10
	maxPropostesConsol      = 50
)

type propostaConsolidacio struct {
	ID      string `json:"id"`
	Tipus   string `json:"tipus"` // caducada | duplicada | substituida | rebuig_repetit
	Accio   string `json:"accio"` // arxiva | crea_regla
	Clau    string `json:"clau,omitempty"`
	ClauRef string `json:"clau_ref,omitempty"`
	Valor   string `json:"valor,omitempty"`
	Regla   string `json:"regla,omitempty"`
	Comptes int    `json:"comptes,omitempty"`
}

type registreConsolDescartades struct {
	Versio      int                 `json:"versio"`
	Descartades map[string][]string `json:"descartades"`
}

func idPropostaConsol(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return "c-" + hex.EncodeToString(sum[:8])
}

func (n *node) carregaConsolDescartades() *registreConsolDescartades {
	buit := func() *registreConsolDescartades {
		return &registreConsolDescartades{Versio: 1, Descartades: map[string][]string{}}
	}
	raw, err := llegeixPrivat(n.casa, fitxerConsolDescartades)
	if err != nil || len(raw) > maxConsolDescartades {
		return buit()
	}
	f := &registreConsolDescartades{}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != 1 {
		return buit()
	}
	if f.Descartades == nil {
		f.Descartades = map[string][]string{}
	}
	return f
}

// analitzaConsolidacio calcula les propostes d'un organisme. No escriu res.
func (n *node) analitzaConsolidacio(id string) ([]propostaConsolidacio, error) {
	reg, err := n.carregaOrganismes()
	if err != nil {
		return nil, err
	}
	o := trobaOrganisme(reg, id)
	if o == nil {
		return nil, errOrgNoHi
	}
	p := &portaMCP{n: n, ambit: id}
	m, err := p.carregaMemoria()
	if err != nil {
		return nil, err
	}
	araT := n.ara()
	out := []propostaConsolidacio{}
	proposades := map[string]bool{}
	claus := slices.Sorted(maps.Keys(m.Entrades))

	// 1. Caducades encara a core.
	for _, k := range claus {
		x := m.Entrades[k]
		if tierDe(x) == tierCore && caducadaA(x, araT) {
			out = append(out, propostaConsolidacio{ID: idPropostaConsol("caducada", id, k, x.ValidUntil), Tipus: "caducada", Accio: "arxiva", Clau: k, Valor: retalla(amaga(x.Valor), 300)})
			proposades[k] = true
		}
	}
	// 3. Substituïdes per una clau activa.
	for _, k := range claus {
		x := m.Entrades[k]
		if tierDe(x) != tierCore || x.SupersededBy == "" || proposades[k] {
			continue
		}
		nova, ok := m.Entrades[x.SupersededBy]
		if !ok || tierDe(nova) != tierCore || caducadaA(nova, araT) {
			continue
		}
		out = append(out, propostaConsolidacio{ID: idPropostaConsol("substituida", id, k, x.SupersededBy), Tipus: "substituida", Accio: "arxiva", Clau: k, ClauRef: x.SupersededBy, Valor: retalla(amaga(x.Valor), 300)})
		proposades[k] = true
	}
	// 2. Valors duplicats en claus diferents (només core actives).
	perValor := map[string][]string{}
	for _, k := range claus {
		x := m.Entrades[k]
		v := normalitzaValor(x.Valor)
		if tierDe(x) != tierCore || v == "" || proposades[k] || caducadaA(x, araT) || x.SupersededBy != "" {
			continue
		}
		perValor[v] = append(perValor[v], k)
	}
	for _, v := range slices.Sorted(maps.Keys(perValor)) {
		ks := perValor[v]
		if len(ks) < 2 {
			continue
		}
		// Es conserva la primera clau (ordre alfabètic), o una de només lectura.
		conserva := ks[0]
		for _, k := range ks {
			if m.Entrades[k].NomesLectura {
				conserva = k
				break
			}
		}
		for _, k := range ks {
			if k == conserva || m.Entrades[k].NomesLectura {
				continue
			}
			out = append(out, propostaConsolidacio{ID: idPropostaConsol("duplicada", id, k, conserva, v), Tipus: "duplicada", Accio: "arxiva", Clau: k, ClauRef: conserva, Valor: retalla(amaga(m.Entrades[k].Valor), 300)})
			proposades[k] = true
		}
	}
	// 4. Rebutjos repetits.
	if f, err := n.carregaDescartes(); err == nil {
		grups := map[string][]descart{}
		ordre := []string{}
		for _, d := range f.Descartes {
			if organismeDeDescart(d) != id {
				continue
			}
			clauG := "r:" + normalitzaValor(d.Resum)
			if strings.TrimSpace(d.ReconsiderarSi) != "" {
				clauG = "c:" + normalitzaValor(d.ReconsiderarSi)
			}
			if clauG == "r:" {
				continue
			}
			if _, ok := grups[clauG]; !ok {
				ordre = append(ordre, clauG)
			}
			grups[clauG] = append(grups[clauG], d)
		}
		for _, g := range ordre {
			ds := grups[g]
			if len(ds) < 2 {
				continue
			}
			ult := ds[len(ds)-1]
			regla := "Do not repeat this rejected proposal: " + strings.TrimSpace(ult.Resum)
			if c := strings.TrimSpace(ult.ReconsiderarSi); c != "" {
				regla = "A proposal was rejected " + itoa(len(ds)) + " times. Reconsider only if: " + c
			}
			if len(regla) > maxTextRegla {
				regla = retalla(regla, maxTextRegla)
			}
			if teSecretOrganisme(regla) || !textOrganismeValid(regla, maxTextRegla, false) {
				continue
			}
			ja := false
			for _, r := range o.ReglesHumanes {
				if normalitzaValor(r.Regla) == normalitzaValor(regla) {
					ja = true
				}
			}
			if ja {
				continue
			}
			out = append(out, propostaConsolidacio{ID: idPropostaConsol("rebuig", id, g, regla), Tipus: "rebuig_repetit", Accio: "crea_regla", Regla: regla, Comptes: len(ds)})
		}
	}
	desc := n.carregaConsolDescartades().Descartades[id]
	filtrades := []propostaConsolidacio{}
	for _, pr := range out {
		if !slices.Contains(desc, pr.ID) && len(filtrades) < maxPropostesConsol {
			filtrades = append(filtrades, pr)
		}
	}
	return filtrades, nil
}

var errConsolNoHi = errors.New("aquesta proposta de consolidació ja no existeix")

// aplicaConsolidacio aplica o descarta una proposta, sempre per decisió humana.
func (n *node) aplicaConsolidacio(id, proposta, accio string) error {
	if !slugOrganismeValid(id) || proposta == "" || len(proposta) > 40 || (accio != "aplica" && accio != "descarta") {
		return errOrgPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	props, err := n.analitzaConsolidacio(id)
	if err != nil {
		return err
	}
	idx := slices.IndexFunc(props, func(p propostaConsolidacio) bool { return p.ID == proposta })
	if idx < 0 {
		return errConsolNoHi
	}
	pr := props[idx]
	if accio == "descarta" {
		f := n.carregaConsolDescartades()
		f.Descartades[id] = append(f.Descartades[id], pr.ID)
		if len(f.Descartades[id]) > 200 {
			f.Descartades[id] = f.Descartades[id][len(f.Descartades[id])-200:]
		}
		return desaJSON(n.casa, fitxerConsolDescartades, f)
	}
	switch pr.Accio {
	case "arxiva":
		p := &portaMCP{n: n, ambit: id}
		m, err := p.carregaMemoria()
		if err != nil {
			return err
		}
		x, ok := m.Entrades[pr.Clau]
		if !ok {
			return errConsolNoHi
		}
		abans := x
		x.Tier = tierArchive
		x.Actualitzat = ara(n.ara())
		x.NodeOrigen = n.cfg.Node
		histAbans := n.ambitHist
		n.ambitHist = id
		n.afegeixVersio(abans, motiuActualitzada)
		n.ambitHist = histAbans
		m.Entrades[pr.Clau] = x
		if err := desaJSON(n.casa, fitxerMemoriaDe(id, "memoria"), m); err != nil {
			return err
		}
		n.anotaDecisio(decisioHarness{OrganismeID: id, Agent: autorHuma, Eina: "consolidacio", Resultat: resPermes, Regla: reglaOK, Detall: "archived " + pr.Clau + " (" + pr.Tipus + ")"}, false)
		return nil
	case "crea_regla":
		reg, err := n.carregaOrganismes()
		if err != nil {
			return err
		}
		o := trobaOrganisme(reg, id)
		if o == nil {
			return errOrgNoHi
		}
		if len(o.ReglesHumanes) >= maxReglesHumanes {
			return errOrgReglesTop
		}
		o.ReglesHumanes = append(o.ReglesHumanes, reglaHumana{ID: idReglaNou(), Titol: "Learned from repeated rejections", Regla: pr.Regla, ActualitzatEl: ara(n.ara())})
		n.marcaCanviOrganisme(o)
		if err := n.desaOrganismes(reg); err != nil {
			return err
		}
		n.anotaDecisio(decisioHarness{OrganismeID: id, Agent: autorHuma, Eina: "consolidacio", Resultat: resPermes, Regla: reglaOK, Detall: "human rule created from repeated rejections"}, false)
		return nil
	}
	return errOrgPeticio
}

func (p *panell) registraConsolidacio(m *http.ServeMux) {
	m.HandleFunc("GET /api/organismes/consolidacio", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if !slugOrganismeValid(id) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "id no vàlid", "codi": "peticio"})
			return
		}
		deixa, err := p.n.pany()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "node ocupat"})
			return
		}
		props, err := p.n.analitzaConsolidacio(id)
		deixa()
		if err != nil {
			st, codi := codiErrorOrganisme(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		escriuResp(w, http.StatusOK, map[string]any{"organisme": id, "propostes": props, "total": len(props)})
	})
	m.HandleFunc("POST /api/organismes/consolidacio/aplica", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			ID       string `json:"id"`
			Proposta string `json:"proposta"`
			Accio    string `json:"accio"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		id := strings.TrimSpace(cos.ID)
		if err := p.n.aplicaConsolidacio(id, cos.Proposta, cos.Accio); err != nil {
			if errors.Is(err, errConsolNoHi) {
				escriuResp(w, http.StatusNotFound, map[string]string{"error": err.Error(), "codi": "no_trobat"})
				return
			}
			st, codi := codiErrorOrganisme(err)
			escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
			return
		}
		deixa, err := p.n.pany()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "node ocupat"})
			return
		}
		props, err := p.n.analitzaConsolidacio(id)
		deixa()
		if err != nil {
			props = []propostaConsolidacio{}
		}
		escriuResp(w, http.StatusOK, map[string]any{"ok": true, "propostes": props, "total": len(props)})
	})
}
