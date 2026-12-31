//go:build windows && !js

package main

// Icona de safata mínima, només biblioteca estàndard i syscalls a
// shell32/user32/kernel32. CGO_ENABLED=0. Cap dependència nova.

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

const (
	wmApp          = 0x8000
	wmTray         = wmApp + 1
	wmNull         = 0x0000
	wmDestroy      = 0x0002
	wmCommand      = 0x0111
	wmLButtonUp    = 0x0202
	wmRButtonUp    = 0x0205
	nimAdd         = 0
	nimDelete      = 2
	nifMessage     = 1
	nifIcon        = 2
	nifTip         = 4
	idiApplication = 32512
	tpmRightButton = 0x0002
	mfString       = 0
	idOpen         = 1001
	idQuit         = 1002
	idSettings     = 1003
	idStatus       = 1004
	mfGrayed       = 1
	mfSeparator    = 0x800
	wsPopup        = 0x80000000
	wsExToolwindow = 0x00000080
	swHide         = 0
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   syscall.Handle
	Icon       syscall.Handle
	Cursor     syscall.Handle
	Background syscall.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     syscall.Handle
}

type notifyIconData struct {
	Size            uint32
	Wnd             syscall.Handle
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            syscall.Handle
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        [16]byte
	BalloonIcon     syscall.Handle
}

type point struct{ X, Y int32 }

type msg struct {
	Hwnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

var (
	safataUnCop   sync.Once
	safataObre    func()
	safataAjustos func()
	safataSurt    func()
	safataWnd     atomic.Uintptr
	safataMu      sync.Mutex
	safataNID     notifyIconData
)

func iniciaSafata(obre, ajustos, surt func()) {
	safataUnCop.Do(func() {
		safataObre, safataAjustos, safataSurt = obre, ajustos, surt
		go bucleSafata()
	})
}

func aturaSafata() {
	hwnd := safataWnd.Load()
	if hwnd == 0 {
		return
	}
	shell32 := syscall.NewLazyDLL("shell32.dll")
	safataMu.Lock()
	nid := safataNID
	safataMu.Unlock()
	nid.Size = uint32(unsafe.Sizeof(nid))
	_, _, _ = shell32.NewProc("Shell_NotifyIconW").Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	user32 := syscall.NewLazyDLL("user32.dll")
	_, _, _ = user32.NewProc("PostMessageW").Call(hwnd, wmDestroy, 0, 0)
}

func bucleSafata() {
	runtime.LockOSThread()
	user32 := syscall.NewLazyDLL("user32.dll")
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	shell32 := syscall.NewLazyDLL("shell32.dll")

	clsName, _ := syscall.UTF16PtrFromString("NineXADNTray")
	wndProc := syscall.NewCallback(procSafata)
	inst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	icon := iconaSafata(user32, shell32, inst)

	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   wndProc,
		Instance:  syscall.Handle(inst),
		Icon:      icon,
		ClassName: clsName,
		IconSm:    icon,
	}
	_, _, _ = user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	// Finestra oculta de primer nivell (no HWND_MESSAGE): cal per SetForegroundWindow
	// i perquè el menú de la safata es tanqui en clicar a fora.
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(
		wsExToolwindow, uintptr(unsafe.Pointer(clsName)), uintptr(unsafe.Pointer(clsName)),
		wsPopup, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return
	}
	_, _, _ = user32.NewProc("ShowWindow").Call(hwnd, swHide)
	safataWnd.Store(hwnd)

	nid := notifyIconData{
		Wnd:             syscall.Handle(hwnd),
		ID:              1,
		Flags:           nifMessage | nifIcon | nifTip,
		CallbackMessage: wmTray,
		Icon:            icon,
	}
	tip, _ := syscall.UTF16FromString("9xADN")
	copy(nid.Tip[:], tip)
	nid.Size = uint32(unsafe.Sizeof(nid))
	safataMu.Lock()
	safataNID = nid
	safataMu.Unlock()
	_, _, _ = shell32.NewProc("Shell_NotifyIconW").Call(nimAdd, uintptr(unsafe.Pointer(&nid)))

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
}

func iconaSafata(user32, shell32 *syscall.LazyDLL, inst uintptr) syscall.Handle {
	if inst != 0 {
		h, _, _ := user32.NewProc("LoadIconW").Call(inst, 1)
		if h != 0 {
			return syscall.Handle(h)
		}
		if exe, err := os.Executable(); err == nil {
			if p, err := syscall.UTF16PtrFromString(exe); err == nil {
				h, _, _ = shell32.NewProc("ExtractIconW").Call(inst, uintptr(unsafe.Pointer(p)), 0)
				if h != 0 && h != ^uintptr(0) {
					return syscall.Handle(h)
				}
			}
		}
	}
	h, _, _ := user32.NewProc("LoadIconW").Call(0, idiApplication)
	return syscall.Handle(h)
}

func procSafata(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	user32 := syscall.NewLazyDLL("user32.dll")
	switch msg {
	case wmTray:
		switch lParam {
		case wmLButtonUp:
			if safataObre != nil {
				safataObre()
			}
		case wmRButtonUp:
			mostraMenuSafata(hwnd)
		}
		return 0
	case wmCommand:
		switch wParam & 0xffff {
		case idOpen:
			if safataObre != nil {
				safataObre()
			}
		case idSettings:
			if safataAjustos != nil {
				safataAjustos()
			}
		case idQuit:
			if safataSurt != nil {
				safataSurt()
			}
		}
		return 0
	case wmDestroy:
		_, _, _ = user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := user32.NewProc("DefWindowProcW").Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}

func mostraMenuSafata(hwnd syscall.Handle) {
	user32 := syscall.NewLazyDLL("user32.dll")
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	lang := "en"
	if arrel, err := carpetaDadesApp(); err == nil {
		lang = llenguaCasa(filepath.Join(arrel, "casa"))
	}
	estat, obreTxt, ajustosTxt, surtTxt := textosSafata(lang)
	cap, _ := syscall.UTF16PtrFromString("9xADN")
	st, _ := syscall.UTF16PtrFromString(estat)
	open, _ := syscall.UTF16PtrFromString(obreTxt)
	aj, _ := syscall.UTF16PtrFromString(ajustosTxt)
	quit, _ := syscall.UTF16PtrFromString(surtTxt)
	_, _, _ = user32.NewProc("AppendMenuW").Call(menu, mfString|mfGrayed, idStatus, uintptr(unsafe.Pointer(cap)))
	_, _, _ = user32.NewProc("AppendMenuW").Call(menu, mfString|mfGrayed, idStatus, uintptr(unsafe.Pointer(st)))
	_, _, _ = user32.NewProc("AppendMenuW").Call(menu, mfSeparator, 0, 0)
	_, _, _ = user32.NewProc("AppendMenuW").Call(menu, mfString, idOpen, uintptr(unsafe.Pointer(open)))
	_, _, _ = user32.NewProc("AppendMenuW").Call(menu, mfString, idSettings, uintptr(unsafe.Pointer(aj)))
	_, _, _ = user32.NewProc("AppendMenuW").Call(menu, mfString, idQuit, uintptr(unsafe.Pointer(quit)))
	var pt point
	_, _, _ = user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = user32.NewProc("SetForegroundWindow").Call(uintptr(hwnd))
	_, _, _ = user32.NewProc("TrackPopupMenu").Call(menu, tpmRightButton, uintptr(pt.X), uintptr(pt.Y), 0, uintptr(hwnd), 0)
	_, _, _ = user32.NewProc("PostMessageW").Call(uintptr(hwnd), wmNull, 0, 0)
	_, _, _ = user32.NewProc("DestroyMenu").Call(menu)
}
