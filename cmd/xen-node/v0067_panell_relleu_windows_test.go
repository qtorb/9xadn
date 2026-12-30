//go:build windows && !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestV0067RelleuPanellURLAmbTancaLenta: A s'atura i el tancament de la
// finestra és lent; B arrenca amb la mateixa URL. En acabar A, panell.url
// ha de seguir sent el de B.
func TestV0067RelleuPanellURLAmbTancaLenta(t *testing.T) {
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
	env := append(os.Environ(),
		"XEN_NODE_DADES="+dades,
		"XEN_NODE_SENSE_MCP_HEAL=1",
		"XEN_NODE_PROVA_TANCA_MS=2500",
	)

	a := exec.Command(app)
	a.Env = env
	if err := a.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if a.Process != nil {
			_ = a.Process.Kill()
			_, _ = a.Process.Wait()
		}
	}()

	u := esperaPanell(t, dades, 20*time.Second)
	if u == "" {
		t.Fatal("la instància A no ha obert el panell")
	}
	if hwnd := esperaFinestra(t, uint32(a.Process.Pid), 15*time.Second); hwnd == 0 {
		t.Fatal("la instància A no ha obert la finestra")
	}

	casa := filepath.Join(dades, "casa")
	if !demanaTancaInstancia(casa, u) {
		t.Fatal("no s'ha pogut demanar l'aturada de A")
	}
	if !esperaPanellMort(u) {
		t.Fatal("A no ha alliberat el port")
	}

	b := exec.Command(app)
	b.Env = env
	if err := b.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if b.Process != nil {
			_ = b.Process.Kill()
			_, _ = b.Process.Wait()
		}
	}()

	ub := esperaPanell(t, dades, 20*time.Second)
	if ub == "" {
		t.Fatal("la instància B no ha obert el panell mentre A encara tancava la finestra")
	}

	fet := make(chan error, 1)
	go func() { fet <- a.Wait() }()
	select {
	case <-fet:
	case <-time.After(20 * time.Second):
		t.Fatal("A no ha acabat el tancament lent")
	}

	if urlPanellViu(dades) == "" {
		t.Fatal("en acabar A, el panell.url de B ha desaparegut")
	}
	if _, err := os.Lstat(filepath.Join(dades, fitxerPanellURL)); err != nil {
		t.Fatalf("falta panell.url de B: %v", err)
	}
	if camiProces(uint32(b.Process.Pid)) == "" {
		t.Fatal("B ha mort després del tancament lent de A")
	}
}
