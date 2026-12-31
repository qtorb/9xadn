//go:build !js

package main

// Lectura de memòria per organisme, per a l'avís d'Inici i Memòria.
// El registre antic només tenia l'hora per client: sense id d'organisme
// no es pot dir que una IA hagi llegit aquest organisme.

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/qtorb/9xadn/adapter/mcp"
)

const maxOrganismesLectura = maxOrganismesLlista

func (p *portaMCP) netejaLecturesOrg(in map[string]lecturaOrganisme) map[string]lecturaOrganisme {
	out := lecturesOrgNetes(in)
	if p == nil || p.n == nil || len(out) == 0 {
		return out
	}
	reg, err := p.n.carregaOrganismes()
	if err != nil {
		return out
	}
	vius := map[string]bool{}
	for _, o := range reg.Organismes {
		vius[o.ID] = true
	}
	for id := range out {
		if !vius[id] {
			delete(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func lecturesOrgNetes(in map[string]lecturaOrganisme) map[string]lecturaOrganisme {
	if len(in) == 0 {
		return nil
	}
	out := map[string]lecturaOrganisme{}
	for id, lec := range in {
		if !slugOrganismeValid(id) || !horaValida(lec.Quan) {
			continue
		}
		out[id] = lecturaOrganisme{Quan: lec.Quan, Completa: lec.Completa, ArxiuOmes: lec.ArxiuOmes}
	}
	for len(out) > maxOrganismesLectura {
		vell, quan := "", ""
		for id, lec := range out {
			if vell == "" || horaAbans(lec.Quan, quan) || (lec.Quan == quan && id < vell) {
				vell, quan = id, lec.Quan
			}
		}
		delete(out, vell)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func copiaLecturesOrg(in map[string]lecturaOrganisme) map[string]lecturaOrganisme {
	return lecturesOrgNetes(in)
}

func fusionaLecturesOrg(a, b map[string]lecturaOrganisme) map[string]lecturaOrganisme {
	out := copiaLecturesOrg(a)
	for id, lec := range lecturesOrgNetes(b) {
		if out == nil {
			out = map[string]lecturaOrganisme{}
		}
		prev, hi := out[id]
		if !hi || horaAbans(prev.Quan, lec.Quan) {
			out[id] = lec
		}
	}
	return lecturesOrgNetes(out)
}

func organismeIDDeResultat(r mcp.Result) string {
	m, ok := r.Valor.(map[string]any)
	if !ok {
		return ""
	}
	org, _ := m["organisme"].(map[string]any)
	if org == nil {
		return ""
	}
	id, _ := org["id"].(string)
	if !slugOrganismeValid(id) {
		return ""
	}
	return id
}

func nombrePositiu(v any) bool {
	switch n := v.(type) {
	case int:
		return n > 0
	case int64:
		return n > 0
	case float64:
		return n > 0
	}
	return false
}

// margeAsOfAra és la diferència màxima entre un «as_of» amb hora i l'hora
// actual perquè es consideri «ara» (rellotges una mica desfasats).
const margeAsOfAra = 5 * time.Minute

// asOfActual diu si un «as_of» demana l'estat d'avui o d'ara, és a dir, el
// mateix que una lectura sense «as_of»: una data AAAA-MM-DD igual a avui (en
// hora local o UTC), o una hora RFC3339 del dia d'avui (local o UTC) que no
// sigui futura. Un «as_of» històric (o futur) és un filtre triat per la IA.
func asOfActual(s string, araT time.Time) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	t, ok := instantMemoria(s)
	if !ok {
		return false
	}
	if len(s) == 10 {
		return s == araT.Format("2006-01-02") || s == araT.UTC().Format("2006-01-02")
	}
	// Una hora RFC3339 d'avui (en hora local o UTC) equival a llegir l'estat
	// d'avui; una hora fins a margeAsOfAra en el futur cobreix rellotges desfasats.
	if t.After(araT.Add(margeAsOfAra)) {
		return false
	}
	return t.In(araT.Location()).Format("2006-01-02") == araT.Format("2006-01-02") || t.UTC().Format("2006-01-02") == araT.UTC().Format("2006-01-02") || araT.Sub(t) <= margeAsOfAra
}

func argumentsLecturaBuits(args json.RawMessage, araT time.Time) (buits, inclouArxiu bool) {
	if len(args) == 0 || string(args) == "null" {
		return true, false
	}
	var in struct {
		Clau        string  `json:"clau"`
		Prefix      string  `json:"prefix"`
		Cerca       string  `json:"cerca"`
		Projecte    *string `json:"projecte"`
		AsOf        string  `json:"as_of"`
		InclouArxiu bool    `json:"inclou_arxiu"`
	}
	if json.Unmarshal(args, &in) != nil {
		return false, false
	}
	if strings.TrimSpace(in.Clau) != "" || strings.TrimSpace(in.Prefix) != "" || strings.TrimSpace(in.Cerca) != "" || !asOfActual(in.AsOf, araT) {
		return false, in.InclouArxiu
	}
	if in.Projecte != nil && strings.TrimSpace(*in.Projecte) != "" {
		return false, in.InclouArxiu
	}
	return true, in.InclouArxiu
}

func totalLectura(m map[string]any) int {
	switch n := m["total"].(type) {
	case int:
		return n
	case float64:
		return int(n)
	}
	return 0
}

func (p *portaMCP) organismeSenseNotes(orgID string) bool {
	if p == nil || p.n == nil || !slugOrganismeValid(orgID) {
		return false
	}
	ambit := p.ambit
	p.ambit = orgID
	m, err := p.carregaMemoria()
	p.ambit = ambit
	return err == nil && m != nil && len(m.Entrades) == 0
}

// lecturaMemoriaDetall diu si la crida és una lectura correcta i no buida,
// de quin organisme, si cobreix el projecte, i si ha deixat fora l'arxiu.
func (p *portaMCP) lecturaMemoriaDetall(name string, args json.RawMessage, r mcp.Result) (bool, string, bool, bool) {
	if !lecturaMemoriaCorrecta(name, r) {
		return false, "", false, false
	}
	m, _ := r.Valor.(map[string]any)
	orgID := organismeIDDeResultat(r)
	// Els límits d'accés que ha posat el propietari (notes omeses o camps
	// redactats, acces_aplicat) no fan incompleta la lectura: la IA ha llegit
	// tot el que el propietari li deixa veure. Només els filtres que tria la
	// IA (clau, prefix, cerca, projecte, un as_of històric) la fan parcial.
	if m == nil {
		return true, orgID, false, false
	}
	araT := time.Now()
	if p != nil && p.n != nil && p.n.ara != nil {
		araT = p.n.ara()
	}
	buits, inclouArxiu := argumentsLecturaBuits(args, araT)
	if !buits {
		return true, orgID, false, false
	}
	if totalLectura(m) == 0 && !p.organismeSenseNotes(orgID) {
		return true, orgID, false, false
	}
	if nombrePositiu(m["arxiu_total"]) && !inclouArxiu {
		return true, orgID, true, true
	}
	return true, orgID, true, false
}

func mesRecent(a, b string) string {
	if horaAbans(a, b) {
		return b
	}
	if a == "" {
		return b
	}
	return a
}

func (n *node) ultimaModificacioOrganisme(orgID string) (string, bool) {
	return n.darreraModificacioOrganisme(orgID, true)
}

// darreraModificacioOrganisme mira el registre, la memòria i els esborrats.
// ambMarca afegeix avis-canvis.json. Sense organismes.json, només l'organisme
// inicial pot derivar l'hora de la memòria: registreInicial() inventa l'hora
// d'ara i això no és un canvi. Qualsevol altre error de lectura falla tancat.
func (n *node) darreraModificacioOrganisme(orgID string, ambMarca bool) (string, bool) {
	ultim := ""
	_, errFitxer := llegeixPrivat(n.casa, fitxerOrganismes)
	if errFitxer != nil && !(errors.Is(errFitxer, os.ErrNotExist) && orgID == organismeInicial) {
		return "", false
	}
	if errFitxer == nil {
		reg, err := n.carregaOrganismes()
		if err != nil {
			return "", false
		}
		o := trobaOrganisme(reg, orgID)
		if o == nil {
			return "", false
		}
		ultim = o.ActualitzatEl
		if ultim == "" {
			ultim = o.CreatEl
		}
		if !horaValida(ultim) {
			return "", false
		}
		for _, r := range o.ReglesHumanes {
			if r.ActualitzatEl == "" {
				continue
			}
			if !horaValida(r.ActualitzatEl) {
				return "", false
			}
			ultim = mesRecent(ultim, r.ActualitzatEl)
		}
	}
	p := &portaMCP{n: n, ambit: orgID}
	m, err := p.carregaMemoria()
	if err != nil {
		return "", false
	}
	for _, x := range m.Entrades {
		if !horaValida(x.Actualitzat) {
			return "", false
		}
		ultim = mesRecent(ultim, x.Actualitzat)
	}
	esb, err := p.carregaEsborrades()
	if err != nil {
		return "", false
	}
	for _, quan := range esb.Esborrades {
		if !horaValida(quan) {
			return "", false
		}
		ultim = mesRecent(ultim, quan)
	}
	if ambMarca {
		if quan, ok := n.horaImportacioMemoria(orgID); !ok {
			return "", false
		} else if quan != "" {
			ultim = mesRecent(ultim, quan)
		}
		if perdut, ok := n.horaCanvisPerduts(); !ok {
			return "", false
		} else if perdut != "" {
			ultim = mesRecent(ultim, perdut)
		}
	}
	if ultim == "" || !horaValida(ultim) {
		return "", false
	}
	return ultim, true
}

const fitxerCanvisAvis = "avis-canvis.json"

type fitxerCanvisAvisJSON struct {
	Versio int               `json:"versio"`
	Canvis map[string]string `json:"canvis"`
	Perdut string            `json:"perdut,omitempty"`
}

func (n *node) horaImportacioMemoria(orgID string) (string, bool) {
	raw, err := llegeixPrivat(n.casa, fitxerCanvisAvis)
	if errors.Is(err, os.ErrNotExist) {
		return "", true
	}
	if err != nil {
		return "", false
	}
	var f fitxerCanvisAvisJSON
	if json.Unmarshal(raw, &f) != nil || f.Versio != versioMCP {
		return "", false
	}
	if !slugOrganismeValid(orgID) {
		return "", false
	}
	quan := f.Canvis[orgID]
	if quan == "" {
		return "", true
	}
	if !horaValida(quan) {
		return "", false
	}
	return quan, true
}

// horaCanvisPerduts és l'hora a partir de la qual cap lectura anterior pot
// tornar a ser vigent, després d'un avis-canvis.json malmès o il·legible.
func (n *node) horaCanvisPerduts() (string, bool) {
	raw, err := llegeixPrivat(n.casa, fitxerCanvisAvis)
	if errors.Is(err, os.ErrNotExist) {
		return "", true
	}
	if err != nil {
		return "", false
	}
	var f fitxerCanvisAvisJSON
	if json.Unmarshal(raw, &f) != nil || f.Versio != versioMCP {
		return "", false
	}
	if f.Perdut == "" {
		return "", true
	}
	if !horaValida(f.Perdut) {
		return "", false
	}
	return f.Perdut, true
}

func (n *node) horaInvalidacioLectures() string {
	t := n.ara().UTC()
	act := (&portaMCP{n: n}).carregaActivitat()
	for _, c := range act.Clients {
		for _, lec := range c.LecturesOrganisme {
			if prev, err := time.Parse(time.RFC3339Nano, lec.Quan); err == nil && !t.After(prev) {
				t = prev.Add(time.Millisecond)
			}
		}
	}
	return ara(t)
}

func (n *node) carregaCanvisAvis() (fitxerCanvisAvisJSON, bool) {
	f := fitxerCanvisAvisJSON{Versio: versioMCP, Canvis: map[string]string{}}
	raw, err := llegeixPrivat(n.casa, fitxerCanvisAvis)
	if errors.Is(err, os.ErrNotExist) {
		return f, true
	}
	if err != nil {
		return f, false
	}
	if json.Unmarshal(raw, &f) != nil || f.Versio != versioMCP {
		return fitxerCanvisAvisJSON{Versio: versioMCP, Canvis: map[string]string{}}, false
	}
	if f.Canvis == nil {
		f.Canvis = map[string]string{}
	}
	if f.Perdut != "" && !horaValida(f.Perdut) {
		return fitxerCanvisAvisJSON{Versio: versioMCP, Canvis: map[string]string{}}, false
	}
	f.Versio = versioMCP
	return f, true
}

func (n *node) organismesViusAvis() (map[string]bool, bool) {
	reg, err := n.carregaOrganismes()
	if err != nil {
		return nil, false
	}
	vius := map[string]bool{}
	for _, o := range reg.Organismes {
		vius[o.ID] = true
	}
	return vius, true
}

func (n *node) expulsioRevalida(orgID string) bool {
	sense, ok := n.darreraModificacioOrganisme(orgID, false)
	if !ok {
		return true
	}
	if perdut, ok := n.horaCanvisPerduts(); !ok {
		return true
	} else if perdut != "" {
		sense = mesRecent(sense, perdut)
	}
	act := (&portaMCP{n: n}).carregaActivitat()
	for _, c := range act.Clients {
		lec, hi := c.LecturesOrganisme[orgID]
		if !hi || !lec.Completa || !horaValida(lec.Quan) {
			continue
		}
		if lecturaVigentOrganisme(avisLecturaClient{Quan: lec.Quan, Completa: true, Conegut: true}, sense) {
			return true
		}
	}
	return false
}

func (n *node) netejaCanvisAvis(canvis map[string]string) map[string]string {
	out := map[string]string{}
	vius, sapVius := n.organismesViusAvis()
	for id, quan := range canvis {
		if !slugOrganismeValid(id) || !horaValida(quan) {
			continue
		}
		if sapVius && !vius[id] {
			continue
		}
		out[id] = quan
	}
	for len(out) > maxOrganismesLlista {
		candidat := ""
		for id, quan := range out {
			if candidat == "" || horaAbans(quan, out[candidat]) || (quan == out[candidat] && id < candidat) {
				if n.expulsioRevalida(id) {
					continue
				}
				candidat = id
			}
		}
		if candidat == "" {
			break
		}
		delete(out, candidat)
	}
	return out
}

func (n *node) marcaImportacioMemoria(orgID string) {
	if !slugOrganismeValid(orgID) {
		return
	}
	f, ok := n.carregaCanvisAvis()
	if !ok {
		// No es pot refer el mapa antic: cap lectura d'abans no torna a comptar.
		f = fitxerCanvisAvisJSON{Versio: versioMCP, Canvis: map[string]string{}, Perdut: n.horaInvalidacioLectures()}
	}
	f.Canvis[orgID] = n.horaEscripturaNota(orgID)
	f.Canvis = n.netejaCanvisAvis(f.Canvis)
	if _, ok := f.Canvis[orgID]; !ok {
		// La marca nova no es pot perdre en acotar el fitxer.
		f.Canvis[orgID] = n.horaEscripturaNota(orgID)
	}
	_ = desaJSON(n.casa, fitxerCanvisAvis, f)
}

type avisLecturaClient struct {
	Quan      string `json:"quan,omitempty"`
	Completa  bool   `json:"completa"`
	ArxiuOmes bool   `json:"arxiu_omes,omitempty"`
	Conegut   bool   `json:"conegut"`
	// VersioAntiga és cert si aquest client ha llegit la memòria després de
	// l'últim canvi, però amb una versió de 9xADN anterior a la 0.06.7, que
	// no desa lectures_organisme. No acredita cap lectura: només serveix per
	// avisar que cal reiniciar l'assistent.
	VersioAntiga bool `json:"versio_antiga,omitempty"`
}

func lecturaProjecteVigent(lec avisLecturaClient, ultimaMod string) bool {
	return lecturaVigentOrganisme(lec, ultimaMod) && !lec.ArxiuOmes
}

// horaEscripturaNota és estrictament posterior a l'última lectura o canvi
// desat d'aquest organisme, encara que el rellotge no hagi avançat.
func (n *node) horaEscripturaNota(orgID string) string {
	t := n.ara().UTC()
	avanca := func(s string) {
		if prev, err := time.Parse(time.RFC3339Nano, s); err == nil && !t.After(prev) {
			t = prev.Add(time.Millisecond)
		}
	}
	if mod, ok := n.ultimaModificacioOrganisme(orgID); ok {
		avanca(mod)
	}
	p := &portaMCP{n: n, ambit: orgID}
	if m, err := p.carregaMemoria(); err == nil {
		for _, x := range m.Entrades {
			avanca(x.Actualitzat)
		}
	}
	act := (&portaMCP{n: n}).carregaActivitat()
	for _, c := range act.Clients {
		if lec, ok := c.LecturesOrganisme[orgID]; ok {
			avanca(lec.Quan)
		}
	}
	return ara(t)
}

type avisLecturaVista struct {
	OrganismeID       string                       `json:"organisme_id"`
	UltimaModificacio string                       `json:"ultima_modificacio,omitempty"`
	Clients           map[string]avisLecturaClient `json:"clients"`
}

func (n *node) vistaAvisLectura() avisLecturaVista {
	out := avisLecturaVista{Clients: map[string]avisLecturaClient{}}
	reg, err := n.carregaOrganismes()
	if err != nil {
		return out
	}
	out.OrganismeID = reg.ActiuID
	if mod, ok := n.ultimaModificacioOrganisme(reg.ActiuID); ok {
		out.UltimaModificacio = mod
	}
	act := (&portaMCP{n: n}).carregaActivitat()
	for _, id := range []string{"claude", "cursor"} {
		c := avisLecturaClient{}
		if lec, ok := act.Clients[id].LecturesOrganisme[reg.ActiuID]; ok && horaValida(lec.Quan) {
			c.Quan = lec.Quan
			c.Completa = lec.Completa
			c.ArxiuOmes = lec.ArxiuOmes
			c.Conegut = true
		}
		if !c.Conegut {
			c.VersioAntiga = lecturaDeVersioAntiga(act.Clients[id], out.UltimaModificacio)
		}
		out.Clients[id] = c
	}
	return out
}

// lecturaDeVersioAntiga detecta un procés MCP antic (≤ 0.06.6) que encara
// fa servir l'assistent: ha desat ultima_lectura_memoria després de l'últim
// canvi de l'organisme, però no té cap lectures_organisme (camp afegit a la
// 0.06.7). Si hi ha lectures_organisme, encara que sigui d'un altre
// organisme, el procés és nou.
func lecturaDeVersioAntiga(c registreActivitat, ultimaMod string) bool {
	if c.UltimaLecturaMemoria == "" || !horaValida(c.UltimaLecturaMemoria) || ultimaMod == "" {
		return false
	}
	if len(c.LecturesOrganisme) > 0 {
		return false
	}
	return !horaAbans(c.UltimaLecturaMemoria, ultimaMod)
}

func lecturaVigentOrganisme(lec avisLecturaClient, ultimaMod string) bool {
	if !lec.Conegut || !lec.Completa || lec.Quan == "" || ultimaMod == "" {
		return false
	}
	tq, eq := time.Parse(time.RFC3339Nano, lec.Quan)
	tm, em := time.Parse(time.RFC3339Nano, ultimaMod)
	if eq != nil || em != nil {
		return false
	}
	return !tq.Before(tm)
}

func (p *panell) registraAvisLectura(m *http.ServeMux) {
	m.HandleFunc("GET /api/avis-lectura", func(w http.ResponseWriter, r *http.Request) {
		deixa, err := p.n.pany()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "node ocupat"})
			return
		}
		vista := p.n.vistaAvisLectura()
		deixa()
		escriuResp(w, http.StatusOK, vista)
	})
}
