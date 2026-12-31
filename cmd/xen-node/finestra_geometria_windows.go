//go:build windows && !js

package main

// Icona de la finestra i de la barra de tasques, i col·locació dins l'àrea
// útil del monitor (fora de la barra de tasques), centrada.

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmSetIcon   = 0x0080
	iconSmall   = 0
	iconBig     = 1
	imageIcon   = 1
	lrShared    = 0x8000
	gclpHicon   = ^uintptr(13) // -14
	gclpHiconsm = ^uintptr(33) // -34
)

type rectWin struct{ Left, Top, Right, Bottom int32 }

type monitorInfo struct {
	Size    uint32
	Monitor rectWin
	Work    rectWin
	Flags   uint32
}

func posaIconaFinestra(hwnd uintptr) {
	granMida, _, _ := user32win.NewProc("GetSystemMetrics").Call(11)   // SM_CXICON
	petitaMida, _, _ := user32win.NewProc("GetSystemMetrics").Call(49) // SM_CXSMICON
	if granMida == 0 {
		granMida = 32
	}
	if petitaMida == 0 {
		petitaMida = 16
	}
	gran := carregaIcona(int(granMida))
	petita := carregaIcona(int(petitaMida))
	if gran == 0 || petita == 0 {
		kernel32 := windows.NewLazySystemDLL("kernel32.dll")
		inst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
		if inst != 0 {
			if gran == 0 {
				gran, _, _ = user32win.NewProc("LoadIconW").Call(inst, 1)
			}
			if petita == 0 {
				petita = gran
			}
		}
	}
	if gran == 0 {
		gran = petita
	}
	if gran == 0 {
		return
	}
	_, _, _ = user32win.NewProc("SendMessageW").Call(hwnd, wmSetIcon, iconBig, gran)
	if petita != 0 {
		_, _, _ = user32win.NewProc("SendMessageW").Call(hwnd, wmSetIcon, iconSmall, petita)
	}
	_, _, _ = user32win.NewProc("SetClassLongPtrW").Call(hwnd, gclpHicon, gran)
	if petita != 0 {
		_, _, _ = user32win.NewProc("SetClassLongPtrW").Call(hwnd, gclpHiconsm, petita)
	}
}

func carregaIcona(costat int) uintptr {
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	inst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	if inst != 0 {
		if costat <= 0 {
			costat = 32
		}
		h, _, _ := user32win.NewProc("LoadImageW").Call(inst, 1, imageIcon, uintptr(costat), uintptr(costat), 0)
		if h != 0 {
			return h
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return 0
	}
	p, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return 0
	}
	shell32 := windows.NewLazySystemDLL("shell32.dll")
	var gran, petita uintptr
	n, _, _ := shell32.NewProc("ExtractIconExW").Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&gran)), uintptr(unsafe.Pointer(&petita)), 1)
	if n == 0 {
		return 0
	}
	if costat <= 16 && petita != 0 {
		return petita
	}
	if gran != 0 {
		return gran
	}
	return petita
}

func midaInicialFinestra() (int, int) {
	var work rectWin
	ok, _, _ := user32win.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&work)), 0)
	if ok == 0 {
		return 900, 640
	}
	_, _, w, h := collocaFinestra(int(work.Left), int(work.Top), int(work.Right), int(work.Bottom), 1100, 740)
	return w, h
}

func encaixaFinestra(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	var mi monitorInfo
	mi.Size = uint32(unsafe.Sizeof(mi))
	mon, _, _ := user32win.NewProc("MonitorFromWindow").Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
	ok, _, _ := user32win.NewProc("GetMonitorInfoW").Call(mon, uintptr(unsafe.Pointer(&mi)))
	work := mi.Work
	if ok == 0 {
		var spi rectWin
		spiOK, _, _ := user32win.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&spi)), 0)
		if spiOK == 0 {
			return
		}
		work = spi
	}
	x, y, ample, alt := collocaFinestra(int(work.Left), int(work.Top), int(work.Right), int(work.Bottom), 1100, 740)
	posa := func() {
		_, _, _ = user32win.NewProc("SetWindowPos").Call(hwnd, 0, uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(ample)), uintptr(int32(alt)), 0x0004)
	}
	posa()
	var rc rectWin
	if got, _, _ := user32win.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&rc))); got != 0 {
		if rc.Left < work.Left || rc.Top < work.Top || rc.Right > work.Right || rc.Bottom > work.Bottom {
			posa()
		}
	}
}
