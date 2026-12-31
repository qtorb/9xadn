//go:build windows && !js

package main

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// Tancar la finestra, tant just quan apareix com amb el panel ja carregat,
// l'ha d'amagar sense destruir-la ni matar el procés. El relanç ha de
// tornar a ensenyar el mateix hwnd.
func TestV0067TancaFinestraNoMataElProces(t *testing.T) {
	for _, cas := range []struct {
		nom      string
		carregat bool
		durant   bool
	}{
		{"tot-just-oberta", false, false},
		{"panel-carregat", true, false},
		{"rellanc-durant-carrega", false, true},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			dades := t.TempDir()
			t.Setenv("XEN_NODE_DADES", dades)
			t.Cleanup(func() {
				aturaPanellProva(dades)
				tancaCopiaInstalladaProva(t, dades)
				netejaInstallacioProva()
			})
			netejaInstallacioProva()
			exigeixSenseCopiaInstallada(t)
			app := compilaAppAmbIcona(t)
			var stderr bytes.Buffer
			cmd := exec.Command(app)
			cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_MCP_HEAL=1")
			cmd.Stderr = &stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			pid := uint32(cmd.Process.Pid)
			fet := make(chan error, 1)
			go func() { fet <- cmd.Wait() }()
			defer func() {
				fills := descendentsCapturats(pid)
				_ = cmd.Process.Kill()
				select {
				case <-fet:
				case <-time.After(3 * time.Second):
				}
				tancaCopiaInstalladaProva(t, dades)
				esperaCapturaWebView(t, fills, 20*time.Second)
			}()

			if cas.carregat && esperaPanell(t, dades, 20*time.Second) == "" {
				t.Fatal("el panel no ha arrencat")
			}
			hwnd := esperaFinestra(t, pid, 15*time.Second)
			if hwnd == 0 {
				t.Fatalf("no hi ha finestra: %s", stderr.String())
			}
			_, _, _ = windows.NewLazySystemDLL("user32.dll").NewProc("PostMessageW").Call(hwnd, 0x0010, 0, 0)
			if !esperaVisible(hwnd, false, 5*time.Second) {
				t.Fatal("tancar la finestra l'havia d'amagar")
			}
			if !finestraExisteix(hwnd) {
				t.Fatalf("la finestra s'ha destruït: %s", stderr.String())
			}
			if cas.durant {
				rell := exec.Command(app)
				rell.Env = cmd.Env
				if out, err := surtAbans(rell, 12*time.Second); err != nil {
					t.Fatalf("rellanç durant la càrrega: %v %s stderr=%s", err, out, stderr.String())
				}
				if !esperaVisible(hwnd, true, 8*time.Second) {
					t.Fatal("el relanç durant la càrrega havia d'ensenyar la mateixa finestra")
				}
				if finestraDelProces(pid) != hwnd || camiProces(pid) == "" {
					t.Fatal("el relanç durant la càrrega ha canviat la finestra o el procés")
				}
				return
			}
			time.Sleep(2 * time.Second)
			select {
			case err := <-fet:
				t.Fatalf("el procés ha sortit amb %v: %s", err, stderr.String())
			default:
			}
			if camiProces(pid) == "" {
				t.Fatalf("el PID %d ja no és el mateix procés: %s", pid, stderr.String())
			}
			if !finestraExisteix(hwnd) {
				t.Fatal("el hwnd ha desaparegut passats 2 s")
			}

			rell := exec.Command(app)
			rell.Env = cmd.Env
			if out, err := surtAbans(rell, 12*time.Second); err != nil {
				t.Fatalf("rellanç: %v %s stderr=%s", err, out, stderr.String())
			}
			if !esperaVisible(hwnd, true, 8*time.Second) {
				t.Fatal("el relanç havia d'ensenyar la mateixa finestra")
			}
			if finestraDelProces(pid) != hwnd {
				t.Fatal("el relanç ha ensenyat una altra finestra")
			}
			if camiProces(pid) == "" {
				t.Fatal("el relanç ha canviat el procés")
			}
		})
	}
}
