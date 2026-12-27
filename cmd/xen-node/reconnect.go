//go:build !js

package main

// v0.04.5: detecta una IA el fitxer de configuració de la qual apunta a un
// altre binari xen-node. Només llegeix; no executa res.

import (
	"path/filepath"
	"runtime"
	"strings"
)

func mateixCamiBinari(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	na, nb := normalitzaCamiBinari(a), normalitzaCamiBinari(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(na, nb)
	}
	return na == nb
}

func normalitzaCamiBinari(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if real, err := filepath.EvalSymlinks(p); err == nil {
		p = real
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	return filepath.Clean(p)
}

func comandament9xadn(cfg map[string]any) string {
	srv, ok := cfg["mcpServers"].(map[string]any)
	if !ok {
		return ""
	}
	ent, ok := srv["9xadn"].(map[string]any)
	if !ok {
		return ""
	}
	c, _ := ent["command"].(string)
	return c
}

// clientsCamiDesfasat torna els identificadors (claude, cursor) la
// configuració dels quals té 9xADN amb un command diferent del binari actual.
func (n *node) clientsCamiDesfasat(dirBustia string) []string {
	actual, _ := n.servidorMCP(dirBustia)["command"].(string)
	if actual == "" {
		return nil
	}
	var out []string
	for _, c := range clientsMCP {
		ruta, err := rutaConfigClientReal(c.ID)
		if err != nil {
			continue
		}
		cfg, existeix, err := llegeixConfigClient(ruta)
		if err != nil || !existeix {
			continue
		}
		cmd := comandament9xadn(cfg)
		if cmd != "" && !mateixCamiBinari(cmd, actual) {
			out = append(out, c.ID)
		}
	}
	return out
}
