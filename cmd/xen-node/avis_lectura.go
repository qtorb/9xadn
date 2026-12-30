//go:build !js

package main

// Lectura de memòria per organisme, per a l'avís d'Inici i Memòria.
// El registre antic només tenia l'hora per client: sense id d'organisme
// no es pot dir que una IA hagi llegit aquest organisme.

import (
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/qtorb/9xadn/adapter/mcp"
)

const maxOrganismesLectura = 32

func lecturesOrgNetes(in map[string]lecturaOrganisme) map[string]lecturaOrganisme {
	if len(in) == 0 {
		return nil
	}
	out := map[string]lecturaOrganisme{}
	for id, lec := range in {
		if !slugOrganismeValid(id) || !horaValida(lec.Quan) {
			continue
		}
		if len(out) >= maxOrganismesLectura {
			break
		}
		out[id] = lecturaOrganisme{Quan: lec.Quan, Completa: lec.Completa}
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
			if hi || len(out) < maxOrganismesLectura {
				out[id] = lec
			}
		}
	}
	return out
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

func lecturaFiltrada(m map[string]any) bool {
	acc, ok := m["acces_aplicat"].(map[string]any)
	if !ok || acc == nil {
		return false
	}
	return nombrePositiu(acc["notes_omeses"]) || nombrePositiu(acc["camps_redactats"])
}

// lecturaMemoriaDetall diu si la crida és una lectura correcta i no buida,
// de quin organisme, i si la política d'accés no n'ha tret res.
func lecturaMemoriaDetall(name string, r mcp.Result) (bool, string, bool) {
	if !lecturaMemoriaCorrecta(name, r) {
		return false, "", false
	}
	m, _ := r.Valor.(map[string]any)
	return true, organismeIDDeResultat(r), m != nil && !lecturaFiltrada(m)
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

func (n *node) ultimaModificacioOrganisme(orgID string) string {
	ultim := ""
	// Si organismes.json encara no existeix, registreInicial() posa l'hora
	// d'ara a cada lectura: això no és un canvi de l'usuari.
	if _, err := llegeixPrivat(n.casa, fitxerOrganismes); err == nil {
		reg, err := n.carregaOrganismes()
		if err == nil {
			if o := trobaOrganisme(reg, orgID); o != nil {
				ultim = mesRecent(ultim, o.ActualitzatEl)
				for _, r := range o.ReglesHumanes {
					ultim = mesRecent(ultim, r.ActualitzatEl)
				}
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return ultim
	}
	p := &portaMCP{n: n, ambit: orgID}
	m, err := p.carregaMemoria()
	if err != nil {
		return ultim
	}
	for _, x := range m.Entrades {
		ultim = mesRecent(ultim, x.Actualitzat)
	}
	return ultim
}

type avisLecturaClient struct {
	Quan     string `json:"quan,omitempty"`
	Completa bool   `json:"completa"`
	Conegut  bool   `json:"conegut"`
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
	out.UltimaModificacio = n.ultimaModificacioOrganisme(reg.ActiuID)
	act := (&portaMCP{n: n}).carregaActivitat()
	for _, id := range []string{"claude", "cursor"} {
		c := avisLecturaClient{}
		if lec, ok := act.Clients[id].LecturesOrganisme[reg.ActiuID]; ok && horaValida(lec.Quan) {
			c.Quan = lec.Quan
			c.Completa = lec.Completa
			c.Conegut = true
		}
		out.Clients[id] = c
	}
	return out
}

func lecturaVigentOrganisme(lec avisLecturaClient, ultimaMod string) bool {
	if !lec.Conegut || !lec.Completa || lec.Quan == "" {
		return false
	}
	if ultimaMod == "" {
		return true
	}
	tq, eq := time.Parse(time.RFC3339Nano, lec.Quan)
	tm, em := time.Parse(time.RFC3339Nano, ultimaMod)
	if eq != nil {
		return false
	}
	if em != nil {
		return true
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
