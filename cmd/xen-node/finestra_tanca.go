//go:build !js

package main

// vistaSurtJa és el mínim que cal per tancar la finestra al fil de la UI
// quan la sortida s'ha demanat abans d'entrar a Run.
type vistaSurtJa interface {
	CloseBrowser()
	FinestraNativa() uintptr
}

// tancaFinestraSurtJa tanca WebView2 i destrueix la finestra al fil de la UI.
// No usa Dispatch ni Run: en aquest punt el bucle de missatges encara no corre.
func tancaFinestraSurtJa(w vistaSurtJa, destrueix func(uintptr)) {
	if w == nil {
		return
	}
	w.CloseBrowser()
	if destrueix == nil {
		return
	}
	if hwnd := w.FinestraNativa(); hwnd != 0 {
		destrueix(hwnd)
	}
}
