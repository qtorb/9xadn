//go:build windows && !js

package main

import (
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	idConserva = 100
	idEsborra  = 101
	idCancel   = 102
)

var (
	dlgConserva bool
	dlgOK       bool
	dlgFet      bool
)

func preguntaConservaFinestra(lang string) (bool, bool) {
	runtime.LockOSThread()
	pregunta, conservaTxt, esborraTxt := textosDesinstallacio(lang)
	cancelTxt := "Cancel"
	switch lang {
	case "ca":
		cancelTxt = "Cancel·la"
	case "es":
		cancelTxt = "Cancelar"
	}
	user32 := windows.NewLazySystemDLL("user32.dll")
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	cls, _ := syscall.UTF16PtrFromString("NineXADNUninstall")
	wndProc := syscall.NewCallback(procDesinstall)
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
		200, 200, 520, 280, 0, 0, inst, 0)
	if hwnd == 0 {
		return true, false
	}
	creaControl(user32, hwnd, inst, "STATIC", pregunta, 16, 16, 470, 110, 0)
	creaControl(user32, hwnd, inst, "BUTTON", conservaTxt, 16, 140, 200, 36, idConserva)
	creaControl(user32, hwnd, inst, "BUTTON", esborraTxt, 228, 140, 250, 36, idEsborra)
	creaControl(user32, hwnd, inst, "BUTTON", cancelTxt, 378, 190, 100, 32, idCancel)
	_, _, _ = user32.NewProc("ShowWindow").Call(hwnd, 5)
	dlgConserva, dlgOK, dlgFet = true, false, false
	var m msg
	for !dlgFet {
		r, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		_, _, _ = user32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
	_, _, _ = user32.NewProc("DestroyWindow").Call(hwnd)
	return dlgConserva, dlgOK
}

func creaControl(user32 *windows.LazyDLL, parent, inst uintptr, class, text string, x, y, w, h, id int) {
	cls, _ := syscall.UTF16PtrFromString(class)
	txt, _ := syscall.UTF16PtrFromString(text)
	style := uintptr(0x50000000) // WS_CHILD | WS_VISIBLE
	if class == "BUTTON" {
		style |= 0x00010000 // WS_TABSTOP
		if id == idConserva {
			style |= 0x00000001 // BS_DEFPUSHBUTTON
		}
	}
	_, _, _ = user32.NewProc("CreateWindowExW").Call(
		0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(txt)),
		style, uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), inst, 0)
}

func procDesinstall(hwnd, msg, wParam, lParam uintptr) uintptr {
	user32 := windows.NewLazySystemDLL("user32.dll")
	switch msg {
	case 0x0111: // WM_COMMAND
		switch wParam & 0xffff {
		case idConserva:
			dlgConserva, dlgOK, dlgFet = true, true, true
		case idEsborra:
			dlgConserva, dlgOK, dlgFet = false, true, true
		case idCancel:
			dlgConserva, dlgOK, dlgFet = true, false, true
		}
		return 0
	case 0x0010: // WM_CLOSE
		dlgConserva, dlgOK, dlgFet = true, false, true
		return 0
	}
	r, _, _ := user32.NewProc("DefWindowProcW").Call(hwnd, msg, wParam, lParam)
	return r
}
