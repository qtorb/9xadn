//go:build darwin && !js

package main

import (
	"os"
	"os/exec"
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
	out, err := exec.Command("lsof", "-nP", "-a", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN", "-Fpn").Output()
	if err != nil {
		return 0
	}
	var cand int
	for _, linia := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(linia, "p") {
			cand, _ = strconv.Atoi(strings.TrimPrefix(linia, "p"))
			continue
		}
		if strings.HasPrefix(linia, "n") && cand > 0 {
			addr := strings.TrimPrefix(linia, "n")
			if strings.HasPrefix(addr, "127.0.0.1:") || strings.HasPrefix(addr, "[::1]:") ||
				strings.HasPrefix(addr, "localhost:") || strings.HasPrefix(addr, "*:") {
				return uint32(cand)
			}
		}
	}
	return 0
}

func tempsCreacioProces(pid uint32) uint64 {
	cmd := exec.Command("ps", "-o", "lstart=", "-p", strconv.FormatUint(uint64(pid), 10))
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	s := strings.TrimSpace(string(out))
	if s == "" {
		return 0
	}
	t, err := time.ParseInLocation("Mon Jan _2 15:04:05 2006", s, time.Local)
	if err != nil {
		return 0
	}
	return uint64(t.Unix())
}

func mateixUsuariDarwin(pid uint32) bool {
	out, err := exec.Command("ps", "-o", "uid=,ruid=", "-p", strconv.FormatUint(uint64(pid), 10)).Output()
	if err != nil {
		return false
	}
	camps := strings.Fields(string(out))
	meu := strconv.Itoa(os.Getuid())
	return len(camps) >= 2 && camps[0] == meu && camps[1] == meu
}

func procesDeConfiancaPIDDarwin(pid uint32) bool {
	if pid == 0 {
		return false
	}
	if !mateixUsuariDarwin(pid) {
		return false
	}
	cami, err := exec.Command("ps", "-o", "comm=", "-p", strconv.FormatUint(uint64(pid), 10)).Output()
	if err != nil {
		return false
	}
	return nomExecutable9xADN(strings.TrimSpace(string(cami)))
}

func procesEscoltaDeConfianca(panellURL string) bool {
	pid := pidEscoltaPanell(panellURL)
	return procesDeConfiancaPIDDarwin(pid)
}

func tancaProcesPanellOS(panellURL string) bool {
	pid := pidEscoltaPanell(panellURL)
	if pid == 0 || pid == uint32(os.Getpid()) {
		return false
	}
	if !procesDeConfiancaPIDDarwin(pid) {
		return false
	}
	creat := tempsCreacioProces(pid)
	if creat == 0 {
		return false
	}
	id := identitatProces{pid: pid, creat: creat}

	// Primer: senyal de tancament suau (SIGTERM).
	if !procesIdentitatViu(id) || !procesDeConfiancaPIDDarwin(pid) {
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
	if !procesIdentitatViu(id) || !procesDeConfiancaPIDDarwin(pid) {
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
