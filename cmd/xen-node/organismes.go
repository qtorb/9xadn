//go:build !js

package main

// 9xADN v0.03.0: creador i gestor d'organismes digitals personals (.9x).
//
// Un organisme digital és una entitat local amb nom, missió, estat
// (actiu / pausat / hibernat), plantilla d'origen i regles humanes
// «read_only» (inspirades en els blocs read_only de Letta AI): els
// assistents connectats sempre les llegeixen, però només la persona les pot
// crear, canviar o esborrar des del panell local.
//
// El registre viu a organismes.json (0600, lectura amb Lstat sense seguir
// enllaços, ≤ 256 KiB, escriptura atòmica). Si no existeix, es considera
// sembrat l'organisme inicial «multi-llm-context», que fa servir els fitxers
// de memòria de sempre (memoria.json, memoria-historial.json,
// memoria-esborrades.json): compatibilitat total amb v0.02.x. Cada organisme
// nou desa la seva memòria en fitxers propis
// (organisme-<id>-memoria.json, …), que no se sincronitzen amb la colònia.
//
// Només local: la gestió d'organismes no fa cap crida de xarxa. Des de
// v0.04.1 el panell pot comptar l'esdeveniment anònim app_organism_created
// (només la plantilla de sèrie o "custom"), opt-out; vegeu telemetria.go.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	fitxerOrganismes    = "organismes.json"
	versioOrganismes    = 1
	maxOrganismes       = 256 << 10
	maxPlantilla        = 64 << 10
	maxOrganismesLlista = 50
	maxReglesHumanes    = 50
	maxNomOrganisme     = 80
	maxMissioOrganisme  = 280
	maxTitolRegla       = 80
	maxTextRegla        = 500
	maxExcepcioRegla    = 300

	organismeInicial = "multi-llm-context"

	estatOrgActiu    = "actiu"
	estatOrgPausat   = "pausat"
	estatOrgHibernat = "hibernat"

	formatPlantilla = "9xadn-organism-template"
	versioPlantilla = 1
)

var reSlugOrganisme = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,47}$`)
var reIDRegla = regexp.MustCompile(`^[A-Za-z0-9_-]{1,48}$`)

var (
	errOrgPeticio        = errors.New("petició no vàlida")
	errOrgNoHi           = errors.New("aquest organisme digital ja no existeix")
	errOrgSecret         = errors.New("un organisme digital no pot contenir secrets, tokens ni claus")
	errOrgUltim          = errors.New("no es pot esborrar l'últim organisme digital")
	errOrgMassa          = errors.New("ja hi ha el màxim d'organismes digitals")
	errOrgReglesTop      = errors.New("aquest organisme digital ja té el màxim de regles humanes")
	errOrgComencat       = errors.New("aquest 9xADN ja està començat")
	errOrgPlantilla      = errors.New("la plantilla .9x no és vàlida")
	errOrgGran           = errors.New("la plantilla .9x és massa gran (màxim 64 KiB)")
	errOrgCapAlWorkspace = errors.New("no active organism in this workspace")
)

func slugOrganismeValid(id string) bool { return reSlugOrganisme.MatchString(id) }

func estatOrganismeValid(s string) bool {
	return s == estatOrgActiu || s == estatOrgPausat || s == estatOrgHibernat
}

func origenOrganismeValid(s string) bool {
	switch s {
	case "multi-llm-context", "project-guardian", "personal-sentinel", "custom", "imported", "integral-defense":
		return true
	}
	return false
}

// reglaHumana és una regla que només la persona pot crear o canviar.
type reglaHumana struct {
	ID            string `json:"id"`
	Titol         string `json:"titol,omitempty"`
	Regla         string `json:"regla"`
	Excepcio      string `json:"excepcio,omitempty"`
	ActualitzatEl string `json:"actualitzat_el"`
}

type organisme struct {
	ID              string        `json:"id"`
	Nom             string        `json:"nom"`
	Missio          string        `json:"missio"`
	Estat           string        `json:"estat"`
	PlantillaOrigen string        `json:"plantilla_origen"`
	ReglesHumanes   []reglaHumana `json:"regles_humanes"`
	CreatEl         string        `json:"creat_el"`
	ActualitzatEl   string        `json:"actualitzat_el"`
	// v0.03.2: trets declaratius opcionals (patró de caràcter d'ElizaOS).
	// Només dades: mai codi ni connectors.
	Estil string   `json:"estil,omitempty"`
	Temes []string `json:"temes,omitempty"`
	Trets []string `json:"trets,omitempty"`
	// NodeOrigen: node que va fer l'últim canvi de metadades (desempat
	// determinista de la sincronització). Buit = aquest node.
	NodeOrigen string `json:"node_origen,omitempty"`
	// v0.04.0: governança declarativa opcional per organisme (només dades).
	// Nil = valors per defecte segons la plantilla d'origen.
	Governanca *governancaOrganisme `json:"governanca,omitempty"`
	// v0.04.4: capacitats declaratives opcionals (només dades). Nil = cap
	// xarxa, com v0.04.3. L'activació viu a part, mai en aquest registre.
	Execucio *execucioOrganisme `json:"execucio,omitempty"`
	// v0.04.9: espai de treball. Buit = "personal" (compatibilitat v0.04.8).
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type registreOrganismes struct {
	Versio     int         `json:"versio"`
	ActiuID    string      `json:"actiu_id"`
	Organismes []organisme `json:"organismes"`
}

// plantillaInicial és una plantilla de sèrie del catàleg.
type plantillaInicial struct {
	ID     string        `json:"id"`
	Nom    string        `json:"nom"`
	Missio string        `json:"missio"`
	Regles []reglaHumana `json:"regles_humanes"`
}

func plantillesInicials() []plantillaInicial {
	return []plantillaInicial{
		{ID: "multi-llm-context", Nom: "Multi-LLM Context", Missio: "Change your AI, not your mind. Shared rules and approvals across your desktop assistants.", Regles: []reglaHumana{
			{ID: "r1", Titol: "Ask before changing a saved rule", Regla: "Before changing or deleting a rule or decision saved in 9xADN, ask me and wait for my answer."},
			{ID: "r2", Titol: "Say which assistant you are", Regla: "When you save a note for another assistant, say which assistant wrote it and when."},
		}},
		{ID: "project-guardian", Nom: "Project / Client Guardian", Missio: "Keeps one project or client consistent: checks prices, scope and decisions before anything is shipped.", Regles: []reglaHumana{
			{ID: "r1", Titol: "Check prices and scope", Regla: "Before a proposal or deliverable leaves, check that prices, deadlines and scope match the latest decision saved for this project.", Excepcio: "Unless I explicitly approved a change in writing."},
			{ID: "r2", Titol: "Flag contradictions", Regla: "If a new document contradicts a decision saved for this project, tell me before using it."},
			{ID: "r3", Titol: "No sending without approval", Regla: "Never send anything to the client without my approval."},
		}},
		{ID: "personal-sentinel", Nom: "Personal Sentinel", Missio: "Keeps my local folders tidy, blocks secret leaks and asks for my approval before changing files.", Regles: []reglaHumana{
			{ID: "r1", Titol: "Never share secrets", Regla: "Never copy passwords, tokens or keys into notes, messages or shared files."},
			{ID: "r2", Titol: "Approval before file changes", Regla: "Ask for my approval before moving, renaming or deleting any file."},
			{ID: "r3", Titol: "Keep folders tidy", Regla: "Suggest where a new file belongs instead of leaving it loose, and wait for my yes."},
		}},
	}
}

func plantillaInicialPerID(id string) (plantillaInicial, bool) {
	for _, p := range plantillesInicials() {
		if p.ID == id {
			return p, true
		}
	}
	return plantillaInicial{}, false
}

// registreInicial sembra l'organisme inicial amb les 2 regles humanes de
// sèrie de la plantilla Multi-LLM Context (v0.03.1). Són regles humanes
// normals: la persona les pot editar o treure des del panell. Només
// s'aplica quan organismes.json encara no existeix; un registre ja desat
// (amb les regles que la persona hagi deixat) no es toca mai.
func (n *node) registreInicial() *registreOrganismes {
	araStr := ara(n.ara())
	p, _ := plantillaInicialPerID(organismeInicial)
	return &registreOrganismes{Versio: versioOrganismes, ActiuID: organismeInicial, Organismes: []organisme{{
		ID: organismeInicial, Nom: p.Nom, Missio: p.Missio, Estat: estatOrgActiu, PlantillaOrigen: organismeInicial,
		ReglesHumanes: copiaRegles(p.Regles, araStr), CreatEl: araStr, ActualitzatEl: araStr, WorkspaceID: workspacePersonal,
	}}}
}

func textOrganismeValid(s string, max int, buit bool) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > max || (!buit && strings.TrimSpace(s) == "") {
		return false
	}
	for _, r := range s {
		if r < 0x20 && r != '\n' && r != '\t' || r == 0x7f {
			return false
		}
	}
	return true
}

func reglaValida(r reglaHumana) bool {
	if !reIDRegla.MatchString(r.ID) {
		return false
	}
	return textOrganismeValid(r.Titol, maxTitolRegla, true) && textOrganismeValid(r.Regla, maxTextRegla, false) && textOrganismeValid(r.Excepcio, maxExcepcioRegla, true)
}

// carregaOrganismes llegeix el registre. Si no existeix, torna el registre
// inicial en memòria (no escriu res). Un fitxer enllaçat, massa gran o
// malmès és un error: mai no s'hi escriu a sobre.
func (n *node) carregaOrganismes() (*registreOrganismes, error) {
	raw, err := llegeixPrivat(n.casa, fitxerOrganismes)
	if errors.Is(err, os.ErrNotExist) {
		return n.registreInicial(), nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxOrganismes {
		return nil, ErrFitxerNoSegur
	}
	reg := &registreOrganismes{}
	if err := descodificaEstricte(raw, reg); err != nil || reg.Versio != versioOrganismes {
		return nil, ErrFitxerNoSegur
	}
	if len(reg.Organismes) == 0 || len(reg.Organismes) > maxOrganismesLlista {
		return nil, ErrFitxerNoSegur
	}
	vist := map[string]bool{}
	for i := range reg.Organismes {
		o := &reg.Organismes[i]
		if !slugOrganismeValid(o.ID) || vist[o.ID] || !estatOrganismeValid(o.Estat) || !origenOrganismeValid(o.PlantillaOrigen) ||
			!textOrganismeValid(o.Nom, maxNomOrganisme, false) || !textOrganismeValid(o.Missio, maxMissioOrganisme, true) || len(o.ReglesHumanes) > maxReglesHumanes || !tretsOrganismeValids(o) {
			return nil, ErrFitxerNoSegur
		}
		if !governancaValida(o.Governanca) {
			return nil, ErrFitxerNoSegur
		}
		if !execucioValida(o.Execucio) {
			return nil, ErrFitxerNoSegur
		}
		vist[o.ID] = true
		if o.WorkspaceID == "" || !workspaceIDValid(o.WorkspaceID) {
			o.WorkspaceID = workspacePersonal
		}
		if o.ReglesHumanes == nil {
			o.ReglesHumanes = []reglaHumana{}
		}
		for _, r := range o.ReglesHumanes {
			if !reglaValida(r) {
				return nil, ErrFitxerNoSegur
			}
		}
	}
	if !vist[reg.ActiuID] {
		reg.ActiuID = reg.Organismes[0].ID
	}
	return reg, nil
}

func (n *node) desaOrganismes(reg *registreOrganismes) error {
	raw, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if len(raw) > maxOrganismes {
		return errOrgMassa
	}
	return escriuPrivat(n.casa, fitxerOrganismes, raw)
}

func trobaOrganisme(reg *registreOrganismes, id string) *organisme {
	for i := range reg.Organismes {
		if reg.Organismes[i].ID == id {
			return &reg.Organismes[i]
		}
	}
	return nil
}

// organismeActiu torna l'organisme actiu. Si el registre no es pot llegir de
// manera segura, torna l'inicial perquè la memòria de sempre continuï
// funcionant, i l'error.
func (n *node) organismeActiu() (organisme, *registreOrganismes, error) {
	reg, err := n.carregaOrganismes()
	if err != nil {
		ini := n.registreInicial()
		return ini.Organismes[0], ini, err
	}
	return *trobaOrganisme(reg, reg.ActiuID), reg, nil
}

// ---- fitxers de memòria per organisme ----

// fitxerMemoriaDe torna el nom del fitxer de memòria (mena: "memoria",
// "historial" o "esborrades") d'un organisme. L'inicial fa servir els
// fitxers de sempre.
func fitxerMemoriaDe(id, mena string) string {
	if id == "" || id == organismeInicial {
		switch mena {
		case "historial":
			return fitxerHistorial
		case "esborrades":
			return fitxerEsborrades
		}
		return fitxerMemoria
	}
	switch mena {
	case "historial":
		return "organisme-" + id + "-historial.json"
	case "esborrades":
		return "organisme-" + id + "-esborrades.json"
	}
	return "organisme-" + id + "-memoria.json"
}

// ambitMemoria és l'organisme la memòria del qual es llegeix o es desa.
// Buit = l'organisme actiu.
func (n *node) ambitMemoria(fix string) string {
	if fix != "" {
		return fix
	}
	o, _, _ := n.organismeActiu()
	if !slugOrganismeValid(o.ID) {
		return organismeInicial
	}
	return o.ID
}

// organismeAlWorkspaceActiu resol un organisme del panell. Un id buit no
// cau mai a un organisme d'un altre workspace: si l'espai actiu no en té
// cap, torna errOrgCapAlWorkspace.
func (n *node) organismeAlWorkspaceActiu(id string) (string, error) {
	ws, err := n.carregaWorkspaces()
	if err != nil {
		return "", err
	}
	reg, err := n.carregaOrganismes()
	if err != nil {
		return "", err
	}
	wsID := ws.ActiuID
	if wsID == "" {
		wsID = workspacePersonal
	}
	if id == "" {
		o := trobaOrganisme(reg, reg.ActiuID)
		if o == nil || workspaceDe(*o) != wsID {
			return "", errOrgCapAlWorkspace
		}
		return o.ID, nil
	}
	if !slugOrganismeValid(id) {
		return "", errOrgPeticio
	}
	o := trobaOrganisme(reg, id)
	if o == nil {
		return "", errOrgNoHi
	}
	if workspaceDe(*o) != wsID {
		return "", errOrgCapAlWorkspace
	}
	return o.ID, nil
}

func (n *node) workspaceExisteix(id string) error {
	if id == "" {
		return nil
	}
	if !workspaceIDValid(id) {
		return errWsPeticio
	}
	ws, err := n.carregaWorkspaces()
	if err != nil {
		return err
	}
	if trobaWorkspace(ws, id) == nil {
		return errWsNoHi
	}
	return nil
}

func (p *portaMCP) fitxerMemoriaActual() string {
	return fitxerMemoriaDe(p.n.ambitMemoria(p.ambit), "memoria")
}

func (p *portaMCP) fitxerEsborradesActual() string {
	return fitxerMemoriaDe(p.n.ambitMemoria(p.ambit), "esborrades")
}

func (n *node) fitxerHistorialActual() string {
	return fitxerMemoriaDe(n.ambitMemoria(n.ambitHist), "historial")
}

// ---- identificadors ----

func slugDesDeNom(nom string) string {
	var b strings.Builder
	guio := false
	for _, r := range strings.ToLower(nom) {
		r = senseAccent(r)
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			guio = false
		} else if b.Len() > 0 && !guio {
			b.WriteByte('-')
			guio = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	if s == "" || !slugOrganismeValid(s) {
		s = "organisme"
	}
	return s
}

func senseAccent(r rune) rune {
	switch {
	case strings.ContainsRune("àáâäãå", r):
		return 'a'
	case strings.ContainsRune("èéêë", r):
		return 'e'
	case strings.ContainsRune("ìíîï", r):
		return 'i'
	case strings.ContainsRune("òóôöõ", r):
		return 'o'
	case strings.ContainsRune("ùúûü", r):
		return 'u'
	case r == 'ç':
		return 'c'
	case r == 'ñ':
		return 'n'
	}
	if r > unicode.MaxASCII {
		return '-'
	}
	return r
}

func idLliure(reg *registreOrganismes, base string) string {
	if trobaOrganisme(reg, base) == nil {
		return base
	}
	for i := 2; ; i++ {
		sufix := "-" + itoa(i)
		b := base
		if len(b)+len(sufix) > 48 {
			b = strings.Trim(b[:48-len(sufix)], "-")
		}
		if c := b + sufix; trobaOrganisme(reg, c) == nil {
			return c
		}
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var d []byte
	for i > 0 {
		d = append([]byte{byte('0' + i%10)}, d...)
		i /= 10
	}
	return string(d)
}

func idReglaNou() string {
	var r [6]byte
	_, _ = rand.Read(r[:])
	return "rh-" + hex.EncodeToString(r[:])
}

func copiaRegles(rs []reglaHumana, quan string) []reglaHumana {
	out := make([]reglaHumana, 0, len(rs))
	for _, r := range rs {
		r.ActualitzatEl = quan
		out = append(out, r)
	}
	return out
}

// esborraFitxersOrganisme treu els fitxers de memòria d'un organisme
// esborrat. Des de v0.03.1 també treu els de l'organisme inicial
// (memoria.json, memoria-historial.json, memoria-esborrades.json), perquè
// esborrar-lo sigui tan honest com esborrar qualsevol altre: si es torna a
// crear, comença net i no reapareixen notes fantasma. Només fitxers
// regulars: un enllaç simbòlic (Lstat) no es toca ni se segueix.
func (n *node) esborraFitxersOrganisme(id string) {
	if !slugOrganismeValid(id) {
		return
	}
	for _, mena := range []string{"memoria", "historial", "esborrades"} {
		nom := fitxerMemoriaDe(id, mena)
		p := filepath.Join(n.casa, nom)
		if fi, err := os.Lstat(p); err == nil && fi.Mode().IsRegular() {
			_ = os.Remove(p)
		}
	}
}
