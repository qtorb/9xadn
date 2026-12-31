//go:build windows && !js

package main

import (
	"fmt"
	"io"
	"syscall"
	"unsafe"
)

func avisInstanciaAntiga(stderr io.Writer) {
	fmt.Fprintln(stderr, msgInstanciaAntiga)
	mostraAvisNatiu(msgInstanciaAntiga)
}

func mostraAvisNatiu(text string) {
	if senseNavegador() {
		return
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	t, err1 := syscall.UTF16PtrFromString(text)
	c, err2 := syscall.UTF16PtrFromString("9xADN")
	if err1 != nil || err2 != nil {
		return
	}
	const mbIconWarning = 0x00000030
	_, _, _ = user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), mbIconWarning)
}
