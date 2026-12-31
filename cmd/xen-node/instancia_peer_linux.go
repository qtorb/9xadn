//go:build linux && !js

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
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

func procesDeConfiancaPIDLinux(pid uint32) bool {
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

func procesEscoltaDeConfianca(panellURL string) bool {
	pid := pidEscoltaPanell(panellURL)
	return procesDeConfiancaPIDLinux(pid)
}

func tancaProcesPanellOS(panellURL string) bool {
	pid := pidEscoltaPanell(panellURL)
	if pid == 0 || pid == uint32(os.Getpid()) {
		return false
	}
	if !procesDeConfiancaPIDLinux(pid) {
		return false
	}
	creat := tempsCreacioProces(pid)
	if creat == 0 {
		return false
	}
	id := identitatProces{pid: pid, creat: creat}

	// Primer: senyal de tancament suau (SIGTERM).
	if !procesIdentitatViu(id) || !procesDeConfiancaPIDLinux(pid) {
		return !procesIdentitatViu(id)
	}
	if err := syscall.Kill(int(pid), syscall.SIGTERM); err != nil && err != syscall.ESRCH {
		return false
	}
	fi := time.Now().Add(terminiTancamentSuauOS)
	for time.Now().Before(fi) {
		if !procesIdentitatViu(id) {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !procesIdentitatViu(id) {
		return true
	}

	// Últim recurs després del termini: SIGKILL, re-verificant identitat, usuari i executable.
	if !procesIdentitatViu(id) || !procesDeConfiancaPIDLinux(pid) {
		return !procesIdentitatViu(id)
	}
	if err := syscall.Kill(int(pid), syscall.SIGKILL); err != nil && err != syscall.ESRCH {
		return false
	}
	fiForcat := time.Now().Add(terminiTancamentForcatOS)
	for time.Now().Before(fiForcat) {
		if !procesIdentitatViu(id) {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return !procesIdentitatViu(id)
}

func inodeEscoltaLinux(port int) string {
	volgut := fmtPortHex(port)
	if in := inodeEnTaulaLinux("/proc/net/tcp", volgut, "0100007F", "00000000"); in != "" {
		return in
	}
	return inodeEnTaulaLinux("/proc/net/tcp6", volgut, "00000000000000000000000001000000", "00000000000000000000000000000000")
}

func inodeEnTaulaLinux(fitxer, portHex, loopbackIP, anyIP string) string {
	raw, err := os.ReadFile(fitxer)
	if err != nil {
		return ""
	}
	for i, linia := range strings.Split(string(raw), "\n") {
		if i == 0 {
			continue
		}
		camps := strings.Fields(linia)
		if len(camps) < 10 || camps[3] != "0A" {
			continue
		}
		ip, p, ok := strings.Cut(camps[1], ":")
		if !ok || p != portHex {
			continue
		}
		if ip != loopbackIP && ip != anyIP {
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
	meu := strconv.Itoa(os.Getuid())
	for _, linia := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(linia, "Uid:") {
			continue
		}
		camps := strings.Fields(linia)
		// camps[1] = real UID, camps[2] = effective UID.
		return len(camps) >= 3 && camps[1] == meu && camps[2] == meu
	}
	return false
}
