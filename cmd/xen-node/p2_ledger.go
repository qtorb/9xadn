//go:build !js

package main

// v0.04.0: Coverage Ledger / registre de decisions del harness local (patró
// Game Master de Concordia). Cada decisió de governança de xen-node queda
// anotada en un fitxer local només d'afegir, amb límit circular:
// harness-decisions.json (0600, lectura amb Lstat sense seguir enllaços,
// escriptura atòmica, ≤ 256 KiB i ≤ 300 entrades). Mai secrets: el detall es
// neteja abans de desar-lo. Només local: cap xarxa ni telemetria.

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	fitxerHarness   = "harness-decisions.json"
	maxHarnessBytes = 256 << 10
	maxHarnessEntr  = 300
	maxDetallLedger = 240

	resPermes  = "permes"
	resDenegat = "denegat"
	resPendent = "pendent"

	reglaOK              = "ok"
	reglaAturaTot        = "atura_tot"
	reglaOrgPausat       = "organisme_pausat"
	reglaOrgHibernat     = "organisme_hibernat"
	reglaReadOnly        = "regla_read_only"
	reglaSecret          = "secret_detectat"
	reglaLeaseConflicte  = "lease_conflicte"
	reglaEinaNoPermesa   = "politica_eina_no_permesa"
	reglaGuardian        = "guardian_contradiccio"
	reglaAprovacioHumana = "aprovacio_humana_requerida"
	reglaEvidencia       = "evidencia_requerida"
	reglaOrgNoActiu      = "organisme_no_actiu"
	reglaArguments       = "arguments_no_valids"
	reglaNoDisponible    = "estat_no_disponible"
)

type decisioHarness struct {
	Quan        string   `json:"quan"`
	OrganismeID string   `json:"organisme_id"`
	Agent       string   `json:"agent,omitempty"`
	Eina        string   `json:"eina"`
	Resultat    string   `json:"resultat"`
	Regla       string   `json:"regla"`
	Detall      string   `json:"detall,omitempty"`
	Evidencies  []string `json:"evidencies,omitempty"`
}

type registreHarness struct {
	Versio    int              `json:"versio"`
	Decisions []decisioHarness `json:"decisions"`
}

func (n *node) carregaHarness() (*registreHarness, error) {
	f := &registreHarness{Versio: 1, Decisions: []decisioHarness{}}
	raw, err := llegeixPrivat(n.casa, fitxerHarness)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxHarnessBytes {
		return nil, ErrFitxerNoSegur
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != 1 {
		return nil, ErrFitxerNoSegur
	}
	if f.Decisions == nil {
		f.Decisions = []decisioHarness{}
	}
	return f, nil
}

// netejaDetallLedger treu secrets reals i paraules sensibles del detall i el retalla.
func netejaDetallLedger(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return ""
	}
	if perimetreConteSecretOSensible(s) {
		return "[amagat]"
	}
	return retalla(s, maxDetallLedger)
}

func perimetreConteSecretOSensible(s string) bool { return teSecret(s) }

// anotaDecisio afegeix una decisió al registre. Els errors d'escriptura no
// afecten mai la decisió mateixa. Es crida amb el pany del node agafat
// (crides MCP) o el pren ell mateix si ambPany és cert.
func (n *node) anotaDecisio(d decisioHarness, ambPany bool) {
	if ambPany {
		deixa, err := n.pany()
		if err != nil {
			return
		}
		defer deixa()
	}
	f, err := n.carregaHarness()
	if err != nil {
		if !errors.Is(err, ErrFitxerNoSegur) {
			return
		}
		// Fitxer malmès o enllaçat: no s'hi escriu a sobre si és un enllaç.
		if fi, e := os.Lstat(n.casa + string(os.PathSeparator) + fitxerHarness); e == nil && !fi.Mode().IsRegular() {
			return
		}
		f = &registreHarness{Versio: 1, Decisions: []decisioHarness{}}
	}
	if d.Quan == "" {
		d.Quan = ara(n.ara())
	}
	if !agentValid(d.Agent) {
		d.Agent = ""
	}
	d.Detall = netejaDetallLedger(d.Detall)
	ev := []string{}
	for _, e := range d.Evidencies {
		if e = netejaDetallLedger(e); e != "" && len(ev) < maxEvidencies {
			ev = append(ev, e)
		}
	}
	if len(ev) == 0 {
		ev = nil
	}
	d.Evidencies = ev
	d.Eina = retalla(d.Eina, 64)
	d.OrganismeID = retalla(d.OrganismeID, 48)
	f.Decisions = append(f.Decisions, d)
	if len(f.Decisions) > maxHarnessEntr {
		f.Decisions = f.Decisions[len(f.Decisions)-maxHarnessEntr:]
	}
	for {
		raw, err := json.MarshalIndent(f, "", "  ")
		if err != nil {
			return
		}
		if len(raw)+1 <= maxHarnessBytes || len(f.Decisions) <= 1 {
			_ = escriuPrivat(n.casa, fitxerHarness, append(raw, '\n'))
			return
		}
		f.Decisions = f.Decisions[len(f.Decisions)/4+1:]
	}
}

// anotaLectura anota qui ha llegit la memòria (l'assistent normalitzat, mai el
// nom lliure del client), sense clau, cerca ni contingut. Com a màxim una
// entrada per assistent, organisme i hora: el registre és circular i les
// lectures no n'han de fer fora les decisions. Es crida amb el pany agafat.
func (p *portaMCP) anotaLectura(res map[string]any) {
	if _, filtrada := res["acces_aplicat"]; filtrada {
		return // memoriaLlegeix ja l'ha anotada com a lectura_filtrada
	}
	org, _ := res["organisme"].(map[string]any)
	id, _ := org["id"].(string)
	assistent, ambigu := p.assistentsPerAcces()
	if ambigu {
		assistent = assistentsDiversos
	}
	d := decisioHarness{OrganismeID: id, Agent: assistent, Eina: "9x_memoria_llegeix", Resultat: resPermes, Regla: reglaOK}
	araT := p.n.ara()
	if f, err := p.n.carregaHarness(); err == nil {
		for _, x := range f.Decisions {
			if x.OrganismeID != d.OrganismeID || x.Agent != d.Agent || x.Eina != d.Eina || x.Resultat != d.Resultat || x.Regla != d.Regla {
				continue
			}
			if t, ok := instant(x.Quan); ok && !t.After(araT) && araT.Sub(t) < time.Hour {
				return
			}
		}
	}
	p.n.anotaDecisio(d, false)
}

// registraDecisioMCP anota el resultat d'una crida MCP. Es crida amb el pany agafat.
func (p *portaMCP) registraDecisioMCP(name string, args json.RawMessage, r mcpResultat) {
	if name == "9x_memoria_llegeix" && !r.err {
		if res, ok := r.valor.(map[string]any); ok {
			p.anotaLectura(res)
		}
		return
	}
	var in struct {
		Agent      string   `json:"agent"`
		Organisme  string   `json:"organisme"`
		Clau       string   `json:"clau"`
		Recurs     string   `json:"recurs"`
		Evidencies []string `json:"evidencies"`
	}
	_ = json.Unmarshal(args, &in)
	orgID := strings.TrimSpace(in.Organisme)
	org := organisme{}
	if o, err := p.organismePerLlegir(orgID); err == nil {
		org = o
		orgID = o.ID
	} else if !slugOrganismeValid(orgID) {
		orgID = ""
	}
	d := decisioHarness{OrganismeID: orgID, Agent: in.Agent, Eina: name, Resultat: resPermes, Regla: reglaOK}
	m, _ := r.valor.(map[string]any)
	codi, _ := m["error"].(string)
	detall, _ := m["detall"].(string)
	if r.err {
		d.Resultat = resDenegat
		switch codi {
		case errAturat:
			d.Regla = reglaAturaTot
		case errOrganismeAturat:
			d.Regla = reglaOrgNoActiu
			if org.Estat == estatOrgPausat {
				d.Regla = reglaOrgPausat
			} else if org.Estat == estatOrgHibernat {
				d.Regla = reglaOrgHibernat
			}
		case errNomesLectura:
			d.Regla = reglaReadOnly
		case errSecret:
			d.Regla = reglaSecret
		case errEinaNoPermesa:
			d.Regla = reglaEinaNoPermesa
		case errContradiccio:
			d.Regla = reglaGuardian
		case errEvidenciaRequerida:
			d.Regla = reglaEvidencia
		case errNoDisponible, errCalBustia:
			d.Regla = reglaNoDisponible
		case "":
			d.Regla = reglaArguments
			if motiu, ok := m["motiu"].(string); ok {
				detall = motiu
			}
		default:
			d.Regla = codi
		}
		if codi != "" {
			// El detall és el codi estable; el missatge complet (en català,
			// com la resta de missatges MCP) ja el rep l'assistent.
			detall = codi
		}
	} else {
		switch name {
		case "9x_intent_reclama":
			if c, _ := m["conflicte"].(bool); c {
				d.Resultat, d.Regla = resDenegat, reglaLeaseConflicte
				detall = "lease_conflicte"
			}
		case "9x_accio_proposa":
			d.Resultat, d.Regla = resPendent, reglaAprovacioHumana
			d.Evidencies = in.Evidencies
		}
	}
	if detall == "" {
		switch {
		case in.Clau != "":
			detall = "key " + in.Clau
		case in.Recurs != "":
			detall = "resource " + in.Recurs
		}
	}
	d.Detall = detall
	p.n.anotaDecisio(d, false)
}

type mcpResultat struct {
	valor any
	err   bool
}

func (p *panell) registraHarness(m *http.ServeMux) {
	m.HandleFunc("GET /api/harness-decisions", func(w http.ResponseWriter, r *http.Request) {
		org := strings.TrimSpace(r.URL.Query().Get("organisme"))
		if org != "" && !slugOrganismeValid(org) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "organisme no vàlid", "codi": "peticio"})
			return
		}
		limit := 50
		if s := r.URL.Query().Get("limit"); s != "" {
			v, err := strconv.Atoi(s)
			if err != nil || v < 1 || v > maxHarnessEntr {
				escriuResp(w, http.StatusBadRequest, map[string]string{"error": "limit no vàlid", "codi": "peticio"})
				return
			}
			limit = v
		}
		deixa, err := p.n.pany()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "node ocupat"})
			return
		}
		f, err := p.n.carregaHarness()
		deixa()
		if err != nil {
			escriuResp(w, http.StatusInternalServerError, map[string]string{"error": "no s'ha pogut llegir el registre de governança"})
			return
		}
		out := []decisioHarness{}
		for i := len(f.Decisions) - 1; i >= 0 && len(out) < limit; i-- {
			d := f.Decisions[i]
			if org != "" && d.OrganismeID != org {
				continue
			}
			out = append(out, d)
		}
		escriuResp(w, http.StatusOK, map[string]any{"decisions": out, "total": len(out)})
	})
}
