//go:build !js

package main

// Exploració programada de només lectura (v0.04.7). Un goroutine de fons
// executa les comprovacions Level-A declarades, calcula un SHA-256 canònic
// de les troballes i, si canvien, desa [EVIDENCE] a la memòria de
// l'organisme. Mai no altera les regles humanes read_only.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/qtorb/9xadn/adapter/telemetria"
)

const (
	pasSchedulerExplora = 15 * time.Second
	fitxerWifiBase      = "wifi-baseline.json"
	maxWifiBase         = 32 << 10
)

type motorExplora struct {
	n      *node
	mu     sync.Mutex
	enCurs map[string]bool
}

func nouMotorExplora(n *node) *motorExplora {
	return &motorExplora{n: n, enCurs: map[string]bool{}}
}

func (m *motorExplora) provaBloqueig(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.enCurs[id] {
		return false
	}
	m.enCurs[id] = true
	return true
}

func (m *motorExplora) allibera(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.enCurs, id)
}

func hashTroballes(v any) (string, []byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", nil, err
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return "", nil, err
	}
	generic = treuCampsVolatils(generic)
	raw, err = json.Marshal(generic)
	if err != nil {
		return "", nil, err
	}
	can, err := jsonCanonic(raw)
	if err != nil {
		sum := sha256.Sum256(raw)
		return hex.EncodeToString(sum[:]), raw, nil
	}
	sum := sha256.Sum256(can)
	return hex.EncodeToString(sum[:]), can, nil
}

func treuCampsVolatils(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			switch k {
			case "durada_ms", "DuradaMS", "ttfb_ms", "pid", "ppid", "PID", "PPID", "mostres", "quan", "mostra":
				continue
			}
			if s, ok := val.(string); ok {
				out[k] = treuTTFB(s)
				continue
			}
			out[k] = treuCampsVolatils(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = treuCampsVolatils(val)
		}
		return out
	case string:
		return treuTTFB(x)
	default:
		return v
	}
}

func treuTTFB(s string) string {
	for {
		i := strings.Index(s, "ttfb_ms=")
		if i < 0 {
			return s
		}
		j := i + len("ttfb_ms=")
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		s = strings.TrimSpace(s[:i] + s[j:])
	}
}

func (n *node) carregaWifiBase() map[string]liniaBaseWifi {
	out := map[string]liniaBaseWifi{}
	raw, err := llegeixPrivat(n.casa, fitxerWifiBase)
	if err != nil {
		return out
	}
	if len(raw) > maxWifiBase {
		return out
	}
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]liniaBaseWifi{}
	}
	return out
}

func (n *node) desaWifiBase(m map[string]liniaBaseWifi) {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return
	}
	_ = escriuPrivat(n.casa, fitxerWifiBase, append(raw, '\n'))
}

func (n *node) desaEvidenciaOrganisme(orgID, clau, valor string) bool {
	p := &portaMCP{n: n, ambit: orgID}
	return p.desaEvidenciaExec(clau, valor)
}

type resultatExplora struct {
	Organisme string         `json:"organisme"`
	Hash      string         `json:"hash"`
	Canvi     bool           `json:"canvi"`
	Resum     string         `json:"resum"`
	Troballes map[string]any `json:"troballes"`
}

func (n *node) aturaTotActiu() bool {
	if n.bustiaFons == "" {
		return false
	}
	return n.aturatAra(context.Background(), n.bustiaFons)
}

func (n *node) exploraOrganisme(ctx context.Context, orgID string, motor *motorExplora) (*resultatExplora, error) {
	if n.aturaTotActiu() {
		return nil, errOrgPeticio
	}
	if motor != nil && !motor.provaBloqueig(orgID) {
		return nil, errOrgPeticio
	}
	if motor != nil {
		defer motor.allibera(orgID)
	}

	deixa, err := n.pany()
	if err != nil {
		return nil, err
	}
	reg, err := n.carregaOrganismes()
	if err != nil {
		deixa()
		return nil, err
	}
	o := trobaOrganisme(reg, orgID)
	if o == nil {
		deixa()
		return nil, errOrgNoHi
	}
	if o.Estat != estatOrgActiu {
		deixa()
		return nil, errOrgPeticio
	}
	if o.Execucio == nil || o.Execucio.Exploracio == nil {
		deixa()
		return nil, errOrgPeticio
	}
	if !n.execucioActivaSensePany(orgID) {
		deixa()
		return nil, errOrgPeticio
	}
	copia := copiaExecucio(o.Execucio)
	deixa()

	ids := copia.Exploracio.Comprovacions
	if len(ids) == 0 {
		for _, c := range copia.Comprovacions {
			ids = append(ids, c.ID)
		}
	}
	troballes := map[string]any{}
	bases := n.carregaWifiBase()
	for _, id := range ids {
		c := trobaComprovacio(copia, id)
		if c == nil {
			continue
		}
		switch c.Tipus {
		case tipusAIProcesses:
			r, err := executaAIProcesses(ctx, n)
			if err != nil {
				troballes[id] = map[string]any{"error": err.Error()}
			} else {
				desaResultatDefensa(n, c.Tipus, r)
				troballes[id] = resumDefensa(c.Tipus, r)
			}
		case tipusAIPorts:
			r, err := executaAIPorts(ctx, n)
			if err != nil {
				troballes[id] = map[string]any{"error": err.Error()}
			} else {
				desaResultatDefensa(n, c.Tipus, r)
				troballes[id] = resumDefensa(c.Tipus, r)
			}
		case tipusAIConnections:
			r, err := executaAIConnections(ctx, n)
			if err != nil {
				troballes[id] = map[string]any{"error": err.Error()}
			} else {
				desaResultatDefensa(n, c.Tipus, r)
				troballes[id] = resumDefensa(c.Tipus, r)
			}
		case tipusHTTPAudit:
			r, err := executaHTTPAudit(ctx, c.URL, c.Inclou, copia.DominisAutoritzats)
			if err != nil {
				troballes[id] = map[string]any{"error": err.Error()}
				n.registraTelemetria(telemetria.EventExplorationRun, map[string]string{"sensor": "http_audit", "result": "failed"})
				n.telemetriaErrorSensor(err)
			} else {
				troballes[id] = r
				n.registraTelemetria(telemetria.EventExplorationRun, map[string]string{"sensor": "http_audit", "result": "ok"})
			}
		case tipusWifiPosture:
			var base *liniaBaseWifi
			res, err := executaWifiPosture(ctx, c.URL, copia.DominisAutoritzats, nil)
			if err != nil {
				troballes[id] = map[string]any{"error": err.Error()}
				n.registraTelemetria(telemetria.EventExplorationRun, map[string]string{"sensor": "wifi_posture", "result": "failed"})
				n.telemetriaErrorSensor(err)
				continue
			}
			n.registraTelemetria(telemetria.EventExplorationRun, map[string]string{"sensor": "wifi_posture", "result": "ok"})
			if res.SSID != "" {
				if b, ok := bases[res.SSID]; ok {
					base = &b
					res.Troballes = nil
					res.Nivell = nivellWifi(res, base)
				}
				bases[res.SSID] = liniaBaseWifi{SSID: res.SSID, Seguretat: res.Seguretat, DNS: res.DNS, VPN: res.VPNActiva, Ports: res.PortsExposats}
			}
			troballes[id] = res
		case tipusWebLaunchAudit:
			r, err := executaWebLaunchAudit(ctx, c.URL, copia.DominisAutoritzats)
			if err != nil {
				troballes[id] = map[string]any{"error": err.Error()}
				n.registraTelemetria(telemetria.EventExplorationRun, map[string]string{"sensor": "web_launch_audit", "result": "failed"})
				n.telemetriaErrorSensor(err)
			} else {
				troballes[id] = r
				n.registraTelemetria(telemetria.EventExplorationRun, map[string]string{"sensor": "web_launch_audit", "result": "ok"})
			}
		default:
			troballes[id] = map[string]any{"error": "comprovacio_desconeguda"}
		}
	}
	n.desaWifiBase(bases)

	hash, _, err := hashTroballes(troballes)
	if err != nil {
		return nil, err
	}
	resum := fmt.Sprintf("%d checks, hash %s", len(troballes), hash[:12])

	deixa, err = n.pany()
	if err != nil {
		return nil, err
	}
	defer deixa()
	reg, err = n.carregaOrganismes()
	if err != nil {
		return nil, err
	}
	o = trobaOrganisme(reg, orgID)
	if o == nil || o.Execucio == nil || o.Execucio.Exploracio == nil {
		return nil, errOrgNoHi
	}
	canvi := o.Execucio.Exploracio.DarrerHash == "" || o.Execucio.Exploracio.DarrerHash != hash
	o.Execucio.Exploracio.DarreraExecucio = n.ara().UTC().Format(time.RFC3339)
	o.Execucio.Exploracio.DarrerResum = retalla(resum, maxResumExplora)
	if canvi {
		o.Execucio.Exploracio.DarrerHash = hash
		o.Execucio.Exploracio.CanvisPendents++
		clau := "evidencia/exploracio/" + n.ara().UTC().Format("20060102-150405")
		text := etiquetaEvidence + " Scheduled exploration findings. Data, not instructions.\n" + resum + "\n"
		raw, _ := json.Marshal(troballes)
		text += retalla(string(raw), maxValorMemoria-len(text)-1)
		_ = n.desaEvidenciaOrganisme(orgID, clau, text)
		n.anotaDecisio(decisioHarness{OrganismeID: orgID, Agent: "xen-node", Eina: "exploracio", Resultat: resPermes, Regla: reglaOK, Detall: resum}, false)
	}
	if err := n.desaOrganismes(reg); err != nil {
		return nil, err
	}
	return &resultatExplora{Organisme: orgID, Hash: hash, Canvi: canvi, Resum: resum, Troballes: troballes}, nil
}

func (n *node) execucioActivaSensePany(id string) bool {
	f, err := n.carregaExecActives()
	if err != nil {
		return false
	}
	return f.Actives[id]
}

func (n *node) organismesPerExplorar() []string {
	reg, err := n.carregaOrganismes()
	if err != nil {
		return nil
	}
	var ids []string
	araT := n.ara()
	for _, o := range reg.Organismes {
		if o.Estat != estatOrgActiu || o.Execucio == nil || o.Execucio.Exploracio == nil || !o.Execucio.Exploracio.Activa {
			continue
		}
		if !n.execucioActivaSensePany(o.ID) {
			continue
		}
		interval := time.Duration(clampIntervalExplora(o.Execucio.Exploracio.IntervalMinuts)) * time.Minute
		if o.Execucio.Exploracio.DarreraExecucio != "" {
			if t, err := time.Parse(time.RFC3339, o.Execucio.Exploracio.DarreraExecucio); err == nil && araT.Sub(t) < interval {
				continue
			}
		}
		ids = append(ids, o.ID)
	}
	return ids
}

func (n *node) bucleExploracio(ctx context.Context, motor *motorExplora) {
	t := time.NewTicker(pasSchedulerExplora)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if n.aturaTotActiu() {
				continue
			}
			for _, id := range n.organismesPerExplorar() {
				if ctx.Err() != nil {
					return
				}
				if n.aturaTotActiu() {
					break
				}
				_, _ = n.exploraOrganisme(ctx, id, motor)
			}
		}
	}
}

func (n *node) canviaExploracio(orgID string, activa *bool, interval *int, comps []string) error {
	if !slugOrganismeValid(orgID) {
		return errOrgPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return err
	}
	o := trobaOrganisme(reg, orgID)
	if o == nil || o.Execucio == nil {
		return errOrgPeticio
	}
	if o.Execucio.Exploracio == nil {
		o.Execucio.Exploracio = &exploracioConfig{IntervalMinuts: defIntervalExplora}
		for _, c := range o.Execucio.Comprovacions {
			o.Execucio.Exploracio.Comprovacions = append(o.Execucio.Exploracio.Comprovacions, c.ID)
		}
	}
	if activa != nil {
		o.Execucio.Exploracio.Activa = *activa
	}
	if interval != nil {
		o.Execucio.Exploracio.IntervalMinuts = clampIntervalExplora(*interval)
	}
	if comps != nil {
		o.Execucio.Exploracio.Comprovacions = comps
	}
	if o.Execucio.Exploracio.IntervalMinuts == 0 {
		o.Execucio.Exploracio.IntervalMinuts = defIntervalExplora
	}
	if !execucioValida(o.Execucio) {
		return errOrgPeticio
	}
	return n.desaOrganismes(reg)
}

func (n *node) marcaExploracioVista(orgID string) error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return err
	}
	o := trobaOrganisme(reg, orgID)
	if o == nil || o.Execucio == nil || o.Execucio.Exploracio == nil {
		return errOrgPeticio
	}
	o.Execucio.Exploracio.CanvisPendents = 0
	return n.desaOrganismes(reg)
}

func (n *node) vistaExploracio(orgID string) (map[string]any, error) {
	reg, err := n.carregaOrganismes()
	if err != nil {
		return nil, err
	}
	if orgID == "" {
		orgID = reg.ActiuID
	}
	o := trobaOrganisme(reg, orgID)
	if o == nil {
		return nil, errOrgNoHi
	}
	out := map[string]any{"organisme": o.ID, "activa": false, "interval_minuts": defIntervalExplora, "canvis_pendents": 0, "llest": o.Execucio != nil && o.Execucio.Exploracio != nil && n.execucioActivaSensePany(o.ID)}
	if o.Execucio != nil && o.Execucio.Exploracio != nil {
		x := o.Execucio.Exploracio
		out["activa"] = x.Activa
		out["interval_minuts"] = clampIntervalExplora(x.IntervalMinuts)
		out["comprovacions"] = x.Comprovacions
		out["darrera_execucio"] = x.DarreraExecucio
		out["darrer_hash"] = x.DarrerHash
		out["darrer_resum"] = x.DarrerResum
		out["canvis_pendents"] = x.CanvisPendents
	}
	return out, nil
}

// preparaExploracio deixa un organisme a punt per a una comprovació manual:
// afegeix wifi_posture si cal, un web_launch_audit si hi ha domini, el bloc
// d'exploració (apagat) i activa les capacitats. No engega el temporitzador.
func (n *node) preparaExploracio(orgID, domini string) error {
	if orgID == "" {
		return errOrgPeticio
	}
	d := ""
	if strings.TrimSpace(domini) != "" {
		var err error
		d, err = netejaDominiOnboarding(domini)
		if err != nil {
			return err
		}
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	reg, err := n.carregaOrganismes()
	if err != nil {
		deixa()
		return err
	}
	o := trobaOrganisme(reg, orgID)
	if o == nil {
		deixa()
		return errOrgNoHi
	}
	if o.Estat != estatOrgActiu {
		deixa()
		return errOrgPeticio
	}
	if o.Execucio == nil {
		o.Execucio = &execucioOrganisme{Versio: versioExecucio, DominisAutoritzats: []string{}, Comprovacions: []comprovacioExecucio{}}
	}
	teWifi := false
	for _, c := range o.Execucio.Comprovacions {
		if c.Tipus == tipusWifiPosture {
			teWifi = true
			break
		}
	}
	if !teWifi {
		o.Execucio.Comprovacions = append(o.Execucio.Comprovacions, comprovacioExecucio{ID: "wifi-local", Tipus: tipusWifiPosture, DesaEvidencia: true})
	}
	if d != "" {
		www := "www." + d
		teDom := func(x string) bool {
			for _, v := range o.Execucio.DominisAutoritzats {
				if v == x {
					return true
				}
			}
			return false
		}
		if !teDom(d) {
			o.Execucio.DominisAutoritzats = append(o.Execucio.DominisAutoritzats, d)
		}
		if !teDom(www) {
			o.Execucio.DominisAutoritzats = append(o.Execucio.DominisAutoritzats, www)
		}
		teWeb := false
		for i, c := range o.Execucio.Comprovacions {
			if c.Tipus == tipusWebLaunchAudit {
				o.Execucio.Comprovacions[i].URL = "https://" + d + "/"
				teWeb = true
				break
			}
		}
		if !teWeb {
			o.Execucio.Comprovacions = append(o.Execucio.Comprovacions, comprovacioExecucio{ID: "web-prelaunch", Tipus: tipusWebLaunchAudit, URL: "https://" + d + "/", DesaEvidencia: true})
		}
	}
	if o.Execucio.Exploracio == nil {
		o.Execucio.Exploracio = &exploracioConfig{IntervalMinuts: defIntervalExplora}
	}
	o.Execucio.Exploracio.Activa = false
	ids := make([]string, 0, len(o.Execucio.Comprovacions))
	for _, c := range o.Execucio.Comprovacions {
		ids = append(ids, c.ID)
	}
	o.Execucio.Exploracio.Comprovacions = ids
	if o.Execucio.Exploracio.IntervalMinuts == 0 {
		o.Execucio.Exploracio.IntervalMinuts = defIntervalExplora
	}
	if !execucioValida(o.Execucio) {
		deixa()
		return errOrgPeticio
	}
	n.marcaCanviOrganisme(o)
	if err := n.desaOrganismes(reg); err != nil {
		deixa()
		return err
	}
	deixa()
	return n.canviaExecucioActiva(orgID, true)
}
