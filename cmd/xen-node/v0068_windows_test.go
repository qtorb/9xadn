//go:build windows && !js

package main

import (
	"os"
	"testing"
)

func TestV0068IconaToggleIActualitzacio(t *testing.T) {
	dades, _, _ := aillaWindows(t)
	if err := os.MkdirAll(dades, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := installaPerUsuariAmb(false, true); err != nil {
		t.Fatal(err)
	}
	if !iconaEscriptoriPresent() {
		t.Fatal("la instal·lació amb la opció per defecte ha de crear la icona")
	}
	if err := aplicaIconaEscriptori(false, true); err != nil {
		t.Fatal(err)
	}
	if iconaEscriptoriPresent() {
		t.Fatal("toggle off")
	}
	if err := aplicaIconaEscriptori(true, true); err != nil {
		t.Fatal(err)
	}
	if !iconaEscriptoriPresent() {
		t.Fatal("toggle on")
	}
	p, _ := camiIconaEscriptori()
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := aplicaIconaEscriptori(true, false); err != nil {
		t.Fatal(err)
	}
	if iconaEscriptoriPresent() {
		t.Fatal("l'actualització no ha de recrear la icona esborrada")
	}
}

func TestV0068DesinstallCancelNoTreaIcona(t *testing.T) {
	aillaWindows(t)
	if err := installaPerUsuariAmb(false, true); err != nil {
		t.Fatal(err)
	}
	// Sense --keep-data/--delete-data i sense diàleg (proves), no s'esborra res.
	t.Setenv("XEN_NODE_SENSE_NAVEGADOR", "1")
	if modeDesinstallacio(nil) != 2 {
		t.Fatal("cancel·lar havia de sortir sense desinstal·lar")
	}
	if !iconaEscriptoriPresent() {
		t.Fatal("cancel·lar no pot treure la icona")
	}
	if !installacioPresent() {
		t.Fatal("cancel·lar no pot treure la instal·lació")
	}
}

func TestV0068NoEsborraDreceraAliena(t *testing.T) {
	aillaWindows(t)
	if err := installaPerUsuariAmb(false, true); err != nil {
		t.Fatal(err)
	}
	desk, _ := carpetaEscriptori()
	alie := desk + `\Altre.lnk`
	if err := creaDrecera(alie, os.Getenv("WINDIR")+`\System32\notepad.exe`, os.Getenv("WINDIR")); err != nil {
		t.Fatal(err)
	}
	if err := treuIconaEscriptori(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(alie); err != nil {
		t.Fatal("la drecera aliena s'havia de quedar")
	}
	_ = os.Remove(alie)
}
