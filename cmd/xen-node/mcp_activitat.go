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
	// UltimaLecturaMemoria és l'hora de l'última lectura correcta de
	// 9x_memoria_llegeix d'aquest client que ha tornat almenys una nota o una
	// regla humana. Només l'hora: mai la nota, la cerca ni cap argument.
	UltimaLecturaMemoria string `json:"ultima_lectura_memoria,omitempty"`
}

type fitxerActivitatJSON struct {
	Versio  int                          `json:"versio"`
	Darrera string                       `json:"darrera,omitempty"`
	Clients map[string]registreActivitat `json:"clients"`
	// ConnectatEl és, per client («claude» o «cursor»), l'hora de l'última
	// connexió feta des del panell. No hi és en instal·lacions anteriors a la
	// v0.04.3 ni després de desconnectar.
	ConnectatEl map[string]string `json:"connectat_el,omitempty"`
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
		if c == "" || !horaValida(r.Quan) {
			continue
		}
		lect := r.UltimaLecturaMemoria
		if !horaValida(lect) {
			lect = ""
		}
		if prev, ok := f.Clients[c]; ok {
			// Dues claus antigues poden normalitzar-se al mateix client:
			// es conserva la lectura més recent de totes dues.
			if prev.UltimaLecturaMemoria > lect {
				lect = prev.UltimaLecturaMemoria
			}
			if prev.Quan >= r.Quan {
				prev.UltimaLecturaMemoria = lect
				f.Clients[c] = prev
				continue
			}
		}
		f.Clients[c] = registreActivitat{Client: c, Metode: metodeActivitat(r.Metode), Eina: einaActivitat(r.Eina), Quan: r.Quan, UltimaLecturaMemoria: lect}
	}
	if horaValida(llegit.Darrera) {
		f.Darrera = llegit.Darrera
	}
	for _, c := range clientsMCP {
		if quan := llegit.ConnectatEl[c.ID]; horaValida(quan) {
			if f.ConnectatEl == nil {
				f.ConnectatEl = map[string]string{}
			}
			f.ConnectatEl[c.ID] = quan
		}
	}
	return f
}

// marcaConnexio desa l'hora d'una connexió feta des del panell. Amb quan buit
// (desconnexió) l'esborra.
func (p *portaMCP) marcaConnexio(client, quan string) {
	deixa, err := p.n.pany()
	if err != nil {
		return
	}
	defer deixa()
	f := p.carregaActivitat()
	if f.ConnectatEl[client] == quan {
		return
	}
	if quan == "" {
		delete(f.ConnectatEl, client)
	} else {
		if f.ConnectatEl == nil {
			f.ConnectatEl = map[string]string{}
		}
		f.ConnectatEl[client] = quan
	}
	_ = desaJSON(p.n.casa, fitxerActivitatMCP, f)
}

// lecturaVerificada és cert si el client ha llegit la memòria després de
// l'última connexió feta des del panell. Sense hora de connexió
// (instal·lacions d'abans), val qualsevol lectura.
func (f *fitxerActivitatJSON) lecturaVerificada(client string) bool {
	lectura, ok := instant(f.Clients[client].UltimaLecturaMemoria)
	if !ok {
		return false
	}
	connexio, ok := instant(f.ConnectatEl[client])
	return !ok || lectura.After(connexio)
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
	case "9x_estat", "9x_memoria_llegeix", "9x_memoria_desa", "9x_intent_reclama", "9x_intent_allibera", "9x_accio_proposa", "9x_accio_estat":
		return nom
	}
	return "altra"
}

// clientDeNom normalitza un nom de client MCP o d'agent a «claude», «cursor»
// (l'identificador intern de Grok Build, que es presenta com a «grok-shell»),
// «huma» o «desconegut» (buit si no n'hi ha).
func clientDeNom(nom string) string {
	n := strings.ToLower(strings.TrimSpace(nom))
	switch {
	case n == "":
		return ""
	case strings.Contains(n, "claude"):
		return "claude"
	case strings.Contains(n, "cursor"), strings.Contains(n, "grok"):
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
// crida correcta a 9x_memoria_llegeix amb notes o regles), actualitza també l'hora
// de l'última lectura de memòria del client. Les altres operacions
// (initialize, 9x_estat, desades…) conserven la lectura anterior.
func (p *portaMCP) registraActivitatLectura(client, metode, eina, agent string, lectura bool) {
	if p.n == nil || p.n.casa == "" {
		return
	}
	deixa, err := p.n.pany()
	if err != nil {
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
	lect := f.Clients[clau].UltimaLecturaMemoria
	if lectura {
		lect = araStr
	}
	f.Clients[clau] = registreActivitat{Client: clau, Metode: metodeActivitat(metode), Eina: einaActivitat(eina), Quan: araStr, UltimaLecturaMemoria: lect}
	f.Darrera = araStr
	_ = desaJSON(p.n.casa, fitxerActivitatMCP, f)
}

// lecturaMemoriaCorrecta és cert només si la crida és 9x_memoria_llegeix,
// ha acabat sense error i ha tornat almenys una nota o una regla humana. No
// mira ni desa el contingut: només el recompte.
func lecturaMemoriaCorrecta(name string, r mcp.Result) bool {
	if name != "9x_memoria_llegeix" || r.Error {
		return false
	}
	m, ok := r.Valor.(map[string]any)
	if !ok {
		return false
	}
	if regles, ok := m["regles_humanes"].([]reglaLlegida); ok && len(regles) > 0 {
		return true
	}
	total, _ := m["total"].(int)
	return total > 0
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
	o.p.registraActivitatLectura(o.client, "tools/call", name, agent, lecturaMemoriaCorrecta(name, r))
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
