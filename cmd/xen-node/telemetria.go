//go:build !js

package main

// v0.04.9: mètriques d'ús anònimes i opt-out (Umami Cloud, hostname
// app.9xadn.com). Només 10 esdeveniments d'un catàleg tancat, sense
// identificador d'instal·lació. L'API local:
//
//	GET  /api/telemetria  {"activa":bool,"bloquejada_env":bool,"events":[…]}
//	POST /api/telemetria  {"activa":bool}
//	POST /api/idioma      {"lang":"en"|"ca"|"es"}
//
// Les rutes passen pel mateix middleware (loopback, Host, Origin,
// Sec-Fetch-Site i Content-Type JSON).

import (
	"errors"
	"net/http"
	"strings"

	"github.com/qtorb/9xadn/adapter/telemetria"
)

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

func (n *node) registraTelemetria(event string, props map[string]string) {
	if c := n.telemetria(); c != nil {
		c.Envia(event, props)
	}
}

func (n *node) telemetriaArrenca() {
	if c := n.telemetria(); c != nil {
		c.Arrenca()
	}
}

func (n *node) telemetriaPrimeraAprovacio() {
	if c := n.telemetria(); c != nil {
		c.MarcaPrimeraAprovacio()
	}
}

// assistentTelemetria normalitza l'identificador intern a la llista tancada
// (claude_desktop | grok_build). Qualsevol altre valor es descarta.
func assistentTelemetria(client string) string {
	switch client {
	case "claude":
		return "claude_desktop"
	case "cursor":
		return "grok_build"
	}
	return ""
}

func plantillaTelemetria(id string) (origin, template string) {
	switch id {
	case plantillaSEO:
		return "template", "seo"
	case plantillaGEO:
		return "template", "geo"
	case plantillaAds:
		return "template", "google_ads"
	case plantillaDefensa:
		return "template", "digital_defense"
	case plantillaIntegral:
		return "template", "custom"
	case "", plantillaPersonal:
		return "scratch", "none"
	case "custom", "imported", "multi-llm-context", "project-guardian", "personal-sentinel":
		if id == "custom" || id == "imported" {
			return "scratch", "custom"
		}
		return "template", "custom"
	default:
		return "scratch", "custom"
	}
}

func (n *node) telemetriaOrganismeCreat(plantillaID string) {
	origin, template := plantillaTelemetria(plantillaID)
	n.registraTelemetria(telemetria.EventOrganismCreated, map[string]string{"origin": origin, "template": template})
}

func codiMCPFallit(detall string, rutaErr error) string {
	s := strings.ToLower(detall)
	if rutaErr != nil {
		s += " " + strings.ToLower(rutaErr.Error())
	}
	switch {
	case strings.Contains(s, "permission") || strings.Contains(s, "permís") || strings.Contains(s, "permis"):
		return "permission_denied"
	case strings.Contains(s, "json") || strings.Contains(s, "parse") || strings.Contains(s, "objecte"):
		return "parse_error"
	case strings.Contains(s, "no s'ha pogut desar") || strings.Contains(s, "write") || strings.Contains(s, "còpia"):
		return "write_error"
	case strings.Contains(s, "no es troba") || strings.Contains(s, "not found") || strings.Contains(s, "carpeta"):
		return "config_not_found"
	}
	return "other"
}

func (n *node) telemetriaErrorSensor(err error) {
	code := "other"
	if err != nil {
		s := strings.ToLower(err.Error())
		switch {
		case errors.Is(err, errAuditSSRF) || errors.Is(err, errAuditURL) || strings.Contains(s, "ssrf"):
			code = "ssrf_blocked"
		case errors.Is(err, errAuditTemps) || strings.Contains(s, "timeout") || strings.Contains(s, "temps_esgotat"):
			code = "timeout"
		case strings.Contains(s, "auth"):
			code = "auth_error"
		default:
			code = "io_error"
		}
	}
	n.registraTelemetria(telemetria.EventError, map[string]string{"area": "sensor", "code": code})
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
	m.HandleFunc("POST /api/idioma", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Lang string `json:"lang"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if cos.Lang != "en" && cos.Lang != "ca" && cos.Lang != "es" {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "lang", "codi": "peticio"})
			return
		}
		if c := p.n.telemetria(); c != nil {
			_ = c.DesaLang(cos.Lang)
		}
		escriuResp(w, http.StatusOK, map[string]string{"lang": cos.Lang})
	})
}
