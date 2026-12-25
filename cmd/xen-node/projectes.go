//go:build !js

package main

// Frontera per projecte de la memòria compartida.
//
// El projecte d'una nota es determina així:
//  1. si és un criteri estructurat («9xADN criteri\nProjecte: <nom>\n…»),
//     el nom de la línia «Projecte:»;
//  2. si no, el camp opcional «projecte» desat amb la nota (9x_memoria_desa
//     o el panell), si en té.
//
// La comparació és sense distingir majúscules ni espais dels extrems. El
// filtre «projecte» de 9x_memoria_llegeix és opcional: si no es dona, es
// tornen totes les entrades com sempre.

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	marcaCriteri = "9xADN criteri"
	maxProjecte  = 120
	// projecteSense és el valor reservat del filtre per demanar només les
	// notes que no tenen cap projecte.
	projecteSense = "-"
)

// projecteValid: una línia, UTF-8, sense caràcters de control, ≤ maxProjecte bytes.
func projecteValid(s string, buit bool) bool {
	if !utf8.ValidString(s) || len(s) > maxProjecte || (!buit && strings.TrimSpace(s) == "") {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return false
		}
	}
	return true
}

// normalitzaProjecte és la forma comparable d'un nom de projecte.
func normalitzaProjecte(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// projecteDelCriteri torna el projecte d'un criteri estructurat, o "".
func projecteDelCriteri(valor string) string {
	var linies []string
	for _, l := range strings.Split(strings.ReplaceAll(valor, "\r", ""), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			linies = append(linies, l)
		}
	}
	if len(linies) == 0 || linies[0] != marcaCriteri {
		return ""
	}
	projecte, regla := "", ""
	for _, l := range linies[1:] {
		clau, val, ok := strings.Cut(l, ":")
		if !ok {
			return ""
		}
		switch strings.ToLower(strings.TrimSpace(clau)) {
		case "projecte":
			projecte = strings.TrimSpace(val)
		case "regla":
			regla = strings.TrimSpace(val)
		case "excepció", "excepcio":
		default:
			return ""
		}
	}
	if projecte == "" || regla == "" {
		return ""
	}
	return projecte
}

// projecteDeEntrada torna el projecte d'una entrada (buit si no en té).
func projecteDeEntrada(x entradaMemoria) string {
	if p := projecteDelCriteri(x.Valor); p != "" {
		return p
	}
	return strings.TrimSpace(x.Projecte)
}

// coincideixProjecte diu si l'entrada pertany al filtre. filtre "-" vol dir
// «sense projecte».
func coincideixProjecte(x entradaMemoria, filtre string) bool {
	p := normalitzaProjecte(projecteDeEntrada(x))
	if strings.TrimSpace(filtre) == projecteSense {
		return p == ""
	}
	return p != "" && p == normalitzaProjecte(filtre)
}
