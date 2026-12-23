// Package brot és el domini pur del cicle biològic del Protocol de Brots .9x:
// la replicació sobirana d'un organisme entre els nodes personals del mateix
// propietari. Viatja l'ADN (blocs d'un .9x), mai un executable.
//
// Les cinc fases del cicle:
//   - Detecció de nínxol: un node busca un altre node personal que tingui els
//     òrgans (capacitats) que demana el propòsit (TeOrgans).
//   - Germinació (Germina): el pare prepara un brot amb herència mínima i TTL
//     acotat, només si perimetre.EstatColonia.Avalua (replica) ho permet; si
//     cal aprovació humana, torna la sol·licitud i no crea cap brot.
//   - Quarantena i activació (Activa): el node destí comprova propietari,
//     destí, òrgans, TTL i secrets, i passa per Avalua (activa) amb aprovació
//     d'un toc abans de despertar el brot.
//   - Pol·linització (CreaDelta, FusionaDelta): deltes només d'afegir,
//     commutatius i idempotents, perquè cap node repeteixi feina d'un altre.
//   - Apoptosi i fre global (AvaluaApoptosi, AplicaAturaTot): el brot acaba
//     completat, caducat o aturat, i no es pot reactivar mai.
//
// Com perimetre, el paquet és pur: cap I/O, xarxa, rellotge ni atzar
// (verificat per arch_test.go). Els dies són enters, com a perimetre.
package brot

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/perimetre"
)

// Límits durs del brot, no superables per cap entrada.
const (
	MaxTTLDies          = 14  // dies màxims de vida d'un brot
	MaxOrgans           = 16  // òrgans requerits com a màxim
	MaxNodesConeixement = 64  // nodes del subgraf de coneixement heretat o d'un delta
	MaxIntents          = 128 // intents heretats o d'un delta
	MaxEntradesDelta    = 4096
	MaxMidaBloc         = 1 << 20 // bytes màxims d'un bloc en descodificar
	VersioBrot          = 1
)

// Noms dels blocs .9x (noms vàlids segons adapter/ninex.ValidName).
const (
	BlocManifest    = "brot/manifest.json"
	BlocConeixement = "graf/coneixement.json"
	BlocIntents     = "graf/intents.json"
	BlocArrel       = "diari/arrel.json"
)

// Organ és una capacitat que ofereix un node personal (per exemple, el VPS té
// xarxa_24x7 i el portàtil té fitxers_locals).
type Organ string

const (
	OrganXarxa24x7       Organ = "xarxa_24x7"
	OrganGitHub          Organ = "github"
	OrganFitxersLocals   Organ = "fitxers_locals"
	OrganModelLocal      Organ = "model_local"
	OrganAprovacioHumana Organ = "aprovacio_humana"
)

// EstatBrot és la fase de vida d'un brot.
type EstatBrot string

const (
	EstatQuarantena EstatBrot = "quarantena"
	EstatActiu      EstatBrot = "actiu"
	EstatCompletat  EstatBrot = "completat"
	EstatCaducat    EstatBrot = "caducat"
	EstatAturat     EstatBrot = "aturat"
)

// Terminal diu si el brot ha acabat la vida i no es pot reactivar.
func (e EstatBrot) Terminal() bool {
	return e == EstatCompletat || e == EstatCaducat || e == EstatAturat
}

func (e EstatBrot) valid() bool {
	return e == EstatQuarantena || e == EstatActiu || e.Terminal()
}

// Manifest és la part identificadora i de contenció de l'ADN portàtil.
type Manifest struct {
	Versio          int                  `json:"versio"`
	ID              string               `json:"id"`
	Propietari      string               `json:"propietari"`
	PareID          string               `json:"pare_id"`
	Profunditat     int                  `json:"profunditat"` // profunditat del fill (pare + 1)
	NodeOrigen      string               `json:"node_origen"`
	NodeDesti       string               `json:"node_desti"`
	OrgansRequerits []Organ              `json:"organs_requerits,omitempty"`
	Proposit        string               `json:"proposit"`
	CreatDia        int                  `json:"creat_dia"`
	CaducaDia       int                  `json:"caduca_dia"`
	Estat           EstatBrot            `json:"estat"`
	PressupostFill  perimetre.Pressupost `json:"pressupost_fill"`
}

// Brot és l'ADN portàtil: manifest, subgraf mínim heretat i àncora del
// registre encadenat del pare en el moment de germinar.
type Brot struct {
	Manifest    Manifest                `json:"manifest"`
	Coneixement []perimetre.NodeConegut `json:"coneixement,omitempty"`
	Intents     []perimetre.Intent      `json:"intents,omitempty"`
	HashArrel   string                  `json:"hash_arrel,omitempty"`
	SeqArrel    int                     `json:"seq_arrel,omitempty"`
}

// Errors de domini, curts i sense dades sensibles.
var (
	ErrBrotNoValid        = errors.New("brot: brot o manifest no valid")
	ErrBlocsNoValids      = errors.New("brot: blocs .9x no valids")
	ErrTTLNoValid         = errors.New("brot: ttl fora de 1..MaxTTLDies")
	ErrSecretDetectat     = errors.New("brot: secret o credencial detectat")
	ErrPropietariDiferent = errors.New("brot: propietari diferent")
	ErrNodeDestiDiferent  = errors.New("brot: node desti diferent")
	ErrOrgansInsuficients = errors.New("brot: el node no te els organs requerits")
	ErrEstatNoPermes      = errors.New("brot: transicio no permesa en aquest estat")
	ErrCaducat            = errors.New("brot: ttl exhaurit")
	ErrDeltaNoValid       = errors.New("brot: delta no valid")
	ErrCadenaTrencada     = errors.New("brot: cadena d'auditoria alterada o divergent")
	ErrColoniaNul         = errors.New("brot: cal l'estat de la colonia")
)

// TeOrgans diu si el node ofereix tots els òrgans requerits (detecció de nínxol).
func TeOrgans(node []Organ, requerits []Organ) bool {
	for _, r := range requerits {
		if !slices.Contains(node, r) {
			return false
		}
	}
	return true
}

func organValid(o Organ) bool {
	if o == "" || len(o) > 64 {
		return false
	}
	for _, r := range string(o) {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return !perimetre.ConteSecret(string(o)) && !perimetre.ClauSensible(string(o))
}

func normalitzaOrgans(os []Organ) ([]Organ, error) {
	if len(os) > MaxOrgans {
		return nil, ErrBrotNoValid
	}
	out := make([]Organ, 0, len(os))
	for _, o := range os {
		o = Organ(strings.ToLower(strings.TrimSpace(string(o))))
		if !organValid(o) {
			return nil, ErrBrotNoValid
		}
		out = append(out, o)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

func idValid(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && len(s) <= perimetre.MaxLongitudText && !perimetre.ConteSecret(s)
}

func hashValid(h string) bool {
	if h == "" {
		return true
	}
	if len(h) != 64 {
		return false
	}
	_, err := hex.DecodeString(h)
	return err == nil && h == strings.ToLower(h)
}

// normalitzaConeixement valida, ordena i deduplica per DestiID (es queda
// l'observació més recent; en empat, la menor en ordre canònic).
func normalitzaConeixement(ns []perimetre.NodeConegut) ([]perimetre.NodeConegut, error) {
	if len(ns) > MaxNodesConeixement {
		return nil, ErrBrotNoValid
	}
	out := make([]perimetre.NodeConegut, 0, len(ns))
	for _, n := range ns {
		norm, err := perimetre.NormalitzaDesti(n.DestiID)
		if err != nil {
			return nil, ErrBrotNoValid
		}
		if len(n.ResumEstat) > perimetre.MaxLongitudText || len(n.Capacitats) > MaxOrgans || n.VistDia < 0 {
			return nil, ErrBrotNoValid
		}
		if perimetre.ConteSecret(n.ResumEstat) {
			return nil, ErrSecretDetectat
		}
		caps := make([]string, 0, len(n.Capacitats))
		for _, c := range n.Capacitats {
			if len(c) > 64 {
				return nil, ErrBrotNoValid
			}
			if perimetre.ConteSecret(c) || perimetre.ClauSensible(c) {
				return nil, ErrSecretDetectat
			}
			caps = append(caps, c)
		}
		slices.Sort(caps)
		n.DestiID = norm
		n.Capacitats = slices.Compact(caps)
		if len(n.Capacitats) == 0 {
			n.Capacitats = nil
		}
		out = append(out, n)
	}
	slices.SortFunc(out, comparaConeixement)
	dedup := out[:0]
	for _, n := range out {
		if k := len(dedup); k > 0 && dedup[k-1].DestiID == n.DestiID {
			if mesRecent(n, dedup[k-1]) {
				dedup[k-1] = n
			}
			continue
		}
		dedup = append(dedup, n)
	}
	if len(dedup) == 0 {
		return nil, nil
	}
	return slices.Clone(dedup), nil
}

func canonic(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func comparaConeixement(a, b perimetre.NodeConegut) int {
	if c := strings.Compare(a.DestiID, b.DestiID); c != 0 {
		return c
	}
	return strings.Compare(canonic(a), canonic(b))
}

// mesRecent: guanya el VistDia més gran; en empat, el canònic més petit.
func mesRecent(a, b perimetre.NodeConegut) bool {
	if a.VistDia != b.VistDia {
		return a.VistDia > b.VistDia
	}
	return canonic(a) < canonic(b)
}

func resultatValid(r perimetre.ResultatAvaluacio) bool {
	switch r {
	case perimetre.ResultatPermes, perimetre.ResultatDenegat, perimetre.ResultatPendent, perimetre.ResultatExit, perimetre.ResultatFallada:
		return true
	}
	return false
}

func tipusValid(t perimetre.TipusAccio) bool {
	switch t {
	case perimetre.TipusExplora, perimetre.TipusReplica, perimetre.TipusActiva, perimetre.TipusExecuta, perimetre.TipusAmpliaPerimetre:
		return true
	}
	return false
}

// clauIntent reprodueix la clau del doble graf de perimetre.
func clauIntent(i perimetre.Intent) string {
	return string(i.Tipus) + "|" + i.DestiID + "|" + i.ResumEstat
}

// normalitzaIntents valida, deduplica per Clau i ordena de manera canònica.
func normalitzaIntents(is []perimetre.Intent) ([]perimetre.Intent, error) {
	if len(is) > MaxIntents {
		return nil, ErrBrotNoValid
	}
	out := make([]perimetre.Intent, 0, len(is))
	for _, i := range is {
		norm, err := perimetre.NormalitzaDesti(i.DestiID)
		if err != nil {
			return nil, ErrBrotNoValid
		}
		i.DestiID = norm
		if !tipusValid(i.Tipus) || !resultatValid(i.Resultat) || !idValid(i.CucID) || i.Dia < 0 || i.Cicle < 0 ||
			len(i.ResumEstat) > perimetre.MaxLongitudText || i.RefredamentFinsDia < 0 {
			return nil, ErrBrotNoValid
		}
		if perimetre.ConteSecret(i.ResumEstat) || perimetre.ConteSecret(i.Clau) {
			return nil, ErrSecretDetectat
		}
		if k := clauIntent(i); i.Clau == "" {
			i.Clau = k
		} else if i.Clau != k {
			return nil, ErrBrotNoValid
		}
		out = append(out, i)
	}
	slices.SortFunc(out, func(a, b perimetre.Intent) int {
		if c := strings.Compare(a.Clau, b.Clau); c != 0 {
			return c
		}
		return strings.Compare(canonic(a), canonic(b))
	})
	dedup := out[:0]
	for _, i := range out {
		if k := len(dedup); k > 0 && dedup[k-1].Clau == i.Clau {
			if guanyaIntent(i, dedup[k-1]) {
				dedup[k-1] = i
			}
			continue
		}
		dedup = append(dedup, i)
	}
	if len(dedup) == 0 {
		return nil, nil
	}
	return slices.Clone(dedup), nil
}

func rangResultat(r perimetre.ResultatAvaluacio) int {
	switch r {
	case perimetre.ResultatExit:
		return 3
	case perimetre.ResultatPermes:
		return 2
	case perimetre.ResultatFallada:
		return 1
	}
	return 0
}

// guanyaIntent tria de manera determinista, commutativa i associativa quin
// intent es conserva per a una mateixa clau: primer un èxit o permís (feina
// feta), després el refredament més llarg, després el dia més recent.
func guanyaIntent(a, b perimetre.Intent) bool {
	if ra, rb := rangResultat(a.Resultat), rangResultat(b.Resultat); ra != rb {
		return ra > rb
	}
	if a.RefredamentFinsDia != b.RefredamentFinsDia {
		return a.RefredamentFinsDia > b.RefredamentFinsDia
	}
	if a.Dia != b.Dia {
		return a.Dia > b.Dia
	}
	return canonic(a) < canonic(b)
}

// pressupostNoMesPermissiu retalla el pressupost del fill perquè cap límit
// sigui més permissiu que el del pare (ni que els sostres absoluts).
func pressupostNoMesPermissiu(fill, pare perimetre.Pressupost) perimetre.Pressupost {
	p := pare.Efectiu()
	f := fill
	if f == (perimetre.Pressupost{}) {
		return p
	}
	f = f.Efectiu()
	return perimetre.Pressupost{
		ProfunditatMaxima:  min(f.ProfunditatMaxima, p.ProfunditatMaxima),
		MaxInstancies:      min(f.MaxInstancies, p.MaxInstancies),
		MaxReplicacionsDia: min(f.MaxReplicacionsDia, p.MaxReplicacionsDia),
		MaxAccionsCicle:    min(f.MaxAccionsCicle, p.MaxAccionsCicle),
		BateriaMinimaPct:   max(f.BateriaMinimaPct, p.BateriaMinimaPct),
		CaducitatAprovacio: min(f.CaducitatAprovacio, p.CaducitatAprovacio),
	}
}

func calculaID(propietari, pare, origen, desti, proposit string, profunditat, dia, seq int) string {
	parts := []string{propietari, pare, origen, desti, proposit}
	seed := strings.Join(parts, "|") + "|" + canonic([]int{profunditat, dia, seq})
	sum := sha256.Sum256([]byte("9xadn/brot/id|" + seed))
	return "brot-" + hex.EncodeToString(sum[:8])
}

// Valida comprova totes les invariants del brot, inclòs l'aïllament de secrets.
func (b Brot) Valida() error {
	m := b.Manifest
	if m.Versio != VersioBrot || !m.Estat.valid() {
		return ErrBrotNoValid
	}
	if !idValid(m.ID) || !strings.HasPrefix(m.ID, "brot-") || !idValid(m.Propietari) || len(m.Propietari) < 8 || !idValid(m.PareID) {
		return ErrBrotNoValid
	}
	if m.Profunditat < 1 || m.Profunditat > perimetre.MaxProfunditatAbsoluta {
		return ErrBrotNoValid
	}
	for _, n := range []string{m.NodeOrigen, m.NodeDesti} {
		norm, err := perimetre.NormalitzaDesti(n)
		if err != nil || norm != n {
			return ErrBrotNoValid
		}
	}
	if strings.TrimSpace(m.Proposit) == "" || len(m.Proposit) > perimetre.MaxLongitudText {
		return ErrBrotNoValid
	}
	if perimetre.ConteSecret(m.Proposit) {
		return ErrSecretDetectat
	}
	if len(m.OrgansRequerits) > MaxOrgans {
		return ErrBrotNoValid
	}
	for i, o := range m.OrgansRequerits {
		if !organValid(o) || (i > 0 && m.OrgansRequerits[i-1] >= o) {
			return ErrBrotNoValid
		}
	}
	if m.CreatDia < 0 || m.CaducaDia-m.CreatDia < 1 || m.CaducaDia-m.CreatDia > MaxTTLDies {
		return ErrTTLNoValid
	}
	if m.PressupostFill != m.PressupostFill.Efectiu() || m.PressupostFill == (perimetre.Pressupost{}) {
		return ErrBrotNoValid
	}
	if !hashValid(b.HashArrel) || b.SeqArrel < 0 || (b.HashArrel == "") != (b.SeqArrel == 0) {
		return ErrBrotNoValid
	}
	if _, err := normalitzaConeixement(b.Coneixement); err != nil {
		return err
	}
	if _, err := normalitzaIntents(b.Intents); err != nil {
		return err
	}
	if !slices.IsSortedFunc(b.Coneixement, comparaConeixement) {
		return ErrBrotNoValid
	}
	for i := 1; i < len(b.Coneixement); i++ {
		if b.Coneixement[i-1].DestiID == b.Coneixement[i].DestiID {
			return ErrBrotNoValid
		}
	}
	for i := 1; i < len(b.Intents); i++ {
		if b.Intents[i-1].Clau >= b.Intents[i].Clau {
			return ErrBrotNoValid
		}
	}
	return nil
}

type arrel struct {
	HashArrel string `json:"hash_arrel,omitempty"`
	SeqArrel  int    `json:"seq_arrel,omitempty"`
}

func codifica(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// CodificaBlocs valida el brot i el converteix en blocs .9x deterministes.
func (b Brot) CodificaBlocs() (map[string][]byte, error) {
	if err := b.Valida(); err != nil {
		return nil, err
	}
	blocs := map[string][]byte{
		BlocManifest: codifica(b.Manifest),
		BlocArrel:    codifica(arrel{b.HashArrel, b.SeqArrel}),
	}
	if len(b.Coneixement) > 0 {
		blocs[BlocConeixement] = codifica(b.Coneixement)
	}
	if len(b.Intents) > 0 {
		blocs[BlocIntents] = codifica(b.Intents)
	}
	return blocs, nil
}

func descodifica(raw []byte, v any) error {
	if len(raw) == 0 || len(raw) > MaxMidaBloc {
		return ErrBlocsNoValids
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return ErrBlocsNoValids
	}
	if _, err := dec.Token(); err != io.EOF {
		return ErrBlocsNoValids
	}
	return nil
}

// DescodificaBlocs és la inversa estricta de CodificaBlocs: rebutja blocs
// desconeguts o absents, camps desconeguts, dades sobrants, formes no
// canòniques i qualsevol secret.
func DescodificaBlocs(blocs map[string][]byte) (Brot, error) {
	var b Brot
	for n := range blocs {
		switch n {
		case BlocManifest, BlocConeixement, BlocIntents, BlocArrel:
		default:
			return b, ErrBlocsNoValids
		}
	}
	man, ok1 := blocs[BlocManifest]
	arr, ok2 := blocs[BlocArrel]
	if !ok1 || !ok2 {
		return b, ErrBlocsNoValids
	}
	if err := descodifica(man, &b.Manifest); err != nil {
		return Brot{}, err
	}
	var a arrel
	if err := descodifica(arr, &a); err != nil {
		return Brot{}, err
	}
	b.HashArrel, b.SeqArrel = a.HashArrel, a.SeqArrel
	if raw, ok := blocs[BlocConeixement]; ok {
		if err := descodifica(raw, &b.Coneixement); err != nil {
			return Brot{}, err
		}
	}
	if raw, ok := blocs[BlocIntents]; ok {
		if err := descodifica(raw, &b.Intents); err != nil {
			return Brot{}, err
		}
	}
	if err := b.Valida(); err != nil {
		if errors.Is(err, ErrSecretDetectat) {
			return Brot{}, err
		}
		return Brot{}, errors.Join(ErrBlocsNoValids, err)
	}
	// Forma canònica: els bytes han de coincidir amb la recodificació.
	rec, err := b.CodificaBlocs()
	if err != nil {
		return Brot{}, err
	}
	if len(rec) != len(blocs) {
		return Brot{}, ErrBlocsNoValids
	}
	for n, raw := range rec {
		if !bytes.Equal(raw, blocs[n]) {
			return Brot{}, ErrBlocsNoValids
		}
	}
	return b, nil
}
