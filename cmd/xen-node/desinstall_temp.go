//go:build windows && !js

package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func nomCarpetaDesinstallacio(nom string) bool {
	if !strings.HasPrefix(nom, "9xadn-des-") || strings.ContainsAny(nom, `/\`) {
		return false
	}
	resta := strings.TrimPrefix(nom, "9xadn-des-")
	return resta != "" && !strings.Contains(resta, ".")
}

func esEnllacOJunction(cami string) bool {
	p, err := windows.UTF16PtrFromString(cami)
	if err != nil {
		return true
	}
	attr, err := windows.GetFileAttributes(p)
	if err != nil {
		return true
	}
	return attr&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// netejaCopiesDesinstallacio esborra carpetes 9xadn-des-* deixades per una
// desinstal·lació anterior. Només mira el temp de l'usuari, sense seguir
// enllaços ni junctions, i no toca la carpeta des d'on s'està executant.
func netejaCopiesDesinstallacio() {
	tmp := os.TempDir()
	jo, _ := os.Executable()
	joDir := filepath.Clean(filepath.Dir(jo))
	ents, err := os.ReadDir(tmp)
	if err != nil {
		return
	}
	for _, e := range ents {
		if !nomCarpetaDesinstallacio(e.Name()) {
			continue
		}
		dir := filepath.Join(tmp, e.Name())
		if filepath.Clean(dir) == joDir {
			continue
		}
		if esEnllacOJunction(dir) {
			continue
		}
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() {
			continue
		}
		exe := filepath.Join(dir, "9xadn-desinstall.exe")
		if esEnllacOJunction(exe) {
			continue
		}
		fi, err := os.Lstat(exe)
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		_ = os.Remove(exe)
		_ = os.Remove(dir)
	}
}
