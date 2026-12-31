//go:build !windows && !darwin && !linux && !js

package main

func nomFitxerIcona() string                    { return "9xADN" }
func carpetaEscriptoriSistema() (string, error) { return "", errNoWindows }
func installacioLocalPresent() bool             { return false }
func carpetaInstallacioVisibleLocal() string    { return "" }
func calMoureAppMac() bool                      { return false }
func creaIconaEscriptori() error                { return errNoWindows }
func iconaNostra(string) bool                   { return false }
func preparaInstallacioLocal(bool) error        { return nil }
func treuInstallacioLocal()                     {}
func modeDesinstallacio([]string) int           { return 2 }
