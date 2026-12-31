//go:build linux && !js

package main

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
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

// citaExecDesktop escriu un camí com a un sol argument de la clau Exec.
// Dins de cometes dobles cal escapar \ " ` $ amb una barra invertida, i
// cada barra invertida es dobla un altre cop per l'escapament de cadenes del
// fitxer .desktop. Un % és un codi de camp i s'escriu %%.
func citaExecDesktop(cami string) string {
	cami = strings.ReplaceAll(cami, "%", "%%")
	if cami != "" && !strings.ContainsAny(cami, " \t\n\"'`\\><~|&;$*?#()") {
		return cami
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range cami {
		switch c {
		case '\\':
			b.WriteString(`\\\\`)
		case '`', '$':
			b.WriteString(`\\`)
			b.WriteRune(c)
		case '"':
			b.WriteString(`\\`)
			b.WriteRune(c)
		default:
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func textDesktop(execPath, icona string) string {
	if execPath == "" {
		execPath = executableActual()
	}
	execPath = citaExecDesktop(execPath)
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
	// No segueix un enllaç simbòlic: si algú ha posat un enllaç amb aquest
	// nom, no s'escriu a través seu.
	f, err := os.OpenFile(cami, os.O_WRONLY|os.O_CREATE|os.O_TRUNC|syscall.O_NOFOLLOW, mode)
	if err != nil {
		return err
	}
	_, err = f.Write([]byte(textDesktop(execPath, icona)))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return nil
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
	if fi, err := os.Lstat(lnk); err == nil {
		if !fi.Mode().IsRegular() || !iconaNostra(lnk) {
			return fmt.Errorf("icona aliena")
		}
		// Es treu la nostra i es crea de nou, sense obrir un fitxer existent.
		if err := os.Remove(lnk); err != nil {
			return err
		}
	}
	icona, _ := desaIconaLinux()
	if err := escriuDesktop(lnk, executableActual(), icona, true); err != nil {
		return err
	}
	_ = exec.Command("gio", "set", lnk, "metadata::trusted", "true").Run()
	return nil
}

// iconaNostra només accepta un fitxer regular que hagi escrit 9xADN: el
// mateix contingut que genera textDesktop, amb el nostre comentari i un
// Exec que apunta a un executable 9xADN. Un fitxer de l'usuari amb el
// mateix nom, o un enllaç simbòlic, no es toca.
func iconaNostra(p string) bool {
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 64<<10 {
		return false
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return false
	}
	return desktopNostre(string(raw))
}

func desktopNostre(text string) bool {
	if !strings.HasPrefix(text, "[Desktop Entry]\n") || !strings.Contains(text, "\nName=9xADN\n") {
		return false
	}
	if !strings.Contains(text, "\nComment="+comentariDesktopEN+"\n") {
		return false
	}
	exec := ""
	for _, linia := range strings.Split(text, "\n") {
		if strings.HasPrefix(linia, "Exec=") {
			exec = strings.TrimPrefix(linia, "Exec=")
			break
		}
	}
	if exec == "" {
		return false
	}
	cami := exec
	if strings.HasPrefix(cami, "\"") && strings.HasSuffix(cami, "\"") && len(cami) >= 2 {
		cami = cami[1 : len(cami)-1]
	}
	base := filepath.Base(cami)
	return base == "xen-node" || base == "9xADN" || base == "9xadn" || mateixCamiIcona(cami, executableActual())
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
		fi, err := os.Lstat(p)
		if err != nil || !fi.Mode().IsRegular() {
			return
		}
		if raw, err := os.ReadFile(p); err == nil && desktopNostre(string(raw)) {
			_ = os.Remove(p)
		}
	}
}
