//go:build !js

package main

// Memòria versionada: historial local de les versions anteriors de cada nota
// o criteri de la memòria compartida.
//
// Quan una nota existent canvia (des del panell amb POST /api/memoria o des
// d'un assistent amb 9x_memoria_desa, només si canvia el valor, el projecte o
// «només lectura») o s'esborra des del panell, es desa l'estat ANTERIOR a
// memoria-historial.json (0600, escriptura atòmica, lectura amb Lstat sense
// seguir enllaços, ≤ 256 KiB, ≤ 20 versions per clau i ≤ 200 en total; quan
// se supera un límit s'esborren les versions més antigues). Només local: no es
// fa cap crida de xarxa.
//
// memoria.json no canvia de format i 9x_memoria_llegeix continua tornant el
// valor vigent.
//
//	GET  /api/memoria/historial?clau=<clau>   versions d'una clau (la més nova primer)
//	GET  /api/memoria/historial               versions recents de totes les claus + notes esborrades recuperables
//	POST /api/memoria/restaura                {"clau":"…","versio":1}

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"unicode/utf8"
)

const (
	fitxerHistorial    = "memoria-historial.json"
	maxHistorial       = 256 << 10
	maxVersionsPerClau = 20
	maxVersionsTotal   = 200
	versioHistorial    = 1
	maxRecentsHist     = 50
)

const (
	motiuActualitzada = "actualitzada"
	motiuEsborrada    = "esborrada"
	motiuRestaurada   = "restaurada"
)

// versioMemoria és l'estat anterior d'una nota, desat abans de canviar-la.
type versioMemoria struct {
	Versio       int    `json:"versio"`
	Clau         string `json:"clau"`
	Valor        string `json:"valor"`
	Projecte     string `json:"projecte,omitempty"`
	NomesLectura bool   `json:"nomes_lectura,omitempty"`
	Autor        string `json:"autor"`
	Modificat    string `json:"modificat"`
	Motiu        string `json:"motiu"`
	Quan         string `json:"quan,omitempty"`
}

type fitxerHistorialJSON struct {
	Versio   int             `json:"versio"`
	Entrades []versioMemoria `json:"entrades"`
}

var (
	errVersioNoHi    = errors.New("aquesta versió ja no és a l'historial")
	errRestauraIgual = errors.New("la nota ja és exactament aquesta versió")
)

func motiuValid(m string) bool {
	return m == motiuActualitzada || m == motiuEsborrada || m == motiuRestaurada
}

func (n *node) carregaHistorial() (*fitxerHistorialJSON, error) {
	f := &fitxerHistorialJSON{Versio: versioHistorial, Entrades: []versioMemoria{}}
	raw, err := llegeixPrivat(n.casa, n.fitxerHistorialActual())
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxHistorial {
		return nil, ErrFitxerNoSegur
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != versioHistorial {
		return nil, ErrFitxerNoSegur
	}
	nets := []versioMemoria{}
	for _, v := range f.Entrades {
		if v.Versio < 1 || !textValid(v.Clau, maxClauMemoria, false) || len(v.Valor) > maxValorMemoria || !utf8.ValidString(v.Valor) || !motiuValid(v.Motiu) {
			continue
		}
		if v.Modificat != "" && !horaValida(v.Modificat) {
			v.Modificat = ""
		}
		if v.Quan != "" && !horaValida(v.Quan) {
			v.Quan = ""
		}
		nets = append(nets, v)
	}
	f.Entrades = nets
	podaHistorial(f)
	return f, nil
}

// podaHistorial aplica els límits per clau i total (treu primer les més antigues).
func podaHistorial(f *fitxerHistorialJSON) {
	// Per clau: conserva només les maxVersionsPerClau més noves.
	vist := map[string]int{}
	treu := make([]bool, len(f.Entrades))
	for i := len(f.Entrades) - 1; i >= 0; i-- {
		k := f.Entrades[i].Clau
		vist[k]++
		if vist[k] > maxVersionsPerClau {
			treu[i] = true
		}
	}
	queden := []versioMemoria{}
	for i, v := range f.Entrades {
		if !treu[i] {
			queden = append(queden, v)
		}
	}
	// En total: treu les més antigues.
	if len(queden) > maxVersionsTotal {
		queden = queden[len(queden)-maxVersionsTotal:]
	}
	f.Entrades = queden
}

func midaHistorial(f *fitxerHistorialJSON) int {
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return maxHistorial + 1
	}
	return len(raw) + 1
}

func (n *node) desaHistorial(f *fitxerHistorialJSON) error {
	podaHistorial(f)
	for len(f.Entrades) > 0 && midaHistorial(f) > maxHistorial {
		f.Entrades = f.Entrades[1:]
	}
	return desaJSON(n.casa, n.fitxerHistorialActual(), f)
}

// afegeixVersio desa l'estat anterior d'una nota. Cal tenir el pany del node.
// Si l'historial no es pot llegir de manera segura (enllaç, massa gran,
// malmès), no s'hi escriu a sobre: el canvi de la nota continua igualment.
func (n *node) afegeixVersio(prev entradaMemoria, motiu string) {
	_ = n.desaVersio(prev, motiu)
}

// desaVersio és afegeixVersio per a qui no ha de canviar la nota si la versió
// anterior no s'ha pogut desar.
func (n *node) desaVersio(prev entradaMemoria, motiu string) error {
	f, err := n.carregaHistorial()
	if err != nil {
		if n.log != nil {
			_, _ = n.log.Write([]byte("historial de la memòria no disponible: no s'ha desat la versió anterior\n"))
		}
		return err
	}
	seguent := 1
	for _, v := range f.Entrades {
		if v.Clau == prev.Clau && v.Versio >= seguent {
			seguent = v.Versio + 1
		}
	}
	f.Entrades = append(f.Entrades, versioMemoria{
		Versio: seguent, Clau: prev.Clau, Valor: prev.Valor, Projecte: prev.Projecte, NomesLectura: prev.NomesLectura,
		Autor: prev.Autor, Modificat: prev.Actualitzat, Motiu: motiu, Quan: ara(n.ara()),
	})
	if err := n.desaHistorial(f); err != nil {
		if n.log != nil {
			_, _ = n.log.Write([]byte("no s'ha pogut desar l'historial de la memòria\n"))
		}
		return err
	}
	return nil
}

// mateixContingut diu si dues entrades tenen el mateix valor, projecte i marca.
func mateixContingut(a, b entradaMemoria) bool {
	return a.Valor == b.Valor && strings.TrimSpace(a.Projecte) == strings.TrimSpace(b.Projecte) && a.NomesLectura == b.NomesLectura && tierDe(a) == tierDe(b)
}

// versioVista és una versió tal com la veu el propietari al panell.
type versioVista struct {
	Versio       int    `json:"versio"`
	Clau         string `json:"clau"`
	Valor        string `json:"valor"`
	Projecte     string `json:"projecte,omitempty"`
	NomesLectura bool   `json:"nomes_lectura"`
	Autor        string `json:"autor"`
	Modificat    string `json:"modificat"`
	Motiu        string `json:"motiu"`
	Quan         string `json:"quan,omitempty"`
	Existeix     bool   `json:"existeix"`
}

func vistaVersio(v versioMemoria, existeix bool) versioVista {
	return versioVista{Versio: v.Versio, Clau: amaga(v.Clau), Valor: amaga(v.Valor), Projecte: amaga(v.Projecte), NomesLectura: v.NomesLectura,
		Autor: retalla(v.Autor, maxAgent), Modificat: v.Modificat, Motiu: v.Motiu, Quan: v.Quan, Existeix: existeix}
}

// versionsPerClau compta les versions desades de cada clau.
func (n *node) versionsPerClau() map[string]int {
	out := map[string]int{}
	f, err := n.carregaHistorial()
	if err != nil {
		return out
	}
	for _, v := range f.Entrades {
		out[v.Clau]++
	}
	return out
}

// historialMemoria torna les versions (la més nova primer). Amb clau buida,
// les més recents de totes les claus i, a més, l'última versió de cada nota
// esborrada que es pot recuperar.
func (n *node) historialMemoria(clau string) ([]versioVista, []versioVista, error) {
	p := &portaMCP{n: n}
	m, err := p.carregaMemoria()
	if err != nil {
		return nil, nil, err
	}
	f, err := n.carregaHistorial()
	if err != nil {
		return nil, nil, err
	}
	hist := []versioVista{}
	for i := len(f.Entrades) - 1; i >= 0; i-- {
		v := f.Entrades[i]
		if clau != "" && v.Clau != clau {
			continue
		}
		if clau == "" && len(hist) >= maxRecentsHist {
			break
		}
		_, ex := m.Entrades[v.Clau]
		hist = append(hist, vistaVersio(v, ex))
	}
	esb := []versioVista{}
	if clau == "" {
		vist := map[string]bool{}
		for i := len(f.Entrades) - 1; i >= 0; i-- {
			v := f.Entrades[i]
			if _, ex := m.Entrades[v.Clau]; ex || vist[v.Clau] {
				continue
			}
			vist[v.Clau] = true
			esb = append(esb, vistaVersio(v, false))
		}
	}
	return hist, esb, nil
}

// restauraVersio torna a posar una versió anterior com a valor vigent. Si la
// nota existeix, abans desa el seu estat actual (motiu «restaurada»), de
// manera que restaurar també es pot desfer.
func (n *node) restauraVersio(clau string, versio int) (notaPanell, error) {
	clau = strings.TrimSpace(clau)
	if !textValid(clau, maxClauMemoria, false) || versio < 1 {
		return notaPanell{}, errMemoriaPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return notaPanell{}, err
	}
	defer deixa()
	p := &portaMCP{n: n}
	m, err := p.carregaMemoria()
	if err != nil {
		return notaPanell{}, err
	}
	f, err := n.carregaHistorial()
	if err != nil {
		return notaPanell{}, err
	}
	var tria *versioMemoria
	for i := range f.Entrades {
		if f.Entrades[i].Clau == clau && f.Entrades[i].Versio == versio {
			tria = &f.Entrades[i]
			break
		}
	}
	if tria == nil {
		return notaPanell{}, errVersioNoHi
	}
	if teSecret(clau, tria.Valor) || teSecret(tria.Projecte) {
		return notaPanell{}, errMemoriaSecret
	}
	prev, existeix := m.Entrades[clau]
	nova := entradaMemoria{Clau: clau, Valor: tria.Valor, Projecte: tria.Projecte, NomesLectura: tria.NomesLectura, Autor: autorHuma, NodeOrigen: n.cfg.Node, Actualitzat: ara(n.ara()), Versio: 1}
	if existeix {
		if mateixContingut(prev, nova) {
			return notaPanell{}, errRestauraIgual
		}
		nova.Versio = prev.Versio + 1
		n.afegeixVersio(prev, motiuRestaurada)
	} else if len(m.Entrades) >= maxEntradesMem {
		return notaPanell{}, errMemoriaPlena
	}
	sum := sha256.Sum256([]byte(nova.Valor))
	nova.SHA256 = hex.EncodeToString(sum[:])
	m.Entrades[clau] = nova
	if err := p.oblidaEsborrada(clau); err != nil {
		return notaPanell{}, err
	}
	if err := desaJSON(n.casa, (&portaMCP{n: n}).fitxerMemoriaActual(), m); err != nil {
		return notaPanell{}, err
	}
	return notaPanell{Clau: amaga(nova.Clau), Valor: amaga(nova.Valor), Autor: nova.Autor, NodeOrigen: nova.NodeOrigen, Actualitzat: nova.Actualitzat, Versio: nova.Versio, NomesLectura: nova.NomesLectura, Projecte: amaga(projecteDeEntrada(nova))}, nil
}

func (p *panell) registraHistorial(m *http.ServeMux) {
	m.HandleFunc("GET /api/memoria/historial", func(w http.ResponseWriter, r *http.Request) {
		clau := strings.TrimSpace(r.URL.Query().Get("clau"))
		if clau != "" && !textValid(clau, maxClauMemoria, false) {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "peticio"})
			return
		}
		deixa, err := p.n.pany()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "node ocupat"})
			return
		}
		hist, esb, err := p.n.historialMemoria(clau)
		deixa()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'ha pogut llegir l'historial de la memòria"})
			return
		}
		res := map[string]any{"historial": hist, "total": len(hist)}
		if clau != "" {
			res["clau"] = clau
		} else {
			res["esborrades"] = esb
		}
		escriuResp(w, http.StatusOK, res)
	})
	m.HandleFunc("POST /api/memoria/restaura", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Clau   string `json:"clau"`
			Versio int    `json:"versio"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		nota, err := p.n.restauraVersio(cos.Clau, cos.Versio)
		switch {
		case err == nil:
		case errors.Is(err, errMemoriaPeticio):
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "peticio", "codi": "peticio"})
			return
		case errors.Is(err, errMemoriaSecret):
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": err.Error(), "codi": errSecret})
			return
		case errors.Is(err, errVersioNoHi):
			escriuResp(w, http.StatusNotFound, map[string]string{"error": err.Error(), "codi": errNoTrobat})
			return
		case errors.Is(err, errRestauraIgual):
			escriuResp(w, http.StatusConflict, map[string]string{"error": err.Error(), "codi": "sense_canvis"})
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
		escriuResp(w, http.StatusOK, map[string]any{"ok": true, "nota": nota, "notes": notes, "total": len(notes)})
	})
}
