//go:build !windows && !js

package main

import "errors"

var errNoWindows = errors.New("nomes windows")

func preparaAppWindows()                    {}
func installacioPresent() bool              { return false }
func carpetaInstallacioVisible() string     { return "" }
func engegadaActiva() bool                  { return false }
func installaPerUsuari(bool) error          { return errNoWindows }
func installaPerUsuariAmb(bool, bool) error { return errNoWindows }
func desaEngegada(bool) error               { return errNoWindows }
func relleuCapInstallat() error             { return nil }
func arrencaInstallatSiCal() error          { return nil }
func aturaDespresDelRelleu()                {}
func arrencaFinestraONavegador(u string, mostra bool) {
	if mostra {
		obreNavegador(u)
	}
}
func aturaFinestra()                                         {}
func enfocaInstancia(u, _ string)                            { obreNavegador(u) }
func resolActualitzacioWindows(string, string) (bool, error) { return false, nil }
func marcaAvisNavegador(string)                              {}
func executableMCPPreferit() string                          { return "" }
