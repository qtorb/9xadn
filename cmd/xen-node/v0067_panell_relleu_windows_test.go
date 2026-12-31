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
	app := compilaAppAmbIconaEtiqueta(t, "xen_prova_tanca")
	env := append(os.Environ(),
		"XEN_NODE_DADES="+dades,
		"XEN_NODE_SENSE_MCP_HEAL=1",
	)

	a := exec.Command(app)
	a.Env = env
	if err := a.Start(); err != nil {
		t.Fatal(err)
	}
	defer tancaAppProva(t, a, dades)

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
	if !esperaPanellMortSeguit(u) {
		t.Fatal("A no ha alliberat el port")
	}

	b := exec.Command(app)
	b.Env = env
	if err := b.Start(); err != nil {
		t.Fatal(err)
	}
	defer tancaAppProva(t, b, dades)

	// B pot esperar el relleu fins a tempsEsperaAturada si encara veu A.
	// El termini cobreix aquest temps i l'arrencada del panell.
	ub := esperaPanell(t, dades, tempsEsperaAturada+20*time.Second)
	if ub == "" {
		t.Fatalf("la instància B no ha obert el panell mentre A encara tancava la finestra: A viu=%v B viu=%v panell.url=%v", pidEncaraViu(uint32(a.Process.Pid)), pidEncaraViu(uint32(b.Process.Pid)), urlPanellViu(dades) != "")
	}

	fet := make(chan error, 1)
	go func() { fet <- a.Wait() }()
	select {
	case <-fet:
	case <-time.After(tempsEsperaAturada + 10*time.Second):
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

// tancaAppProva demana el tancament normal, espera el procés i els fills de
// WebView2 capturats, i només mata si no surt. Matar-lo mentre WebView2
// encara escriu deixa el TempDir sense poder esborrar.
func tancaAppProva(t *testing.T, cmd *exec.Cmd, dades string) {
	t.Helper()
	if cmd == nil || cmd.Process == nil {
		return
	}
	pid := uint32(cmd.Process.Pid)
	fills := descendentsCapturats(pid)
	if cmd.ProcessState == nil {
		aturaPanellProva(dades)
		fet := make(chan struct{})
		go func() { _, _ = cmd.Process.Wait(); close(fet) }()
		select {
		case <-fet:
		case <-time.After(tempsEsperaAturada):
			_ = cmd.Process.Kill()
			<-fet
		}
	}
	esperaCapturaWebView(t, fills, tempsEsperaAturada)
}

// esperaPanellMortSeguit exigeix diverses sondes fallides seguides.
// Una sola sonda fallida no vol dir que el panell de A hagi deixat de respondre.
func esperaPanellMortSeguit(u string) bool {
	fi := time.Now().Add(tempsEsperaAturada)
	fallides := 0
	for time.Now().Before(fi) {
		if sondaURL(u).URL == "" {
			fallides++
			if fallides >= sondesMortRelleu {
				return true
			}
		} else {
			fallides = 0
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fallides >= sondesMortRelleu
}
