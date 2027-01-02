//go:build windows && !js

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func escriu(t *testing.T, p, contingut string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(contingut), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCopiaMCPPaquetRefrescaIEsIdentica(t *testing.T) {
	base := t.TempDir()
	origen := filepath.Join(base, "9xADN.exe")
	escriu(t, origen, "versio 1")
	dir := filepath.Join(base, "dades", "bin")

	cami, err := actualitzaCopiaMCP(origen, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !mateixCamiBinari(cami, filepath.Join(dir, "xen-node.exe")) {
		t.Fatalf("camí %s", cami)
	}
	if b, _ := os.ReadFile(cami); string(b) != "versio 1" {
		t.Fatalf("contingut %q", b)
	}
	if ok, err := daclProtegidaNomesUsuari(dir); err != nil || !ok {
		t.Fatalf("la carpeta bin no és només de l'usuari: %v", err)
	}
	fi1, _ := os.Stat(cami)

	// Mateix hash: no es torna a escriure.
	cami2, err := actualitzaCopiaMCP(origen, dir)
	if err != nil || !mateixCamiBinari(cami, cami2) {
		t.Fatalf("segona còpia: %s %v", cami2, err)
	}
	fi2, _ := os.Stat(cami)
	if !fi1.ModTime().Equal(fi2.ModTime()) {
		t.Fatal("s'ha reescrit una còpia idèntica")
	}

	// Actualització: l'origen canvia i la còpia es refresca.
	escriu(t, origen, "versio 2 mes llarga")
	if _, err := actualitzaCopiaMCP(origen, dir); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(cami); string(b) != "versio 2 mes llarga" {
		t.Fatalf("no s'ha refrescat: %q", b)
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 1 {
		t.Fatalf("queden fitxers sobrants: %d", len(ents))
	}
}

// Un procés MCP en marxa bloqueja xen-node.exe: la còpia nova es desa al
// costat i és la que reben els clients. Quan el bloqueig marxa, es torna al
// nom estable.
func TestCopiaMCPPaquetBloquejadaDesaAlCostat(t *testing.T) {
	base := t.TempDir()
	origen := filepath.Join(base, "9xADN.exe")
	escriu(t, origen, "versio 1")
	dir := filepath.Join(base, "dades", "bin")
	desti, err := actualitzaCopiaMCP(origen, dir)
	if err != nil {
		t.Fatal(err)
	}
	nom, _ := windows.UTF16PtrFromString(desti)
	h, err := windows.CreateFile(nom, windows.GENERIC_READ|windows.GENERIC_EXECUTE, windows.FILE_SHARE_READ,
		nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	escriu(t, origen, "versio 2")
	cami, err := actualitzaCopiaMCP(origen, dir)
	if err != nil {
		windows.CloseHandle(h)
		t.Fatal(err)
	}
	if mateixCamiBinari(cami, desti) || !esNomCopiaMCP(filepath.Base(cami)) {
		windows.CloseHandle(h)
		t.Fatalf("s'esperava una còpia al costat, hi ha %s", cami)
	}
	if b, _ := os.ReadFile(cami); string(b) != "versio 2" {
		windows.CloseHandle(h)
		t.Fatalf("contingut al costat %q", b)
	}
	if b, _ := os.ReadFile(desti); string(b) != "versio 1" {
		windows.CloseHandle(h)
		t.Fatalf("el fitxer bloquejat ha canviat: %q", b)
	}
	windows.CloseHandle(h)

	cami, err = actualitzaCopiaMCP(origen, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !mateixCamiBinari(cami, desti) {
		t.Fatalf("després del bloqueig s'esperava %s, hi ha %s", desti, cami)
	}
	if b, _ := os.ReadFile(desti); string(b) != "versio 2" {
		t.Fatalf("no s'ha refrescat: %q", b)
	}
	if _, err := os.Lstat(filepath.Join(dir, filepath.Base(cami))); err == nil && !mateixCamiBinari(cami, desti) {
		t.Fatal("la còpia al costat no s'ha netejat")
	}
}

func TestOrigenCopiaValid(t *testing.T) {
	base := t.TempDir()
	inst := filepath.Join(base, "paquet")
	if err := os.MkdirAll(filepath.Join(inst, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	bo := filepath.Join(inst, "9xADN.exe")
	escriu(t, bo, "x")
	sub := filepath.Join(inst, "sub", "9xADN.exe")
	escriu(t, sub, "x")
	altre := filepath.Join(inst, "altre.exe")
	escriu(t, altre, "x")
	fora := filepath.Join(base, "9xADN.exe")
	escriu(t, fora, "x")
	casos := []struct {
		exe, inst string
		vol       bool
	}{
		{bo, inst, true},
		{strings.ToUpper(bo), inst, true},
		{sub, inst, false},
		{altre, inst, false},
		{fora, inst, false},
		{bo, "", false},
		{"", inst, false},
		{filepath.Join(inst, "no-hi-es", "..", "9xADN.exe"), inst, true},
	}
	for _, c := range casos {
		if got := origenCopiaValid(c.exe, c.inst); got != c.vol {
			t.Errorf("%q dins %q: %v, volia %v", c.exe, c.inst, got, c.vol)
		}
	}
}

func TestEsNomCopiaMCP(t *testing.T) {
	for n, vol := range map[string]bool{
		"xen-node.exe":                  true,
		"XEN-NODE.EXE":                  true,
		"xen-node-0123456789abcdef.exe": true,
		"xen-node-0123456789abcde.exe":  false,
		"xen-node-0123456789abcdeg.exe": false,
		"xen-node-prova.exe":            false,
		"9xADN.exe":                     false,
	} {
		if got := esNomCopiaMCP(n); got != vol {
			t.Errorf("%s: %v", n, got)
		}
	}
}

// Fora d'un paquet no es fa cap còpia i el camí MCP no canvia.
func TestCopiaMCPNoEmpaquetat(t *testing.T) {
	preparaCopiaMCPPaquet(nil)
	if camiCopiaMCPPaquet() != "" {
		t.Fatal("fora d'un paquet no hi ha d'haver còpia MCP")
	}
}

func TestCopiaMCPActualitzaInstalladaSiExisteix(t *testing.T) {
	dades := t.TempDir()
	t.Setenv("XEN_NODE_DADES", dades)
	origen := filepath.Join(t.TempDir(), "9xADN.exe")
	escriu(t, origen, "versio 0.06.12")

	// Sense còpia MCP prèvia, no es crea la carpeta bin.
	actualitzaCopiaMCPInstallada(origen, nil)
	dir := filepath.Join(dades, "bin")
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatalf("no s'havia de crear bin quan no hi havia còpia MCP prèvia: %v", err)
	}

	// Amb còpia MCP prèvia (p. ex. 0.06.10), s'actualitza al binari nou.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	desti := filepath.Join(dir, nomCopiaMCPPaquet)
	escriu(t, desti, "versio 0.06.10")
	actualitzaCopiaMCPInstallada(origen, nil)
	if b, err := os.ReadFile(desti); err != nil || string(b) != "versio 0.06.12" {
		t.Fatalf("còpia MCP no actualitzada: %q %v", b, err)
	}
	if ok, err := daclProtegidaNomesUsuari(dir); err != nil || !ok {
		t.Fatalf("la carpeta bin ha de quedar només per a l'usuari actual: %v", err)
	}
}
