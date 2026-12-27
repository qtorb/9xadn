//go:build windows && !js

package main

import (
	"os"
	"syscall"
)

// Amb -H=windowsgui el procés no té consola. En subordres de CLI (mcp stdio
// inclòs) ens enganxem a la del pare si n'hi ha, sense crear-ne una de nova.
func preparaConsolaCLI() {
	if len(os.Args) <= 1 {
		return
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	attach := kernel32.NewProc("AttachConsole")
	r, _, _ := attach.Call(^uintptr(0)) // ATTACH_PARENT_PROCESS
	if r == 0 {
		return
	}
	if h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE); err == nil && h != 0 && h != syscall.InvalidHandle {
		os.Stdout = os.NewFile(uintptr(h), "stdout")
	}
	if h, err := syscall.GetStdHandle(syscall.STD_ERROR_HANDLE); err == nil && h != 0 && h != syscall.InvalidHandle {
		os.Stderr = os.NewFile(uintptr(h), "stderr")
	}
	if h, err := syscall.GetStdHandle(syscall.STD_INPUT_HANDLE); err == nil && h != 0 && h != syscall.InvalidHandle {
		os.Stdin = os.NewFile(uintptr(h), "stdin")
	}
}
