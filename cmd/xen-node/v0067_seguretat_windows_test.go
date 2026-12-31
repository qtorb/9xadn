//go:build windows && !js

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestV0067DesinstallExeInstallatKeepIDelete(t *testing.T) {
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
			if err := os.MkdirAll(filepath.Join(dades, "casa"), 0o700); err != nil {
				t.Fatal(err)
			}
			marca := filepath.Join(dades, "casa", "prova-sintetica.txt")
			if err := os.WriteFile(marca, []byte("sintetic"), 0o600); err != nil {
				t.Fatal(err)
			}
			app := compilaAppAmbIcona(t)
			if err := installaDesDe(app, versioApp, false); err != nil {
				t.Fatal(err)
			}
			inst, _ := exeInstallat()
			cmd := exec.Command(inst, "--uninstall", cas.flag)
			cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_NAVEGADOR=1")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("desinstal·lació des de l'exe instal·lat: %v %s", err, out)
			}
			fi := time.Now().Add(15 * time.Second)
			for time.Now().Before(fi) && installacioPresent() {
				time.Sleep(200 * time.Millisecond)
			}
			if installacioPresent() {
				t.Fatal("l'exe instal·lat havia de desaparèixer")
			}
			if dir, _ := carpetaInstallacio(); dir != "" {
				if _, err := os.Lstat(dir); err == nil {
					t.Fatal("la carpeta d'instal·lació havia de desaparèixer")
				}
			}
			_, err := os.Lstat(marca)
			if cas.esborra && !os.IsNotExist(err) {
				t.Fatal("les dades s'havien d'esborrar")
			}
			if !cas.esborra && err != nil {
				t.Fatal("les dades s'havien de conservar")
			}
		})
	}
}

func TestV0067UninstallSenseNavegadorNoEsExitSilencios(t *testing.T) {
	dades, _, _ := aillaWindows(t)
	app := compilaAppAmbIcona(t)
	if err := installaDesDe(app, versioApp, false); err != nil {
		t.Fatal(err)
	}
	inst, _ := exeInstallat()
	cmd := exec.Command(inst, "--uninstall")
	cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_NAVEGADOR=1")
	if err := cmd.Run(); err == nil {
		t.Fatal("sense diàleg i sense --keep-data/--delete-data no pot acabar amb èxit")
	}
	if !installacioPresent() {
		t.Fatal("no s'havia de desinstal·lar")
	}
}

func TestV0067RollbackDespresDeCopia(t *testing.T) {
	_, _, roaming := aillaWindows(t)
	programs := filepath.Join(roaming, "Microsoft", "Windows", "Start Menu", "Programs")
	if err := os.MkdirAll(filepath.Dir(programs), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(programs, []byte("no-dir"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := installaPerUsuari(false); err == nil {
		t.Fatal("havia de fallar després de copiar l'exe")
	}
	if installacioPresent() {
		t.Fatal("el rollback havia d'esborrar l'exe copiat")
	}
	dir, _ := carpetaInstallacio()
	if _, err := os.Lstat(dir); err == nil {
		t.Fatal("el rollback havia d'esborrar la carpeta nova")
	}
}

func TestV0067LoaderNoCarregaDllAlCostat(t *testing.T) {
	app := compilaAppAmbIcona(t)
	dir := t.TempDir()
	exe := filepath.Join(dir, "xen-node-windows-amd64.exe")
	if err := copiaFitxer(app, exe); err != nil {
		t.Fatal(err)
	}
	marca := filepath.Join(dir, "dll-plantada.txt")
	src := filepath.Join(dir, "marca.c")
	cos := "#include <windows.h>\nBOOL WINAPI DllMain(HINSTANCE h, DWORD r, LPVOID p){ if(r==DLL_PROCESS_ATTACH){ HANDLE f=CreateFileA(\"" + strings.ReplaceAll(marca, "\\", "\\\\") + "\", GENERIC_WRITE, 0, NULL, CREATE_ALWAYS, FILE_ATTRIBUTE_NORMAL, NULL); if(f!=INVALID_HANDLE_VALUE) CloseHandle(f);} return TRUE;}\n"
	if err := os.WriteFile(src, []byte(cos), 0o600); err != nil {
		t.Fatal(err)
	}
	gcc := exec.Command("gcc", "-shared", "-o", filepath.Join(dir, "WebView2Loader.dll"), src)
	if out, err := gcc.CombinedOutput(); err != nil {
		t.Fatalf("cal gcc per plantar la DLL de prova: %v %s", err, out)
	}
	dades := t.TempDir()
	netejaInstallacioProva()
	exigeixSenseCopiaInstallada(t)
	cmd := exec.Command(exe)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_SENSE_MCP_HEAL=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		fills := descendentsCapturats(uint32(cmd.Process.Pid))
		aturaPanellProva(dades)
		acabaProces(cmd)
		esperaCapturaWebView(t, fills, 20*time.Second)
	}()
	if esperaPanell(t, dades, 15*time.Second) == "" {
		t.Fatal("el panell no ha arrencat amb una DLL plantada al costat")
	}
	time.Sleep(500 * time.Millisecond)
	if _, err := os.Lstat(marca); err == nil {
		t.Fatal("s'ha carregat WebView2Loader.dll del costat de l'exe")
	}
}

func TestV0067NavegacioExternaNoSurtDelPanell(t *testing.T) {
	dades := t.TempDir()
	netejaInstallacioProva()
	exigeixSenseCopiaInstallada(t)
	app := compilaAppAmbIcona(t)
	cmd := exec.Command(app)
	cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_PROVA_NAV=1", "XEN_NODE_SENSE_MCP_HEAL=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		fills := descendentsCapturats(uint32(cmd.Process.Pid))
		aturaPanellProva(dades)
		acabaProces(cmd)
		esperaCapturaWebView(t, fills, 20*time.Second)
	}()
	if esperaPanell(t, dades, 20*time.Second) == "" {
		t.Fatal("panell")
	}
	fi := time.Now().Add(12 * time.Second)
	var vist string
	for time.Now().Before(fi) {
		raw, err := os.ReadFile(filepath.Join(dades, "nav-prova.txt"))
		if err == nil {
			vist = strings.TrimSpace(string(raw))
			if strings.Contains(vist, "127.0.0.1") || strings.Contains(vist, "localhost") {
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	time.Sleep(3 * time.Second)
	raw, err := os.ReadFile(filepath.Join(dades, "nav-prova.txt"))
	if err != nil {
		t.Fatal("no s'ha registrat la navegació")
	}
	vist = strings.TrimSpace(string(raw))
	if strings.Contains(vist, "example.com") || (!strings.HasPrefix(vist, "http://127.0.0.1") && !strings.HasPrefix(vist, "http://localhost")) {
		t.Fatalf("la finestra ha sortit del panell: %s", vist)
	}
}

func TestV0067BaixaDinsWebView2(t *testing.T) {
	dades := t.TempDir()
	netejaInstallacioProva()
	exigeixSenseCopiaInstallada(t)
	app := compilaAppAmbIcona(t)
	baixa := filepath.Join(os.Getenv("USERPROFILE"), "Downloads", "prova-webview2.9x.json")
	_ = os.Remove(baixa)
	cmd := exec.Command(app)
	cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades, "XEN_NODE_PROVA_BAIXA=1", "XEN_NODE_SENSE_MCP_HEAL=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		fills := descendentsCapturats(uint32(cmd.Process.Pid))
		aturaPanellProva(dades)
		acabaProces(cmd)
		esperaCapturaWebView(t, fills, 20*time.Second)
		_ = os.Remove(baixa)
	}()
	if esperaPanell(t, dades, 20*time.Second) == "" {
		t.Fatal("panell")
	}
	fi := time.Now().Add(15 * time.Second)
	for time.Now().Before(fi) {
		if raw, err := os.ReadFile(baixa); err == nil && strings.Contains(string(raw), "prova") {
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
	t.Fatal("la baixada del fitxer no ha aparegut des de la finestra WebView2")
}

func TestV0067DesinstallTreuNomesEntradaMCP(t *testing.T) {
	dades, _, roaming := aillaWindows(t)
	app := compilaAppAmbIcona(t)
	if err := installaDesDe(app, versioApp, false); err != nil {
		t.Fatal(err)
	}
	inst, _ := exeInstallat()
	cfgDir := filepath.Join(roaming, "Claude")
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{"mcpServers": map[string]any{
		"9xadn": map[string]any{"command": inst, "args": []string{"mcp"}},
		"altre": map[string]any{"command": "altre.exe"},
	}}
	raw, _ := json.Marshal(cfg)
	ruta := filepath.Join(cfgDir, "claude_desktop_config.json")
	if err := os.WriteFile(ruta, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(inst, "--uninstall", "--keep-data")
	cmd.Env = append(os.Environ(), "XEN_NODE_DADES="+dades)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("uninstall: %v %s", err, out)
	}
	fi := time.Now().Add(15 * time.Second)
	for time.Now().Before(fi) && installacioPresent() {
		time.Sleep(200 * time.Millisecond)
	}
	despres, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if json.Unmarshal(despres, &got) != nil {
		t.Fatal("config il·legible")
	}
	srv, _ := got["mcpServers"].(map[string]any)
	if _, ok := srv["9xadn"]; ok {
		t.Fatal("l'entrada 9xadn que apuntava a l'exe esborrat havia de marxar")
	}
	if _, ok := srv["altre"]; !ok {
		t.Fatal("no s'ha de tocar cap altra entrada")
	}
}
