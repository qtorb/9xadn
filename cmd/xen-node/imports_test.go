//go:build !js

package main

import (
	"strings"
	"testing"
)

// «Amaga els imports» tapa l'import sencer, escrit de les maneres habituals.
func TestAmagaImportsSencers(t *testing.T) {
	e := politicaEfectiva{politicaAssistent: politicaAssistent{AmagaImports: true}, hi: true}
	for _, s := range []string{
		// Els que ja es tapaven.
		"12.400 €", "€13,200", "13.200 EUR", "$500", "EUR 9,50", "900 EUR/USD", "85€", "100 gbp",
		// Noms de moneda.
		"12.400 euros", "1 euro", "5 eurs", "500 dòlars", "1 dòlar", "500 dólares", "1 dólar", "500 dollars", "1 dollar",
		"30 lliures", "30 libras", "30 pounds", "12.400 EUROS", "300euros",
		// Espais Unicode abans de la moneda o entre els milers.
		"12.400\u00a0€", "12.400\u2009€", "12.400\u202f€", "12.400\u00a0euros", "€\u00a013,200",
		"12 400 €", "12\u00a0400\u00a0€", "12\u202f400\u202f€", "1 234 567,89 euros", "1.234 567 €", "EUR 12 400", "EUR12 400", "€12 400",
		// Magnituds.
		"15 k€", "15k€", "15\u00a0k€", "15 K €", "2,5 M€", "k€ 15", "€15k", "$1.5M", "$2 million", "2 million dollars",
		"15 mil euros", "15 mil €", "1,5 milions d'euros", "1 milió d’euros", "2 millones de euros", "1 millón de euros", "2 M d'euros",
		// Intervals i altres formes.
		"12.000-15.000 €", "10 – 12 k€", "€12,000-15,000", "1'200 €", "12.400,- €", "12€50",
	} {
		if v, _ := e.redacta("Preu: " + s + ", tancat"); v != "Preu: "+textImportAmagat+", tancat" {
			t.Errorf("%q → %q", s, v)
		}
	}
	// Un número just abans de «$300» no fa que se'n vegi l'import.
	if v, _ := e.redacta("Any 2026 $300"); strings.Contains(v, "300") {
		t.Errorf("import visible: %q", v)
	}
	for _, s := range []string{
		"versió 3 del 2026", "Dimarts 12 de gener a les 10. 4 hores.", "tel. 93 123 456", "2026-12-27", "12 400 persones", "15 mil persones",
		"15 km", "3 m", "1.200 eurodiputats", "la zona euro", "5 dollarsX", "europa 2030",
	} {
		if v, n := e.redacta(s); v != s || n != 0 {
			t.Errorf("sense import però tapat: %q → %q", s, v)
		}
	}
}
