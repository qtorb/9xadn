//go:build !js

package main

import "github.com/qtorb/9xadn/perimetre"

// fragmentSecretPanell retorna el fragment que el panell local pot mostrar
// a la persona. No s'ha d'usar en MCP, registres, telemetria ni auditoria.
func fragmentSecretPanell(ss ...string) string {
	for _, s := range ss {
		if f, ok := perimetre.TrobaSecret(s); ok {
			return f
		}
		if f, ok := perimetre.TrobaClauSensible(s); ok {
			return f
		}
	}
	return ""
}

func respSecretPanell(err error, textos ...string) map[string]string {
	m := map[string]string{"error": err.Error(), "codi": errSecret}
	if f := fragmentSecretPanell(textos...); f != "" {
		m["fragment"] = f
	}
	return m
}
