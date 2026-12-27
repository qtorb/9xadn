//go:build !js

package main

// v0.03.2: paquet .9x complet d'un organisme digital, a més de la plantilla
// neta de sempre (format "9xadn-organism-template", schema_version 1), que no
// canvia.
//
//	format "9xadn-organism", schema_version 2: identitat, trets declaratius,
//	regles humanes, memòria (amb nomes_lectura, projecte i camps
//	bi-temporals), descartes i estat del cicle de vida.
//
// Només dades: mai codi. Mida limitada, lectura estricta, comprovació de
// secrets i escriptura 0600 amb Lstat (escriuPrivat).
//
//	GET /api/organismes/exporta-complet?id=<slug>   baixa <slug>.9x.json
//	POST /api/organismes/importa                   accepta plantilla o paquet

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/qtorb/9xadn/adapter/telemetria"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
)

const (
	formatPaquet       = "9xadn-organism"
	versioPaquet       = 2
	maxPaquetOrganisme = 2 << 20
	maxDescartesPaquet = 100
)

var errOrgPaquet = errors.New("el paquet .9x d'organisme digital no és vàlid")

func ordreTemporalValid(x entradaMemoria) bool {
	if x.ValidFrom == "" || x.ValidUntil == "" {
		return true
	}
	f, ok1 := instantMemoria(x.ValidFrom)
	u, ok2 := instantMemoria(x.ValidUntil)
	return ok1 && ok2 && u.After(f)
}

type entradaPaquet struct {
	Clau         string `json:"clau"`
	Valor        string `json:"valor"`
	Autor        string `json:"autor,omitempty"`
	NodeOrigen   string `json:"node_origen,omitempty"`
	Actualitzat  string `json:"actualitzat"`
	Versio       int    `json:"versio"`
	NomesLectura bool   `json:"nomes_lectura,omitempty"`
	Projecte     string `json:"projecte,omitempty"`
	ValidFrom    string `json:"valid_from,omitempty"`
	ValidUntil   string `json:"valid_until,omitempty"`
	SupersededBy string `json:"superseded_by,omitempty"`
	Tier         string `json:"tier,omitempty"`
}

type descartPaquet struct {
	Resum          string `json:"resum"`
	Assistent      string `json:"assistent,omitempty"`
	Quan           string `json:"quan"`
	ReconsiderarSi string `json:"reconsiderar_si,omitempty"`
}

type organismePaquet struct {
	ID              string               `json:"id"`
	Nom             string               `json:"nom"`
	Missio          string               `json:"missio"`
	Estat           string               `json:"estat"`
	PlantillaOrigen string               `json:"plantilla_origen"`
	Estil           string               `json:"estil,omitempty"`
	Temes           []string             `json:"temes,omitempty"`
	Trets           []string             `json:"trets,omitempty"`
	ReglesHumanes   []reglaHumana        `json:"regles_humanes"`
	Memoria         []entradaPaquet      `json:"memoria"`
	Descartes       []descartPaquet      `json:"descartes"`
	Governanca      *governancaOrganisme `json:"governanca,omitempty"`
	Execucio        *execucioOrganisme   `json:"execucio,omitempty"`
	CreatEl         string               `json:"creat_el,omitempty"`
	ActualitzatEl   string               `json:"actualitzat_el,omitempty"`
}

type fitxerPaquet struct {
	Format        string          `json:"format"`
	SchemaVersion int             `json:"schema_version"`
	ExportedAt    string          `json:"exported_at"`
	Organism      organismePaquet `json:"organism"`
}

// exportaOrganismeComplet genera el paquet .9x complet. Si algun text conté
// un secret real, no s'exporta res.
func (n *node) exportaOrganismeComplet(id string) (string, []byte, error) {
	if !slugOrganismeValid(id) {
		return "", nil, errOrgPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return "", nil, err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return "", nil, err
	}
	o := trobaOrganisme(reg, id)
	if o == nil {
		return "", nil, errOrgNoHi
	}
	if teSecretOrganisme(o.Nom, o.Missio, o.Estil) || teSecretOrganisme(o.Temes...) || teSecretOrganisme(o.Trets...) {
		return "", nil, errOrgSecret
	}
	if o.Execucio != nil && teSecretOrganisme(textosExecucio(o.Execucio)...) {
		return "", nil, errOrgSecret
	}
	regles := make([]reglaHumana, 0, len(o.ReglesHumanes))
	for _, r := range o.ReglesHumanes {
		if teSecretOrganisme(r.Titol, r.Regla, r.Excepcio) {
			return "", nil, errOrgSecret
		}
		regles = append(regles, reglaHumana{Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio, ActualitzatEl: r.ActualitzatEl})
	}
	p := &portaMCP{n: n, ambit: id}
	m, err := p.carregaMemoria()
	if err != nil {
		return "", nil, err
	}
	mem := make([]entradaPaquet, 0, len(m.Entrades))
	for _, k := range slices.Sorted(maps.Keys(m.Entrades)) {
		x := m.Entrades[k]
		if teSecret(x.Clau, x.Valor, x.Projecte, x.SupersededBy) {
			return "", nil, errOrgSecret
		}
		mem = append(mem, entradaPaquet{Clau: x.Clau, Valor: x.Valor, Autor: x.Autor, NodeOrigen: x.NodeOrigen, Actualitzat: x.Actualitzat, Versio: x.Versio,
			NomesLectura: x.NomesLectura, Projecte: x.Projecte, ValidFrom: x.ValidFrom, ValidUntil: x.ValidUntil, SupersededBy: x.SupersededBy, Tier: tierDesat(x.Tier)})
	}
	desc := []descartPaquet{}
	if f, err := n.carregaDescartes(); err == nil {
		for _, d := range f.Descartes {
			if organismeDeDescart(d) != id {
				continue
			}
			if teSecret(d.Resum, d.ReconsiderarSi) {
				continue
			}
			desc = append(desc, descartPaquet{Resum: d.Resum, Assistent: d.Assistent, Quan: d.Quan, ReconsiderarSi: d.ReconsiderarSi})
		}
	}
	fp := fitxerPaquet{Format: formatPaquet, SchemaVersion: versioPaquet, ExportedAt: ara(n.ara()), Organism: organismePaquet{
		ID: o.ID, Nom: o.Nom, Missio: o.Missio, Estat: o.Estat, PlantillaOrigen: o.PlantillaOrigen, Estil: o.Estil, Temes: o.Temes, Trets: o.Trets,
		ReglesHumanes: regles, Memoria: mem, Descartes: desc, CreatEl: o.CreatEl, ActualitzatEl: o.ActualitzatEl,
		Governanca: copiaGovernanca(o.Governanca),
		Execucio:   copiaExecucio(o.Execucio),
	}}
	raw, err := json.MarshalIndent(fp, "", "  ")
	if err != nil {
		return "", nil, err
	}
	raw = append(raw, '\n')
	if len(raw) > maxPaquetOrganisme {
		return "", nil, errOrgGran
	}
	return o.ID, raw, nil
}

func (p *panell) exportaOrganismeComplet(w http.ResponseWriter, id string) {
	slug, raw, err := p.n.exportaOrganismeComplet(id)
	if err != nil {
		st, codi := codiErrorOrganisme(err)
		if errors.Is(err, errOrgGran) {
			codi = "massa_gran"
		}
		escriuResp(w, st, map[string]string{"error": err.Error(), "codi": codi})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+slug+`.9x.json"`)
	p.n.registraTelemetria(telemetria.EventTemplateExported, map[string]string{"kind": "organism"})
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

// llegeixPaquet valida estrictament un paquet .9x complet.
func llegeixPaquet(raw []byte) (*fitxerPaquet, error) {
	if len(raw) > maxPaquetOrganisme {
		return nil, errOrgGran
	}
	fp := &fitxerPaquet{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(fp); err != nil {
		return nil, errOrgPaquet
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errOrgPaquet
	}
	if fp.Format != formatPaquet || fp.SchemaVersion != versioPaquet {
		return nil, errOrgPaquet
	}
	if fp.ExportedAt != "" && !horaValida(fp.ExportedAt) {
		return nil, errOrgPaquet
	}
	o := &fp.Organism
	o.Nom, o.Missio, o.Estil = netejaText(o.Nom), netejaText(o.Missio), netejaText(o.Estil)
	if !textOrganismeValid(o.Nom, maxNomOrganisme, false) || !textOrganismeValid(o.Missio, maxMissioOrganisme, true) {
		return nil, errOrgPaquet
	}
	if o.ID != "" && !slugOrganismeValid(o.ID) {
		return nil, errOrgPaquet
	}
	if o.Estat == "" {
		o.Estat = estatOrgActiu
	}
	if !estatOrganismeValid(o.Estat) {
		return nil, errOrgPaquet
	}
	if o.PlantillaOrigen == "" {
		o.PlantillaOrigen = "imported"
	}
	if !origenOrganismeValid(o.PlantillaOrigen) {
		return nil, errOrgPaquet
	}
	o.Temes, o.Trets = netejaLlista(o.Temes), netejaLlista(o.Trets)
	if !tretsOrganismeValids(&organisme{Estil: o.Estil, Temes: o.Temes, Trets: o.Trets}) {
		return nil, errOrgPaquet
	}
	if !netejaGovernanca(o.Governanca) {
		return nil, errOrgPaquet
	}
	if !netejaExecucio(o.Execucio) {
		return nil, errOrgPaquet
	}
	if o.Execucio != nil && teSecretOrganisme(textosExecucio(o.Execucio)...) {
		return nil, errOrgSecret
	}
	if teSecretOrganisme(o.Nom, o.Missio, o.Estil) || teSecretOrganisme(o.Temes...) || teSecretOrganisme(o.Trets...) {
		return nil, errOrgSecret
	}
	if len(o.ReglesHumanes) > maxReglesHumanes || len(o.Memoria) > maxEntradesMem || len(o.Descartes) > maxDescartesPaquet {
		return nil, errOrgPaquet
	}
	for i := range o.ReglesHumanes {
		r := &o.ReglesHumanes[i]
		r.Titol, r.Regla, r.Excepcio = netejaText(r.Titol), netejaText(r.Regla), netejaText(r.Excepcio)
		if !textOrganismeValid(r.Titol, maxTitolRegla, true) || !textOrganismeValid(r.Regla, maxTextRegla, false) || !textOrganismeValid(r.Excepcio, maxExcepcioRegla, true) {
			return nil, errOrgPaquet
		}
		if teSecretOrganisme(r.Titol, r.Regla, r.Excepcio) {
			return nil, errOrgSecret
		}
	}
	vistes := map[string]bool{}
	for i := range o.Memoria {
		x := &o.Memoria[i]
		x.Clau = strings.TrimSpace(x.Clau)
		if !textValid(x.Clau, maxClauMemoria, false) || !textValid(x.Valor, maxValorMemoria, true) || vistes[x.Clau] {
			return nil, errOrgPaquet
		}
		vistes[x.Clau] = true
		if x.Projecte != "" && !projecteValid(x.Projecte, true) {
			return nil, errOrgPaquet
		}
		if !horaValida(x.Actualitzat) || x.Versio < 0 {
			return nil, errOrgPaquet
		}
		if !textValid(x.Autor, maxAgent, true) || !textValid(x.NodeOrigen, 128, true) {
			return nil, errOrgPaquet
		}
		e := entradaMemoria{ValidFrom: x.ValidFrom, ValidUntil: x.ValidUntil, SupersededBy: x.SupersededBy}
		if _, ok := normalitzaTier(x.Tier); !ok {
			return nil, errOrgPaquet
		}
		x.Tier = tierDesat(x.Tier)
		if !entradaTemporalValida(e) || !ordreTemporalValid(e) {
			return nil, errOrgPaquet
		}
		if teSecret(x.Clau, x.Valor, x.Projecte) {
			return nil, errOrgSecret
		}
	}
	for i := range o.Descartes {
		d := &o.Descartes[i]
		if !textValid(d.Resum, maxResumDescart, true) || !horaValida(d.Quan) || !textValid(d.Assistent, maxAgent, true) {
			return nil, errOrgPaquet
		}
		c, err := reconsiderarValid(d.ReconsiderarSi)
		if err != nil {
			return nil, errOrgPaquet
		}
		d.ReconsiderarSi = c
		if teSecret(d.Resum) {
			return nil, errOrgSecret
		}
	}
	return fp, nil
}

// esPaquetComplet diu si el JSON és un paquet complet (pel camp format).
func esPaquetComplet(raw []byte) bool {
	var f struct {
		Format string `json:"format"`
	}
	return json.Unmarshal(raw, &f) == nil && f.Format == formatPaquet
}

// importaPaquet crea un organisme nou a partir d'un paquet .9x complet, amb
// la seva memòria, descartes i estat del cicle de vida.
func (n *node) importaPaquet(raw []byte) (string, error) {
	fp, err := llegeixPaquet(raw)
	if err != nil {
		return "", err
	}
	o := fp.Organism
	id := ""
	deixa, err := n.pany()
	if err != nil {
		return "", err
	}
	defer deixa()
	var reg *registreOrganismes
	if n.senseLlavorMultiLLM() && !n.organismesDesats() {
		reg = n.registreSenseLlavor()
	} else {
		reg, err = n.carregaOrganismes()
		if err != nil {
			return "", err
		}
	}
	if len(reg.Organismes) >= maxOrganismesLlista {
		return "", errOrgMassa
	}
	base := slugDesDeNom(o.Nom)
	if o.ID != "" && o.ID != organismeInicial {
		base = o.ID
	}
	if o.PlantillaOrigen != "custom" && o.PlantillaOrigen != "imported" {
		if p, ok := plantillaInicialPerID(o.PlantillaOrigen); ok && p.Nom == o.Nom && o.ID == "" {
			base = p.ID
		}
	}
	id = idLliure(reg, base)
	araStr := ara(n.ara())
	regles := make([]reglaHumana, 0, len(o.ReglesHumanes))
	for _, r := range o.ReglesHumanes {
		quan := r.ActualitzatEl
		if !horaValida(quan) {
			quan = araStr
		}
		regles = append(regles, reglaHumana{ID: idReglaNou(), Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio, ActualitzatEl: quan})
	}
	creat := o.CreatEl
	if !horaValida(creat) {
		creat = araStr
	}
	reg.Organismes = append(reg.Organismes, organisme{ID: id, Nom: o.Nom, Missio: o.Missio, Estat: o.Estat, PlantillaOrigen: o.PlantillaOrigen,
		ReglesHumanes: regles, CreatEl: creat, ActualitzatEl: araStr, Estil: o.Estil, Temes: o.Temes, Trets: o.Trets, NodeOrigen: n.cfg.Node,
		Governanca: governancaImportada(o.Governanca, o.PlantillaOrigen),
		Execucio:   copiaExecucio(o.Execucio)})
	reg.ActiuID = id
	if err := n.desaOrganismes(reg); err != nil {
		return "", err
	}
	m := &fitxerMemoriaJSON{Versio: versioMCP, Entrades: map[string]entradaMemoria{}}
	for _, x := range o.Memoria {
		ver := x.Versio
		if ver <= 0 {
			ver = 1
		}
		sum := sha256.Sum256([]byte(x.Valor))
		autor := x.Autor
		if autor == "" {
			autor = autorHuma
		}
		m.Entrades[x.Clau] = entradaMemoria{Clau: x.Clau, Valor: x.Valor, Autor: autor, NodeOrigen: x.NodeOrigen, Actualitzat: x.Actualitzat, Versio: ver, SHA256: hex.EncodeToString(sum[:]),
			NomesLectura: x.NomesLectura, Projecte: x.Projecte, ValidFrom: x.ValidFrom, ValidUntil: x.ValidUntil, SupersededBy: x.SupersededBy, Tier: tierDesat(x.Tier)}
	}
	if len(m.Entrades) > 0 {
		if err := desaJSON(n.casa, fitxerMemoriaDe(id, "memoria"), m); err != nil {
			return id, err
		}
	}
	if len(o.Descartes) > 0 {
		f, err := n.carregaDescartes()
		if err != nil {
			return id, err
		}
		for _, d := range o.Descartes {
			var r [8]byte
			rid, err := tokenNou()
			if err != nil {
				return id, err
			}
			_ = r
			org := id
			if id == organismeInicial {
				org = ""
			}
			resum := d.Resum
			if resum == "" {
				resum = "Proposta rebutjada"
			}
			f.Descartes = append(f.Descartes, descart{ID: rid[:16], Resum: retalla(resum, maxResumDescart), Assistent: d.Assistent, Quan: d.Quan, ReconsiderarSi: d.ReconsiderarSi, Organisme: org})
		}
		if err := n.desaDescartes(f); err != nil {
			return id, err
		}
	}
	return id, nil
}
