//go:build linux && !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxDesktopComentaris(t *testing.T) {
	aillaEscriptori(t)
	text := textDesktop("/tmp/xen-node", "/tmp/9xadn.svg")
	for _, cal := range []string{
		"Comment=Digital organisms that give the AIs you already use your rules and memory, under your control.",
		"Comment[ca]=Organismes digitals que donen a les IA que ja fas servir les teves regles i memòria, sota el teu control.",
		"Comment[es]=Organismos digitales que dan a las IA que ya usas tus reglas y memoria, bajo tu control.",
		"Name=9xADN",
	} {
		if !strings.Contains(text, cal) {
			t.Errorf("desktop sense %s", cal)
		}
	}
	if strings.Contains(text, "Controla els teus assistents") {
		t.Fatal("el comentari antic no pot quedar")
	}
}

func TestLinuxMenuSiDebNoHiEs(t *testing.T) {
	aillaEscriptori(t)
	if desktopSistemaPresent() {
		t.Skip("aquest entorn ja té el .desktop del sistema")
	}
	if err := asseguraMenuLinux(); err != nil {
		t.Fatal(err)
	}
	p, err := camiMenuLinux()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Comment[ca]=") {
		t.Fatalf("menu sense Comment[ca]: %s", raw)
	}
	desk, _ := camiIconaEscriptori()
	if err := creaIconaEscriptori(); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(desk)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&0o111 == 0 {
		t.Fatal("la icona de l'escriptori ha de ser executable")
	}
}

func TestLinuxNoDuplicaMenuSiJaHiEs(t *testing.T) {
	aillaEscriptori(t)
	p, _ := camiMenuLinux()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("[Desktop Entry]\nName=9xADN\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := asseguraMenuLinux(); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p)
	if string(raw) != "[Desktop Entry]\nName=9xADN\n" {
		t.Fatal("no s'ha de reescriure un menú que ja hi és")
	}
}

func TestLinuxNoTocaFitxerAlieNiEnllac(t *testing.T) {
	_, desk := aillaEscriptori(t)
	usuari := filepath.Join(desk, "9xADN.desktop")
	orig := "[Desktop Entry]\nType=Application\nName=9xADN notes\nExec=/usr/bin/gedit\n"
	if err := os.WriteFile(usuari, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := creaIconaEscriptori(); err == nil {
		t.Fatal("no s'ha de sobreescriure un fitxer que no és nostre")
	}
	if err := treuIconaEscriptori(); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(usuari); string(raw) != orig {
		t.Fatal("el fitxer de l'usuari ha canviat")
	}
	if modeDesinstallacio([]string{"--keep-data"}) != 0 {
		t.Fatal("uninstall")
	}
	if raw, _ := os.ReadFile(usuari); string(raw) != orig {
		t.Fatal("la desinstal·lació ha esborrat un fitxer de l'usuari")
	}
	if err := os.Remove(usuari); err != nil {
		t.Fatal(err)
	}
	fora := filepath.Join(t.TempDir(), "fora.txt")
	contingut := "[Desktop Entry]\nName=9xADN\nComment=" + comentariDesktopEN + "\nExec=/x/xen-node\n"
	if err := os.WriteFile(fora, []byte(contingut), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fora, usuari); err != nil {
		t.Fatal(err)
	}
	_ = creaIconaEscriptori()
	_ = treuIconaEscriptori()
	if raw, _ := os.ReadFile(fora); string(raw) != contingut {
		t.Fatal("s'ha escrit a través d'un enllaç simbòlic")
	}
	if fi, err := os.Lstat(usuari); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("l'enllaç simbòlic de l'usuari s'havia de quedar")
	}
}

func TestLinuxExecEscapat(t *testing.T) {
	casos := map[string]string{
		"/usr/bin/xen-node":   "/usr/bin/xen-node",
		"/home/a b/xen-node":  "\"/home/a b/xen-node\"",
		"/home/a$b/xen-node":  "\"/home/a\\\\$b/xen-node\"",
		"/home/a\"b/xen-node": "\"/home/a\\\\\"b/xen-node\"",
		"/home/a%b/xen-node":  "/home/a%%b/xen-node",
	}
	for in, out := range casos {
		if got := citaExecDesktop(in); got != out {
			t.Errorf("citaExecDesktop(%q) = %q, volgut %q", in, got, out)
		}
	}
}

func TestLinuxInstallDesktopExecEscapat(t *testing.T) {
	script, err := filepath.Abs(filepath.Join("..", "..", "packaging", "linux", "install-desktop.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Fatal(err)
	}
	pkg := t.TempDir()
	b, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "install-desktop.sh"), b, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "xen-node"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "9xadn.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, nom := range []string{"plain", "a b", "a\"b", "a$b", "a`b", "a\\b", "a%b"} {
		home := filepath.Join(t.TempDir(), "home-"+nom)
		if err := os.MkdirAll(home, 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("sh", filepath.Join(pkg, "install-desktop.sh"), "--sense-obrir")
		cmd.Env = append(os.Environ(), "HOME="+home)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("install-desktop.sh HOME=%q: %v\n%s", home, err, out)
		}
		desktop := filepath.Join(home, ".local", "share", "applications", "9xadn.desktop")
		raw, err := os.ReadFile(desktop)
		if err != nil {
			t.Fatal(err)
		}
		var execLinia string
		for _, linia := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(linia, "Exec=") {
				execLinia = strings.TrimPrefix(linia, "Exec=")
			}
		}
		volgut := citaExecDesktop(filepath.Join(home, ".local", "bin", "xen-node"))
		if execLinia != volgut {
			t.Errorf("HOME %q: Exec=%q, volgut %q", nom, execLinia, volgut)
		}
	}
}
