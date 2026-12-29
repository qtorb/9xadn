//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// Posa al camí una DACL que dona accés a tothom, com una carpeta compartida.
func fesCompartida(t *testing.T, cami string, dir bool) {
	t.Helper()
	flags := ""
	if dir {
		flags = "OICI"
	}
	sd, err := windows.SecurityDescriptorFromString("D:(A;" + flags + ";FA;;;WD)")
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetNamedSecurityInfo(cami, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.UNPROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		t.Fatal(err)
	}
}

func comprovaPrivat(t *testing.T, cami string) {
	t.Helper()
	ok, sddl, err := nomesUsuariActual(cami)
	if err != nil {
		t.Fatalf("%s: %v", cami, err)
	}
	if !ok {
		t.Fatalf("%s no és només de l'usuari actual: %s", cami, sddl)
	}
}

func TestV0066WindowsACLCarpetaCompartida(t *testing.T) {
	arrel := filepath.Join(t.TempDir(), "compartida")
	if err := os.MkdirAll(arrel, 0o700); err != nil {
		t.Fatal(err)
	}
	fesCompartida(t, arrel, true)
	t.Setenv(envDadesApp, filepath.Join(arrel, "9xADN"))
	dades, err := carpetaDadesApp()
	if err != nil {
		t.Fatal(err)
	}
	d, err := preparaApp(dades)
	if err != nil {
		t.Fatal(err)
	}
	n, err := obreNode(d.casa, "", os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	if err := escriuPrivat(n.casa, "prova-privada.json", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if err := escriuAtomicPrivat(filepath.Join(n.casa, "replica", "prova.json"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
	// Fitxer antic amb l'ACL heretada de la carpeta compartida.
	vell := filepath.Join(n.casa, "antic.json")
	if err := os.WriteFile(vell, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if ok, _, _ := nomesUsuariActual(vell); ok {
		t.Fatalf("el fitxer antic ja era privat abans de la restricció; la prova no és vàlida")
	}
	restringeixArbrePrivat(d.arrel)
	for _, p := range []string{d.arrel, d.casa, d.bustia, filepath.Join(n.casa, "prova-privada.json"),
		filepath.Join(n.casa, "replica"), filepath.Join(n.casa, "replica", "prova.json"), vell, filepath.Join(n.casa, fitxerNode)} {
		comprovaPrivat(t, p)
	}
}
