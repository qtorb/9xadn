//go:build !js

package main

// Memòria compartida editable des del panell local (el propietari humà).
// El propietari pot llegir el contingut de cada nota, crear-ne, editar-ne el
// valor, marcar-la com a «només lectura» (els assistents la poden llegir però
// 9x_memoria_desa no la pot sobreescriure) i esborrar-la.
//
//	GET  /api/memoria   totes les notes amb el contingut (només loopback, mateix origen)
//	POST /api/memoria   {"accio":"crea"|"edita"|"esborra", "clau", "valor", "nomes_lectura"}
//
// /api/estat continua sense mostrar mai el contingut de la memòria.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const fitxerEsborrades = "memoria-esborrades.json"

// fitxerEsborradesJSON recorda les notes que el propietari ha esborrat des del
// panell, perquè la sincronització amb la colònia no les torni a importar.
type fitxerEsborradesJSON struct {
	Versio     int               `json:"versio"`
	Esborrades map[string]string `json:"esborrades"`
}

func (p *portaMCP) carregaEsborrades() (*fitxerEsborradesJSON, error) {
	f := &fitxerEsborradesJSON{Versio: versioMCP, Esborrades: map[string]string{}}
	raw, err := llegeixPrivat(p.n.casa, p.fitxerEsborradesActual())
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != versioMCP {
		return nil, ErrFitxerNoSegur
	}
	if f.Esborrades == nil {
		f.Esborrades = map[string]string{}
	}
	return f, nil
}

func (p *portaMCP) desaEsborrades(f *fitxerEsborradesJSON) error {
	if len(f.Esborrades) == 0 {
		err := os.Remove(filepath.Join(p.n.casa, p.fitxerEsborradesActual()))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return desaJSON(p.n.casa, p.fitxerEsborradesActual(), f)
}

// oblidaEsborrada treu la marca d'esborrat d'una clau que es torna a desar.
func (p *portaMCP) oblidaEsborrada(clau string) error {
	f, err := p.carregaEsborrades()
	if err != nil {
		return err
	}
	if _, ok := f.Esborrades[clau]; !ok {
		return nil
	}
	delete(f.Esborrades, clau)
	return p.desaEsborrades(f)
}

// notaPanell és una nota tal com la veu el propietari al panell.
type notaPanell struct {
	Clau         string `json:"clau"`
	Valor        string `json:"valor"`
	Autor        string `json:"autor"`
	NodeOrigen   string `json:"node_origen,omitempty"`
	Actualitzat  string `json:"actualitzat"`
	Versio       int    `json:"versio"`
	NomesLectura bool   `json:"nomes_lectura"`
	// Projecte és el projecte de la nota (criteri estructurat o camp desat).
	Projecte string `json:"projecte,omitempty"`
	// Versions és el nombre de versions anteriors desades a l'historial.
	Versions     int    `json:"versions"`
	ValidFrom    string `json:"valid_from,omitempty"`
	ValidUntil   string `json:"valid_until,omitempty"`
	SupersededBy string `json:"superseded_by,omitempty"`
	Caducada     bool   `json:"caducada,omitempty"`
	Tier         string `json:"tier,omitempty"`
}

func (n *node) llistaMemoriaPanell() ([]notaPanell, error) {
	if _, err := n.organismeAlWorkspaceActiu(""); err != nil {
		if errors.Is(err, errOrgCapAlWorkspace) {
			return []notaPanell{}, nil
		}
		return nil, err
	}
	p := &portaMCP{n: n}
	m, err := p.carregaMemoria()
	if err != nil {
		return nil, err
	}
	versions := n.versionsPerClau()
	out := []notaPanell{}
	for _, k := range slices.Sorted(maps.Keys(m.Entrades)) {
		x := m.Entrades[k]
		out = append(out, notaPanell{Clau: amaga(x.Clau), Valor: amaga(x.Valor), Autor: x.Autor, NodeOrigen: x.NodeOrigen, Actualitzat: x.Actualitzat, Versio: x.Versio, NomesLectura: x.NomesLectura, Projecte: amaga(projecteDeEntrada(x)), Versions: versions[k],
			ValidFrom: x.ValidFrom, ValidUntil: x.ValidUntil, SupersededBy: amaga(x.SupersededBy), Caducada: caducadaA(x, n.ara()) || x.SupersededBy != "", Tier: tierDe(x)})
	}
	return out, nil
}

var (
	errMemoriaPeticio  = errors.New("petició no vàlida")
	errMemoriaSecret   = errors.New("la memòria compartida no pot contenir secrets, tokens ni claus")
	errMemoriaExisteix = errors.New("ja hi ha una nota amb aquesta clau")
	errMemoriaNoHi     = errors.New("aquesta nota ja no existeix")
	errMemoriaPlena    = errors.New("la memòria compartida és plena")
)

type peticioMemoria struct {
	Accio        string  `json:"accio"`
	Clau         string  `json:"clau"`
	Valor        *string `json:"valor"`
	NomesLectura *bool   `json:"nomes_lectura"`
	Projecte     *string `json:"projecte,omitempty"`
	ValidFrom    *string `json:"valid_from,omitempty"`
	ValidUntil   *string `json:"valid_until,omitempty"`
	SupersededBy *string `json:"superseded_by,omitempty"`
	Tier         *string `json:"tier,omitempty"`
}

// canviaMemoriaPanell aplica una acció del propietari sobre memoria.json.
// El propietari pot editar també els blocs «només lectura»: la marca només
// frena els assistents.
func (n *node) canviaMemoriaPanell(in peticioMemoria) error {
	in.Clau = strings.TrimSpace(in.Clau)
	if !textValid(in.Clau, maxClauMemoria, false) {
		return errMemoriaPeticio
	}
	if in.Valor != nil && !textValid(*in.Valor, maxValorMemoria, true) {
		return errMemoriaPeticio
	}
	if in.Accio != "crea" && in.Accio != "edita" && in.Accio != "esborra" {
		return errMemoriaPeticio
	}
	if _, err := n.organismeAlWorkspaceActiu(""); err != nil {
		return err
	}
	if in.Accio == "crea" && in.Valor == nil {
		return errMemoriaPeticio
	}
	valor := ""
	if in.Valor != nil {
		valor = *in.Valor
	}
	if in.Projecte != nil && (in.Accio == "esborra" || !projecteValid(*in.Projecte, true)) {
		return errMemoriaPeticio
	}
	if in.Accio != "esborra" && teSecret(in.Clau, valor) {
		return errMemoriaSecret
	}
	if in.Projecte != nil && teSecret(*in.Projecte) {
		return errMemoriaSecret
	}
	if in.Accio == "esborra" && (in.ValidFrom != nil || in.ValidUntil != nil || in.SupersededBy != nil || in.Tier != nil) {
		return errMemoriaPeticio
	}
	tierNou := ""
	if in.Tier != nil {
		tn, ok := normalitzaTier(*in.Tier)
		if !ok {
			return errMemoriaPeticio
		}
		tierNou = tn
	}
	switch validaTemporalitat(in.ValidFrom, in.ValidUntil, in.SupersededBy) {
	case errSecret:
		return errMemoriaSecret
	case errArguments:
		return errMemoriaPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	p := &portaMCP{n: n}
	m, err := p.carregaMemoria()
	if err != nil {
		return err
	}
	prev, existeix := m.Entrades[in.Clau]
	araStr := n.horaEscripturaNota(n.ambitMemoria(""))
	switch in.Accio {
	case "crea":
		if existeix {
			return errMemoriaExisteix
		}
		if len(m.Entrades) >= maxEntradesMem {
			return errMemoriaPlena
		}
		sum := sha256.Sum256([]byte(valor))
		// El que escriu la persona, només ho canvia la persona: una nota nova
		// des del panell queda protegida si no es diu explícitament el contrari.
		nl := in.NomesLectura == nil || *in.NomesLectura
		m.Entrades[in.Clau] = entradaMemoria{Clau: in.Clau, Valor: valor, Autor: autorHuma, NodeOrigen: n.cfg.Node, Actualitzat: araStr, Versio: 1, SHA256: hex.EncodeToString(sum[:]), NomesLectura: nl}
		if in.Projecte != nil {
			x := m.Entrades[in.Clau]
			x.Projecte = strings.TrimSpace(*in.Projecte)
			m.Entrades[in.Clau] = x
		}
		x := m.Entrades[in.Clau]
		aplicaTemporalitat(&x, in.ValidFrom, in.ValidUntil, in.SupersededBy)
		if !ordreTemporalValid(x) {
			return errMemoriaPeticio
		}
		x.Tier = tierNou
		m.Entrades[in.Clau] = x
		if err := p.oblidaEsborrada(in.Clau); err != nil {
			return err
		}
	case "edita":
		if !existeix {
			return errMemoriaNoHi
		}
		if in.Valor == nil && in.NomesLectura == nil && in.Projecte == nil && in.ValidFrom == nil && in.ValidUntil == nil && in.SupersededBy == nil && in.Tier == nil {
			return errMemoriaPeticio
		}
		abans := prev
		textCanviat := in.Valor != nil && valor != prev.Valor
		if textCanviat {
			sum := sha256.Sum256([]byte(valor))
			prev.Valor = valor
			prev.SHA256 = hex.EncodeToString(sum[:])
			prev.Autor = autorHuma
			prev.NodeOrigen = n.cfg.Node
			prev.Actualitzat = araStr
			prev.Versio++
		}
		switch {
		case in.NomesLectura != nil:
			prev.NomesLectura = *in.NomesLectura
		case textCanviat:
			// Text nou escrit per la persona sense dir res de la protecció:
			// la nota passa a ser de la persona i queda protegida.
			prev.NomesLectura = true
		}
		if in.Projecte != nil {
			prev.Projecte = strings.TrimSpace(*in.Projecte)
		}
		aplicaTemporalitat(&prev, in.ValidFrom, in.ValidUntil, in.SupersededBy)
		if in.Tier != nil {
			prev.Tier = tierNou
		}
		if !ordreTemporalValid(prev) {
			return errMemoriaPeticio
		}
		if !mateixContingut(abans, prev) {
			n.afegeixVersio(abans, motiuActualitzada)
		}
		prev.ViaAprovacio = ""
		m.Entrades[in.Clau] = prev
	case "esborra":
		if !existeix {
			return errMemoriaNoHi
		}
		n.afegeixVersio(prev, motiuEsborrada)
		delete(m.Entrades, in.Clau)
		esb, err := p.carregaEsborrades()
		if err != nil {
			return err
		}
		esb.Esborrades[in.Clau] = araStr
		if err := p.desaEsborrades(esb); err != nil {
			return err
		}
	}
	return desaJSON(n.casa, (&portaMCP{n: n}).fitxerMemoriaActual(), m)
}

// registraMemoria afegeix els endpoints de la memòria editable al panell.
func (p *panell) registraMemoria(m *http.ServeMux) {
	m.HandleFunc("GET /api/memoria", func(w http.ResponseWriter, r *http.Request) {
		deixa, err := p.n.pany()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "node ocupat"})
			return
		}
		notes, err := p.n.llistaMemoriaPanell()
		deixa()
		if err != nil {
			escriuResp(w, http.StatusInternalServerError, map[string]string{"error": "no s'ha pogut llegir la memòria"})
			return
		}
		escriuResp(w, http.StatusOK, map[string]any{"notes": notes, "total": len(notes)})
	})
	m.HandleFunc("POST /api/memoria", func(w http.ResponseWriter, r *http.Request) {
		var cos peticioMemoria
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cos); err != nil {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		if _, err := dec.Token(); !errors.Is(err, io.EOF) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		switch err := p.n.canviaMemoriaPanell(cos); {
		case err == nil:
			if (cos.Accio == "crea" || cos.Accio == "edita") && cos.Valor != nil {
				p.n.comptaDesat()
			}
		case errors.Is(err, errOrgCapAlWorkspace):
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error(), "codi": "sense_organisme"})
			return
		case errors.Is(err, errMemoriaPeticio), errors.Is(err, errMemoriaSecret), errors.Is(err, errMemoriaExisteix):
			codi := "peticio"
			if errors.Is(err, errMemoriaSecret) {
				codi = errSecret
			} else if errors.Is(err, errMemoriaExisteix) {
				codi = "ja_existeix"
			}
			if codi == errSecret {
				valor := ""
				if cos.Valor != nil {
					valor = *cos.Valor
				}
				proj := ""
				if cos.Projecte != nil {
					proj = *cos.Projecte
				}
				escriuResp(w, http.StatusBadRequest, respSecretPanell(err, campSecret{"clau", cos.Clau}, campSecret{"valor", valor}, campSecret{"projecte", proj}))
				return
			}
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error(), "codi": codi})
			return
		case errors.Is(err, errMemoriaNoHi):
			escriuResp(w, http.StatusNotFound, map[string]string{"error": err.Error(), "codi": errNoTrobat})
			return
		default:
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		deixa, err := p.n.pany()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "node ocupat"})
			return
		}
		notes, err := p.n.llistaMemoriaPanell()
		deixa()
		if err != nil {
			escriuResp(w, http.StatusInternalServerError, map[string]string{"error": "no s'ha pogut llegir la memòria"})
			return
		}
		escriuResp(w, http.StatusOK, map[string]any{"ok": true, "notes": notes, "total": len(notes)})
	})
}
