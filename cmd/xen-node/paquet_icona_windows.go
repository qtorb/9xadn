//go:build windows && !js

package main

// preparaIconaPaquet posa la icona de l'escriptori la primera vegada que
// s'obre la versió de la Store (activada per defecte, com als altres
// sistemes). Després respecta la tria desada: si l'usuari l'ha treta, no
// es torna a crear. Si ja hi és i és nostra, es refà perquè apunti a la
// drecera estable del paquet.
func preparaIconaPaquet(arrel string) {
	if !executaEmpaquetat() || arrel == "" {
		return
	}
	e := llegeixEstatWindows(arrel)
	if !iconaEscriptoriVolguda(e) {
		_ = treuIconaEscriptori()
		return
	}
	if iconaEscriptoriPresent() {
		_ = creaIconaEscriptori()
		return
	}
	if e.Benvinguda == "" && e.IconaEscriptori == nil {
		_ = creaIconaEscriptori()
		e.Benvinguda = "instal·lat"
		_ = desaEstatWindows(arrel, e)
	}
}
