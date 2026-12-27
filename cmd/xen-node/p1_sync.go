//go:build !js

package main

// v0.03.2: sincronització E2E per organisme digital entre els dispositius
// del mateix propietari.
//
//   - La memòria de l'organisme inicial continua viatjant a memoria_mcp, ara
//     amb nomes_lectura, projecte i els camps bi-temporals.
//   - Tots els organismes (també l'inicial) publiquen metadades, trets i
//     regles humanes a organismes_mcp; els que no són l'inicial hi publiquen
//     també la seva memòria i les notes esborrades.
//   - Un organisme esborrat deixa una làpida (organismes-lapides.json) perquè
//     un parell no el faci reaparèixer.
//   - Un organisme pausat o hibernat mai no és sobreescrit per la
//     sincronització.
//   - Conflictes: l'últim que escriu guanya per actualitzat_el, amb el node
//     d'origen com a desempat determinista. Tot passa amb el pany del node.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/qtorb/9xadn/perimetre"
)

const (
	fitxerLapides = "organismes-lapides.json"
	maxLapides    = 256 << 10
)

type lapidaOrganisme struct {
	EsborratEl string `json:"esborrat_el"`
	NodeOrigen string `json:"node_origen,omitempty"`
}

type fitxerLapidesJSON struct {
	Versio  int                        `json:"versio"`
	Lapides map[string]lapidaOrganisme `json:"lapides"`
}

func (n *node) carregaLapides() (*fitxerLapidesJSON, error) {
	f := &fitxerLapidesJSON{Versio: 1, Lapides: map[string]lapidaOrganisme{}}
	raw, err := llegeixPrivat(n.casa, fitxerLapides)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxLapides {
		return nil, ErrFitxerNoSegur
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != 1 {
		return nil, ErrFitxerNoSegur
	}
	if f.Lapides == nil {
		f.Lapides = map[string]lapidaOrganisme{}
	}
	for id, l := range f.Lapides {
		if !slugOrganismeValid(id) || !horaValida(l.EsborratEl) {
			delete(f.Lapides, id)
		}
	}
	return f, nil
}

func (n *node) desaLapida(id string, o *organisme) {
	f, err := n.carregaLapides()
	if err != nil {
		return
	}
	t := n.ara().UTC()
	// La làpida ha de ser posterior a l'última versió coneguda de
	// l'organisme, encara que el rellotge no hagi avançat.
	if o != nil {
		if prev, err := time.Parse(time.RFC3339Nano, o.ActualitzatEl); err == nil && !t.After(prev) {
			t = prev.Add(time.Millisecond)
		}
	}
	f.Lapides[id] = lapidaOrganisme{EsborratEl: ara(t), NodeOrigen: n.cfg.Node}
	if len(f.Lapides) > 200 {
		// Treu les més antigues.
		ids := slices.Sorted(maps.Keys(f.Lapides))
		slices.SortFunc(ids, func(a, b string) int {
			return perimetre.ComparaInstantsRFC3339(f.Lapides[a].EsborratEl, f.Lapides[b].EsborratEl)
		})
		for _, x := range ids[:len(f.Lapides)-200] {
			delete(f.Lapides, x)
		}
	}
	_ = desaJSON(n.casa, fitxerLapides, f)
}

// memoriaSyncDe converteix una entrada local al format de sincronització.
func memoriaSyncDe(x entradaMemoria) perimetre.MemoriaMCP {
	return perimetre.MemoriaMCP{
		Clau: x.Clau, Valor: x.Valor, Autor: x.Autor, NodeOrigen: x.NodeOrigen, Actualitzat: x.Actualitzat,
		Versio: x.Versio, SHA256: x.SHA256, NomesLectura: x.NomesLectura, Projecte: x.Projecte,
		ValidFrom: x.ValidFrom, ValidUntil: x.ValidUntil, SupersededBy: x.SupersededBy,
		Tier: tierDesat(x.Tier),
	}
}

// tierDesat normalitza el tier per desar-lo o sincronitzar-lo ("" = core).
func tierDesat(s string) string {
	t, ok := normalitzaTier(s)
	if !ok {
		return ""
	}
	return t
}

// tierSync tria el tier de la versió guanyadora amb el mateix criteri que
// aplicaExtresSync: si la guanyadora no porta cap extra (node antic) i el
// valor no ha canviat, es conserva el tier local.
func tierSync(prev entradaMemoria, ok bool, x perimetre.MemoriaMCP) string {
	if ok && !x.NomesLectura && x.Projecte == "" && x.ValidFrom == "" && x.ValidUntil == "" && x.SupersededBy == "" && x.Tier == "" && prev.Valor == x.Valor {
		return prev.Tier
	}
	return tierDesat(x.Tier)
}

// aplicaExtresSync copia nomes_lectura, projecte i camps bi-temporals de la
// versió guanyadora. Si la guanyadora no en porta cap (node antic) i el
// valor no ha canviat, es conserven els locals.
func aplicaExtresSync(prev entradaMemoria, ok bool, x perimetre.MemoriaMCP) (bool, string, string, string, string) {
	if ok && !x.NomesLectura && x.Projecte == "" && x.ValidFrom == "" && x.ValidUntil == "" && x.SupersededBy == "" && prev.Valor == x.Valor {
		return prev.NomesLectura, prev.Projecte, prev.ValidFrom, prev.ValidUntil, prev.SupersededBy
	}
	vf, vu, sb := x.ValidFrom, x.ValidUntil, x.SupersededBy
	if !instantMemoriaValid(vf) {
		vf = ""
	}
	if !instantMemoriaValid(vu) {
		vu = ""
	}
	if sb != "" && (!textValid(sb, maxClauMemoria, true) || teSecret(sb)) {
		sb = ""
	}
	proj := x.Projecte
	if proj != "" && (!projecteValid(proj, true) || teSecret(proj)) {
		proj = ""
	}
	return x.NomesLectura, proj, vf, vu, sb
}

func nodeOrigenDe(n *node, o organisme) string {
	if o.NodeOrigen != "" {
		return o.NodeOrigen
	}
	return n.cfg.Node
}

// comparaMeta compara (instant, node) de manera determinista.
func comparaMeta(ia, na, ib, nb string) int {
	if c := perimetre.ComparaInstantsRFC3339(ia, ib); c != 0 {
		return c
	}
	return strings.Compare(na, nb)
}

func aturatOrg(o organisme) bool {
	return o.Estat == estatOrgPausat || o.Estat == estatOrgHibernat
}

func organismeSyncValid(o perimetre.OrganismeSyncMCP) bool {
	if !slugOrganismeValid(o.ID) {
		return false
	}
	if o.Esborrat {
		return horaValida(o.EsborratEl)
	}
	if !horaValida(o.ActualitzatEl) || !estatOrganismeValid(o.Estat) || !origenOrganismeValid(o.PlantillaOrigen) {
		return false
	}
	if !textOrganismeValid(o.Nom, maxNomOrganisme, false) || !textOrganismeValid(o.Missio, maxMissioOrganisme, true) {
		return false
	}
	if !tretsOrganismeValids(&organisme{Estil: o.Estil, Temes: o.Temes, Trets: o.Trets, NodeOrigen: o.NodeOrigen}) {
		return false
	}
	if teSecretOrganisme(o.Nom, o.Missio, o.Estil) || teSecretOrganisme(o.Temes...) || teSecretOrganisme(o.Trets...) {
		return false
	}
	if len(o.ReglesHumanes) > maxReglesHumanes {
		return false
	}
	vist := map[string]bool{}
	for _, r := range o.ReglesHumanes {
		rh := reglaHumana{ID: r.ID, Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio}
		if !reglaValida(rh) || vist[r.ID] || teSecretOrganisme(r.Titol, r.Regla, r.Excepcio) {
			return false
		}
		vist[r.ID] = true
	}
	return true
}

// sincronitzaOrganismes aplica la sincronització de metadades, regles,
// làpides i memòria de tots els organismes, i publica l'estat local
// resultant a e.OrganismesMCP. Es crida amb el pany agafat.
func (n *node) sincronitzaOrganismes(e *perimetre.EstatColonia) {
	reg, err := n.carregaOrganismes()
	if err != nil {
		return
	}
	lap, err := n.carregaLapides()
	araStr := ara(n.ara())
	remots := map[string]perimetre.OrganismeSyncMCP{}
	for k, o := range e.OrganismesMCP {
		if o.ID == "" {
			o.ID = k
		}
		if !organismeSyncValid(o) {
			continue
		}
		if !o.Esborrat && perimetre.InstantPosteriorA(o.ActualitzatEl, araStr, perimetre.MaxFuturMemoriaMCP) {
			continue
		}
		remots[o.ID] = o
	}
	canviReg := false
	lapCanvi := false

	// 1. Làpides remotes: esborren organismes locals més antics.
	for _, id := range slices.Sorted(maps.Keys(remots)) {
		r := remots[id]
		if !r.Esborrat {
			continue
		}
		if l, ok := lap.Lapides[id]; !ok || comparaMeta(r.EsborratEl, r.NodeOrigen, l.EsborratEl, l.NodeOrigen) > 0 {
			lap.Lapides[id] = lapidaOrganisme{EsborratEl: r.EsborratEl, NodeOrigen: r.NodeOrigen}
			lapCanvi = true
		}
		o := trobaOrganisme(reg, id)
		if o == nil || len(reg.Organismes) <= 1 || aturatOrg(*o) {
			continue
		}
		if perimetre.ComparaInstantsRFC3339(r.EsborratEl, o.ActualitzatEl) < 0 {
			continue // l'organisme s'ha tornat a crear o canviar després
		}
		resta := make([]organisme, 0, len(reg.Organismes)-1)
		for _, x := range reg.Organismes {
			if x.ID != id {
				resta = append(resta, x)
			}
		}
		reg.Organismes = resta
		if reg.ActiuID == id {
			reg.ActiuID = resta[0].ID
		}
		canviReg = true
		if err := n.desaOrganismes(reg); err == nil {
			n.esborraFitxersOrganisme(id)
			n.esborraLeasesOrganisme(id)
		}
	}

	// 2. Organismes remots vius: alta o actualització de metadades.
	for _, id := range slices.Sorted(maps.Keys(remots)) {
		r := remots[id]
		if r.Esborrat {
			continue
		}
		if l, ok := lap.Lapides[id]; ok && perimetre.ComparaInstantsRFC3339(l.EsborratEl, r.ActualitzatEl) >= 0 {
			continue // esborrat aquí o en un altre node després d'aquesta versió
		}
		o := trobaOrganisme(reg, id)
		if o == nil {
			if len(reg.Organismes) >= maxOrganismesLlista {
				continue
			}
			creat := r.CreatEl
			if !horaValida(creat) {
				creat = r.ActualitzatEl
			}
			reg.Organismes = append(reg.Organismes, organisme{ID: id, Nom: r.Nom, Missio: r.Missio, Estat: r.Estat, PlantillaOrigen: r.PlantillaOrigen,
				ReglesHumanes: reglesDeSync(r.ReglesHumanes), CreatEl: creat, ActualitzatEl: r.ActualitzatEl, Estil: r.Estil, Temes: r.Temes, Trets: r.Trets, NodeOrigen: r.NodeOrigen})
			canviReg = true
			if l, ok := lap.Lapides[id]; ok && comparaMeta(r.ActualitzatEl, r.NodeOrigen, l.EsborratEl, l.NodeOrigen) > 0 {
				delete(lap.Lapides, id)
				lapCanvi = true
			}
			continue
		}
		if aturatOrg(*o) {
			continue // pausat o hibernat: mai sobreescrit
		}
		if comparaMeta(r.ActualitzatEl, r.NodeOrigen, o.ActualitzatEl, nodeOrigenDe(n, *o)) <= 0 {
			continue
		}
		o.Nom, o.Missio, o.Estat, o.PlantillaOrigen = r.Nom, r.Missio, r.Estat, r.PlantillaOrigen
		o.Estil, o.Temes, o.Trets = r.Estil, r.Temes, r.Trets
		o.ReglesHumanes = reglesDeSync(r.ReglesHumanes)
		o.ActualitzatEl, o.NodeOrigen = r.ActualitzatEl, r.NodeOrigen
		canviReg = true
	}
	if canviReg {
		if err := n.desaOrganismes(reg); err != nil {
			return
		}
	}
	if lapCanvi {
		_ = desaJSON(n.casa, fitxerLapides, lap)
	}

	// 3. Memòria dels organismes que no són l'inicial.
	for i := range reg.Organismes {
		o := reg.Organismes[i]
		if o.ID == organismeInicial || aturatOrg(o) {
			continue
		}
		r, ok := remots[o.ID]
		if !ok || r.Esborrat {
			continue
		}
		n.fusionaMemoriaOrganisme(o.ID, r)
	}

	// 4. Publica l'estat local.
	pub := map[string]perimetre.OrganismeSyncMCP{}
	for _, o := range reg.Organismes {
		s := perimetre.OrganismeSyncMCP{ID: o.ID, Nom: o.Nom, Missio: o.Missio, Estat: o.Estat, PlantillaOrigen: o.PlantillaOrigen,
			Estil: o.Estil, Temes: o.Temes, Trets: o.Trets, CreatEl: o.CreatEl, ActualitzatEl: o.ActualitzatEl, NodeOrigen: nodeOrigenDe(n, o)}
		for _, r := range o.ReglesHumanes {
			s.ReglesHumanes = append(s.ReglesHumanes, perimetre.ReglaSyncMCP{ID: r.ID, Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio, ActualitzatEl: r.ActualitzatEl})
		}
		if o.ID != organismeInicial {
			p := &portaMCP{n: n, ambit: o.ID}
			if m, err := p.carregaMemoria(); err == nil {
				mem := map[string]perimetre.MemoriaMCP{}
				for k, x := range m.Entrades {
					y := memoriaSyncDe(x)
					if y.Clau == "" {
						y.Clau = k
					}
					if y.NodeOrigen == "" {
						y.NodeOrigen = n.cfg.Node
					}
					if perimetre.MemoriaSegura(y) {
						mem[y.Clau] = y
					}
				}
				if len(mem) > 0 {
					s.Memoria = perimetre.FusionaMemoriaMCP(mem)
				}
			}
			if esb, err := p.carregaEsborrades(); err == nil && len(esb.Esborrades) > 0 {
				s.Esborrades = map[string]string{}
				for k, t := range esb.Esborrades {
					if horaValida(t) && textValid(k, maxClauMemoria, false) && !teSecret(k) {
						s.Esborrades[k] = t
					}
				}
			}
		}
		pub[o.ID] = s
	}
	for id, l := range lap.Lapides {
		if trobaOrganisme(reg, id) != nil {
			continue
		}
		pub[id] = perimetre.OrganismeSyncMCP{ID: id, Esborrat: true, EsborratEl: l.EsborratEl, NodeOrigen: l.NodeOrigen}
	}
	if len(pub) == 0 {
		pub = nil
	}
	e.OrganismesMCP = pub
}

func reglesDeSync(rs []perimetre.ReglaSyncMCP) []reglaHumana {
	out := make([]reglaHumana, 0, len(rs))
	for _, r := range rs {
		out = append(out, reglaHumana{ID: r.ID, Titol: r.Titol, Regla: r.Regla, Excepcio: r.Excepcio, ActualitzatEl: r.ActualitzatEl})
	}
	return out
}

// versioDelPropietari diu si una versió rebuda d'un altre ordinador del
// propietari pot substituir una nota protegida d'aquí. Només si també és
// protegida, la va escriure la persona i és estrictament més nova.
//
// La prova és NomesLectura: només es posa des del panell, i cap eina MCP no la
// pot posar ni canviar una nota que la tingui. L'autor sol no prova res, perquè
// un assistent declara el nom que vol, també «huma».
func versioDelPropietari(local entradaMemoria, x perimetre.MemoriaMCP) bool {
	return x.NomesLectura && x.Autor == autorHuma && perimetre.InstantUTCValid(x.Actualitzat) &&
		perimetre.ComparaInstantsRFC3339(x.Actualitzat, local.Actualitzat) > 0
}

// desaVersioDe desa l'estat anterior d'una nota a l'historial de l'organisme
// id (no necessàriament l'actiu). Cal tenir el pany del node.
func (n *node) desaVersioDe(id string, prev entradaMemoria) error {
	abans := n.ambitHist
	n.ambitHist = id
	defer func() { n.ambitHist = abans }()
	return n.desaVersio(prev, motiuActualitzada)
}

// fusionaMemoriaOrganisme fusiona la memòria remota d'un organisme amb la
// local: guanya l'entrada més recent; les notes esborrades pel propietari no
// reapareixen si la versió remota no és posterior; les notes que un parell
// ha esborrat després de l'última versió local s'esborren aquí.
func (n *node) fusionaMemoriaOrganisme(id string, r perimetre.OrganismeSyncMCP) {
	p := &portaMCP{n: n, ambit: id}
	m, err := p.carregaMemoria()
	if err != nil {
		return
	}
	esb, err := p.carregaEsborrades()
	if err != nil {
		return
	}
	araStr := ara(n.ara())
	canviat, esbCanviat := false, false
	remots := map[string]perimetre.MemoriaMCP{}
	for k, x := range r.Memoria {
		if x.Clau == "" {
			x.Clau = k
		}
		x.Clau = strings.TrimSpace(x.Clau)
		if perimetre.InstantPosteriorA(x.Actualitzat, araStr, perimetre.MaxFuturMemoriaMCP) || !perimetre.MemoriaSegura(x) {
			continue
		}
		remots[x.Clau] = x
	}
	fusionada := perimetre.FusionaMemoriaMCP(remots)
	for _, k := range slices.Sorted(maps.Keys(fusionada)) {
		x := fusionada[k]
		prev, ok := m.Entrades[k]
		if ok {
			if prev.NomesLectura && !versioDelPropietari(prev, x) {
				continue
			}
			local := memoriaSyncDe(prev)
			if local.NodeOrigen == "" {
				local.NodeOrigen = n.cfg.Node
			}
			if perimetre.ComparaInstantsRFC3339(x.Actualitzat, prev.Actualitzat) < 0 || (perimetre.ComparaInstantsRFC3339(x.Actualitzat, prev.Actualitzat) == 0 && strings.Compare(x.NodeOrigen, local.NodeOrigen) <= 0) {
				continue
			}
			if x.Valor == prev.Valor && x.Actualitzat == prev.Actualitzat {
				continue
			}
			if prev.NomesLectura && n.desaVersioDe(id, prev) != nil {
				continue // sense poder-ho desfer, es queda la versió local
			}
		} else if t, ok := esb.Esborrades[k]; ok {
			if perimetre.ComparaInstantsRFC3339(x.Actualitzat, t) <= 0 {
				continue
			}
			delete(esb.Esborrades, k)
			esbCanviat = true
		}
		if !ok && len(m.Entrades) >= maxEntradesMem {
			continue
		}
		sha := x.SHA256
		if sha == "" {
			sum := sha256.Sum256([]byte(x.Valor))
			sha = hex.EncodeToString(sum[:])
		}
		ver := x.Versio
		if ver <= 0 {
			ver = 1
		}
		nl, proj, vf, vu, sb := aplicaExtresSync(prev, ok, x)
		m.Entrades[k] = entradaMemoria{Clau: x.Clau, Valor: x.Valor, Autor: x.Autor, NodeOrigen: x.NodeOrigen, Actualitzat: x.Actualitzat, Versio: ver, SHA256: sha,
			NomesLectura: nl, Projecte: proj, ValidFrom: vf, ValidUntil: vu, SupersededBy: sb, Tier: tierSync(prev, ok, x)}
		canviat = true
	}
	for k, t := range r.Esborrades {
		if !horaValida(t) {
			continue
		}
		prev, ok := m.Entrades[k]
		if !ok || prev.NomesLectura || perimetre.ComparaInstantsRFC3339(t, prev.Actualitzat) < 0 {
			continue
		}
		delete(m.Entrades, k)
		esb.Esborrades[k] = t
		canviat, esbCanviat = true, true
	}
	if canviat {
		_ = desaJSON(n.casa, fitxerMemoriaDe(id, "memoria"), m)
	}
	if esbCanviat {
		_ = p.desaEsborrades(esb)
	}
}

// esborraLeasesOrganisme treu el fitxer de leases propi d'un organisme.
func (n *node) esborraLeasesOrganisme(id string) {
	if !slugOrganismeValid(id) || id == organismeInicial {
		return
	}
	nom := fitxerLeasesDe(id)
	if fi, err := os.Lstat(n.casa + string(os.PathSeparator) + nom); err == nil && fi.Mode().IsRegular() {
		_ = os.Remove(n.casa + string(os.PathSeparator) + nom)
	}
}

// marcaCanviOrganisme marca un canvi local de metadades o regles humanes:
// actualitzat_el estrictament posterior a l'anterior (encara que el rellotge
// no hagi avançat) i node_origen = aquest node, perquè l'últim que escriu
// guanyi de debò i el node només desempati.
func (n *node) marcaCanviOrganisme(o *organisme) {
	t := n.ara().UTC()
	if prev, err := time.Parse(time.RFC3339Nano, o.ActualitzatEl); err == nil && !t.After(prev) {
		t = prev.Add(time.Millisecond)
	}
	o.ActualitzatEl = ara(t)
	o.NodeOrigen = n.cfg.Node
}
