//go:build !js

package main

// Inventari de fitxers de configuració i credencials: NOMÉS os.Lstat.
// Mai no s'obre el fitxer, mai no es llegeix el contingut, mai no es
// calcula un hash i mai no es segueix un enllaç simbòlic.

import (
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func rutesConfigIA(goos, home, appdata string) []string {
	var out []string
	if home != "" {
		out = append(out,
			filepath.Join(home, ".claude.json"),
			filepath.Join(home, ".claude", ".credentials.json"),
			filepath.Join(home, ".codex", "config.toml"),
			filepath.Join(home, ".codex", "auth.json"),
			filepath.Join(home, ".gemini", "settings.json"),
		)
	}
	if ruta, err := rutaConfigClient("claude", goos, home, appdata); err == nil {
		out = append(out, ruta)
	}
	if ruta, err := rutaConfigClient("cursor", goos, home, appdata); err == nil {
		out = append(out, ruta)
	}
	return out
}

func inventariConfigs(n *node) []fitxerConfig {
	home, _ := os.UserHomeDir()
	rutes := rutesConfigIA(runtime.GOOS, home, os.Getenv("APPDATA"))
	out := make([]fitxerConfig, 0, len(rutes))
	for _, ruta := range rutes {
		out = append(out, lstatConfigFitxer(ruta))
	}
	_ = n
	return out
}

func lstatConfigFitxer(ruta string) fitxerConfig {
	f := fitxerConfig{Nom: filepath.Base(ruta), Cami: ruta, Nivell: nivellOK}
	fi, err := lstatConfig(ruta)
	if err != nil {
		f.Existeix = false
		f.Nivell = nivellOK
		return f
	}
	f.Existeix = true
	f.Mida = fi.Size()
	f.Permisos = fi.Mode().Perm().String()
	f.Modificat = fi.ModTime().UTC().Format(time.RFC3339)
	if fi.Mode()&os.ModeSymlink != 0 {
		f.EsEnllac = true
		f.Nivell = nivellWarn
		return f
	}
	if runtime.GOOS != "windows" {
		perm := fi.Mode().Perm()
		if perm&0o044 != 0 {
			f.LlegibleAltres = true
			if esFitxerCredencial(f.Nom) {
				f.Nivell = nivellWarn
			}
		}
	}
	return f
}

func esFitxerCredencial(nom string) bool {
	switch nom {
	case ".credentials.json", "auth.json", ".claude.json":
		return true
	}
	return false
}
