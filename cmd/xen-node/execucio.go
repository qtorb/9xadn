//go:build !js

package main

// v0.04.4 PR 1: bloc declaratiu opcional organism.execucio (només dades).
// Sense aquest bloc, el comportament és idèntic a v0.04.3: cap xarxa i cap
// capacitat. El model proposa; el harness aplica. Les plantilles i els
// paquets importats MAI activen les capacitats: l'activació és un estat
// local per dispositiu (execucio-actives.json), mai sincronitzat ni exportat.

import (
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/qtorb/9xadn/perimetre"
)

const (
	versioExecucio      = 1
	maxDominisExec      = 10
	maxComprovacions    = 20
	maxAccionsExec      = 10
	maxURLExec          = 2048
	maxInclouAudit      = 7
	fitxerExecActives   = "execucio-actives.json"
	maxExecActives      = 16 << 10
	tipusHTTPAudit      = "http_audit"
	tipusWifiPosture    = "wifi_posture"
	tipusWebLaunchAudit = "web_launch_audit"
	tipusAplicaNota     = "aplica_nota"
	tipusExportaArtef   = "exporta_artefacte"
	minIntervalExplora  = 5
	maxIntervalExplora  = 1440
	defIntervalExplora  = 60
	maxResumExplora     = 500
)

var (
	reIDExecucio = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)
	reDominiExec = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)
	inclouAudit  = []string{"robots", "sitemap", "llms", "canonical", "meta", "jsonld", "redireccions"}
	formatsArtef = []string{formatAdsNegatives, formatAdsBids, formatSEORedirects, formatJSONEvidencia}
)

// execucioOrganisme és el bloc declaratiu d'un organisme. Nil = sense capacitats.
type execucioOrganisme struct {
	Versio             int                   `json:"versio"`
	DominisAutoritzats []string              `json:"dominis_autoritzats"`
	Comprovacions      []comprovacioExecucio `json:"comprovacions"`
	Accions            []accioExecucio       `json:"accions,omitempty"`
	Exploracio         *exploracioConfig     `json:"exploracio,omitempty"`
}

// exploracioConfig és l'exploració programada (v0.04.7). Activa és fals
// per defecte a les plantilles importades. L'estat d'execució (hash, resum)
// viu aquí perquè el panell el pugui mostrar; no altera les regles humanes.
type exploracioConfig struct {
	Activa          bool     `json:"activa"`
	IntervalMinuts  int      `json:"interval_minuts"`
	Comprovacions   []string `json:"comprovacions"`
	DarreraExecucio string   `json:"darrera_execucio,omitempty"`
	DarrerHash      string   `json:"darrer_hash,omitempty"`
	DarrerResum     string   `json:"darrer_resum,omitempty"`
	CanvisPendents  int      `json:"canvis_pendents"`
}

type comprovacioExecucio struct {
	ID            string   `json:"id"`
	Tipus         string   `json:"tipus"`
	URL           string   `json:"url,omitempty"`
	Inclou        []string `json:"inclou,omitempty"`
	DesaEvidencia bool     `json:"desa_evidencia"`
}

type accioExecucio struct {
	ID     string `json:"id"`
	Tipus  string `json:"tipus"`
	Format string `json:"format,omitempty"`
}

type registreExecActives struct {
	Versio  int             `json:"versio"`
	Actives map[string]bool `json:"actives"`
}

func copiaExecucio(e *execucioOrganisme) *execucioOrganisme {
	if e == nil {
		return nil
	}
	c := *e
	c.DominisAutoritzats = slices.Clone(e.DominisAutoritzats)
	c.Comprovacions = make([]comprovacioExecucio, len(e.Comprovacions))
	for i, x := range e.Comprovacions {
		x.Inclou = slices.Clone(x.Inclou)
		c.Comprovacions[i] = x
	}
	c.Accions = slices.Clone(e.Accions)
	if e.Exploracio != nil {
		x := *e.Exploracio
		x.Comprovacions = slices.Clone(e.Exploracio.Comprovacions)
		c.Exploracio = &x
	}
	return &c
}

func tipusComprovacioValid(t string) bool {
	return t == tipusHTTPAudit || t == tipusWifiPosture || t == tipusWebLaunchAudit || tipusDefensaIA(t)
}

func tipusNecessitaURL(t string) bool {
	return t == tipusHTTPAudit || t == tipusWebLaunchAudit
}

func tipusNecessitaDomini(t string) bool {
	return t == tipusHTTPAudit || t == tipusWebLaunchAudit
}

func clampIntervalExplora(n int) int {
	if n <= 0 {
		return defIntervalExplora
	}
	if n < minIntervalExplora {
		return minIntervalExplora
	}
	if n > maxIntervalExplora {
		return maxIntervalExplora
	}
	return n
}

func exploracioValida(x *exploracioConfig, ids map[string]bool) bool {
	if x == nil {
		return true
	}
	if x.IntervalMinuts != 0 && (x.IntervalMinuts < minIntervalExplora || x.IntervalMinuts > maxIntervalExplora) {
		return false
	}
	if x.CanvisPendents < 0 || x.CanvisPendents > 10000 {
		return false
	}
	if x.DarrerHash != "" && (len(x.DarrerHash) != 64 || !esHex(x.DarrerHash)) {
		return false
	}
	if x.DarreraExecucio != "" && !horaValida(x.DarreraExecucio) {
		return false
	}
	if len(x.DarrerResum) > maxResumExplora || !utf8.ValidString(x.DarrerResum) {
		return false
	}
	if len(x.Comprovacions) > maxComprovacions {
		return false
	}
	vist := map[string]bool{}
	for _, id := range x.Comprovacions {
		if !idExecucioValid(id) || vist[id] {
			return false
		}
		if ids != nil && !ids[id] {
			return false
		}
		vist[id] = true
	}
	return true
}

func esHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// desactivaExploracioImportada força l'exploració apagada en plantilles i
// paquets importats: l'activació és sempre un gest local del propietari.
func desactivaExploracioImportada(e *execucioOrganisme) {
	if e == nil || e.Exploracio == nil {
		return
	}
	e.Exploracio.Activa = false
	e.Exploracio.DarreraExecucio = ""
	e.Exploracio.DarrerHash = ""
	e.Exploracio.DarrerResum = ""
	e.Exploracio.CanvisPendents = 0
	if e.Exploracio.IntervalMinuts == 0 {
		e.Exploracio.IntervalMinuts = defIntervalExplora
	}
}

func idExecucioValid(id string) bool { return reIDExecucio.MatchString(id) }

func dominiExecValid(d string) bool {
	if d == "" || d != strings.ToLower(d) || len(d) > 253 || !utf8.ValidString(d) {
		return false
	}
	if strings.ContainsAny(d, "/:\\?#@[] \t\n\r*%") || strings.Contains(d, "..") {
		return false
	}
	if d == "localhost" || strings.HasSuffix(d, ".localhost") || strings.HasSuffix(d, ".local") {
		return false
	}
	if net.ParseIP(d) != nil {
		return false
	}
	if !reDominiExec.MatchString(d) {
		return false
	}
	for _, lab := range strings.Split(d, ".") {
		if strings.HasPrefix(lab, "xn--") {
			if len(lab) < 5 {
				return false
			}
			continue
		}
		for _, r := range lab {
			if r > unicode.MaxASCII {
				return false
			}
		}
	}
	return true
}

func urlExecValida(raw string, dominis []string) bool {
	if raw == "" || len(raw) > maxURLExec || !utf8.ValidString(raw) {
		return false
	}
	if teSecretOrganisme(raw) || perimetre.ConteSecret(raw) {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || net.ParseIP(host) != nil || !dominiExecValid(host) {
		return false
	}
	if !slices.Contains(dominis, host) {
		return false
	}
	port := u.Port()
	if port != "" {
		if u.Scheme == "http" && port != "80" {
			return false
		}
		if u.Scheme == "https" && port != "443" {
			return false
		}
	}
	if u.Path != "" && strings.Contains(u.Path, "\\") {
		return false
	}
	return true
}

func inclouAuditValid(xs []string) bool {
	if len(xs) == 0 || len(xs) > maxInclouAudit {
		return false
	}
	vist := map[string]bool{}
	for _, x := range xs {
		if !slices.Contains(inclouAudit, x) || vist[x] {
			return false
		}
		vist[x] = true
	}
	return true
}

func textosExecucio(e *execucioOrganisme) []string {
	if e == nil {
		return nil
	}
	out := slices.Clone(e.DominisAutoritzats)
	for _, c := range e.Comprovacions {
		out = append(out, c.ID, c.Tipus, c.URL)
		out = append(out, c.Inclou...)
	}
	for _, a := range e.Accions {
		out = append(out, a.ID, a.Tipus, a.Format)
	}
	if e.Exploracio != nil {
		out = append(out, e.Exploracio.DarrerResum)
		out = append(out, e.Exploracio.Comprovacions...)
	}
	return out
}

// execucioValida comprova un bloc ja desat o importat. Nil és vàlid (v0.04.3).
func execucioValida(e *execucioOrganisme) bool {
	if e == nil {
		return true
	}
	if e.Versio != versioExecucio {
		return false
	}
	if len(e.DominisAutoritzats) > maxDominisExec {
		return false
	}
	vistD := map[string]bool{}
	for _, d := range e.DominisAutoritzats {
		if !dominiExecValid(d) || vistD[d] {
			return false
		}
		vistD[d] = true
	}
	if len(e.Comprovacions) > maxComprovacions || len(e.Accions) > maxAccionsExec {
		return false
	}
	calDomini := false
	vistC := map[string]bool{}
	for _, c := range e.Comprovacions {
		if !idExecucioValid(c.ID) || vistC[c.ID] || !tipusComprovacioValid(c.Tipus) {
			return false
		}
		vistC[c.ID] = true
		if tipusNecessitaDomini(c.Tipus) {
			calDomini = true
		}
		if tipusDefensaIA(c.Tipus) {
			if c.URL != "" || len(c.Inclou) > 0 {
				return false
			}
		} else if tipusNecessitaURL(c.Tipus) {
			if !urlExecValida(c.URL, e.DominisAutoritzats) {
				return false
			}
		} else if c.URL != "" && !urlExecValida(c.URL, e.DominisAutoritzats) {
			return false
		}
		if c.Tipus == tipusHTTPAudit {
			if !inclouAuditValid(c.Inclou) {
				return false
			}
		} else if len(c.Inclou) > 0 {
			return false
		}
	}
	if calDomini && len(e.DominisAutoritzats) == 0 {
		return false
	}
	if !exploracioValida(e.Exploracio, vistC) {
		return false
	}
	vistA := map[string]bool{}
	for _, a := range e.Accions {
		if !idExecucioValid(a.ID) || vistA[a.ID] {
			return false
		}
		vistA[a.ID] = true
		switch a.Tipus {
		case tipusAplicaNota:
			if a.Format != "" {
				return false
			}
		case tipusExportaArtef:
			if !slices.Contains(formatsArtef, a.Format) {
				return false
			}
		default:
			return false
		}
	}
	if teSecretOrganisme(textosExecucio(e)...) {
		return false
	}
	return true
}

// netejaExecucio valida un bloc importat. Torna false si no és vàlid.
func netejaExecucio(e *execucioOrganisme) bool {
	if e == nil {
		return true
	}
	for i, d := range e.DominisAutoritzats {
		e.DominisAutoritzats[i] = strings.TrimSpace(d)
	}
	for i := range e.Comprovacions {
		c := &e.Comprovacions[i]
		c.ID, c.Tipus, c.URL = strings.TrimSpace(c.ID), strings.TrimSpace(c.Tipus), strings.TrimSpace(c.URL)
		for j, x := range c.Inclou {
			c.Inclou[j] = strings.TrimSpace(x)
		}
	}
	for i := range e.Accions {
		a := &e.Accions[i]
		a.ID, a.Tipus, a.Format = strings.TrimSpace(a.ID), strings.TrimSpace(a.Tipus), strings.TrimSpace(a.Format)
	}
	if e.Exploracio != nil {
		e.Exploracio.IntervalMinuts = clampIntervalExplora(e.Exploracio.IntervalMinuts)
		for i, id := range e.Exploracio.Comprovacions {
			e.Exploracio.Comprovacions[i] = strings.TrimSpace(id)
		}
		e.Exploracio.DarrerResum = strings.TrimSpace(e.Exploracio.DarrerResum)
		if len(e.Exploracio.DarrerResum) > maxResumExplora {
			e.Exploracio.DarrerResum = e.Exploracio.DarrerResum[:maxResumExplora]
		}
	}
	return execucioValida(e)
}

func (n *node) carregaExecActives() (*registreExecActives, error) {
	f := &registreExecActives{Versio: 1, Actives: map[string]bool{}}
	raw, err := llegeixPrivat(n.casa, fitxerExecActives)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxExecActives {
		return nil, ErrFitxerNoSegur
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != 1 {
		return nil, ErrFitxerNoSegur
	}
	if f.Actives == nil {
		f.Actives = map[string]bool{}
	}
	for id := range f.Actives {
		if !slugOrganismeValid(id) {
			return nil, ErrFitxerNoSegur
		}
	}
	return f, nil
}

func (n *node) desaExecActives(f *registreExecActives) error {
	if f.Actives == nil {
		f.Actives = map[string]bool{}
	}
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if len(raw) > maxExecActives {
		return errOrgMassa
	}
	return escriuPrivat(n.casa, fitxerExecActives, raw)
}

func (n *node) execucioActiva(id string) bool {
	f, err := n.carregaExecActives()
	if err != nil {
		return false
	}
	return f.Actives[id]
}

func (n *node) canviaExecucioActiva(id string, actives bool) error {
	if !slugOrganismeValid(id) {
		return errOrgPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return err
	}
	o := trobaOrganisme(reg, id)
	if o == nil {
		return errOrgNoHi
	}
	if o.Execucio == nil {
		return errOrgPeticio
	}
	f, err := n.carregaExecActives()
	if err != nil {
		return err
	}
	if actives {
		f.Actives[id] = true
	} else {
		delete(f.Actives, id)
	}
	return n.desaExecActives(f)
}

func (n *node) oblidaExecucioActiva(id string) {
	f, err := n.carregaExecActives()
	if err != nil {
		return
	}
	if _, ok := f.Actives[id]; !ok {
		return
	}
	delete(f.Actives, id)
	_ = n.desaExecActives(f)
}

// vistaExecucioMCP exposa identificadors, tipus i si estan actives. Mai secrets ni URLs.
func vistaExecucioMCP(o organisme, actives bool) map[string]any {
	if o.Execucio == nil {
		return nil
	}
	comps := make([]map[string]any, 0, len(o.Execucio.Comprovacions))
	for _, c := range o.Execucio.Comprovacions {
		comps = append(comps, map[string]any{"id": c.ID, "tipus": c.Tipus})
	}
	accs := make([]map[string]any, 0, len(o.Execucio.Accions))
	for _, a := range o.Execucio.Accions {
		accs = append(accs, map[string]any{"id": a.ID, "tipus": a.Tipus})
	}
	return map[string]any{"versio": o.Execucio.Versio, "actives": actives, "comprovacions": comps, "accions": accs}
}

func trobaComprovacio(e *execucioOrganisme, id string) *comprovacioExecucio {
	if e == nil {
		return nil
	}
	for i := range e.Comprovacions {
		if e.Comprovacions[i].ID == id {
			return &e.Comprovacions[i]
		}
	}
	return nil
}

func trobaAccioExec(e *execucioOrganisme, id string) *accioExecucio {
	if e == nil {
		return nil
	}
	for i := range e.Accions {
		if e.Accions[i].ID == id {
			return &e.Accions[i]
		}
	}
	return nil
}
