//go:build windows && !js

package main

import (
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	idInstTanca    = 201
	idInstCancella = 202
)

var (
	instDlgAcceptat bool
	instDlgFet      bool
)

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

// preguntaTancaInstanciaAntiga mostra un diàleg natiu localitzat amb un sol
// botó d'acció per tancar la instància anterior i continuar.
func preguntaTancaInstanciaAntiga(lang string) bool {
	if senseNavegador() {
		return false
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	missatge, botoTanca, botoCancella := textInstanciaAntiga(lang)
	user32 := windows.NewLazySystemDLL("user32.dll")
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	cls, _ := syscall.UTF16PtrFromString("NineXADNOldInstance")
	wndProc := syscall.NewCallback(procInstanciaAntiga)
	inst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   wndProc,
		Instance:  syscall.Handle(inst),
		ClassName: cls,
	}
	_, _, _ = user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	titol, _ := syscall.UTF16PtrFromString("9xADN")
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(
		0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(titol)),
		0x00C80000, // WS_CAPTION | WS_SYSMENU
		240, 220, 480, 210, 0, 0, inst, 0)
	if hwnd == 0 {
		return false
	}
	creaControlInstancia(user32, hwnd, inst, "STATIC", missatge, 18, 18, 430, 74, 0, false)
	creaControlInstancia(user32, hwnd, inst, "BUTTON", botoTanca, 18, 112, 310, 36, idInstTanca, true)
	creaControlInstancia(user32, hwnd, inst, "BUTTON", botoCancella, 340, 112, 108, 36, idInstCancella, false)
	_, _, _ = user32.NewProc("ShowWindow").Call(hwnd, 5)
	instDlgAcceptat, instDlgFet = false, false
	var m msg
	for !instDlgFet {
		r, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		_, _, _ = user32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
	_, _, _ = user32.NewProc("DestroyWindow").Call(hwnd)
	return instDlgAcceptat
}

func creaControlInstancia(user32 *windows.LazyDLL, parent, inst uintptr, class, text string, x, y, w, h, id int, defecte bool) {
	cls, _ := syscall.UTF16PtrFromString(class)
	txt, _ := syscall.UTF16PtrFromString(text)
	style := uintptr(0x50000000) // WS_CHILD | WS_VISIBLE
	if class == "BUTTON" {
		style |= 0x00010000 // WS_TABSTOP
		if defecte {
			style |= 0x00000001 // BS_DEFPUSHBUTTON
		}
	}
	_, _, _ = user32.NewProc("CreateWindowExW").Call(
		0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(txt)),
		style, uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), inst, 0)
}

func procInstanciaAntiga(hwnd, m, wParam, lParam uintptr) uintptr {
	user32 := windows.NewLazySystemDLL("user32.dll")
	switch m {
	case 0x0111: // WM_COMMAND
		switch wParam & 0xffff {
		case idInstTanca:
			instDlgAcceptat, instDlgFet = true, true
		case idInstCancella:
			instDlgAcceptat, instDlgFet = false, true
		}
		return 0
	case 0x0010: // WM_CLOSE
		instDlgAcceptat, instDlgFet = false, true
		return 0
	}
	r, _, _ := user32.NewProc("DefWindowProcW").Call(hwnd, m, wParam, lParam)
	return r
}
