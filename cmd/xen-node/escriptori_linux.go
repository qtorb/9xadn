//go:build linux && !js

package main

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed recursos/9xadn.svg
var iconaLinuxFS embed.FS

const (
	comentariDesktopEN = "Digital organisms that give the AIs you already use your rules and memory, under your control."
	comentariDesktopCA = "Organismes digitals que donen a les IA que ja fas servir les teves regles i memòria, sota el teu control."
	comentariDesktopES = "Organismos digitales que dan a las IA que ya usas tus reglas y memoria, bajo tu control."
)

func nomFitxerIcona() string { return "9xADN.desktop" }

func carpetaEscriptoriSistema() (string, error) {
	if out, err := exec.Command("xdg-user-dir", "DESKTOP").Output(); err == nil {
		p := strings.TrimSpace(string(out))
		if p != "" && filepath.IsAbs(p) {
			return p, nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Desktop"), nil
}

func carpetaMenuLinux() (string, error) {
	if d := strings.TrimSpace(os.Getenv(envMenuLinux)); d != "" {
		return filepath.Abs(d)
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" && filepath.IsAbs(d) {
		return filepath.Join(d, "applications"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "applications"), nil
}

func desktopSistemaPresent() bool {
	for _, p := range []string{
		"/usr/share/applications/9xadn.desktop",
		"/usr/local/share/applications/9xadn.desktop",
	} {
		if fi, err := os.Lstat(p); err == nil && fi.Mode().IsRegular() {
			return true
		}
	}
	return false
}

func camiMenuLinux() (string, error) {
	dir, err := carpetaMenuLinux()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "9xadn.desktop"), nil
}

func installacioLocalPresent() bool {
	if desktopSistemaPresent() {
		return true
	}
	p, err := camiMenuLinux()
	if err != nil {
		return false
	}
	_, err = os.Lstat(p)
	return err == nil
}

func carpetaInstallacioVisibleLocal() string {
	return executableActual()
}

func calMoureAppMac() bool { return false }

func camiIconaLinux() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" && filepath.IsAbs(d) {
		return filepath.Join(d, "icons", "hicolor", "scalable", "apps", "9xadn.svg"), nil
	}
	return filepath.Join(home, ".local", "share", "icons", "hicolor", "scalable", "apps", "9xadn.svg"), nil
}

func desaIconaLinux() (string, error) {
	p, err := camiIconaLinux()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	raw, err := iconaLinuxFS.ReadFile("recursos/9xadn.svg")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		return "", err
	}
	return p, nil
}

func textDesktop(execPath, icona string) string {
	if execPath == "" {
		execPath = executableActual()
	}
	if strings.ContainsAny(execPath, " \t\"'") {
		execPath = `"` + strings.ReplaceAll(execPath, `"`, `\"`) + `"`
	}
	if icona == "" {
		icona = "9xadn"
	}
	return "[Desktop Entry]\n" +
		"Version=1.0\n" +
		"Type=Application\n" +
		"Name=9xADN\n" +
		"Comment=" + comentariDesktopEN + "\n" +
		"Comment[ca]=" + comentariDesktopCA + "\n" +
		"Comment[es]=" + comentariDesktopES + "\n" +
		"Exec=" + execPath + "\n" +
		"Icon=" + icona + "\n" +
		"Terminal=false\n" +
		"Categories=Utility;\n"
}

func escriuDesktop(cami, execPath, icona string, executable bool) error {
	if err := os.MkdirAll(filepath.Dir(cami), 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if executable {
		mode = 0o755
	}
	return os.WriteFile(cami, []byte(textDesktop(execPath, icona)), mode)
}

func asseguraMenuLinux() error {
	if desktopSistemaPresent() {
		return nil
	}
	p, err := camiMenuLinux()
	if err != nil {
		return err
	}
	if _, err := os.Lstat(p); err == nil {
		return nil
	}
	icona, _ := desaIconaLinux()
	return escriuDesktop(p, executableActual(), icona, false)
}

func creaIconaEscriptori() error {
	if err := asseguraMenuLinux(); err != nil {
		return err
	}
	lnk, err := camiIconaEscriptori()
	if err != nil {
		return err
	}
	if err := asseguraCarpeta(filepath.Dir(lnk)); err != nil {
		return err
	}
	if _, err := os.Lstat(lnk); err == nil && !iconaNostra(lnk) {
		return fmt.Errorf("icona aliena")
	}
	icona, _ := desaIconaLinux()
	if err := escriuDesktop(lnk, executableActual(), icona, true); err != nil {
		return err
	}
	_ = exec.Command("gio", "set", lnk, "metadata::trusted", "true").Run()
	return nil
}

func iconaNostra(p string) bool {
	raw, err := os.ReadFile(p)
	if err != nil {
		return false
	}
	text := string(raw)
	if !strings.Contains(text, "[Desktop Entry]") || !strings.Contains(text, "Name=9xADN") {
		return false
	}
	exe := executableActual()
	if exe != "" && strings.Contains(text, exe) {
		return true
	}
	return strings.Contains(text, "xen-node") || strings.Contains(text, "9xADN")
}

func preparaInstallacioLocal(moure bool) error {
	_ = moure
	return asseguraMenuLinux()
}

func treuInstallacioLocal() {
	if desktopSistemaPresent() {
		return
	}
	if p, err := camiMenuLinux(); err == nil {
		if raw, err := os.ReadFile(p); err == nil && strings.Contains(string(raw), "Name=9xADN") {
			_ = os.Remove(p)
		}
	}
}
