//go:build windows && !js

package main

// Icona de safata mínima, només biblioteca estàndard i syscalls a
// shell32/user32. CGO_ENABLED=0. Menú: Open 9xADN / Quit 9xADN.

import (
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

const (
	wmApp          = 0x8000
	wmSafata       = wmApp + 1
	wmDestroy      = 0x0002
	wmCommand      = 0x0111
	wmLButtonUp    = 0x0202
	wmRButtonUp    = 0x0205
	wmNull         = 0x0000
	nimAdd         = 0
	nimDelete      = 2
	nifMessage     = 1
	nifIcon        = 2
	nifTip         = 4
	idiApplication = 32512
	imageIcon      = 1
	lrLoadFromFile = 0x0010
	lrDefaultSize  = 0x0040
	mfString       = 0
	tpmRightButton = 0x0002
	idObreSafata   = 1
	idSurtSafata   = 2
	cwUseDefault   = 0x80000000
	wsOverlapped   = 0x00000000
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type notifyIconData struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     uintptr
}

type point struct{ x, y int32 }

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

var (
	safataUnCop sync.Once
	safataMu    sync.Mutex
	safataObre  func()
	safataSurt  func()
	safataHWND  uintptr
	safataNID   notifyIconData
	safataIcon  uintptr
)

func iniciaSafata(obre func(), surt func()) {
	safataUnCop.Do(func() {
		safataMu.Lock()
		safataObre, safataSurt = obre, surt
		safataMu.Unlock()
		go bucleSafata()
	})
}

func aturaSafata() {
	safataMu.Lock()
	hwnd := safataHWND
	safataMu.Unlock()
	if hwnd != 0 {
		user32 := syscall.NewLazyDLL("user32.dll")
		_, _, _ = user32.NewProc("PostMessageW").Call(hwnd, wmDestroy, 0, 0)
	}
}

func bucleSafata() {
	runtime.LockOSThread()
	user32 := syscall.NewLazyDLL("user32.dll")
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	shell32 := syscall.NewLazyDLL("shell32.dll")

	className, _ := syscall.UTF16PtrFromString("NineXADNTray")
	wndProc := syscall.NewCallback(procSafata)
	hInst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProc,
		hInstance:     hInst,
		lpszClassName: className,
	}
	_, _, _ = user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(
		0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(className)),
		wsOverlapped, cwUseDefault, cwUseDefault, cwUseDefault, cwUseDefault,
		0, 0, hInst, 0)
	if hwnd == 0 {
		return
	}
	icon := carregaIconaSafata()
	nid := notifyIconData{
		hWnd:             hwnd,
		uID:              1,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: wmSafata,
		hIcon:            icon,
	}
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	tip, _ := syscall.UTF16FromString("9xADN")
	copy(nid.szTip[:], tip)
	_, _, _ = shell32.NewProc("Shell_NotifyIconW").Call(nimAdd, uintptr(unsafe.Pointer(&nid)))

	safataMu.Lock()
	safataHWND, safataNID, safataIcon = hwnd, nid, icon
	safataMu.Unlock()

	var m msg
	getMessage := user32.NewProc("GetMessageW")
	translate := user32.NewProc("TranslateMessage")
	dispatch := user32.NewProc("DispatchMessageW")
	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		_, _, _ = translate.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = dispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
	_, _, _ = shell32.NewProc("Shell_NotifyIconW").Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func carregaIconaSafata() uintptr {
	user32 := syscall.NewLazyDLL("user32.dll")
	shell32 := syscall.NewLazyDLL("shell32.dll")
	exe, err := os.Executable()
	if err == nil {
		p, err := syscall.UTF16PtrFromString(exe)
		if err == nil {
			var large, small uintptr
			n, _, _ := shell32.NewProc("ExtractIconExW").Call(
				uintptr(unsafe.Pointer(p)), 0,
				uintptr(unsafe.Pointer(&large)), uintptr(unsafe.Pointer(&small)), 1)
			if n > 0 && small != 0 {
				return small
			}
			if n > 0 && large != 0 {
				return large
			}
		}
	}
	h, _, _ := user32.NewProc("LoadIconW").Call(0, idiApplication)
	return h
}

func procSafata(hwnd, msg, wParam, lParam uintptr) uintptr {
	user32 := syscall.NewLazyDLL("user32.dll")
	switch msg {
	case wmSafata:
		switch lParam {
		case wmLButtonUp:
			safataMu.Lock()
			f := safataObre
			safataMu.Unlock()
			if f != nil {
				f()
			}
		case wmRButtonUp:
			mostraMenuSafata(hwnd)
		}
		return 0
	case wmCommand:
		switch wParam & 0xffff {
		case idObreSafata:
			safataMu.Lock()
			f := safataObre
			safataMu.Unlock()
			if f != nil {
				f()
			}
		case idSurtSafata:
			safataMu.Lock()
			f := safataSurt
			safataMu.Unlock()
			if f != nil {
				f()
			}
		}
		return 0
	case wmDestroy:
		_, _, _ = user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := user32.NewProc("DefWindowProcW").Call(hwnd, msg, wParam, lParam)
	return r
}

func mostraMenuSafata(hwnd uintptr) {
	user32 := syscall.NewLazyDLL("user32.dll")
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	obre, _ := syscall.UTF16PtrFromString("Open 9xADN")
	surt, _ := syscall.UTF16PtrFromString("Quit 9xADN")
	_, _, _ = user32.NewProc("AppendMenuW").Call(menu, mfString, idObreSafata, uintptr(unsafe.Pointer(obre)))
	_, _, _ = user32.NewProc("AppendMenuW").Call(menu, mfString, idSurtSafata, uintptr(unsafe.Pointer(surt)))
	var pt point
	_, _, _ = user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = user32.NewProc("SetForegroundWindow").Call(hwnd)
	_, _, _ = user32.NewProc("TrackPopupMenu").Call(menu, tpmRightButton, uintptr(pt.x), uintptr(pt.y), 0, hwnd, 0)
	_, _, _ = user32.NewProc("PostMessageW").Call(hwnd, wmNull, 0, 0)
	_, _, _ = user32.NewProc("DestroyMenu").Call(menu)
}
