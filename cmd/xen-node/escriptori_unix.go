//go:build (darwin || linux) && !js

package main

import (
	"os"
)

func modeDesinstallacio(args []string) int {
	conserva := true
	for _, a := range args {
		switch a {
		case "--keep-data":
			conserva = true
		case "--delete-data":
			conserva = false
		case "--cancel":
			return 2
		}
	}
	_ = treuIconaEscriptori()
	treuInstallacioLocal()
	if !conserva {
		if arrel, err := carpetaDadesApp(); err == nil {
			_ = os.RemoveAll(arrel)
		}
	}
	return 0
}
