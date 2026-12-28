//go:build windows && !js

package main

import (
	"os/exec"
	"syscall"
)

// amagaOrdre impedeix que Windows obri una finestra negra de CMD.
func amagaOrdre(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
