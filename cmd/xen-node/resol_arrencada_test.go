//go:build !js

package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func arrencaPanellProvaRelleu(t *testing.T, env ...string) (u, casa, arrel string, cmd *exec.Cmd) {
	t.Helper()
	arrel = t.TempDir()
	casa = filepath.Join(arrel, "casa")
	if err := os.MkdirAll(casa, 0o700); err != nil {
		t.Fatal(err)
	}
	tok := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if err := os.WriteFile(filepath.Join(casa, fitxerInstanciaToken), []byte(tok+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command(exe)
	cmd.Env = append(os.Environ(),
		"XEN_NODE_PANELL_PROVA=1",
		"XEN_NODE_PANELL_TOK="+tok,
		"XEN_NODE_PANELL_EXE="+filepath.Join(t.TempDir(), "vell", "xen-node"),
	)
	cmd.Env = append(cmd.Env, env...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
	})
	linia, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	u = "http://" + strings.TrimSpace(linia) + "/"
	if err := os.WriteFile(filepath.Join(arrel, fitxerPanellURL), []byte(u+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fi := time.Now().Add(5 * time.Second)
	for time.Now().Before(fi) {
		if sondaURL(u).URL != "" {
			return u, casa, arrel, cmd
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("el panell de prova no ha respost")
	return "", "", "", nil
}

func TestV0067RelleuTancaRefusadaProcesViu(t *testing.T) {
	ambTerminiRelleuCurt(t)
	u, casa, arrel, cmd := arrencaPanellProvaRelleu(t, "XEN_NODE_PANELL_REFUSA=1")
	reobrir, err := resolArrencadaApp(arrel, casa)
	if err != nil {
		t.Fatalf("amb el tancament refusat i el procés viu no s'ha d'arrencar una altra instància: %v", err)
	}
	if reobrir != u {
		t.Fatalf("cal enfocar la instància existent: %q", reobrir)
	}
	if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
		t.Fatal("la prova no ha de matar el procés anterior")
	}
	if sondaURL(u).URL == "" {
		t.Fatal("la instància anterior ha de seguir viva")
	}
}

func TestV0067RelleuUnaSondaFallidaNoDonaPerMort(t *testing.T) {
	ambTerminiRelleuCurt(t)
	u, casa, arrel, _ := arrencaPanellProvaRelleu(t, "XEN_NODE_PANELL_REFUSA=1", "XEN_NODE_PANELL_FALLA=1")
	reobrir, err := resolArrencadaApp(arrel, casa)
	if err != nil {
		t.Fatalf("una sonda fallida no pot donar el relleu per fet: %v", err)
	}
	if reobrir != u {
		t.Fatalf("després d'una sonda fallida la instància seguia viva: %q", reobrir)
	}
	if sondaURL(u).URL == "" {
		t.Fatal("la instància anterior ha de seguir responent")
	}
}

func ambTerminiRelleuCurt(t *testing.T) {
	t.Helper()
	vellT, vellaG := terminiRelleu, graciaRelleuPort
	terminiRelleu = 1500 * time.Millisecond
	graciaRelleuPort = 200 * time.Millisecond
	t.Cleanup(func() {
		terminiRelleu, graciaRelleuPort = vellT, vellaG
	})
}

func TestV0067RelleuAcceptatPortLliureProcesViu(t *testing.T) {
	ambTerminiRelleuCurt(t)
	_, casa, arrel, cmd := arrencaPanellProvaRelleu(t, "XEN_NODE_PANELL_VIU=1")
	reobrir, err := resolArrencadaApp(arrel, casa)
	if err != nil {
		t.Fatalf("amb el tancament acceptat i el port lliure s'ha de poder arrencar: %v", err)
	}
	if reobrir != "" {
		t.Fatalf("el procés anterior encara tanca, però el port és lliure: %q", reobrir)
	}
	if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
		t.Fatal("la prova necessita el procés anterior encara viu")
	}
}

func TestV0067RelleuAcceptatPortAlliberatDespresDe9s(t *testing.T) {
	_, casa, arrel, _ := arrencaPanellProvaRelleu(t, "XEN_NODE_PANELL_RETARD_MS=9000")
	inici := time.Now()
	reobrir, err := resolArrencadaApp(arrel, casa)
	if err != nil {
		t.Fatalf("si el port s'allibera al cap de 9 s, el relleu ha de continuar: %v", err)
	}
	if reobrir != "" {
		t.Fatalf("el relleu havia de deixar arrencar: %q", reobrir)
	}
	if time.Since(inici) < 9*time.Second {
		t.Fatalf("el port no podia estar lliure abans de 9 s: %s", time.Since(inici))
	}
}

func TestV0067RelleuRefusatSondesFallidesProcesViu(t *testing.T) {
	ambTerminiRelleuCurt(t)
	u, casa, arrel, cmd := arrencaPanellProvaRelleu(t, "XEN_NODE_PANELL_REFUSA=1", "XEN_NODE_PANELL_HTTP_MORT=1")
	reobrir, err := resolArrencadaApp(arrel, casa)
	if err == nil && reobrir == "" {
		t.Fatal("tancament refusat, sondes fallides i procés viu: no s'ha d'arrencar una segona instància")
	}
	if reobrir != "" && reobrir != u {
		t.Fatalf("cal enfocar la instància existent: %q", reobrir)
	}
	if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
		t.Fatal("el procés anterior ha de seguir viu")
	}
}

func TestV0067RelleuNormal(t *testing.T) {
	_, casa, arrel, cmd := arrencaPanellProvaRelleu(t)
	reobrir, err := resolArrencadaApp(arrel, casa)
	if err != nil {
		t.Fatalf("el relleu normal ha d'acabar sense error: %v", err)
	}
	if reobrir != "" {
		t.Fatalf("el relleu normal ha de deixar arrencar la instància nova: %q", reobrir)
	}
	fet := make(chan error, 1)
	go func() { fet <- cmd.Wait() }()
	select {
	case <-fet:
	case <-time.After(5 * time.Second):
		t.Fatal("la instància anterior no ha sortit")
	}
}
