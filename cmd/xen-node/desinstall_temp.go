//go:build windows && !js

package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"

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
// desinstal·lació anterior. Només mira el temp de l'usuari, amb un handle
// arrelat, sense seguir enllaços ni junctions, i no toca la carpeta pròpia
// ni una carpeta modificada fa menys de 5 minuts.
func netejaCopiesDesinstallacio() {
	tmp := os.TempDir()
	root, err := os.OpenRoot(tmp)
	if err != nil {
		return
	}
	defer root.Close()
	jo, _ := os.Executable()
	joInfo, _ := os.Stat(filepath.Dir(jo))
	ents, err := os.ReadDir(tmp)
	if err != nil {
		return
	}
	for _, e := range ents {
		if !nomCarpetaDesinstallacio(e.Name()) {
			continue
		}
		if esEnllacOJunction(filepath.Join(tmp, e.Name())) {
			continue
		}
		info, err := root.Lstat(e.Name())
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if time.Since(info.ModTime()) < 5*time.Minute {
			continue
		}
		if joInfo != nil {
			if dir, err := root.Open(e.Name()); err == nil {
				dirInfo, statErr := dir.Stat()
				_ = dir.Close()
				if statErr == nil && os.SameFile(joInfo, dirInfo) {
					continue
				}
			}
		}
		sub, err := root.OpenRoot(e.Name())
		if err != nil {
			continue
		}
		exeInfo, err := sub.Lstat("9xadn-desinstall.exe")
		if err != nil || !exeInfo.Mode().IsRegular() || exeInfo.Mode()&os.ModeSymlink != 0 {
			_ = sub.Close()
			continue
		}
		if esEnllacOJunction(filepath.Join(tmp, e.Name(), "9xadn-desinstall.exe")) {
			_ = sub.Close()
			continue
		}
		_ = sub.Remove("9xadn-desinstall.exe")
		_ = sub.Close()
		_ = root.Remove(e.Name())
	}
}
