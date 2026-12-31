//go:build windows && !js

package main

import (
	"encoding/binary"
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

func pidEscoltaWindows(port uint16) uint32 {
	iphlpapi := windows.NewLazySystemDLL("iphlpapi.dll")
	var mida uint32
	_, _, _ = iphlpapi.NewProc("GetExtendedTcpTable").Call(0, uintptr(unsafe.Pointer(&mida)), 0, windows.AF_INET, 3, 0)
	if mida == 0 {
		return 0
	}
	buf := make([]byte, mida)
	r, _, _ := iphlpapi.NewProc("GetExtendedTcpTable").Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&mida)), 0, windows.AF_INET, 3, 0)
	if r != 0 || len(buf) < 4 {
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
