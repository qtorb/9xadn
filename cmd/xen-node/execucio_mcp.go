//go:build !js

package main

// Eina MCP 9x_comprova_executa: el model proposa una comprovació declarada;
// el harness comprova capacitats, Atura tot, pausa, límits i SSRF, i només
// llavors fa la lectura HTTP de només lectura.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/qtorb/9xadn/adapter/mcp"
	"github.com/qtorb/9xadn/adapter/telemetria"
)

const (
	errCapacitatsInactives = "capacitats_inactives"
	errLimitExecucio       = "limit_execucio"
	errComprovacio         = "comprovacio_desconeguda"
	maxExecHora            = 30
	maxExecConcurrent      = 2
	einaComprovaExecuta    = "9x_comprova_executa"
)

func (n *node) asseguraLimitsExec() {
	if n.execHores == nil {
		n.execHores = map[string][]time.Time{}
	}
	if n.execConc == nil {
		n.execConc = map[string]int{}
	}
}

func (n *node) reservaExecucio(orgID string) error {
	n.execMu.Lock()
	defer n.execMu.Unlock()
	n.asseguraLimitsExec()
	araT := n.ara()
	finestra := araT.Add(-time.Hour)
	prev := n.execHores[orgID]
	nets := prev[:0]
	for _, t := range prev {
		if t.After(finestra) {
			nets = append(nets, t)
		}
	}
	if len(nets) >= maxExecHora {
		n.execHores[orgID] = nets
		return errOrgPeticio
	}
	if n.execConc[orgID] >= maxExecConcurrent {
		n.execHores[orgID] = nets
		return errOrgMassa
	}
	n.execHores[orgID] = append(nets, araT)
	n.execConc[orgID]++
	return nil
}

func (n *node) alliberaExecucio(orgID string) {
	n.execMu.Lock()
	defer n.execMu.Unlock()
	n.asseguraLimitsExec()
	if n.execConc[orgID] > 0 {
		n.execConc[orgID]--
	}
}

func (p *portaMCP) afegeixExecucioMCP(dst map[string]any, o organisme) {
	if dst == nil || o.Execucio == nil {
		return
	}
	dst["execucio"] = vistaExecucioMCP(o, p.n.execucioActiva(o.ID))
}

func (p *portaMCP) callComprovaExecuta(ctx context.Context, args json.RawMessage) mcp.Result {
	p.mu.Lock()
	deixa, err := p.n.pany()
	if err != nil {
		p.mu.Unlock()
		return fallada(errNoDisponible, "node ocupat")
	}
	if ref := p.einaPermesaPerOrganisme(einaComprovaExecuta, args); ref != nil {
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: ref.Valor, err: ref.Error})
		deixa()
		p.mu.Unlock()
		return *ref
	}

	var in struct {
		Agent       string `json:"agent"`
		Organisme   string `json:"organisme"`
		Comprovacio string `json:"comprovacio"`
		URL         string `json:"url"`
	}
	if !arguments(args, &in) || !agentValid(in.Agent) || !idExecucioValid(strings.TrimSpace(in.Comprovacio)) {
		r := fallada(errArguments, "cal agent i comprovacio vàlids")
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: r.Valor, err: true})
		deixa()
		p.mu.Unlock()
		return r
	}
	in.Comprovacio = strings.TrimSpace(in.Comprovacio)
	in.URL = strings.TrimSpace(in.URL)
	if in.URL != "" && (len(in.URL) > maxURLExec || teSecret(in.URL)) {
		r := fallada(errArguments, "url no vàlida")
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: r.Valor, err: true})
		deixa()
		p.mu.Unlock()
		return r
	}

	org, refOrg := p.resolOrganismeMCP(in.Organisme)
	if refOrg != nil {
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: refOrg.Valor, err: true})
		deixa()
		p.mu.Unlock()
		return *refOrg
	}
	if ref := p.organismeAturatDe(org); ref != nil {
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: ref.Valor, err: true})
		deixa()
		p.mu.Unlock()
		return *ref
	}
	if org.Execucio == nil || !p.n.execucioActiva(org.ID) {
		r := fallada(errCapacitatsInactives, "les capacitats d'execució d'aquest organisme estan inactives: el propietari les ha d'activar des del panell de 9xADN")
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: r.Valor, err: true})
		deixa()
		p.mu.Unlock()
		return r
	}
	comp := trobaComprovacio(org.Execucio, in.Comprovacio)
	if comp == nil || !tipusComprovacioValid(comp.Tipus) {
		r := fallada(errComprovacio, "comprovació desconeguda")
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: r.Valor, err: true})
		deixa()
		p.mu.Unlock()
		return r
	}
	rawURL := comp.URL
	if in.URL != "" {
		if !urlExecValida(in.URL, org.Execucio.DominisAutoritzats) {
			r := fallada(errArguments, "url no autoritzada")
			p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: r.Valor, err: true})
			deixa()
			p.mu.Unlock()
			return r
		}
		rawURL = in.URL
	}
	if tipusNecessitaURL(comp.Tipus) && rawURL == "" {
		r := fallada(errArguments, "cal url")
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: r.Valor, err: true})
		deixa()
		p.mu.Unlock()
		return r
	}

	b, e, l, refKill := p.escriptura(ctx)
	if refKill != nil {
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: refKill.Valor, err: true})
		deixa()
		p.mu.Unlock()
		return *refKill
	}
	_ = l
	_ = e
	_ = b.Tanca()

	if err := p.n.reservaExecucio(org.ID); err != nil {
		r := fallada(errLimitExecucio, "s'ha assolit el límit de comprovacions d'aquest organisme")
		p.registraDecisioMCP(einaComprovaExecuta, args, mcpResultat{valor: r.Valor, err: true})
		deixa()
		p.mu.Unlock()
		return r
	}

	inclou := append([]string{}, comp.Inclou...)
	dominis := append([]string{}, org.Execucio.DominisAutoritzats...)
	desa := comp.DesaEvidencia
	compID := comp.ID
	tipus := comp.Tipus
	orgID := org.ID
	agent := in.Agent
	deixa()
	p.mu.Unlock()

	defer p.n.alliberaExecucio(orgID)

	inici := time.Now()
	var res *resultatAudit
	var errAudit error
	var evidWifi *resultatWifi
	var evidWeb *resultatWebAudit
	var evidDef any
	switch tipus {
	case tipusWifiPosture:
		evidWifi, errAudit = executaWifiPosture(ctx, rawURL, dominis, nil)
	case tipusWebLaunchAudit:
		evidWeb, errAudit = executaWebLaunchAudit(ctx, rawURL, dominis)
	case tipusHTTPAudit:
		res, errAudit = executaHTTPAudit(ctx, rawURL, inclou, dominis)
	case tipusAIProcesses:
		var r *resultatProcessos
		r, errAudit = executaAIProcesses(ctx, p.n)
		evidDef = r
		if errAudit == nil {
			desaResultatDefensa(p.n, tipus, r)
		}
	case tipusAIPorts:
		var r *resultatPorts
		r, errAudit = executaAIPorts(ctx, p.n)
		evidDef = r
		if errAudit == nil {
			desaResultatDefensa(p.n, tipus, r)
		}
	case tipusAIConnections:
		var r *resultatConnexions
		r, errAudit = executaAIConnections(ctx, p.n)
		evidDef = r
		if errAudit == nil {
			desaResultatDefensa(p.n, tipus, r)
		}
	default:
		p.mu.Lock()
		defer p.mu.Unlock()
		deixa2, err := p.n.pany()
		if err != nil {
			return fallada(errNoDisponible, "node ocupat")
		}
		defer deixa2()
		return fallada(errComprovacio, "comprovació desconeguda")
	}
	durada := time.Since(inici)

	p.mu.Lock()
	defer p.mu.Unlock()
	deixa2, err := p.n.pany()
	if err != nil {
		return fallada(errNoDisponible, "node ocupat")
	}
	defer deixa2()

	domini := ""
	if u, e := url.Parse(rawURL); e == nil {
		domini = strings.ToLower(u.Hostname())
	}
	estatHTTP := 0
	if res != nil {
		estatHTTP = res.Estat
	}

	sensor := tipus
	if sensor != tipusWifiPosture && sensor != tipusWebLaunchAudit && sensor != tipusHTTPAudit {
		sensor = ""
	}
	if errAudit != nil {
		if sensor != "" {
			p.n.registraTelemetria(telemetria.EventExplorationRun, map[string]string{"sensor": sensor, "result": "failed"})
		}
		p.n.telemetriaErrorSensor(errAudit)
		codi := errAudit.Error()
		switch errAudit {
		case errAuditSSRF, errAuditURL:
			codi = "destinacio_no_permesa"
		case errAuditTemps:
			codi = errAuditTemps.Error()
		case errAuditMida:
			codi = errAuditMida.Error()
		case errAuditRedirect:
			codi = errAuditRedirect.Error()
		default:
			codi = "auditoria_fallida"
		}
		p.n.anotaDecisio(decisioHarness{OrganismeID: orgID, Agent: agent, Eina: einaComprovaExecuta, Resultat: resDenegat, Regla: codi,
			Detall: fmt.Sprintf("domini=%s estat=%d durada_ms=%d", domini, estatHTTP, durada.Milliseconds())}, false)
		return fallada(codi, "la comprovació no s'ha pogut completar")
	}

	out := map[string]any{
		"etiqueta":    etiquetaEvidencia,
		"nota":        notaDadesAudit,
		"dades":       true,
		"comprovacio": compID,
		"tipus":       tipus,
		"url":         rawURL,
	}
	switch tipus {
	case tipusWifiPosture:
		out["etiqueta"] = etiquetaEvidence
		out["evidencia"] = evidWifi
		if evidWifi != nil {
			estatHTTP = 0
		}
	case tipusWebLaunchAudit:
		out["etiqueta"] = etiquetaEvidence
		out["evidencia"] = evidWeb
		if evidWeb != nil {
			estatHTTP = evidWeb.Fail
		}
	case tipusAIProcesses, tipusAIPorts, tipusAIConnections:
		out["etiqueta"] = etiquetaEvidence
		out["evidencia"] = resumDefensa(tipus, evidDef)
		out["nota"] = notaDefensa
	case tipusHTTPAudit:
		out["evidencia"] = res
	default:
		return fallada(errComprovacio, "comprovació desconeguda")
	}
	if sensor != "" {
		p.n.registraTelemetria(telemetria.EventExplorationRun, map[string]string{"sensor": sensor, "result": "ok"})
	}

	org2, err := p.organismePerLlegir(orgID)
	if err != nil {
		return fallada(errNoDisponible, "organismes")
	}
	pol, assistent := p.politicaPerPorta(org2)
	if pol.restringeix() {
		redactaArbre(out, pol)
		if desa {
			_ = assistent
		}
	}

	clauEv := ""
	desada := false
	if desa {
		if b2, e2, l2, ref2 := p.escriptura(ctx); ref2 != nil {
			out["evidencia_desada"] = false
			out["evidencia_motiu"] = "aturat"
		} else {
			_ = l2
			_ = e2
			_ = b2.Tanca()
			ambitAbans := p.ambit
			p.ambit = orgID
			text := textEvidencia(compID, rawURL, res)
			switch tipus {
			case tipusWifiPosture:
				text = textEvidenciaWifi(compID, evidWifi)
			case tipusWebLaunchAudit:
				text = textEvidenciaWeb(compID, rawURL, evidWeb)
			case tipusAIProcesses, tipusAIPorts, tipusAIConnections:
				text = textEvidenciaDefensa(compID, tipus, evidDef)
			}
			if pol.restringeix() {
				text, _ = pol.redacta(text)
			}
			clauEv = "evidencia/" + compID + "/" + p.n.ara().UTC().Format("20060102-150405")
			desada = p.desaEvidenciaExec(clauEv, text)
			p.ambit = ambitAbans
			out["evidencia_desada"] = desada
			if desada {
				out["evidencia_clau"] = clauEv
			}
		}
	}

	p.n.anotaDecisio(decisioHarness{OrganismeID: orgID, Agent: agent, Eina: einaComprovaExecuta, Resultat: resPermes, Regla: reglaOK,
		Detall: fmt.Sprintf("domini=%s estat=%d durada_ms=%d", domini, estatHTTP, durada.Milliseconds())}, false)

	return ambOrganismeDe(reixit(out), org2)
}

func redactaArbre(v any, pol politicaEfectiva) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if s, ok := val.(string); ok {
				x[k], _ = pol.redacta(s)
			} else {
				redactaArbre(val, pol)
			}
		}
	case []any:
		for i, val := range x {
			if s, ok := val.(string); ok {
				x[i], _ = pol.redacta(s)
			} else {
				redactaArbre(val, pol)
			}
		}
	case *resultatAudit:
		if x == nil {
			return
		}
		raw, _ := json.Marshal(x)
		var m map[string]any
		if json.Unmarshal(raw, &m) == nil {
			redactaArbre(m, pol)
			b, _ := json.Marshal(m)
			_ = json.Unmarshal(b, x)
		}
	}
}

func (p *portaMCP) desaEvidenciaExec(clau, valor string) bool {
	if !textValid(clau, maxClauMemoria, false) || !textValid(valor, maxValorMemoria, true) {
		return false
	}
	if teSecret(clau, valor) {
		valor = etiquetaEvidencia + " " + notaDadesAudit + "\n[amagat]"
	}
	m, err := p.carregaMemoria()
	if err != nil {
		return false
	}
	if prev, ok := m.Entrades[clau]; ok {
		_ = prev
		return false // mai sobreescriure
	}
	if len(m.Entrades) >= maxEntradesMem {
		return false
	}
	sum := sha256.Sum256([]byte(valor))
	m.Entrades[clau] = entradaMemoria{
		Clau: clau, Valor: valor, Autor: "xen-node", NodeOrigen: p.n.cfg.Node,
		Actualitzat: ara(p.n.ara()), Versio: 1, SHA256: hex.EncodeToString(sum[:]), Tier: tierArchive,
	}
	return desaJSON(p.n.casa, p.fitxerMemoriaActual(), m) == nil
}
