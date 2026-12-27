//go:build darwin && !js

package main

import (
	"bytes"
	"encoding/binary"
	"syscall"
	"unsafe"
)

// kinfo_proc: només es llegeixen pid, start time i p_comm. El layout
// segueix sys/sysctl.h de Darwin (64 bits).

const (
	ctlKern     = 1
	kernProc    = 14
	kernProcAll = 0
	maxComLen   = 16
)

func llistaProcessosClaude() []procesViu {
	raw, err := sysctlKinfoProc()
	if err != nil || len(raw) == 0 {
		return nil
	}
	mida := midaKinfoProc()
	if mida <= 0 {
		return nil
	}
	var out []procesViu
	for off := 0; off+mida <= len(raw); off += mida {
		p := raw[off : off+mida]
		pid, inici, comm := parseKinfoProc(p)
		if comm == "Claude" {
			out = append(out, procesViu{PID: pid, Inici: inici})
		}
	}
	return out
}

func sysctlKinfoProc() ([]byte, error) {
	mib := [4]int32{ctlKern, kernProc, kernProcAll, 0}
	n := uintptr(0)
	_, _, errno := syscall.Syscall6(syscall.SYS___SYSCTL, uintptr(unsafe.Pointer(&mib[0])), 4, 0, uintptr(unsafe.Pointer(&n)), 0, 0)
	if errno != 0 {
		return nil, errno
	}
	if n == 0 {
		return nil, nil
	}
	buf := make([]byte, n)
	_, _, errno = syscall.Syscall6(syscall.SYS___SYSCTL, uintptr(unsafe.Pointer(&mib[0])), 4, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0, 0)
	if errno != 0 {
		return nil, errno
	}
	return buf[:n], nil
}

func midaKinfoProc() int {
	// extern_proc + eproc. Mida observada a Darwin 64-bit: 648 bytes.
	return 648
}

func parseKinfoProc(p []byte) (pid uint32, inici uint64, comm string) {
	if len(p) < 648 {
		return 0, 0, ""
	}
	// p_starttime (timeval, 16 bytes) és a l'offset 0 d'extern_proc.
	sec := binary.LittleEndian.Uint64(p[0:8])
	usec := binary.LittleEndian.Uint64(p[8:16])
	inici = sec*1e6 + usec
	// p_pid és un int32; a Darwin 64-bit queda després de p_un, p_vmspace,
	// p_sigacts, p_flag. Offset estable: 40 a les capçaleres recents.
	pid = binary.LittleEndian.Uint32(p[40:44])
	// p_comm: 16 bytes. Offset habitual 243 o 163; es busca "Claude" al bloc.
	for _, off := range []int{163, 227, 243, 251} {
		if off+maxComLen <= len(p) {
			c := cString(p[off : off+maxComLen])
			if c == "Claude" || c == "claude" {
				return pid, inici, "Claude"
			}
		}
	}
	if bytes.Contains(p, []byte("Claude")) {
		return pid, inici, "Claude"
	}
	return pid, inici, ""
}

func cString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}
