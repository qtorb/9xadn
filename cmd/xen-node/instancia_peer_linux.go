//go:build linux && !js

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func pidEscoltaPanell(panellURL string) uint32 {
	port := portDePanell(panellURL)
	if port == 0 {
		return 0
	}
	inode := inodeEscoltaLinux(port)
	if inode == "" {
		return 0
	}
	pid := pidAmbInode(inode)
	if pid <= 0 {
		return 0
	}
	return uint32(pid)
}

func tempsCreacioProces(pid uint32) uint64 {
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.FormatUint(uint64(pid), 10), "stat"))
	if err != nil {
		return 0
	}
	// El nom del procés pot contenir espais i parèntesis: el camp 22
	// (starttime) es compta després de l'últim ')'.
	s := string(raw)
	i := strings.LastIndex(s, ")")
	if i < 0 || i+2 >= len(s) {
		return 0
	}
	camps := strings.Fields(s[i+2:])
	if len(camps) < 20 {
		return 0
	}
	// Un zombie ja ha sortit: el pare encara no l'ha recollit.
	if camps[0] == "Z" {
		return 0
	}
	n, err := strconv.ParseUint(camps[19], 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func procesEscoltaDeConfianca(panellURL string) bool {
	pid := pidEscoltaPanell(panellURL)
	if pid == 0 {
		return false
	}
	if !mateixUsuariLinux(int(pid)) {
		return false
	}
	cami, err := os.Readlink(filepath.Join("/proc", strconv.Itoa(int(pid)), "exe"))
	if err != nil {
		return false
	}
	return nomExecutable9xADN(cami)
}

func inodeEscoltaLinux(port int) string {
	raw, err := os.ReadFile("/proc/net/tcp")
	if err != nil {
		return ""
	}
	volgut := fmtPortHex(port)
	for i, linia := range strings.Split(string(raw), "\n") {
		if i == 0 {
			continue
		}
		camps := strings.Fields(linia)
		if len(camps) < 10 || camps[3] != "0A" {
			continue
		}
		ip, p, ok := strings.Cut(camps[1], ":")
		if !ok || p != volgut {
			continue
		}
		// 0100007F = 127.0.0.1, 00000000 = qualsevol adreça local.
		if ip != "0100007F" && ip != "00000000" {
			continue
		}
		return camps[9]
	}
	return ""
}

func pidAmbInode(inode string) int {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		fds, err := os.ReadDir(filepath.Join("/proc", e.Name(), "fd"))
		if err != nil {
			continue
		}
		for _, fd := range fds {
			dest, err := os.Readlink(filepath.Join("/proc", e.Name(), "fd", fd.Name()))
			if err == nil && dest == "socket:["+inode+"]" {
				return pid
			}
		}
	}
	return 0
}

func mateixUsuariLinux(pid int) bool {
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "status"))
	if err != nil {
		return false
	}
	for _, linia := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(linia, "Uid:") {
			continue
		}
		camps := strings.Fields(linia)
		return len(camps) >= 2 && camps[1] == strconv.Itoa(os.Getuid())
	}
	return false
}
