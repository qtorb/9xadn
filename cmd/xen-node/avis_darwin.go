//go:build darwin && !js

package main

import (
	"os/exec"
	"strings"
)

func mostraAvisNatiu(text string) {
	if senseNavegador() {
		return
	}
	script := "on run argv\ndisplay dialog (item 1 of argv) with title \"9xADN\" buttons {\"OK\"} default button 1 with icon caution\nend run"
	_ = exec.Command("osascript", "-e", script, text).Run()
}

func preguntaTancaInstanciaAntiga(lang string) bool {
	if senseNavegador() {
		return false
	}
	missatge, botoTanca, botoCancella := textInstanciaAntiga(lang)
	script := "on run argv\nset r to display dialog (item 1 of argv) with title \"9xADN\" buttons {item 3 of argv, item 2 of argv} default button (item 2 of argv) cancel button (item 3 of argv) with icon caution\nreturn button returned of r\nend run"
	out, err := exec.Command("osascript", "-e", script, missatge, botoTanca, botoCancella).Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == botoTanca
}
