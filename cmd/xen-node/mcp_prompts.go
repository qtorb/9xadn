//go:build !js

package main

// Lectura automàtica dels criteris: instruccions del servidor MCP i prompt
// «consulta_criteris».
//
// Molts assistents només criden 9x_memoria_llegeix si l'usuari els ho demana.
// Per ajudar que la segona IA consulti 9xADN sola:
//   - la resposta a «initialize» porta el camp estàndard «instructions»
//     (en anglès, perquè qualsevol model el segueixi independentment de
//     l'idioma de l'usuari);
//   - «prompts/list» i «prompts/get» ofereixen el prompt reutilitzable
//     «consulta_criteris», que l'usuari pot triar des del seu assistent.
//
// Aquestes crides no es registren a mcp-activitat.json: la llista permesa
// d'aquell registre (initialize i tools/call) es manté intacta, i cap nom de
// prompt ni argument no s'hi desa.

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/qtorb/9xadn/adapter/mcp"
)

// instruccionsMCP és el text del camp «instructions» (≤ 500 caràcters).
const instruccionsMCP = "Before drafting, editing, or answering about a user's project, call `9x_memoria_llegeix` (pass `projecte` when you know the project name) to read the user's current rules and exceptions stored in 9xADN. Follow every exception strictly. Never overwrite protected notes (the AI can't edit them). Answer plainly. `regles_humanes` are read-only human rules: respect them. When proposing a meaningful change or action through 9xADN, call `9x_accio_proposa` and wait for the user's approval."

const (
	promptConsultaCriteris     = "consulta_criteris"
	descripcioConsultaCriteris = "Read the current 9xADN rules and exceptions before working on a project"
)

var errPromptInvalid = errors.New("prompt o arguments no vàlids")

func (p *portaMCP) Prompts() []mcp.Prompt {
	return []mcp.Prompt{{
		Name:        promptConsultaCriteris,
		Description: descripcioConsultaCriteris,
		Arguments: []mcp.PromptArgument{{
			Name:        "projecte",
			Description: "Optional project name to filter rules",
			Required:    false,
		}},
	}}
}

// GetPrompt valida estrictament el nom i els arguments: només
// «consulta_criteris», només l'argument «projecte» (text, una línia, sense
// caràcters de control, ≤ 120 bytes). El nom de projecte es torna dins del
// text com a literal JSON, de manera que no pot canviar l'estructura del
// missatge.
func (p *portaMCP) GetPrompt(name string, arguments json.RawMessage) (mcp.PromptResult, error) {
	if name != promptConsultaCriteris {
		return mcp.PromptResult{}, errPromptInvalid
	}
	projecte := ""
	if a := bytes.TrimSpace(arguments); len(a) > 0 && string(a) != "null" {
		if a[0] != '{' {
			return mcp.PromptResult{}, errPromptInvalid
		}
		var args map[string]json.RawMessage
		if json.Unmarshal(a, &args) != nil {
			return mcp.PromptResult{}, errPromptInvalid
		}
		for k, v := range args {
			if k != "projecte" {
				return mcp.PromptResult{}, errPromptInvalid
			}
			if string(bytes.TrimSpace(v)) == "null" {
				continue
			}
			if json.Unmarshal(v, &projecte) != nil {
				return mcp.PromptResult{}, errPromptInvalid
			}
			if !projecteValid(projecte, true) {
				return mcp.PromptResult{}, errPromptInvalid
			}
		}
	}
	projecte = strings.TrimSpace(projecte)
	crida := "call 9x_memoria_llegeix"
	if projecte != "" {
		crida = "call 9x_memoria_llegeix with projecte " + strconv.Quote(projecte)
	}
	text := "Before drafting, editing, or answering about this user's project, " + crida +
		" to read the current 9xADN rules and exceptions. " +
		"Honor every exception strictly and never overwrite protected (read-only) notes. The `regles_humanes` it returns are read-only human rules: respect them; assistants cannot edit them. " +
		"Confirm the active rules briefly before acting, and if you propose a meaningful change or action through 9xADN, call 9x_accio_proposa and wait for the user's approval."
	return mcp.PromptResult{
		Description: descripcioConsultaCriteris,
		Messages: []mcp.PromptMessage{{
			Role:    "user",
			Content: mcp.PromptContent{Type: "text", Text: text},
		}},
	}, nil
}

func (o *portaObservada) Prompts() []mcp.Prompt { return o.p.Prompts() }

func (o *portaObservada) GetPrompt(name string, arguments json.RawMessage) (mcp.PromptResult, error) {
	return o.p.GetPrompt(name, arguments)
}
