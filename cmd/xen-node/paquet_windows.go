//go:build windows && !js

package main

// Microsoft Store (MSIX). Quan 9xADN s'executa dins d'un paquet, la carpeta
// C:\Program Files\WindowsApps\<paquet>_<versió>_... canvia a cada
// actualització de la Store. Per això Claude rep la drecera fixa
// %LOCALAPPDATA%\Microsoft\WindowsApps\xen-node.exe (AppExecutionAlias),
// la icona de l'escriptori hi apunta i la instal·lació pròpia per usuari
// queda desactivada: les actualitzacions les fa la Store.

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	errorInsufficientBuffer = 122
	appModelErrorNoPackage  = 15700
)

var (
	paquetUnCop sync.Once
	paquetSi    bool
	paquetNom   string
	paquetFam   string
)

// nomPaquetActual pregunta a kernel32 el nom del paquet. Només es considera
// empaquetat si Windows respon que hi ha paquet; qualsevol altre resultat
// (inclòs APPMODEL_ERROR_NO_PACKAGE o una API inexistent) vol dir «no».
func nomPaquetActual(proc *windows.LazyProc) (string, bool) {
	if err := proc.Find(); err != nil {
		return "", false
	}
	var n uint32
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&n)), 0)
	if r != errorInsufficientBuffer || n == 0 || n > 1024 {
		return "", false
	}
	buf := make([]uint16, n)
	r, _, _ = proc.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 {
		return "", false
	}
	return windows.UTF16ToString(buf), true
}

func detectaPaquet() {
	paquetUnCop.Do(func() {
		k := windows.NewLazySystemDLL("kernel32.dll")
		nom, ok := nomPaquetActual(k.NewProc("GetCurrentPackageFullName"))
		if !ok {
			return
		}
		paquetSi, paquetNom = true, nom
		if fam, ok := nomPaquetActual(k.NewProc("GetCurrentPackageFamilyName")); ok {
			paquetFam = fam
		}
	})
}

// executaEmpaquetat diu si aquest procés corre dins d'un paquet MSIX.
func executaEmpaquetat() bool {
	detectaPaquet()
	return paquetSi
}

func nomFamiliaPaquet() string {
	detectaPaquet()
	return paquetFam
}

// aliasPaquetMCP és la drecera d'execució estable del paquet.
func aliasPaquetMCP() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" || !filepath.IsAbs(base) {
		return ""
	}
	return filepath.Join(base, "Microsoft", "WindowsApps", "xen-node.exe")
}

// camiWindowsAppsAmbVersio reconeix un camí dins de
// ...\WindowsApps\<nom>_<versió>_<arquitectura>_<recurs>_<editor>\...
// com el que les versions de prova escrivien a la configuració de Claude.
func camiWindowsAppsAmbVersio(cami string) bool {
	c := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(cami), "/", "\\"))
	i := strings.Index(c, "\\windowsapps\\")
	if i < 0 {
		return false
	}
	resta := c[i+len("\\windowsapps\\"):]
	parts := strings.SplitN(resta, "\\", 2)
	if len(parts) != 2 {
		return false
	}
	camps := strings.Split(parts[0], "_")
	if len(camps) < 5 {
		return false
	}
	base := parts[1]
	return base == "9xadn.exe" || base == "xen-node.exe"
}

// camiMCPAnticDelPaquet: un camí amb versió dins de WindowsApps és nostre
// i s'ha de reparar cap a la drecera estable.
func camiMCPAnticDelPaquet(cami string) bool {
	return executaEmpaquetat() && camiWindowsAppsAmbVersio(cami)
}
