//go:build !js

package main

// Comptadors d'ús estrictament locals.
//
// Es desen a comptadors-locals.json (0600, escriptura atòmica, lectura amb
// Lstat sense seguir enllaços i amb límit de mida) dins la carpeta privada del
// node. Només hi ha recomptes agregats i dates de calendari: mai el contingut
// de les notes, noms de projecte, text de l'usuari ni identificadors. No es fa
// cap crida de xarxa.
//
//	GET  /api/comptadors            els comptadors (només lectura)
//	POST /api/comptadors/copia      {"fet":true}: suma un resum copiat
//	POST /api/comptadors/reinicia   {"confirma":true}: posa els comptadors a zero

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"
	"slices"
	"time"
)

const (
	fitxerComptadors = "comptadors-locals.json"
	maxComptadors    = 64 << 10
	maxDiesActius    = 3660
	versioComptadors = 1
)

type fitxerComptadorsJSON struct {
	Versio                  int      `json:"versio"`
	DiesActius              []string `json:"dies_actius"`
	SessionsIniciades       int      `json:"sessions_iniciades"`
	LecturesSessioPosterior int      `json:"lectures_sessio_posterior"`
	AssistentsVerificats    []string `json:"assistents_verificats"`
	CriterisDesats          int      `json:"criteris_desats"`
	ResumsCopiats           int      `json:"resums_copiats"`
	PrimerDesat             string   `json:"primer_desat,omitempty"`
}

// comptadorsVista és el que veu el panell.
type comptadorsVista struct {
	DiesActius              int      `json:"dies_actius"`
	PrimerDia               string   `json:"primer_dia,omitempty"`
	UltimDia                string   `json:"ultim_dia,omitempty"`
	SessionsIniciades       int      `json:"sessions_iniciades"`
	LecturesSessioPosterior int      `json:"lectures_sessio_posterior"`
	AssistentsVerificats    int      `json:"assistents_verificats"`
	Assistents              []string `json:"assistents"`
	CriterisDesats          int      `json:"criteris_desats"`
	ResumsCopiats           int      `json:"resums_copiats"`
	NomesLocal              bool     `json:"nomes_local"`
}

var reDia = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func comptadorsBuits() *fitxerComptadorsJSON {
	return &fitxerComptadorsJSON{Versio: versioComptadors, DiesActius: []string{}, AssistentsVerificats: []string{}}
}

// diaLocal és la data de calendari local (YYYY-MM-DD).
func diaLocal(t time.Time) string { return t.Local().Format("2006-01-02") }

// carregaComptadors llegeix el fitxer. Si no hi és, torna comptadors buits.
// Un enllaç, un fitxer que no és regular, massa gran o mal format es rebutja.
func (n *node) carregaComptadors() (*fitxerComptadorsJSON, error) {
	raw, err := llegeixPrivat(n.casa, fitxerComptadors)
	if errors.Is(err, os.ErrNotExist) {
		return comptadorsBuits(), nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxComptadors {
		return nil, ErrFitxerNoSegur
	}
	f := comptadorsBuits()
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != versioComptadors {
		return nil, ErrFitxerNoSegur
	}
	dies := []string{}
	for _, d := range f.DiesActius {
		if reDia.MatchString(d) && !slices.Contains(dies, d) {
			dies = append(dies, d)
		}
	}
	slices.Sort(dies)
	if len(dies) > maxDiesActius {
		dies = dies[len(dies)-maxDiesActius:]
	}
	f.DiesActius = dies
	ass := []string{}
	for _, a := range f.AssistentsVerificats {
		if (a == "claude" || a == "cursor") && !slices.Contains(ass, a) {
			ass = append(ass, a)
		}
	}
	slices.Sort(ass)
	f.AssistentsVerificats = ass
	if f.PrimerDesat != "" && !reDia.MatchString(f.PrimerDesat) {
		f.PrimerDesat = ""
	}
	for _, v := range []*int{&f.SessionsIniciades, &f.LecturesSessioPosterior, &f.CriterisDesats, &f.ResumsCopiats} {
		if *v < 0 {
			*v = 0
		}
	}
	return f, nil
}

// canviaComptadors aplica fn als comptadors sota el pany del node. Els errors
// no trenquen mai l'operació principal: els comptadors són accessoris.
func (n *node) canviaComptadors(fn func(f *fitxerComptadorsJSON, avui string)) {
	if n == nil || n.casa == "" {
		return
	}
	deixa, err := n.pany()
	if err != nil {
		return
	}
	defer deixa()
	f, err := n.carregaComptadors()
	if err != nil {
		return
	}
	fn(f, diaLocal(n.ara()))
	_ = desaJSON(n.casa, fitxerComptadors, f)
}

func marcaDia(f *fitxerComptadorsJSON, dia string) {
	if !slices.Contains(f.DiesActius, dia) {
		f.DiesActius = append(f.DiesActius, dia)
		slices.Sort(f.DiesActius)
		if len(f.DiesActius) > maxDiesActius {
			f.DiesActius = f.DiesActius[len(f.DiesActius)-maxDiesActius:]
		}
	}
}

// comptaSessio: un inici del node (panell o servidor MCP).
func (n *node) comptaSessio() {
	n.canviaComptadors(func(f *fitxerComptadorsJSON, avui string) {
		f.SessionsIniciades++
		marcaDia(f, avui)
	})
}

// comptaDesat: una nota o criteri desat (panell o MCP). Recorda el dia del primer desat.
func (n *node) comptaDesat() {
	n.canviaComptadors(func(f *fitxerComptadorsJSON, avui string) {
		f.CriterisDesats++
		marcaDia(f, avui)
		if f.PrimerDesat == "" {
			f.PrimerDesat = avui
		}
	})
}

// comptaLecturaMCP: una lectura correcta de la memòria per MCP. Si és un dia
// posterior al primer desat, compta com a continuïtat en una sessió posterior.
func (n *node) comptaLecturaMCP(client string) {
	n.canviaComptadors(func(f *fitxerComptadorsJSON, avui string) {
		marcaDia(f, avui)
		comptaAssistent(f, client)
		if f.PrimerDesat != "" && avui > f.PrimerDesat {
			f.LecturesSessioPosterior++
		}
	})
}

// comptaCridaMCP: una crida MCP real acabada d'un client conegut.
func (n *node) comptaCridaMCP(client string) {
	n.canviaComptadors(func(f *fitxerComptadorsJSON, avui string) {
		marcaDia(f, avui)
		comptaAssistent(f, client)
	})
}

func comptaAssistent(f *fitxerComptadorsJSON, client string) {
	if (client == "claude" || client == "cursor") && !slices.Contains(f.AssistentsVerificats, client) {
		f.AssistentsVerificats = append(f.AssistentsVerificats, client)
		slices.Sort(f.AssistentsVerificats)
	}
}

func (n *node) comptaResumCopiat() {
	n.canviaComptadors(func(f *fitxerComptadorsJSON, avui string) {
		f.ResumsCopiats++
		marcaDia(f, avui)
	})
}

func (f *fitxerComptadorsJSON) vista() comptadorsVista {
	v := comptadorsVista{
		DiesActius:              len(f.DiesActius),
		SessionsIniciades:       f.SessionsIniciades,
		LecturesSessioPosterior: f.LecturesSessioPosterior,
		AssistentsVerificats:    len(f.AssistentsVerificats),
		Assistents:              []string{},
		CriterisDesats:          f.CriterisDesats,
		ResumsCopiats:           f.ResumsCopiats,
		NomesLocal:              true,
	}
	if len(f.DiesActius) > 0 {
		v.PrimerDia = f.DiesActius[0]
		v.UltimDia = f.DiesActius[len(f.DiesActius)-1]
	}
	for _, a := range f.AssistentsVerificats {
		// Nom públic: el client «cursor» és Grok Build.
		if a == "cursor" {
			a = "grok-build"
		}
		v.Assistents = append(v.Assistents, a)
	}
	return v
}

func (n *node) llegeixComptadors() (comptadorsVista, error) {
	deixa, err := n.pany()
	if err != nil {
		return comptadorsVista{}, err
	}
	defer deixa()
	f, err := n.carregaComptadors()
	if err != nil {
		return comptadorsVista{}, err
	}
	return f.vista(), nil
}

func (n *node) reiniciaComptadors() error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	// No se segueix cap enllaç: si el fitxer no és regular, no es toca.
	if _, err := n.carregaComptadors(); err != nil {
		return err
	}
	return desaJSON(n.casa, fitxerComptadors, comptadorsBuits())
}

func cosJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
		return false
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
		return false
	}
	return true
}

func (p *panell) registraComptadors(m *http.ServeMux) {
	m.HandleFunc("GET /api/comptadors", func(w http.ResponseWriter, r *http.Request) {
		v, err := p.n.llegeixComptadors()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'han pogut llegir els comptadors locals"})
			return
		}
		escriuResp(w, http.StatusOK, v)
	})
	m.HandleFunc("POST /api/comptadors/copia", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Fet bool `json:"fet"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if !cos.Fet {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		p.n.comptaResumCopiat()
		v, err := p.n.llegeixComptadors()
		if err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "comptadors"})
			return
		}
		escriuResp(w, http.StatusOK, v)
	})
	m.HandleFunc("POST /api/comptadors/reinicia", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Confirma bool `json:"confirma"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		if !cos.Confirma {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		if err := p.n.reiniciaComptadors(); err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no s'han pogut reiniciar els comptadors locals"})
			return
		}
		escriuResp(w, http.StatusOK, comptadorsBuits().vista())
	})
}
