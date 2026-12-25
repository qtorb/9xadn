//go:build !js

package main

// «Per què ha tornat a passar?»: diagnòstic local i determinista (sense cap
// model extern ni cap crida de xarxa) a partir del que 9xADN ja registra:
// les notes de la memòria compartida i l'hora de l'última lectura correcta
// de cada assistent (mcp-activitat.json).
//
//	GET /api/diagnostic?client=claude|grok-build[&projecte=…][&clau=…]
//
// Resultats possibles, per ordre de comprovació:
//	criteri_no_desat   no hi ha cap nota (o cap d'aquell projecte / clau)
//	sense_lectura_mcp  l'assistent no té cap lectura registrada
//	versio_antiga      l'última lectura és anterior a l'últim canvi
//	possible_conflicte hi ha 2 o més notes al mateix projecte
//	llegit_vigent      l'assistent va llegir després de l'últim canvi

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	diagNoDesat   = "criteri_no_desat"
	diagSenseLect = "sense_lectura_mcp"
	diagAntiga    = "versio_antiga"
	diagConflicte = "possible_conflicte"
	diagVigent    = "llegit_vigent"
)

type notaDiagnostic struct {
	Clau        string `json:"clau"`
	Projecte    string `json:"projecte,omitempty"`
	Actualitzat string `json:"actualitzat"`
}

type diagnostic struct {
	Codi              string           `json:"codi"`
	Client            string           `json:"client"`
	Assistent         string           `json:"assistent"`
	Projecte          string           `json:"projecte,omitempty"`
	Clau              string           `json:"clau,omitempty"`
	Notes             int              `json:"notes"`
	UltimaLectura     string           `json:"ultima_lectura_memoria,omitempty"`
	UltimaModif       string           `json:"ultima_modificacio,omitempty"`
	Conflictes        []notaDiagnostic `json:"conflictes"`
	AbastProjecte     bool             `json:"abast_projecte"`
	NomesEvidenciaMCP bool             `json:"nomes_evidencia_mcp"`
}

// clientDiagnostic normalitza el client demanat a «claude» o «cursor»
// (Grok Build). Buit si no és un dels dos.
func clientDiagnostic(c string) string {
	switch strings.ToLower(strings.TrimSpace(c)) {
	case "claude", "claude-desktop", "claude desktop":
		return "claude"
	case "cursor", "grok-build", "grok build", "grokbuild":
		return "grok-build"
	}
	return ""
}

func instant(s string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339Nano, s)
	return t, err == nil
}

// prefixTema és la part de la clau abans de l'última «/» (el tema).
func prefixTema(clau string) string {
	if i := strings.LastIndex(clau, "/"); i > 0 {
		return strings.ToLower(clau[:i])
	}
	return ""
}

func (n *node) diagnostica(client, projecte, clau string) (diagnostic, error) {
	d := diagnostic{Client: client, Assistent: client, Conflictes: []notaDiagnostic{}, NomesEvidenciaMCP: true, Projecte: projecte, Clau: clau}
	deixa, err := n.pany()
	if err != nil {
		return d, err
	}
	defer deixa()
	p := &portaMCP{n: n}
	m, err := p.carregaMemoria()
	if err != nil {
		return d, err
	}
	intern := client
	if client == "grok-build" {
		intern = "cursor"
	}
	act := p.carregaActivitat()
	d.UltimaLectura = act.Clients[intern].UltimaLecturaMemoria

	var triades []entradaMemoria
	for _, k := range slices.Sorted(maps.Keys(m.Entrades)) {
		x := m.Entrades[k]
		if clau != "" && x.Clau != clau {
			continue
		}
		if projecte != "" && !coincideixProjecte(x, projecte) {
			continue
		}
		triades = append(triades, x)
	}
	d.Notes = len(triades)
	if len(triades) == 0 {
		d.Codi = diagNoDesat
		return d, nil
	}
	var ultim time.Time
	for _, x := range triades {
		if t, ok := instant(x.Actualitzat); ok && t.After(ultim) {
			ultim = t
			d.UltimaModif = x.Actualitzat
		}
	}
	// Conflictes: dins de cada projecte, 2 o més notes. Si no hi ha projecte,
	// notes sense projecte que comparteixen el prefix de la clau.
	grups := map[string][]entradaMemoria{}
	for _, x := range triades {
		pr := normalitzaProjecte(projecteDeEntrada(x))
		if pr == "" {
			if pf := prefixTema(x.Clau); pf != "" {
				pr = "sense:" + pf
			} else {
				continue
			}
		}
		grups[pr] = append(grups[pr], x)
	}
	enConflicte := map[string]bool{}
	for _, g := range grups {
		if len(g) < 2 {
			continue
		}
		for _, x := range g {
			enConflicte[x.Clau] = true
		}
	}
	for _, x := range triades {
		if enConflicte[x.Clau] {
			d.Conflictes = append(d.Conflictes, notaDiagnostic{Clau: amaga(x.Clau), Projecte: amaga(projecteDeEntrada(x)), Actualitzat: x.Actualitzat})
		}
	}
	if clau != "" && len(d.Conflictes) == 0 {
		// Una regla concreta: mira si al seu projecte (o prefix) hi ha altres notes.
		x := triades[0]
		pr := normalitzaProjecte(projecteDeEntrada(x))
		pf := prefixTema(x.Clau)
		for _, k := range slices.Sorted(maps.Keys(m.Entrades)) {
			y := m.Entrades[k]
			if y.Clau == x.Clau {
				continue
			}
			py := normalitzaProjecte(projecteDeEntrada(y))
			if (pr != "" && py == pr) || (pr == "" && py == "" && pf != "" && prefixTema(y.Clau) == pf) {
				if len(d.Conflictes) == 0 {
					d.Conflictes = append(d.Conflictes, notaDiagnostic{Clau: amaga(x.Clau), Projecte: amaga(projecteDeEntrada(x)), Actualitzat: x.Actualitzat})
				}
				d.Conflictes = append(d.Conflictes, notaDiagnostic{Clau: amaga(y.Clau), Projecte: amaga(projecteDeEntrada(y)), Actualitzat: y.Actualitzat})
			}
		}
	}

	if d.UltimaLectura == "" {
		d.Codi = diagSenseLect
		return d, nil
	}
	lect, ok := instant(d.UltimaLectura)
	if !ok {
		d.UltimaLectura = ""
		d.Codi = diagSenseLect
		return d, nil
	}
	if !ultim.IsZero() && lect.Before(ultim) {
		d.Codi = diagAntiga
		return d, nil
	}
	if len(d.Conflictes) >= 2 {
		d.Codi = diagConflicte
		return d, nil
	}
	d.Codi = diagVigent
	return d, nil
}

func (p *panell) registraDiagnostic(m *http.ServeMux) {
	m.HandleFunc("GET /api/diagnostic", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		for k, v := range q {
			if (k != "client" && k != "projecte" && k != "clau") || len(v) != 1 {
				escriuResp(w, http.StatusBadRequest, map[string]string{"error": "parametres"})
				return
			}
		}
		client := clientDiagnostic(q.Get("client"))
		if client == "" {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "client: cal claude o grok-build"})
			return
		}
		projecte := strings.TrimSpace(q.Get("projecte"))
		if projecte != "" && !projecteValid(projecte, false) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "projecte no vàlid"})
			return
		}
		clau := strings.TrimSpace(q.Get("clau"))
		if clau != "" && !textValid(clau, maxClauMemoria, false) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "clau no vàlida"})
			return
		}
		d, err := p.n.diagnostica(client, projecte, clau)
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'ha pogut fer el diagnòstic"})
			return
		}
		d.AbastProjecte = projecte != ""
		escriuResp(w, http.StatusOK, d)
	})
}
