//go:build windows && !js

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func nomFitxerIcona() string { return "9xADN.lnk" }

func carpetaEscriptoriSistema() (string, error) {
	// KF_FLAG_DONT_VERIFY: torna el camí encara que la carpeta no existeixi;
	// creaIconaEscriptori la crea si cal.
	p, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, windows.KF_FLAG_DONT_VERIFY)
	if err == nil && p != "" {
		return p, nil
	}
	if u := os.Getenv("USERPROFILE"); u != "" && filepath.IsAbs(u) {
		return filepath.Join(u, "Desktop"), nil
	}
	return "", fmt.Errorf("escriptori: %w", err)
}

func installacioLocalPresent() bool { return installacioPresent() }

func carpetaInstallacioVisibleLocal() string { return carpetaInstallacioVisible() }

func calMoureAppMac() bool { return false }

func destiIconaEscriptori() (exe, treball string, err error) {
	exe, err = exeInstallat()
	if err != nil {
		return "", "", err
	}
	treball, err = carpetaInstallacio()
	return exe, treball, err
}

func creaIconaEscriptori() error {
	lnk, err := camiIconaEscriptori()
	if err != nil {
		return err
	}
	exe, treball, err := destiIconaEscriptori()
	if err != nil {
		return err
	}
	if _, err := os.Lstat(exe); err != nil {
		return err
	}
	if err := asseguraCarpeta(filepath.Dir(lnk)); err != nil {
		return err
	}
	if fi, err := os.Lstat(lnk); err == nil {
		if !iconaNostra(lnk) {
			return fmt.Errorf("drecera aliena")
		}
		_ = fi
	}
	return creaDrecera(lnk, exe, treball)
}

func iconaNostra(p string) bool {
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	desti, err := destiDrecera(p)
	if err != nil || desti == "" {
		return false
	}
	exe, err := exeInstallat()
	if err != nil {
		return false
	}
	return mateixCamiIcona(desti, exe)
}

func destiDrecera(lnk string) (string, error) {
	ole32 := windows.NewLazySystemDLL("ole32.dll")
	_, _, _ = ole32.NewProc("CoInitializeEx").Call(0, 0)
	var punk uintptr
	clsid := windows.GUID{Data1: 0x00021401, Data2: 0, Data3: 0, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iid := windows.GUID{Data1: 0x000214F9, Data2: 0, Data3: 0, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	hr, _, _ := ole32.NewProc("CoCreateInstance").Call(
		uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&punk)))
	if hr != 0 || punk == 0 {
		return "", fmt.Errorf("drecera: CoCreateInstance 0x%x", hr)
	}
	defer syscall.SyscallN(vtable(punk, 2), punk)
	iidPF := windows.GUID{Data1: 0x0000010b, Data2: 0, Data3: 0, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	var pf uintptr
	if err := oleCallQI(punk, &iidPF, &pf); err != nil {
		return "", err
	}
	defer syscall.SyscallN(vtable(pf, 2), pf)
	if err := oleCall(pf, 5, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(lnk))), 0); err != nil { // Load
		return "", err
	}
	buf := make([]uint16, windows.MAX_PATH)
	if err := oleCall(punk, 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0); err != nil { // GetPath
		return "", err
	}
	return windows.UTF16ToString(buf), nil
}

func preparaInstallacioLocal(moure bool) error { return nil }

func treuInstallacioLocal() {}
