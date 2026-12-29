//go:build !js

package main

// Sensors defensius de només lectura (v0.06.0): ai_processes, ai_ports i
// ai_connections. Només miren aquest ordinador, amb privilegis d'usuari
// estàndard. Mai no llegeixen arguments, entorn, memòria de processos ni
// el contingut de fitxers de configuració o credencials.

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	tipusAIProcesses   = "ai_processes"
	tipusAIPorts       = "ai_ports"
	tipusAIConnections = "ai_connections"

	coberturaCompleta = "complete"
	coberturaParcial  = "partial"

	nivellOK        = "ok"
	nivellWarn      = "warn"
	nivellAlert     = "alert"
	nivellPartial   = "partial"
	nivellUnchecked = "unchecked"

	fitxerAppsAprovades = "ai-approved-apps.json"
	fitxerRegistreDef   = "defensa-registre.json"
	maxAppsAprovades    = 32 << 10
	maxRegistreDef      = 256 << 10
	retencioRegistre    = 30 * 24 * time.Hour
	mostresConnexio     = 3
	pausaMostra         = 5 * time.Second

	notaDefensa = "Observed local AI posture of this computer only. Not a guarantee of protection."
)

var (
	esperaMostraDefensa = pausaMostra
	resolDominisIA      = resolDominisIAReal
	lstatConfig         = os.Lstat
	araDefensa          = time.Now
)

type procesViu struct {
	PID  int    `json:"pid"`
	PPID int    `json:"ppid"`
	Nom  string `json:"nom"`
	Cami string `json:"cami,omitempty"`
}

type appIA struct {
	Nom      string `json:"nom"`
	Cami     string `json:"cami,omitempty"`
	Servei   string `json:"servei"`
	Aprovada bool   `json:"aprovada"`
	Coneguda bool   `json:"coneguda"`
	Ajudant  bool   `json:"ajudant,omitempty"`
	PID      int    `json:"-"`
	PPID     int    `json:"-"`
}

type resultatProcessos struct {
	Tipus       string  `json:"tipus"`
	Nivell      string  `json:"nivell"`
	Cobertura   string  `json:"coverage"`
	Apps        []appIA `json:"apps"`
	NoAprovades int     `json:"no_aprovades"`
	DuradaMS    int64   `json:"-"`
}

type socketLocal struct {
	Proto    string `json:"proto"`
	Adreca   string `json:"adreca"`
	Port     int    `json:"port"`
	PID      int    `json:"pid,omitempty"`
	Proces   string `json:"proces,omitempty"`
	Cami     string `json:"cami,omitempty"`
	Exposat  bool   `json:"exposat"`
	Loopback bool   `json:"loopback"`
}

type portTroballa struct {
	Port    int    `json:"port"`
	Adreca  string `json:"adreca"`
	Proto   string `json:"proto"`
	Proces  string `json:"proces,omitempty"`
	Cami    string `json:"cami,omitempty"`
	Servei  string `json:"servei,omitempty"`
	Exposat bool   `json:"exposat"`
	Nivell  string `json:"nivell"`
	Motiu   string `json:"motiu"`
}

type resultatPorts struct {
	Tipus     string         `json:"tipus"`
	Nivell    string         `json:"nivell"`
	Cobertura string         `json:"coverage"`
	Ports     []portTroballa `json:"ports"`
	DuradaMS  int64          `json:"-"`
}

type connexioIA struct {
	Proces   string `json:"proces,omitempty"`
	Cami     string `json:"cami,omitempty"`
	Remot    string `json:"remot"`
	Port     int    `json:"port"`
	Domini   string `json:"domini,omitempty"`
	Probable bool   `json:"probable,omitempty"`
	Aprovada bool   `json:"aprovada"`
	Nivell   string `json:"nivell"`
}

type fitxerConfig struct {
	Nom            string `json:"nom"`
	Cami           string `json:"cami"`
	Existeix       bool   `json:"existeix"`
	Mida           int64  `json:"mida,omitempty"`
	Permisos       string `json:"permisos,omitempty"`
	Modificat      string `json:"modificat,omitempty"`
	EsEnllac       bool   `json:"es_enllac,omitempty"`
	LlegibleAltres bool   `json:"llegible_altres,omitempty"`
	Nivell         string `json:"nivell"`
}

type resultatConnexions struct {
	Tipus      string         `json:"tipus"`
	Nivell     string         `json:"nivell"`
	Cobertura  string         `json:"coverage"`
	Connexions []connexioIA   `json:"connexions"`
	Configs    []fitxerConfig `json:"configs"`
	Mostres    int            `json:"-"`
	DuradaMS   int64          `json:"-"`
}

type catalegApp struct {
	Servei string
	Noms   []string
}

var catalegAppsIA = []catalegApp{
	{Servei: "Claude", Noms: []string{"claude", "claude.exe", "claude desktop", "claude-desktop"}},
	{Servei: "ChatGPT", Noms: []string{"chatgpt", "chatgpt.exe", "openai"}},
	{Servei: "Grok Build", Noms: []string{"grok", "grok.exe"}},
	{Servei: "Codex", Noms: []string{"codex", "codex.exe"}},
	{Servei: "Gemini CLI", Noms: []string{"gemini", "gemini.exe", "gemini-cli"}},
	{Servei: "Ollama", Noms: []string{"ollama", "ollama.exe", "ollama app", "ollama_llama_server"}},
	{Servei: "LM Studio", Noms: []string{"lm studio", "lmstudio", "lm studio.exe", "lmstudio.exe"}},
	{Servei: "llama-server", Noms: []string{"llama-server", "llama-server.exe", "llamafile"}},
	{Servei: "MCP", Noms: []string{"mcp-server", "mcp_server"}},
}

var ajudantsIA = []string{"node", "node.exe", "python", "python3", "python.exe", "uv", "uv.exe", "bun", "bun.exe"}

var dominisAPIIA = []string{
	"api.openai.com",
	"api.anthropic.com",
	"api.x.ai",
	"openrouter.ai",
	"generativelanguage.googleapis.com",
	"api.mistral.ai",
	"api.groq.com",
	"api.deepseek.com",
	"huggingface.co",
}

func tipusDefensaIA(t string) bool {
	return t == tipusAIProcesses || t == tipusAIPorts || t == tipusAIConnections
}

func tipusLocalSenseURL(t string) bool {
	return t == tipusWifiPosture || tipusDefensaIA(t)
}

func pujaNivell(actual, nou string) string {
	ordre := map[string]int{nivellUnchecked: 0, nivellOK: 1, nivellPartial: 2, nivellWarn: 3, nivellAlert: 4}
	if ordre[nou] > ordre[actual] {
		return nou
	}
	return actual
}

func nomBaseProces(nom, cami string) string {
	s := strings.TrimSpace(nom)
	if s == "" {
		s = filepath.Base(cami)
	}
	return strings.ToLower(s)
}

func coincideixCataleg(nom, cami string) (servei string, ok bool) {
	base := nomBaseProces(nom, cami)
	base = strings.TrimSuffix(base, ".exe")
	camiLow := strings.ToLower(cami)
	for _, c := range catalegAppsIA {
		for _, n := range c.Noms {
			n = strings.TrimSuffix(strings.ToLower(n), ".exe")
			if base == n || strings.Contains(base, n) || (camiLow != "" && strings.Contains(camiLow, n)) {
				return c.Servei, true
			}
		}
	}
	return "", false
}

func esAjudant(nom, cami string) bool {
	base := nomBaseProces(nom, cami)
	for _, a := range ajudantsIA {
		if base == a {
			return true
		}
	}
	return false
}

func esLoopbackAdreca(h string) bool {
	h = strings.Trim(h, "[]")
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func esExposatAdreca(h string) bool {
	h = strings.Trim(h, "[]")
	if h == "" || h == "*" || h == "0.0.0.0" || h == "::" {
		return true
	}
	if esLoopbackAdreca(h) {
		return false
	}
	ip := net.ParseIP(h)
	return ip != nil
}

func portReservatRevisio(p int) bool { return portReservat(p) }

func serveiPortConegut(p int) string {
	switch p {
	case 11434:
		return "Ollama"
	case 1234:
		return "LM Studio"
	case 8787, 8788, 8790:
		return "service to review"
	}
	return ""
}

func resolDominisIAReal(ctx context.Context) map[string][]string {
	out := map[string][]string{}
	if ctx == nil {
		ctx = context.Background()
	}
	r := net.DefaultResolver
	for _, d := range dominisAPIIA {
		cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		ips, err := r.LookupIPAddr(cctx, d)
		cancel()
		if err != nil {
			continue
		}
		vist := map[string]bool{}
		for _, ip := range ips {
			s := ip.IP.String()
			if s != "" && !vist[s] {
				vist[s] = true
				out[s] = append(out[s], d)
			}
		}
	}
	return out
}

func ipCompartida(dominis []string) bool {
	return len(dominis) != 1
}

// nivellConnexioIA: l'exposició LAN es manté en alert encara que l'app
// estigui aprovada. Aprovar només pot passar de warn a ok si no hi ha exposició.
func nivellConnexioIA(aprovada, exposat bool) string {
	if exposat {
		return nivellAlert
	}
	if aprovada {
		return nivellOK
	}
	return nivellWarn
}

func procesRellevantCobertura(nom, cami string) bool {
	if _, ok := coincideixCataleg(nom, cami); ok {
		return true
	}
	return esAjudant(nom, cami)
}

func executaAIProcesses(ctx context.Context, n *node) (*resultatProcessos, error) {
	inici := time.Now()
	procs, parcial := llistaProcessosOS()
	aprov := n.carregaAppsAprovades()
	pares := map[int]procesViu{}
	for _, p := range procs {
		pares[p.PID] = p
	}
	reconeguts := map[int]string{}
	var apps []appIA
	vist := map[string]bool{}
	afegeix := func(p procesViu, servei string, ajudant bool) {
		clau := p.Cami + "|" + servei + "|" + p.Nom
		if p.Cami == "" {
			clau = fmt.Sprintf("%s|%s|%d", p.Nom, servei, p.PID)
		}
		if vist[clau] {
			return
		}
		vist[clau] = true
		coneguda := servei != "" && p.Cami != ""
		aprovada := coneguda && aprov.aprovada(n.workspaceActiuID(), p.Cami, servei)
		apps = append(apps, appIA{
			Nom: p.Nom, Cami: p.Cami, Servei: servei, Aprovada: aprovada,
			Coneguda: coneguda, Ajudant: ajudant, PID: p.PID, PPID: p.PPID,
		})
	}
	for _, p := range procs {
		if servei, ok := coincideixCataleg(p.Nom, p.Cami); ok {
			reconeguts[p.PID] = servei
			afegeix(p, servei, false)
		}
	}
	for _, p := range procs {
		if !esAjudant(p.Nom, p.Cami) {
			continue
		}
		if servei, ok := reconeguts[p.PPID]; ok {
			afegeix(p, servei, true)
			continue
		}
		if pare, ok := pares[p.PPID]; ok {
			if servei, ok := coincideixCataleg(pare.Nom, pare.Cami); ok {
				afegeix(p, servei, true)
			}
		}
	}
	sort.Slice(apps, func(i, j int) bool {
		if apps[i].Servei != apps[j].Servei {
			return apps[i].Servei < apps[j].Servei
		}
		return apps[i].Cami < apps[j].Cami
	})
	if apps == nil {
		apps = []appIA{}
	}
	res := &resultatProcessos{Tipus: tipusAIProcesses, Apps: apps, Cobertura: coberturaCompleta, Nivell: nivellOK}
	if parcial {
		res.Cobertura = coberturaParcial
		res.Nivell = nivellPartial
	}
	for _, a := range apps {
		if !a.Aprovada {
			res.NoAprovades++
			if a.Coneguda {
				res.Nivell = pujaNivell(res.Nivell, nivellWarn)
			}
		}
	}
	if res.Cobertura == coberturaParcial && res.Nivell == nivellOK {
		res.Nivell = nivellPartial
	}
	res.DuradaMS = time.Since(inici).Milliseconds()
	_ = ctx
	return res, nil
}

func classificaPort(s socketLocal, apps []appIA) portTroballa {
	t := portTroballa{
		Port: s.Port, Adreca: s.Adreca, Proto: s.Proto, Proces: s.Proces, Cami: s.Cami,
		Exposat: s.Exposat, Nivell: nivellOK,
	}
	t.Servei = serveiPortConegut(s.Port)
	if t.Servei == "" {
		if servei, ok := coincideixCataleg(s.Proces, s.Cami); ok {
			t.Servei = servei
		}
	}
	ia := t.Servei != "" && t.Servei != "service to review"
	if !ia {
		for _, a := range apps {
			if (s.Cami != "" && a.Cami == s.Cami) || (s.Proces != "" && strings.EqualFold(a.Nom, s.Proces)) {
				ia = true
				if t.Servei == "" {
					t.Servei = a.Servei
				}
				break
			}
		}
	}
	switch {
	case portReservatRevisio(s.Port) && s.Loopback:
		t.Nivell = nivellWarn
		t.Motiu = "service to review"
	case s.Exposat && (ia || t.Servei == "service to review" || t.Servei == ""):
		t.Nivell = nivellAlert
		if ia {
			t.Motiu = "AI console reachable beyond this computer"
		} else if t.Servei == "service to review" {
			t.Motiu = "service to review, reachable beyond this computer"
		} else {
			t.Motiu = "unidentified service reachable beyond this computer"
		}
	case s.Loopback && (t.Servei == "Ollama" || t.Servei == "LM Studio" || ia):
		t.Nivell = nivellOK
		t.Motiu = "known service on this computer only"
	case s.Loopback:
		t.Nivell = nivellOK
		t.Motiu = "listening on this computer only"
	default:
		t.Nivell = nivellWarn
		t.Motiu = "listening address needs review"
	}
	return t
}

func executaAIPorts(ctx context.Context, n *node) (*resultatPorts, error) {
	inici := time.Now()
	socks, parcial := llistaSocketsEscoltaOS()
	appsRes, _ := executaAIProcesses(ctx, n)
	var apps []appIA
	if appsRes != nil {
		apps = appsRes.Apps
	}
	res := &resultatPorts{Tipus: tipusAIPorts, Cobertura: coberturaCompleta, Nivell: nivellOK, Ports: []portTroballa{}}
	if parcial {
		res.Cobertura = coberturaParcial
		res.Nivell = nivellPartial
	}
	vist := map[string]bool{}
	for _, s := range socks {
		if s.Port == 0 {
			continue
		}
		rellevant := serveiPortConegut(s.Port) != "" || s.Exposat
		if !rellevant {
			if servei, ok := coincideixCataleg(s.Proces, s.Cami); ok && servei != "" {
				rellevant = true
			}
		}
		if !rellevant {
			continue
		}
		t := classificaPort(s, apps)
		clau := fmt.Sprintf("%s|%s|%d|%s", t.Proto, t.Adreca, t.Port, t.Cami)
		if vist[clau] {
			continue
		}
		vist[clau] = true
		res.Ports = append(res.Ports, t)
		res.Nivell = pujaNivell(res.Nivell, t.Nivell)
	}
	sort.Slice(res.Ports, func(i, j int) bool {
		if res.Ports[i].Port != res.Ports[j].Port {
			return res.Ports[i].Port < res.Ports[j].Port
		}
		return res.Ports[i].Adreca < res.Ports[j].Adreca
	})
	if res.Cobertura == coberturaParcial && (res.Nivell == nivellOK || res.Nivell == nivellUnchecked) {
		res.Nivell = nivellPartial
	}
	res.DuradaMS = time.Since(inici).Milliseconds()
	return res, nil
}

func executaAIConnections(ctx context.Context, n *node) (*resultatConnexions, error) {
	inici := time.Now()
	if ctx == nil {
		ctx = context.Background()
	}
	mapa := resolDominisIA(ctx)
	appsRes, _ := executaAIProcesses(ctx, n)
	portsRes, _ := executaAIPorts(ctx, n)
	aprov := n.carregaAppsAprovades()
	exposatPerCami := map[string]bool{}
	if portsRes != nil {
		for _, p := range portsRes.Ports {
			if p.Exposat && p.Cami != "" {
				exposatPerCami[p.Cami] = true
			}
		}
	}
	vist := map[string]connexioIA{}
	parcial := false
	for i := 0; i < mostresConnexio; i++ {
		if i > 0 && esperaMostraDefensa > 0 {
			t := time.NewTimer(esperaMostraDefensa)
			select {
			case <-ctx.Done():
				t.Stop()
				return nil, ctx.Err()
			case <-t.C:
			}
		}
		conns, p := llistaConnexionsOS()
		if p {
			parcial = true
		}
		for _, c := range conns {
			ip := strings.Trim(c.Adreca, "[]")
			if host, _, err := net.SplitHostPort(c.Adreca); err == nil {
				ip = strings.Trim(host, "[]")
			}
			dominis := mapa[ip]
			if len(dominis) == 0 {
				continue
			}
			domini := dominis[0]
			probable := ipCompartida(dominis)
			servei, _ := coincideixCataleg(c.Proces, c.Cami)
			aprovada := c.Cami != "" && aprov.aprovada(n.workspaceActiuID(), c.Cami, servei)
			nivell := nivellConnexioIA(aprovada, exposatPerCami[c.Cami])
			clau := c.Cami + "|" + ip + "|" + domini
			prev, ok := vist[clau]
			if !ok || pujaNivell(prev.Nivell, nivell) == nivell {
				vist[clau] = connexioIA{
					Proces: c.Proces, Cami: c.Cami, Remot: ip, Port: c.Port,
					Domini: domini, Probable: probable, Aprovada: aprovada, Nivell: nivell,
				}
			}
		}
	}
	configs := inventariConfigs(n)
	res := &resultatConnexions{Tipus: tipusAIConnections, Cobertura: coberturaCompleta, Nivell: nivellOK, Mostres: mostresConnexio, Connexions: []connexioIA{}, Configs: []fitxerConfig{}}
	if parcial {
		res.Cobertura = coberturaParcial
		res.Nivell = nivellPartial
	}
	for _, c := range vist {
		res.Connexions = append(res.Connexions, c)
		res.Nivell = pujaNivell(res.Nivell, c.Nivell)
	}
	sort.Slice(res.Connexions, func(i, j int) bool {
		if res.Connexions[i].Domini != res.Connexions[j].Domini {
			return res.Connexions[i].Domini < res.Connexions[j].Domini
		}
		return res.Connexions[i].Cami < res.Connexions[j].Cami
	})
	base := n.carregaLiniaConfig()
	canviConfig := false
	for _, f := range configs {
		res.Configs = append(res.Configs, f)
		res.Nivell = pujaNivell(res.Nivell, f.Nivell)
		if prev, ok := base[f.Cami]; ok && (prev.Mida != f.Mida || prev.Modificat != f.Modificat || prev.Existeix != f.Existeix) {
			canviConfig = true
		}
	}
	n.desaLiniaConfig(configs)
	if canviConfig {
		for i := range res.Connexions {
			if !res.Connexions[i].Aprovada {
				res.Connexions[i].Nivell = nivellAlert
				res.Nivell = pujaNivell(res.Nivell, nivellAlert)
			}
		}
	}
	if res.Cobertura == coberturaParcial && res.Nivell == nivellOK {
		res.Nivell = nivellPartial
	}
	res.DuradaMS = time.Since(inici).Milliseconds()
	_ = appsRes
	return res, nil
}

func textEvidenciaDefensa(id, tipus string, v any) string {
	raw, _ := json.Marshal(resumDefensa(tipus, v))
	s := fmt.Sprintf("%s %s\ncomprovacio: %s\ntipus: %s\n%s\n", etiquetaEvidence, notaDefensa, id, tipus, string(raw))
	if teSecret(s) || teSecretOrganisme(s) {
		s = etiquetaEvidence + " " + notaDefensa + "\n[hidden]\n"
	}
	return retalla(s, maxValorMemoria)
}

func resumDefensa(tipus string, v any) map[string]any {
	out := map[string]any{"tipus": tipus}
	switch x := v.(type) {
	case *resultatProcessos:
		if x == nil {
			return out
		}
		out["nivell"] = x.Nivell
		out["coverage"] = x.Cobertura
		out["apps"] = x.NoAprovades
		out["observades"] = len(x.Apps)
	case *resultatPorts:
		if x == nil {
			return out
		}
		out["nivell"] = x.Nivell
		out["coverage"] = x.Cobertura
		alerts, warns := 0, 0
		for _, p := range x.Ports {
			if p.Nivell == nivellAlert {
				alerts++
			} else if p.Nivell == nivellWarn {
				warns++
			}
		}
		out["alertes"] = alerts
		out["avisos"] = warns
	case *resultatConnexions:
		if x == nil {
			return out
		}
		out["nivell"] = x.Nivell
		out["coverage"] = x.Cobertura
		out["connexions"] = len(x.Connexions)
		oberts := 0
		for _, c := range x.Configs {
			if c.Existeix {
				oberts++
			}
		}
		out["configs"] = oberts
	}
	return out
}

func esNotaDefensa(clau, valor string) bool {
	if strings.Contains(clau, "ai-processes") || strings.Contains(clau, "ai-ports") || strings.Contains(clau, "ai-connections") {
		return true
	}
	if strings.Contains(valor, "tipus: ai_processes") || strings.Contains(valor, "tipus: ai_ports") || strings.Contains(valor, "tipus: ai_connections") {
		return true
	}
	if strings.Contains(valor, `"tipus":"ai_processes"`) || strings.Contains(valor, `"tipus":"ai_ports"`) || strings.Contains(valor, `"tipus":"ai_connections"`) {
		return true
	}
	if strings.Contains(clau, "evidencia/exploracio/") && (strings.Contains(valor, "ai_processes") || strings.Contains(valor, "ai_ports") || strings.Contains(valor, "ai_connections")) {
		return true
	}
	return false
}

func coberturaOS(parcial bool) string {
	if parcial {
		return coberturaParcial
	}
	return coberturaCompleta
}

func goosDefensa() string { return runtime.GOOS }
