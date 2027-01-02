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

func aillaWindows(t *testing.T) (dades, local, roaming string) {
	t.Helper()
	arrel := t.TempDir()
	dades = filepath.Join(arrel, "dades")
	local = filepath.Join(arrel, "Local")
	roaming = filepath.Join(arrel, "Roaming")
	for _, p := range []string{dades, local, roaming} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XEN_NODE_DADES", dades)
	t.Setenv("LOCALAPPDATA", local)
	t.Setenv("APPDATA", roaming)
	t.Setenv("USERPROFILE", arrel)
	desk := filepath.Join(arrel, "Desktop")
	if err := os.MkdirAll(desk, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XEN_NODE_ESCRIPTORI", desk)
	t.Cleanup(func() {
		aturaPanellProva(dades)
		netejaInstallacioProva()
	})
	return dades, local, roaming
}

func aturaPanellProva(dades string) {
	casa := filepath.Join(dades, "casa")
	u := urlPanellViu(dades)
	if u == "" {
		return
	}
	_ = demanaTancaInstancia(casa, u)
	_ = esperaPanellMort(u)
	time.Sleep(400 * time.Millisecond)
}

func pidInstallatProva() uint32 {
	exe, err := exeInstallat()
	if err != nil {
		return 0
	}
	return pidAmbExe(exe)
}

// tancaCopiaInstalladaPerCami tanca el procés el camí exacte del qual és
// l'exe instal·lat. No depèn de panell.url: si el relleu l'ha esborrat,
// la còpia instal·lada pot seguir viva i cal tancar-la igualment.
func tancaCopiaInstalladaPerCami(t *testing.T) {
	t.Helper()
	exe, err := exeInstallat()
	if err != nil {
		return
	}
	pid := pidAmbExe(exe)
	if pid == 0 {
		return
	}
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
	if err == nil {
		_ = windows.TerminateProcess(h, 1)
		_ = windows.CloseHandle(h)
	}
	fi := time.Now().Add(8 * time.Second)
	for time.Now().Before(fi) && pidEncaraViu(pid) {
		time.Sleep(100 * time.Millisecond)
	}
	if pidEncaraViu(pid) {
		t.Errorf("la còpia instal·lada %d (%s) no s'ha tancat", pid, exe)
	}
}

// tancaCopiaInstalladaProva tanca només el procés el camí del qual és l'exe
// instal·lat d'aquesta prova. No mata processos pel nom.
func tancaCopiaInstalladaProva(t *testing.T, dades string) {
	t.Helper()
	pid := pidInstallatProva()
	if pid == 0 {
		aturaPanellProva(dades)
		tancaCopiaInstalladaPerCami(t)
		return
	}
	aturaPanellProva(dades)
	fi := time.Now().Add(8 * time.Second)
	for time.Now().Before(fi) && pidEncaraViu(pid) {
		time.Sleep(100 * time.Millisecond)
	}
	if pidEncaraViu(pid) {
		h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
		if err == nil {
			_ = windows.TerminateProcess(h, 1)
			_ = windows.CloseHandle(h)
		}
		fi = time.Now().Add(5 * time.Second)
		for time.Now().Before(fi) && pidEncaraViu(pid) {
			time.Sleep(100 * time.Millisecond)
		}
	}
	if pidEncaraViu(pid) {
		t.Errorf("la còpia instal·lada %d no s'ha tancat", pid)
	}
}

func exigeixSenseCopiaInstallada(t *testing.T) {
	t.Helper()
	if pid := pidInstallatProva(); pid != 0 {
		t.Fatalf("hi ha una còpia instal·lada en marxa abans de la prova: pid %d", pid)
	}
	if exe, err := exeInstallat(); err == nil {
		if _, err := os.Lstat(exe); err == nil {
			t.Fatalf("queda l'exe instal·lat abans de la prova: %s", exe)
		}
	}
}

// acabaProces deixa que l'app es tanqui sola, com en un ús real, i només la
// mata si no ho fa: matar-la a mig tancar pot deixar processos de WebView2.
func acabaProces(cmd *exec.Cmd) {
	fet := make(chan struct{})
	go func() { _, _ = cmd.Process.Wait(); close(fet) }()
	select {
	case <-fet:
	case <-time.After(8 * time.Second):
		_ = cmd.Process.Kill()
		<-fet
	}
}

func netejaInstallacioProva() {
	_ = desaEngegada(false)
	_ = registry.DeleteKey(registry.CURRENT_USER, clauDesinstallar)
	if p, err := camiDreceraInici(); err == nil {
		_ = os.Remove(p)
	}
	_ = treuIconaEscriptori()
	if exe, err := exeInstallat(); err == nil {
		_ = os.Remove(exe)
		_ = os.Remove(exe + ".old")
		if dir, err := carpetaInstallacio(); err == nil {
			_ = os.Remove(dir)
		}
	}
}

// TestV0067InstallStartILlista usa crides reals: fitxers, drecera COM i HKCU.
// LOCALAPPDATA i APPDATA són carpetes temporals de la prova.
func TestV0067InstallStartILlista(t *testing.T) {
	aillaWindows(t)
	if err := installaPerUsuari(false); err != nil {
		t.Fatal(err)
	}
	exe, _ := exeInstallat()
	if _, err := os.Lstat(exe); err != nil {
		t.Fatalf("exe instal·lat: %v", err)
	}
	lnk, _ := camiDreceraInici()
	if _, err := os.Lstat(lnk); err != nil {
		t.Fatalf("drecera Inici: %v", err)
	}
	desk, errDesk := camiIconaEscriptori()
	if errDesk != nil {
		t.Fatal(errDesk)
	}
	if _, err := os.Lstat(desk); err != nil {
		t.Fatalf("cal la icona a l'escriptori: %v", err)
	}
	if !iconaNostra(desk) {
		t.Fatal("la drecera de l'escriptori ha d'apuntar a l'exe instal·lat")
	}
	desti, err := destiDrecera(desk)
	if err != nil || !mateixExecutable(desti, exe) {
		t.Fatalf("destí de la drecera: %s %v", desti, err)
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, clauDesinstallar, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	nom, _, _ := k.GetStringValue("DisplayName")
	ver, _, _ := k.GetStringValue("DisplayVersion")
	un, _, _ := k.GetStringValue("UninstallString")
	if nom != "9xADN" || ver != versioApp || !strings.Contains(un, "--uninstall") {
		t.Fatalf("clau de desinstal·lació: %s %s %s", nom, ver, un)
	}
	if engegadaActiva() {
		t.Fatal("l'engegada ha de quedar apagada per defecte")
	}
}

func TestV0067EngegadaOnOff(t *testing.T) {
	aillaWindows(t)
	if err := installaPerUsuari(false); err != nil {
		t.Fatal(err)
	}
	if err := desaEngegada(true); err != nil {
		t.Fatal(err)
	}
	if !engegadaActiva() {
		t.Fatal("engegada no activada")
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, clauEngegada, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	v, _, _ := k.GetStringValue(valorEngegada)
	k.Close()
	if !strings.Contains(v, "--safata") {
		t.Fatalf("l'engegada ha d'obrir la safata: %s", v)
	}
	if err := desaEngegada(false); err != nil {
		t.Fatal(err)
	}
	if engegadaActiva() {
		t.Fatal("engegada encara activa")
	}
}

func TestV0067InstallFallidaRollback(t *testing.T) {
	_, local, _ := aillaWindows(t)
	programs := filepath.Join(local, "Programs")
	if err := os.WriteFile(programs, []byte("no-dir"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := installaPerUsuari(false); err == nil {
		t.Fatal("havia de fallar")
	}
	if installacioPresent() {
		t.Fatal("no pot quedar una instal·lació a mitges")
	}
	if _, err := registry.OpenKey(registry.CURRENT_USER, clauDesinstallar, registry.QUERY_VALUE); err == nil {
		t.Fatal("la clau de desinstal·lació no s'havia d'escriure")
	}
	lnk, _ := camiDreceraInici()
	if _, err := os.Lstat(lnk); err == nil {
		t.Fatal("la drecera no s'havia de crear")
	}
}

func TestV0067DesinstallKeepIDelete(t *testing.T) {
	dades, _, _ := aillaWindows(t)
	if err := os.MkdirAll(filepath.Join(dades, "casa"), 0o700); err != nil {
		t.Fatal(err)
	}
	marca := filepath.Join(dades, "casa", "prova-sintetica.txt")
	if err := os.WriteFile(marca, []byte("sintetic"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := installaPerUsuari(true); err != nil {
		t.Fatal(err)
	}
	if modeDesinstallacio([]string{"--keep-data"}) != 0 {
		t.Fatal("uninstall keep")
	}
	if installacioPresent() {
		t.Fatal("el programa havia de marxar")
	}
	if _, err := os.Lstat(marca); err != nil {
		t.Fatal("les dades s'havien de conservar")
	}
	if engegadaActiva() {
		t.Fatal("l'engegada havia de marxar")
	}
	if iconaEscriptoriPresent() {
		t.Fatal("la icona de l'escriptori havia de marxar")
	}

	if err := installaPerUsuari(false); err != nil {
		t.Fatal(err)
	}
	if modeDesinstallacio([]string{"--delete-data"}) != 0 {
		t.Fatal("uninstall delete")
	}
	if _, err := os.Lstat(dades); !os.IsNotExist(err) {
		t.Fatal("les dades s'havien d'esborrar")
	}
	if iconaEscriptoriPresent() {
		t.Fatal("la icona de l'escriptori havia de marxar també en esborrar dades")
	}
}

// TestV0067RellançFocusIActualitza arrenca processos reals, amb
// XEN_NODE_SENSE_NAVEGADOR=1: no obre finestra. El focus visible i la safata
// són a TestV0067CamiInstallatFinestraSafataIDesinstallacio.
func TestV0067RellançFocusIActualitza(t *testing.T) {
	dades, _, _ := aillaWindows(t)
	exeProva := filepath.Join(t.TempDir(), "xen-node-windows-amd64.exe")
	jo, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(jo)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exeProva, raw, 0o700); err != nil {
		t.Fatal(err)
	}
	// El binari de prova de `go test` no és l'app; compilem l'app real.
	app := filepath.Join(t.TempDir(), "app.exe")
	build := exec.Command("go", "build", "-o", app, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	if err := copiaFitxer(app, exeProva); err != nil {
		t.Fatal(err)
	}

	t.Setenv("XEN_NODE_SENSE_NAVEGADOR", "1")
	cmd := exec.Command(exeProva)
	cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_NAVEGADOR=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		fills := descendentsCapturats(uint32(cmd.Process.Pid))
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		esperaCapturaWebView(t, fills, 20*time.Second)
	}()
	u := esperaPanell(t, dades, 8*time.Second)
	if u == "" {
		t.Fatal("el panell no ha arrencat")
	}
	cmd2 := exec.Command(exeProva)
	cmd2.Env = cmd.Env
	if out, err := cmd2.CombinedOutput(); err != nil {
		t.Fatalf("rellanç: %v %s", err, out)
	}
	if urlPanellViu(dades) == "" {
		t.Fatal("el rellanç no pot matar la instància")
	}

	if err := installaDesDe(app, "0.06.6", false); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Process.Kill()
	_, _ = cmd.Process.Wait()
	inst, _ := exeInstallat()
	vell := exec.Command(inst)
	vell.Env = cmd.Env
	if err := vell.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		fills := descendentsCapturats(uint32(vell.Process.Pid))
		_ = vell.Process.Kill()
		_, _ = vell.Process.Wait()
		esperaCapturaWebView(t, fills, 20*time.Second)
	}()
	if esperaPanell(t, dades, 8*time.Second) == "" {
		t.Fatal("la versió instal·lada no ha arrencat")
	}
	nou := exec.Command(exeProva)
	nou.Env = cmd.Env
	if out, err := nou.CombinedOutput(); err != nil {
		t.Fatalf("actualització: %v %s", err, out)
	}
	if versioInstallada() != versioApp {
		t.Fatalf("versió instal·lada %s", versioInstallada())
	}
	if esperaPanell(t, dades, 8*time.Second) == "" {
		t.Fatal("després d'actualitzar, la còpia instal·lada ha de tornar a obrir el panell")
	}
	aturaPanellProva(dades)
}

func TestV0067ActualitzacioDesDeBaixadesNumeradesIMCP(t *testing.T) {
	dades, _, _ := aillaWindows(t)
	app := filepath.Join(t.TempDir(), "app.exe")
	build := exec.Command("go", "build", "-o", app, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	exeBaixades := filepath.Join(t.TempDir(), "xen-node-windows-amd64 (25).exe")
	if err := copiaFitxer(app, exeBaixades); err != nil {
		t.Fatal(err)
	}
	// Simulem una còpia MCP antiga (%LOCALAPPDATA%\9xADN\bin\xen-node.exe) com la de v0.06.10.
	dirBin := filepath.Join(dades, "bin")
	if err := os.MkdirAll(dirBin, 0o700); err != nil {
		t.Fatal(err)
	}
	copiaMCP := filepath.Join(dirBin, nomCopiaMCPPaquet)
	if err := os.WriteFile(copiaMCP, []byte("old-mcp-0.06.10"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := installaDesDe(app, "0.06.11", false); err != nil {
		t.Fatal(err)
	}
	// Tornem a deixar la còpia MCP antiga per comprovar que el relleu la refresca.
	if err := os.WriteFile(copiaMCP, []byte("old-mcp-0.06.10"), 0o700); err != nil {
		t.Fatal(err)
	}

	t.Setenv("XEN_NODE_SENSE_NAVEGADOR", "1")
	env := append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_NAVEGADOR=1", "XEN_NODE_SENSE_MCP_HEAL=1")
	inst, _ := exeInstallat()
	vell := exec.Command(inst)
	vell.Env = env
	if err := vell.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		fills := descendentsCapturats(uint32(vell.Process.Pid))
		_ = vell.Process.Kill()
		_, _ = vell.Process.Wait()
		esperaCapturaWebView(t, fills, 20*time.Second)
		aturaPanellProva(dades)
	}()
	if esperaPanell(t, dades, 12*time.Second) == "" {
		t.Fatal("la versió instal·lada no ha arrencat")
	}

	nou := exec.Command(exeBaixades)
	nou.Env = env
	if out, err := nou.CombinedOutput(); err != nil {
		t.Fatalf("actualització des de Baixades numerades: %v %s", err, out)
	}
	if versioInstallada() != versioApp {
		t.Fatalf("versió instal·lada %q, volia %q", versioInstallada(), versioApp)
	}
	u := esperaPanell(t, dades, 15*time.Second)
	if u == "" {
		t.Fatal("després d'actualitzar, el panell no ha tornat")
	}
	if vist := sondaURL(u); vist.Versio != versioApp {
		t.Fatalf("versió al panell %q, volia %q", vist.Versio, versioApp)
	}
	hInst, err := hashFitxer(inst)
	if err != nil {
		t.Fatal(err)
	}
	hMCP, err := hashFitxer(copiaMCP)
	if err != nil {
		t.Fatal(err)
	}
	if hMCP != hInst {
		t.Fatalf("la còpia MCP no s'ha actualitzat: hash %s != %s", hMCP, hInst)
	}
	aturaPanellProva(dades)
}

func TestV0067MateixExecutableSenseMajuscules(t *testing.T) {
	a := `C:\Users\tu\AppData\Local\Programs\9xADN\9xADN.exe`
	b := `c:\users\tu\appdata\local\programs\9xadn\9xadn.exe`
	if !mateixExecutable(a, b) {
		t.Fatal("a Windows el mateix exe amb altres majúscules ha de coincidir")
	}
}

func esperaPanell(t *testing.T, dades string, d time.Duration) string {
	t.Helper()
	fi := time.Now().Add(d)
	for time.Now().Before(fi) {
		if u := urlPanellViu(dades); u != "" {
			return u
		}
		time.Sleep(150 * time.Millisecond)
	}
	return ""
}
