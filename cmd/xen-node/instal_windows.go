//go:build windows && !js

package main

// Instal·lació per usuari, sense administrador:
//   %LOCALAPPDATA%\Programs\9xADN\9xADN.exe
//   drecera al menú Inici de l'usuari
//   HKCU\...\Uninstall\9xADN
// Cap icona a l'escriptori. Les dades continuen a %LOCALAPPDATA%\9xADN.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func preparaAppWindows() {
	// Per monitor: la finestra i la icona es mesuren en píxels reals.
	user32 := windows.NewLazySystemDLL("user32.dll")
	_, _, _ = user32.NewProc("SetProcessDpiAwarenessContext").Call(^uintptr(3)) // PER_MONITOR_AWARE_V2 = -4
	shell32 := windows.NewLazySystemDLL("shell32.dll")
	_, _, _ = shell32.NewProc("SetCurrentProcessExplicitAppUserModelID").Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(appUserModelID))))
}

func carpetaInstallacio() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" || !filepath.IsAbs(base) {
		return "", errors.New("LOCALAPPDATA")
	}
	return filepath.Join(base, "Programs", "9xADN"), nil
}

func exeInstallat() (string, error) {
	dir, err := carpetaInstallacio()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, nomExeInstallat), nil
}

func carpetaInstallacioVisible() string {
	dir, err := carpetaInstallacio()
	if err != nil {
		return ""
	}
	return dir
}

func installacioPresent() bool {
	exe, err := exeInstallat()
	if err != nil {
		return false
	}
	fi, err := os.Lstat(exe)
	return err == nil && fi.Mode().IsRegular()
}

func camiDreceraInici() (string, error) {
	appdata := os.Getenv("APPDATA")
	if appdata == "" || !filepath.IsAbs(appdata) {
		return "", errors.New("APPDATA")
	}
	return filepath.Join(appdata, "Microsoft", "Windows", "Start Menu", "Programs", "9xADN.lnk"), nil
}

func versioInstallada() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, clauDesinstallar, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue("DisplayVersion")
	if err != nil {
		return ""
	}
	return v
}

func engegadaActiva() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, clauEngegada, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(valorEngegada)
	return err == nil && strings.TrimSpace(v) != ""
}

func desaEngegada(activa bool) error {
	if !installacioPresent() {
		if !activa {
			return nil
		}
		return errors.New("no installat")
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, clauEngegada, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !activa {
		_ = k.DeleteValue(valorEngegada)
		return nil
	}
	exe, err := exeInstallat()
	if err != nil {
		return err
	}
	return k.SetStringValue(valorEngegada, `"`+exe+`" --safata`)
}

func executableActual() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	abs, err := filepath.Abs(exe)
	if err != nil {
		return exe
	}
	return abs
}

func executableMCPPreferit() string {
	if exe, err := exeInstallat(); err == nil && installacioPresent() {
		return exe
	}
	return ""
}

type rollbackInstall struct {
	dirNou      bool
	exeNou      bool
	drecera     bool
	clauNova    bool
	engegada    bool
	exeAnterior []byte
	versioAnt   string
}

func (r rollbackInstall) desfetes() {
	if r.engegada {
		_ = desaEngegada(false)
	}
	if r.clauNova {
		_ = registry.DeleteKey(registry.CURRENT_USER, clauDesinstallar)
	} else if r.versioAnt != "" {
		_ = escriuClauDesinstallar(r.versioAnt)
	}
	if r.drecera {
		if p, err := camiDreceraInici(); err == nil {
			_ = os.Remove(p)
		}
	}
	exe, err := exeInstallat()
	if err != nil {
		return
	}
	if r.exeAnterior != nil {
		_ = os.WriteFile(exe, r.exeAnterior, 0o700)
		return
	}
	if r.exeNou {
		_ = os.Remove(exe)
		_ = os.Remove(exe + ".old")
	}
	if r.dirNou {
		dir, _ := carpetaInstallacio()
		_ = os.Remove(dir)
	}
}

func copiaFitxer(origen, desti string) error {
	in, err := os.Open(origen)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := desti + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o700)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	cerr := out.Close()
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if cerr != nil {
		_ = os.Remove(tmp)
		return cerr
	}
	if err := os.Rename(tmp, desti); err != nil {
		// Windows no deixa sobreescriure un .exe en execució: es reanomena.
		_ = os.Remove(desti + ".old")
		if err2 := os.Rename(desti, desti+".old"); err2 == nil {
			if err3 := os.Rename(tmp, desti); err3 == nil {
				return nil
			}
			_ = os.Rename(desti+".old", desti)
		}
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func installaPerUsuari(engegada bool) error {
	return installaDesDe(executableActual(), versioApp, engegada)
}

func installaDesDe(origen, versio string, engegada bool) error {
	dir, err := carpetaInstallacio()
	if err != nil {
		return err
	}
	exe, err := exeInstallat()
	if err != nil {
		return err
	}
	rb := rollbackInstall{}
	if _, err := os.Lstat(dir); errors.Is(err, os.ErrNotExist) {
		rb.dirNou = true
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if raw, err := os.ReadFile(exe); err == nil {
		rb.exeAnterior = raw
		rb.versioAnt = versioInstallada()
	} else {
		rb.exeNou = true
	}
	if !mateixExecutable(origen, exe) {
		if err := copiaFitxer(origen, exe); err != nil {
			rb.desfetes()
			return err
		}
	}
	drecera, err := camiDreceraInici()
	if err != nil {
		rb.desfetes()
		return err
	}
	if _, err := os.Lstat(drecera); errors.Is(err, os.ErrNotExist) {
		rb.drecera = true
	}
	if err := os.MkdirAll(filepath.Dir(drecera), 0o700); err != nil {
		rb.desfetes()
		return err
	}
	if err := creaDrecera(drecera, exe, dir); err != nil {
		rb.desfetes()
		return err
	}
	if versioInstallada() == "" {
		rb.clauNova = true
	}
	if err := escriuClauDesinstallar(versio); err != nil {
		rb.desfetes()
		return err
	}
	if engegada {
		if err := desaEngegada(true); err != nil {
			rb.engegada = true
			rb.desfetes()
			return err
		}
	}
	_ = os.Remove(exe + ".tmp")
	return nil
}

func escriuClauDesinstallar(versio string) error {
	exe, err := exeInstallat()
	if err != nil {
		return err
	}
	dir, err := carpetaInstallacio()
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, clauDesinstallar, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	_ = k.SetStringValue("DisplayName", "9xADN")
	_ = k.SetStringValue("DisplayVersion", versio)
	_ = k.SetStringValue("Publisher", "Albert Garcia Pujadas")
	_ = k.SetStringValue("InstallLocation", dir)
	_ = k.SetStringValue("DisplayIcon", exe)
	_ = k.SetStringValue("UninstallString", `"`+exe+`" --uninstall`)
	_ = k.SetDWordValue("NoModify", 1)
	_ = k.SetDWordValue("NoRepair", 1)
	_ = k.SetDWordValue("EstimatedSize", midaExeKB(exe))
	return nil
}

func midaExeKB(exe string) uint32 {
	fi, err := os.Stat(exe)
	if err != nil {
		return 0
	}
	return uint32(fi.Size() / 1024)
}

func relleuCapInstallat() {
	exe, err := exeInstallat()
	if err != nil || !installacioPresent() {
		return
	}
	if mateixExecutable(executableActual(), exe) {
		return
	}
	cmd := exec.Command(exe)
	amagaOrdre(cmd)
	if err := cmd.Start(); err == nil {
		go func() { _ = cmd.Wait() }()
	}
	finestraMu.Lock()
	stop := aturaApp
	finestraMu.Unlock()
	if stop != nil {
		stop()
	}
}

func resolActualitzacioWindows(arrel, casa string) (rellançat bool, err error) {
	jo := executableActual()
	inst, err := exeInstallat()
	if err != nil {
		return false, nil
	}
	if !installacioPresent() {
		return false, nil
	}
	if mateixExecutable(jo, inst) {
		return false, nil
	}
	instVer := versioInstallada()
	if instVer == "" {
		instVer = "0.0.0"
	}
	cmp := comparaVersioApp(versioApp, instVer)
	if cmp < 0 {
		// Mai una baixada silenciosa: s'obre la còpia instal·lada.
		return true, arrencaInstallat(inst, false)
	}
	if cmp > 0 {
		if err := installaDesDe(jo, versioApp, engegadaActiva()); err != nil {
			return false, err
		}
		_ = tancaInstanciaSiCal(casa, arrel)
		return true, arrencaInstallat(inst, false)
	}
	// Mateixa versió, un altre camí (p. ex. Baixades): s'obre la instal·lada.
	return true, arrencaInstallat(inst, false)
}

func arrencaInstallat(exe string, safata bool) error {
	args := []string{}
	if safata {
		args = append(args, "--safata")
	}
	cmd := exec.Command(exe, args...)
	amagaOrdre(cmd)
	return cmd.Start()
}

func tancaInstanciaSiCal(casa, arrel string) error {
	u := urlPanellViu(arrel)
	if u == "" {
		vist := sondaPortApp()
		u = vist.URL
	}
	if u == "" {
		return nil
	}
	if !demanaTancaInstancia(casa, u) {
		return errInstanciaAntiga
	}
	if !esperaPanellMort(u) {
		return errors.New("port ocupat")
	}
	return nil
}

func modeDesinstallacio(args []string) int {
	conserva := true
	decideix := true
	for _, a := range args {
		switch a {
		case "--keep-data":
			conserva, decideix = true, false
		case "--delete-data":
			conserva, decideix = false, false
		}
	}
	if decideix {
		casa := ""
		if arrel, err := carpetaDadesApp(); err == nil {
			casa = filepath.Join(arrel, "casa")
		}
		if senseNavegador() {
			return 0
		}
		tria, ok := preguntaConservaDades(llenguaCasa(casa))
		if !ok {
			return 0
		}
		conserva = tria
	}
	// Windows no deixa esborrar l'exe que s'està executant. La desinstal·lació
	// des de la llista d'aplicacions arrenca una còpia temporal i surt.
	if exe, err := exeInstallat(); err == nil && mateixExecutable(executableActual(), exe) && os.Getenv("XEN_NODE_UNINSTALL_TEMP") == "" {
		pas := []string{"--delete-data"}
		if conserva {
			pas = []string{"--keep-data"}
		}
		return desinstallDesDeCopia(pas)
	}
	if arrel, err := carpetaDadesApp(); err == nil {
		casa := filepath.Join(arrel, "casa")
		_ = tancaInstanciaSiCal(casa, arrel)
		if !conserva {
			_ = os.RemoveAll(arrel)
		}
	}
	_ = desaEngegada(false)
	_ = registry.DeleteKey(registry.CURRENT_USER, clauDesinstallar)
	if p, err := camiDreceraInici(); err == nil {
		_ = os.Remove(p)
	}
	if exe, err := exeInstallat(); err == nil {
		_ = os.Remove(exe)
		_ = os.Remove(exe + ".old")
		_ = os.Remove(exe + ".tmp")
		if dir, err := carpetaInstallacio(); err == nil {
			_ = os.Remove(dir)
		}
	}
	return 0
}

func desinstallDesDeCopia(args []string) int {
	jo := executableActual()
	tmp := filepath.Join(os.TempDir(), "9xadn-desinstall.exe")
	if err := copiaFitxer(jo, tmp); err != nil {
		return 1
	}
	cmd := exec.Command(tmp, append([]string{"--uninstall"}, args...)...)
	cmd.Env = append(os.Environ(), "XEN_NODE_UNINSTALL_TEMP=1")
	amagaOrdre(cmd)
	err := cmd.Run()
	_ = os.Remove(tmp)
	if err != nil {
		return 1
	}
	return 0
}

func preguntaConservaDades(lang string) (conserva bool, ok bool) {
	pregunta, _, _ := textosDesinstallacio(lang)
	user32 := syscall.NewLazyDLL("user32.dll")
	t, err1 := syscall.UTF16PtrFromString(pregunta)
	c, err2 := syscall.UTF16PtrFromString("9xADN")
	if err1 != nil || err2 != nil {
		return true, true
	}
	const (
		mbYesNoCancel  = 0x00000003
		mbIconQuestion = 0x00000020
		mbDefButton1   = 0x00000000
		idYes          = 6
		idNo           = 7
	)
	r, _, _ := user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), mbYesNoCancel|mbIconQuestion|mbDefButton1)
	switch r {
	case idYes:
		return true, true
	case idNo:
		return false, true
	default:
		return true, false
	}
}

func marcaAvisNavegador(casa string) {
	arrel := arrelDeCasa(casa)
	e := llegeixEstatWindows(arrel)
	e.AvisNavegador = true
	e.FinestraPropia = false
	_ = desaEstatWindows(arrel, e)
	navegadorFallback.Store(true)
}

func creaDrecera(lnk, exe, dirTreball string) error {
	ole32 := windows.NewLazySystemDLL("ole32.dll")
	_, _, _ = ole32.NewProc("CoInitializeEx").Call(0, 0)
	var punk uintptr
	clsid := windows.GUID{Data1: 0x00021401, Data2: 0, Data3: 0, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iid := windows.GUID{Data1: 0x000214F9, Data2: 0, Data3: 0, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	hr, _, _ := ole32.NewProc("CoCreateInstance").Call(
		uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&punk)))
	if hr != 0 || punk == 0 {
		return fmt.Errorf("drecera: CoCreateInstance 0x%x", hr)
	}
	defer syscall.SyscallN(vtable(punk, 2), punk)                                                     // Release
	if err := oleCall(punk, 20, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(exe)))); err != nil { // SetPath
		return err
	}
	_ = oleCall(punk, 9, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(dirTreball)))) // SetWorkingDirectory
	_ = oleCall(punk, 17, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(exe))), 0)    // SetIconLocation
	_ = oleCall(punk, 7, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("9xADN"))))    // SetDescription
	posaAppUserModelID(punk)
	iidPF := windows.GUID{Data1: 0x0000010b, Data2: 0, Data3: 0, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	var pf uintptr
	if err := oleCallQI(punk, &iidPF, &pf); err != nil {
		return err
	}
	defer syscall.SyscallN(vtable(pf, 2), pf)
	return oleCall(pf, 6, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(lnk))), 1) // Save
}

func posaAppUserModelID(shellLink uintptr) {
	iidPS := windows.GUID{Data1: 0x886d8eeb, Data2: 0x8cf2, Data3: 0x4446, Data4: [8]byte{0x8d, 0x02, 0xcd, 0xba, 0x1d, 0xbd, 0xcf, 0x99}}
	var ps uintptr
	if oleCallQI(shellLink, &iidPS, &ps) != nil || ps == 0 {
		return
	}
	defer syscall.SyscallN(vtable(ps, 2), ps)
	pkey := struct {
		fmtid windows.GUID
		pid   uint32
	}{windows.GUID{Data1: 0x9F4C2855, Data2: 0x9F79, Data3: 0x4B39, Data4: [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}, 5}
	pv := propVariantString(appUserModelID)
	_, _, _ = syscall.SyscallN(vtable(ps, 6), ps, uintptr(unsafe.Pointer(&pkey)), uintptr(unsafe.Pointer(&pv))) // SetValue
	_, _, _ = syscall.SyscallN(vtable(ps, 7), ps)                                                               // Commit
}

type propVariant struct {
	Vt        uint16
	Reserved1 uint16
	Reserved2 uint16
	Reserved3 uint16
	Data      uintptr
	Data2     uintptr
}

func propVariantString(s string) propVariant {
	p, _ := syscall.UTF16PtrFromString(s)
	return propVariant{Vt: 31, Data: uintptr(unsafe.Pointer(p))} // VT_LPWSTR
}

func vtable(obj uintptr, idx uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	return *(*uintptr)(unsafe.Pointer(vtbl + idx*unsafe.Sizeof(uintptr(0))))
}

func oleCall(obj uintptr, idx uintptr, args ...uintptr) error {
	all := append([]uintptr{obj}, args...)
	hr, _, _ := syscall.SyscallN(vtable(obj, idx), all...)
	if hr != 0 {
		return fmt.Errorf("ole 0x%x", hr)
	}
	return nil
}

func oleCallQI(obj uintptr, iid *windows.GUID, out *uintptr) error {
	hr, _, _ := syscall.SyscallN(vtable(obj, 0), obj, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(out)))
	if hr != 0 {
		return fmt.Errorf("qi 0x%x", hr)
	}
	return nil
}
