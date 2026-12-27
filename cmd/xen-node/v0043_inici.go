//go:build !js

package main

// v0.04.3: la primera vegada. Mentre no hi ha organismes.json ni cap nota, el
// panell acompanya la persona i crea l'organisme inicial d'un sol cop amb la
// frase que ha escrit, sense les regles de sèrie. L'organisme conserva el seu
// identificador (organismeInicial), perquè la memòria de sempre hi va lligada.

import (
	"errors"
	"os"
	"path/filepath"
)

// primeraVegada es crida amb el pany agafat. Si la memòria no es pot llegir,
// no és la primera vegada.
func (n *node) primeraVegada() bool {
	if _, err := os.Lstat(filepath.Join(n.casa, fitxerOrganismes)); !errors.Is(err, os.ErrNotExist) {
		return false
	}
	m, err := (&portaMCP{n: n, ambit: organismeInicial}).carregaMemoria()
	return err == nil && len(m.Entrades) == 0
}

// comencaOrganisme desa l'organisme inicial amb aquest nom i una sola regla.
// Amb regla nil (la persona ha començat escrivint una nota) no en desa cap.
func (n *node) comencaOrganisme(nom string, regla *string) error {
	nom = netejaText(nom)
	if !textOrganismeValid(nom, maxNomOrganisme, false) {
		return errOrgPeticio
	}
	textos, regles := []string{nom}, []reglaHumana{}
	if regla != nil {
		r := reglaHumana{ID: idReglaNou(), Regla: netejaText(*regla)}
		if !reglaValida(r) {
			return errOrgPeticio
		}
		textos, regles = append(textos, r.Regla), append(regles, r)
	}
	if teSecretOrganisme(textos...) {
		return errOrgSecret
	}
	return n.ambPanyOrganismes(func(reg *registreOrganismes) error {
		if !n.primeraVegada() {
			return errOrgComencat
		}
		o := trobaOrganisme(reg, organismeInicial)
		o.Nom, o.ReglesHumanes = nom, copiaRegles(regles, ara(n.ara()))
		n.marcaCanviOrganisme(o)
		return nil
	})
}

// notesPerOrganisme compta les notes de cada organisme. Un que no es pot
// llegir no hi surt. Es crida amb el pany agafat.
func (n *node) notesPerOrganisme(reg *registreOrganismes) map[string]int {
	out := map[string]int{}
	for _, o := range reg.Organismes {
		if m, err := (&portaMCP{n: n, ambit: o.ID}).carregaMemoria(); err == nil {
			out[o.ID] = len(m.Entrades)
		}
	}
	return out
}
