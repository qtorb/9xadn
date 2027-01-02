//go:build !js

package main

// v0.06.8: estat de la benvinguda, la instal·lació i la icona de l'escriptori.
// A Windows la instal·lació és per usuari. A macOS i Linux la primera arrencada
// ofereix la icona de l'escriptori; la resta del comportament d'aquells sistemes es manté.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

const (
	fitxerWindowsApp = "windows-app.json"
	appUserModelID   = "9xADN.9xADN"
	nomExeInstallat  = "9xADN.exe"
	clauDesinstallar = `Software\Microsoft\Windows\CurrentVersion\Uninstall\9xADN`
	clauEngegada     = `Software\Microsoft\Windows\CurrentVersion\Run`
	valorEngegada    = "9xADN"
)

type estatWindowsApp struct {
	Benvinguda      string `json:"benvinguda"` // "", "instal·lat", "sense"
	Engegada        bool   `json:"engegada"`
	AvisNavegador   bool   `json:"avis_navegador"`
	FinestraPropia  bool   `json:"finestra_propia"`
	IconaEscriptori *bool  `json:"icona_escriptori,omitempty"`
	IconaPaquet     bool   `json:"icona_paquet,omitempty"`
}

type vistaWindowsApp struct {
	Windows           bool   `json:"windows"`
	MostrarBenvinguda bool   `json:"mostrar_benvinguda"`
	Installat         bool   `json:"installat"`
	Carpeta           string `json:"carpeta,omitempty"`
	Engegada          bool   `json:"engegada"`
	FinestraPropia    bool   `json:"finestra_propia"`
	AvisNavegador     bool   `json:"avis_navegador"`
	PotInstallar      bool   `json:"pot_installar"`
	Plataforma        string `json:"plataforma,omitempty"`
	IconaEscriptori   bool   `json:"icona_escriptori"`
	IconaVolguda      bool   `json:"icona_volguda"`
	CalMoureApp       bool   `json:"cal_moure_app"`
	ConsellDock       bool   `json:"consell_dock"`
	ConsellMenu       bool   `json:"consell_menu"`
	Botiga            bool   `json:"botiga,omitempty"`
}

var (
	finestraMu        sync.Mutex
	mostraFinestra    func(hash string)
	amagaFinestra     func()
	aturaApp          func()
	navegadorFallback atomicBool
)

type atomicBool struct {
	mu sync.Mutex
	v  bool
}

func (a *atomicBool) Store(v bool) { a.mu.Lock(); a.v = v; a.mu.Unlock() }
func (a *atomicBool) Load() bool   { a.mu.Lock(); defer a.mu.Unlock(); return a.v }

func arrelDeCasa(casa string) string {
	if casa == "" {
		return ""
	}
	return filepath.Dir(casa)
}

func llegeixEstatWindows(arrel string) estatWindowsApp {
	var e estatWindowsApp
	if arrel == "" {
		return e
	}
	raw, err := llegeixPrivat(arrel, fitxerWindowsApp)
	if err != nil {
		return e
	}
	_ = json.Unmarshal(raw, &e)
	return e
}

func desaEstatWindows(arrel string, e estatWindowsApp) error {
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return escriuPrivat(arrel, fitxerWindowsApp, append(raw, '\n'))
}

func llenguaCasa(casa string) string {
	raw, err := os.ReadFile(filepath.Join(casa, "telemetria-estat.json"))
	if err != nil {
		return "en"
	}
	var e struct {
		Lang string `json:"lang"`
	}
	if json.Unmarshal(raw, &e) != nil {
		return "en"
	}
	switch e.Lang {
	case "ca", "es", "en":
		return e.Lang
	}
	return "en"
}

func comparaVersioApp(a, b string) int {
	pa, pb := partsVersio(a), partsVersio(b)
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

func partsVersio(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	trossos := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(trossos); i++ {
		n, _ := strconv.Atoi(trossos[i])
		out[i] = n
	}
	return out
}

type accioActualitzacioWindows int

const (
	accioActualitzaRes accioActualitzacioWindows = iota
	accioActualitzaObreInstallat
	accioActualitzaSubstitueix
)

// decideixActualitzacioWindows decideix què fa un .exe descarregat quan ja hi
// ha una còpia instal·lada. Mai no tanca ni baixa una instància activa més
// nova, i sempre substitueix si el .exe és més nou que la versió instal·lada o
// si la versió del registre coincideix però corre una instància més antiga.
func decideixActualitzacioWindows(versioActual, versioInst string, hiHaActiva bool, versioActiva string) accioActualitzacioWindows {
	if hiHaActiva && comparaVersioApp(versioActiva, versioActual) > 0 {
		return accioActualitzaRes
	}
	if strings.TrimSpace(versioInst) == "" {
		versioInst = "0.0.0"
	}
	cmpInst := comparaVersioApp(versioActual, versioInst)
	if cmpInst > 0 {
		return accioActualitzaSubstitueix
	}
	if cmpInst == 0 && hiHaActiva && comparaVersioApp(versioActiva, versioActual) < 0 {
		return accioActualitzaSubstitueix
	}
	return accioActualitzaObreInstallat
}

func vistaWindowsActual(casa string) vistaWindowsApp {
	v := vistaWindowsApp{Windows: runtime.GOOS == "windows"}
	if !v.Windows {
		return v
	}
	arrel := arrelDeCasa(casa)
	e := llegeixEstatWindows(arrel)
	v.MostrarBenvinguda = e.Benvinguda == ""
	v.Installat = installacioPresent()
	v.Carpeta = carpetaInstallacioVisible()
	v.Engegada = engegadaActiva()
	v.FinestraPropia = e.FinestraPropia && !navegadorFallback.Load()
	v.AvisNavegador = e.AvisNavegador || navegadorFallback.Load()
	v.PotInstallar = true
	return v
}

func (p *panell) registraWindowsApp(m *http.ServeMux) {
	m.HandleFunc("GET /api/windows", func(w http.ResponseWriter, r *http.Request) {
		escriuResp(w, http.StatusOK, vistaInstallacioActual(p.n.casa))
	})
	m.HandleFunc("POST /api/windows/install", func(w http.ResponseWriter, r *http.Request) {
		if runtime.GOOS != "windows" {
			escriuResp(w, http.StatusNotFound, map[string]string{"error": "nomes windows"})
			return
		}
		if executaEmpaquetat() {
			// La versió de la Store ja està instal·lada i l'actualitza la Store.
			escriuResp(w, http.StatusConflict, map[string]any{"error": "botiga", "ok": false})
			return
		}
		var cos struct {
			Engegada        bool  `json:"engegada"`
			IconaEscriptori *bool `json:"icona_escriptori"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		icona := true
		if cos.IconaEscriptori != nil {
			icona = *cos.IconaEscriptori
		}
		if err := installaPerUsuariAmb(cos.Engegada, icona); err != nil {
			escriuResp(w, http.StatusConflict, map[string]any{"error": "install", "ok": false})
			return
		}
		arrel := arrelDeCasa(p.n.casa)
		e := llegeixEstatWindows(arrel)
		e.Benvinguda = "instal·lat"
		e.Engegada = cos.Engegada
		e.IconaEscriptori = &icona
		_ = desaEstatWindows(arrel, e)
		p.n.autoReparaCamiMCP(p.bustia, p.log)
		if err := arrencaInstallatSiCal(); err != nil {
			escriuResp(w, http.StatusConflict, map[string]any{"error": "rellanç", "ok": false, "installat": true})
			return
		}
		escriuResp(w, http.StatusOK, map[string]any{"ok": true, "installat": true})
		go aturaDespresDelRelleu()
	})
	m.HandleFunc("POST /api/windows/sense-installar", func(w http.ResponseWriter, r *http.Request) {
		if runtime.GOOS != "windows" {
			escriuResp(w, http.StatusNotFound, map[string]string{"error": "nomes windows"})
			return
		}
		var cos struct{}
		if !cosJSON(w, r, &cos) {
			return
		}
		arrel := arrelDeCasa(p.n.casa)
		e := llegeixEstatWindows(arrel)
		e.Benvinguda = "sense"
		_ = desaEstatWindows(arrel, e)
		escriuResp(w, http.StatusOK, map[string]any{"ok": true})
	})
	m.HandleFunc("POST /api/windows/engegada", func(w http.ResponseWriter, r *http.Request) {
		if runtime.GOOS != "windows" {
			escriuResp(w, http.StatusNotFound, map[string]string{"error": "nomes windows"})
			return
		}
		var cos struct {
			Activa *bool `json:"activa"`
		}
		if !cosJSON(w, r, &cos) || cos.Activa == nil {
			if cos.Activa == nil {
				escriuResp(w, http.StatusBadRequest, map[string]string{"error": "activa"})
			}
			return
		}
		if err := desaEngegada(*cos.Activa); err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "engegada"})
			return
		}
		arrel := arrelDeCasa(p.n.casa)
		e := llegeixEstatWindows(arrel)
		e.Engegada = *cos.Activa
		_ = desaEstatWindows(arrel, e)
		escriuResp(w, http.StatusOK, vistaInstallacioActual(p.n.casa))
	})
	m.HandleFunc("POST /api/installacio", func(w http.ResponseWriter, r *http.Request) {
		if runtime.GOOS == "windows" {
			escriuResp(w, http.StatusNotFound, map[string]string{"error": "usa windows"})
			return
		}
		var cos struct {
			IconaEscriptori *bool `json:"icona_escriptori"`
			MoureApp        *bool `json:"moure_app"`
		}
		if !cosJSON(w, r, &cos) {
			return
		}
		icona := true
		if cos.IconaEscriptori != nil {
			icona = *cos.IconaEscriptori
		}
		moure := true
		if cos.MoureApp != nil {
			moure = *cos.MoureApp
		}
		if err := preparaInstallacioLocal(moure); err != nil {
			escriuResp(w, http.StatusConflict, map[string]any{"error": "install", "ok": false, "detall": err.Error()})
			return
		}
		if err := aplicaIconaEscriptori(icona, true); err != nil {
			escriuResp(w, http.StatusConflict, map[string]any{"error": "icona", "ok": false, "detall": err.Error()})
			return
		}
		arrel := arrelDeCasa(p.n.casa)
		e := llegeixEstatWindows(arrel)
		e.Benvinguda = "instal·lat"
		e.IconaEscriptori = &icona
		_ = desaEstatWindows(arrel, e)
		escriuResp(w, http.StatusOK, map[string]any{"ok": true, "installat": true})
	})
	m.HandleFunc("POST /api/installacio/sense", func(w http.ResponseWriter, r *http.Request) {
		if runtime.GOOS == "windows" {
			escriuResp(w, http.StatusNotFound, map[string]string{"error": "usa windows"})
			return
		}
		var cos struct{}
		if !cosJSON(w, r, &cos) {
			return
		}
		arrel := arrelDeCasa(p.n.casa)
		e := llegeixEstatWindows(arrel)
		e.Benvinguda = "sense"
		_ = desaEstatWindows(arrel, e)
		escriuResp(w, http.StatusOK, map[string]any{"ok": true})
	})
	m.HandleFunc("POST /api/installacio/icona", func(w http.ResponseWriter, r *http.Request) {
		var cos struct {
			Activa *bool `json:"activa"`
		}
		if !cosJSON(w, r, &cos) || cos.Activa == nil {
			if cos.Activa == nil {
				escriuResp(w, http.StatusBadRequest, map[string]string{"error": "activa"})
			}
			return
		}
		if runtime.GOOS == "windows" && !installacioPresent() && !executaEmpaquetat() {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "no installat"})
			return
		}
		if err := aplicaIconaEscriptori(*cos.Activa, true); err != nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "icona"})
			return
		}
		arrel := arrelDeCasa(p.n.casa)
		_ = desaTriaIcona(arrel, *cos.Activa)
		escriuResp(w, http.StatusOK, vistaInstallacioActual(p.n.casa))
	})
	m.HandleFunc("POST /api/finestra/mostra", func(w http.ResponseWriter, r *http.Request) {
		if !peticioLoopback(r) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		volgut, err := p.n.tokenInstancia()
		if err != nil || !tokenIgual(r.Header.Get(capcaleraInstancia), volgut) {
			escriuResp(w, http.StatusForbidden, map[string]string{"error": "origen"})
			return
		}
		hash := ""
		var cos struct {
			Hash string `json:"hash"`
		}
		_ = json.NewDecoder(r.Body).Decode(&cos)
		hash = cos.Hash
		escriuResp(w, http.StatusOK, map[string]bool{"ok": true})
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		finestraMu.Lock()
		fn := mostraFinestra
		finestraMu.Unlock()
		if fn != nil {
			fn(hash)
		}
	})
	m.HandleFunc("/api/finestra/mostra", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "POST")
		escriuResp(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode"})
	})
	// Amaga la finestra pròpia, com el botó de tancar: el node continua a la safata.
	m.HandleFunc("POST /api/finestra/amaga", func(w http.ResponseWriter, r *http.Request) {
		finestraMu.Lock()
		fn := amagaFinestra
		finestraMu.Unlock()
		if fn == nil {
			escriuResp(w, http.StatusConflict, map[string]string{"error": "sense_finestra"})
			return
		}
		escriuResp(w, http.StatusOK, map[string]bool{"ok": true})
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		fn()
	})
	m.HandleFunc("/api/finestra/amaga", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "POST")
		escriuResp(w, http.StatusMethodNotAllowed, map[string]string{"error": "metode"})
	})
}

func textosSafata(lang string) (estat, obre, ajustos, surt string) {
	v := versioApp
	switch lang {
	case "ca":
		return "En marxa · v" + v, "Obre 9xADN", "Ajustos", "Surt de 9xADN"
	case "es":
		return "En marcha · v" + v, "Abrir 9xADN", "Ajustes", "Salir de 9xADN"
	default:
		return "Running · v" + v, "Open 9xADN", "Settings", "Quit 9xADN"
	}
}

func textosDesinstallacio(lang string) (pregunta, conserva, esborra string) {
	switch lang {
	case "ca":
		return "Vols conservar els teus organismes i la memòria?\r\n«Conserva»: 9xADN s’esborra i les teves dades es queden.\r\n«Esborra també»: s’esborren també els organismes i la memòria.\r\nPer sortir sense desinstal·lar, prem «Cancel·la».", "Conserva les meves dades", "Esborra també les meves dades"
	case "es":
		return "¿Quieres conservar tus organismos y la memoria?\r\n«Conservar»: 9xADN se borra y tus datos se quedan.\r\n«Borrar también»: se borran también los organismos y la memoria.\r\nPara salir sin desinstalar, pulsa «Cancelar».", "Conservar mis datos", "Borrar también mis datos"
	default:
		return "Keep your organisms and memory?\r\n“Keep”: 9xADN is removed and your data stays.\r\n“Delete too”: organisms and memory are also deleted.\r\nTo leave without uninstalling, press “Cancel”.", "Keep my data", "Delete my data too"
	}
}
