//go:build darwin && !js

package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func pidEscoltaPanell(panellURL string) uint32 {
	port := portDePanell(panellURL)
	if port == 0 {
		return 0
	}
	out, err := exec.Command("lsof", "-nP", "-a", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN", "-Fpc").Output()
	if err != nil {
		return 0
	}
	pid := 0
	for _, linia := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(linia, "p") {
			pid, _ = strconv.Atoi(strings.TrimPrefix(linia, "p"))
		}
	}
	if pid <= 0 {
		return 0
	}
	return uint32(pid)
}

func tempsCreacioProces(pid uint32) uint64 {
	out, err := exec.Command("ps", "-o", "lstart=", "-p", strconv.FormatUint(uint64(pid), 10)).Output()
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

func procesEscoltaDeConfianca(panellURL string) bool {
	pid := pidEscoltaPanell(panellURL)
	if pid == 0 {
		return false
	}
	uid, err := exec.Command("ps", "-o", "uid=", "-p", strconv.Itoa(int(pid))).Output()
	if err != nil || strings.TrimSpace(string(uid)) != strconv.Itoa(os.Getuid()) {
		return false
	}
	cami, err := exec.Command("ps", "-o", "comm=", "-p", strconv.Itoa(int(pid))).Output()
	if err != nil {
		return false
	}
	return nomExecutable9xADN(strings.TrimSpace(string(cami)))
}
