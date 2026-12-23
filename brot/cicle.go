package brot

import (
	"slices"
	"strings"

	"github.com/qtorb/9xadn/perimetre"
)

// SolicitudGerminacio és el que el pare demana per crear un brot cap a un
// altre node personal (després de la detecció de nínxol).
type SolicitudGerminacio struct {
	PareID          string
	Profunditat     int // profunditat actual del pare (0 = arrel)
	NodeOrigen      string
	NodeDesti       string
	OrgansRequerits []Organ
	Proposit        string
	TTLDies         int
	AprovacioID     string // aprovació d'un toc ja resolta, si n'hi ha
	Dia             int
	Cicle           int
	Dispositiu      perimetre.EstatDispositiu
	Coneixement     []perimetre.NodeConegut // subgraf mínim heretat
	Intents         []perimetre.Intent      // intents mínims heretats
	PressupostFill  perimetre.Pressupost    // zero = el del pare; sempre retallat al del pare
}

// ResultatGerminacio és el veredicte de Germina. Brot només és no nul si
// Resultat és ResultatPermes; Solicitud només si és ResultatPendent.
type ResultatGerminacio struct {
	Resultat  perimetre.ResultatAvaluacio
	Motiu     perimetre.MotiuDenegacio
	MotiuBrot error // error propi del brot (TTL, secrets, forma), si n'hi ha
	Solicitud *perimetre.SolicitudAprovacio
	Brot      *Brot
	Decisio   perimetre.Decisio
}

func secretEnTextos(textos ...string) bool {
	for _, t := range textos {
		if perimetre.ConteSecret(t) {
			return true
		}
	}
	return false
}

func denegat(motiu perimetre.MotiuDenegacio, err error) ResultatGerminacio {
	return ResultatGerminacio{Resultat: perimetre.ResultatDenegat, Motiu: motiu, MotiuBrot: err}
}

// Germina prepara un brot en quarantena cap a NodeDesti, només si el
// perímetre ho permet. No crea mai un brot actiu ni un brot pendent.
func Germina(e *perimetre.EstatColonia, s SolicitudGerminacio) (ResultatGerminacio, error) {
	if e == nil {
		return ResultatGerminacio{}, ErrColoniaNul
	}
	if s.TTLDies < 1 || s.TTLDies > MaxTTLDies {
		return denegat(perimetre.MotiuPeticioNoValida, ErrTTLNoValid), nil
	}
	if s.Profunditat < 0 || s.Dia < 0 || !idValid(s.PareID) || strings.TrimSpace(s.Proposit) == "" || len(s.Proposit) > perimetre.MaxLongitudText {
		return denegat(perimetre.MotiuPeticioNoValida, ErrBrotNoValid), nil
	}
	origen, errO := perimetre.NormalitzaDesti(s.NodeOrigen)
	desti, errD := perimetre.NormalitzaDesti(s.NodeDesti)
	if errO != nil || errD != nil {
		return denegat(perimetre.MotiuTercerProhibit, ErrBrotNoValid), nil
	}
	organs, err := normalitzaOrgans(s.OrgansRequerits)
	if err != nil {
		return denegat(perimetre.MotiuPeticioNoValida, err), nil
	}
	con, errC := normalitzaConeixement(s.Coneixement)
	inte, errI := normalitzaIntents(s.Intents)
	if secretEnTextos(s.Proposit, s.PareID) || errC == ErrSecretDetectat || errI == ErrSecretDetectat {
		return denegat(perimetre.MotiuClauExposada, ErrSecretDetectat), nil
	}
	if errC != nil || errI != nil {
		return denegat(perimetre.MotiuPeticioNoValida, ErrBrotNoValid), nil
	}
	if err := perimetre.VerificaCadena(e.Registre); err != nil {
		return denegat(perimetre.MotiuPeticioNoValida, ErrCadenaTrencada), nil
	}

	d := e.Avalua(perimetre.Peticio{
		CucID:       s.PareID,
		Tipus:       perimetre.TipusReplica,
		DestiID:     desti,
		Profunditat: s.Profunditat,
		Dia:         s.Dia,
		Cicle:       s.Cicle,
		ResumEstat:  s.Proposit,
		Dispositiu:  s.Dispositiu,
		AprovacioID: s.AprovacioID,
	})
	res := ResultatGerminacio{Resultat: d.Resultat, Motiu: d.Motiu, Decisio: d}
	switch d.Resultat {
	case perimetre.ResultatPendent:
		if d.Solicitud != nil {
			sol := *d.Solicitud
			res.Solicitud = &sol
		}
		return res, nil
	case perimetre.ResultatPermes:
	default:
		return res, nil
	}

	fill := s.Profunditat + 1
	if fill > perimetre.MaxProfunditatAbsoluta {
		res.Resultat, res.Motiu, res.MotiuBrot = perimetre.ResultatDenegat, perimetre.MotiuProfunditatMaxima, ErrBrotNoValid
		return res, nil
	}
	b := Brot{
		Manifest: Manifest{
			Versio:          VersioBrot,
			ID:              calculaID(e.Perimetre.Propietari, s.PareID, origen, desti, s.Proposit, fill, s.Dia, d.EntradaSeq),
			Propietari:      e.Perimetre.Propietari,
			PareID:          s.PareID,
			Profunditat:     fill,
			NodeOrigen:      origen,
			NodeDesti:       desti,
			OrgansRequerits: organs,
			Proposit:        strings.TrimSpace(s.Proposit),
			CreatDia:        s.Dia,
			CaducaDia:       s.Dia + s.TTLDies,
			Estat:           EstatQuarantena,
			PressupostFill:  pressupostNoMesPermissiu(s.PressupostFill, e.Perimetre.Pressupost),
		},
		Coneixement: con,
		Intents:     inte,
	}
	if n := len(e.Registre); n > 0 {
		// Àncora: l'entrada de la replicació mateixa.
		b.HashArrel, b.SeqArrel = e.Registre[n-1].Hash, e.Registre[n-1].Seq
	}
	if err := b.Valida(); err != nil {
		return denegat(perimetre.MotiuPeticioNoValida, err), nil
	}
	res.Brot = &b
	return res, nil
}

// SolicitudActivacio és el que el node destí presenta per despertar un brot
// que ha rebut en quarantena.
type SolicitudActivacio struct {
	NodeLocal    string
	OrgansLocals []Organ
	Dia          int
	Cicle        int
	Dispositiu   perimetre.EstatDispositiu
	AprovacioID  string
}

// ResultatActivacio és el veredicte d'Activa. Brot és una còpia amb el nou
// estat; només és actiu si Resultat és ResultatPermes.
type ResultatActivacio struct {
	Resultat  perimetre.ResultatAvaluacio
	Motiu     perimetre.MotiuDenegacio
	MotiuBrot error
	Solicitud *perimetre.SolicitudAprovacio
	Brot      Brot
	Decisio   perimetre.Decisio
}

// Activa passa un brot de quarantena a actiu al seu node destí, si totes les
// comprovacions locals i el perímetre (amb aprovació d'un toc) ho permeten.
// Si el TTL ja ha vençut, el brot torna caducat. Si la colònia està aturada,
// torna aturat.
func Activa(e *perimetre.EstatColonia, b Brot, s SolicitudActivacio) (ResultatActivacio, error) {
	if e == nil {
		return ResultatActivacio{}, ErrColoniaNul
	}
	out := ResultatActivacio{Brot: b, Resultat: perimetre.ResultatDenegat}
	if err := b.Valida(); err != nil {
		out.MotiuBrot = err
		out.Motiu = perimetre.MotiuPeticioNoValida
		if err == ErrSecretDetectat {
			out.Motiu = perimetre.MotiuClauExposada
		}
		return out, nil
	}
	if b.Manifest.Estat != EstatQuarantena {
		out.MotiuBrot, out.Motiu = ErrEstatNoPermes, perimetre.MotiuPeticioNoValida
		return out, nil
	}
	if e.Perimetre.Aturat {
		out.Brot.Manifest.Estat = EstatAturat
		out.Motiu = perimetre.MotiuAturadaEmergencia
		return out, nil
	}
	if b.Manifest.Propietari != e.Perimetre.Propietari {
		out.MotiuBrot, out.Motiu = ErrPropietariDiferent, perimetre.MotiuPropietariDiferent
		return out, nil
	}
	local, err := perimetre.NormalitzaDesti(s.NodeLocal)
	if err != nil || local != b.Manifest.NodeDesti {
		out.MotiuBrot, out.Motiu = ErrNodeDestiDiferent, perimetre.MotiuForaPerimetre
		return out, nil
	}
	if s.Dia > b.Manifest.CaducaDia {
		out.Brot.Manifest.Estat = EstatCaducat
		out.MotiuBrot, out.Motiu = ErrCaducat, perimetre.MotiuPeticioNoValida
		return out, nil
	}
	if s.Dia < b.Manifest.CreatDia {
		out.MotiuBrot, out.Motiu = ErrBrotNoValid, perimetre.MotiuPeticioNoValida
		return out, nil
	}
	if !TeOrgans(s.OrgansLocals, b.Manifest.OrgansRequerits) {
		out.MotiuBrot, out.Motiu = ErrOrgansInsuficients, perimetre.MotiuPeticioNoValida
		return out, nil
	}
	d := e.Avalua(perimetre.Peticio{
		CucID:       b.Manifest.ID,
		Tipus:       perimetre.TipusActiva,
		DestiID:     local,
		Profunditat: b.Manifest.Profunditat,
		Dia:         s.Dia,
		Cicle:       s.Cicle,
		ResumEstat:  b.Manifest.Proposit,
		Dispositiu:  s.Dispositiu,
		AprovacioID: s.AprovacioID,
	})
	out.Resultat, out.Motiu, out.Decisio = d.Resultat, d.Motiu, d
	switch d.Resultat {
	case perimetre.ResultatPendent:
		if d.Solicitud != nil {
			sol := *d.Solicitud
			out.Solicitud = &sol
		}
	case perimetre.ResultatPermes:
		out.Brot.Manifest.Estat = EstatActiu
	}
	return out, nil
}

// Delta és un paquet de pol·linització només d'afegir entre nodes.
type Delta struct {
	Propietari  string                      `json:"propietari"`
	BrotID      string                      `json:"brot_id"`
	NodeOrigen  string                      `json:"node_origen"`
	Coneixement []perimetre.NodeConegut     `json:"coneixement,omitempty"`
	Intents     []perimetre.Intent          `json:"intents,omitempty"`
	Cadena      []perimetre.EntradaRegistre `json:"cadena,omitempty"`
}

// Memoria és la memòria compartida (doble graf + cadena) d'un brot en un node.
type Memoria struct {
	Propietari  string
	BrotID      string
	Coneixement []perimetre.NodeConegut
	Intents     []perimetre.Intent
	Cadena      []perimetre.EntradaRegistre
}

// MemoriaDeBrot inicialitza la memòria d'un brot amb el subgraf heretat.
func MemoriaDeBrot(b Brot) Memoria {
	return Memoria{
		Propietari:  b.Manifest.Propietari,
		BrotID:      b.Manifest.ID,
		Coneixement: slices.Clone(b.Coneixement),
		Intents:     slices.Clone(b.Intents),
	}
}

func validaCadenaDelta(c []perimetre.EntradaRegistre) error {
	if len(c) > MaxEntradesDelta {
		return ErrDeltaNoValid
	}
	if err := perimetre.VerificaCadena(c); err != nil {
		return ErrCadenaTrencada
	}
	for _, en := range c {
		if secretEnTextos(en.CucID, en.DestiID, string(en.Motiu)) || !hashValid(en.Hash) || !hashValid(en.HashAnterior) {
			return ErrSecretDetectat
		}
	}
	return nil
}

func normalitzaDelta(d Delta) (Delta, error) {
	if !idValid(d.Propietari) || !idValid(d.BrotID) {
		return d, ErrDeltaNoValid
	}
	origen, err := perimetre.NormalitzaDesti(d.NodeOrigen)
	if err != nil {
		return d, ErrDeltaNoValid
	}
	d.NodeOrigen = origen
	con, err := normalitzaConeixement(d.Coneixement)
	if err != nil {
		return d, err
	}
	inte, err := normalitzaIntents(d.Intents)
	if err != nil {
		return d, err
	}
	if err := validaCadenaDelta(d.Cadena); err != nil {
		return d, err
	}
	d.Coneixement, d.Intents = con, inte
	d.Cadena = slices.Clone(d.Cadena)
	return d, nil
}

// CreaDelta prepara un delta normalitzat i sense secrets des d'un node.
func CreaDelta(propietari, brotID, nodeOrigen string, coneixement []perimetre.NodeConegut, intents []perimetre.Intent, cadena []perimetre.EntradaRegistre) (Delta, error) {
	return normalitzaDelta(Delta{Propietari: propietari, BrotID: brotID, NodeOrigen: nodeOrigen, Coneixement: coneixement, Intents: intents, Cadena: cadena})
}

// fusionaCadena: es queda la cadena més llarga si una és prefix de l'altra;
// si divergeixen, error.
func fusionaCadena(a, b []perimetre.EntradaRegistre) ([]perimetre.EntradaRegistre, error) {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return nil, ErrCadenaTrencada
		}
	}
	if len(b) > len(a) {
		return slices.Clone(b), nil
	}
	return slices.Clone(a), nil
}

// FusionaDelta absorbeix un delta a la memòria. És commutatiu i idempotent
// per al coneixement i els intents, i no modifica m. Rebutja un altre
// propietari, un altre brot, secrets i cadenes alterades o divergents.
func FusionaDelta(m Memoria, d Delta) (Memoria, error) {
	d, err := normalitzaDelta(d)
	if err != nil {
		return m, err
	}
	if d.Propietari != m.Propietari {
		return m, ErrPropietariDiferent
	}
	if d.BrotID != m.BrotID {
		return m, ErrDeltaNoValid
	}
	if err := validaCadenaDelta(m.Cadena); err != nil {
		return m, err
	}
	if _, err := normalitzaConeixement(m.Coneixement); err != nil {
		return m, err
	}
	if _, err := normalitzaIntents(m.Intents); err != nil {
		return m, err
	}
	con := fusionaConeixement(m.Coneixement, d.Coneixement)
	inte := fusionaIntents(m.Intents, d.Intents)
	cad, err := fusionaCadena(m.Cadena, d.Cadena)
	if err != nil {
		return m, err
	}
	return Memoria{Propietari: m.Propietari, BrotID: m.BrotID, Coneixement: con, Intents: inte, Cadena: cad}, nil
}

// fusionaConeixement uneix dues llistes ja normalitzades (commutatiu, idempotent).
func fusionaConeixement(a, b []perimetre.NodeConegut) []perimetre.NodeConegut {
	all := append(slices.Clone(a), b...)
	byID := map[string]perimetre.NodeConegut{}
	for _, n := range all {
		norm, _ := perimetre.NormalitzaDesti(n.DestiID)
		n.DestiID = norm
		caps := slices.Clone(n.Capacitats)
		slices.Sort(caps)
		n.Capacitats = slices.Compact(caps)
		if len(n.Capacitats) == 0 {
			n.Capacitats = nil
		}
		if prev, ok := byID[norm]; !ok || mesRecent(n, prev) {
			byID[norm] = n
		}
	}
	out := make([]perimetre.NodeConegut, 0, len(byID))
	for _, n := range byID {
		out = append(out, n)
	}
	slices.SortFunc(out, comparaConeixement)
	return out
}

// fusionaIntents uneix dues llistes ja normalitzades i deduplica per Clau.
func fusionaIntents(a, b []perimetre.Intent) []perimetre.Intent {
	all := append(slices.Clone(a), b...)
	byKey := map[string]perimetre.Intent{}
	for _, i := range all {
		norm, _ := perimetre.NormalitzaDesti(i.DestiID)
		i.DestiID = norm
		if i.Clau == "" {
			i.Clau = clauIntent(i)
		}
		if prev, ok := byKey[i.Clau]; !ok || guanyaIntent(i, prev) {
			byKey[i.Clau] = i
		}
	}
	out := make([]perimetre.Intent, 0, len(byKey))
	for _, i := range byKey {
		out = append(out, i)
	}
	slices.SortFunc(out, func(x, y perimetre.Intent) int { return strings.Compare(x.Clau, y.Clau) })
	return out
}

// JaProvada diu si la memòria compartida ja conté un intent amb èxit o permís
// per a aquesta acció, o un refredament encara vigent: així cap node repeteix
// la feina d'un altre.
func (m Memoria) JaProvada(tipus perimetre.TipusAccio, destiID, resumEstat string, dia int) bool {
	norm, err := perimetre.NormalitzaDesti(destiID)
	if err != nil {
		return true
	}
	clau := string(tipus) + "|" + norm + "|" + resumEstat
	for _, i := range m.Intents {
		if i.Clau != clau {
			continue
		}
		if i.Resultat == perimetre.ResultatPermes || i.Resultat == perimetre.ResultatExit || i.RefredamentFinsDia > dia {
			return true
		}
	}
	return false
}

// AvaluaApoptosi aplica la fi de vida: aturat si la colònia està aturada,
// completat si el propòsit s'ha complert, caducat si dia > CaducaDia. Un brot
// terminal no canvia mai.
func AvaluaApoptosi(b Brot, dia int, completat bool, coloniaAturada bool) Brot {
	if b.Manifest.Estat.Terminal() {
		return b
	}
	switch {
	case coloniaAturada:
		b.Manifest.Estat = EstatAturat
	case completat && b.Manifest.Estat == EstatActiu:
		b.Manifest.Estat = EstatCompletat
	case dia > b.Manifest.CaducaDia:
		b.Manifest.Estat = EstatCaducat
	}
	return b
}

// AplicaAturaTot és el fre global: un brot viu (quarantena o actiu) queda
// aturat a l'instant.
func AplicaAturaTot(b Brot) Brot {
	return AvaluaApoptosi(b, 0, false, true)
}
