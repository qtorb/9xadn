//go:build windows && !js

package main

// Instal·lació per usuari, sense administrador:
//   %LOCALAPPDATA%\Programs\9xADN\9xADN.exe
//   drecera al menú Inici de l'usuari
//   HKCU\...\Uninstall\9xADN
// Icona a l'escriptori per usuari, activada per defecte. Les dades continuen a %LOCALAPPDATA%\9xADN.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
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
	netejaCopiesDesinstallacio()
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
	if !activa {
		k, err := registry.OpenKey(registry.CURRENT_USER, clauEngegada, registry.SET_VALUE)
		if err != nil {
			if errors.Is(err, registry.ErrNotExist) {
				return nil
			}
			return err
		}
		defer k.Close()
		if err := k.DeleteValue(valorEngegada); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	exe := ""
	if executaEmpaquetat() {
		// Paquet MSIX: l'engegada apunta a la drecera estable del paquet.
		exe = aliasPaquetMCP()
		if exe == "" {
			return errors.New("no installat")
		}
	} else {
		if !installacioPresent() {
			return errors.New("no installat")
		}
		var err error
		if exe, err = exeInstallat(); err != nil {
			return err
		}
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, clauEngegada, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(valorEngegada, `"`+exe+`" --safata`)
}

func executableMCPPreferit() string {
	if executaEmpaquetat() {
		// La còpia fora del paquet: la drecera d'execució de WindowsApps no
		// connecta l'entrada/sortida quan la llança un Claude Desktop empaquetat.
		if c := camiCopiaMCPPaquet(); c != "" {
			return c
		}
		return aliasPaquetMCP()
	}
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

func (r rollbackInstall) desfetes() error {
	var errs []error
	if r.engegada {
		if err := desaEngegada(false); err != nil {
			errs = append(errs, err)
		}
	}
	if r.clauNova {
		if err := registry.DeleteKey(registry.CURRENT_USER, clauDesinstallar); err != nil && !errors.Is(err, registry.ErrNotExist) {
			errs = append(errs, err)
		}
	} else if r.versioAnt != "" {
		if err := escriuClauDesinstallar(r.versioAnt); err != nil {
			errs = append(errs, err)
		}
	}
	if r.drecera {
		if p, err := camiDreceraInici(); err == nil {
			if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, err)
			}
		}
	}
	exe, err := exeInstallat()
	if err != nil {
		return errors.Join(errs...)
	}
	if r.exeAnterior != nil {
		if err := os.WriteFile(exe, r.exeAnterior, 0o700); err != nil {
			errs = append(errs, err)
		}
		return errors.Join(errs...)
	}
	if r.exeNou {
		if err := os.Remove(exe); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
		_ = os.Remove(exe + ".old")
	}
	if r.dirNou {
		dir, _ := carpetaInstallacio()
		if err := os.Remove(dir); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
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
	return installaPerUsuariAmb(engegada, true)
}

func installaPerUsuariAmb(engegada, icona bool) error {
	if err := installaDesDe(executableActual(), versioApp, engegada); err != nil {
		return err
	}
	return aplicaIconaEscriptori(icona, true)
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
			return errors.Join(err, rb.desfetes())
		}
	}
	drecera, err := camiDreceraInici()
	if err != nil {
		return errors.Join(err, rb.desfetes())
	}
	if _, err := os.Lstat(drecera); errors.Is(err, os.ErrNotExist) {
		rb.drecera = true
	}
	if err := os.MkdirAll(filepath.Dir(drecera), 0o700); err != nil {
		return errors.Join(err, rb.desfetes())
	}
	if err := creaDrecera(drecera, exe, dir); err != nil {
		return errors.Join(err, rb.desfetes())
	}
	if versioInstallada() == "" {
		rb.clauNova = true
	}
	if err := escriuClauDesinstallar(versio); err != nil {
		return errors.Join(err, rb.desfetes())
	}
	if engegada {
		if err := desaEngegada(true); err != nil {
			rb.engegada = true
			return errors.Join(err, rb.desfetes())
		}
	}
	_ = os.Remove(exe + ".tmp")
	actualitzaCopiaMCPInstallada(exe, nil)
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
	for _, v := range []struct{ nom, valor string }{
		{"DisplayName", "9xADN"},
		{"DisplayVersion", versio},
		{"Publisher", "Albert Garcia Pujadas"},
		{"InstallLocation", dir},
		{"DisplayIcon", exe},
		{"UninstallString", `"` + exe + `" --uninstall`},
	} {
		if err := k.SetStringValue(v.nom, v.valor); err != nil {
			return err
		}
	}
	if err := k.SetDWordValue("NoModify", 1); err != nil {
		return err
	}
	if err := k.SetDWordValue("NoRepair", 1); err != nil {
		return err
	}
	return k.SetDWordValue("EstimatedSize", midaExeKB(exe))
}

func midaExeKB(exe string) uint32 {
	fi, err := os.Stat(exe)
	if err != nil {
		return 0
	}
	return uint32(fi.Size() / 1024)
}

func arrencaInstallatSiCal() error {
	exe, err := exeInstallat()
	if err != nil || !installacioPresent() {
		return errors.New("no installat")
	}
	if mateixExecutable(executableActual(), exe) {
		return nil
	}
	cmd := exec.Command(exe)
	arrencaAppVisible(cmd)
	tanca := desvinculaSortida(cmd)
	defer tanca()
	if err := cmd.Start(); err != nil {
		return err
	}
	permetPrimerPla(uint32(cmd.Process.Pid))
	go func() { _ = cmd.Wait() }()
	return nil
}

func aturaDespresDelRelleu() {
	finestraMu.Lock()
	stop := aturaApp
	finestraMu.Unlock()
	if stop != nil {
		stop()
	}
}

func relleuCapInstallat() error {
	if err := arrencaInstallatSiCal(); err != nil {
		return err
	}
	aturaDespresDelRelleu()
	return nil
}

func resolActualitzacioWindows(arrel, casa string) (rellançat bool, err error) {
	// Dins d'un paquet MSIX la Store instal·la i actualitza: no es copia mai
	// res a %LOCALAPPDATA%\Programs\9xADN ni s'obre la còpia instal·lada.
	if executaEmpaquetat() {
		return false, nil
	}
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
	vist := sondaInstanciaActiva(arrel)
	switch decideixActualitzacioWindows(versioApp, versioInstallada(), vist.URL != "", vist.Versio) {
	case accioActualitzaRes:
		// Hi ha una instància activa estrictament més nova: no la tanquem
		// ni toquem la còpia instal·lada; el flux normal l'enfocarà.
		return false, nil
	case accioActualitzaSubstitueix:
		// Capturem els processos instal·lats (i fills WebView2) abans de
		// tancar per esperar que surtin de debò abans de substituir el binari.
		vigilats := capturaProcesInstallat(inst)
		defer tancaVigilats(vigilats)
		if err := tancaInstanciaSiCal(casa, arrel); err != nil {
			return false, err
		}
		if len(vigilats) > 0 {
			if err := esperaProcesInstallatAturat(vigilats, tempsEsperaAturada); err != nil {
				if !tancaProcessosInstallatsSegur(vigilats, inst) {
					return false, errInstanciaAntiga
				}
			}
		}
		if err := installaDesDe(jo, versioApp, engegadaActiva()); err != nil {
			return false, err
		}
		e := llegeixEstatWindows(arrel)
		if e.IconaEscriptori != nil {
			_ = aplicaIconaEscriptori(*e.IconaEscriptori, false)
		}
		if err := tancaInstanciaSiCal(casa, arrel); err != nil {
			return false, err
		}
		return true, arrencaInstallat(inst, false)
	default:
		// Mateixa versió o inferior: mai una baixada silenciosa, s'obre la instal·lada.
		return true, arrencaInstallat(inst, false)
	}
}

func arrencaInstallat(exe string, safata bool) error {
	args := []string{}
	if safata {
		args = append(args, "--safata")
	}
	cmd := exec.Command(exe, args...)
	arrencaAppVisible(cmd)
	tanca := desvinculaSortida(cmd)
	defer tanca()
	if err := cmd.Start(); err != nil {
		return err
	}
	permetPrimerPla(uint32(cmd.Process.Pid))
	return nil
}

func tancaInstanciaSiCal(casa, arrel string) error {
	u := sondaInstanciaActiva(arrel).URL
	if u == "" {
		return nil
	}
	inici := time.Now()
	if demanaTancaInstancia(casa, u) && esperaPanellMort(u) {
		fmt.Fprintf(os.Stderr, "port alliberat en %s\n", time.Since(inici).Round(time.Millisecond))
		return nil
	}
	if tancaProcesAnticSegur(u) {
		fmt.Fprintf(os.Stderr, "port alliberat per fallback de SO en %s\n", time.Since(inici).Round(time.Millisecond))
		return nil
	}
	fmt.Fprintf(os.Stderr, "tancament de 9xADN: port encara ocupat després de %s\n", time.Since(inici).Round(time.Millisecond))
	return errInstanciaAntiga
}

// tancaProcessosInstallatsSegur tanca processos instal·lats que segueixin vius
// després de tancar el panell HTTP, verificant hora de creació, SID d'usuari
// i executable exacte abans d'enviar cap senyal o TerminateProcess.
func tancaProcessosInstallatsSegur(vigilats []procesVigilat, inst string) bool {
	const acces = windows.PROCESS_QUERY_LIMITED_INFORMATION | windows.PROCESS_TERMINATE | windows.SYNCHRONIZE
	for _, p := range vigilats {
		if !vigiliatViu(p) {
			continue
		}
		h, err := windows.OpenProcess(acces, false, p.pid)
		if err != nil {
			continue
		}
		func() {
			defer windows.CloseHandle(h)
			if creat, ok := horaCreacio(h); !ok || creat != p.creat {
				return
			}
			if !mateixUsuariHandle(h) {
				return
			}
			if !mateixExecutable(camiDesDeHandle(h), inst) {
				return
			}
			tancaFinestresProcesWindows(p.pid)
			ev, err := windows.WaitForSingleObject(h, uint32(terminiTancamentSuauOS/time.Millisecond))
			if err == nil && ev == windows.WAIT_OBJECT_0 {
				return
			}
			if err := windows.TerminateProcess(h, 0); err == nil {
				_, _ = windows.WaitForSingleObject(h, uint32(terminiTancamentForcatOS/time.Millisecond))
			}
		}()
	}
	return esperaProcesInstallatAturat(vigilats, terminiAlliberaPortOS) == nil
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
			return 2
		}
		tria, ok := preguntaConservaDades(llenguaCasa(casa))
		if !ok {
			return 2
		}
		conserva = tria
	}
	// Windows no deixa esborrar l'exe que s'està executant. La còpia temporal
	// espera que aquest procés surti, i llavors esborra.
	if exe, err := exeInstallat(); err == nil && mateixExecutable(executableActual(), exe) {
		pas := []string{"--delete-data"}
		if conserva {
			pas = []string{"--keep-data"}
		}
		return desinstallDesDeCopia(pas)
	}
	if os.Getenv("XEN_NODE_UNINSTALL_PARE") != "" {
		if err := esperaPareUninstall(); err != nil {
			return fallaDesinstallacio(textDesinstallacio("tancar"))
		}
	}
	netejaCopiesDesinstallacio()
	exe, err := exeInstallat()
	if err != nil {
		return fallaDesinstallacio(textDesinstallacio("exe"))
	}
	// Captura abans de demanar el tancament: si el procés principal ja ha
	// mort, els fills de WebView2 encara es poden esperar pel handle.
	vigilats := capturaProcesInstallat(exe)
	defer tancaVigilats(vigilats)
	// Primer ha de morir el procés instal·lat i els seus fills de WebView2.
	// Si no, no s'esborra res: la clau i la drecera han de quedar per reintentar.
	if arrel, err := carpetaDadesApp(); err == nil {
		casa := filepath.Join(arrel, "casa")
		if err := tancaInstanciaSiCal(casa, arrel); err != nil {
			return fallaDesinstallacio(textDesinstallacio("tancar"))
		}
	}
	iniciTanca := time.Now()
	if err := esperaProcesInstallatAturat(vigilats, tempsEsperaAturada); err != nil {
		fmt.Fprintf(os.Stderr, "tancament de 9xADN: %s\n", time.Since(iniciTanca).Round(time.Millisecond))
		return fallaDesinstallacio(textDesinstallacio("tancar"))
	}
	fmt.Fprintf(os.Stderr, "tancament de 9xADN: %s\n", time.Since(iniciTanca).Round(time.Millisecond))
	if arrel, err := carpetaDadesApp(); err == nil {
		if !conserva {
			if err := esborraAmbReintentTemps(arrel, true, tempsEsperaAturada); err != nil {
				return fallaDesinstallacio(textDesinstallacio("dades"))
			}
		}
	}
	_ = os.Remove(exe + ".old")
	_ = os.Remove(exe + ".tmp")
	if err := esborraAmbReintent(exe, false); err != nil {
		return fallaDesinstallacio(textDesinstallacio("exe"))
	}
	if dir, err := carpetaInstallacio(); err == nil {
		_ = os.Remove(dir)
	}
	if _, err := os.Lstat(exe); err == nil {
		return fallaDesinstallacio(textDesinstallacio("exe"))
	}
	if err := desaEngegada(false); err != nil {
		return fallaDesinstallacio(textDesinstallacio("exe"))
	}
	if err := registry.DeleteKey(registry.CURRENT_USER, clauDesinstallar); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fallaDesinstallacio(textDesinstallacio("exe"))
	}
	if p, err := camiDreceraInici(); err == nil {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fallaDesinstallacio(textDesinstallacio("exe"))
		}
	}
	_ = treuIconaEscriptori()
	treuEntradesMCPDelExe(exe)
	return 0
}

func fallaDesinstallacio(msg string) int {
	fmt.Fprintln(os.Stderr, msg)
	mostraAvisNatiu(msg)
	return 1
}

type procesVigilat struct {
	pid   uint32
	h     windows.Handle
	creat uint64
}

func capturaProcesInstallat(exe string) []procesVigilat {
	exclos := antecessorsIJo()
	var out []procesVigilat
	vist := map[uint32]bool{}
	afegeix := func(pid uint32) {
		if pid == 0 || vist[pid] || exclos[pid] {
			return
		}
		h, creat, ok := obreProcesVigilat(pid)
		if !ok {
			return
		}
		vist[pid] = true
		out = append(out, procesVigilat{pid: pid, h: h, creat: creat})
	}
	for _, pid := range pidsAmbExecutable(exe) {
		afegeix(pid)
		for _, fill := range descendentsDe(pid) {
			afegeix(fill)
		}
	}
	return out
}

func esperaProcesInstallatAturat(vigilats []procesVigilat, limit time.Duration) error {
	fi := time.Now().Add(limit)
	for time.Now().Before(fi) {
		if !capVigilatViu(vigilats) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !capVigilatViu(vigilats) {
		return nil
	}
	return errors.New("still running")
}

func capVigilatViu(vigilats []procesVigilat) bool {
	for _, p := range vigilats {
		if vigiliatViu(p) {
			return true
		}
	}
	return false
}

func vigiliatViu(p procesVigilat) bool {
	if p.h == 0 {
		return false
	}
	var codi uint32
	if err := windows.GetExitCodeProcess(p.h, &codi); err != nil {
		return false
	}
	if codi != 259 {
		return false
	}
	creat, ok := horaCreacio(p.h)
	return ok && creat == p.creat
}

func obreProcesVigilat(pid uint32) (windows.Handle, uint64, bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return 0, 0, false
	}
	creat, ok := horaCreacio(h)
	if !ok {
		_ = windows.CloseHandle(h)
		return 0, 0, false
	}
	return h, creat, true
}

func horaCreacio(h windows.Handle) (uint64, bool) {
	var creat, sortida, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &creat, &sortida, &kernel, &user); err != nil {
		return 0, false
	}
	return uint64(creat.HighDateTime)<<32 | uint64(creat.LowDateTime), true
}

func tancaVigilats(vigilats []procesVigilat) {
	for _, p := range vigilats {
		if p.h != 0 {
			_ = windows.CloseHandle(p.h)
		}
	}
}

func antecessorsIJo() map[uint32]bool {
	out := map[uint32]bool{uint32(os.Getpid()): true}
	pares := map[uint32]uint32{}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if windows.Process32First(snap, &pe) != nil {
		return out
	}
	for {
		pares[pe.ProcessID] = pe.ParentProcessID
		if windows.Process32Next(snap, &pe) != nil {
			break
		}
	}
	pid := uint32(os.Getpid())
	for i := 0; i < 32; i++ {
		pare := pares[pid]
		if pare == 0 || out[pare] {
			break
		}
		out[pare] = true
		pid = pare
	}
	return out
}

func textDesinstallacio(clau string) string {
	lang := "en"
	if arrel, err := carpetaDadesApp(); err == nil {
		lang = llenguaCasa(filepath.Join(arrel, "casa"))
	}
	switch lang {
	case "ca":
		switch clau {
		case "dades":
			return "No s'han pogut esborrar les dades. Tanca 9xADN i torna-ho a provar."
		case "exe":
			return "No s'ha pogut treure 9xADN. Tanca 9xADN i torna-ho a provar."
		default:
			return "9xADN encara s'està tancant. Tanca 9xADN i torna-ho a provar."
		}
	case "es":
		switch clau {
		case "dades":
			return "No se han podido borrar los datos. Cierra 9xADN y vuelve a intentarlo."
		case "exe":
			return "No se ha podido quitar 9xADN. Cierra 9xADN y vuelve a intentarlo."
		default:
			return "9xADN todavía se está cerrando. Cierra 9xADN y vuelve a intentarlo."
		}
	default:
		switch clau {
		case "dades":
			return "The data could not be deleted. Close 9xADN and try again."
		case "exe":
			return "9xADN could not be removed. Close 9xADN and try again."
		default:
			return "9xADN is still closing. Close 9xADN and try again."
		}
	}
}

func esborraAmbReintent(cami string, arbre bool) error {
	return esborraAmbReintentTemps(cami, arbre, 3*time.Second)
}

func esborraAmbReintentTemps(cami string, arbre bool, limit time.Duration) error {
	fi := time.Now().Add(limit)
	var err error
	for {
		if arbre {
			err = os.RemoveAll(cami)
		} else {
			err = os.Remove(cami)
		}
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if !time.Now().Before(fi) {
			return err
		}
		time.Sleep(150 * time.Millisecond)
	}
}

func pidsAmbExecutable(exe string) []uint32 {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if windows.Process32First(snap, &pe) != nil {
		return nil
	}
	var out []uint32
	jo := uint32(os.Getpid())
	for {
		if pe.ProcessID != 0 && pe.ProcessID != jo && mateixExecutable(camiProcesInstallat(pe.ProcessID), exe) {
			out = append(out, pe.ProcessID)
		}
		if windows.Process32Next(snap, &pe) != nil {
			return out
		}
	}
}

func descendentsDe(arrel uint32) []uint32 {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	fills := map[uint32][]uint32{}
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if windows.Process32First(snap, &pe) != nil {
		return nil
	}
	for {
		fills[pe.ParentProcessID] = append(fills[pe.ParentProcessID], pe.ProcessID)
		if windows.Process32Next(snap, &pe) != nil {
			break
		}
	}
	var out []uint32
	cua := []uint32{arrel}
	vist := map[uint32]bool{arrel: true}
	for len(cua) > 0 {
		pid := cua[0]
		cua = cua[1:]
		for _, fill := range fills[pid] {
			if fill == 0 || vist[fill] {
				continue
			}
			vist[fill] = true
			out = append(out, fill)
			cua = append(cua, fill)
		}
	}
	return out
}

func camiProcesInstallat(pid uint32) string {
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

func desinstallDesDeCopia(args []string) int {
	jo := executableActual()
	dir, err := os.MkdirTemp("", "9xadn-des-")
	if err != nil {
		return 1
	}
	tmp := filepath.Join(dir, "9xadn-desinstall.exe")
	if err := copiaFitxer(jo, tmp); err != nil {
		fmt.Fprintln(os.Stderr, "desinstal·lació: còpia temporal:", err)
		return 1
	}
	if !mateixContingutFitxer(jo, tmp) {
		fmt.Fprintln(os.Stderr, "desinstal·lació: la còpia temporal no coincideix")
		return 1
	}
	cmd := exec.Command(tmp, append([]string{"--uninstall"}, args...)...)
	amagaOrdre(cmd)
	cmd.Env = append(os.Environ(), "XEN_NODE_UNINSTALL_PARE="+strconv.Itoa(os.Getpid()))
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "desinstal·lació: no s'ha pogut arrencar la còpia temporal:", err)
		return 1
	}
	// El procés instal·lat ha de sortir perquè Windows deixi esborrar l'exe.
	go func() {
		_ = cmd.Wait()
	}()
	return 0
}

func esperaPareUninstall() error {
	pid, err := strconv.Atoi(os.Getenv("XEN_NODE_UNINSTALL_PARE"))
	if err != nil || pid <= 0 {
		return errors.New("falta el procés instal·lat")
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(h)
	ev, err := windows.WaitForSingleObject(h, 15000)
	if err != nil {
		return err
	}
	if ev != windows.WAIT_OBJECT_0 {
		return errors.New("el procés instal·lat no ha sortit a temps")
	}
	return nil
}

func mateixContingutFitxer(a, b string) bool {
	ra, err1 := os.ReadFile(a)
	rb, err2 := os.ReadFile(b)
	return err1 == nil && err2 == nil && len(ra) == len(rb) && string(ra) == string(rb)
}

func preguntaConservaDades(lang string) (conserva bool, ok bool) {
	return preguntaConservaFinestra(lang)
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
