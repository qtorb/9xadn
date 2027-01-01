//go:build !js

package main

// v0.04.8: si un assistent ja té l'entrada 9xadn i apunta a un altre binari,
// s'actualitza només el command al camí actual. No es toca cap configuració
// que encara no tingui 9xADN.

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
)

// esBinariXenNode: el self-heal només reescriu un command el nom del qual
// és un binari xen-node. Un embolcall o llançador propi es deixa intacte.
func esBinariXenNode(cami string) bool {
	base := strings.ToLower(filepath.Base(strings.ReplaceAll(strings.TrimSpace(cami), "\\", "/")))
	return base == "xen-node" || base == "xen-node.exe" || strings.HasPrefix(base, "xen-node-") ||
		base == "9xadn" || base == "9xadn.exe"
}

func teEntrada9xadn(cfg map[string]any) bool {
	srv, ok := cfg["mcpServers"].(map[string]any)
	if !ok {
		return false
	}
	_, ok = srv["9xadn"]
	return ok
}

// autoReparaCamiMCP llegeix les configuracions i, només si 9xadn ja hi és
// amb un command diferent, n'actualitza el camí de manera atòmica.
func (n *node) autoReparaCamiMCP(dirBustia string, log io.Writer) []string {
	actual := n.servidorMCP(dirBustia)
	cmdActual, _ := actual["command"].(string)
	if cmdActual == "" {
		return nil
	}
	var fets []string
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
		if cmd == "" || mateixCamiBinari(cmd, cmdActual) || !(esBinariXenNode(cmd) || camiMCPAnticDelPaquet(cmd)) {
			continue
		}
		if n.reparaCamiClient(c.ID, ruta, cmdActual) {
			fets = append(fets, c.ID)
			if log != nil {
				fmt.Fprintf(log, "9xADN: s'ha actualitzat el camí MCP de %s al binari actual.\n", c.Nom)
			}
			n.anotaDecisio(decisioHarness{
				Eina: "mcp_cami", Resultat: resPermes, Regla: reglaOK,
				Detall: "camí MCP actualitzat: " + c.ID, Agent: "9xadn",
			}, true)
		}
	}
	return fets
}

func (n *node) reparaCamiClient(client, ruta, cmdActual string) bool {
	cfg, existeix, err := llegeixConfigClient(ruta)
	if err != nil || !existeix {
		return false
	}
	servidors, ok := servidorsDe(cfg)
	if !ok {
		return false
	}
	ent, ok := servidors["9xadn"].(map[string]any)
	if !ok {
		return false
	}
	if cmd, _ := ent["command"].(string); !esBinariXenNode(cmd) {
		return false
	}
	copia := map[string]any{}
	for k, v := range ent {
		copia[k] = v
	}
	copia["command"] = cmdActual
	servidors["9xadn"] = copia
	cfg["mcpServers"] = servidors
	res := resultatConnexio{Client: client, Ruta: ruta, Estat: "error"}
	return desaConfigClient(ruta, cfg, true, time.Now(), &res)
}
