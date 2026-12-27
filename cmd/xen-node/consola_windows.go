//go:build windows && !js

package main

// Un binari -H=windowsgui no té consola. Si el pare ha redirigit stdin/stdout
// (Claude Desktop, Grok Build, un pipe), els handles ja són vàlids i no es
// toca res. Si algú crida una ordre CLI des d'un terminal, s'enganxa a la
// consola del pare perquè --help i la resta continuïn veient-se.

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	attachParentProcess = ^uintptr(0) // ATTACH_PARENT_PROCESS = -1
	stdInputHandle      = ^uintptr(9) // STD_INPUT_HANDLE = -10
	stdOutputHandle     = ^uintptr(10)
	stdErrorHandle      = ^uintptr(11)
)

func preparaConsolaSiCal() {
	if stdoutRedirigit() {
		return
	}
	if len(os.Args) <= 1 {
		return
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	attach := kernel32.NewProc("AttachConsole")
	r, _, _ := attach.Call(attachParentProcess)
	if r == 0 {
		return
	}
	reobreStd("CONIN$", os.Stdin, stdInputHandle, false)
	reobreStd("CONOUT$", os.Stdout, stdOutputHandle, true)
	reobreStd("CONOUT$", os.Stderr, stdErrorHandle, true)
}

func stdoutRedirigit() bool {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getStd := kernel32.NewProc("GetStdHandle")
	getType := kernel32.NewProc("GetFileType")
	h, _, _ := getStd.Call(stdOutputHandle)
	if h == 0 || h == ^uintptr(0) {
		return false
	}
	t, _, _ := getType.Call(h)
	// FILE_TYPE_DISK=1, FILE_TYPE_CHAR=2, FILE_TYPE_PIPE=3
	return t == 1 || t == 3
}

func reobreStd(nom string, dest *os.File, std uintptr, escriu bool) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	create := kernel32.NewProc("CreateFileW")
	setStd := kernel32.NewProc("SetStdHandle")
	acc := uintptr(0x80000000) // GENERIC_READ
	if escriu {
		acc = 0x40000000 // GENERIC_WRITE
	}
	p, err := syscall.UTF16PtrFromString(nom)
	if err != nil {
		return
	}
	h, _, _ := create.Call(uintptr(unsafe.Pointer(p)), acc, 3, 0, 3, 0, 0)
	if h == 0 || h == ^uintptr(0) {
		return
	}
	_, _, _ = setStd.Call(std, h)
	f := os.NewFile(h, nom)
	if f == nil {
		return
	}
	*dest = *f
}
