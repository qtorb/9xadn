//go:build windows && !js

package main

import "time"

// treuEntradesMCPDelExe treu només l'entrada 9xadn si apunta a l'exe que
// s'acaba d'esborrar. La resta d'entrades no es toquen. Hi ha còpia de seguretat.
func treuEntradesMCPDelExe(exe string) {
	if exe == "" {
		return
	}
	for _, c := range clientsMCP {
		ruta, err := rutaConfigClientReal(c.ID)
		if err != nil {
			continue
		}
		cfg, existeix, err := llegeixConfigClient(ruta)
		if err != nil || !existeix || !teEntrada9xadn(cfg) {
			continue
		}
		cmd := comandament9xadn(cfg)
		if cmd == "" || !mateixCamiBinari(cmd, exe) {
			continue
		}
		servidors, ok := servidorsDe(cfg)
		if !ok {
			continue
		}
		delete(servidors, "9xadn")
		cfg["mcpServers"] = servidors
		res := resultatConnexio{Client: c.ID, Ruta: ruta, Estat: "error"}
		_ = desaConfigClient(ruta, cfg, true, time.Now(), &res)
	}
}

func lowerPath(p string) string {
	b := []byte(p)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
		if c == '/' {
			b[i] = '\\'
		}
	}
	return string(b)
}
