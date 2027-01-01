//go:build windows && !js

package main

// Microsoft Store (MSIX). Quan 9xADN s'executa dins d'un paquet, la carpeta
// C:\Program Files\WindowsApps\<paquet>_<versió>_... canvia a cada
// actualització de la Store. Per això Claude rep una còpia estable de l'exe
// fora del paquet, %LOCALAPPDATA%\9xADN\bin\xen-node.exe (vegeu
// paquet_copia_windows.go); la drecera fixa
// %LOCALAPPDATA%\Microsoft\WindowsApps\xen-node.exe (AppExecutionAlias)
// només la fa servir la icona de l'escriptori, que hi apunta,
// i la instal·lació pròpia per usuari queda desactivada: les actualitzacions les fa la Store.

import (
	"encoding/binary"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf16"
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

// aliasPaquetMCP és la drecera d'execució estable del paquet. La carpeta
// ve de Windows (KnownFolderPath), no d'una variable d'entorn. Si l'àlies
// no existeix o no pertany a aquest paquet, no es fa servir.
func aliasPaquetMCP() string {
	a := camiAliasPaquet()
	if a == "" || !aliasEsDelPaquet(a, nomFamiliaPaquet()) {
		return ""
	}
	return a
}

func camiAliasPaquet() string {
	base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, windows.KF_FLAG_DONT_VERIFY)
	if err != nil || base == "" || !filepath.IsAbs(base) {
		return ""
	}
	return filepath.Join(base, "Microsoft", "WindowsApps", "xen-node.exe")
}

// aliasEsDelPaquet llegeix el reparse point de l'àlies sense seguir-lo i
// comprova que conté l'AUMID <família>!App del paquet actual.
func aliasEsDelPaquet(a, fam string) bool {
	if fam == "" {
		return false
	}
	nom, err := windows.UTF16PtrFromString(a)
	if err != nil {
		return false
	}
	h, err := windows.CreateFile(nom, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	buf := make([]byte, 16*1024)
	var n uint32
	if err := windows.DeviceIoControl(h, windows.FSCTL_GET_REPARSE_POINT, nil, 0, &buf[0], uint32(len(buf)), &n, nil); err != nil {
		return false
	}
	return dadesAliasDeFamilia(buf[:n], fam)
}

func dadesAliasDeFamilia(b []byte, fam string) bool {
	if fam == "" || len(b) < 12 || binary.LittleEndian.Uint32(b[:4]) != 0x8000001B {
		return false
	}
	fi := 8 + int(binary.LittleEndian.Uint16(b[4:6]))
	if fi > len(b) || fi < 12 {
		return false
	}
	var u []uint16
	for i := 12; i+1 < fi; i += 2 {
		c := binary.LittleEndian.Uint16(b[i : i+2])
		if c != 0 {
			u = append(u, c)
			continue
		}
		if len(u) > 0 && strings.EqualFold(string(utf16.Decode(u)), fam+"!App") {
			return true
		}
		u = u[:0]
	}
	return false
}

// camiWindowsAppsAmbVersio reconeix un camí d'una versió d'aquest mateix
// paquet: ...\WindowsApps\<nom>_<versió>_<arquitectura>_<recurs>_<editor>\9xADN.exe
func camiWindowsAppsAmbVersio(cami string) bool {
	return camiDelPaquetFamilia(cami, nomFamiliaPaquet())
}

func camiDelPaquetFamilia(cami, fam string) bool {
	if fam == "" {
		return false
	}
	c := strings.ReplaceAll(strings.TrimSpace(cami), "/", "\\")
	if !filepath.IsAbs(c) {
		return false
	}
	c = filepath.Clean(c)
	dir, base := filepath.Dir(c), filepath.Base(c)
	if !strings.EqualFold(base, "9xADN.exe") && !strings.EqualFold(base, "xen-node.exe") {
		return false
	}
	if !strings.EqualFold(filepath.Base(filepath.Dir(dir)), "WindowsApps") {
		return false
	}
	camps := strings.Split(filepath.Base(dir), "_")
	if len(camps) != 5 || camps[1] == "" {
		return false
	}
	return strings.EqualFold(camps[0]+"_"+camps[4], fam)
}

// camiMCPAnticDelPaquet: un camí amb versió dins de WindowsApps és nostre
// i s'ha de reparar cap al camí MCP actual (la còpia fora del paquet).
// La drecera d'execució de WindowsApps que escrivien les versions de prova
// anteriors també es repara: el seu nom és xen-node.exe i esBinariXenNode
// ja l'accepta com a camí a actualitzar.
func camiMCPAnticDelPaquet(cami string) bool {
	return executaEmpaquetat() && camiWindowsAppsAmbVersio(cami)
}
