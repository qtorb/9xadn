//go:build darwin && !js

package main

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

func llistaProcessosClaudeOS() []procesClaude {
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil
	}
	var out []procesClaude
	for _, p := range procs {
		nom := unix.ByteSliceToString(p.Proc.P_comm[:])
		base := filepath.Base(nom)
		if base != "Claude" && base != "claude" && !strings.EqualFold(base, "Claude") {
			continue
		}
		start := uint64(p.Proc.P_starttime.Sec)<<32 | uint64(uint32(p.Proc.P_starttime.Usec))
		out = append(out, procesClaude{PID: int(p.Proc.P_pid), Start: start})
	}
	return out
}
