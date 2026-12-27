//go:build windows && !js

package main

import (
	"strings"
	"syscall"
	"unsafe"
)

const th32csSnapProcess = 0x00000002

type processEntry32 struct {
	dwSize              uint32
	cntUsage            uint32
	th32ProcessID       uint32
	th32DefaultHeapID   uintptr
	th32ModuleID        uint32
	cntThreads          uint32
	th32ParentProcessID uint32
	pcPriClassBase      int32
	dwFlags             uint32
	szExeFile           [260]uint16
}

func llistaProcessosClaude() []procesViu {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	snapProc := kernel32.NewProc("CreateToolhelp32Snapshot")
	first := kernel32.NewProc("Process32FirstW")
	next := kernel32.NewProc("Process32NextW")
	closeH := kernel32.NewProc("CloseHandle")
	h, _, _ := snapProc.Call(th32csSnapProcess, 0)
	if h == 0 || h == uintptr(syscall.InvalidHandle) {
		return nil
	}
	defer closeH.Call(h)
	var e processEntry32
	e.dwSize = uint32(unsafe.Sizeof(e))
	r, _, _ := first.Call(h, uintptr(unsafe.Pointer(&e)))
	var out []procesViu
	for r != 0 {
		nom := strings.ToLower(syscall.UTF16ToString(e.szExeFile[:]))
		if nom == "claude.exe" {
			out = append(out, procesViu{PID: e.th32ProcessID, Inici: iniciProcesWindows(e.th32ProcessID)})
		}
		e.dwSize = uint32(unsafe.Sizeof(e))
		r, _, _ = next.Call(h, uintptr(unsafe.Pointer(&e)))
	}
	return out
}

func iniciProcesWindows(pid uint32) uint64 {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	open := kernel32.NewProc("OpenProcess")
	times := kernel32.NewProc("GetProcessTimes")
	closeH := kernel32.NewProc("CloseHandle")
	const processQueryLimited = 0x1000
	h, _, _ := open.Call(processQueryLimited, 0, uintptr(pid))
	if h == 0 {
		return 0
	}
	defer closeH.Call(h)
	var creat, exit, kernel, user syscall.Filetime
	r, _, _ := times.Call(h, uintptr(unsafe.Pointer(&creat)), uintptr(unsafe.Pointer(&exit)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if r == 0 {
		return 0
	}
	return uint64(creat.HighDateTime)<<32 | uint64(creat.LowDateTime)
}
