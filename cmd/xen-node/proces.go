//go:build !js

package main

// Inspecció de processos de Claude Desktop, només lectura. No mata cap
// procés. Windows: CreateToolhelp32Snapshot. Linux: /proc. macOS: sysctl.

type procesViu struct {
	PID   uint32 `json:"pid"`
	Inici uint64 `json:"inici"`
}

func claudeEnMarxa() []procesViu {
	return llistaProcessosClaude()
}

func claudePIDEncaraViu(abans []procesViu) bool {
	if len(abans) == 0 {
		return false
	}
	ara := claudeEnMarxa()
	viu := map[uint32]uint64{}
	for _, p := range ara {
		viu[p.PID] = p.Inici
	}
	for _, p := range abans {
		if inici, ok := viu[p.PID]; ok && (p.Inici == 0 || inici == 0 || inici == p.Inici) {
			return true
		}
	}
	return false
}
