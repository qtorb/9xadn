//go:build windows && !js

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// amagaOrdre impedeix que Windows obri una finestra negra de CMD.
func amagaOrdre(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}

// arrencaAppVisible arrenca 9xADN sense consola i sense SW_HIDE.
// HideWindow fa que el primer ShowWindow de la finestra quedi ocult:
// la còpia instal·lada obria el panell i la finestra no es veia.
func arrencaAppVisible(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}

// desvinculaSortida evita que un procés fill es quedi amb les canonades
// del pare. Si no, qui espera la sortida del pare no torna fins que el fill mor.
func desvinculaSortida(cmd *exec.Cmd) func() {
	if cmd == nil {
		return func() {}
	}
	nul, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return func() {}
	}
	cmd.Stdin = nul
	cmd.Stdout = nul
	cmd.Stderr = nul
	return func() { _ = nul.Close() }
}
