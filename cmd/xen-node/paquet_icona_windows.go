//go:build windows && !js

package main

import "strings"

// preparaIconaPaquet posa la icona de l'escriptori la primera vegada que
// s'obre la versió de la Store (activada per defecte, com als altres
// sistemes), també si l'usuari ja havia fet servir l'exe de la web. Després
// respecta la tria desada: si l'usuari l'ha treta, no es torna a crear.
func preparaIconaPaquet(arrel string) {
	if !executaEmpaquetat() || arrel == "" {
		return
	}
	e := llegeixEstatWindows(arrel)
	ok := true
	if !iconaEscriptoriVolguda(e) {
		ok = treuIconaEscriptori() == nil
	} else if p, err := camiIconaEscriptori(); err == nil && iconaNostra(p) {
		desti, err := destiDrecera(p)
		a := aliasPaquetMCP()
		if err != nil || a == "" || !strings.EqualFold(desti, a) {
			ok = creaIconaEscriptori() == nil
		}
	} else if !e.IconaPaquet {
		ok = creaIconaEscriptori() == nil
	}
	if ok && !e.IconaPaquet {
		e = llegeixEstatWindows(arrel)
		e.IconaPaquet = true
		_ = desaEstatWindows(arrel, e)
	}
}
