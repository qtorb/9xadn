//go:build !js

package main

// Memòria de descartes: propostes que el propietari ha rebutjat des del
// panell i, si l'ha escrita, la condició «Reconsidera si…».
//
// Es desa a descartes.json (0600, escriptura atòmica, lectura amb Lstat sense
// seguir enllaços, ≤ 64 KiB) dins la carpeta privada del node. Només hi ha el
// resum de la proposta (el mateix que ja es desa a mcp-porta.json), l'assistent,
// la data i la condició. No es fa cap crida de xarxa.
//
//	GET  /api/descartes   els descartes, el més recent primer
//	POST /api/descartes   {"accio":"esborra","id":"…"} o {"accio":"buida"}
//
// El rebuig en si continua passant per POST /api/aprova, que accepta el camp
// opcional «reconsiderar_si» quan decisio és «denega».

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	fitxerDescartes = "descartes.json"
	maxDescartes    = 64 << 10
	maxEntradesDesc = 100
	maxReconsiderar = 300
	versioDescartes = 1
	maxResumDescart = 600
)

type descart struct {
	ID             string `json:"id"`
	Solicitud      string `json:"solicitud,omitempty"`
	Resum          string `json:"resum"`
	Assistent      string `json:"assistent,omitempty"`
	Quan           string `json:"quan"`
	ReconsiderarSi string `json:"reconsiderar_si,omitempty"`
	// v0.03.2: organisme digital de la proposta rebutjada. Buit = inicial.
	Organisme string `json:"organisme,omitempty"`
}

type fitxerDescartesJSON struct {
	Versio    int       `json:"versio"`
	Descartes []descart `json:"descartes"`
}

var errReconsiderar = errors.New("la condició «Reconsidera si…» no és vàlida (màxim 300 caràcters, una sola línia)")

// reconsiderarValid neteja i valida la condició opcional. Torna el text
// normalitzat (espais col·lapsats) o error.
func reconsiderarValid(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", errReconsiderar
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return "", errReconsiderar
		}
	}
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > maxReconsiderar || len(s) > 4*maxReconsiderar {
		return "", errReconsiderar
	}
	if s != "" && teSecret(s) {
		return "", errors.New("la condició no pot contenir secrets, tokens ni claus")
	}
	return s, nil
}

func retalla(s string, max int) string {
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.RuneStart(s[max]) {
		max--
	}
	return s[:max]
}

func (n *node) carregaDescartes() (*fitxerDescartesJSON, error) {
	f := &fitxerDescartesJSON{Versio: versioDescartes, Descartes: []descart{}}
	raw, err := llegeixPrivat(n.casa, fitxerDescartes)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxDescartes {
		return nil, ErrFitxerNoSegur
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != versioDescartes {
		return nil, ErrFitxerNoSegur
	}
	nets := []descart{}
	for _, d := range f.Descartes {
		if d.ID == "" || len(d.ID) > 64 || !horaValida(d.Quan) {
			continue
		}
		c, err := reconsiderarValid(d.ReconsiderarSi)
		if err != nil {
			c = ""
		}
		d.ReconsiderarSi = c
		d.Resum = retalla(amaga(d.Resum), maxResumDescart)
		d.Assistent = retalla(d.Assistent, maxAgent)
		if d.Organisme != "" && !slugOrganismeValid(d.Organisme) {
			d.Organisme = ""
		}
		nets = append(nets, d)
	}
	if len(nets) > maxEntradesDesc {
		nets = nets[len(nets)-maxEntradesDesc:]
	}
	f.Descartes = nets
	return f, nil
}

func (n *node) desaDescartes(f *fitxerDescartesJSON) error {
	if len(f.Descartes) == 0 {
		// No se segueix cap enllaç: si el fitxer no és regular, no es toca.
		if _, err := n.carregaDescartes(); err != nil {
			return err
		}
		err := os.Remove(filepath.Join(n.casa, fitxerDescartes))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for len(f.Descartes) > maxEntradesDesc {
		f.Descartes = f.Descartes[1:]
	}
	for len(f.Descartes) > 1 {
		raw, err := json.MarshalIndent(f, "", "  ")
		if err != nil {
			return err
		}
		if len(raw)+1 <= maxDescartes {
			break
		}
		f.Descartes = f.Descartes[1:]
	}
	return desaJSON(n.casa, fitxerDescartes, f)
}

// dadesSolicitud busca el resum i l'assistent d'una sol·licitud: primer a les
// propostes MCP i, si no, al tipus i destí de la sol·licitud del perímetre.
func (n *node) dadesSolicitud(ctx context.Context, dirBustia, solicitud string) (resum, assistent string) {
	p := &portaMCP{n: n}
	if f, err := p.carregaPropostes(); err == nil {
		if x, ok := f.Propostes[solicitud]; ok {
			resum = strings.TrimSpace(x.Agent + " proposa " + x.Accio)
			if x.Recurs != "" {
				resum += " sobre " + x.Recurs
			}
			if x.Resum != "" {
				resum += ": " + x.Resum
			}
			return retalla(amaga(resum), maxResumDescart), retalla(x.Agent, maxAgent)
		}
	}
	if dirBustia == "" {
		return "", ""
	}
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return "", ""
	}
	defer b.Tanca()
	if s, ok := e.Pendents[solicitud]; ok {
		return retalla(string(s.Tipus)+" → "+s.DestiID, maxResumDescart), ""
	}
	return "", ""
}

// organismeDeSolicitud torna l'organisme digital d'una proposta MCP (buit si
// no és una proposta MCP o és de l'organisme inicial).
func (n *node) organismeDeSolicitud(solicitud string) string {
	p := &portaMCP{n: n}
	if f, err := p.carregaPropostes(); err == nil {
		if x, ok := f.Propostes[solicitud]; ok && x.OrganismeID != organismeInicial {
			return x.OrganismeID
		}
	}
	return ""
}

// registraDescart desa un rebuig. Es crida amb el pany del node lliure.
func (n *node) registraDescart(solicitud, resum, assistent, condicio string) error {
	orgDesc := n.organismeDeSolicitud(solicitud)
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	f, err := n.carregaDescartes()
	if err != nil {
		return err
	}
	var r [8]byte
	if _, err := rand.Read(r[:]); err != nil {
		return err
	}
	if resum == "" {
		resum = "Proposta rebutjada"
	}
	f.Descartes = append(f.Descartes, descart{ID: hex.EncodeToString(r[:]), Solicitud: retalla(solicitud, 128), Resum: resum, Assistent: assistent, Quan: ara(n.ara()), ReconsiderarSi: condicio, Organisme: orgDesc})
	return n.desaDescartes(f)
}

func (n *node) llistaDescartes() ([]descart, error) {
	deixa, err := n.pany()
	if err != nil {
		return nil, err
	}
	defer deixa()
	f, err := n.carregaDescartes()
	if err != nil {
		return nil, err
	}
	out := make([]descart, 0, len(f.Descartes))
	for i := len(f.Descartes) - 1; i >= 0; i-- {
		out = append(out, f.Descartes[i])
	}
	return out, nil
}

func (n *node) esborraDescart(id string, tots bool) error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	f, err := n.carregaDescartes()
	if err != nil {
		return err
	}
	if tots {
		f.Descartes = []descart{}
		return n.desaDescartes(f)
	}
	for i, d := range f.Descartes {
		if d.ID == id {
			f.Descartes = append(f.Descartes[:i], f.Descartes[i+1:]...)
			return n.desaDescartes(f)
		}
	}
	return errMemoriaNoHi
}

func (p *panell) registraDescartes(m *http.ServeMux) {
	m.HandleFunc("GET /api/descartes", func(w http.ResponseWriter, r *http.Request) {
		ds, err := p.n.llistaDescartes()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'han pogut llegir els descartes"})
			return
		}
		escriuResp(w, http.StatusOK, map[string]any{"descartes": ds, "total": len(ds)})
	})
	m.HandleFunc("POST /api/descartes", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Accio string `json:"accio"`
			ID    string `json:"id"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		switch {
		case cos.Accio == "buida" && cos.ID == "":
			if err := p.n.esborraDescart("", true); err != nil {
				escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'han pogut esborrar els descartes"})
				return
			}
		case cos.Accio == "esborra" && cos.ID != "" && len(cos.ID) <= 64:
			if err := p.n.esborraDescart(cos.ID, false); err != nil {
				escriuResp(w, http.StatusNotFound, map[string]string{"error": "aquest descart ja no existeix"})
				return
			}
		default:
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "peticio"})
			return
		}
		ds, err := p.n.llistaDescartes()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "descartes"})
			return
		}
		escriuResp(w, http.StatusOK, map[string]any{"ok": true, "descartes": ds, "total": len(ds)})
	})
}
