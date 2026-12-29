//go:build !js

package main

// v0.06.2: treu només les notes de demostració conegudes que ningú ha editat.
// No sembra dades noves. Una nota real, o una de demostració ja canviada, es queda.

import (
	"os"
	"path/filepath"
)

// Textos exactes de l'exemple Tramuntana de l'onboarding antic, i de la nota
// de pressupost de demostració si encara coincideix al peu de la lletra.
var notesDemoExactes = []struct{ clau, valor string }{
	{"The demo project is called Tramuntana", "The demo project is called Tramuntana."},
	{"The demo project is called Tramuntana", "The demo project is called Tramuntana"},
	{"El proyecto de demostración se llama Tramuntana", "El proyecto de demostración se llama Tramuntana."},
	{"El proyecto de demostración se llama Tramuntana", "El proyecto de demostración se llama Tramuntana"},
	{"El projecte de demostració es diu Tramuntana", "El projecte de demostració es diu Tramuntana."},
	{"El projecte de demostració es diu Tramuntana", "El projecte de demostració es diu Tramuntana"},
	{"Budget", "1.200 €"},
	{"Presupuesto", "1.200 €"},
	{"Pressupost", "1.200 €"},
	{"Tramuntana budget", "1.200 €"},
	{"Presupuesto Tramuntana", "1.200 €"},
	{"Pressupost Tramuntana", "1.200 €"},
}

func notaDemoNoEditada(e entradaMemoria) bool {
	if e.Versio > 1 {
		return false
	}
	for _, d := range notesDemoExactes {
		if e.Clau == d.clau && e.Valor == d.valor {
			return true
		}
	}
	return false
}

func (n *node) treuNotesDemo() {
	deixa, err := n.pany()
	if err != nil {
		return
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return
	}
	ids := []string{organismeInicial}
	if n.organismesDesats() {
		ids = ids[:0]
		for _, o := range reg.Organismes {
			ids = append(ids, o.ID)
		}
	}
	vist := map[string]bool{}
	for _, id := range ids {
		if vist[id] {
			continue
		}
		vist[id] = true
		p := &portaMCP{n: n, ambit: id}
		fitxer := p.fitxerMemoriaActual()
		if _, err := os.Lstat(filepath.Join(n.casa, fitxer)); err != nil {
			continue
		}
		m, err := p.carregaMemoria()
		if err != nil {
			continue
		}
		canvi := false
		for k, e := range m.Entrades {
			if notaDemoNoEditada(e) {
				delete(m.Entrades, k)
				canvi = true
			}
		}
		if canvi {
			_ = desaJSON(n.casa, fitxer, m)
		}
	}
}
