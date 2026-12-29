//go:build windows && !js

package main

import (
	"encoding/binary"
	"net"
	"syscall"
	"unsafe"
)

func llistaProcessosOS() ([]procesViu, bool) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	snap, _, _ := kernel32.NewProc("CreateToolhelp32Snapshot").Call(th32csSnapProcess, 0)
	if snap == 0 || snap == uintptr(syscall.InvalidHandle) {
		return nil, true
	}
	defer kernel32.NewProc("CloseHandle").Call(snap)

	var pe processEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	ok, _, _ := kernel32.NewProc("Process32FirstW").Call(snap, uintptr(unsafe.Pointer(&pe)))
	parcial := false
	var out []procesViu
	for ok != 0 {
		nom := syscall.UTF16ToString(pe.ExeFile[:])
		pid := int(pe.ProcessID)
		cami := camiProcesWindows(kernel32, pid)
		if cami == "" && procesRellevantCobertura(nom, "") {
			parcial = true
		}
		out = append(out, procesViu{PID: pid, PPID: int(pe.ParentProcessID), Nom: nom, Cami: cami})
		pe.Size = uint32(unsafe.Sizeof(pe))
		ok, _, _ = kernel32.NewProc("Process32NextW").Call(snap, uintptr(unsafe.Pointer(&pe)))
	}
	return out, parcial
}

func camiProcesWindows(kernel32 *syscall.LazyDLL, pid int) string {
	const processQueryLimited = 0x1000
	h, _, _ := kernel32.NewProc("OpenProcess").Call(processQueryLimited, 0, uintptr(pid))
	if h == 0 {
		return ""
	}
	defer kernel32.NewProc("CloseHandle").Call(h)
	var buf [32768]uint16
	n := uint32(len(buf))
	r, _, _ := kernel32.NewProc("QueryFullProcessImageNameW").Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func llistaSocketsEscoltaOS() ([]socketLocal, bool) {
	tcp4, p1 := taulaTCPWindows(false, true)
	tcp6, p2 := taulaTCPWindows(true, true)
	udp4, p3 := taulaUDPWindows(false)
	udp6, p4 := taulaUDPWindows(true)
	out := append(append(append(tcp4, tcp6...), udp4...), udp6...)
	ompleProcessosWindows(out)
	return out, p1 || p2 || p3 || p4
}

func llistaConnexionsOS() ([]socketLocal, bool) {
	tcp4, p1 := taulaTCPWindows(false, false)
	tcp6, p2 := taulaTCPWindows(true, false)
	out := append(tcp4, tcp6...)
	ompleProcessosWindows(out)
	return out, p1 || p2
}

func ompleProcessosWindows(socks []socketLocal) {
	procs, _ := llistaProcessosOS()
	idx := map[int]procesViu{}
	for _, p := range procs {
		idx[p.PID] = p
	}
	for i := range socks {
		if p, ok := idx[socks[i].PID]; ok {
			socks[i].Proces = p.Nom
			socks[i].Cami = p.Cami
		}
	}
}

const (
	afInet              = 2
	afInet6             = 23
	tcpTableOwnerPidAll = 5
	udpTableOwnerPid    = 1
	tcpStateListen      = 2
	tcpStateEstablished = 5
)

func taulaTCPWindows(ipv6, escolta bool) ([]socketLocal, bool) {
	iphlpapi := syscall.NewLazyDLL("iphlpapi.dll")
	proc := iphlpapi.NewProc("GetExtendedTcpTable")
	fam := uintptr(afInet)
	if ipv6 {
		fam = uintptr(afInet6)
	}
	var mida uint32
	_, _, _ = proc.Call(0, uintptr(unsafe.Pointer(&mida)), 0, fam, tcpTableOwnerPidAll, 0)
	if mida == 0 {
		return nil, true
	}
	buf := make([]byte, mida)
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&mida)), 0, fam, tcpTableOwnerPidAll, 0)
	if r != 0 {
		return nil, true
	}
	n := binary.LittleEndian.Uint32(buf[:4])
	var out []socketLocal
	off := 4
	for i := uint32(0); i < n; i++ {
		if ipv6 {
			if off+56 > len(buf) {
				break
			}
			estat := binary.LittleEndian.Uint32(buf[off+48 : off+52])
			if escolta && estat != tcpStateListen {
				off += 56
				continue
			}
			if !escolta && estat != tcpStateEstablished {
				off += 56
				continue
			}
			lip := net.IP(append([]byte{}, buf[off:off+16]...)).String()
			lport := int(binary.BigEndian.Uint16(buf[off+20 : off+22]))
			rip := net.IP(append([]byte{}, buf[off+24:off+40]...)).String()
			rport := int(binary.BigEndian.Uint16(buf[off+44 : off+46]))
			pid := int(binary.LittleEndian.Uint32(buf[off+52 : off+56]))
			s := socketLocal{Proto: "tcp6", PID: pid}
			if escolta {
				s.Adreca, s.Port = lip, lport
				s.Loopback = esLoopbackAdreca(lip)
				s.Exposat = esExposatAdreca(lip)
			} else {
				s.Adreca, s.Port = rip, rport
				s.Loopback = esLoopbackAdreca(rip)
			}
			out = append(out, s)
			off += 56
			continue
		}
		if off+24 > len(buf) {
			break
		}
		estat := binary.LittleEndian.Uint32(buf[off : off+4])
		if escolta && estat != tcpStateListen {
			off += 24
			continue
		}
		if !escolta && estat != tcpStateEstablished {
			off += 24
			continue
		}
		lip := ipv4DeUint(binary.LittleEndian.Uint32(buf[off+4 : off+8]))
		lport := int(binary.BigEndian.Uint16(buf[off+8 : off+10]))
		rip := ipv4DeUint(binary.LittleEndian.Uint32(buf[off+12 : off+16]))
		rport := int(binary.BigEndian.Uint16(buf[off+16 : off+18]))
		pid := int(binary.LittleEndian.Uint32(buf[off+20 : off+24]))
		s := socketLocal{Proto: "tcp", PID: pid}
		if escolta {
			s.Adreca, s.Port = lip, lport
			s.Loopback = esLoopbackAdreca(lip)
			s.Exposat = esExposatAdreca(lip)
		} else {
			s.Adreca, s.Port = rip, rport
			s.Loopback = esLoopbackAdreca(rip)
		}
		out = append(out, s)
		off += 24
	}
	return out, false
}

func taulaUDPWindows(ipv6 bool) ([]socketLocal, bool) {
	iphlpapi := syscall.NewLazyDLL("iphlpapi.dll")
	proc := iphlpapi.NewProc("GetExtendedUdpTable")
	fam := uintptr(afInet)
	if ipv6 {
		fam = uintptr(afInet6)
	}
	var mida uint32
	_, _, _ = proc.Call(0, uintptr(unsafe.Pointer(&mida)), 0, fam, udpTableOwnerPid, 0)
	if mida == 0 {
		return nil, true
	}
	buf := make([]byte, mida)
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&mida)), 0, fam, udpTableOwnerPid, 0)
	if r != 0 {
		return nil, true
	}
	n := binary.LittleEndian.Uint32(buf[:4])
	var out []socketLocal
	off := 4
	for i := uint32(0); i < n; i++ {
		if ipv6 {
			if off+28 > len(buf) {
				break
			}
			lip := net.IP(append([]byte{}, buf[off:off+16]...)).String()
			lport := int(binary.BigEndian.Uint16(buf[off+20 : off+22]))
			pid := int(binary.LittleEndian.Uint32(buf[off+24 : off+28]))
			out = append(out, socketLocal{Proto: "udp6", Adreca: lip, Port: lport, PID: pid, Loopback: esLoopbackAdreca(lip), Exposat: esExposatAdreca(lip)})
			off += 28
			continue
		}
		if off+12 > len(buf) {
			break
		}
		lip := ipv4DeUint(binary.LittleEndian.Uint32(buf[off : off+4]))
		lport := int(binary.BigEndian.Uint16(buf[off+4 : off+6]))
		pid := int(binary.LittleEndian.Uint32(buf[off+8 : off+12]))
		out = append(out, socketLocal{Proto: "udp", Adreca: lip, Port: lport, PID: pid, Loopback: esLoopbackAdreca(lip), Exposat: esExposatAdreca(lip)})
		off += 12
	}
	return out, false
}

func ipv4DeUint(v uint32) string {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, v)
	return net.IP(b).String()
}
