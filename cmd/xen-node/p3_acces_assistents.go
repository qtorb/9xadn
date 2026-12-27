//go:build !js

package main

// Accés mínim per assistent (acces_assistents): cada organisme pot limitar
// què veu cada assistent MCP quan llegeix la memòria amb 9x_memoria_llegeix:
// només la memòria core, només uns projectes, i redacció d'imports i correus
// a la resposta (mai al disc). Sense acces_assistents, res no canvia.

import (
	"regexp"
	"slices"
	"strings"
)

type politicaAssistent struct {
	NivellMaxim       string   `json:"nivell_maxim,omitempty"`       // "" o "tot" (per defecte), o "core"
	ProjectesPermesos []string `json:"projectes_permesos,omitempty"` // llista blanca de projectes (sense distingir majúscules)
	AmagaImports      bool     `json:"amaga_imports,omitempty"`
	AmagaCorreus      bool     `json:"amaga_correus,omitempty"`
}

const (
	assistentClaude = "claude-desktop"
	assistentGrok   = "grok-build"
	assistentAltre  = "other"
	assistentTots   = "*"

	maxProjectesPermesos = 20
	textImportAmagat     = "[import amagat]"
	textCorreuAmagat     = "[correu amagat]"
	reglaLecturaFiltrada = "lectura_filtrada"
)

var clausAssistent = []string{assistentClaude, assistentGrok, assistentAltre, assistentTots}

func clauAssistentValida(k string) bool { return slices.Contains(clausAssistent, k) }

// accesAssistentsValid valida estrictament el mapa desat o rebut.
func accesAssistentsValid(m map[string]politicaAssistent) bool {
	if len(m) > len(clausAssistent) {
		return false
	}
	for k, p := range m {
		if !clauAssistentValida(k) {
			return false
		}
		switch p.NivellMaxim {
		case "", "tot", tierCore:
		default:
			return false
		}
		if len(p.ProjectesPermesos) > maxProjectesPermesos {
			return false
		}
		vist := map[string]bool{}
		for _, pr := range p.ProjectesPermesos {
			if pr != strings.TrimSpace(pr) || !projecteValid(pr, false) || vist[normalitzaProjecte(pr)] {
				return false
			}
			vist[normalitzaProjecte(pr)] = true
		}
	}
	return true
}

// netejaAccesAssistents normalitza un mapa importat o rebut del panell.
// Torna el mapa net (nil si és buit) i si és vàlid.
func netejaAccesAssistents(m map[string]politicaAssistent) (map[string]politicaAssistent, bool) {
	if len(m) == 0 {
		return nil, true
	}
	if len(m) > len(clausAssistent) {
		return nil, false
	}
	out := map[string]politicaAssistent{}
	for k, p := range m {
		k = strings.ToLower(strings.TrimSpace(k))
		if !clauAssistentValida(k) {
			return nil, false
		}
		if _, dup := out[k]; dup {
			return nil, false
		}
		p.NivellMaxim = strings.ToLower(strings.TrimSpace(p.NivellMaxim))
		switch p.NivellMaxim {
		case "", "tot":
			p.NivellMaxim = ""
		case tierCore:
		default:
			return nil, false
		}
		if len(p.ProjectesPermesos) > maxProjectesPermesos {
			return nil, false
		}
		prs := []string{}
		vist := map[string]bool{}
		for _, pr := range p.ProjectesPermesos {
			pr = strings.TrimSpace(pr)
			if pr == "" {
				continue
			}
			if !projecteValid(pr, false) {
				return nil, false
			}
			if !vist[normalitzaProjecte(pr)] {
				vist[normalitzaProjecte(pr)] = true
				prs = append(prs, pr)
			}
		}
		if len(prs) == 0 {
			prs = nil
		}
		p.ProjectesPermesos = prs
		out[k] = p
	}
	return out, true
}

func copiaAccesAssistents(m map[string]politicaAssistent) map[string]politicaAssistent {
	if len(m) == 0 {
		return nil
	}
	c := make(map[string]politicaAssistent, len(m))
	for k, p := range m {
		p.ProjectesPermesos = slices.Clone(p.ProjectesPermesos)
		c[k] = p
	}
	return c
}

// normalitzaAssistentAcces normalitza el clientInfo.name de la sessió MCP.
func normalitzaAssistentAcces(nom string) string {
	n := strings.ToLower(nom)
	switch {
	case strings.Contains(n, "claude"):
		return assistentClaude
	case strings.Contains(n, "grok") || strings.Contains(n, "cursor"):
		return assistentGrok
	}
	return assistentAltre
}

// anotaAssistentSessio registra el client que ha fet initialize.
func (p *portaMCP) anotaAssistentSessio(nom string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	a := normalitzaAssistentAcces(nom)
	if p.assistentsSessio == nil {
		p.assistentsSessio = map[string]bool{}
	}
	p.assistentsSessio[a] = true
	p.assistentSessio = a
}

// assistentsPerAcces torna els assistents possibles d'aquesta porta. ambigu
// és cert si la mateixa porta (HTTP loopback compartit) ha vist més d'un
// assistent diferent: llavors no es pot saber qui fa la crida.
func (p *portaMCP) assistentsPerAcces() (assistent string, ambigu bool) {
	if len(p.assistentsSessio) > 1 {
		return "", true
	}
	if p.assistentSessio == "" {
		return assistentAltre, false
	}
	return p.assistentSessio, false
}

type politicaEfectiva struct {
	politicaAssistent
	capProjecte bool // la intersecció de llistes blanques és buida
	hi          bool
}

func (e politicaEfectiva) restringeix() bool {
	return e.hi && (e.NivellMaxim == tierCore || len(e.ProjectesPermesos) > 0 || e.capProjecte || e.AmagaImports || e.AmagaCorreus)
}

func (e *politicaEfectiva) combina(p politicaAssistent) {
	if !e.hi {
		e.hi = true
		e.politicaAssistent = p
		e.ProjectesPermesos = slices.Clone(p.ProjectesPermesos)
		return
	}
	if p.NivellMaxim == tierCore {
		e.NivellMaxim = tierCore
	}
	e.AmagaImports = e.AmagaImports || p.AmagaImports
	e.AmagaCorreus = e.AmagaCorreus || p.AmagaCorreus
	if len(p.ProjectesPermesos) > 0 {
		if len(e.ProjectesPermesos) == 0 && !e.capProjecte {
			e.ProjectesPermesos = slices.Clone(p.ProjectesPermesos)
		} else {
			inter := []string{}
			for _, a := range e.ProjectesPermesos {
				for _, b := range p.ProjectesPermesos {
					if normalitzaProjecte(a) == normalitzaProjecte(b) {
						inter = append(inter, a)
					}
				}
			}
			e.ProjectesPermesos = inter
			e.capProjecte = len(inter) == 0
		}
	}
}

// politicaAcces tria la política aplicable: clau exacta, si no «*».
func politicaAcces(g *governancaOrganisme, assistent string) (politicaAssistent, bool) {
	if g == nil || len(g.AccesAssistents) == 0 {
		return politicaAssistent{}, false
	}
	if p, ok := g.AccesAssistents[assistent]; ok {
		return p, true
	}
	if p, ok := g.AccesAssistents[assistentTots]; ok {
		return p, true
	}
	return politicaAssistent{}, false
}

// politicaPerPorta calcula la política efectiva per a la crida actual.
func (p *portaMCP) politicaPerPorta(o organisme) (politicaEfectiva, string) {
	g := o.Governanca
	if g == nil || len(g.AccesAssistents) == 0 {
		return politicaEfectiva{}, ""
	}
	assistent, ambigu := p.assistentsPerAcces()
	ef := politicaEfectiva{}
	if !ambigu {
		if pol, ok := politicaAcces(g, assistent); ok {
			ef.combina(pol)
		}
		return ef, assistent
	}
	// Identitat ambigua (porta HTTP compartida per més d'un assistent):
	// s'aplica la combinació més restrictiva de les polítiques que podrien
	// correspondre a qualsevol assistent, perquè mai no es doni a un
	// assistent restringit la vista d'un altre.
	for _, a := range []string{assistentClaude, assistentGrok, assistentAltre} {
		if pol, ok := politicaAcces(g, a); ok {
			ef.combina(pol)
		}
	}
	return ef, "diversos"
}

func (e politicaEfectiva) projectePermes(x entradaMemoria) bool {
	if e.capProjecte {
		return false
	}
	if len(e.ProjectesPermesos) == 0 {
		return true
	}
	pr := normalitzaProjecte(projecteDeEntrada(x))
	for _, a := range e.ProjectesPermesos {
		if pr != "" && normalitzaProjecte(a) == pr {
			return true
		}
	}
	return false
}

// L'expressió dels imports es munta per peces. El panell en té una còpia igual
// (panell/nou/acces.js): si se'n canvia una, cal canviar l'altra. Per això no
// fa servir \s (en JavaScript inclou més espais que en Go) i els caràcters
// especials hi van literals. Tapa de més abans que de menys.
const (
	// Espais que poden separar els milers: normal, durs, fins i d'amplada zero.
	impEspai = " \u00a0\u1680\u2000-\u200b\u202f\u205f\u2060\u3000\ufeff"
	impH     = "[" + impEspai + "]"
	impS     = "[\\t\\n\\f\\r" + impEspai + "]"
	// Un número: «12.400,50», «12 400», «1.234 567», «1'200» o «12.400,-».
	impMilers = `\d{1,3}(?:[.,'’]\d{3})*(?:` + impH + `\d{3})+(?:[.,]\d+)?`
	impSimple = `\d(?:[\d.,'’]*\d)?`
	impNum    = `(?:\b` + impMilers + `|` + impSimple + `)(?:[.,][-–—])?`
	// Després d'un símbol o d'un codi no cal que hi hagi inici de paraula.
	impNumDarrere = `(?:` + impMilers + `|` + impSimple + `)`
	impGuio       = impH + `?[-–—]` + impH + `?`
	// Magnituds: «15 k€», «2 M€», «15 mil euros», «1,5 milions d'euros».
	impCurta     = `(?:k|mm?|bn)`
	impLlarga    = `(?:mil|miles|milers?|milions|millones|thousand|millions?|billions?)`
	impLlargaO   = `(?:mili[oó]|mill[oó]n)`
	impMagnitud  = `(?:` + impLlarga + `|` + impLlargaO + `|` + impCurta + `)`
	impMagnitudD = `(?:` + impCurta + `\b|` + impH + `?` + impLlarga + `\b|` + impH + `?` + impLlargaO + `)?`
	impEnllac    = `(?:d['’]|de` + impS + `)?`
	// Monedes.
	impSimbol = `[$€£]`
	impCodi   = `(?:EUR|USD|GBP)`
	impNom    = `(?:eur(?:s|os?)?|usd|gbp|d[oòó]lars?|d[oó]lares|dollars?|lliur(?:a|es)|libras?|pounds?)`

	impAbans = `(?:(?:\b[km])?` + impSimbol + `|\b` + impCodi + `)` + impS + `?` +
		impNumDarrere + `(?:` + impGuio + impNumDarrere + `){0,2}` + impMagnitudD
	impDespres = impNum + `(?:` + impGuio + impNum + `){0,2}` + impS + `?(?:` + impMagnitud + impS + `?)?` + impEnllac +
		`(?:` + impSimbol + `(?:` + impNumDarrere + impMagnitudD + `)?|` + impNom + `\b(?:` + impS + `?/` + impS + `?` + impCodi + `\b)?)`
)

var (
	reImport = regexp.MustCompile(`(?i)(?:` + impAbans + `|` + impDespres + `)`)
	reCorreu = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(?:\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}`)
)

// redacta aplica la redacció de política a un text i torna quantes
// substitucions ha fet.
func (e politicaEfectiva) redacta(s string) (string, int) {
	n := 0
	if s == "" {
		return s, 0
	}
	if e.AmagaCorreus {
		n += len(reCorreu.FindAllStringIndex(s, -1))
		s = reCorreu.ReplaceAllString(s, textCorreuAmagat)
	}
	if e.AmagaImports {
		n += len(reImport.FindAllStringIndex(s, -1))
		s = reImport.ReplaceAllString(s, textImportAmagat)
	}
	return s, n
}
