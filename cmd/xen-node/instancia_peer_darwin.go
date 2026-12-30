//go:build darwin && !js

package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func procesEscoltaDeConfianca(panellURL string) bool {
	port := portDePanell(panellURL)
	if port == 0 {
		return false
	}
	out, err := exec.Command("lsof", "-nP", "-a", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN", "-Fpc").Output()
	if err != nil {
		return false
	}
	pid := 0
	for _, linia := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(linia, "p") {
			pid, _ = strconv.Atoi(strings.TrimPrefix(linia, "p"))
		}
	}
	if pid == 0 {
		return false
	}
	uid, err := exec.Command("ps", "-o", "uid=", "-p", strconv.Itoa(pid)).Output()
	if err != nil || strings.TrimSpace(string(uid)) != strconv.Itoa(os.Getuid()) {
		return false
	}
	cami, err := exec.Command("ps", "-o", "comm=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return false
	}
	return nomExecutable9xADN(strings.TrimSpace(string(cami)))
}
