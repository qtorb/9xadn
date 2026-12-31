//go:build linux && !js

package main

import (
	"os/exec"
)

func mostraAvisNatiu(text string) {
	if senseNavegador() {
		return
	}
	if p, err := exec.LookPath("zenity"); err == nil {
		_ = exec.Command(p, "--warning", "--title=9xADN", "--text="+text).Run()
		return
	}
	if p, err := exec.LookPath("kdialog"); err == nil {
		_ = exec.Command(p, "--title", "9xADN", "--sorry", text).Run()
	}
}

func preguntaTancaInstanciaAntiga(lang string) bool {
	if senseNavegador() {
		return false
	}
	missatge, botoTanca, botoCancella := textInstanciaAntiga(lang)
	if p, err := exec.LookPath("zenity"); err == nil {
		err := exec.Command(p, "--question", "--title=9xADN",
			"--text="+missatge,
			"--ok-label="+botoTanca,
			"--cancel-label="+botoCancella).Run()
		return err == nil
	}
	if p, err := exec.LookPath("kdialog"); err == nil {
		err := exec.Command(p, "--title", "9xADN",
			"--yesno", missatge,
			"--yes-label", botoTanca,
			"--no-label", botoCancella).Run()
		return err == nil
	}
	return false
}
