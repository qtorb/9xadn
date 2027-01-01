//go:build windows && !js

package main

import "testing"

func TestCamiWindowsAppsAmbVersio(t *testing.T) {
	casos := map[string]bool{
		`C:\Program Files\WindowsApps\9xADN.Test_0.6.10.0_x64__abc123\9xADN.exe`: true,
		`c:/program files/windowsapps/9xadn.test_0.6.11.0_x64__abc123/9xADN.exe`: true,
		`C:\Program Files\WindowsApps\9xADN.Test_0.6.10.0_x64__abc123\altre.exe`: false,
		`C:\Users\a\AppData\Local\Microsoft\WindowsApps\xen-node.exe`:            false,
		`C:\Users\a\AppData\Local\Programs\9xADN\9xADN.exe`:                      false,
		``: false,
	}
	for c, vol := range casos {
		if got := camiWindowsAppsAmbVersio(c); got != vol {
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
