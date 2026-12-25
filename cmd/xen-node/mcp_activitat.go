//go:build !js

package main

// Activitat real de la porta MCP local, per distingir al panell un assistent
// «configurat» (l'entrada 9xadn és al seu fitxer) d'una «connexió verificada»
// (l'assistent ha parlat de debò amb 9xADN).
//
// Es desa a mcp-activitat.json (0600) dins la carpeta privada del node:
// només noms de client MCP (clientInfo.name de «initialize») o d'agent, l'eina
// cridada i l'hora. Mai arguments, continguts de memòria ni tokens.
//
// Un client que no s'identifica (ni clientInfo ni un agent que es digui
// claude/cursor) compta com a activitat «desconeguda»: el panell no l'atribueix
// a cap assistent concret i ho diu.

import (
	"context"
	"encoding/json"
	"strings"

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
	if llegit.Clients != nil {
		f.Clients = llegit.Clients
	}
	f.Darrera = llegit.Darrera
	return f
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
	case strings.Contains(n, "cursor"):
		return "cursor"
	}
	if len(n) > maxAgent {
		n = n[:maxAgent]
	}
	return n
}

func (p *portaMCP) registraActivitat(client, metode, eina, agent string) {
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
	if clau == "" {
		clau = "desconegut"
	}
	if _, ok := f.Clients[clau]; !ok && len(f.Clients) >= maxClientsActivitat {
		return
	}
	f.Clients[clau] = registreActivitat{Client: clau, Metode: metode, Eina: eina, Agent: agent, Quan: araStr}
	f.Darrera = araStr
	_ = desaJSON(p.n.casa, fitxerActivitatMCP, f)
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
	o.p.registraActivitat(o.client, "tools/call", name, agent)
	return r
}

func (o *portaObservada) MCPInicialitzat(clientInfo json.RawMessage) {
	var in struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(clientInfo, &in)
	o.client = clientDeNom(in.Name)
	o.p.registraActivitat(o.client, "initialize", "", "")
}
