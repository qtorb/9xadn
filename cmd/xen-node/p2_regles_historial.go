//go:build !js

package main

// v0.04.0: historial de versions de les regles humanes (patró Memory View de
// Letta AI). Quan la persona edita o esborra una regla read_only des del
// panell, la versió anterior queda desada amb «abans» i «ara» a
// regles-historial.json (0600, Lstat, escriptura atòmica, ≤ 128 KiB).
//
//	GET /api/organismes/regles-historial?organisme=<slug>

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
)

const (
	fitxerReglesHist = "regles-historial.json"
	maxReglesHist    = 128 << 10
	maxReglesHistEnt = 200
)

type versioRegla struct {
	Titol    string `json:"titol,omitempty"`
	Regla    string `json:"regla"`
	Excepcio string `json:"excepcio,omitempty"`
}

type canviRegla struct {
	Quan        string       `json:"quan"`
	OrganismeID string       `json:"organisme_id"`
	ReglaID     string       `json:"regla_id"`
	Accio       string       `json:"accio"` // editada | esborrada
	Abans       versioRegla  `json:"abans"`
	Ara         *versioRegla `json:"ara"`
}

type registreReglesHist struct {
	Versio int          `json:"versio"`
	Canvis []canviRegla `json:"canvis"`
}

func (n *node) carregaReglesHist() (*registreReglesHist, error) {
	f := &registreReglesHist{Versio: 1, Canvis: []canviRegla{}}
	raw, err := llegeixPrivat(n.casa, fitxerReglesHist)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxReglesHist {
		return nil, ErrFitxerNoSegur
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != 1 {
		return nil, ErrFitxerNoSegur
	}
	if f.Canvis == nil {
		f.Canvis = []canviRegla{}
	}
	return f, nil
}

func versioDe(r reglaHumana) versioRegla {
	return versioRegla{Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio}
}

// anotaCanviRegla desa la versió anterior d'una regla. Es crida amb el pany agafat.
func (n *node) anotaCanviRegla(orgID string, abans reglaHumana, despres *reglaHumana) {
	f, err := n.carregaReglesHist()
	if err != nil {
		if fi, e := os.Lstat(n.casa + string(os.PathSeparator) + fitxerReglesHist); e == nil && !fi.Mode().IsRegular() {
			return
		}
		if !errors.Is(err, ErrFitxerNoSegur) {
			return
		}
		f = &registreReglesHist{Versio: 1, Canvis: []canviRegla{}}
	}
	c := canviRegla{Quan: ara(n.ara()), OrganismeID: orgID, ReglaID: abans.ID, Accio: "esborrada", Abans: versioDe(abans)}
	if despres != nil {
		v := versioDe(*despres)
		c.Accio, c.Ara = "editada", &v
	}
	f.Canvis = append(f.Canvis, c)
	if len(f.Canvis) > maxReglesHistEnt {
		f.Canvis = f.Canvis[len(f.Canvis)-maxReglesHistEnt:]
	}
	for {
		raw, err := json.MarshalIndent(f, "", "  ")
		if err != nil {
			return
		}
		if len(raw)+1 <= maxReglesHist || len(f.Canvis) <= 1 {
			_ = escriuPrivat(n.casa, fitxerReglesHist, append(raw, '\n'))
			return
		}
		f.Canvis = f.Canvis[len(f.Canvis)/4+1:]
	}
}

func (p *panell) registraReglesHist(m *http.ServeMux) {
	m.HandleFunc("GET /api/organismes/regles-historial", func(w http.ResponseWriter, r *http.Request) {
		org := strings.TrimSpace(r.URL.Query().Get("organisme"))
		if org != "" && !slugOrganismeValid(org) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "organisme no vàlid", "codi": "peticio"})
			return
		}
		deixa, err := p.n.pany()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "node ocupat"})
			return
		}
		f, err := p.n.carregaReglesHist()
		deixa()
		if err != nil {
			escriuResp(w, http.StatusInternalServerError, map[string]string{"error": "no s'ha pogut llegir l'historial de regles"})
			return
		}
		out := []canviRegla{}
		for i := len(f.Canvis) - 1; i >= 0 && len(out) < 20; i-- {
			c := f.Canvis[i]
			if org != "" && c.OrganismeID != org {
				continue
			}
			c.Abans = versioRegla{Titol: amagaSecretRegla(c.Abans.Titol), Regla: amagaSecretRegla(c.Abans.Regla), Excepcio: amagaSecretRegla(c.Abans.Excepcio)}
			if c.Ara != nil {
				v := versioRegla{Titol: amagaSecretRegla(c.Ara.Titol), Regla: amagaSecretRegla(c.Ara.Regla), Excepcio: amagaSecretRegla(c.Ara.Excepcio)}
				c.Ara = &v
			}
			out = append(out, c)
		}
		escriuResp(w, http.StatusOK, map[string]any{"canvis": out, "total": len(out)})
	})
}
