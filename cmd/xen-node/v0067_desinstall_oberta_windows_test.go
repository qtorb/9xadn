//go:build windows && !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func TestV0067DesinstallAmbAppOberta(t *testing.T) {
	for _, cas := range []struct {
		nom     string
		flag    string
		esborra bool
	}{
		{"keep", "--keep-data", false},
		{"delete", "--delete-data", true},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			dades, _, _ := aillaWindows(t)
			app := compilaAppAmbIcona(t)
			if err := installaDesDe(app, versioApp, false); err != nil {
				t.Fatal(err)
			}
			inst, _ := exeInstallat()
			cmd := exec.Command(inst)
			cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_MCP_HEAL=1")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()
			if esperaPanell(t, dades, 20*time.Second) == "" {
				t.Fatal("el panel no ha arrencat")
			}
			if esperaFinestra(t, uint32(cmd.Process.Pid), 15*time.Second) == 0 {
				t.Fatal("la finestra no s'ha carregat")
			}
			des := exec.Command(inst, "--uninstall", cas.flag)
			des.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_NAVEGADOR=1", "XEN_NODE_SENSE_MCP_HEAL=1")
			if out, err := des.CombinedOutput(); err != nil {
				t.Fatalf("arrencar la desinstal·lació: %v %s", err, out)
			}
			codi, _ := esperaDesinstalladorTemporal(t, 25*time.Second)
			fi := time.Now().Add(20 * time.Second)
			for time.Now().Before(fi) && installacioPresent() {
				time.Sleep(150 * time.Millisecond)
			}
			if installacioPresent() {
				t.Fatalf("l'exe instal·lat havia de desaparèixer amb l'app oberta: codi=%d", codi)
			}
			if codi != 0 && codi != 259 {
				t.Fatalf("la còpia temporal ha sortit amb %d", codi)
			}
			_, err := os.Lstat(filepath.Join(dades, "casa"))
			if cas.esborra && !os.IsNotExist(err) {
				t.Fatal("les dades s'havien d'esborrar")
			}
			if !cas.esborra && err != nil {
				t.Fatal("les dades s'havien de conservar")
			}
		})
	}
}

func TestV0067DesinstallExeBloquejatConservaEntrada(t *testing.T) {
	dades, _, _ := aillaWindows(t)
	app := compilaAppAmbIcona(t)
	if err := installaDesDe(app, versioApp, false); err != nil {
		t.Fatal(err)
	}
	inst, _ := exeInstallat()
	lnk, err := camiDreceraInici()
	if err != nil {
		t.Fatal(err)
	}
	p, err := windows.UTF16PtrFromString(inst)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	des := exec.Command(inst, "--uninstall", "--keep-data")
	des.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_NAVEGADOR=1")
	if out, err := des.CombinedOutput(); err != nil {
		_ = windows.CloseHandle(h)
		t.Fatalf("arrencar la desinstal·lació: %v %s", err, out)
	}
	codi, _ := esperaDesinstalladorTemporal(t, 25*time.Second)
	_ = windows.CloseHandle(h)
	if !installacioPresent() {
		t.Fatal("amb l'exe bloquejat no s'havia d'esborrar")
	}
	if _, err := registry.OpenKey(registry.CURRENT_USER, clauDesinstallar, registry.QUERY_VALUE); err != nil {
		t.Fatal("la clau de desinstal·lació havia de quedar per reintentar")
	}
	if _, err := os.Lstat(lnk); err != nil {
		t.Fatal("la drecera del menú Inici havia de quedar per reintentar")
	}
	if codi == 0 {
		t.Fatal("la còpia temporal havia de fallar mentre l'exe estava bloquejat")
	}
	des = exec.Command(inst, "--uninstall", "--keep-data")
	des.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_NAVEGADOR=1")
	if out, err := des.CombinedOutput(); err != nil {
		t.Fatalf("reintent: %v %s", err, out)
	}
	codi, _ = esperaDesinstalladorTemporal(t, 25*time.Second)
	fi := time.Now().Add(15 * time.Second)
	for time.Now().Before(fi) && installacioPresent() {
		time.Sleep(150 * time.Millisecond)
	}
	if installacioPresent() {
		t.Fatalf("el reintent havia d'esborrar l'exe: codi=%d", codi)
	}
}
