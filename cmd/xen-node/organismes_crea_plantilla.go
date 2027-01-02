//go:build !js

package main

// v0.06.1: crear un organisme des d'una plantilla, sense reobrir l'onboarding
// ni sobreescriure l'organisme actiu. Només dades; l'exploració queda apagada.

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

func plantillaCreaGuiada(id string) bool {
	return id == plantillaMultiLLM || plantillaV0044Valida(id)
}

func nomOrganismeOcupat(reg *registreOrganismes, nom string) bool {
	for _, o := range reg.Organismes {
		if strings.EqualFold(strings.TrimSpace(o.Nom), nom) {
			return true
		}
	}
	return false
}

// nomLliure evita dos organismes amb el mateix nom visible quan es crea des
// d'una plantilla sense nom propi (p. ex. "Personal" -> "Personal 2").
func nomLliure(reg *registreOrganismes, base string) string {
	base = netejaText(base)
	if !nomOrganismeOcupat(reg, base) {
		return base
	}
	for i := 2; i < 1000; i++ {
		sufix := " " + strconv.Itoa(i)
		cand := base
		for utf8.RuneCountInString(cand)+utf8.RuneCountInString(sufix) > maxNomOrganisme {
			_, mida := utf8.DecodeLastRuneInString(cand)
			if mida <= 0 {
				break
			}
			cand = strings.TrimSpace(cand[:len(cand)-mida])
		}
		cand += sufix
		if !nomOrganismeOcupat(reg, cand) {
			return cand
		}
	}
	return base
}

func (n *node) creaOrganismePlantilla(plantilla, idioma string) (string, error) {
	return n.creaOrganismePlantillaAmbNom(plantilla, idioma, "", "")
}

func (n *node) creaOrganismePlantillaAmbNom(plantilla, idioma, nom, missio string) (string, error) {
	return n.creaOrganismePlantillaAmbRegles(plantilla, idioma, nom, missio, nil)
}

// creaOrganismePlantillaAmbRegles crea l'organisme de la plantilla. Si
// incloses no és nil, només es desen les regles humanes amb aquests índexs
// (base 0, en l'ordre de la plantilla): la persona les tria abans de crear.
func (n *node) creaOrganismePlantillaAmbRegles(plantilla, idioma, nom, missio string, incloses []int) (string, error) {
	if idioma == "" {
		idioma = "en"
	}
	if !idiomaPlantillaValid(idioma) || !plantillaCreaGuiada(plantilla) {
		return "", errOrgPeticio
	}
	nom, missio = netejaText(nom), netejaText(missio)
	if nom != "" && !textOrganismeValid(nom, maxNomOrganisme, false) {
		return "", errOrgPeticio
	}
	if missio != "" && !textOrganismeValid(missio, maxMissioOrganisme, true) {
		return "", errOrgPeticio
	}
	if teSecretOrganisme(nom, missio) {
		return "", errOrgSecret
	}

	var f *fitxerPlantilla
	var err error
	if plantilla == plantillaMultiLLM {
		base, ok := plantillaInicialPerID(plantillaMultiLLM)
		if !ok {
			return "", errOrgPlantilla
		}
		regles := make([]reglaPlantilla, 0, len(base.Regles))
		for _, r := range base.Regles {
			regles = append(regles, reglaPlantilla{Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio})
		}
		f = &fitxerPlantilla{Organism: organismePlantilla{
			Nom: nomMemoriaCompartida(idioma), Missio: base.Missio, PlantillaOrigen: plantillaMultiLLM,
			ReglesHumanes: regles,
		}}
	} else if plantilla == plantillaPersonal {
		regla := reglaPersonalPerDefecte(idioma)
		r := reglaHumana{ID: "r1", Regla: regla}
		if !reglaValida(r) {
			return "", errOrgPeticio
		}
		f = &fitxerPlantilla{Organism: organismePlantilla{
			Nom: nomPersonal(idioma), Missio: "", PlantillaOrigen: "custom",
			ReglesHumanes: []reglaPlantilla{{Regla: regla}},
		}}
	} else {
		f, err = plantillaAmbDomini(plantilla, idioma, "", true)
		if err != nil {
			return "", err
		}
	}
	if nom != "" {
		f.Organism.Nom = nom
	}
	if missio != "" {
		f.Organism.Missio = missio
	}
	if incloses != nil {
		totes := f.Organism.ReglesHumanes
		vist := map[int]bool{}
		triades := make([]reglaPlantilla, 0, len(incloses))
		for _, i := range incloses {
			if i < 0 || i >= len(totes) || vist[i] {
				return "", errOrgPeticio
			}
			vist[i] = true
		}
		for i, r := range totes {
			if vist[i] {
				triades = append(triades, r)
			}
		}
		f.Organism.ReglesHumanes = triades
	}

	id := ""
	pany := n.ambPanyOrganismes
	if !n.organismesDesats() && n.primeraVegada() {
		// Primera vegada de debò (sense registre i sense notes): no persistir la
		// llavor Multi-LLM Context. Si ja hi ha notes d'una versió anterior sense
		// registre desat, la llavor es conserva perquè les notes no quedin orfes.
		pany = n.ambPanyOnboardingCrea
	}
	err = pany(func(reg *registreOrganismes) error {
		if len(reg.Organismes) >= maxOrganismesLlista {
			return errOrgMassa
		}
		araStr := ara(n.ara())
		regles := make([]reglaHumana, 0, len(f.Organism.ReglesHumanes))
		for _, r := range f.Organism.ReglesHumanes {
			regles = append(regles, reglaHumana{ID: idReglaNou(), Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio, ActualitzatEl: araStr})
		}
		nomFinal := f.Organism.Nom
		if nom == "" {
			nomFinal = nomLliure(reg, nomFinal)
		}
		base := slugDesDeNom(nomFinal)
		if nom == "" && f.Organism.PlantillaOrigen != "" && f.Organism.PlantillaOrigen != "custom" {
			base = f.Organism.PlantillaOrigen
		}
		id = idLliure(reg, base)
		reg.Organismes = append(reg.Organismes, organisme{
			ID: id, Nom: nomFinal, Missio: f.Organism.Missio, Estat: estatOrgActiu,
			PlantillaOrigen: f.Organism.PlantillaOrigen, ReglesHumanes: regles,
			CreatEl: araStr, ActualitzatEl: araStr, WorkspaceID: n.workspaceActiuID(),
			Governanca: governancaImportada(f.Organism.Governanca, f.Organism.PlantillaOrigen),
			Execucio:   copiaExecucio(f.Organism.Execucio),
		})
		reg.ActiuID = id
		return nil
	})
	if err != nil {
		return "", err
	}
	_ = n.canviaExecucioActiva(id, false)
	if f := n.carregaOnboarding(); f.Estat == onbPendent || f.Estat == onbEnCurs {
		_ = n.completaOnboarding()
	}
	return id, nil
}
