//go:build !js

package main

// v0.06.1: crear un organisme des d'una plantilla, sense reobrir l'onboarding
// ni sobreescriure l'organisme actiu. Només dades; l'exploració queda apagada.

func plantillaCreaGuiada(id string) bool {
	return id == plantillaMultiLLM || plantillaV0044Valida(id)
}

func (n *node) creaOrganismePlantilla(plantilla, idioma string) (string, error) {
	if idioma == "" {
		idioma = "en"
	}
	if !idiomaPlantillaValid(idioma) || !plantillaCreaGuiada(plantilla) {
		return "", errOrgPeticio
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
		base := slugDesDeNom(f.Organism.Nom)
		if f.Organism.PlantillaOrigen != "" && f.Organism.PlantillaOrigen != "custom" {
			base = f.Organism.PlantillaOrigen
		}
		id = idLliure(reg, base)
		reg.Organismes = append(reg.Organismes, organisme{
			ID: id, Nom: f.Organism.Nom, Missio: f.Organism.Missio, Estat: estatOrgActiu,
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
