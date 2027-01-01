//go:build !js

package main

// Icona a l'escriptori (v0.06.8). Per usuari, sense administrador.
// La tria es desa: una actualització no torna a crear una icona que
// l'usuari ha tret. Només s'esborra la icona que apunta a 9xADN.

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	envEscriptori = "XEN_NODE_ESCRIPTORI"
	envMenuLinux  = "XEN_NODE_MENU"
	envAppsMac    = "XEN_NODE_APPS"
	nomIconaBase  = "9xADN"
)

func iconaEscriptoriVolguda(e estatWindowsApp) bool {
	if e.IconaEscriptori == nil {
		return true
	}
	return *e.IconaEscriptori
}

func desaTriaIcona(arrel string, vol bool) error {
	e := llegeixEstatWindows(arrel)
	e.IconaEscriptori = &vol
	return desaEstatWindows(arrel, e)
}

func carpetaEscriptori() (string, error) {
	if d := strings.TrimSpace(os.Getenv(envEscriptori)); d != "" {
		return filepath.Abs(d)
	}
	return carpetaEscriptoriSistema()
}

func camiIconaEscriptori() (string, error) {
	dir, err := carpetaEscriptori()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, nomFitxerIcona()), nil
}

func iconaEscriptoriPresent() bool {
	p, err := camiIconaEscriptori()
	if err != nil {
		return false
	}
	return iconaNostra(p)
}

func mateixCamiIcona(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	if err1 != nil || err2 != nil {
		return a == b
	}
	if ra, err := filepath.EvalSymlinks(aa); err == nil {
		aa = ra
	}
	if rb, err := filepath.EvalSymlinks(bb); err == nil {
		bb = rb
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(aa, bb)
	}
	return aa == bb
}

func asseguraCarpeta(dir string) error {
	return os.MkdirAll(dir, 0o700)
}

// aplicaIconaEscriptori crea o treu la icona. Amb creaSiFalta=false
// (actualització) no torna a posar una icona que ja no hi és.
func aplicaIconaEscriptori(volgut, creaSiFalta bool) error {
	if !volgut {
		return treuIconaEscriptori()
	}
	if iconaEscriptoriPresent() {
		return creaIconaEscriptori()
	}
	if !creaSiFalta {
		return nil
	}
	return creaIconaEscriptori()
}

func treuIconaEscriptori() error {
	p, err := camiIconaEscriptori()
	if err != nil {
		return err
	}
	if !iconaNostra(p) {
		return nil
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func vistaInstallacioActual(casa string) vistaWindowsApp {
	v := vistaWindowsActual(casa)
	arrel := arrelDeCasa(casa)
	e := llegeixEstatWindows(arrel)
	v.Plataforma = runtime.GOOS
	v.IconaEscriptori = iconaEscriptoriPresent()
	v.IconaVolguda = iconaEscriptoriVolguda(e)
	if runtime.GOOS == "windows" {
		v.MostrarBenvinguda = e.Benvinguda == ""
		return marcaBotiga(v)
	}
	v.Windows = false
	v.MostrarBenvinguda = e.Benvinguda == ""
	v.PotInstallar = true
	v.Installat = installacioLocalPresent()
	v.CalMoureApp = calMoureAppMac()
	v.ConsellDock = runtime.GOOS == "darwin"
	v.ConsellMenu = runtime.GOOS == "linux"
	v.Carpeta = carpetaInstallacioVisibleLocal()
	return v
}

// marcaBotiga: dins d'un paquet MSIX no hi ha instal·lació pròpia ni
// benvinguda d'instal·lació; la Store instal·la i actualitza. Es presenta
// com a instal·lat perquè l'interruptor de la icona de l'escriptori funcioni.
func marcaBotiga(v vistaWindowsApp) vistaWindowsApp {
	if !executaEmpaquetat() {
		return v
	}
	v.Botiga = true
	v.Installat = true
	v.PotInstallar = false
	v.MostrarBenvinguda = false
	v.Carpeta = ""
	return v
}
