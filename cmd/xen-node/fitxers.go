//go:build !js

package main

// L'òrgan de fitxers locals (PR 6): una tasca local "vigila" d'aquest node,
// amb una carpeta d'origen i una de destí triades pel propietari. A cada pols,
// si hi ha un brot actiu en aquest node que autoritza l'òrgan i la colònia no
// està aturada, el node mira les dues carpetes (adapter/fitxers) i, si hi ha
// fitxers nous o canviats, obre una sol·licitud d'aprovació pel flux del
// perímetre (TipusExecuta). No es copia res fins que el propietari diu que sí
// (CLI "aprova" o "Aprova" al panell); al pols següent, amb el sí, el brot
// encara actiu i sense aturada, es copien només els fitxers aprovats, es
// verifica el SHA-256 i el resultat queda en un delta .9x i a la cadena
// d'auditoria. Les rutes de les carpetes i la llista de fitxers es queden a
// la carpeta privada del node (fitxers.json, 0600): mai a la bústia.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/adapter/bustia"
	"github.com/qtorb/9xadn/adapter/fitxers"
	"github.com/qtorb/9xadn/brot"
	"github.com/qtorb/9xadn/perimetre"
)

const (
	fitxerFitxers   = "fitxers.json"
	organFitxers    = "fitxers_locals"
	maxRutesMostra  = 20
	maxCopiesGuard  = 10
	maxRutesCopia   = 20
	prefixOrganFitx = "fitxers-"
)

var (
	ErrSenseOrganFitxers = errors.New("xen-node: aquest node no te l'organ fitxers_locals (inicialitza --organs fitxers_locals)")
	ErrSenseTascaFitxers = errors.New("xen-node: cap carpeta vigilada configurada (vigila --origen DIR --desti DIR)")
	ErrCarpetaFitxers    = errors.New("xen-node: carpeta d'origen o de desti no valida, o l'una dins l'altra")
	ErrColoniaAturada    = errors.New("xen-node: la colonia esta aturada (Atura tot)")
)

// fitxerProposat és un fitxer de la proposta: ruta relativa i resums, mai contingut.
type fitxerProposat struct {
	Ruta        string `json:"ruta"`
	Mida        int64  `json:"mida"`
	SHA256      string `json:"sha256"`
	Substitueix bool   `json:"substitueix,omitempty"`
	DestiSHA256 string `json:"desti_sha256,omitempty"`
}

// propostaFitxers és la proposta pendent o aprovada, lligada a una sol·licitud.
type propostaFitxers struct {
	Solicitud string           `json:"solicitud"`
	Brot      string           `json:"brot"`
	Empremta  string           `json:"empremta"`
	Fitxers   []fitxerProposat `json:"fitxers"`
	Bytes     int64            `json:"bytes"`
	Dia       int              `json:"dia"`
	Avisat    bool             `json:"avisat,omitempty"`
}

// copiaFeta és el resultat d'una còpia aprovada.
type copiaFeta struct {
	Quan      string   `json:"quan"`
	Brot      string   `json:"brot"`
	Solicitud string   `json:"solicitud"`
	Copiats   int      `json:"copiats"`
	Saltats   int      `json:"saltats"`
	Bytes     int64    `json:"bytes"`
	Rutes     []string `json:"rutes,omitempty"`
	Empremta  string   `json:"empremta"` // dels fitxers copiats
}

// tascaFitxers és fitxers.json.
type tascaFitxers struct {
	Versio   int              `json:"versio"`
	Origen   string           `json:"origen"`
	Desti    string           `json:"desti"`
	Proposta *propostaFitxers `json:"proposta,omitempty"`
	Denegada string           `json:"denegada,omitempty"` // empremta de l'última proposta denegada
	Copies   []copiaFeta      `json:"copies,omitempty"`   // les últimes, la més recent primer
}

// resumFitxers és el resum d'un pas de l'òrgan dins d'un pols.
type resumFitxers struct {
	Estat     string `json:"estat"`
	Solicitud string `json:"solicitud,omitempty"`
	Fitxers   int    `json:"fitxers,omitempty"`
	Copiats   int    `json:"copiats,omitempty"`
	Saltats   int    `json:"saltats,omitempty"`
}

func (n *node) carregaFitxers() (*tascaFitxers, error) {
	raw, err := llegeixPrivat(n.casa, fitxerFitxers)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t tascaFitxers
	if err := descodificaEstricte(raw, &t); err != nil || t.Versio != versioNode {
		return nil, ErrFitxerNoSegur
	}
	return &t, nil
}

func (n *node) teOrganFitxers() bool { return slices.Contains(n.cfg.Organs, organFitxers) }

func dinsCarpeta(p, base string) bool {
	r, err := filepath.Rel(base, p)
	return err == nil && (r == "." || filepath.IsLocal(r))
}

// configuraFitxers desa (o, amb treu, oblida) la tasca de vigilància.
func (n *node) configuraFitxers(origen, desti string, treu bool) (*tascaFitxers, error) {
	if !n.teOrganFitxers() {
		return nil, ErrSenseOrganFitxers
	}
	deixa, err := n.pany()
	if err != nil {
		return nil, err
	}
	defer deixa()
	if treu {
		root, err := os.OpenRoot(n.casa)
		if err != nil {
			return nil, ErrCasaNoValida
		}
		defer root.Close()
		if err := root.Remove(fitxerFitxers); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		return nil, nil
	}
	o, d, err := fitxers.ComprovaCarpetes(origen, desti)
	if err != nil {
		return nil, ErrCarpetaFitxers
	}
	casa, _ := filepath.Abs(n.casa)
	if real, err := filepath.EvalSymlinks(casa); err == nil {
		casa = real
	}
	// La carpeta privada del node (claus) no pot ser dins de cap de les dues.
	for _, c := range []string{o, d} {
		if dinsCarpeta(casa, c) || dinsCarpeta(c, casa) {
			return nil, ErrCarpetaFitxers
		}
	}
	t := &tascaFitxers{Versio: versioNode, Origen: o, Desti: d}
	if err := desaJSON(n.casa, fitxerFitxers, t); err != nil {
		return nil, err
	}
	return t, nil
}

// brotAutoritza torna el brot actiu d'aquest node que autoritza l'òrgan de
// fitxers: actiu, destinat a aquest node, no caducat, i que demana
// fitxers_locals o no demana cap òrgan concret.
func brotAutoritza(l *estatLocal, node string, d int) string {
	for _, id := range slices.Sorted(maps.Keys(l.Brots)) {
		m := l.Brots[id].Brot.Manifest
		if m.Estat != brot.EstatActiu || m.NodeDesti != node || d > m.CaducaDia {
			continue
		}
		if len(m.OrgansRequerits) == 0 || slices.Contains(m.OrgansRequerits, brot.OrganFitxersLocals) {
			return id
		}
	}
	return ""
}

func proposats(cs []fitxers.Canvi) []fitxerProposat {
	out := make([]fitxerProposat, 0, len(cs))
	for _, c := range cs {
		out = append(out, fitxerProposat{Ruta: c.Ruta, Mida: c.Mida, SHA256: c.SHA256, Substitueix: c.Substitueix, DestiSHA256: c.DestiSHA256})
	}
	return out
}

func canvis(ps []fitxerProposat) []fitxers.Canvi {
	out := make([]fitxers.Canvi, 0, len(ps))
	for _, p := range ps {
		out = append(out, fitxers.Canvi{Ruta: p.Ruta, Mida: p.Mida, SHA256: p.SHA256, Substitueix: p.Substitueix, DestiSHA256: p.DestiSHA256})
	}
	return out
}

// aturadaAra torna a llegir l'estat fusionat i les ordres noves: si Atura tot
// ha arribat mentre es mirava o es copiava, s'atura.
func (n *node) aturadaAra(ctx context.Context, b *bustia.Bustia, l *estatLocal) bool {
	e, err := b.Carrega(ctx, n.cfg.Propietari)
	if err != nil || e.Perimetre.Aturat {
		return true
	}
	noves, err := n.ordresNoves(ctx, b, l)
	return err != nil || len(noves) > 0
}

// pasFitxers és el pas de l'òrgan dins d'un pols que no està aturat.
func (n *node) pasFitxers(ctx context.Context, b *bustia.Bustia, e *perimetre.EstatColonia, l *estatLocal, o opcions) (*resumFitxers, error) {
	t, err := n.carregaFitxers()
	if err != nil || t == nil {
		return nil, err
	}
	if !n.teOrganFitxers() {
		return &resumFitxers{Estat: "sense_organ"}, nil
	}
	d := dia(n.ara())
	res := &resumFitxers{}
	desa := func() error { return desaJSON(n.casa, fitxerFitxers, t) }
	// v0.04.0: Personal Sentinel.
	sentID, sentinella, sentAturat := n.estatSentinel()
	if sentinella && sentAturat {
		res.Estat = "sentinel_aturat"
		return res, nil
	}

	brotID := brotAutoritza(l, n.cfg.Node, d)
	if brotID == "" {
		res.Estat = "sense_brot_actiu"
		return res, nil
	}

	// 1. Una proposta existent: mira la decisió del propietari.
	if p := t.Proposta; p != nil {
		sol, ok := e.Pendents[p.Solicitud]
		switch {
		case !ok || sol.Denegada || sol.Consumida || d > sol.CaducitatDia:
			if ok && sol.Denegada && d <= sol.CaducitatDia {
				t.Denegada = p.Empremta
				res.Estat = "denegada"
			}
			t.Proposta = nil
		case sol.Aprovada:
			if p.Brot != brotID {
				t.Proposta = nil
				break
			}
			return n.executaFitxers(ctx, b, e, l, t, o)
		default:
			res.Estat, res.Solicitud, res.Fitxers = "proposta_pendent", p.Solicitud, len(p.Fitxers)
			return res, nil
		}
	}

	// 2. Mirada: només noms, mides i resums.
	if n.aturadaAra(ctx, b, l) || e.Perimetre.Aturat {
		return res, ErrColoniaAturada
	}
	pla, err := fitxers.Escaneja(t.Origen, t.Desti)
	if err != nil {
		res.Estat = "carpeta_no_disponible"
		return res, desa()
	}
	if len(pla.Canvis) == 0 {
		res.Estat = "res_a_copiar"
		return res, desa()
	}
	if pla.Empremta == t.Denegada {
		res.Estat = "denegada"
		return res, desa()
	}
	if sentinella {
		rutes := make([]string, 0, len(pla.Canvis))
		for _, c := range pla.Canvis {
			rutes = append(rutes, c.Ruta)
		}
		if amb := secretsEnFitxers(t.Origen, rutes); len(amb) > 0 {
			res.Estat = "secret_detectat"
			n.alertaSecretSentinel(sentID, amb, "copy proposal blocked")
			return res, desa()
		}
	}
	dec := e.Avalua(perimetre.Peticio{
		CucID: brotID, Tipus: perimetre.TipusExecuta, DestiID: n.cfg.Node,
		ResumEstat: prefixOrganFitx + pla.Empremta[:32], Dia: d, Cicle: l.Cicle, Dispositiu: o.dispositiu(),
	})
	if dec.Resultat != perimetre.ResultatPendent || dec.Solicitud == nil {
		res.Estat = "no_proposat"
		if dec.Motiu != "" {
			res.Estat += ":" + string(dec.Motiu)
		}
		return res, desa()
	}
	var total int64
	for _, c := range pla.Canvis {
		total += c.Mida
	}
	t.Proposta = &propostaFitxers{Solicitud: dec.Solicitud.ID, Brot: brotID, Empremta: pla.Empremta, Fitxers: proposats(pla.Canvis), Bytes: total, Dia: d}
	t.Proposta.Avisat = n.avisa(ctx, *dec.Solicitud)
	res.Estat, res.Solicitud, res.Fitxers = "proposta_nova", dec.Solicitud.ID, len(pla.Canvis)
	return res, desa()
}

// executaFitxers consumeix el sí (un sol ús, lligat al brot i al node) i copia
// només els fitxers aprovats que encara són exactament com es van ensenyar.
func (n *node) executaFitxers(ctx context.Context, b *bustia.Bustia, e *perimetre.EstatColonia, l *estatLocal, t *tascaFitxers, o opcions) (*resumFitxers, error) {
	p := t.Proposta
	d := dia(n.ara())
	res := &resumFitxers{Solicitud: p.Solicitud}
	// v0.04.0: Personal Sentinel torna a comprovar els fitxers aprovats
	// abans de copiar-los (poden haver canviat des de la proposta).
	if sentID, sentinella, _ := n.estatSentinel(); sentinella {
		rutes := make([]string, 0, len(p.Fitxers))
		for _, f := range p.Fitxers {
			rutes = append(rutes, f.Ruta)
		}
		if amb := secretsEnFitxers(t.Origen, rutes); len(amb) > 0 {
			t.Proposta = nil
			res.Estat = "secret_detectat"
			n.alertaSecretSentinel(sentID, amb, "approved copy blocked")
			return res, desaJSON(n.casa, fitxerFitxers, t)
		}
	}
	if n.aturadaAra(ctx, b, l) || e.Perimetre.Aturat {
		return res, ErrColoniaAturada
	}
	dec := e.Avalua(perimetre.Peticio{
		CucID: p.Brot, Tipus: perimetre.TipusExecuta, DestiID: n.cfg.Node,
		ResumEstat: prefixOrganFitx + p.Empremta[:32], Dia: d, Cicle: l.Cicle, Dispositiu: o.dispositiu(), AprovacioID: p.Solicitud,
	})
	t.Proposta = nil
	if dec.Resultat != perimetre.ResultatPermes {
		res.Estat = "no_executat"
		if dec.Motiu != "" {
			res.Estat += ":" + string(dec.Motiu)
		}
		return res, desaJSON(n.casa, fitxerFitxers, t)
	}
	// Desa el sí consumit abans de copiar: un tall no el pot reutilitzar.
	if err := b.Desa(ctx, e); err != nil {
		return res, err
	}
	aturada := false
	resultats, err := fitxers.Copia(t.Origen, t.Desti, canvis(p.Fitxers), func() error {
		if n.aturadaAra(ctx, b, l) {
			aturada = true
			return ErrColoniaAturada
		}
		return nil
	})
	feta := copiaFeta{Quan: n.ara().UTC().Format("2006-01-02T15:04:05Z"), Brot: p.Brot, Solicitud: p.Solicitud}
	var copiats []fitxers.Canvi
	for i, r := range resultats {
		if r.Copiat {
			feta.Copiats++
			feta.Bytes += p.Fitxers[i].Mida
			copiats = append(copiats, canvis(p.Fitxers[i : i+1])[0])
			if len(feta.Rutes) < maxRutesCopia {
				feta.Rutes = append(feta.Rutes, r.Ruta)
			}
		} else {
			feta.Saltats++
		}
	}
	feta.Empremta = fitxers.Empremta(copiats)
	t.Copies = append([]copiaFeta{feta}, t.Copies...)
	if len(t.Copies) > maxCopiesGuard {
		t.Copies = t.Copies[:maxCopiesGuard]
	}
	if err := desaJSON(n.casa, fitxerFitxers, t); err != nil {
		return res, err
	}
	// Resultat al delta .9x del brot: només recomptes i una empremta.
	resum := fmt.Sprintf("fitxers: %d copiats, %d saltats, %d bytes, empremta %s", feta.Copiats, feta.Saltats, feta.Bytes, feta.Empremta[:16])
	if aturada {
		resum += ", aturat per Atura tot"
	}
	if derr := n.publicaDeltaSensePany(ctx, b, l, p.Brot, resum); derr != nil && n.log != nil {
		fmt.Fprintln(n.log, "xen-node: no s'ha pogut publicar el delta de la còpia")
	}
	res.Estat, res.Copiats, res.Saltats, res.Fitxers = "copiat", feta.Copiats, feta.Saltats, len(p.Fitxers)
	if err != nil || aturada {
		res.Estat = "copiat_aturat"
	}
	return res, nil
}

// publicaDeltaSensePany publica un delta d'un brot conegut (el pany ja és pres).
func (n *node) publicaDeltaSensePany(ctx context.Context, b *bustia.Bustia, l *estatLocal, brotID, resum string) error {
	bl, ok := l.Brots[brotID]
	if !ok {
		return ErrBrotDesconegut
	}
	con := []perimetre.NodeConegut{{DestiID: n.cfg.Node, ResumEstat: resum, VistDia: dia(n.ara()), Actiu: true}}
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

// ---- vistes per a estat i panell ----

type fitxerVista struct {
	Ruta        string `json:"ruta"`
	Mida        int64  `json:"mida"`
	Substitueix bool   `json:"substitueix,omitempty"`
}

type propostaVista struct {
	Solicitud string        `json:"solicitud"`
	Brot      string        `json:"brot"`
	Estat     string        `json:"estat"` // pendent, aprovada
	Fitxers   int           `json:"fitxers"`
	Bytes     int64         `json:"bytes"`
	Mostra    []fitxerVista `json:"mostra"`
}

type fitxersVista struct {
	Origen   string         `json:"origen"`
	Desti    string         `json:"desti"`
	Brot     string         `json:"brot_actiu,omitempty"`
	Proposta *propostaVista `json:"proposta,omitempty"`
	Copies   []copiaFeta    `json:"ultimes_copies,omitempty"`
}

func vistaFitxers(t *tascaFitxers, e *perimetre.EstatColonia, l *estatLocal, node string, d int) *fitxersVista {
	if t == nil {
		return nil
	}
	v := &fitxersVista{Origen: t.Origen, Desti: t.Desti, Brot: brotAutoritza(l, node, d), Copies: t.Copies}
	if p := t.Proposta; p != nil {
		if s, ok := e.Pendents[p.Solicitud]; ok && !s.Denegada && !s.Consumida && d <= s.CaducitatDia {
			pv := &propostaVista{Solicitud: p.Solicitud, Brot: p.Brot, Estat: "pendent", Fitxers: len(p.Fitxers), Bytes: p.Bytes, Mostra: []fitxerVista{}}
			if s.Aprovada {
				pv.Estat = "aprovada"
			}
			for _, f := range p.Fitxers[:min(len(p.Fitxers), maxRutesMostra)] {
				pv.Mostra = append(pv.Mostra, fitxerVista{Ruta: strings.ToValidUTF8(f.Ruta, "?"), Mida: f.Mida, Substitueix: f.Substitueix})
			}
			v.Proposta = pv
		}
	}
	return v
}
