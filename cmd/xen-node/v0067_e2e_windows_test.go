//go:build windows && !js

package main

// Camí instal·lat de debò al runner Windows: finestra WebView2, POST
// d'instal·lació (el mateix que el botó), rellanç des de
// %LOCALAPPDATA%\Programs\9xADN\9xADN.exe, tancar cap a la safata,
// rellanç que enfoca, i desinstal·lació des de l'exe instal·lat.
//
// Crides reals de Windows: registre HKCU, drecera COM, CreateWindow,
// GetWindowRect, GetMonitorInfo, WM_GETICON, WM_CLOSE, QueryFullProcessImageName.
// No hi ha dobles. XEN_NODE_SENSE_MCP_HEAL evita tocar configuracions MCP
// de l'usuari del runner; la instal·lació i la finestra no es simulen.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func TestV0067CamiInstallatFinestraSafataIDesinstallacio(t *testing.T) {
	dades := t.TempDir()
	t.Setenv("XEN_NODE_DADES", dades)
	// Escriptori propi: una altra prova pot haver deixat XEN_NODE_ESCRIPTORI
	// apuntant a una carpeta temporal ja esborrada.
	deskProva := filepath.Join(t.TempDir(), "Desktop")
	if err := os.MkdirAll(deskProva, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XEN_NODE_ESCRIPTORI", deskProva)
	t.Cleanup(func() {
		tancaCopiaInstalladaPerCami(t)
		tancaCopiaInstalladaProva(t, dades)
		netejaInstallacioProva()
	})
	netejaInstallacioProva()
	exigeixSenseCopiaInstallada(t)
	app := compilaAppAmbIcona(t)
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
		fills := descendentsCapturats(uint32(cru.Process.Pid))
		_ = cru.Process.Kill()
		_, _ = cru.Process.Wait()
		esperaCapturaWebView(t, fills, 20*time.Second)
		tancaCopiaInstalladaPerCami(t)
	}()

	u := esperaPanell(t, dades, 20*time.Second)
	if u == "" {
		t.Fatal("el .exe sense instal·lar no ha obert el panell")
	}
	hwnd := esperaFinestra(t, uint32(cru.Process.Pid), 15*time.Second)
	if hwnd == 0 {
		t.Fatal("no hi ha finestra pròpia del .exe sense instal·lar")
	}
	if v, err := webviewloader.GetInstalledVersion(); err == nil && strings.TrimSpace(v) != "" {
		resp, err := http.Get(strings.TrimSuffix(u, "/") + "/api/windows")
		if err != nil {
			t.Fatal(err)
		}
		var vista struct {
			AvisNavegador bool `json:"avis_navegador"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&vista)
		_ = resp.Body.Close()
		if vista.AvisNavegador {
			t.Fatal("WebView2 és disponible i 9xADN ha obert el navegador")
		}
	}
	esperaFinestraDinsAreaUtil(t, hwnd)
	comprovaIconaFinestra(t, hwnd)
	comprovaExeTeIcona(t, app)

	postaPanell(t, dades, u, "/api/windows/install", `{"engegada":false}`)

	inst, err := exeInstallat()
	if err != nil {
		t.Fatal(err)
	}
	volgut := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "9xADN", "9xADN.exe")
	if !strings.EqualFold(inst, volgut) {
		t.Fatalf("camí instal·lat %s, volgut %s", inst, volgut)
	}
	if esperaPanell(t, dades, 20*time.Second) == "" {
		t.Fatal("després d'instal·lar, el panell no ha tornat")
	}
	pidInst := esperaProces(t, inst, 20*time.Second)
	if pidInst == 0 {
		t.Fatal("l'app no s'ha rellançat des de la còpia instal·lada")
	}
	hwnd = esperaFinestra(t, pidInst, 15*time.Second)
	if hwnd == 0 {
		t.Fatal("la còpia instal·lada no ha obert la finestra")
	}
	if !esperaVisible(hwnd, true, 8*time.Second) {
		t.Fatal("la còpia instal·lada ha d'ensenyar la finestra sense cap altra acció")
	}
	if cami := camiProces(pidInst); !mateixExecutable(cami, inst) {
		t.Fatalf("la finestra no és del procés instal·lat: %s", cami)
	}
	esperaFinestraDinsAreaUtil(t, hwnd)
	comprovaIconaFinestra(t, hwnd)
	comprovaExeTeIcona(t, inst)

	lnk, _ := camiDreceraInici()
	if _, err := os.Lstat(lnk); err != nil {
		t.Fatalf("drecera del menú Inici: %v", err)
	}
	desk, err := camiIconaEscriptori()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(desk); err != nil {
		t.Fatalf("drecera de l'escriptori: %v", err)
	}
	if desti, err := destiDrecera(desk); err != nil || !mateixExecutable(desti, inst) {
		t.Fatalf("la drecera de l'escriptori ha d'apuntar a %s: %s %v", inst, desti, err)
	}

	_, _, _ = windows.NewLazySystemDLL("user32.dll").NewProc("PostMessageW").Call(hwnd, 0x0010, 0, 0) // WM_CLOSE
	if !esperaVisible(hwnd, false, 5*time.Second) {
		t.Fatal("tancar la finestra l'havia d'amagar")
	}
	if !finestraExisteix(hwnd) {
		t.Fatal("tancar la finestra no pot destruir-la")
	}
	if urlPanellViu(dades) == "" {
		t.Fatal("tancar la finestra no pot aturar el procés de la safata")
	}
	if camiProces(pidInst) == "" {
		t.Fatal("el procés instal·lat ha mort en tancar la finestra")
	}

	rell := exec.Command(inst)
	rell.Env = env
	out, err := surtAbans(rell, 12*time.Second)
	if err != nil {
		t.Fatalf("rellanç de la còpia instal·lada: %v %s procés viu=%v panell=%s", err, out, camiProces(pidInst) != "", urlPanellViu(dades))
	}
	if !esperaVisible(hwnd, true, 8*time.Second) {
		t.Fatalf("el rellanç havia d'ensenyar la finestra existent: procés viu=%v finestra=%v sortida=%s", camiProces(pidInst) != "", finestraDelProces(pidInst), out)
	}
	if urlPanellViu(dades) == "" {
		t.Fatal("el rellanç no pot matar la instància")
	}

	des := exec.Command(inst, "--uninstall", "--keep-data")
	des.Env = append(append([]string{}, env...), "XEN_NODE_SENSE_NAVEGADOR=1")
	if err := des.Start(); err != nil {
		t.Fatal(err)
	}
	codi, acabat := esperaDesinstalladorTemporal(t, 25*time.Second)
	_ = des.Wait()
	if !acabat {
		t.Fatal("la còpia temporal de desinstal·lació no ha acabat")
	}
	fi := time.Now().Add(15 * time.Second)
	for time.Now().Before(fi) && installacioPresent() {
		time.Sleep(200 * time.Millisecond)
	}
	if installacioPresent() {
		t.Fatalf("la desinstal·lació havia d'esborrar l'exe instal·lat: codi=%d", codi)
	}
	if _, err := os.Lstat(lnk); err == nil {
		t.Fatal("la drecera del menú Inici havia de marxar")
	}
	if _, err := os.Lstat(desk); err == nil {
		t.Fatal("la drecera de l'escriptori havia de marxar")
	}
	if _, err := registry.OpenKey(registry.CURRENT_USER, clauDesinstallar, registry.QUERY_VALUE); err == nil {
		t.Fatal("la clau de desinstal·lació havia de marxar")
	}
	if _, err := os.Lstat(filepath.Join(dades, "casa")); err != nil {
		t.Fatal("conservar dades: la carpeta de dades havia de quedar")
	}
}

func compilaAppAmbIcona(t *testing.T) string {
	t.Helper()
	return compilaAppAmbIconaEtiqueta(t, "")
}

func compilaAppAmbIconaEtiqueta(t *testing.T, etiqueta string) string {
	t.Helper()
	res := exec.Command("go", "run", "../../tools/winres", "-version", versioApp, "-ico", "../../assets/windows/9xadn.ico", "-out", "rsrc_windows_amd64.syso")
	res.Dir = "."
	if out, err := res.CombinedOutput(); err != nil {
		t.Fatalf("winres: %v %s", err, out)
	}
	app := filepath.Join(t.TempDir(), "xen-node-windows-amd64.exe")
	args := []string{"build", "-o", app}
	if etiqueta != "" {
		args = append(args, "-tags", etiqueta)
	}
	args = append(args, ".")
	build := exec.Command("go", args...)
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	return app
}

func postaPanell(t *testing.T, dades, base, ruta, cos string) {
	t.Helper()
	base = strings.TrimSuffix(base, "/")
	req, err := http.NewRequest(http.MethodPost, base+ruta, bytes.NewBufferString(cos))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", base)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d %s", ruta, resp.StatusCode, b)
	}
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	_ = dades
}

func surtAbans(cmd *exec.Cmd, limit time.Duration) ([]byte, error) {
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Start(); err != nil {
		return out.Bytes(), err
	}
	fet := make(chan error, 1)
	go func() { fet <- cmd.Wait() }()
	select {
	case err := <-fet:
		return out.Bytes(), err
	case <-time.After(limit):
		_ = cmd.Process.Kill()
		<-fet
		return out.Bytes(), errors.New("el procés no ha sortit a temps")
	}
}

func esperaFinestra(t *testing.T, pid uint32, d time.Duration) uintptr {
	t.Helper()
	fi := time.Now().Add(d)
	for time.Now().Before(fi) {
		if h := finestraDelProces(pid); h != 0 {
			return h
		}
		time.Sleep(200 * time.Millisecond)
	}
	return 0
}

func finestraDelProces(pid uint32) uintptr {
	user32 := windows.NewLazySystemDLL("user32.dll")
	var trobat uintptr
	cb := windows.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var p uint32
		_, _, _ = user32.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&p)))
		if p != pid {
			return 1
		}
		tit := titolFinestra(hwnd)
		if strings.HasPrefix(tit, "9xADN") {
			trobat = hwnd
			return 0
		}
		return 1
	})
	_, _, _ = user32.NewProc("EnumWindows").Call(cb, 0)
	return trobat
}

func titolFinestra(hwnd uintptr) string {
	user32 := windows.NewLazySystemDLL("user32.dll")
	buf := make([]uint16, 256)
	n, _, _ := user32.NewProc("GetWindowTextW").Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

func esperaFinestraDinsAreaUtil(t *testing.T, hwnd uintptr) {
	t.Helper()
	fi := time.Now().Add(5 * time.Second)
	for time.Now().Before(fi) {
		if finestraDinsAreaUtil(hwnd) {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	comprovaFinestraDinsAreaUtil(t, hwnd)
}

func finestraDinsAreaUtil(hwnd uintptr) bool {
	user32 := windows.NewLazySystemDLL("user32.dll")
	var rc rectWin
	ok, _, _ := user32.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	if ok == 0 {
		return false
	}
	var mi monitorInfo
	mi.Size = uint32(unsafe.Sizeof(mi))
	mon, _, _ := user32.NewProc("MonitorFromWindow").Call(hwnd, 2)
	ok, _, _ = user32.NewProc("GetMonitorInfoW").Call(mon, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		return false
	}
	w := mi.Work
	return rc.Left >= w.Left && rc.Top >= w.Top && rc.Right <= w.Right && rc.Bottom <= w.Bottom
}

func comprovaFinestraDinsAreaUtil(t *testing.T, hwnd uintptr) {
	t.Helper()
	user32 := windows.NewLazySystemDLL("user32.dll")
	var rc rectWin
	ok, _, _ := user32.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	if ok == 0 {
		t.Fatal("GetWindowRect")
	}
	var mi monitorInfo
	mi.Size = uint32(unsafe.Sizeof(mi))
	mon, _, _ := user32.NewProc("MonitorFromWindow").Call(hwnd, 2)
	ok, _, _ = user32.NewProc("GetMonitorInfoW").Call(mon, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		t.Fatal("GetMonitorInfo")
	}
	w := mi.Work
	if rc.Left < w.Left || rc.Top < w.Top || rc.Right > w.Right || rc.Bottom > w.Bottom {
		t.Fatalf("finestra fora de l'àrea útil: finestra %+v àrea %+v", rc, w)
	}
}

func comprovaIconaFinestra(t *testing.T, hwnd uintptr) {
	t.Helper()
	user32 := windows.NewLazySystemDLL("user32.dll")
	fi := time.Now().Add(5 * time.Second)
	for time.Now().Before(fi) {
		gran, _, _ := user32.NewProc("SendMessageW").Call(hwnd, 0x007F, 1, 0) // WM_GETICON, ICON_BIG
		petita, _, _ := user32.NewProc("SendMessageW").Call(hwnd, 0x007F, 0, 0)
		classe, _, _ := user32.NewProc("GetClassLongPtrW").Call(hwnd, ^uintptr(13)) // GCLP_HICON
		if gran != 0 || petita != 0 || classe != 0 {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatal("la finestra no té icona pròpia")
}

func comprovaExeTeIcona(t *testing.T, exe string) {
	t.Helper()
	p, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		t.Fatal(err)
	}
	var gran, petita uintptr
	n, _, _ := windows.NewLazySystemDLL("shell32.dll").NewProc("ExtractIconExW").Call(
		uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&gran)), uintptr(unsafe.Pointer(&petita)), 1)
	if n == 0 || (gran == 0 && petita == 0) {
		t.Fatalf("%s no porta la icona de 9xADN", exe)
	}
}

func finestraExisteix(hwnd uintptr) bool {
	ok, _, _ := windows.NewLazySystemDLL("user32.dll").NewProc("IsWindow").Call(hwnd)
	return ok != 0
}

func esperaVisible(hwnd uintptr, visible bool, d time.Duration) bool {
	user32 := windows.NewLazySystemDLL("user32.dll")
	fi := time.Now().Add(d)
	for time.Now().Before(fi) {
		v, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd)
		if (v != 0) == visible {
			return true
		}
		time.Sleep(150 * time.Millisecond)
	}
	return false
}

func esperaProces(t *testing.T, exe string, d time.Duration) uint32 {
	t.Helper()
	fi := time.Now().Add(d)
	for time.Now().Before(fi) {
		if pid := pidAmbExe(exe); pid != 0 {
			return pid
		}
		time.Sleep(200 * time.Millisecond)
	}
	return 0
}

func pidAmbExe(exe string) uint32 {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if windows.Process32First(snap, &pe) != nil {
		return 0
	}
	for {
		pid := pe.ProcessID
		if pid != 0 && mateixExecutable(camiProces(pid), exe) {
			return pid
		}
		if windows.Process32Next(snap, &pe) != nil {
			return 0
		}
	}
}

type procesCapturat struct {
	pid   uint32
	ppid  uint32
	creat uint64
}

func tempsCreacio(pid uint32) uint64 {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	var creat, sortida, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &creat, &sortida, &kernel, &user); err != nil {
		return 0
	}
	return uint64(creat.HighDateTime)<<32 | uint64(creat.LowDateTime)
}

func descendentsProces(arrel uint32) []uint32 {
	var out []uint32
	for _, p := range descendentsCapturats(arrel) {
		out = append(out, p.pid)
	}
	return out
}

func descendentsCapturats(arrel uint32) []procesCapturat {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	fills := map[uint32][]uint32{}
	pares := map[uint32]uint32{}
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if windows.Process32First(snap, &pe) != nil {
		return nil
	}
	for {
		fills[pe.ParentProcessID] = append(fills[pe.ParentProcessID], pe.ProcessID)
		pares[pe.ProcessID] = pe.ParentProcessID
		if windows.Process32Next(snap, &pe) != nil {
			break
		}
	}
	creatPare := tempsCreacio(arrel)
	var out []procesCapturat
	cua := []uint32{arrel}
	vist := map[uint32]bool{arrel: true}
	for len(cua) > 0 {
		pid := cua[0]
		cua = cua[1:]
		pareCreat := tempsCreacio(pid)
		if pid == arrel {
			pareCreat = creatPare
		}
		for _, fill := range fills[pid] {
			if fill == 0 || vist[fill] {
				continue
			}
			creat := tempsCreacio(fill)
			// Un PID de pare reutilitzat no fa seus els fills del procés anterior.
			if pareCreat != 0 && creat != 0 && creat < pareCreat {
				continue
			}
			vist[fill] = true
			out = append(out, procesCapturat{pid: fill, ppid: pares[fill], creat: creat})
			cua = append(cua, fill)
		}
	}
	return out
}

func pidEncaraViu(pid uint32) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var codi uint32
	if err := windows.GetExitCodeProcess(h, &codi); err != nil {
		return false
	}
	return codi == 259 // STILL_ACTIVE
}

func esperaFillsWebView(t *testing.T, fills []uint32, limit time.Duration) {
	t.Helper()
	captura := make([]procesCapturat, 0, len(fills))
	for _, pid := range fills {
		captura = append(captura, procesCapturat{pid: pid, creat: tempsCreacio(pid)})
	}
	esperaCapturaWebView(t, captura, limit)
}

func esperaCapturaWebView(t *testing.T, fills []procesCapturat, limit time.Duration) {
	t.Helper()
	inici := time.Now()
	fi := inici.Add(limit)
	for time.Now().Before(fi) {
		if len(fillsVius(fills)) == 0 {
			if time.Since(inici) > time.Second {
				t.Logf("els processos de WebView2 han sortit en %s", time.Since(inici).Round(time.Millisecond))
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	queden := fillsVius(fills)
	if len(queden) == 0 {
		return
	}
	for _, p := range queden {
		t.Errorf("WebView2 encara viu: pid=%d ppid=%d creat=%d exe=%s dades=%s", p.pid, p.ppid, p.creat, camiProces(p.pid), dadesWebViewProces(p.pid))
	}
}

func fillsVius(fills []procesCapturat) []procesCapturat {
	var queden []procesCapturat
	for _, p := range fills {
		if p.creat != 0 && tempsCreacio(p.pid) != p.creat {
			continue
		}
		if pidEncaraViu(p.pid) {
			queden = append(queden, p)
		}
	}
	return queden
}

func dadesWebViewProces(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		return ""
	}
	windows.CloseHandle(h)
	out, err := exec.Command("powershell", "-NoProfile", "-Command", "(Get-CimInstance Win32_Process -Filter \"ProcessId = "+strconv.FormatUint(uint64(pid), 10)+"\").CommandLine").Output()
	if err != nil {
		return ""
	}
	linia := string(out)
	const marca = "--user-data-dir="
	i := strings.Index(linia, marca)
	if i < 0 {
		return ""
	}
	resta := strings.TrimSpace(linia[i+len(marca):])
	if strings.HasPrefix(resta, "\"") {
		resta = strings.TrimPrefix(resta, "\"")
		if j := strings.Index(resta, "\""); j >= 0 {
			return resta[:j]
		}
	}
	if j := strings.Index(resta, " --"); j >= 0 {
		return resta[:j]
	}
	return resta
}

func esperaDesinstalladorTemporal(t *testing.T, limit time.Duration) (uint32, bool) {
	t.Helper()
	fi := time.Now().Add(limit)
	var pid uint32
	for time.Now().Before(fi) {
		pid = pidDesinstalladorTemporal()
		if pid != 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if pid == 0 {
		return 0, false
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(h)
	ev, _ := windows.WaitForSingleObject(h, uint32(limit/time.Millisecond))
	if ev != windows.WAIT_OBJECT_0 {
		return 0, false
	}
	var codi uint32
	if err := windows.GetExitCodeProcess(h, &codi); err != nil || codi == 259 {
		return 0, false
	}
	return codi, true
}

func pidDesinstalladorTemporal() uint32 {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if windows.Process32First(snap, &pe) != nil {
		return 0
	}
	for {
		cami := camiProces(pe.ProcessID)
		if strings.Contains(strings.ToLower(cami), "9xadn-desinstall.exe") {
			return pe.ProcessID
		}
		if windows.Process32Next(snap, &pe) != nil {
			return 0
		}
	}
}

func camiProces(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_PATH)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}
