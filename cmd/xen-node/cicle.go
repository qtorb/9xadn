//go:build !js

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/qtorb/9xadn/adapter/bustia"
	"github.com/qtorb/9xadn/brot"
	"github.com/qtorb/9xadn/perimetre"
)

// opcions are the physical brakes and the approval given on the command line.
type opcions struct {
	Bateria   int
	Carregant bool
	Aprovacio string
	// AbansAlliberarPort es crida en començar l'aturada, abans de tancar
	// el listener. El mode aplicació hi esborra el panell.url propi.
	AbansAlliberarPort func()
}

func (o opcions) dispositiu() perimetre.EstatDispositiu {
	return perimetre.EstatDispositiu{BateriaPct: o.Bateria, EnCarrega: o.Carregant}
}

// peticioGermina is what germina asks.
type peticioGermina struct {
	Desti       string
	Proposit    string
	TTL         int
	Organs      []brot.Organ
	PareID      string
	Profunditat int
}

// respostaGermina is the verdict of a germination, safe to print.
type respostaGermina struct {
	Resultat  string `json:"resultat"`
	Motiu     string `json:"motiu,omitempty"`
	Solicitud string `json:"solicitud,omitempty"`
	Brot      string `json:"brot,omitempty"`
	Desti     string `json:"desti,omitempty"`
	Avisat    bool   `json:"avis_remot,omitempty"`
}

func motiuText(m perimetre.MotiuDenegacio, err error) string {
	if err != nil {
		return string(m) + ": " + err.Error()
	}
	return string(m)
}

// aprovacioAprovada finds an approved, unused approval for this exact action,
// so that a germination or activation repeated after the owner's tap goes on.
func aprovacioAprovada(e *perimetre.EstatColonia, cuc string, tipus perimetre.TipusAccio, desti string, d int) string {
	for _, id := range slices.Sorted(maps.Keys(e.Pendents)) {
		s := e.Pendents[id]
		if s.Aprovada && !s.Denegada && !s.Consumida && !e.AprovacionsConsumides[id] &&
			s.CucID == cuc && s.Tipus == tipus && s.DestiID == desti && d <= s.CaducitatDia {
			return id
		}
	}
	return ""
}

func (n *node) avisa(ctx context.Context, s perimetre.SolicitudAprovacio) bool {
	if n.avisErr != nil && n.log != nil {
		fmt.Fprintln(n.log, "xen-node: notificador remot mal configurat; la sol·licitud queda pendent al panell")
	}
	if n.avis == nil {
		return false
	}
	if err := n.avis.Notifica(ctx, s); err != nil {
		if n.log != nil {
			fmt.Fprintln(n.log, "xen-node: no s'ha pogut enviar l'avís remot; la sol·licitud queda pendent al panell")
		}
		return false
	}
	return true
}

// ordresNoves returns the hashes of the verified global freeze orders not yet
// acknowledged by a repren on this node.
func (n *node) ordresNoves(ctx context.Context, b *bustia.Bustia, l *estatLocal) ([]string, error) {
	ordres, err := b.RecullAturaTot(ctx, n.cfg.Node)
	if err != nil {
		return nil, err
	}
	c, err := n.confia()
	if err != nil {
		return nil, err
	}
	var noves []string
	for _, raw := range ordres {
		signada := false
		for _, id := range slices.Sorted(maps.Keys(c)) {
			if len(c[id].Ed25519) > 0 && n.verificaSignatura(raw, c[id].Ed25519) {
				signada = true
				break
			}
		}
		if !signada {
			continue // an unsigned or foreign order is ignored
		}
		if h := sumaOrdre(raw); !slices.Contains(l.OrdresVistes, h) && !slices.Contains(noves, h) {
			noves = append(noves, h)
		}
	}
	return noves, nil
}

// atura freezes the colony and every living brot of this node.
func atura(e *perimetre.EstatColonia, l *estatLocal, d int, propietari string) {
	if !e.Perimetre.Aturat {
		_ = e.ResolAprovacio(perimetre.DecisioHumana{Propietari: propietari, Accio: perimetre.DecisioAturaTot}, d)
	}
	for _, bl := range l.Brots {
		bl.Brot = brot.AplicaAturaTot(bl.Brot)
		bl.Solicitud = ""
	}
}

// germina runs brot.Germina against the colony, notifies a pending request,
// or seals, signs and publishes the brot for its target node.
func (n *node) germina(ctx context.Context, dirBustia string, p peticioGermina, o opcions) (respostaGermina, error) {
	desti, err := normalitzaNode(p.Desti)
	if err != nil {
		return respostaGermina{}, err
	}
	if p.TTL <= 0 {
		p.TTL = 3
	}
	if p.PareID == "" {
		p.PareID = pareDefecte
	}
	deixa, err := n.pany()
	if err != nil {
		return respostaGermina{}, err
	}
	defer deixa()
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return respostaGermina{}, err
	}
	defer b.Tanca()
	l, err := n.carregaLocal()
	if err != nil {
		return respostaGermina{}, err
	}
	emp, err := n.empaquetador()
	if err != nil {
		return respostaGermina{}, err
	}
	d := dia(n.ara())
	noves, err := n.ordresNoves(ctx, b, l)
	if err != nil {
		return respostaGermina{}, err
	}
	if len(noves) > 0 {
		atura(e, l, d, n.cfg.Propietari)
	}
	l.Cicle++
	s := brot.SolicitudGerminacio{
		PareID: p.PareID, Profunditat: p.Profunditat, NodeOrigen: n.cfg.Node, NodeDesti: desti,
		OrgansRequerits: p.Organs, Proposit: p.Proposit, TTLDies: p.TTL,
		AprovacioID: o.Aprovacio, Dia: d, Cicle: l.Cicle, Dispositiu: o.dispositiu(),
	}
	if s.AprovacioID == "" && !e.Perimetre.Aturat {
		s.AprovacioID = aprovacioAprovada(e, p.PareID, perimetre.TipusReplica, desti, d)
	}
	r, err := brot.Germina(e, s)
	if err != nil {
		return respostaGermina{}, err
	}
	out := respostaGermina{Resultat: string(r.Resultat), Motiu: motiuText(r.Motiu, r.MotiuBrot), Desti: desti}
	switch {
	case r.Resultat == perimetre.ResultatPendent && r.Solicitud != nil:
		out.Solicitud = r.Solicitud.ID
		g, ok := l.Germinacions[r.Solicitud.ID]
		if !ok {
			g = &germinacio{Solicitud: r.Solicitud.ID, PareID: p.PareID, Profunditat: p.Profunditat, Desti: desti,
				Organs: organsText(p.Organs), Proposit: p.Proposit, TTL: p.TTL}
			l.Germinacions[r.Solicitud.ID] = g
		}
		if !g.Avisat {
			g.Avisat = n.avisa(ctx, *r.Solicitud)
		}
		out.Avisat = g.Avisat
	case r.Resultat == perimetre.ResultatPermes && r.Brot != nil:
		blocs, err := r.Brot.CodificaBlocs()
		if err != nil {
			return respostaGermina{}, err
		}
		raw, err := emp.Segella(ctx, blocs, desti)
		if err != nil {
			return respostaGermina{}, err
		}
		if err := b.PublicaBrot(ctx, desti, raw); err != nil {
			return respostaGermina{}, err
		}
		m := brot.MemoriaDeBrot(*r.Brot)
		l.Brots[r.Brot.Manifest.ID] = &brotLocal{Brot: *r.Brot, Coneixement: m.Coneixement, Intents: m.Intents, Publicat: true}
		out.Brot = r.Brot.Manifest.ID
		for id, g := range l.Germinacions {
			if g.Desti == desti && g.Proposit == p.Proposit {
				delete(l.Germinacions, id)
			}
		}
	}
	if err := b.Desa(ctx, e); err != nil {
		return respostaGermina{}, err
	}
	return out, n.desaLocal(l)
}

// resultatPols is the summary of one pulse.
type resultatPols struct {
	Node                 string        `json:"node"`
	Aturat               bool          `json:"aturat"`
	OrdresNoves          int           `json:"ordres_atura_tot_noves"`
	Rebuts               int           `json:"brots_rebuts"`
	Activats             int           `json:"brots_activats"`
	Pendents             []string      `json:"aprovacions_pendents,omitempty"`
	Germinats            []string      `json:"brots_germinats,omitempty"`
	Caducats             int           `json:"brots_caducats"`
	Descartats           int           `json:"descartats"`
	Deltas               int           `json:"deltes_absorbits"`
	DeltasIgnor          int           `json:"deltes_ignorats"`
	CadenaOK             bool          `json:"cadena_verificada"`
	Fitxers              *resumFitxers `json:"fitxers,omitempty"`
	MemoriaSincronitzada int           `json:"memoria_sincronitzada,omitempty"`
	LeasesPublicats      int           `json:"leases_publicats,omitempty"`
	LeasesRemots         int           `json:"leases_remots,omitempty"`
}

// pols is one pull-first pulse.
func (n *node) pols(ctx context.Context, dirBustia string, o opcions) (resultatPols, error) {
	deixa, err := n.pany()
	if err != nil {
		return resultatPols{}, err
	}
	defer deixa()
	return n.polsSensePany(ctx, dirBustia, o)
}

func (n *node) polsSensePany(ctx context.Context, dirBustia string, o opcions) (resultatPols, error) {
	out := resultatPols{Node: n.cfg.Node}
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return out, err
	}
	defer b.Tanca()
	l, err := n.carregaLocal()
	if err != nil {
		return out, err
	}
	emp, err := n.empaquetador()
	if err != nil {
		return out, err
	}
	d := dia(n.ara())
	l.Cicle++

	// 1. Global freeze orders first.
	noves, err := n.ordresNoves(ctx, b, l)
	if err != nil {
		return out, err
	}
	out.OrdresNoves = len(noves)
	if len(noves) > 0 {
		atura(e, l, d, n.cfg.Propietari)
	}
	if e.Perimetre.Aturat {
		for _, bl := range l.Brots {
			bl.Brot = brot.AplicaAturaTot(bl.Brot)
			bl.Solicitud = ""
		}
		out.Aturat = true
		out.CadenaOK = perimetre.VerificaCadena(e.Registre) == nil
		if err := b.Desa(ctx, e); err != nil {
			return out, err
		}
		return out, n.desaLocal(l)
	}

	// 2. Brots addressed to this node.
	rebuts, err := b.RecullBrots(ctx, n.cfg.Node)
	if err != nil {
		return out, err
	}
	for _, raw := range rebuts {
		remitent, blocs, err := n.verificaIObre(ctx, emp, raw)
		if err != nil {
			out.Descartats++
			continue
		}
		br, err := brot.DescodificaBlocs(blocs)
		if err != nil {
			out.Descartats++
			continue
		}
		m := br.Manifest
		if m.NodeOrigen != remitent || m.NodeDesti != n.cfg.Node || m.Propietari != n.cfg.Propietari {
			out.Descartats++
			continue
		}
		if bl, ok := l.Brots[m.ID]; ok {
			// A brot this node germinated for itself and published: once it
			// comes back from its own tray it can be activated here.
			if m.NodeDesti == n.cfg.Node && bl.Publicat && !bl.Rebut && bl.Brot.Manifest.Estat == brot.EstatQuarantena {
				bl.Rebut = true
			}
			continue // already pulled: idempotent
		}
		br.Manifest.Estat = brot.EstatQuarantena
		mem := brot.MemoriaDeBrot(br)
		l.Brots[m.ID] = &brotLocal{Brot: br, Coneixement: mem.Coneixement, Intents: mem.Intents, Rebut: true}
		out.Rebuts++
	}

	// 3. Quarantine, activation and apoptosis.
	for _, id := range slices.Sorted(maps.Keys(l.Brots)) {
		bl := l.Brots[id]
		if bl.Brot.Manifest.Estat.Terminal() {
			continue
		}
		if bl.Rebut && bl.Brot.Manifest.Estat == brot.EstatQuarantena && !esperaDecisio(e, bl, o.Aprovacio, d) {
			s := brot.SolicitudActivacio{NodeLocal: n.cfg.Node, OrgansLocals: organsDe(n.cfg.Organs), Dia: d, Cicle: l.Cicle, Dispositiu: o.dispositiu()}
			s.AprovacioID = o.Aprovacio
			if s.AprovacioID == "" {
				s.AprovacioID = aprovacioAprovada(e, id, perimetre.TipusActiva, n.cfg.Node, d)
			}
			ra, err := brot.Activa(e, bl.Brot, s)
			if err != nil {
				return out, err
			}
			bl.Brot = ra.Brot
			bl.Motiu = motiuText(ra.Motiu, ra.MotiuBrot)
			bl.Solicitud = ""
			switch {
			case ra.Brot.Manifest.Estat == brot.EstatActiu:
				out.Activats++
				bl.Motiu = ""
			case ra.Resultat == perimetre.ResultatPendent && ra.Solicitud != nil:
				bl.Solicitud = ra.Solicitud.ID
				out.Pendents = append(out.Pendents, ra.Solicitud.ID)
				if bl.Avisat != ra.Solicitud.ID && n.avisa(ctx, *ra.Solicitud) {
					bl.Avisat = ra.Solicitud.ID
				}
			}
		}
		abans := bl.Brot.Manifest.Estat
		bl.Brot = brot.AvaluaApoptosi(bl.Brot, d, false, e.Perimetre.Aturat)
		if abans != brot.EstatCaducat && bl.Brot.Manifest.Estat == brot.EstatCaducat {
			out.Caducats++
			bl.Solicitud = ""
		}
	}

	// 4. Approved germinations made on this node go on by themselves.
	for _, id := range slices.Sorted(maps.Keys(l.Germinacions)) {
		g := l.Germinacions[id]
		sol, ok := e.Pendents[id]
		if !ok || sol.Denegada || sol.Consumida || d > sol.CaducitatDia {
			delete(l.Germinacions, id)
			continue
		}
		if !sol.Aprovada {
			continue
		}
		s := brot.SolicitudGerminacio{PareID: g.PareID, Profunditat: g.Profunditat, NodeOrigen: n.cfg.Node, NodeDesti: g.Desti,
			OrgansRequerits: organsDe(g.Organs), Proposit: g.Proposit, TTLDies: g.TTL, AprovacioID: id,
			Dia: d, Cicle: l.Cicle, Dispositiu: o.dispositiu()}
		r, err := brot.Germina(e, s)
		if err != nil {
			return out, err
		}
		delete(l.Germinacions, id)
		if r.Resultat != perimetre.ResultatPermes || r.Brot == nil {
			continue
		}
		blocs, err := r.Brot.CodificaBlocs()
		if err != nil {
			return out, err
		}
		raw, err := emp.Segella(ctx, blocs, g.Desti)
		if err != nil {
			return out, err
		}
		if err := b.PublicaBrot(ctx, g.Desti, raw); err != nil {
			return out, err
		}
		mem := brot.MemoriaDeBrot(*r.Brot)
		l.Brots[r.Brot.Manifest.ID] = &brotLocal{Brot: *r.Brot, Coneixement: mem.Coneixement, Intents: mem.Intents, Publicat: true}
		out.Germinats = append(out.Germinats, r.Brot.Manifest.ID)
	}

	// 5. Append-only deltas.
	deltas, err := b.RecullDeltas(ctx, n.cfg.Node)
	if err != nil {
		return out, err
	}
	for _, raw := range deltas {
		remitent, blocs, err := n.verificaIObre(ctx, emp, raw)
		if err != nil {
			out.DeltasIgnor++
			continue
		}
		dj, ok := blocs[blocDelta]
		if !ok || len(blocs) != 1 {
			out.DeltasIgnor++
			continue
		}
		var dl brot.Delta
		if err := descodificaEstricte(dj, &dl); err != nil || dl.NodeOrigen != remitent {
			out.DeltasIgnor++
			continue
		}
		bl, ok := l.Brots[dl.BrotID]
		if !ok {
			out.DeltasIgnor++
			continue
		}
		m, err := brot.FusionaDelta(brot.Memoria{Propietari: n.cfg.Propietari, BrotID: dl.BrotID, Coneixement: bl.Coneixement, Intents: bl.Intents, Cadena: bl.Cadena}, dl)
		if err != nil {
			out.DeltasIgnor++
			continue
		}
		bl.Coneixement, bl.Intents, bl.Cadena = m.Coneixement, m.Intents, m.Cadena
		out.Deltas++
	}

	// 6. L'òrgan de fitxers locals (PR 6), només amb un brot actiu i sense aturada.
	if rf, err := n.pasFitxers(ctx, b, e, l, o); err != nil {
		return out, err
	} else if rf != nil {
		out.Fitxers = rf
		if rf.Solicitud != "" && rf.Estat == "proposta_nova" {
			out.Pendents = append(out.Pendents, rf.Solicitud)
		}
	}

	// 7. Sincronització E2E de la memòria compartida i resums de leases MCP (PR 10).
	if memImp, leasesPub, leasesRem, err := n.sincronitzaMCP(e); err != nil {
		return out, err
	} else {
		out.MemoriaSincronitzada = memImp
		out.LeasesPublicats = leasesPub
		out.LeasesRemots = leasesRem
	}

	out.CadenaOK = perimetre.VerificaCadena(e.Registre) == nil
	l.DarrerPols = n.ara().UTC().Format("2006-01-02T15:04:05Z")
	if err := b.Desa(ctx, e); err != nil {
		return out, err
	}
	return out, n.desaLocal(l)
}

// esperaDecisio says a quarantined brot already waits for the owner's tap on
// its own request, so a pulse does not open a new request each time.
func esperaDecisio(e *perimetre.EstatColonia, bl *brotLocal, aprovacio string, d int) bool {
	if aprovacio != "" || bl.Solicitud == "" {
		return false
	}
	s, ok := e.Pendents[bl.Solicitud]
	if !ok || s.Aprovada || s.Denegada || s.Consumida || d > s.CaducitatDia {
		return false
	}
	return true
}

// publicaDelta publishes an append-only delta of a brot known by this node.
func (n *node) publicaDelta(ctx context.Context, dirBustia, brotID, resum string, organs []brot.Organ) error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return err
	}
	defer b.Tanca()
	l, err := n.carregaLocal()
	if err != nil {
		return err
	}
	if e.Perimetre.Aturat {
		return ErrOrdreNoValida
	}
	bl, ok := l.Brots[brotID]
	if !ok {
		return ErrBrotDesconegut
	}
	var con []perimetre.NodeConegut
	if resum != "" || len(organs) > 0 {
		con = append(con, perimetre.NodeConegut{DestiID: n.cfg.Node, ResumEstat: resum, Capacitats: organsText(organs), VistDia: dia(n.ara()), Actiu: true})
	}
	dl, err := brot.CreaDelta(n.cfg.Propietari, brotID, n.cfg.Node, con, nil, nil)
	if err != nil {
		return err
	}
	dj, err := json.Marshal(dl)
	if err != nil {
		return err
	}
	raw, err := n.segellaPerTots(map[string][]byte{blocDelta: dj})
	if err != nil {
		return err
	}
	if err := b.PublicaDelta(ctx, raw); err != nil {
		return err
	}
	m, err := brot.FusionaDelta(brot.Memoria{Propietari: n.cfg.Propietari, BrotID: brotID, Coneixement: bl.Coneixement, Intents: bl.Intents, Cadena: bl.Cadena}, dl)
	if err != nil {
		return err
	}
	bl.Coneixement, bl.Intents, bl.Cadena = m.Coneixement, m.Intents, m.Cadena
	return n.desaLocal(l)
}

// completa marks an active brot as completed (its purpose is done).
func (n *node) completa(brotID string) error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	l, err := n.carregaLocal()
	if err != nil {
		return err
	}
	bl, ok := l.Brots[brotID]
	if !ok {
		return ErrBrotDesconegut
	}
	bl.Brot = brot.AvaluaApoptosi(bl.Brot, dia(n.ara()), true, false)
	return n.desaLocal(l)
}

// publicaAturada signs and publishes a global freeze order, then freezes here.
func (n *node) publicaAturada(ctx context.Context, b *bustia.Bustia, e *perimetre.EstatColonia, l *estatLocal) error {
	raw, err := n.segellaPerTots(map[string][]byte{blocOrdre: []byte(`{"ordre":"atura_tot"}`)})
	if err != nil {
		return err
	}
	if err := b.PublicaAturaTot(ctx, raw); err != nil {
		return err
	}
	atura(e, l, dia(n.ara()), n.cfg.Propietari)
	// The order this node published is its own doing: acknowledge it, so that
	// a later repren by the owner is not undone by the same order.
	l.OrdresVistes = append(l.OrdresVistes, sumaOrdre(raw))
	return nil
}

// aprova resolves a pending approval, denies it, or publishes atura_tot.
func (n *node) aprova(ctx context.Context, dirBustia, solicitud, decisio string) error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return err
	}
	defer b.Tanca()
	l, err := n.carregaLocal()
	if err != nil {
		return err
	}
	switch perimetre.AccioHumana(decisio) {
	case perimetre.DecisioAturaTot:
		if err := n.publicaAturada(ctx, b, e, l); err != nil {
			return err
		}
	case perimetre.DecisioAprova, perimetre.DecisioDenega:
		if solicitud == "" {
			return ErrOrdreNoValida
		}
		if err := e.ResolAprovacio(perimetre.DecisioHumana{SolicitudID: solicitud, Propietari: n.cfg.Propietari, Accio: perimetre.AccioHumana(decisio)}, dia(n.ara())); err != nil {
			return err
		}
		if decisio == string(perimetre.DecisioDenega) {
			delete(l.Germinacions, solicitud)
		}
	default:
		return ErrOrdreNoValida
	}
	if err := b.Desa(ctx, e); err != nil {
		return err
	}
	return n.desaLocal(l)
}

// repren lifts the freeze after the owner confirms it: every freeze order
// now in the mailbox is acknowledged so that the next pulse does not freeze
// again, and the colony is resumed. Brots stopped by the freeze stay stopped.
func (n *node) repren(ctx context.Context, dirBustia string) error {
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return err
	}
	defer b.Tanca()
	l, err := n.carregaLocal()
	if err != nil {
		return err
	}
	ordres, err := b.RecullAturaTot(ctx, n.cfg.Node)
	if err != nil {
		return err
	}
	for _, raw := range ordres {
		if h := sumaOrdre(raw); !slices.Contains(l.OrdresVistes, h) {
			l.OrdresVistes = append(l.OrdresVistes, h)
		}
	}
	if err := e.Repren(n.cfg.Propietari, dia(n.ara())); err != nil {
		return err
	}
	if err := b.Desa(ctx, e); err != nil {
		return err
	}
	return n.desaLocal(l)
}
