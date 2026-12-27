//go:build linux && !js

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func llistaProcessosClaude() []procesViu {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var out []procesViu
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		pid64, err := strconv.ParseUint(e.Name(), 10, 32)
		if err != nil {
			continue
		}
		comm, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
		if err != nil {
			continue
		}
		nom := strings.TrimSpace(string(comm))
		if nom != "Claude" && nom != "claude" {
			continue
		}
		out = append(out, procesViu{PID: uint32(pid64), Inici: iniciProcesLinux(e.Name())})
	}
	return out
}

func iniciProcesLinux(pid string) uint64 {
	raw, err := os.ReadFile(filepath.Join("/proc", pid, "stat"))
	if err != nil {
		return 0
	}
	s := string(raw)
	// El nom pot contenir espais i parèntesis: es talla després de l'últim ')'.
	i := strings.LastIndex(s, ")")
	if i < 0 || i+2 >= len(s) {
		return 0
	}
	camps := strings.Fields(s[i+2:])
	// Després de comm, el camp 22 original (starttime) és l'índex 19.
	if len(camps) < 20 {
		return 0
	}
	v, _ := strconv.ParseUint(camps[19], 10, 64)
	return v
}
