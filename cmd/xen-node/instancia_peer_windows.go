//go:build windows && !js

package main

import (
	"encoding/binary"
	"os"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func pidEscoltaPanell(panellURL string) uint32 {
	port := portDePanell(panellURL)
	if port == 0 {
		return 0
	}
	return pidEscoltaWindows(uint16(port))
}

func tempsCreacioProces(pid uint32) uint64 {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	var creat, sortida, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &creat, &sortida, &kernel, &user); err != nil {
		return 0
	}
	var codi uint32
	if err := windows.GetExitCodeProcess(h, &codi); err != nil || codi != 259 {
		return 0
	}
	return uint64(creat.HighDateTime)<<32 | uint64(creat.LowDateTime)
}

func procesEscoltaDeConfianca(panellURL string) bool {
	pid := pidEscoltaPanell(panellURL)
	if pid == 0 {
		return false
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	if !mateixUsuariHandle(h) {
		return false
	}
	cami := camiDesDeHandle(h)
	return cami != "" && nomExecutable9xADN(cami)
}

// tancaProcesPanellOS tanca una instància antiga verificada a Windows.
// Manté obert el HANDLE verificat (mateix SID + executable 9xADN) per evitar
// qualsevol cursa de reutilització de PID. Prova primer el tancament suau
// (WM_COMMAND idQuit a NineXADNTray o WM_CLOSE) i només fa TerminateProcess
// com a últim recurs si no surt dins del termini.
func tancaProcesPanellOS(panellURL string) bool {
	pid := pidEscoltaPanell(panellURL)
	if pid == 0 || pid == uint32(os.Getpid()) {
		return false
	}
	const acces = windows.PROCESS_QUERY_LIMITED_INFORMATION | windows.PROCESS_TERMINATE | windows.SYNCHRONIZE
	h, err := windows.OpenProcess(acces, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	if !mateixUsuariHandle(h) {
		return false
	}
	cami := camiDesDeHandle(h)
	if cami == "" || !nomExecutable9xADN(cami) {
		return false
	}
	var codi uint32
	if err := windows.GetExitCodeProcess(h, &codi); err != nil || codi != 259 {
		return true
	}

	// Primer: tancament suau via finestra de safata (NineXADNTray -> idQuit) o WM_CLOSE.
	tancaFinestresProcesWindows(pid)
	ev, err := windows.WaitForSingleObject(h, uint32(terminiTancamentSuauOS/time.Millisecond))
	if err == nil && ev == windows.WAIT_OBJECT_0 {
		return true
	}

	// Últim recurs després del termini: TerminateProcess sobre el mateix HANDLE verificat.
	if err := windows.TerminateProcess(h, 0); err != nil {
		if err2 := windows.GetExitCodeProcess(h, &codi); err2 == nil && codi != 259 {
			return true
		}
		return false
	}
	ev, err = windows.WaitForSingleObject(h, uint32(terminiTancamentForcatOS/time.Millisecond))
	return err == nil && ev == windows.WAIT_OBJECT_0
}

func tancaFinestresProcesWindows(pid uint32) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	getPID := user32.NewProc("GetWindowThreadProcessId")
	getClass := user32.NewProc("GetClassNameW")
	postMsg := user32.NewProc("PostMessageW")
	var safates, altres []uintptr
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var wpid uint32
		_, _, _ = getPID.Call(hwnd, uintptr(unsafe.Pointer(&wpid)))
		if wpid != pid {
			return 1
		}
		var buf [64]uint16
		n, _, _ := getClass.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n > 0 && windows.UTF16ToString(buf[:n]) == "NineXADNTray" {
			safates = append(safates, hwnd)
		} else {
			altres = append(altres, hwnd)
		}
		return 1
	})
	_, _, _ = user32.NewProc("EnumWindows").Call(cb, 0)
	if len(safates) > 0 {
		for _, hwnd := range safates {
			_, _, _ = postMsg.Call(hwnd, wmCommand, idQuit, 0)
		}
		return
	}
	const wmClose = 0x0010
	for _, hwnd := range altres {
		_, _, _ = postMsg.Call(hwnd, wmClose, 0, 0)
	}
}

func pidEscoltaWindows(port uint16) uint32 {
	iphlpapi := windows.NewLazySystemDLL("iphlpapi.dll")
	proc := iphlpapi.NewProc("GetExtendedTcpTable")
	var mida uint32
	_, _, _ = proc.Call(0, uintptr(unsafe.Pointer(&mida)), 0, windows.AF_INET, 3, 0)
	if mida == 0 {
		return 0
	}
	var buf []byte
	for intents := 0; intents < 3; intents++ {
		buf = make([]byte, mida)
		r, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&mida)), 0, windows.AF_INET, 3, 0)
		if r == 0 {
			break
		}
		if r != errorInsufficientBuffer || mida == 0 {
			return 0
		}
		buf = nil
	}
	if len(buf) < 4 {
		return 0
	}
	n := binary.LittleEndian.Uint32(buf[:4])
	const fila = 24
	for i := uint32(0); i < n; i++ {
		off := 4 + i*fila
		if int(off+fila) > len(buf) {
			break
		}
		estat := binary.LittleEndian.Uint32(buf[off:])
		addr := binary.LittleEndian.Uint32(buf[off+4:])
		p := binary.BigEndian.Uint16(buf[off+8:])
		pid := binary.LittleEndian.Uint32(buf[off+20:])
		if estat == 2 && p == port && (addr == 0 || addr == 0x0100007f) {
			return pid
		}
	}
	return 0
}

func mateixUsuariHandle(h windows.Handle) bool {
	var tok, jo windows.Token
	if windows.OpenProcessToken(h, windows.TOKEN_QUERY, &tok) != nil {
		return false
	}
	defer tok.Close()
	if windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &jo) != nil {
		return false
	}
	defer jo.Close()
	u1, err1 := tok.GetTokenUser()
	u2, err2 := jo.GetTokenUser()
	if err1 != nil || err2 != nil {
		return false
	}
	return windows.EqualSid(u1.User.Sid, u2.User.Sid)
}

func camiDesDeHandle(h windows.Handle) string {
	buf := make([]uint16, windows.MAX_PATH)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}
