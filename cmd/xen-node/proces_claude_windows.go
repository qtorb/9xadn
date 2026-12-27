//go:build windows && !js

package main

import (
	"strings"
	"syscall"
	"unsafe"
)

const (
	th32csSnapProcess = 0x00000002
	maxPath           = 260
)

type processEntry32 struct {
	Size            uint32
	CntUsage        uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	CntThreads      uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [maxPath]uint16
}

func llistaProcessosClaudeOS() []procesClaude {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	snap, _, _ := kernel32.NewProc("CreateToolhelp32Snapshot").Call(th32csSnapProcess, 0)
	if snap == 0 || snap == uintptr(syscall.InvalidHandle) {
		return nil
	}
	defer kernel32.NewProc("CloseHandle").Call(snap)

	var pe processEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	ok, _, _ := kernel32.NewProc("Process32FirstW").Call(snap, uintptr(unsafe.Pointer(&pe)))
	var out []procesClaude
	for ok != 0 {
		nom := syscall.UTF16ToString(pe.ExeFile[:])
		if strings.EqualFold(nom, "claude.exe") {
			pid := int(pe.ProcessID)
			out = append(out, procesClaude{PID: pid, Start: startWindows(kernel32, pid)})
		}
		pe.Size = uint32(unsafe.Sizeof(pe))
		ok, _, _ = kernel32.NewProc("Process32NextW").Call(snap, uintptr(unsafe.Pointer(&pe)))
	}
	return out
}

func startWindows(kernel32 *syscall.LazyDLL, pid int) uint64 {
	const processQueryLimited = 0x1000
	h, _, _ := kernel32.NewProc("OpenProcess").Call(processQueryLimited, 0, uintptr(pid))
	if h == 0 {
		return 0
	}
	defer kernel32.NewProc("CloseHandle").Call(h)
	var creat, exit, kernel, user syscall.Filetime
	r, _, _ := kernel32.NewProc("GetProcessTimes").Call(h,
		uintptr(unsafe.Pointer(&creat)), uintptr(unsafe.Pointer(&exit)),
		uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if r == 0 {
		return 0
	}
	return uint64(creat.HighDateTime)<<32 | uint64(creat.LowDateTime)
}
