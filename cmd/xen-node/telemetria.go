//go:build !js

package main

// v0.04.6: mètriques d'ús anònimes i opt-in de l'app (Umami Cloud, mateix
// lloc que 9xadn.com, hostname app.9xadn.com). Apagades per defecte.
// L'enviament viu a adapter/telemetria; aquí només es connecten els 5
// esdeveniments i l'API local del panell:
//
//	GET  /api/telemetria  {"activa":bool,"bloquejada_env":bool,"events":[…]}
//	POST /api/telemetria  {"activa":bool}
//
// Les dues rutes passen pel mateix middleware que la resta de l'API local
// (només loopback, Host exacte, Origin, Sec-Fetch-Site i Content-Type JSON).

import (
	"net/http"

	"github.com/qtorb/9xadn/adapter/telemetria"
)

// nouTelemetria crea el client. A les proves és nil (cap enviament) si la
// prova no n'injecta un de local.
var nouTelemetria = func(casa string) *telemetria.Client {
	return telemetria.Nou(casa, versioApp)
}

func (n *node) telemetria() *telemetria.Client {
	if n == nil {
		return nil
	}
	n.telUnCop.Do(func() {
		if n.tel == nil {
			n.tel = nouTelemetria(n.casa)
		}
	})
	return n.tel
}

// registraTelemetria envia un esdeveniment en segon pla; mai falla.
func (n *node) registraTelemetria(event string, props map[string]string) {
	if c := n.telemetria(); c != nil {
		c.Envia(event, props)
	}
}

// assistentTelemetria normalitza l'identificador intern del client MCP a
// l'enumeració pública (claude-desktop | grok-build | other).
func assistentTelemetria(client string) string {
	switch client {
	case "claude":
		return "claude-desktop"
	case "cursor": // identificador intern del segon client MCP (Grok Build al panell)
		return "grok-build"
	}
	return "other"
}

func (p *panell) registraTelemetria(m *http.ServeMux) {
	m.HandleFunc("GET /api/telemetria", func(w http.ResponseWriter, r *http.Request) {
		c := p.n.telemetria()
		if c == nil {
			escriuResp(w, http.StatusOK, telemetria.Estat{Events: append([]string(nil), telemetria.Events...)})
			return
		}
		escriuResp(w, http.StatusOK, c.EstatActual())
	})
	m.HandleFunc("POST /api/telemetria", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Activa *bool `json:"activa"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if cos.Activa == nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "activa", "codi": "peticio"})
			return
		}
		c := p.n.telemetria()
		if c == nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no disponible", "codi": "no_disponible"})
			return
		}
		if err := c.DesaPreferencia(*cos.Activa); err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'ha pogut desar la preferència de mètriques", "codi": "no_segur"})
			return
		}
		escriuResp(w, http.StatusOK, c.EstatActual())
	})
}
