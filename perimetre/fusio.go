package perimetre

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// FusionaEstats combina de manera determinista, commutativa, associativa i
// idempotent diversos estats de la mateixa colònia (un per node personal).
//
// Cada estat d'entrada ha de tenir la seva pròpia cadena d'auditoria vàlida;
// si alguna cadena ha estat alterada o el propietari no coincideix, falla en
// tancat. En cas de conflicte entre nodes, guanya sempre la postura més
// restrictiva (fail-closed): límits més estrictes, denegació sobre aprovació,
// aturada sobre actiu.
func FusionaEstats(estats ...*EstatColonia) (*EstatColonia, error) {
	if len(estats) == 0 {
		return nil, ErrPropietariBuit
	}
	prop := ""
	for _, e := range estats {
		if e == nil {
			return nil, ErrPropietariBuit
		}
		p := strings.TrimSpace(e.Perimetre.Propietari)
		if p == "" {
			return nil, ErrPropietariBuit
		}
		if prop == "" {
			prop = p
		} else if p != prop {
			return nil, ErrPropietariNoAutoritz
		}
		if err := VerificaCadena(e.Registre); err != nil {
			return nil, err
		}
	}

	out := &EstatColonia{
		Perimetre: Perimetre{
			Propietari: prop,
			Pressupost: fusionaPressupostos(estats),
			Destins:    fusionaDestins(estats),
			Aturat:     fusionaAturat(estats),
		},
		Instancies:            fusionaInstancies(estats),
		Coneixement:           fusionaConeixement(estats),
		Intents:               fusionaIntents(estats),
		Pendents:              fusionaPendents(estats),
		AprovacionsConsumides: fusionaConsumides(estats),
		Registre:              fusionaRegistres(estats),
		MemoriaMCP:            fusionaMemoriaEstats(estats),
		LeasesMCP:             fusionaLeasesEstats(estats),
	}
	out.OrganismesMCP = fusionaOrganismesEstats(estats)
	for id := range out.AprovacionsConsumides {
		if sol, ok := out.Pendents[id]; ok && !sol.Consumida {
			sol.Consumida = true
			out.Pendents[id] = sol
		}
	}
	return out, nil
}

func fusionaPressupostos(estats []*EstatColonia) Pressupost {
	out := estats[0].Perimetre.Pressupost.Efectiu()
	for _, e := range estats[1:] {
		p := e.Perimetre.Pressupost.Efectiu()
		out.ProfunditatMaxima = min(out.ProfunditatMaxima, p.ProfunditatMaxima)
		out.MaxInstancies = min(out.MaxInstancies, p.MaxInstancies)
		out.MaxReplicacionsDia = min(out.MaxReplicacionsDia, p.MaxReplicacionsDia)
		out.MaxAccionsCicle = min(out.MaxAccionsCicle, p.MaxAccionsCicle)
		out.BateriaMinimaPct = max(out.BateriaMinimaPct, p.BateriaMinimaPct)
		out.CaducitatAprovacio = min(out.CaducitatAprovacio, p.CaducitatAprovacio)
	}
	return out
}

func fusionaAturat(estats []*EstatColonia) bool {
	for _, e := range estats {
		if e.Perimetre.Aturat {
			return true
		}
	}
	return false
}

func minPositiu(a, b int) int {
	if a <= 0 {
		return b
	}
	if b <= 0 {
		return a
	}
	return min(a, b)
}

func fusionaDestins(estats []*EstatColonia) []Desti {
	byID := map[string]Desti{}
	for _, e := range estats {
		for _, d := range e.Perimetre.Destins {
			id := d.ID
			if norm, err := NormalitzaDesti(id); err == nil {
				id = norm
				d.ID = norm
			}
			cur, ok := byID[id]
			if !ok {
				byID[id] = d
				continue
			}
			cur.Autoritzat = cur.Autoritzat && d.Autoritzat
			cur.NomesLectura = cur.NomesLectura || d.NomesLectura
			cur.AfegitDia = minPositiu(cur.AfegitDia, d.AfegitDia)
			if cur.Etiqueta == "" || (d.Etiqueta != "" && d.Etiqueta < cur.Etiqueta) {
				cur.Etiqueta = d.Etiqueta
			}
			if cur.Classe == "" || (d.Classe != "" && d.Classe < cur.Classe) {
				cur.Classe = d.Classe
			}
			byID[id] = cur
		}
	}
	if len(byID) == 0 {
		return nil
	}
	out := make([]Desti, 0, len(byID))
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		out = append(out, byID[id])
	}
	return out
}

func fusionaInstancies(estats []*EstatColonia) map[string]InstanciaCuc {
	out := map[string]InstanciaCuc{}
	for _, e := range estats {
		for id, inst := range e.Instancies {
			cur, ok := out[id]
			if !ok {
				out[id] = inst
				continue
			}
			cur.Actiu = cur.Actiu || inst.Actiu
			cur.Profunditat = max(cur.Profunditat, inst.Profunditat)
			cur.CreatDia = minPositiu(cur.CreatDia, inst.CreatDia)
			if cur.PareID == "" || (inst.PareID != "" && inst.PareID < cur.PareID) {
				cur.PareID = inst.PareID
			}
			if cur.DestiID == "" || (inst.DestiID != "" && inst.DestiID < cur.DestiID) {
				cur.DestiID = inst.DestiID
			}
			out[id] = cur
		}
	}
	return out
}

func fusionaConeixement(estats []*EstatColonia) map[string]NodeConegut {
	out := map[string]NodeConegut{}
	for _, e := range estats {
		for id, n := range e.Coneixement {
			n.Capacitats = slices.Clone(n.Capacitats)
			slices.Sort(n.Capacitats)
			n.Capacitats = slices.Compact(n.Capacitats)
			cur, ok := out[id]
			if !ok {
				out[id] = n
				continue
			}
			switch {
			case n.VistDia > cur.VistDia:
				out[id] = n
			case n.VistDia == cur.VistDia:
				cur.Actiu = cur.Actiu || n.Actiu
				if cur.ResumEstat == "" || (n.ResumEstat != "" && n.ResumEstat < cur.ResumEstat) {
					cur.ResumEstat = n.ResumEstat
				}
				caps := append(slices.Clone(cur.Capacitats), n.Capacitats...)
				slices.Sort(caps)
				cur.Capacitats = slices.Compact(caps)
				out[id] = cur
			}
		}
	}
	return out
}

func comparaIntent(a, b Intent) int {
	return cmp.Or(
		cmp.Compare(a.Dia, b.Dia),
		cmp.Compare(a.Cicle, b.Cicle),
		cmp.Compare(a.Clau, b.Clau),
		cmp.Compare(a.CucID, b.CucID),
		cmp.Compare(a.Tipus, b.Tipus),
		cmp.Compare(a.DestiID, b.DestiID),
		cmp.Compare(a.Resultat, b.Resultat),
		cmp.Compare(a.Motiu, b.Motiu),
		cmp.Compare(a.RefredamentFinsDia, b.RefredamentFinsDia),
		cmp.Compare(a.ResumEstat, b.ResumEstat),
	)
}

func fusionaIntents(estats []*EstatColonia) []Intent {
	var all []Intent
	for _, e := range estats {
		all = append(all, e.Intents...)
	}
	if len(all) == 0 {
		return nil
	}
	slices.SortFunc(all, comparaIntent)
	return slices.Compact(all)
}

func fusionaPendents(estats []*EstatColonia) map[string]SolicitudAprovacio {
	out := map[string]SolicitudAprovacio{}
	for _, e := range estats {
		for id, sol := range e.Pendents {
			cur, ok := out[id]
			if !ok {
				out[id] = sol
				continue
			}
			cur.Consumida = cur.Consumida || sol.Consumida
			cur.Denegada = cur.Denegada || sol.Denegada
			cur.Aprovada = (cur.Aprovada || sol.Aprovada) && !cur.Denegada
			cur.CreatDia = minPositiu(cur.CreatDia, sol.CreatDia)
			cur.CaducitatDia = minPositiu(cur.CaducitatDia, sol.CaducitatDia)
			out[id] = cur
		}
	}
	return out
}

func fusionaConsumides(estats []*EstatColonia) map[string]bool {
	out := map[string]bool{}
	for _, e := range estats {
		for id, ok := range e.AprovacionsConsumides {
			if ok {
				out[id] = true
			}
		}
	}
	return out
}

type contingutEntrada struct {
	Dia      int
	Cicle    int
	CucID    string
	Tipus    TipusAccio
	DestiID  string
	Resultat ResultatAvaluacio
	Motiu    MotiuDenegacio
}

type clauEntrada struct {
	c     contingutEntrada
	ocurr int
}

func comparaClauEntrada(a, b clauEntrada) int {
	return cmp.Or(
		cmp.Compare(a.c.Dia, b.c.Dia),
		cmp.Compare(a.c.Cicle, b.c.Cicle),
		cmp.Compare(a.c.CucID, b.c.CucID),
		cmp.Compare(a.c.Tipus, b.c.Tipus),
		cmp.Compare(a.c.DestiID, b.c.DestiID),
		cmp.Compare(a.c.Resultat, b.c.Resultat),
		cmp.Compare(a.c.Motiu, b.c.Motiu),
		cmp.Compare(a.ocurr, b.ocurr),
	)
}

func esPrefixCadena(curt, llarg []EntradaRegistre) bool {
	if len(curt) > len(llarg) {
		return false
	}
	for i := range curt {
		if curt[i].Hash != llarg[i].Hash {
			return false
		}
	}
	return true
}

func fusionaRegistres(estats []*EstatColonia) []EntradaRegistre {
	var mesLlarg []EntradaRegistre
	for _, e := range estats {
		if len(e.Registre) > len(mesLlarg) {
			mesLlarg = e.Registre
		}
	}
	if len(mesLlarg) == 0 {
		return nil
	}
	// Via ràpida (sense bifurcació): tots els registres són prefix exacte del més llarg.
	totsPrefix := true
	for _, e := range estats {
		if !esPrefixCadena(e.Registre, mesLlarg) {
			totsPrefix = false
			break
		}
	}
	if totsPrefix {
		return slices.Clone(mesLlarg)
	}

	// Via de bifurcació: conserva el prefix comú amb hashes idèntics i reencadena
	// la cua deduplicada en ordre determinista.
	prefixLen := 0
	for i := 0; i < len(mesLlarg); i++ {
		hash := ""
		iguals := true
		for _, e := range estats {
			if len(e.Registre) <= i {
				continue
			}
			if hash == "" {
				hash = e.Registre[i].Hash
			} else if e.Registre[i].Hash != hash {
				iguals = false
				break
			}
		}
		if !iguals || hash == "" {
			break
		}
		prefixLen = i + 1
	}

	out := make([]EntradaRegistre, 0, len(mesLlarg))
	out = append(out, mesLlarg[:prefixLen]...)
	prev := ""
	if len(out) > 0 {
		prev = out[len(out)-1].Hash
	}

	vistos := map[clauEntrada]struct{}{}
	var cua []clauEntrada
	for _, e := range estats {
		if len(e.Registre) <= prefixLen {
			continue
		}
		compte := map[contingutEntrada]int{}
		for _, ent := range e.Registre[prefixLen:] {
			c := contingutEntrada{
				Dia:      ent.Dia,
				Cicle:    ent.Cicle,
				CucID:    ent.CucID,
				Tipus:    ent.Tipus,
				DestiID:  ent.DestiID,
				Resultat: ent.Resultat,
				Motiu:    ent.Motiu,
			}
			k := clauEntrada{c: c, ocurr: compte[c]}
			compte[c]++
			if _, ok := vistos[k]; !ok {
				vistos[k] = struct{}{}
				cua = append(cua, k)
			}
		}
	}
	slices.SortFunc(cua, comparaClauEntrada)
	for _, k := range cua {
		ent := EntradaRegistre{
			Seq:          len(out) + 1,
			Dia:          k.c.Dia,
			Cicle:        k.c.Cicle,
			CucID:        k.c.CucID,
			Tipus:        k.c.Tipus,
			DestiID:      k.c.DestiID,
			Resultat:     k.c.Resultat,
			Motiu:        k.c.Motiu,
			HashAnterior: prev,
		}
		ent.Hash = calculaHashEntrada(ent)
		prev = ent.Hash
		out = append(out, ent)
	}
	return out
}

func fusionaMemoriaEstats(estats []*EstatColonia) map[string]MemoriaMCP {
	fonts := make([]map[string]MemoriaMCP, 0, len(estats))
	for _, e := range estats {
		if len(e.MemoriaMCP) > 0 {
			fonts = append(fonts, e.MemoriaMCP)
		}
	}
	return FusionaMemoriaMCP(fonts...)
}

func fusionaLeasesEstats(estats []*EstatColonia) map[string]ResumLeaseMCP {
	fonts := make([]map[string]ResumLeaseMCP, 0, len(estats))
	for _, e := range estats {
		if len(e.LeasesMCP) > 0 {
			fonts = append(fonts, e.LeasesMCP)
		}
	}
	return FusionaLeasesMCP(fonts...)
}

// fusionaOrganismesEstats uneix els organismes digitals de tots els shards:
// per cada id es queda la versió amb ActualitzatEl (o EsborratEl si és una
// làpida) més recent, i en cas d'empat el NodeOrigen més gran. Una làpida
// guanya si és igual o posterior a l'última actualització de l'organisme.
//
// Això val per a les metadades. Les notes i les marques de nota esborrada es
// fusionen una per una entre tots els shards vius: canviar una nota no toca
// ActualitzatEl, i triar un sol shard en perdria les notes dels altres.
func fusionaOrganismesEstats(estats []*EstatColonia) map[string]OrganismeSyncMCP {
	out := map[string]OrganismeSyncMCP{}
	for _, e := range estats {
		for _, k := range slices.Sorted(maps.Keys(e.OrganismesMCP)) {
			o := e.OrganismesMCP[k]
			if o.ID == "" {
				o.ID = k
			}
			cur, ok := out[o.ID]
			if !ok || comparaOrganismeSync(o, cur) > 0 {
				out[o.ID] = o
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	for id, o := range out {
		if o.Esborrat {
			continue
		}
		o.Memoria, o.Esborrades = fusionaNotesOrganisme(estats, id)
		out[id] = o
	}
	return out
}

// fusionaNotesOrganisme uneix les notes (la més recent de cada clau) i les
// marques d'esborrat (la més recent de cada clau) d'un organisme viu. Un shard
// anterior a una làpida del mateix organisme no compta: les seves notes són de
// l'organisme que es va esborrar.
func fusionaNotesOrganisme(estats []*EstatColonia, id string) (map[string]MemoriaMCP, map[string]string) {
	var vius []OrganismeSyncMCP
	lapida := ""
	for _, e := range estats {
		for k, o := range e.OrganismesMCP {
			if o.ID != id && (o.ID != "" || k != id) {
				continue
			}
			if !o.Esborrat {
				vius = append(vius, o)
			} else if lapida == "" || ComparaInstantsRFC3339(o.EsborratEl, lapida) > 0 {
				lapida = o.EsborratEl
			}
		}
	}
	var fonts []map[string]MemoriaMCP
	esborrades := map[string]string{}
	for _, o := range vius {
		if lapida != "" && ComparaInstantsRFC3339(o.ActualitzatEl, lapida) <= 0 {
			continue
		}
		fonts = append(fonts, o.Memoria)
		for k, t := range o.Esborrades {
			if !InstantUTCValid(t) {
				continue
			}
			if cur, ok := esborrades[k]; !ok || ComparaInstantsRFC3339(t, cur) > 0 {
				esborrades[k] = t
			}
		}
	}
	if len(esborrades) == 0 {
		esborrades = nil
	}
	return FusionaMemoriaMCP(fonts...), esborrades
}

func instantOrganismeSync(o OrganismeSyncMCP) string {
	if o.Esborrat {
		return o.EsborratEl
	}
	return o.ActualitzatEl
}

func comparaOrganismeSync(a, b OrganismeSyncMCP) int {
	ia, ib := instantOrganismeSync(a), instantOrganismeSync(b)
	if c := ComparaInstantsRFC3339(ia, ib); c != 0 {
		return c
	}
	if a.Esborrat != b.Esborrat {
		if a.Esborrat {
			return 1
		}
		return -1
	}
	if c := strings.Compare(a.NodeOrigen, b.NodeOrigen); c != 0 {
		return c
	}
	if a.Esborrat || b.Esborrat {
		return 0
	}
	return strings.Compare(a.Nom+"\x00"+a.Missio+"\x00"+a.Estat, b.Nom+"\x00"+b.Missio+"\x00"+b.Estat)
}
