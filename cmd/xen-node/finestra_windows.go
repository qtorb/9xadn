//go:build windows && !js

package main

// Finestra pròpia amb WebView2 (jchv/go-webview2, sense CGO). El procés
// és el de 9xADN: la barra de tasques agrupa i ancora aquesta identitat.
// Si el component no hi és, es torna al navegador per defecte.

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

const (
	wmCloseWin   = 0x0010
	wmEncaixa    = 0x8002
	wmMostra     = 0x8003
	swHideWin    = 0
	swShowWin    = 5
	swRestoreWin = 9
	gwlpWndProc  = ^uintptr(3) // -4
)

var (
	finestraWnd     uintptr
	finestraProcAnt uintptr
	finestraVista   webview2.WebView
	finestraURL     string
	finestraFil     uintptr
	finestraMuWin   sync.Mutex
	mostraWin       estatMostra
	volHash         string
	finestraSurt    bool
	user32win       = windows.NewLazySystemDLL("user32.dll")
)

func webview2Disponible() bool {
	if err := carregaLoaderDeConfianca(); err != nil {
		return false
	}
	v, err := webviewloader.GetInstalledVersion()
	return err == nil && strings.TrimSpace(v) != ""
}

func arrencaFinestraONavegador(u string, mostra bool) {
	if !mostra || senseNavegador() {
		return
	}
	if !webview2Disponible() {
		navegadorFallback.Store(true)
		obreNavegador(u)
		return
	}
	finestraURL = u
	finestraMuWin.Lock()
	mostraWin.arrenca(true)
	volHash = ""
	finestraSurt = false
	finestraMuWin.Unlock()
	finestraMu.Lock()
	mostraFinestra = demanaMostrarFinestra
	amagaFinestra = demanaAmagarFinestra
	finestraMu.Unlock()
	go bucleFinestra(u)
}

func bucleFinestra(u string) {
	runtime.LockOSThread()
	ample, alt := midaInicialFinestra()
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  camiDadesWebView(),
		NavigationGuard: func(uri string) bool {
			if navegacioPermesa(uri, finestraURL) {
				return false
			}
			if urlExternaPermesa(uri) {
				obreNavegador(uri)
			}
			return true
		},
		NewWindowGuard: func(uri string) {
			if urlExternaPermesa(uri) && !navegacioPermesa(uri, finestraURL) {
				obreNavegador(uri)
			}
		},
		NavigationDone: func(uri string) {
			if os.Getenv("XEN_NODE_PROVA_NAV") == "" {
				return
			}
			if arrel, err := carpetaDadesApp(); err == nil {
				_ = os.WriteFile(filepath.Join(arrel, "nav-prova.txt"), []byte(uri+"\n"), 0o600)
			}
		},
		WindowCreated: finestraCreada,
		WindowOptions: webview2.WindowOptions{
			Title:      "9xADN",
			Width:      uint(ample),
			Height:     uint(alt),
			IconId:     1,
			Center:     true,
			CloseHides: true,
		},
	})
	if w == nil {
		finestraMuWin.Lock()
		surt := finestraSurt
		finestraMuWin.Unlock()
		if surt {
			return
		}
		navegadorFallback.Store(true)
		obreNavegador(u)
		return
	}
	finestraMuWin.Lock()
	finestraVista = w
	hash := volHash
	mostrar := mostraWin.potMostrar()
	surtJa := finestraSurt
	finestraMuWin.Unlock()
	if surtJa {
		// Ja som al fil de la finestra i encara no hi ha bucle de missatges:
		// Dispatch no s'executaria mai. Es tanca el navegador aquí mateix.
		tancaFinestraSurtJa(vistaSurtJaNativa{w}, destrueixFinestraNativa)
		finestraMuWin.Lock()
		finestraVista = nil
		finestraWnd = 0
		finestraMuWin.Unlock()
		return
	}
	hwnd := uintptr(w.Window())
	posaIconaFinestra(hwnd)
	if mostrar {
		demanaMostrarFinestra(hash)
	}
	limitaNavegacio(w)
	w.SetSize(640, 480, webview2.HintMin)
	encaixaFinestra(hwnd)
	_, _, _ = user32win.NewProc("PostMessageW").Call(hwnd, wmEncaixa, 0, 0)
	go func() {
		time.Sleep(400 * time.Millisecond)
		w.Dispatch(func() {
			posaIconaFinestra(hwnd)
			encaixaFinestra(hwnd)
		})
	}()
	w.Navigate(u)
	if os.Getenv("XEN_NODE_PROVA_NAV") != "" {
		go func() {
			time.Sleep(2 * time.Second)
			w.Dispatch(func() { w.Eval(`location.href = "https://example.com/"`) })
		}()
	}
	if os.Getenv("XEN_NODE_PROVA_BAIXA") != "" {
		go func() {
			time.Sleep(2 * time.Second)
			w.Dispatch(func() {
				w.Eval(`(function(){var a=document.createElement('a');a.href=URL.createObjectURL(new Blob(['{"prova":true}\n'],{type:'application/json'}));a.download='prova-webview2.9x.json';document.body.appendChild(a);a.click();})()`)
			})
		}()
	}
	w.Run()
}

func finestraCreada(hwnd uintptr) {
	fil, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetCurrentThreadId").Call()
	subclassTancaCapSafata(hwnd)
	finestraMuWin.Lock()
	finestraWnd = hwnd
	finestraFil = fil
	mostrar := mostraWin.creada()
	surt := finestraSurt
	finestraMuWin.Unlock()
	if surt {
		_, _, _ = user32win.NewProc("PostQuitMessage").Call(0)
		return
	}
	if mostrar {
		_, _, _ = user32win.NewProc("PostMessageW").Call(hwnd, wmMostra, 0, 0)
	}
}

func demanaMostrarFinestra(hash string) {
	finestraMuWin.Lock()
	mostraWin.demana()
	if hash != "" {
		volHash = hash
	}
	hwnd := finestraWnd
	vista := finestraVista
	h := volHash
	finestraMuWin.Unlock()
	if hwnd != 0 {
		_, _, _ = user32win.NewProc("PostMessageW").Call(hwnd, wmMostra, 0, 0)
	}
	if h != "" && vista != nil {
		aplicaHashFinestra(vista, h)
	}
}

func demanaAmagarFinestra() {
	finestraMuWin.Lock()
	mostraWin.tancaUsuari()
	hwnd := finestraWnd
	finestraMuWin.Unlock()
	if hwnd != 0 {
		_, _, _ = user32win.NewProc("ShowWindow").Call(hwnd, swHideWin)
	}
}

func aplicaHashFinestra(vista webview2.WebView, hash string) {
	h := hash
	vista.Dispatch(func() {
		switch h {
		case "lang=en", "lang=ca", "lang=es":
			vista.Eval("location.search = " + jsonString("?"+h) + ";")
		default:
			if !strings.HasPrefix(h, "#") {
				h = "#" + h
			}
			vista.Eval("location.hash = " + jsonString(h) + ";")
		}
	})
}

func camiDadesWebView() string {
	arrel, err := carpetaDadesApp()
	if err != nil {
		return ""
	}
	return filepath.Join(arrel, "webview2")
}

func limitaNavegacio(w webview2.WebView) {
	_ = w.Bind("obrirExtern", func(raw string) {
		if urlExternaPermesa(raw) && !navegacioPermesa(raw, finestraURL) {
			obreNavegador(raw)
		}
	})
	w.Init(`(function(){
document.addEventListener('click', function(e){
  var a = e.target && e.target.closest ? e.target.closest('a[href]') : null;
  if(!a) return;
  try {
    var u = new URL(a.href, location.href);
    if (u.origin !== location.origin) { e.preventDefault(); obrirExtern(u.href); }
  } catch(_){}
}, true);
var _open = window.open;
window.open = function(url){
  try {
    var u = new URL(url, location.href);
    if (u.origin !== location.origin) { obrirExtern(u.href); return null; }
  } catch(_){}
  return _open.apply(this, arguments);
};
})();`)
}

func esURLPanellLocal(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "http" {
		return false
	}
	h := u.Hostname()
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func subclassTancaCapSafata(hwnd uintptr) {
	proc := syscall.NewCallback(procFinestra)
	finestraProcAnt, _, _ = user32win.NewProc("SetWindowLongPtrW").Call(hwnd, gwlpWndProc, proc)
}

func procFinestra(hwnd, msg, wParam, lParam uintptr) uintptr {
	if msg == wmCloseWin {
		finestraMuWin.Lock()
		mostraWin.tancaUsuari()
		finestraMuWin.Unlock()
		_, _, _ = user32win.NewProc("ShowWindow").Call(hwnd, swHideWin)
		return 0
	}
	if msg == wmEncaixa {
		posaIconaFinestra(hwnd)
		encaixaFinestra(hwnd)
		return 0
	}
	if msg == wmMostra {
		finestraMuWin.Lock()
		mostra := mostraWin.potMostrar()
		finestraMuWin.Unlock()
		if !mostra {
			return 0
		}
		_, _, _ = user32win.NewProc("ShowWindow").Call(hwnd, swRestoreWin)
		_, _, _ = user32win.NewProc("ShowWindow").Call(hwnd, swShowWin)
		encaixaFinestra(hwnd)
		_, _, _ = user32win.NewProc("SetForegroundWindow").Call(hwnd)
		return 0
	}
	if finestraProcAnt != 0 {
		r, _, _ := user32win.NewProc("CallWindowProcW").Call(finestraProcAnt, hwnd, msg, wParam, lParam)
		return r
	}
	r, _, _ := user32win.NewProc("DefWindowProcW").Call(hwnd, msg, wParam, lParam)
	return r
}

func permetPrimerPla(pid uint32) {
	if pid == 0 {
		return
	}
	_, _, _ = user32win.NewProc("AllowSetForegroundWindow").Call(uintptr(pid))
}

func esperaProcessosWebView(limit time.Duration) {
	fi := time.Now().Add(limit)
	for time.Now().Before(fi) {
		if !hiHaFillWebView() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func tempsCreacioProces(pid uint32) uint64 {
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

func hiHaFillWebView() bool {
	jo := uint32(windows.GetCurrentProcessId())
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if windows.Process32First(snap, &pe) != nil {
		return false
	}
	for {
		if pe.ParentProcessID == jo && strings.EqualFold(windows.UTF16ToString(pe.ExeFile[:]), "msedgewebview2.exe") {
			// Un PID reutilitzat no fa seus els fills d'un procés anterior.
			if creatFill, creatJo := tempsCreacioProces(pe.ProcessID), tempsCreacioProces(jo); creatFill != 0 && creatJo != 0 && creatFill < creatJo {
				if windows.Process32Next(snap, &pe) != nil {
					return false
				}
				continue
			}
			return true
		}
		if windows.Process32Next(snap, &pe) != nil {
			return false
		}
	}
}

// aturaFinestra no s'ha de cridar des del fil de la finestra: Dispatch i
// l'espera del procés de WebView2 es bloquejarien amb el bucle de missatges.
func aturaFinestra() {
	finestraMuWin.Lock()
	finestraSurt = true
	vista := finestraVista
	fil := finestraFil
	finestraMuWin.Unlock()
	if vista != nil {
		vista.Dispatch(func() {
			vista.CloseBrowser()
			vista.Terminate()
		})
		esperaProcessosWebView(5 * time.Second)
		if d := retardTancaFinestraProva(); d > 0 {
			time.Sleep(d)
		}
		return
	}
	if d := retardTancaFinestraProva(); d > 0 {
		time.Sleep(d)
	}
	if fil != 0 {
		_, _, _ = user32win.NewProc("PostThreadMessageW").Call(fil, 0x0012, 0, 0) // WM_QUIT
	}
}

func enfocaInstancia(panellURL, hash string) {
	tok := ""
	if arrel, err := carpetaDadesApp(); err == nil {
		tok = llegeixTokenCasa(filepath.Join(arrel, "casa"))
	}
	if tok != "" && panellURL != "" && potEnviarToken(panellURL, tok) {
		base := strings.TrimSuffix(panellURL, "/")
		cos := `{"hash":"` + strings.TrimPrefix(hash, "#") + `"}`
		req, err := http.NewRequest(http.MethodPost, base+"/api/finestra/mostra", strings.NewReader(cos))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(capcaleraInstancia, tok)
			resp, err := clientHandoff().Do(req)
			if err == nil {
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					return
				}
			}
		}
	}
	if panellURL != "" {
		obreNavegador(panellURL)
	}
}

type vistaSurtJaNativa struct{ w webview2.WebView }

func (v vistaSurtJaNativa) CloseBrowser() { v.w.CloseBrowser() }
func (v vistaSurtJaNativa) FinestraNativa() uintptr {
	return uintptr(v.w.Window())
}

func destrueixFinestraNativa(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	_, _, _ = user32win.NewProc("DestroyWindow").Call(hwnd)
}

// retardTancaFinestraProva allarga el tancament només a les proves que
// reprodueixen el relleu mentre WebView2 encara s'atura.
func retardTancaFinestraProva() time.Duration {
	s := strings.TrimSpace(os.Getenv("XEN_NODE_PROVA_TANCA_MS"))
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 || n > 15000 {
		return 0
	}
	return time.Duration(n) * time.Millisecond
}

func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' || c == '\\' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	b.WriteByte('"')
	return b.String()
}
