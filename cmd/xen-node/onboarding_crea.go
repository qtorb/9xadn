//go:build !js

package main

// Creació d'un organisme nou des de l'onboarding v0.04.5. Sempre afegeix;
// mai no modifica ni esborra els organismes que ja hi ha. A la primera
// vegada, si el registre encara no s'ha desat, no es persisteix la llavor
// Multi-LLM Context: només neix l'organisme que la persona ha triat.

import (
	"os"
	"path/filepath"
)

type peticioCreaOnboarding struct {
	Plantilla string `json:"plantilla"`
	Idioma    string `json:"idioma"`
	Domini    string `json:"domini"`
	SenseWeb  bool   `json:"sense_web"`
	Permis    string `json:"permis"`
	Regla     string `json:"regla"`
}

func (n *node) creaOrganismeOnboarding(p peticioCreaOnboarding) (string, error) {
	if p.Plantilla == "" {
		p.Plantilla = n.carregaOnboarding().Plantilla
	}
	if p.Domini == "" && !p.SenseWeb {
		p.Domini = n.carregaOnboarding().Domini
	}
	if !plantillaV0044Valida(p.Plantilla) {
		return "", errOrgPeticio
	}
	if p.Idioma == "" {
		p.Idioma = "en"
	}
	if !idiomaPlantillaValid(p.Idioma) {
		return "", errOrgPeticio
	}
	if p.Permis != "" && p.Permis != "allow" && p.Permis != "not_now" {
		return "", errOrgPeticio
	}

	var f *fitxerPlantilla
	var err error
	if p.Plantilla == plantillaPersonal {
		regla := netejaText(p.Regla)
		if regla == "" {
			regla = reglaPersonalPerDefecte(p.Idioma)
		}
		r := reglaHumana{ID: "r1", Regla: regla}
		if !reglaValida(r) {
			return "", errOrgPeticio
		}
		if teSecretOrganisme(regla) {
			return "", errOrgSecret
		}
		f = &fitxerPlantilla{Organism: organismePlantilla{
			Nom: nomPersonal(p.Idioma), Missio: "", PlantillaOrigen: "custom",
			ReglesHumanes: []reglaPlantilla{{Regla: regla}},
		}}
	} else {
		sense := p.SenseWeb || p.Domini == ""
		f, err = plantillaAmbDomini(p.Plantilla, p.Idioma, p.Domini, sense)
		if err != nil {
			return "", err
		}
	}

	id := ""
	err = n.ambPanyOnboardingCrea(func(reg *registreOrganismes) error {
		if len(reg.Organismes) >= maxOrganismesLlista {
			return errOrgMassa
		}
		base := slugDesDeNom(f.Organism.Nom)
		id = idLliure(reg, base)
		araStr := ara(n.ara())
		regles := make([]reglaHumana, 0, len(f.Organism.ReglesHumanes))
		for _, r := range f.Organism.ReglesHumanes {
			regles = append(regles, reglaHumana{ID: idReglaNou(), Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio, ActualitzatEl: araStr})
		}
		reg.Organismes = append(reg.Organismes, organisme{
			ID: id, Nom: f.Organism.Nom, Missio: f.Organism.Missio, Estat: estatOrgActiu,
			PlantillaOrigen: f.Organism.PlantillaOrigen, ReglesHumanes: regles,
			CreatEl: araStr, ActualitzatEl: araStr,
			Governanca: governancaImportada(f.Organism.Governanca, f.Organism.PlantillaOrigen),
			Execucio:   copiaExecucio(f.Organism.Execucio),
		})
		reg.ActiuID = id
		return nil
	})
	if err != nil {
		return "", err
	}
	if p.Permis == "allow" && f.Organism.Execucio != nil {
		if err := n.canviaExecucioActiva(id, true); err != nil {
			return id, err
		}
	}
	domini := ""
	if p.Domini != "" && !p.SenseWeb {
		domini, _ = netejaDominiOnboarding(p.Domini)
	}
	_ = n.marcaOnboarding(pasConnecta, p.Plantilla, p.Idioma, id, domini, p.Permis, "")
	return id, nil
}

func reglaPersonalPerDefecte(idioma string) string {
	switch idioma {
	case "ca":
		return "Respon-me en català, amb frases curtes."
	case "es":
		return "Respóndeme en español, con frases cortas."
	}
	return "Answer me in English, with short sentences."
}

// ambPanyOnboardingCrea és com ambPanyOrganismes, però si el registre encara
// no existeix comença buit (sense la llavor) perquè el primer organisme
// sigui el que la persona ha triat.
func (n *node) ambPanyOnboardingCrea(fn func(reg *registreOrganismes) error) error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	var reg *registreOrganismes
	if _, err := os.Lstat(filepath.Join(n.casa, fitxerOrganismes)); os.IsNotExist(err) {
		reg = &registreOrganismes{Versio: versioOrganismes, Organismes: []organisme{}}
	} else {
		reg, err = n.carregaOrganismes()
		if err != nil {
			return err
		}
	}
	if err := fn(reg); err != nil {
		return err
	}
	if len(reg.Organismes) == 0 {
		return errOrgPeticio
	}
	return n.desaOrganismes(reg)
}
