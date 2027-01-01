//go:build windows && !js

package main

import (
	"encoding/binary"
	"testing"
	"unicode/utf16"
)

func TestCamiWindowsAppsAmbVersio(t *testing.T) {
	fam := "9xADN.Test_abc123"
	casos := map[string]bool{
		`C:\Program Files\WindowsApps\9xADN.Test_0.6.10.0_x64__abc123\9xADN.exe`: true,
		`c:/program files/windowsapps/9xadn.test_0.6.11.0_x64__abc123/9xADN.exe`: true,
		`C:\Program Files\WindowsApps\9xADN.Test_0.6.10.0_x64__abc123\altre.exe`: false,
		`C:\Users\a\AppData\Local\Microsoft\WindowsApps\xen-node.exe`:            false,
		`C:\Users\a\AppData\Local\Programs\9xADN\9xADN.exe`:                      false,
		``: false,
	}
	for c, vol := range casos {
		if got := camiDelPaquetFamilia(c, fam); got != vol {
			t.Errorf("%q: %v, volia %v", c, got, vol)
		}
	}
}

// Fora d'un paquet (com al runner de proves), la detecció ha de dir que no
// i el comportament de sempre es manté.
func TestNoEmpaquetatAlRunner(t *testing.T) {
	if executaEmpaquetat() {
		t.Fatal("el runner de proves no executa 9xADN dins d'un paquet")
	}
	if camiMCPAnticDelPaquet(`C:\Program Files\WindowsApps\9xADN.Test_0.6.10.0_x64__abc123\9xADN.exe`) {
		t.Fatal("fora d'un paquet no es repara cap camí de WindowsApps")
	}
}

func TestCamiPaquetAlie(t *testing.T) {
	for _, c := range []string{
		`C:\Program Files\WindowsApps\Altre_0.6.10.0_x64__abc123\9xADN.exe`,
	} {
		if camiDelPaquetFamilia(c, "9xADN.Test_abc123") {
			t.Errorf("camí aliè reconegut: %q", c)
		}
	}
	fes := func(text string) []byte {
		b := make([]byte, 12)
		binary.LittleEndian.PutUint32(b, 0x8000001B)
		for _, c := range utf16.Encode([]rune(text + "\x00")) {
			b = binary.LittleEndian.AppendUint16(b, c)
		}
		binary.LittleEndian.PutUint16(b[4:], uint16(len(b)-8))
		return b
	}
	if !dadesAliasDeFamilia(fes("9xADN.Test\x009xADN.Test_abc123!App"), "9xADN.Test_abc123") {
		t.Fatal("àlies propi no reconegut")
	}
	if dadesAliasDeFamilia(fes("Altre\x00Altre_abc123!App"), "9xADN.Test_abc123") {
		t.Fatal("àlies aliè reconegut com a propi")
	}
	if dadesAliasDeFamilia([]byte{1, 2}, "9xADN.Test_abc123") {
		t.Fatal("dades curtes acceptades")
	}
}
