//go:build !js

package main

// Connexió MCP en 1 clic per a Claude Desktop i Cursor.
// Escriu l'entrada "9xadn" dins de "mcpServers" al fitxer de configuració del
// client, sense tocar cap altra clau ni cap altre servidor:
//   - si el fitxer existent no és JSON vàlid, no es toca i s'explica;
//   - abans de modificar un fitxer existent se'n desa una còpia amb data;
//   - l'escriptura és atòmica (fitxer temporal a la mateixa carpeta + rename).
//
//	GET  /api/mcp/clients    clients detectats i si ja tenen 9xADN configurat
//	POST /api/mcp/connecta   {"client":"claude"|"cursor"}

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/qtorb/9xadn/adapter/telemetria"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	maxConfigClient = 4 << 20
	sufixCopia      = ".9xadn.bak"
	formatCopia     = "20060102-150405"
)

type clientMCP struct {
	ID  string
	Nom string
}

var clientsMCP = []clientMCP{{ID: "claude", Nom: "Claude Desktop"}, {ID: "cursor", Nom: "Grok Build"}}

// rutaConfigClient torna la ruta estàndard del fitxer de configuració MCP del client.
func rutaConfigClient(client, goos, home, appdata string) (string, error) {
	switch client {
	case "claude":
		switch goos {
		case "windows":
			if appdata == "" {
				if home == "" {
					return "", errors.New("no es troba la carpeta APPDATA")
				}
				appdata = filepath.Join(home, "AppData", "Roaming")
			}
			return filepath.Join(appdata, "Claude", "claude_desktop_config.json"), nil
		case "darwin":
			return filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json"), nil
		default:
			return filepath.Join(home, ".config", "Claude", "claude_desktop_config.json"), nil
		}
	case "cursor":
		return filepath.Join(home, ".cursor", "mcp.json"), nil
	}
	return "", errors.New("client desconegut")
}

func rutaConfigClientReal(client string) (string, error) {
	home, _ := os.UserHomeDir()
	ruta, err := rutaConfigClient(client, runtime.GOOS, home, os.Getenv("APPDATA"))
	if err != nil {
		return "", err
	}
	// Sense carpeta d'usuari (o amb una de relativa) la ruta seria relativa al
	// directori de treball: no s'hi escriu mai res.
	if !filepath.IsAbs(ruta) {
		return "", errors.New("no es troba la carpeta d'usuari")
	}
	return ruta, nil
}

// servidorMCP es l'entrada que es desa per a 9xADN (la mateixa que el JSON manual).
func (n *node) servidorMCP(dirBustia string) map[string]any {
	c := n.connexioMCP(dirBustia)
	exe := c.Executable
	// Dins d'un paquet MSIX el camí ja és la drecera estable; resoldre-la
	// portaria a la carpeta amb versió de WindowsApps, que canvia en actualitzar.
	if real, err := filepath.EvalSymlinks(exe); err == nil && !executaEmpaquetat() {
		exe = real
	}
	args := make([]any, len(c.Arguments))
	for i, a := range c.Arguments {
		args[i] = a
	}
	return map[string]any{"command": exe, "args": args}
}

// llegeixConfigClient llegeix i descodifica el fitxer. existeix és fals si no hi és.
func llegeixConfigClient(ruta string) (cfg map[string]any, existeix bool, err error) {
	fi, err := os.Lstat(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !fi.Mode().IsRegular() {
		return nil, true, errors.New("la ruta de configuració no és un fitxer normal")
	}
	if fi.Size() > maxConfigClient {
		return nil, true, errors.New("el fitxer de configuració és massa gran")
	}
	raw, err := llegeixFitxerNormal(ruta, fi)
	if err != nil {
		return nil, true, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]any{}, true, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&cfg); err != nil {
		return nil, true, errors.New("el fitxer de configuració existent no és JSON vàlid")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, true, errors.New("el fitxer de configuració existent no és JSON vàlid")
	}
	if cfg == nil {
		return nil, true, errors.New("el fitxer de configuració existent no és un objecte JSON")
	}
	return cfg, true, nil
}

// llegeixFitxerNormal llegeix el fitxer comprovant que és el mateix fitxer
// normal que ha vist Lstat (si algú l'ha substituït per un enllaç o un altre
// fitxer entremig, no es llegeix) i amb un límit de mida.
func llegeixFitxerNormal(ruta string, fi os.FileInfo) ([]byte, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	obert, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !obert.Mode().IsRegular() || !os.SameFile(fi, obert) {
		return nil, errors.New("la ruta de configuració ha canviat mentre es llegia")
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxConfigClient+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxConfigClient {
		return nil, errors.New("el fitxer de configuració és massa gran")
	}
	return raw, nil
}

// desaCopiaSeguretat crea la còpia amb O_EXCL: si ja hi ha res amb aquest nom
// (també un enllaç simbòlic, encara que apunti enlloc), no el segueix ni el
// sobreescriu i la connexió s'atura sense modificar la configuració.
func desaCopiaSeguretat(copia string, raw []byte) error {
	f, err := os.OpenFile(copia, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = os.Remove(copia)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(copia)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(copia)
		return err
	}
	return os.Chmod(copia, 0o600)
}

func mateixaEntrada(a any, b map[string]any) bool {
	ra, err1 := json.Marshal(a)
	rb, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && bytes.Equal(ra, rb)
}

// estatClientMCP mira si el client sembla instal·lat i si ja té 9xADN configurat.
func estatClientMCP(ruta string, servidor map[string]any) (instalat, configurat, invalid bool) {
	_, errDir := os.Stat(filepath.Dir(ruta))
	cfg, existeix, err := llegeixConfigClient(ruta)
	instalat = errDir == nil || existeix
	if err != nil {
		return instalat, false, existeix
	}
	if srv, ok := cfg["mcpServers"].(map[string]any); ok {
		if ent, ok := srv["9xadn"]; ok {
			configurat = mateixaEntrada(ent, servidor)
		}
	}
	return instalat, configurat, false
}

type resultatConnexio struct {
	Client string `json:"client"`
	Estat  string `json:"estat"` // ja_connectat, connectat, error
	Ruta   string `json:"ruta"`
	Copia  string `json:"copia,omitempty"`
	Detall string `json:"detall,omitempty"`
	Creat  bool   `json:"creat,omitempty"`
}

func escriuAtomic(ruta string, raw []byte, perm os.FileMode) error {
	dir := filepath.Dir(ruta)
	f, err := os.CreateTemp(dir, ".9xadn-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, ruta); err != nil {
		return err
	}
	ok = true
	return nil
}

// desaConfigClient desa cfg al fitxer del client amb les mateixes garanties de
// seguretat tant si es connecta com si es desconnecta: còpia de seguretat amb
// data creada amb O_EXCL (no segueix enllaços), escriptura atòmica (temporal a
// la mateixa carpeta, Sync + Close + Rename) i permisos 0600 (mai de grup ni
// d'altres usuaris). Torna la ruta de la còpia, si n'hi ha.
func desaConfigClient(ruta string, cfg map[string]any, existeix bool, ara time.Time, res *resultatConnexio) bool {
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		res.Detall = "no s'ha pogut preparar la configuració"
		return false
	}
	raw = append(raw, '\n')
	// Permisos: es conserven els del propietari, però mai els de grup ni els
	// d'altres usuaris (la configuració pot contenir claus d'altres servidors).
	perm := os.FileMode(0o600)
	if existeix {
		fi, err := os.Lstat(ruta)
		if err != nil || !fi.Mode().IsRegular() {
			res.Detall = "la ruta de configuració no és un fitxer normal. No s'ha modificat."
			return false
		}
		if p := fi.Mode().Perm() & 0o700; p&0o400 != 0 {
			perm = p
		}
		antic, err := llegeixFitxerNormal(ruta, fi)
		if err != nil {
			res.Detall = "no s'ha pogut llegir la configuració existent"
			return false
		}
		copia := ruta + "." + ara.Format(formatCopia) + sufixCopia
		if err := desaCopiaSeguretat(copia, antic); err != nil {
			res.Detall = "no s'ha pogut fer la còpia de seguretat; no s'ha modificat res"
			return false
		}
		res.Copia = copia
	} else {
		if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
			res.Detall = "no s'ha pogut crear la carpeta de configuració"
			return false
		}
		res.Creat = true
	}
	if err := escriuAtomic(ruta, raw, perm); err != nil {
		res.Detall = "no s'ha pogut desar la configuració"
		return false
	}
	return true
}

// servidorsDe torna el mapa «mcpServers» del fitxer. ok és fals si hi és però
// no és un objecte.
func servidorsDe(cfg map[string]any) (map[string]any, bool) {
	if v, ok := cfg["mcpServers"]; ok && v != nil {
		m, ok := v.(map[string]any)
		return m, ok
	}
	return map[string]any{}, true
}

// connectaClientMCP afegeix o actualitza l'entrada 9xadn al fitxer del client.
func connectaClientMCP(client, ruta string, servidor map[string]any, ara time.Time) resultatConnexio {
	res := resultatConnexio{Client: client, Ruta: ruta, Estat: "error"}
	cfg, existeix, err := llegeixConfigClient(ruta)
	if err != nil {
		res.Detall = err.Error() + ". No s'ha modificat: revisa'l o fes servir el JSON manual."
		return res
	}
	servidors, ok := servidorsDe(cfg)
	if !ok {
		res.Detall = "«mcpServers» del fitxer de configuració no és un objecte. No s'ha modificat."
		return res
	}
	if ent, ok := servidors["9xadn"]; ok && mateixaEntrada(ent, servidor) {
		res.Estat = "ja_connectat"
		return res
	}
	servidors["9xadn"] = servidor
	cfg["mcpServers"] = servidors
	if !desaConfigClient(ruta, cfg, existeix, ara, &res) {
		return res
	}
	res.Estat = "connectat"
	return res
}

// desconnectaClientMCP treu NOMÉS l'entrada «9xadn» de «mcpServers» i deixa
// intactes totes les altres claus i tots els altres servidors. Si no hi ha
// fitxer o no hi ha l'entrada, no toca res (ja_desconnectat).
func desconnectaClientMCP(client, ruta string, ara time.Time) resultatConnexio {
	res := resultatConnexio{Client: client, Ruta: ruta, Estat: "error"}
	cfg, existeix, err := llegeixConfigClient(ruta)
	if err != nil {
		res.Detall = err.Error() + ". No s'ha modificat: revisa'l o fes servir el JSON manual."
		return res
	}
	if !existeix {
		res.Estat = "ja_desconnectat"
		return res
	}
	servidors, ok := servidorsDe(cfg)
	if !ok {
		res.Detall = "«mcpServers» del fitxer de configuració no és un objecte. No s'ha modificat."
		return res
	}
	if _, ok := servidors["9xadn"]; !ok {
		res.Estat = "ja_desconnectat"
		return res
	}
	delete(servidors, "9xadn")
	cfg["mcpServers"] = servidors
	if !desaConfigClient(ruta, cfg, true, ara, &res) {
		return res
	}
	res.Estat = "desconnectat"
	return res
}

type clientMCPVista struct {
	ID         string `json:"id"`
	Nom        string `json:"nom"`
	Ruta       string `json:"ruta"`
	Instalat   bool   `json:"instalat"`
	Configurat bool   `json:"configurat"`
	Invalid    bool   `json:"config_invalida,omitempty"`
	// Estat honest: no_configurat, configurat (l'entrada hi és però encara no
	// hi ha cap operació MCP registrada d'aquest assistent), verificada
	// (operació MCP real registrada) o error (configuració no vàlida).
	Estat           string `json:"estat"`
	UltimaActivitat string `json:"ultima_activitat,omitempty"`
	// ActivitatSenseAtribuir: hi ha activitat MCP d'un client que no s'ha
	// identificat; no es pot atribuir a aquest assistent.
	ActivitatSenseAtribuir string `json:"activitat_sense_atribuir,omitempty"`
	// UltimaLecturaMemoria: hora de l'última lectura correcta i no buida de
	// la memòria compartida feta per aquest assistent (només l'hora).
	UltimaLecturaMemoria string `json:"ultima_lectura_memoria,omitempty"`
	// LecturaSenseAtribuir: hora de l'última lectura de memòria feta per un
	// client que no s'ha identificat (només l'hora).
	LecturaSenseAtribuir string `json:"lectura_sense_atribuir,omitempty"`
	// ConfigExisteix: el fitxer de configuració ja hi és. Si no, connectar no
	// en desa cap còpia, perquè no hi ha res a guardar.
	ConfigExisteix bool `json:"config_existeix"`
	// UltimaCopia: ruta de la còpia de seguretat (.9xadn.bak) més recent.
	UltimaCopia string `json:"ultima_copia,omitempty"`
	// TeEntrada: el fitxer ja té l'entrada 9xadn, encara que el camí sigui antic.
	TeEntrada bool `json:"te_entrada,omitempty"`
	// CalReconnectar: l'entrada 9xadn apunta a un altre binari xen-node.
	CalReconnectar bool `json:"cal_reconnectar,omitempty"`
}

// ultimaCopiaClient torna la còpia de seguretat més recent feta per
// desaConfigClient. L'hora és al nom, i per això l'ordre dels noms és l'ordre
// de les còpies. Un enllaç o un nom amb una altra forma no compta.
func ultimaCopiaClient(ruta string) string {
	ents, err := os.ReadDir(filepath.Dir(ruta))
	if err != nil {
		return ""
	}
	ultima := ""
	for _, e := range ents {
		quan, ok := strings.CutPrefix(e.Name(), filepath.Base(ruta)+".")
		if !ok || !e.Type().IsRegular() {
			continue
		}
		quan, ok = strings.CutSuffix(quan, sufixCopia)
		if _, err := time.Parse(formatCopia, quan); !ok || err != nil {
			continue
		}
		if e.Name() > ultima {
			ultima = e.Name()
		}
	}
	if ultima == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(ruta), ultima)
}

// llegeixClientMCP descodifica i valida el cos {"client":"claude"|"cursor"}.
func llegeixClientMCP(r *http.Request) (string, bool) {
	var cos struct {
		Client string `json:"client"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cos); err != nil {
		return "", false
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return "", false
	}
	return cos.Client, true
}

func (p *panell) registraClientsMCP(m *http.ServeMux) {
	m.HandleFunc("GET /api/mcp/clients", func(w http.ResponseWriter, r *http.Request) {
		servidor := p.n.servidorMCP(p.bustia)
		act := p.activitatMCP()
		reg := (&portaMCP{n: p.n}).carregaActivitat()
		out := []clientMCPVista{}
		for _, c := range clientsMCP {
			v := clientMCPVista{ID: c.ID, Nom: c.Nom, Estat: "no_configurat"}
			ruta, err := rutaConfigClientReal(c.ID)
			if err != nil {
				out = append(out, v)
				continue
			}
			inst, conf, inv := estatClientMCP(ruta, servidor)
			v.Ruta, v.Instalat, v.Configurat, v.Invalid = ruta, inst, conf, inv
			if _, err := os.Lstat(ruta); err == nil {
				v.ConfigExisteix = true
			}
			v.UltimaCopia = ultimaCopiaClient(ruta)
			if cfg, existeix, err := llegeixConfigClient(ruta); err == nil && existeix && teEntrada9xadn(cfg) {
				v.TeEntrada = true
				cmd := comandament9xadn(cfg)
				actual, _ := servidor["command"].(string)
				if cmd != "" && actual != "" && !mateixCamiBinari(cmd, actual) {
					v.CalReconnectar = true
					v.Configurat = false
				}
			}
			switch {
			case inv:
				v.Estat = "error"
			case v.CalReconnectar:
				v.Estat = "cal_reconnectar"
			case conf || v.TeEntrada:
				// «Connectat» vol dir que l'assistent ha llegit la memòria
				// (notes o regles) després de connectar-lo des del panell.
				// Qualsevol altra activitat el deixa en «configurat».
				v.Estat = "configurat"
				if a, ok := act.Clients[c.ID]; ok && a.Quan != "" {
					v.UltimaActivitat = a.Quan
				}
				if lecturaPosteriorAConnexio(reg.Clients[c.ID]) {
					v.Estat = "verificada"
				} else if v.UltimaActivitat == "" {
					if a, ok := act.Clients["desconegut"]; ok {
						v.ActivitatSenseAtribuir = a.Quan
					}
				}
			}
			// Només del registre de la porta MCP (mai de traces històriques)
			// i només si l'assistent està configurat.
			if (conf || v.TeEntrada) && !inv && !v.CalReconnectar {
				if a, ok := reg.Clients[c.ID]; ok {
					v.UltimaLecturaMemoria = a.UltimaLecturaMemoria
				}
				if a, ok := reg.Clients["desconegut"]; ok {
					v.LecturaSenseAtribuir = a.UltimaLecturaMemoria
				}
			}
			out = append(out, v)
		}
		escriuResp(w, http.StatusOK, map[string]any{"clients": out})
	})
	m.HandleFunc("POST /api/mcp/connecta", func(w http.ResponseWriter, r *http.Request) {
		client, ok := llegeixClientMCP(r)
		if !ok {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		if client != "claude" && client != "cursor" {
			escriuResp(w, http.StatusBadRequest, resultatConnexio{Client: client, Estat: "error", Detall: "client desconegut"})
			return
		}
		asst := assistentTelemetria(client)
		if asst != "" {
			p.n.registraTelemetria(telemetria.EventMCPConnectStart, map[string]string{"assistant": asst})
		}
		ruta, err := rutaConfigClientReal(client)
		if err != nil {
			if asst != "" {
				p.n.registraTelemetria(telemetria.EventMCPConnectFailed, map[string]string{"assistant": asst, "code": "config_not_found"})
				p.n.registraTelemetria(telemetria.EventError, map[string]string{"area": "mcp", "code": "io_error"})
			}
			escriuResp(w, http.StatusConflict, resultatConnexio{Client: client, Estat: "error", Detall: err.Error()})
			return
		}
		res := connectaClientMCP(client, ruta, p.n.servidorMCP(p.bustia), time.Now())
		if res.Estat == "connectat" || res.Estat == "ja_connectat" {
			if res.Estat == "connectat" {
				(&portaMCP{n: p.n}).marcaConnexioPanell(client, true)
			}
			if asst != "" {
				p.n.registraTelemetria(telemetria.EventMCPConnected, map[string]string{"assistant": asst})
			}
		}
		codi := http.StatusOK
		if res.Estat == "error" {
			codi = http.StatusConflict
			if asst != "" {
				p.n.registraTelemetria(telemetria.EventMCPConnectFailed, map[string]string{"assistant": asst, "code": codiMCPFallit(res.Detall, nil)})
				p.n.registraTelemetria(telemetria.EventError, map[string]string{"area": "mcp", "code": "other"})
			}
		}
		escriuResp(w, codi, res)
	})
	// POST /api/mcp/desconnecta {"client":"claude"|"cursor"}: treu només
	// l'entrada 9xadn de la configuració del client, amb les mateixes
	// garanties que connecta. Passa pel mateix middleware (loopback, Host,
	// Origin, Sec-Fetch-Site i Content-Type application/json).
	m.HandleFunc("POST /api/mcp/desconnecta", func(w http.ResponseWriter, r *http.Request) {
		client, ok := llegeixClientMCP(r)
		if !ok {
			escriuResp(w, http.StatusBadRequest, map[string]string{"error": "cos"})
			return
		}
		if client != "claude" && client != "cursor" {
			escriuResp(w, http.StatusBadRequest, resultatConnexio{Client: client, Estat: "error", Detall: "client desconegut"})
			return
		}
		ruta, err := rutaConfigClientReal(client)
		if err != nil {
			escriuResp(w, http.StatusConflict, resultatConnexio{Client: client, Estat: "error", Detall: err.Error()})
			return
		}
		res := desconnectaClientMCP(client, ruta, time.Now())
		if res.Estat == "desconnectat" || res.Estat == "ja_desconnectat" {
			(&portaMCP{n: p.n}).marcaConnexioPanell(client, false)
		}
		codi := http.StatusOK
		if res.Estat == "error" {
			codi = http.StatusConflict
		}
		escriuResp(w, codi, res)
	})
}

// activitatMCP combina el registre d'activitat de la porta MCP amb les
// traces que ja deixen els assistents (notes desades per un assistent,
// propostes i reserves), perquè una instal·lació anterior també pugui
// mostrar «connexió verificada». Només noms i hores, mai continguts.
func (p *panell) activitatMCP() *fitxerActivitatJSON {
	pm := &portaMCP{n: p.n}
	act := pm.carregaActivitat()
	toca := func(agent, quanS string) {
		c := clientDeNom(agent)
		if c == "" || c == autorHuma || quanS == "" {
			return
		}
		if prev, ok := act.Clients[c]; !ok || quanS > prev.Quan {
			// Les traces històriques no són lectures: es conserva l'hora de
			// lectura registrada per la porta MCP, si n'hi ha.
			act.Clients[c] = registreActivitat{Client: c, Quan: quanS, UltimaLecturaMemoria: prev.UltimaLecturaMemoria, ConnectatEl: prev.ConnectatEl}
		}
	}
	if m, err := pm.carregaMemoria(); err == nil {
		for _, x := range m.Entrades {
			toca(x.Autor, x.Actualitzat)
		}
	}
	if f, err := pm.carregaPropostes(); err == nil {
		for _, x := range f.Propostes {
			toca(x.Agent, x.Creada)
		}
	}
	if l, err := pm.carregaLeases(); err == nil {
		for _, x := range l.Leases {
			q := x.Reclamat
			toca(x.Agent, q)
		}
	}
	return act
}
