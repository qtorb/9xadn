//go:build !js

package main

// v0.04.6: estat local de l'onboarding. Viu a onboarding.json (0600, os.Root,
// DisallowUnknownFields). No es sincronitza mai: no forma part de cap paquet
// .9x ni de la colònia.

import (
	"os"
	"path/filepath"
)

const (
	fitxerOnboarding = "onboarding.json"
	versioOnboarding = 1
	maxOnboarding    = 16 << 10

	onbPendent   = "pending"
	onbEnCurs    = "in_progress"
	onbCompletat = "completed"
	onbSaltat    = "skipped"

	pasTria     = "tria"
	pasWeb      = "web"
	pasRegla    = "regla"
	pasPermis   = "permis"
	pasConnecta = "connecta"
	pasReinicia = "reinicia"
	pasProva    = "prova"
	pasLlegit   = "llegit"
	// v0.05.0: recorregut de tres passos.
	pasOrganisme = "organisme"
	pasProvaIA   = "prova_ia"
	pasExplora   = "explora"
)

var passosOnboarding = []string{pasTria, pasWeb, pasRegla, pasPermis, pasConnecta, pasReinicia, pasProva, pasLlegit, pasOrganisme, pasProvaIA, pasExplora}

type estatOnboarding struct {
	Versio      int            `json:"versio"`
	Estat       string         `json:"estat"`
	Pas         string         `json:"pas,omitempty"`
	OrganismeID string         `json:"organisme_id,omitempty"`
	Plantilla   string         `json:"plantilla,omitempty"`
	Idioma      string         `json:"idioma,omitempty"`
	Domini      string         `json:"domini,omitempty"`
	Permis      string         `json:"permis,omitempty"`
	IA          string         `json:"ia,omitempty"`
	PasAmagat   bool           `json:"pas_amagat,omitempty"`
	SenseWeb    bool           `json:"sense_web,omitempty"`
	ExecAmagat  bool           `json:"exec_amagat,omitempty"`
	Regla       string         `json:"regla,omitempty"`
	ClaudePIDs  []procesClaude `json:"claude_pids,omitempty"`
}

type vistaOnboarding struct {
	Estat         string         `json:"estat"`
	Pas           string         `json:"pas,omitempty"`
	OrganismeID   string         `json:"organisme_id,omitempty"`
	Plantilla     string         `json:"plantilla,omitempty"`
	Idioma        string         `json:"idioma,omitempty"`
	Domini        string         `json:"domini,omitempty"`
	Permis        string         `json:"permis,omitempty"`
	IA            string         `json:"ia,omitempty"`
	PasAmagat     bool           `json:"pas_amagat,omitempty"`
	SenseWeb      bool           `json:"sense_web,omitempty"`
	ExecAmagat    bool           `json:"exec_amagat,omitempty"`
	Regla         string         `json:"regla,omitempty"`
	ClaudePIDs    []procesClaude `json:"claude_pids,omitempty"`
	Obrir         string         `json:"obrir"`
	Reconnectar   []string       `json:"reconnectar,omitempty"`
	DadesUsades   bool           `json:"dades_usades"`
	PasQueFalta   string         `json:"pas_que_falta,omitempty"`
	PrimeraVegada bool           `json:"primera_vegada"`
}

func estatOnboardingValid(s string) bool {
	return s == onbPendent || s == onbEnCurs || s == onbCompletat || s == onbSaltat
}

func pasOnboardingValid(s string) bool {
	if s == "" {
		return true
	}
	for _, p := range passosOnboarding {
		if p == s {
			return true
		}
	}
	return false
}

func (n *node) carregaOnboarding() estatOnboarding {
	buit := estatOnboarding{Versio: versioOnboarding, Estat: onbPendent, Pas: pasOrganisme}
	raw, err := llegeixPrivat(n.casa, fitxerOnboarding)
	if err != nil {
		return buit
	}
	if len(raw) > maxOnboarding {
		return buit
	}
	var f estatOnboarding
	if descodificaEstricte(raw, &f) != nil || f.Versio != versioOnboarding || !estatOnboardingValid(f.Estat) || !pasOnboardingValid(f.Pas) {
		return buit
	}
	if f.OrganismeID != "" && !slugOrganismeValid(f.OrganismeID) {
		f.OrganismeID = ""
	}
	if f.Plantilla != "" && !plantillaOnboardingValida(f.Plantilla) {
		f.Plantilla = ""
	}
	if f.Idioma != "" && !idiomaPlantillaValid(f.Idioma) {
		f.Idioma = ""
	}
	if f.IA != "" && f.IA != "claude" && f.IA != "cursor" {
		f.IA = ""
	}
	if f.Permis != "" && f.Permis != "allow" && f.Permis != "not_now" {
		f.Permis = ""
	}
	if f.Domini != "" {
		if d, err := netejaDominiOnboarding(f.Domini); err != nil {
			f.Domini = ""
		} else {
			f.Domini = d
		}
	}
	if f.Regla != "" {
		f.Regla = netejaText(f.Regla)
		if !reglaValida(reglaHumana{ID: "r1", Regla: f.Regla}) || teSecretOrganisme(f.Regla) {
			f.Regla = ""
		}
	}
	if f.Estat == onbPendent && f.Pas == "" {
		f.Pas = pasOrganisme
	}
	return f
}

func (n *node) desaOnboarding(f estatOnboarding) error {
	f.Versio = versioOnboarding
	if !estatOnboardingValid(f.Estat) || !pasOnboardingValid(f.Pas) {
		return errOrgPeticio
	}
	return desaJSON(n.casa, fitxerOnboarding, f)
}

func (n *node) organismesDesats() bool {
	_, err := os.Lstat(filepath.Join(n.casa, fitxerOrganismes))
	return err == nil
}

func reglesDeSerie(o organisme) bool {
	p, ok := plantillaInicialPerID(o.PlantillaOrigen)
	if !ok || o.ID != organismeInicial || o.Nom != p.Nom || len(o.ReglesHumanes) != len(p.Regles) {
		return false
	}
	for i, r := range o.ReglesHumanes {
		if r.Regla != p.Regles[i].Regla || r.Titol != p.Regles[i].Titol {
			return false
		}
	}
	return true
}

// dadesUsades: notes, regles pròpies, organismes extra o una IA verificada.
func (n *node) dadesUsades() bool {
	if n.teLecturaVerificada() {
		return true
	}
	reg, err := n.carregaOrganismes()
	if err != nil {
		return true
	}
	notes := n.notesPerOrganisme(reg)
	for _, o := range reg.Organismes {
		if notes[o.ID] > 0 {
			return true
		}
	}
	if !n.organismesDesats() {
		return false
	}
	if len(reg.Organismes) != 1 {
		return true
	}
	return !reglesDeSerie(reg.Organismes[0])
}

func (n *node) teLecturaVerificada() bool {
	reg := (&portaMCP{n: n}).carregaActivitat()
	for _, c := range clientsMCP {
		if lecturaPosteriorAConnexio(reg.Clients[c.ID]) {
			return true
		}
	}
	return lecturaPosteriorAConnexio(reg.Clients["desconegut"])
}

func (n *node) iaJaVerificada() string {
	reg := (&portaMCP{n: n}).carregaActivitat()
	for _, c := range clientsMCP {
		if lecturaPosteriorAConnexio(reg.Clients[c.ID]) {
			return c.ID
		}
	}
	return ""
}

func (n *node) pasQueFalta(dirBustia string) string {
	if n.teLecturaVerificada() {
		return ""
	}
	reconnect := n.clientsCamiDesfasat(dirBustia)
	if len(reconnect) > 0 {
		return ""
	}
	servidor := n.servidorMCP(dirBustia)
	algun := false
	for _, c := range clientsMCP {
		ruta, err := rutaConfigClientReal(c.ID)
		if err != nil {
			continue
		}
		_, conf, inv := estatClientMCP(ruta, servidor)
		if conf && !inv {
			algun = true
			break
		}
	}
	if !algun {
		return pasConnecta
	}
	return pasProva
}

// vistaOnboarding calcula què ha d'obrir el panell.
func (n *node) vistaOnboarding(dirBustia string) vistaOnboarding {
	deixa, err := n.pany()
	if err != nil {
		return vistaOnboarding{Estat: onbPendent, Pas: pasOrganisme, Obrir: "onboarding"}
	}
	defer deixa()
	f := n.carregaOnboarding()
	usades := n.dadesUsades()
	reconnect := n.clientsCamiDesfasat(dirBustia)
	primera := n.primeraVegada()
	v := vistaOnboarding{
		Estat: f.Estat, Pas: f.Pas, OrganismeID: f.OrganismeID, Plantilla: f.Plantilla,
		Idioma: f.Idioma, Domini: f.Domini, Permis: f.Permis, IA: f.IA, PasAmagat: f.PasAmagat,
		SenseWeb: f.SenseWeb, ExecAmagat: f.ExecAmagat, Regla: f.Regla, ClaudePIDs: f.ClaudePIDs,
		DadesUsades: usades, PrimeraVegada: primera, Reconnectar: reconnect,
	}
	switch {
	case f.Estat == onbEnCurs:
		v.Obrir = "onboarding"
		if v.Pas == "" {
			v.Pas = pasOrganisme
		}
	case f.Estat == onbCompletat || f.Estat == onbSaltat:
		v.Obrir = "inici"
		if !f.PasAmagat {
			v.PasQueFalta = n.pasQueFalta(dirBustia)
		}
	case usades:
		v.Obrir = "inici"
	case len(reconnect) > 0 && (n.organismesDesats() || usades):
		v.Obrir = "inici"
	case n.organismesDesats():
		// Ja hi ha un organisme desat: Inici, no la guia antiga.
		v.Obrir = "inici"
	default:
		// v0.06.2: la primera vegada obre Inici amb les plantilles.
		v.Obrir = "inici"
		v.Pas = pasOrganisme
		v.Estat = onbPendent
	}
	if v.Obrir == "inici" && len(reconnect) > 0 {
		v.PasQueFalta = ""
	}
	return v
}

func (n *node) marcaOnboarding(pas, plantilla, idioma, organisme, domini, permis, ia, regla string) error {
	f := n.carregaOnboarding()
	f.Estat = onbEnCurs
	if pas != "" {
		if !pasOnboardingValid(pas) {
			return errOrgPeticio
		}
		f.Pas = pas
	}
	if plantilla != "" {
		if !plantillaOnboardingValida(plantilla) {
			return errOrgPeticio
		}
		f.Plantilla = plantilla
	}
	if idioma != "" {
		if !idiomaPlantillaValid(idioma) {
			return errOrgPeticio
		}
		f.Idioma = idioma
	}
	if organisme != "" {
		if !slugOrganismeValid(organisme) {
			return errOrgPeticio
		}
		f.OrganismeID = organisme
	}
	if domini != "" {
		d, err := netejaDominiOnboarding(domini)
		if err != nil {
			return err
		}
		f.Domini = d
	}
	if permis != "" {
		if permis != "allow" && permis != "not_now" {
			return errOrgPeticio
		}
		f.Permis = permis
		if permis == "not_now" {
			f.ExecAmagat = true
		}
	}
	if ia != "" {
		if ia != "claude" && ia != "cursor" {
			return errOrgPeticio
		}
		f.IA = ia
	}
	if regla != "" {
		r := netejaText(regla)
		if r != "" {
			if !reglaValida(reglaHumana{ID: "r1", Regla: r}) {
				return errOrgPeticio
			}
			if teSecretOrganisme(r) {
				return errOrgSecret
			}
			f.Regla = r
		}
	}
	return n.desaOnboarding(f)
}

func (n *node) desaClaudePIDs() error {
	f := n.carregaOnboarding()
	f.ClaudePIDs = llistaProcessosClaude()
	if f.Estat == onbPendent {
		f.Estat = onbEnCurs
	}
	return n.desaOnboarding(f)
}

func (n *node) marcaSenseWeb() error {
	f := n.carregaOnboarding()
	f.SenseWeb = true
	f.ExecAmagat = true
	f.Permis = "not_now"
	if f.Estat == onbPendent {
		f.Estat = onbEnCurs
	}
	return n.desaOnboarding(f)
}

func (n *node) amagaExecOnboarding() error {
	f := n.carregaOnboarding()
	f.ExecAmagat = true
	if f.Estat != onbCompletat && f.Estat != onbSaltat && f.Estat != onbEnCurs {
		f.Estat = onbSaltat
	}
	return n.desaOnboarding(f)
}

func (n *node) saltaOnboarding() error {
	f := n.carregaOnboarding()
	// v0.05.0: Skip sempre és possible. Si encara no hi ha organisme, es desa
	// Multi-LLM Context perquè Inici no quedi buit.
	if f.OrganismeID == "" && !n.organismesDesats() {
		id, err := n.creaOrganismeOnboarding(peticioCreaOnboarding{Plantilla: plantillaMultiLLM, Idioma: "en", SenseWeb: true})
		if err != nil {
			return err
		}
		f = n.carregaOnboarding()
		f.OrganismeID = id
	}
	f.Estat = onbSaltat
	f.Pas = ""
	return n.desaOnboarding(f)
}

func (n *node) completaOnboarding() error {
	f := n.carregaOnboarding()
	f.Estat = onbCompletat
	f.Pas = pasLlegit
	return n.desaOnboarding(f)
}

func (n *node) amagaPasOnboarding() error {
	f := n.carregaOnboarding()
	if f.Estat != onbCompletat && f.Estat != onbSaltat {
		f.Estat = onbSaltat
	}
	f.PasAmagat = true
	return n.desaOnboarding(f)
}

// repeteixOnboarding deixa l'estat a punt per crear un organisme nou.
// No toca cap organisme existent.
func (n *node) repeteixOnboarding() error {
	return n.desaOnboarding(estatOnboarding{Versio: versioOnboarding, Estat: onbEnCurs, Pas: pasOrganisme})
}
