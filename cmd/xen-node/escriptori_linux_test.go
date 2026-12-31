//go:build linux && !js

package main

import (
	"os"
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
