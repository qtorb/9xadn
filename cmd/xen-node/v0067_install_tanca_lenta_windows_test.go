//go:build windows && !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestV0067InstallAmbTancaLenta: la còpia sense instal·lar tanca a poc a poc
// (etiqueta xen_prova_tanca). La còpia instal·lada ha d'obrir el panell
// encara que el procés anterior no hagi sortit del tot.
func TestV0067InstallAmbTancaLenta(t *testing.T) {
	dades := t.TempDir()
	t.Setenv("XEN_NODE_DADES", dades)
	t.Cleanup(func() {
		tancaCopiaInstalladaPerCami(t)
		tancaCopiaInstalladaProva(t, dades)
		netejaInstallacioProva()
	})
	netejaInstallacioProva()
	exigeixSenseCopiaInstallada(t)
	app := compilaAppAmbIconaEtiqueta(t, "xen_prova_tanca")
	env := append(os.Environ(),
		"XEN_NODE_DADES="+dades,
		"XEN_NODE_SENSE_MCP_HEAL=1",
	)

	cru := exec.Command(app)
	cru.Env = env
	if err := cru.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		tancaAppProva(t, cru, dades)
		if inst, err := exeInstallat(); err == nil {
			if pid := pidAmbExe(inst); pid != 0 {
				fills := descendentsCapturats(pid)
				aturaPanellProva(dades)
				fi := time.Now().Add(tempsEsperaAturada)
				for time.Now().Before(fi) && pidEncaraViu(pid) {
					time.Sleep(100 * time.Millisecond)
				}
				if pidEncaraViu(pid) {
					tancaCopiaInstalladaPerCami(t)
				}
				esperaCapturaWebView(t, fills, tempsEsperaAturada)
			}
		}
	}()

	u := esperaPanell(t, dades, 20*time.Second)
	if u == "" {
		t.Fatal("el .exe sense instal·lar no ha obert el panell")
	}
	if hwnd := esperaFinestra(t, uint32(cru.Process.Pid), 15*time.Second); hwnd == 0 {
		t.Fatal("no hi ha finestra pròpia del .exe sense instal·lar")
	}

	postaPanell(t, dades, u, "/api/windows/install", `{"engegada":false}`)

	inst, err := exeInstallat()
	if err != nil {
		t.Fatal(err)
	}
	volgut := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "9xADN", "9xADN.exe")
	if !strings.EqualFold(inst, volgut) {
		t.Fatalf("camí instal·lat %s, volgut %s", inst, volgut)
	}
	if esperaPanell(t, dades, 25*time.Second) == "" {
		t.Fatal("amb la còpia anterior tancant a poc a poc, el panell instal·lat no ha tornat")
	}
	pidInst := esperaProces(t, inst, 20*time.Second)
	if pidInst == 0 {
		t.Fatal("l'app no s'ha rellançat des de la còpia instal·lada")
	}
}
