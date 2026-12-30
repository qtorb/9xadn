//go:build windows && !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
			defer func() {
				fills := descendentsCapturats(uint32(cmd.Process.Pid))
				_ = cmd.Process.Kill()
				_, _ = cmd.Process.Wait()
				esperaCapturaWebView(t, fills, 20*time.Second)
			}()
			if esperaPanell(t, dades, 20*time.Second) == "" {
				t.Fatal("el panel no ha arrencat")
			}
			if esperaFinestra(t, uint32(cmd.Process.Pid), 15*time.Second) == 0 {
				t.Fatal("la finestra no s'ha carregat")
			}
			des := exec.Command(inst, "--uninstall", cas.flag)
			des.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_NAVEGADOR=1", "XEN_NODE_SENSE_MCP_HEAL=1")
			if err := des.Start(); err != nil {
				t.Fatal(err)
			}
			codi, acabat := esperaDesinstalladorTemporal(t, 25*time.Second)
			_ = des.Wait()
			if !acabat {
				t.Fatal("la còpia temporal de desinstal·lació no ha acabat")
			}
			fi := time.Now().Add(20 * time.Second)
			for time.Now().Before(fi) && installacioPresent() {
				time.Sleep(150 * time.Millisecond)
			}
			if installacioPresent() {
				motiu := motiuDesinstallacio(dades)
				t.Fatalf("l'exe instal·lat havia de desaparèixer amb l'app oberta: codi=%d motiu=%s", codi, motiu)
			}
			if codi != 0 {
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

func motiuDesinstallacio(dades string) string {
	raw, err := os.ReadFile(filepath.Join(dades, "desinstall-error.txt"))
	if err != nil {
		return "sense motiu desat"
	}
	return strings.TrimSpace(string(raw))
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
	if err := des.Start(); err != nil {
		_ = windows.CloseHandle(h)
		t.Fatal(err)
	}
	codi, acabat := esperaDesinstalladorTemporal(t, 25*time.Second)
	_ = des.Wait()
	_ = windows.CloseHandle(h)
	if !acabat {
		t.Fatal("la còpia temporal no ha acabat; no s'ha pogut llegir el codi de sortida")
	}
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
	if err := des.Start(); err != nil {
		t.Fatal(err)
	}
	codi, acabat = esperaDesinstalladorTemporal(t, 25*time.Second)
	_ = des.Wait()
	if !acabat {
		t.Fatal("el reintent no ha acabat")
	}
	fi := time.Now().Add(15 * time.Second)
	for time.Now().Before(fi) && installacioPresent() {
		time.Sleep(150 * time.Millisecond)
	}
	if installacioPresent() {
		t.Fatalf("el reintent havia d'esborrar l'exe: codi=%d", codi)
	}
}

func TestV0067DesactivarEngegadaSenseExe(t *testing.T) {
	aillaWindows(t)
	app := compilaAppAmbIcona(t)
	if err := installaDesDe(app, versioApp, true); err != nil {
		t.Fatal(err)
	}
	if !engegadaActiva() {
		t.Fatal("l'engegada havia de quedar registrada")
	}
	inst, _ := exeInstallat()
	if err := os.Remove(inst); err != nil {
		t.Fatal(err)
	}
	if err := desaEngegada(false); err != nil {
		t.Fatal(err)
	}
	if engegadaActiva() {
		t.Fatal("desactivar l'engegada ha d'esborrar el valor encara que l'exe ja no hi sigui")
	}
}

func TestV0067EsperaNoDonaPerMortUnProcesViu(t *testing.T) {
	dades, _, _ := aillaWindows(t)
	app := compilaAppAmbIcona(t)
	if err := installaDesDe(app, versioApp, false); err != nil {
		t.Fatal(err)
	}
	inst, _ := exeInstallat()
	cmd := exec.Command(inst)
	cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_NAVEGADOR=1", "XEN_NODE_SENSE_MCP_HEAL=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()
	if esperaPanell(t, dades, 15*time.Second) == "" {
		t.Fatal("panell")
	}
	vigilats := capturaProcesInstallat(inst)
	defer tancaVigilats(vigilats)
	if len(vigilats) == 0 {
		t.Fatal("cal capturar el procés instal·lat abans d'esperar")
	}
	if err := esperaProcesInstallatAturat(vigilats, 400*time.Millisecond); err == nil {
		t.Fatal("si el procés instal·lat segueix viu, l'espera ha de fallar")
	}
}

func TestV0067CapturaFillsAbansDeTancar(t *testing.T) {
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
	pid := uint32(cmd.Process.Pid)
	defer func() {
		fills := descendentsCapturats(pid)
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		esperaCapturaWebView(t, fills, 20*time.Second)
	}()
	if esperaFinestra(t, pid, 15*time.Second) == 0 {
		t.Fatal("finestra")
	}
	vigilats := capturaProcesInstallat(inst)
	defer tancaVigilats(vigilats)
	_ = cmd.Process.Kill()
	_, _ = cmd.Process.Wait()
	// La captura feta amb el procés viu ha de seguir servint per esperar els fills.
	if err := esperaProcesInstallatAturat(vigilats, 8*time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestV0067CapturaExclouElProcesActual(t *testing.T) {
	jo := uint32(os.Getpid())
	exclos := antecessorsIJo()
	if !exclos[jo] {
		t.Fatal("el procés actual ha de quedar exclòs")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range capturaProcesInstallat(exe) {
		if p.pid == jo || exclos[p.pid] {
			t.Fatalf("la captura no pot incloure el procés actual ni un antecessor: %d", p.pid)
		}
		if p.creat == 0 || p.h == 0 {
			t.Fatal("cada procés capturat ha de conservar handle i hora de creació")
		}
		tancaVigilats([]procesVigilat{p})
	}
}
