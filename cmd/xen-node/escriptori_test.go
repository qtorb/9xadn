//go:build !js

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func aillaEscriptori(t *testing.T) (dades, desk string) {
	t.Helper()
	arrel := t.TempDir()
	dades = filepath.Join(arrel, "dades")
	desk = filepath.Join(arrel, "Desktop")
	menu := filepath.Join(arrel, "menu")
	apps := filepath.Join(arrel, "Applications")
	for _, p := range []string{dades, desk, menu, apps, filepath.Join(arrel, "casa")} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XEN_NODE_DADES", dades)
	t.Setenv("XEN_NODE_ESCRIPTORI", desk)
	t.Setenv("XEN_NODE_MENU", menu)
	t.Setenv("XEN_NODE_APPS", apps)
	t.Setenv("HOME", arrel)
	t.Setenv("XDG_DATA_HOME", filepath.Join(arrel, "share"))
	t.Cleanup(func() {
		_ = treuIconaEscriptori()
		treuInstallacioLocal()
	})
	return dades, desk
}

func TestCamiIconaEscriptori(t *testing.T) {
	_, desk := aillaEscriptori(t)
	p, err := camiIconaEscriptori()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(p) != desk {
		t.Fatalf("cami %s, volgut dins %s", p, desk)
	}
	if filepath.Base(p) != nomFitxerIcona() {
		t.Fatalf("nom %s", filepath.Base(p))
	}
}

func TestIconaEscriptoriCreaITrea(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows es prova amb la instal·lació real")
	}
	aillaEscriptori(t)
	if err := aplicaIconaEscriptori(true, true); err != nil {
		t.Fatal(err)
	}
	if !iconaEscriptoriPresent() {
		t.Fatal("la icona havia de ser a l'escriptori")
	}
	p, _ := camiIconaEscriptori()
	if !iconaNostra(p) {
		t.Fatal("la icona ha de ser la nostra")
	}
	if err := aplicaIconaEscriptori(true, true); err != nil {
		t.Fatal(err)
	}
	ents, _ := os.ReadDir(filepath.Dir(p))
	n := 0
	for _, e := range ents {
		if e.Name() == nomFitxerIcona() || e.Name() == "9xADN.desktop" || e.Name() == "9xADN" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("no s'ha de duplicar la icona: %d", n)
	}
	if err := aplicaIconaEscriptori(false, true); err != nil {
		t.Fatal(err)
	}
	if iconaEscriptoriPresent() {
		t.Fatal("la icona havia de marxar")
	}
}

func TestActualitzacioNoRecreaIconaEsborrada(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows es prova amb la instal·lació real")
	}
	aillaEscriptori(t)
	if err := aplicaIconaEscriptori(true, true); err != nil {
		t.Fatal(err)
	}
	p, _ := camiIconaEscriptori()
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := aplicaIconaEscriptori(true, false); err != nil {
		t.Fatal(err)
	}
	if iconaEscriptoriPresent() {
		t.Fatal("una actualització no ha de recrear una icona esborrada")
	}
	if err := aplicaIconaEscriptori(true, true); err != nil {
		t.Fatal(err)
	}
	if !iconaEscriptoriPresent() {
		t.Fatal("tornar a instal·lar amb la tria activa ha de recrear la icona")
	}
}

func TestDesinstallacioTreaNomesIconaNostra(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows es prova amb la instal·lació real")
	}
	_, desk := aillaEscriptori(t)
	alie := filepath.Join(desk, "Altre.desktop")
	if runtime.GOOS == "darwin" {
		alie = filepath.Join(desk, "Altre")
	}
	if err := os.WriteFile(alie, []byte("no-9xadn"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := aplicaIconaEscriptori(true, true); err != nil {
		t.Fatal(err)
	}
	if modeDesinstallacio([]string{"--keep-data"}) != 0 {
		t.Fatal("uninstall keep")
	}
	if iconaEscriptoriPresent() {
		t.Fatal("la icona nostra havia de marxar")
	}
	if _, err := os.Lstat(alie); err != nil {
		t.Fatal("no s'ha d'esborrar una icona aliena")
	}
}

func TestInstallacioAPILinuxODarwin(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("només macOS i Linux")
	}
	dades, _ := aillaEscriptori(t)
	o := nouEntornOrg(t)
	_ = dades
	code, body := o.get("/api/windows")
	if code != 200 || !stringsContainsAll(body, `"mostrar_benvinguda":true`, `"icona_volguda":true`) {
		t.Fatalf("vista inicial: %d %s", code, body)
	}
	code, body = o.post("/api/installacio", `{"icona_escriptori":true,"moure_app":false}`)
	if code != 200 {
		t.Fatalf("installacio: %d %s", code, body)
	}
	if !iconaEscriptoriPresent() {
		t.Fatal("després de continuar, la icona havia de ser a l'escriptori")
	}
	code, body = o.post("/api/installacio/icona", `{"activa":false}`)
	if code != 200 {
		t.Fatalf("toggle off: %d %s", code, body)
	}
	if iconaEscriptoriPresent() {
		t.Fatal("el toggle havia de treure la icona")
	}
	code, body = o.post("/api/installacio/icona", `{"activa":true}`)
	if code != 200 {
		t.Fatalf("toggle on: %d %s", code, body)
	}
	if !iconaEscriptoriPresent() {
		t.Fatal("el toggle havia de tornar a posar la icona")
	}
}

func stringsContainsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
