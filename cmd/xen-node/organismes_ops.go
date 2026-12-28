//go:build !js

package main

// Operacions del creador i gestor d'organismes digitals i plantilles .9x
// exportables i importables. Totes les escriptures venen del panell local
// (persona); cap eina MCP no arriba aquí.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/qtorb/9xadn/perimetre"
)

func (n *node) ambPanyOrganismes(fn func(reg *registreOrganismes) error) error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return err
	}
	if err := fn(reg); err != nil {
		return err
	}
	return n.desaOrganismes(reg)
}

func netejaText(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
}

// creaOrganisme crea un organisme des d'una plantilla de sèrie o en blanc.
func (n *node) creaOrganisme(nom, missio, plantillaID string) (string, error) {
	nom, missio = netejaText(nom), netejaText(missio)
	var base *plantillaInicial
	origen := "custom"
	if plantillaID != "" {
		p, ok := plantillaInicialPerID(plantillaID)
		if !ok {
			return "", errOrgPeticio
		}
		base = &p
		origen = p.ID
		if nom == "" {
			nom = p.Nom
		}
		if missio == "" {
			missio = p.Missio
		}
	}
	if !textOrganismeValid(nom, maxNomOrganisme, false) || !textOrganismeValid(missio, maxMissioOrganisme, true) {
		return "", errOrgPeticio
	}
	if teSecretOrganisme(nom, missio) {
		return "", errOrgSecret
	}
	id := ""
	err := n.ambPanyOrganismes(func(reg *registreOrganismes) error {
		if len(reg.Organismes) >= maxOrganismesLlista {
			return errOrgMassa
		}
		preferit := slugDesDeNom(nom)
		if base != nil && nom == base.Nom {
			preferit = base.ID
		}
		id = idLliure(reg, preferit)
		araStr := ara(n.ara())
		o := organisme{ID: id, Nom: nom, Missio: missio, Estat: estatOrgActiu, PlantillaOrigen: origen, ReglesHumanes: []reglaHumana{}, CreatEl: araStr, ActualitzatEl: araStr, WorkspaceID: n.workspaceActiuID()}
		if base != nil {
			o.ReglesHumanes = copiaRegles(base.Regles, araStr)
			o.Governanca = governancaPerDefecte(base.ID)
		}
		reg.Organismes = append(reg.Organismes, o)
		reg.ActiuID = id
		return nil
	})
	return id, err
}

func (n *node) activaOrganisme(id string) error {
	if !slugOrganismeValid(id) {
		return errOrgPeticio
	}
	return n.ambPanyOrganismes(func(reg *registreOrganismes) error {
		if trobaOrganisme(reg, id) == nil {
			return errOrgNoHi
		}
		reg.ActiuID = id
		return nil
	})
}

func (n *node) canviaEstatOrganisme(id, estat string) error {
	if !slugOrganismeValid(id) || !estatOrganismeValid(estat) {
		return errOrgPeticio
	}
	return n.ambPanyOrganismes(func(reg *registreOrganismes) error {
		o := trobaOrganisme(reg, id)
		if o == nil {
			return errOrgNoHi
		}
		o.Estat = estat
		n.marcaCanviOrganisme(o)
		return nil
	})
}

func (n *node) eliminaOrganisme(id string) error {
	if !slugOrganismeValid(id) {
		return errOrgPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return err
	}
	esborrat := trobaOrganisme(reg, id)
	if esborrat == nil {
		return errOrgNoHi
	}
	copiaEsborrat := *esborrat
	if len(reg.Organismes) <= 1 {
		return errOrgUltim
	}
	resta := make([]organisme, 0, len(reg.Organismes)-1)
	for _, o := range reg.Organismes {
		if o.ID != id {
			resta = append(resta, o)
		}
	}
	reg.Organismes = resta
	if reg.ActiuID == id {
		reg.ActiuID = resta[0].ID
	}
	if err := n.desaOrganismes(reg); err != nil {
		return err
	}
	// Els fitxers de memòria propis només es treuen un cop el registre nou
	// ja és al disc, i encara amb el pany agafat.
	n.esborraFitxersOrganisme(id)
	n.esborraLeasesOrganisme(id)
	n.oblidaExecucioActiva(id)
	// v0.03.2: làpida perquè la sincronització no el faci reaparèixer.
	n.desaLapida(id, &copiaEsborrat)
	return nil
}

// canviaReglaHumana crea, edita o esborra una regla humana. Només el panell.
func (n *node) canviaReglaHumana(orgID, accio, reglaID, titol, regla, excepcio string) error {
	resolt, err := n.organismeAlWorkspaceActiu(orgID)
	if err != nil {
		return err
	}
	orgID = resolt
	titol, regla, excepcio = netejaText(titol), netejaText(regla), netejaText(excepcio)
	switch accio {
	case "crea":
		if !textOrganismeValid(regla, maxTextRegla, false) || !textOrganismeValid(titol, maxTitolRegla, true) || !textOrganismeValid(excepcio, maxExcepcioRegla, true) {
			return errOrgPeticio
		}
	case "edita":
		if !reIDRegla.MatchString(reglaID) || !textOrganismeValid(regla, maxTextRegla, false) || !textOrganismeValid(titol, maxTitolRegla, true) || !textOrganismeValid(excepcio, maxExcepcioRegla, true) {
			return errOrgPeticio
		}
	case "esborra":
		if !reIDRegla.MatchString(reglaID) {
			return errOrgPeticio
		}
	default:
		return errOrgPeticio
	}
	if accio != "esborra" && teSecretOrganisme(titol, regla, excepcio) {
		return errOrgSecret
	}
	return n.ambPanyOrganismes(func(reg *registreOrganismes) error {
		if orgID == "" {
			orgID = reg.ActiuID
		}
		o := trobaOrganisme(reg, orgID)
		if o == nil {
			return errOrgNoHi
		}
		araStr := ara(n.ara())
		switch accio {
		case "crea":
			if len(o.ReglesHumanes) >= maxReglesHumanes {
				return errOrgReglesTop
			}
			o.ReglesHumanes = append(o.ReglesHumanes, reglaHumana{ID: idReglaNou(), Titol: titol, Regla: regla, Excepcio: excepcio, ActualitzatEl: araStr})
		case "edita", "esborra":
			idx := -1
			for i, r := range o.ReglesHumanes {
				if r.ID == reglaID {
					idx = i
				}
			}
			if idx < 0 {
				return errOrgNoHi
			}
			abans := o.ReglesHumanes[idx]
			if accio == "esborra" {
				o.ReglesHumanes = append(o.ReglesHumanes[:idx], o.ReglesHumanes[idx+1:]...)
				// v0.04.0: historial de versions de les regles humanes.
				n.anotaCanviRegla(o.ID, abans, nil)
			} else {
				o.ReglesHumanes[idx].Titol, o.ReglesHumanes[idx].Regla, o.ReglesHumanes[idx].Excepcio = titol, regla, excepcio
				o.ReglesHumanes[idx].ActualitzatEl = araStr
				if abans.Titol != titol || abans.Regla != regla || abans.Excepcio != excepcio {
					despres := o.ReglesHumanes[idx]
					n.anotaCanviRegla(o.ID, abans, &despres)
				}
			}
		}
		n.marcaCanviOrganisme(o)
		return nil
	})
}

// ---- plantilles .9x ----

type reglaPlantilla struct {
	Titol    string `json:"titol,omitempty"`
	Regla    string `json:"regla"`
	Excepcio string `json:"excepcio,omitempty"`
}

type organismePlantilla struct {
	Nom             string           `json:"nom"`
	Missio          string           `json:"missio"`
	PlantillaOrigen string           `json:"plantilla_origen"`
	ReglesHumanes   []reglaPlantilla `json:"regles_humanes"`
	// v0.04.0: governança declarativa opcional (només dades).
	Governanca *governancaOrganisme `json:"governanca,omitempty"`
	// v0.04.4: capacitats declaratives opcionals. Mai l'estat d'activació.
	Execucio *execucioOrganisme `json:"execucio,omitempty"`
}

type fitxerPlantilla struct {
	Format        string             `json:"format"`
	SchemaVersion int                `json:"schema_version"`
	ExportedAt    string             `json:"exported_at"`
	Organism      organismePlantilla `json:"organism"`
}

// exportaPlantilla genera la plantilla neta d'un organisme: només nom,
// missió, origen i regles humanes. Mai notes privades, historial,
// comptadors, identificadors ni rutes. Si algun text conté un secret, no
// s'exporta res.
func (n *node) exportaPlantilla(id string) (string, []byte, error) {
	if !slugOrganismeValid(id) {
		return "", nil, errOrgPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return "", nil, err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return "", nil, err
	}
	o := trobaOrganisme(reg, id)
	if o == nil {
		return "", nil, errOrgNoHi
	}
	if teSecretOrganisme(o.Nom, o.Missio) {
		return "", nil, errOrgSecret
	}
	if o.Execucio != nil && teSecretOrganisme(textosExecucio(o.Execucio)...) {
		return "", nil, errOrgSecret
	}
	regles := make([]reglaPlantilla, 0, len(o.ReglesHumanes))
	for _, r := range o.ReglesHumanes {
		if teSecretOrganisme(r.Titol, r.Regla, r.Excepcio) {
			return "", nil, errOrgSecret
		}
		regles = append(regles, reglaPlantilla{Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio})
	}
	f := fitxerPlantilla{Format: formatPlantilla, SchemaVersion: versioPlantilla, ExportedAt: ara(n.ara()),
		Organism: organismePlantilla{Nom: o.Nom, Missio: o.Missio, PlantillaOrigen: o.PlantillaOrigen, ReglesHumanes: regles, Governanca: governancaExportada(*o), Execucio: copiaExecucio(o.Execucio)}}
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return "", nil, err
	}
	return o.ID, append(raw, '\n'), nil
}

// llegeixPlantilla valida estrictament una plantilla .9x.
func llegeixPlantilla(raw []byte) (*fitxerPlantilla, error) {
	if len(raw) > maxPlantilla {
		return nil, errOrgGran
	}
	f := &fitxerPlantilla{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(f); err != nil {
		return nil, errOrgPlantilla
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errOrgPlantilla
	}
	if f.Format != formatPlantilla || f.SchemaVersion != versioPlantilla {
		return nil, errOrgPlantilla
	}
	if f.ExportedAt != "" && !horaValida(f.ExportedAt) {
		return nil, errOrgPlantilla
	}
	o := &f.Organism
	o.Nom, o.Missio = netejaText(o.Nom), netejaText(o.Missio)
	if !textOrganismeValid(o.Nom, maxNomOrganisme, false) || !textOrganismeValid(o.Missio, maxMissioOrganisme, true) {
		return nil, errOrgPlantilla
	}
	if o.PlantillaOrigen == "" {
		o.PlantillaOrigen = "imported"
	}
	if !origenOrganismeValid(o.PlantillaOrigen) {
		return nil, errOrgPlantilla
	}
	if len(o.ReglesHumanes) > maxReglesHumanes {
		return nil, errOrgPlantilla
	}
	if teSecretOrganisme(o.Nom, o.Missio) {
		return nil, errOrgSecret
	}
	for i := range o.ReglesHumanes {
		r := &o.ReglesHumanes[i]
		r.Titol, r.Regla, r.Excepcio = netejaText(r.Titol), netejaText(r.Regla), netejaText(r.Excepcio)
		if !textOrganismeValid(r.Titol, maxTitolRegla, true) || !textOrganismeValid(r.Regla, maxTextRegla, false) || !textOrganismeValid(r.Excepcio, maxExcepcioRegla, true) {
			return nil, errOrgPlantilla
		}
		if teSecretOrganisme(r.Titol, r.Regla, r.Excepcio) {
			return nil, errOrgSecret
		}
	}
	if !netejaGovernanca(o.Governanca) {
		return nil, errOrgPlantilla
	}
	if !netejaExecucio(o.Execucio) {
		return nil, errOrgPlantilla
	}
	desactivaExploracioImportada(o.Execucio)
	if o.Execucio != nil && teSecretOrganisme(textosExecucio(o.Execucio)...) {
		return nil, errOrgSecret
	}
	return f, nil
}

// importaPlantilla crea un organisme nou a partir d'una plantilla .9x.
func (n *node) importaPlantilla(raw []byte) (string, error) {
	f, err := llegeixPlantilla(raw)
	if err != nil {
		return "", err
	}
	id := ""
	err = n.ambPanyOnboardingCrea(func(reg *registreOrganismes) error {
		if len(reg.Organismes) >= maxOrganismesLlista {
			return errOrgMassa
		}
		base := slugDesDeNom(f.Organism.Nom)
		if origenOrganismeValid(f.Organism.PlantillaOrigen) && f.Organism.PlantillaOrigen != "custom" && f.Organism.PlantillaOrigen != "imported" {
			if p, ok := plantillaInicialPerID(f.Organism.PlantillaOrigen); ok && p.Nom == f.Organism.Nom {
				base = p.ID
			}
		}
		id = idLliure(reg, base)
		araStr := ara(n.ara())
		regles := make([]reglaHumana, 0, len(f.Organism.ReglesHumanes))
		for _, r := range f.Organism.ReglesHumanes {
			regles = append(regles, reglaHumana{ID: idReglaNou(), Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio, ActualitzatEl: araStr})
		}
		reg.Organismes = append(reg.Organismes, organisme{ID: id, Nom: f.Organism.Nom, Missio: f.Organism.Missio, Estat: estatOrgActiu,
			PlantillaOrigen: f.Organism.PlantillaOrigen, ReglesHumanes: regles, CreatEl: araStr, ActualitzatEl: araStr,
			Governanca: governancaImportada(f.Organism.Governanca, f.Organism.PlantillaOrigen),
			Execucio:   copiaExecucio(f.Organism.Execucio), WorkspaceID: n.workspaceActiuID()})
		reg.ActiuID = id
		return nil
	})
	return id, err
}

// teSecretOrganisme detecta claus i tokens reals (prefixos coneguts, URL amb
// credencials). A diferencia de teSecret, no rebutja paraules com secret o
// password dins d una frase: les regles humanes de serie i les que escriu la
// persona en parlen sovint.
func teSecretOrganisme(ss ...string) bool {
	for _, s := range ss {
		if perimetre.ConteSecret(s) {
			return true
		}
	}
	return false
}
