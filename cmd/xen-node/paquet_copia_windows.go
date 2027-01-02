//go:build windows && !js

package main

// Còpia MCP fora del paquet (MSIX).
//
// Dins d'un paquet, la drecera d'execució
// %LOCALAPPDATA%\Microsoft\WindowsApps\xen-node.exe funciona quan la llança
// l'intèrpret d'ordres, però no quan la llança un Claude Desktop que també és
// una app MSIX/Store: el procés arrenca, però l'entrada i la sortida estàndard
// no hi queden connectades (provat al PC real: initialize sense resposta i
// després «spawn ... ENOENT»). En canvi, una còpia del mateix exe en una
// carpeta normal respon a l'instant.
//
// Per això, a cada arrencada de l'app empaquetada que agafa el control, es
// copia l'exe del paquet a %LOCALAPPDATA%\9xADN\bin\xen-node.exe, i Claude
// (i qualsevol altre client MCP) rep aquest camí. Els processos MCP que
// engega Claude són aquesta còpia, fora del paquet: no es tornen a copiar
// ells mateixos. Després d'una actualització de la Store, l'app torna a
// arrencar i la còpia es refresca amb la versió nova.
//
// La icona de l'escriptori i l'engegada amb Windows continuen fent servir la
// drecera d'execució: les llança l'intèrpret d'ordres i funcionen.
//
// Desinstal·lació: un MSIX no pot executar codi en desinstal·lar-se, així que
// %LOCALAPPDATA%\9xADN\bin queda al disc. Només conté una còpia de l'exe
// (sense dades) i es pot esborrar a mà; la resta de %LOCALAPPDATA%\9xADN
// (organismes i memòria) es conserva igualment a propòsit.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	nomCopiaMCPPaquet  = "xen-node.exe"
	prefixCostatMCP    = "xen-node-"
	prefixTemporalMCP  = ".tmp-mcp-"
	midaMaximaCopiaMCP = 512 << 20
	intentsSubstitucio = 5
	sufixApartatMCP    = ".vell-"
)

var (
	copiaMCPMu   sync.Mutex
	copiaMCPFeta bool
	copiaMCPCami string
)

// camiPaquetActual és la carpeta d'instal·lació del paquet actual, segons Windows.
func camiPaquetActual() string {
	k := windows.NewLazySystemDLL("kernel32.dll")
	p := k.NewProc("GetCurrentPackagePath")
	if err := p.Find(); err != nil {
		return ""
	}
	var n uint32
	r, _, _ := p.Call(uintptr(unsafe.Pointer(&n)), 0)
	if r != errorInsufficientBuffer || n == 0 || n > 32768 {
		return ""
	}
	buf := make([]uint16, n)
	r, _, _ = p.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

// origenCopiaValid: només es copia l'exe que s'està executant si és un fitxer
// normal (no un enllaç ni una unió) directament dins de la carpeta
// d'instal·lació del paquet actual.
func origenCopiaValid(exe, installacio string) bool {
	if exe == "" || installacio == "" || !filepath.IsAbs(exe) || !filepath.IsAbs(installacio) {
		return false
	}
	exe, installacio = filepath.Clean(exe), filepath.Clean(installacio)
	if !strings.EqualFold(filepath.Dir(exe), installacio) {
		return false
	}
	base := filepath.Base(exe)
	if !strings.EqualFold(base, "9xADN.exe") && !strings.EqualFold(base, "xen-node.exe") {
		return false
	}
	return fitxerNormalSenseEnllac(exe)
}

func atributsFitxer(p string) (uint32, bool) {
	n, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return 0, false
	}
	a, err := windows.GetFileAttributes(n)
	if err != nil {
		return 0, false
	}
	return a, true
}

func fitxerNormalSenseEnllac(p string) bool {
	a, ok := atributsFitxer(p)
	return ok && a&windows.FILE_ATTRIBUTE_REPARSE_POINT == 0 && a&windows.FILE_ATTRIBUTE_DIRECTORY == 0
}

func carpetaNormalSenseEnllac(p string) bool {
	a, ok := atributsFitxer(p)
	return ok && a&windows.FILE_ATTRIBUTE_REPARSE_POINT == 0 && a&windows.FILE_ATTRIBUTE_DIRECTORY != 0
}

// daclProtegidaNomesUsuari comprova que la DACL és protegida i té una sola
// entrada, d'accés permès, per a l'usuari actual. Compara el SID de l'entrada
// directament: la forma de text (SDDL) abreuja alguns SID, com el de
// l'administrador local (LA), i llavors una comparació de text falla.
func daclProtegidaNomesUsuari(cami string) (bool, error) {
	sd, err := windows.GetNamedSecurityInfo(cami, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false, err
	}
	ctrl, _, err := sd.Control()
	if err != nil {
		return false, err
	}
	if ctrl&windows.SE_DACL_PROTECTED == 0 {
		return false, nil
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return false, err
	}
	if dacl == nil || dacl.AceCount != 1 {
		return false, nil
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if err := windows.GetAce(dacl, 0, &ace); err != nil {
		return false, err
	}
	if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
		return false, nil
	}
	sid, err := sidUsuariActual()
	if err != nil {
		return false, err
	}
	aceSID := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
	return aceSID.Equals(sid), nil
}

func carpetaBinMCPPaquet() string {
	base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, windows.KF_FLAG_DONT_VERIFY)
	if err != nil || base == "" || !filepath.IsAbs(base) {
		return ""
	}
	return filepath.Join(base, "9xADN", "bin")
}

func hashFitxer(p string) (string, error) {
	fi, err := os.Lstat(p)
	if err != nil {
		return "", err
	}
	if !fi.Mode().IsRegular() || fi.Size() > midaMaximaCopiaMCP {
		return "", errors.New("no és un fitxer normal")
	}
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, midaMaximaCopiaMCP+1)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func nomAleatori() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// esCopiaMCPDelPaquet reconeix un camí de la còpia: ...\9xADN\bin\xen-node.exe
// o una còpia al costat ...\9xADN\bin\xen-node-<hash>.exe.
func esNomCopiaMCP(base string) bool {
	b := strings.ToLower(base)
	if b == nomCopiaMCPPaquet {
		return true
	}
	if !strings.HasPrefix(b, prefixCostatMCP) || !strings.HasSuffix(b, ".exe") {
		return false
	}
	mig := strings.TrimSuffix(strings.TrimPrefix(b, prefixCostatMCP), ".exe")
	if len(mig) != 16 {
		return false
	}
	_, err := hex.DecodeString(mig)
	return err == nil
}

// preparaCarpetaBinMCP crea %LOCALAPPDATA%\9xADN\bin i la deixa només per a
// l'usuari actual. Rebutja enllaços i unions.
func preparaCarpetaBinMCP(dir string) error {
	pare := filepath.Dir(dir)
	if _, ok := atributsFitxer(pare); !ok {
		if err := os.MkdirAll(pare, 0o700); err != nil {
			return err
		}
	}
	if !carpetaNormalSenseEnllac(pare) {
		return errors.New("la carpeta de dades no és una carpeta normal")
	}
	if _, ok := atributsFitxer(dir); !ok {
		if err := os.Mkdir(dir, 0o700); err != nil && !os.IsExist(err) {
			return err
		}
	}
	if !carpetaNormalSenseEnllac(dir) {
		return errors.New("la carpeta bin no és una carpeta normal")
	}
	if err := restringeixPrivatACL(dir, true); err != nil {
		return err
	}
	if ok, err := daclProtegidaNomesUsuari(dir); err != nil || !ok {
		return errors.New("la carpeta bin no és només de l'usuari actual")
	}
	return nil
}

// escriuTemporalCopia copia l'origen a un temporal de la carpeta bin.
func escriuTemporalCopia(origen, dir string) (string, error) {
	src, err := os.Open(origen)
	if err != nil {
		return "", err
	}
	defer src.Close()
	tmp := filepath.Join(dir, prefixTemporalMCP+nomAleatori()+".exe")
	dst, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(dst, io.LimitReader(src, midaMaximaCopiaMCP+1))
	if cerr := dst.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	_ = restringeixPrivatACL(tmp, false)
	return tmp, nil
}

// posaAlLloc mou tmp a destí. Si el destí està bloquejat per un procés MCP
// en marxa, prova d'apartar-lo (Windows deixa reanomenar un exe en execució)
// i, si no, ho torna a provar uns quants cops.
func posaAlLloc(tmp, desti string) bool {
	for i := 0; i < intentsSubstitucio; i++ {
		if err := os.Rename(tmp, desti); err == nil {
			return true
		}
		if _, err := os.Lstat(desti); err == nil {
			apartat := desti + sufixApartatMCP + nomAleatori()
			if err := os.Rename(desti, apartat); err == nil {
				if err := os.Rename(tmp, desti); err == nil {
					_ = os.Remove(apartat)
					return true
				}
				_ = os.Rename(apartat, desti)
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

// netejaBinMCP esborra temporals, apartats i còpies al costat que ja no es
// fan servir. Els fitxers encara bloquejats es deixen per a la propera vegada.
func netejaBinMCP(dir, conserva string) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range ents {
		p := filepath.Join(dir, e.Name())
		if mateixCamiBinari(p, conserva) || !fitxerNormalSenseEnllac(p) {
			continue
		}
		n := strings.ToLower(e.Name())
		vell := strings.HasPrefix(n, prefixTemporalMCP) || strings.Contains(n, sufixApartatMCP) ||
			(n != nomCopiaMCPPaquet && esNomCopiaMCP(n))
		if vell {
			_ = os.Remove(p)
		}
	}
}

// actualitzaCopiaMCP deixa al disc una còpia idèntica a l'origen i retorna el
// camí que han de fer servir els clients MCP.
func actualitzaCopiaMCP(origen, dir string) (string, error) {
	hOrigen, err := hashFitxer(origen)
	if err != nil {
		return "", err
	}
	if err := preparaCarpetaBinMCP(dir); err != nil {
		return "", err
	}
	desti := filepath.Join(dir, nomCopiaMCPPaquet)
	if fi, err := os.Lstat(desti); err == nil {
		if fitxerNormalSenseEnllac(desti) {
			if h, err := hashFitxer(desti); err == nil && h == hOrigen {
				netejaBinMCP(dir, desti)
				return desti, nil
			}
		} else if fi.IsDir() {
			return "", errors.New("el destí de la còpia és una carpeta")
		} else {
			// Enllaç o unió al lloc de la còpia: no s'hi escriu a través.
			if err := os.Remove(desti); err != nil {
				return "", err
			}
		}
	}
	tmp, err := escriuTemporalCopia(origen, dir)
	if err != nil {
		return "", err
	}
	if h, err := hashFitxer(tmp); err != nil || h != hOrigen {
		_ = os.Remove(tmp)
		return "", errors.New("la còpia no coincideix amb l'origen")
	}
	if posaAlLloc(tmp, desti) {
		netejaBinMCP(dir, desti)
		return desti, nil
	}
	// El destí continua bloquejat: es desa al costat i els clients hi apunten.
	costat := filepath.Join(dir, prefixCostatMCP+hOrigen[:16]+".exe")
	if fitxerNormalSenseEnllac(costat) {
		if h, err := hashFitxer(costat); err == nil && h == hOrigen {
			_ = os.Remove(tmp)
			return costat, nil
		}
	}
	if posaAlLloc(tmp, costat) {
		return costat, nil
	}
	_ = os.Remove(tmp)
	return "", errors.New("no s'ha pogut desar la còpia MCP")
}

// teCopiaMCPExistenta comprova si la carpeta bin ja té una còpia MCP
// (p. ex. creada per una instal·lació anterior de la Store o per a Claude).
func teCopiaMCPExistenta(dir string) bool {
	if !carpetaNormalSenseEnllac(dir) {
		return false
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range ents {
		if esNomCopiaMCP(e.Name()) && fitxerNormalSenseEnllac(filepath.Join(dir, e.Name())) {
			return true
		}
	}
	return false
}

// actualitzaCopiaMCPInstallada refresca %LOCALAPPDATA%\9xADN\bin\xen-node.exe
// quan ja existeix una còpia MCP prèvia, perquè no quedi encallada en una
// versió antiga després d'instal·lar o actualitzar l'exe web. Mai no fa fallar
// la instal·lació.
func actualitzaCopiaMCPInstallada(origen string, log io.Writer) {
	if origen == "" || !fitxerNormalSenseEnllac(origen) {
		return
	}
	arrel, err := carpetaDadesApp()
	if err != nil || arrel == "" {
		return
	}
	dir := filepath.Join(arrel, "bin")
	if !teCopiaMCPExistenta(dir) {
		return
	}
	cami, err := actualitzaCopiaMCP(origen, dir)
	if log != nil {
		if err != nil {
			_, _ = io.WriteString(log, "9xADN: no s'ha pogut actualitzar la còpia MCP: "+err.Error()+"\n")
		} else {
			_, _ = io.WriteString(log, "9xADN: còpia MCP actualitzada a "+cami+"\n")
		}
	}
}

// preparaCopiaMCPPaquet fa la còpia si aquest procés és l'app empaquetada.
// Mai no fa fallar l'arrencada: si no es pot, es registra i prou.
func preparaCopiaMCPPaquet(log io.Writer) {
	if !executaEmpaquetat() {
		return
	}
	copiaMCPMu.Lock()
	defer copiaMCPMu.Unlock()
	exe, err := os.Executable()
	if err != nil || !origenCopiaValid(exe, camiPaquetActual()) {
		copiaMCPFeta, copiaMCPCami = true, ""
		if log != nil {
			_, _ = io.WriteString(log, "9xADN: l'executable no és dins del paquet; no es fa la còpia MCP.\n")
		}
		return
	}
	dir := carpetaBinMCPPaquet()
	if dir == "" {
		copiaMCPFeta, copiaMCPCami = true, ""
		return
	}
	cami, err := actualitzaCopiaMCP(exe, dir)
	copiaMCPFeta, copiaMCPCami = true, cami
	if log != nil {
		if err != nil {
			_, _ = io.WriteString(log, "9xADN: no s'ha pogut preparar la còpia MCP per als assistents: "+err.Error()+"\n")
		} else {
			_, _ = io.WriteString(log, "9xADN: còpia MCP per als assistents a "+cami+"\n")
		}
	}
}

// camiCopiaMCPPaquet és el camí de la còpia fora del paquet per als clients
// MCP, o "" si no està disponible. Si encara no s'ha preparat en aquest
// procés, es prepara ara.
func camiCopiaMCPPaquet() string {
	if !executaEmpaquetat() {
		return ""
	}
	copiaMCPMu.Lock()
	feta := copiaMCPFeta
	copiaMCPMu.Unlock()
	if !feta {
		preparaCopiaMCPPaquet(nil)
	}
	copiaMCPMu.Lock()
	defer copiaMCPMu.Unlock()
	if copiaMCPCami == "" || !fitxerNormalSenseEnllac(copiaMCPCami) {
		return ""
	}
	return copiaMCPCami
}
