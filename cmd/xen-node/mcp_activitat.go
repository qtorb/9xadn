//go:build !js

package main

// Activitat real de la porta MCP local, per distingir al panell un assistent
// «configurat» (l'entrada 9xadn és al seu fitxer) d'una «connexió verificada»
// (l'assistent ha parlat de debò amb 9xADN).
//
// Es desa a mcp-activitat.json (0600) dins la carpeta privada del node:
// només un identificador sanejat («claude», «cursor» o «desconegut»), el
// mètode, l'eina (només si és una de les conegudes) i l'hora. Mai el nom
// lliure del client, noms d'agent, arguments, continguts de memòria ni tokens.
// El registre té com a molt 3 entrades.
//
// Un client que no s'identifica (ni clientInfo ni un agent que es digui
// claude/cursor) compta com a activitat «desconeguda»: el panell no l'atribueix
// a cap assistent concret i ho diu.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/qtorb/9xadn/adapter/mcp"
)

const (
	fitxerActivitatMCP  = "mcp-activitat.json"
	maxClientsActivitat = 32
)

type registreActivitat struct {
	Client string `json:"client,omitempty"`
	Metode string `json:"metode"`
	Eina   string `json:"eina,omitempty"`
	Agent  string `json:"agent,omitempty"`
	Quan   string `json:"quan"`
	// UltimaLecturaMemoria és l'hora de l'última lectura correcta i no buida
	// de la memòria compartida (9x_memoria_llegeix) d'aquest client. Només
	// l'hora: mai la nota, la cerca ni cap argument.
	UltimaLecturaMemoria string `json:"ultima_lectura_memoria,omitempty"`
	// ConnectatEl és l'hora de l'última connexió d'aquest assistent feta des
	// del panell. «Connexió verificada» demana una lectura de memòria
	// posterior a aquesta hora. Buit si no s'ha connectat des del panell (o
	// si s'ha desconnectat): llavors val qualsevol lectura registrada.
	ConnectatEl string `json:"connectat_el,omitempty"`
	// LecturesOrganisme desa, per identificador d'organisme, l'hora de
	// l'última lectura correcta i no buida d'aquest client. Només l'id i
	// l'hora: mai el nom ni el contingut. Els registres antics no en tenen:
	// es tracten com a desconeguts i no acrediten cap organisme.
	LecturesOrganisme map[string]lecturaOrganisme `json:"lectures_organisme,omitempty"`
}

// lecturaOrganisme és una lectura d'un organisme. Completa és fals si la
// crida ha filtrat, si la política d'accés ha omès notes o ha redactat
// camps, o si només ha tornat regles i l'organisme té notes. ArxiuOmes és
// cert si la lectura ha deixat fora notes arxivades.
type lecturaOrganisme struct {
	Quan      string `json:"quan"`
	Completa  bool   `json:"completa"`
	ArxiuOmes bool   `json:"arxiu_omes,omitempty"`
}

type fitxerActivitatJSON struct {
	Versio  int                          `json:"versio"`
	Darrera string                       `json:"darrera,omitempty"`
	Clients map[string]registreActivitat `json:"clients"`
}

func (p *portaMCP) carregaActivitat() *fitxerActivitatJSON {
	f := &fitxerActivitatJSON{Versio: versioMCP, Clients: map[string]registreActivitat{}}
	raw, err := llegeixPrivat(p.n.casa, fitxerActivitatMCP)
	if err != nil {
		return f
	}
	var llegit fitxerActivitatJSON
	if json.Unmarshal(raw, &llegit) != nil || llegit.Versio != versioMCP {
		return f
	}
	// El fitxer es torna a sanejar en llegir-lo: només identificadors de la
	// llista permesa, eines conegudes i hores vàlides. Així un fitxer antic
	// (o manipulat) no pot fer créixer el registre ni tornar noms arbitraris.
	for clau, r := range llegit.Clients {
		c := clientDesat(clau)
		conn := r.ConnectatEl
		if !horaValida(conn) {
			conn = ""
		}
		quan := r.Quan
		if !horaValida(quan) {
			quan = ""
		}
		// Una connexió des del panell pot existir abans de cap activitat.
		if c == "" || (quan == "" && conn == "") {
			continue
		}
		lect := r.UltimaLecturaMemoria
		if !horaValida(lect) {
			lect = ""
		}
		lectures := p.netejaLecturesOrg(r.LecturesOrganisme)
		if prev, ok := f.Clients[c]; ok {
			// Dues claus antigues poden normalitzar-se al mateix client:
			// es conserva la lectura més recent de totes dues i la connexió
			// des del panell més recent.
			if horaAbans(lect, prev.UltimaLecturaMemoria) {
				lect = prev.UltimaLecturaMemoria
			}
			if horaAbans(conn, prev.ConnectatEl) {
				conn = prev.ConnectatEl
			}
			lectures = fusionaLecturesOrg(prev.LecturesOrganisme, lectures)
			if prev.Quan != "" && (quan == "" || !horaAbans(prev.Quan, quan)) {
				prev.UltimaLecturaMemoria = lect
				prev.ConnectatEl = conn
				prev.LecturesOrganisme = lectures
				f.Clients[c] = prev
				continue
			}
		}
		f.Clients[c] = registreActivitat{Client: c, Metode: metodeActivitat(r.Metode), Eina: einaActivitat(r.Eina), Quan: quan, UltimaLecturaMemoria: lect, ConnectatEl: conn, LecturesOrganisme: lectures}
	}
	if horaValida(llegit.Darrera) {
		f.Darrera = llegit.Darrera
	}
	return f
}

// clientDesat normalitza una clau llegida del fitxer a «claude», «cursor» o
// «desconegut» (buit si no és un identificador acceptable).
func clientDesat(clau string) string {
	if len(clau) > maxAgent || !agentValid(clau) {
		return ""
	}
	c := clientDeNom(clau)
	if c == "" || c == autorHuma {
		return ""
	}
	return c
}

// horaAbans és cert si a és estrictament anterior a b (hores RFC3339Nano,
// comparades com a instants, no com a text). Una hora buida o invàlida es
// considera anterior a qualsevol hora vàlida.
func horaAbans(a, b string) bool {
	ta, ea := time.Parse(time.RFC3339Nano, a)
	tb, eb := time.Parse(time.RFC3339Nano, b)
	if eb != nil {
		return false
	}
	if ea != nil {
		return true
	}
	return ta.Before(tb)
}

func horaValida(s string) bool {
	if s == "" || len(s) > len(time.RFC3339Nano)+8 {
		return false
	}
	_, err := time.Parse(time.RFC3339Nano, s)
	return err == nil
}

// metodeActivitat només deixa passar els dos mètodes que es registren.
func metodeActivitat(m string) string {
	if m == "initialize" || m == "tools/call" {
		return m
	}
	return ""
}

// einaActivitat només desa el nom d'una eina coneguda de 9xADN; qualsevol
// altre nom (que el client pot triar lliurement) es desa com a «altra».
func einaActivitat(nom string) string {
	switch nom {
	case "":
		return ""
	case "9x_estat", "9x_memoria_llegeix", "9x_memoria_desa", "9x_intent_reclama", "9x_intent_allibera", "9x_accio_proposa", "9x_accio_estat", "9x_comprova_executa":
		return nom
	}
	return "altra"
}

// clientDeNom normalitza un nom de client MCP o d'agent a «claude», «cursor»
// o el nom en minúscules (buit si no n'hi ha).
func clientDeNom(nom string) string {
	n := strings.ToLower(strings.TrimSpace(nom))
	switch {
	case n == "":
		return ""
	case strings.Contains(n, "claude"):
		return "claude"
	case strings.Contains(n, "cursor"), strings.Contains(n, "grok"):
		// Grok Build es pot presentar com a «grok-shell» o «Grok Build».
		// L'identificador intern continua sent «cursor»: els límits per
		// assistent i els fitxers ja desats el fan servir.
		return "cursor"
	case n == autorHuma:
		return autorHuma
	}
	// Qualsevol altre nom (el client el tria lliurement i podria ser
	// arbitràriament llarg o contenir dades sensibles) no es desa mai tal
	// qual: compta com a activitat «desconeguda».
	return "desconegut"
}

func (p *portaMCP) registraActivitat(client, metode, eina, agent string) {
	p.registraActivitatLectura(client, metode, eina, agent, false)
}

// registraActivitatLectura registra l'activitat i, si lectura és cert (una
// crida correcta i no buida a 9x_memoria_llegeix), actualitza també l'hora
// de l'última lectura de memòria del client. Les altres operacions
// (initialize, 9x_estat, desades…) conserven la lectura anterior.
func (p *portaMCP) registraActivitatLectura(client, metode, eina, agent string, lectura bool) {
	p.registraActivitatLecturaOrg(client, metode, eina, agent, lectura, "", false, false)
}

// registraActivitatLecturaOrg és igual que registraActivitatLectura i, si
// hi ha un id d'organisme vàlid, també desa l'hora d'aquella lectura.
func (p *portaMCP) registraActivitatLecturaOrg(client, metode, eina, agent string, lectura bool, orgID string, completa, arxiuOmes bool) {
	if p.n == nil || p.n.casa == "" {
		return
	}
	deixa, err := p.n.pany()
	if err != nil {
		// Sense el pany no es pot desar l'activitat: es deixa constància al
		// registre d'errors, sense cap nom ni contingut.
		fmt.Fprintln(os.Stderr, "9xADN: no s'ha pogut registrar l'activitat MCP (node ocupat)")
		return
	}
	defer deixa()
	f := p.carregaActivitat()
	araStr := ara(p.n.ara())
	clau := client
	if clau == "" {
		clau = clientDeNom(agent)
	}
	if clau == "" || clau == autorHuma {
		clau = "desconegut"
	}
	clau = clientDeNom(clau)
	if _, ok := f.Clients[clau]; !ok && len(f.Clients) >= maxClientsActivitat {
		return
	}
	// No es desa el nom d'agent: per atribuir l'activitat n'hi ha prou amb
	// l'identificador de client sanejat.
	prev := f.Clients[clau]
	lect := prev.UltimaLecturaMemoria
	lectures := copiaLecturesOrg(prev.LecturesOrganisme)
	if lectura {
		lect = araStr
		if slugOrganismeValid(orgID) {
			if lectures == nil {
				lectures = map[string]lecturaOrganisme{}
			}
			prevLec, hi := lectures[orgID]
			// Una lectura parcial no revalida l'avís ni esborra una lectura
			// completa o una lectura de regles i notes actives ja desada.
			if completa || arxiuOmes || !hi || (!prevLec.Completa && !prevLec.ArxiuOmes) {
				lectures[orgID] = lecturaOrganisme{Quan: araStr, Completa: completa, ArxiuOmes: arxiuOmes}
			}
			lectures = p.netejaLecturesOrg(lectures)
		}
	}
	f.Clients[clau] = registreActivitat{Client: clau, Metode: metodeActivitat(metode), Eina: einaActivitat(eina), Quan: araStr, UltimaLecturaMemoria: lect, ConnectatEl: prev.ConnectatEl, LecturesOrganisme: lectures}
	f.Darrera = araStr
	if err := desaJSON(p.n.casa, fitxerActivitatMCP, f); err != nil {
		fmt.Fprintln(os.Stderr, "9xADN: no s'ha pogut desar el registre d'activitat MCP")
	}
}

// lecturaMemoriaCorrecta és cert només si la crida és 9x_memoria_llegeix,
// ha acabat sense error i ha tornat almenys una nota o almenys una regla
// humana (un organisme nou pot tenir regles i cap nota). No mira ni desa el
// contingut: només els recomptes.
func lecturaMemoriaCorrecta(name string, r mcp.Result) bool {
	if name != "9x_memoria_llegeix" || r.Error {
		return false
	}
	m, ok := r.Valor.(map[string]any)
	if !ok {
		return false
	}
	if n, ok := m["total"].(int); ok && n > 0 {
		return true
	}
	if n, ok := m["total"].(float64); ok && n > 0 {
		return true
	}
	switch regles := m["regles_humanes"].(type) {
	case []reglaLlegida:
		return len(regles) > 0
	case []any:
		return len(regles) > 0
	}
	return false
}

// marcaConnexioPanell desa l'hora de la connexió d'un assistent feta des del
// panell (connectat = true) o l'esborra en desconnectar-lo (connectat =
// false). Només l'identificador sanejat i l'hora.
func (p *portaMCP) marcaConnexioPanell(client string, connectat bool) {
	if p.n == nil || p.n.casa == "" || (client != "claude" && client != "cursor") {
		return
	}
	deixa, err := p.n.pany()
	if err != nil {
		fmt.Fprintln(os.Stderr, "9xADN: no s'ha pogut registrar la connexió del panell (node ocupat)")
		return
	}
	defer deixa()
	f := p.carregaActivitat()
	r, hi := f.Clients[client]
	if !connectat {
		if !hi || r.ConnectatEl == "" {
			return
		}
		r.ConnectatEl = ""
		if r.Quan == "" && r.UltimaLecturaMemoria == "" {
			delete(f.Clients, client)
		} else {
			f.Clients[client] = r
		}
	} else {
		if !hi && len(f.Clients) >= maxClientsActivitat {
			return
		}
		r.Client = client
		r.ConnectatEl = ara(p.n.ara())
		f.Clients[client] = r
	}
	if err := desaJSON(p.n.casa, fitxerActivitatMCP, f); err != nil {
		fmt.Fprintln(os.Stderr, "9xADN: no s'ha pogut desar la connexió del panell")
	}
}

// lecturaPosteriorAConnexio diu si la lectura de memòria registrada per a un
// assistent compta com a «connexió verificada»: cal una lectura i, si hi ha
// una connexió des del panell, la lectura ha de ser posterior.
func lecturaPosteriorAConnexio(r registreActivitat) bool {
	if r.UltimaLecturaMemoria == "" {
		return false
	}
	if r.ConnectatEl == "" {
		return true
	}
	return horaAbans(r.ConnectatEl, r.UltimaLecturaMemoria)
}

// portaObservada embolcalla la porta MCP per registrar l'activitat real.
type portaObservada struct {
	p      *portaMCP
	client string
}

func (o *portaObservada) Tools() []mcp.Tool { return o.p.Tools() }

func (o *portaObservada) Call(ctx context.Context, name string, args json.RawMessage) mcp.Result {
	r := o.p.Call(ctx, name, args)
	var in struct {
		Agent string `json:"agent"`
	}
	_ = json.Unmarshal(args, &in)
	agent := in.Agent
	if !agentValid(agent) {
		agent = ""
	}
	ok, orgID, completa, arxiuOmes := o.p.lecturaMemoriaDetall(name, args, r)
	o.p.registraActivitatLecturaOrg(o.client, "tools/call", name, agent, ok, orgID, completa, arxiuOmes)
	if !r.Error {
		client := o.client
		if client == "" {
			client = agent
		}
		if name == "9x_memoria_llegeix" {
			o.p.n.comptaLecturaMCP(clientDeNom(client))
		} else {
			if name == "9x_memoria_desa" {
				o.p.n.comptaDesat()
			}
			o.p.n.comptaCridaMCP(clientDeNom(client))
		}
	}
	return r
}

func (o *portaObservada) MCPInicialitzat(clientInfo json.RawMessage) {
	var in struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(clientInfo, &in)
	o.client = clientDeNom(in.Name)
	o.p.anotaAssistentSessio(in.Name)
	o.p.registraActivitat(o.client, "initialize", "", "")
	o.p.n.comptaCridaMCP(o.client)
}

const reglaLecturaSenseLimits = "lectura_sense_limits"

// assistentActivitat torna l'identificador sanejat de l'assistent d'aquesta
// porta («claude», «cursor» o «desconegut»), mai el nom lliure del client.
func (p *portaMCP) assistentActivitat() string {
	a, ambigu := p.assistentsPerAcces()
	if ambigu {
		return "desconegut"
	}
	switch a {
	case assistentClaude:
		return "claude"
	case assistentGrok:
		return "cursor"
	}
	return "desconegut"
}

// anotaLectura anota al registre de governança una lectura de memòria a la
// qual els límits d'accés no han tret res, amb l'assistent i l'organisme i
// sense cap contingut. Com a molt una entrada per assistent, organisme, regla
// i hora, perquè les lectures no facin fora les decisions del registre (300
// entrades). És l'única anotació d'una lectura correcta: registraDecisioMCP
// no n'hi afegeix cap més.
// Es crida amb el pany del node agafat.
func (p *portaMCP) anotaLectura(orgID, regla string) {
	if p.n == nil || p.n.casa == "" {
		return
	}
	assistent := p.assistentActivitat()
	araT := p.n.ara()
	if f, err := p.n.carregaHarness(); err == nil {
		for i := len(f.Decisions) - 1; i >= 0; i-- {
			d := f.Decisions[i]
			if d.Eina != "9x_memoria_llegeix" || d.Regla != regla || d.Agent != assistent || d.OrganismeID != orgID {
				continue
			}
			if t, err := time.Parse(time.RFC3339Nano, d.Quan); err == nil && araT.Sub(t) < time.Hour && !t.After(araT) {
				return
			}
			break
		}
	}
	p.n.anotaDecisio(decisioHarness{OrganismeID: orgID, Agent: assistent, Eina: "9x_memoria_llegeix", Resultat: resPermes, Regla: regla}, false)
}
