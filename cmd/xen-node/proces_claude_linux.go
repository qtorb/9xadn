//go:build linux && !js

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func llistaProcessosClaudeOS() []procesClaude {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var out []procesClaude
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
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
		out = append(out, procesClaude{PID: pid, Start: startLinux(pid)})
	}
	return out
}

func startLinux(pid int) uint64 {
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0
	}
	// El camp 2 (comm) pot contenir espais i parèntesis: es talla per l'últim ')'.
	s := string(raw)
	i := strings.LastIndex(s, ")")
	if i < 0 || i+2 >= len(s) {
		return 0
	}
	camps := strings.Fields(s[i+2:])
	// Després de comm, el camp starttime és el 22 del stat, índex 19 aquí.
	if len(camps) < 20 {
		return 0
	}
	n, _ := strconv.ParseUint(camps[19], 10, 64)
	return n
}
