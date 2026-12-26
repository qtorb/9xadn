//go:build !js

package main

// v0.03.2: memòria bi-temporal (patró Zep / Graphiti) en Go pur.
//
// Cada entrada de memòria pot tenir valid_from (des de quan és certa),
// valid_until (fins quan ho és) i superseded_by (la clau que la substitueix).
// Les dates són YYYY-MM-DD (00:00 UTC) o RFC3339. Mai no s'esborra res de
// l'historial: una entrada caducada o substituïda només es marca.

import (
	"strings"
	"time"
)

const maxInstantMemoria = 40

// instantMemoria interpreta YYYY-MM-DD o RFC3339. Torna l'instant en UTC.
func instantMemoria(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > maxInstantMemoria {
		return time.Time{}, false
	}
	if len(s) == 10 {
		t, err := time.Parse("2006-01-02", s)
		if err != nil || t.Format("2006-01-02") != s {
			return time.Time{}, false
		}
		return t.UTC(), true
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

func instantMemoriaValid(s string) bool {
	if strings.TrimSpace(s) == "" {
		return true
	}
	_, ok := instantMemoria(s)
	return ok
}

// validaTemporalitat comprova els tres camps opcionals d'una entrada.
// Torna un codi d'error ("arguments_no_valids") o "".
func validaTemporalitat(from, until, by *string) string {
	for _, s := range []*string{from, until, by} {
		if s != nil && !textValid(*s, maxClauMemoria, true) {
			return errArguments
		}
	}
	if from != nil && !instantMemoriaValid(*from) {
		return errArguments
	}
	if until != nil && !instantMemoriaValid(*until) {
		return errArguments
	}
	if by != nil && strings.TrimSpace(*by) != "" && teSecret(*by) {
		return errSecret
	}
	if from != nil && until != nil && strings.TrimSpace(*from) != "" && strings.TrimSpace(*until) != "" {
		f, _ := instantMemoria(*from)
		u, _ := instantMemoria(*until)
		if !u.After(f) {
			return errArguments
		}
	}
	return ""
}

// aplicaTemporalitat copia els camps donats (nil = conserva el valor previ).
func aplicaTemporalitat(ent *entradaMemoria, from, until, by *string) {
	if from != nil {
		ent.ValidFrom = strings.TrimSpace(*from)
	}
	if until != nil {
		ent.ValidUntil = strings.TrimSpace(*until)
	}
	if by != nil {
		ent.SupersededBy = strings.TrimSpace(*by)
	}
}

// caducadaA diu si l'entrada ja no és vigent a l'instant t perquè ha passat
// el seu valid_until.
func caducadaA(x entradaMemoria, t time.Time) bool {
	if x.ValidUntil == "" {
		return false
	}
	u, ok := instantMemoria(x.ValidUntil)
	return ok && !t.Before(u)
}

// vigentA diu si l'entrada era vigent a l'instant t: valid_from <= t < valid_until.
func vigentA(x entradaMemoria, t time.Time) bool {
	if x.ValidFrom != "" {
		if f, ok := instantMemoria(x.ValidFrom); ok && t.Before(f) {
			return false
		}
	}
	return !caducadaA(x, t)
}

// entradaTemporalValida comprova els camps bi-temporals d'una entrada
// desada o importada.
func entradaTemporalValida(x entradaMemoria) bool {
	if !instantMemoriaValid(x.ValidFrom) || !instantMemoriaValid(x.ValidUntil) {
		return false
	}
	if x.SupersededBy != "" && (!textValid(x.SupersededBy, maxClauMemoria, true) || teSecret(x.SupersededBy)) {
		return false
	}
	return true
}
