// Package bustia és la bústia personal xifrada d'extrem a extrem del
// Protocol de Brots .9x, sobre una carpeta local o sincronitzada (Syncthing,
// iCloud, Nextcloud, un repo privat o un S3/R2 muntat), i el magatzem de
// l'estat de la colònia personal. Implementa brot.BustiaBrots i
// perimetre.MagatzemEstat.
//
//	brots/<node>/<contingut>.9x      brots opacs, ja segellats i signats, per al node destí
//	deltes/<contingut>.9x            deltes opacs de pol·linització, per a tots els nodes
//	ordres/atura_tot/<contingut>.9x  ordres d'aturada global signades
//	estat/<propietari>/<node>.9x     estat per-node segellat i signat (o .json sense segellador)
//	estat/<propietari>.json          format llegat d'un sol fitxer (només sense segellador)
//
// <node> i <propietari> són identificadors del perímetre (p. ex.
// "dispositiu:macbook"), que porten ":" i poden portar "/": es desen amb el
// seu SHA-256 en hexadecimal, un sol segment segur. <contingut> és el SHA-256
// del fitxer: publicar dues vegades el mateix és idempotent i un fitxer
// sincronitzat a mitges o alterat no coincideix amb el seu nom i es descarta.
//
// Cada node només escriu el seu propi fitxer d'estat de manera atòmica, de
// manera que dos dispositius sincronitzats no es trepitgen mai; en llegir,
// tots els fitxers vàlids del propietari es fusionen deterministament.
//
// Seguretat de camins: tot accés passa per un os.Root sobre l'arrel, així
// res no es llegeix ni s'escriu fora; els identificadors es validen abans i
// els enllaços simbòlics i els fitxers que no són regulars es refusen.
// Escriptures atòmiques: fitxer temporal a la mateixa carpeta amb permisos
// 0600, fsync i rename, de manera que una carpeta sincronitzada mai no veu
// un fitxer parcial.
package bustia

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/qtorb/9xadn/brot"
	"github.com/qtorb/9xadn/perimetre"
)

const (
	dirBrots  = "brots"
	dirDeltes = "deltes"
	dirOrdres = "ordres/atura_tot"
	dirEstat  = "estat"
	extBrot   = ".9x"
	extEstat  = ".json"
	prefixTmp = ".tmp-"
	dirPerm   = 0o700
	filePerm  = 0o600
	maxID     = perimetre.MaxLongitudText
	maxFitxer = 16 << 20 // un brot o un delta mai no s'hi acosta
	maxEstat  = 64 << 20
	maxPerDir = 10000 // fitxers llegits com a màxim per carpeta i recollida
)

// Errors de la bústia, curts i sense camins ni contingut.
var (
	ErrIDNoValid    = errors.New("bustia: identificador no valid")
	ErrMida         = errors.New("bustia: fitxer buit o massa gran")
	ErrNoSegur      = errors.New("bustia: fitxer o carpeta no segurs")
	ErrNoTrobat     = errors.New("bustia: estat no trobat")
	ErrEstatNoValid = errors.New("bustia: estat de la colonia no valid")
	ErrTancada      = errors.New("bustia: bustia tancada")
)

// SegelladorEstat segella i obre un estat de colònia per a un node (p. ex.
// en format .9x xifrat d'extrem a extrem i signat). Permet que adapter/bustia
// no importi cap altre adaptador.
type SegelladorEstat interface {
	Segella(ctx context.Context, raw []byte) ([]byte, error)
	Obre(ctx context.Context, raw []byte) (signant string, pla []byte, err error)
}

// Opcio configura una Bustia en obrir-la.
type Opcio func(*Bustia)

// AmbNode identifica el node local que escriu el seu propi fitxer d'estat
// dins estat/<propietari>/<node>.(9x|json).
func AmbNode(nodeID string) Opcio {
	return func(b *Bustia) { b.node = nodeID }
}

// AmbSegellador activa l'emmagatzematge d'estat segellat i signat (.9x).
// Requereix AmbNode.
func AmbSegellador(s SegelladorEstat) Opcio {
	return func(b *Bustia) { b.segellador = s }
}

type aturatRef struct {
	versio uint64
	aturat bool
}

// Bustia és una bústia sobre una carpeta.
type Bustia struct {
	mu         sync.RWMutex
	root       *os.Root
	node       string
	segellador SegelladorEstat
	aturat     map[string]aturatRef
}

var (
	_ brot.BustiaBrots        = (*Bustia)(nil)
	_ perimetre.MagatzemEstat = (*Bustia)(nil)
)

// Obre obre (i crea, amb permisos 0700) la bústia de la carpeta dir.
func Obre(dir string, opts ...Opcio) (*Bustia, error) {
	if dir == "" {
		return nil, ErrNoSegur
	}
	b := &Bustia{aturat: map[string]aturatRef{}}
	for _, opt := range opts {
		if opt != nil {
			opt(b)
		}
	}
	if b.node != "" {
		if err := validaID(b.node); err != nil {
			return nil, err
		}
	}
	if b.segellador != nil && b.node == "" {
		return nil, ErrIDNoValid
	}
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	b.root = root
	return b, nil
}

// Tanca allibera la carpeta.
func (b *Bustia) Tanca() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.root == nil {
		return nil
	}
	err := b.root.Close()
	b.root = nil
	return err
}

// validaID accepta un identificador no buit, no massa llarg, sense "..",
// sense barres invertides ni caràcters de control. Pot portar ":" i "/",
// perquè els identificadors del perímetre en porten; mai no es fa servir
// directament com a camí.
func validaID(id string) error {
	if id == "" || id == "." || len(id) > maxID || strings.Contains(id, "..") || strings.ContainsAny(id, "\\") || id != strings.TrimSpace(id) {
		return ErrIDNoValid
	}
	for _, r := range id {
		if unicode.IsControl(r) {
			return ErrIDNoValid
		}
	}
	if _, err := perimetre.NormalitzaDesti(id); err == nil {
		return nil
	}
	// Propietaris i altres identificadors: només l'alfabet segur més ":" i "/".
	for _, r := range id {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' || r == ':' || r == '/'
		if !ok {
			return ErrIDNoValid
		}
	}
	if strings.HasPrefix(id, "/") || strings.HasSuffix(id, "/") {
		return ErrIDNoValid
	}
	return nil
}

// segmentValid diu si un segment de camí generat per la bústia és segur.
func segmentValid(s string) bool {
	if s == "" || len(s) > 128 || s == "." || s == ".." || strings.Contains(s, "..") {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// clau és el nom de carpeta o fitxer d'un identificador.
func clau(id string) string {
	sum := sha256.Sum256([]byte("9xadn/bustia/id|" + id))
	return hex.EncodeToString(sum[:])
}

func suma(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// carpeta crea dir dins l'arrel, segment a segment, i refusa que cap
// component sigui un enllaç o no sigui una carpeta.
func (b *Bustia) carpeta(dir string) error {
	parts := strings.Split(dir, "/")
	for i := range parts {
		p := strings.Join(parts[:i+1], "/")
		fi, err := b.root.Lstat(p)
		if errors.Is(err, fs.ErrNotExist) {
			if err := b.root.Mkdir(p, dirPerm); err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
			fi, err = b.root.Lstat(p)
		}
		if err != nil {
			return err
		}
		if !fi.IsDir() {
			return ErrNoSegur
		}
	}
	return nil
}

// escriu desa data a dir/name de manera atòmica.
func (b *Bustia) escriu(dir, name string, data []byte) (err error) {
	if err := b.carpeta(dir); err != nil {
		return err
	}
	final := path.Join(dir, name)
	if fi, err := b.root.Lstat(final); err == nil && !fi.Mode().IsRegular() {
		return ErrNoSegur
	}
	var r [8]byte
	if _, err := rand.Read(r[:]); err != nil {
		return err
	}
	tmp := path.Join(dir, prefixTmp+hex.EncodeToString(r[:]))
	f, err := b.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, filePerm)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = b.root.Remove(tmp)
		}
	}()
	if _, err = f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = b.root.Rename(tmp, final); err != nil {
		return err
	}
	_ = b.root.Chmod(final, filePerm)
	syncDir(b.root, dir)
	return nil
}

// llegeix torna un fitxer regular de com a màxim limit bytes, sense seguir enllaços.
func (b *Bustia) llegeix(name string, limit int64) ([]byte, error) {
	fi, err := b.root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > limit {
		return nil, ErrNoSegur
	}
	f, err := b.root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, ErrNoSegur
	}
	return raw, nil
}

// recull llegeix els fitxers <sha256><ext> de dir, en ordre de nom, i
// descarta els temporals, els enllaços, els noms estranys i els fitxers el
// contingut dels quals no coincideix amb el nom (sincronització a mitges o
// alteració). Una carpeta que encara no existeix és buida.
func (b *Bustia) recull(dir, ext string) ([][]byte, error) {
	fi, err := b.root.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, ErrNoSegur
	}
	d, err := b.root.Open(dir)
	if err != nil {
		return nil, err
	}
	entries, err := d.ReadDir(-1)
	_ = d.Close()
	if err != nil {
		return nil, err
	}
	if len(entries) > maxPerDir {
		return nil, ErrMida
	}
	slices.SortFunc(entries, func(a, c fs.DirEntry) int { return strings.Compare(a.Name(), c.Name()) })
	var out [][]byte
	for _, e := range entries {
		name := e.Name()
		stem, ok := strings.CutSuffix(name, ext)
		if !ok || len(stem) != 64 || !segmentValid(name) {
			continue
		}
		if _, err := hex.DecodeString(stem); err != nil {
			continue
		}
		raw, err := b.llegeix(path.Join(dir, name), maxFitxer)
		if err != nil || suma(raw) != stem {
			continue
		}
		out = append(out, raw)
	}
	return out, nil
}

func (b *Bustia) publica(ctx context.Context, dir string, raw []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(raw) == 0 || len(raw) > maxFitxer {
		return ErrMida
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.root == nil {
		return ErrTancada
	}
	return b.escriu(dir, suma(raw)+extBrot, raw)
}

func (b *Bustia) recullCtx(ctx context.Context, dir string) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.root == nil {
		return nil, ErrTancada
	}
	return b.recull(dir, extBrot)
}

// PublicaBrot deixa un brot segellat a la safata del node destí.
func (b *Bustia) PublicaBrot(ctx context.Context, nodeDesti string, raw []byte) error {
	if err := validaID(nodeDesti); err != nil {
		return err
	}
	return b.publica(ctx, path.Join(dirBrots, clau(nodeDesti)), raw)
}

// RecullBrots torna els brots de la safata del node local.
func (b *Bustia) RecullBrots(ctx context.Context, nodeLocal string) ([][]byte, error) {
	if err := validaID(nodeLocal); err != nil {
		return nil, err
	}
	return b.recullCtx(ctx, path.Join(dirBrots, clau(nodeLocal)))
}

// PublicaDelta deixa un delta opac per a tots els nodes.
func (b *Bustia) PublicaDelta(ctx context.Context, raw []byte) error {
	return b.publica(ctx, dirDeltes, raw)
}

// RecullDeltas torna tots els deltes. nodeLocal només es valida: els deltes
// són de tota la colònia i la fusió (brot.FusionaDelta) és idempotent.
func (b *Bustia) RecullDeltas(ctx context.Context, nodeLocal string) ([][]byte, error) {
	if err := validaID(nodeLocal); err != nil {
		return nil, err
	}
	return b.recullCtx(ctx, dirDeltes)
}

// PublicaAturaTot deixa una ordre d'aturada global signada.
func (b *Bustia) PublicaAturaTot(ctx context.Context, ordreSignada []byte) error {
	return b.publica(ctx, dirOrdres, ordreSignada)
}

// RecullAturaTot torna les ordres d'aturada global. nodeLocal només es valida.
func (b *Bustia) RecullAturaTot(ctx context.Context, nodeLocal string) ([][]byte, error) {
	if err := validaID(nodeLocal); err != nil {
		return nil, err
	}
	return b.recullCtx(ctx, dirOrdres)
}

type estatDesat struct {
	Propietari   string                  `json:"propietari"`
	Node         string                  `json:"node,omitempty"`
	AturatVersio uint64                  `json:"aturat_versio,omitempty"`
	Estat        *perimetre.EstatColonia `json:"estat"`
}

func decodificaEstat(raw []byte, propietari, nodeEsperat string) (estatDesat, error) {
	var e estatDesat
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return estatDesat{}, ErrEstatNoValid
	}
	if _, err := dec.Token(); err != io.EOF {
		return estatDesat{}, ErrEstatNoValid
	}
	if e.Estat == nil || e.Propietari != propietari || e.Estat.Perimetre.Propietari != propietari {
		return estatDesat{}, ErrEstatNoValid
	}
	if nodeEsperat != "" && e.Node != nodeEsperat {
		return estatDesat{}, ErrEstatNoValid
	}
	if err := perimetre.VerificaCadena(e.Estat.Registre); err != nil {
		return estatDesat{}, ErrEstatNoValid
	}
	return e, nil
}

// Desa desa l'estat de la colònia del seu propietari, de manera atòmica.
// Si la bústia té AmbNode, cada node escriu només el seu propi fitxer dins
// estat/<propietari>/<node>.(9x|json); amb AmbSegellador, el fitxer queda
// segellat i signat en format .9x.
func (b *Bustia) Desa(ctx context.Context, estat *perimetre.EstatColonia) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if estat == nil {
		return ErrEstatNoValid
	}
	prop := estat.Perimetre.Propietari
	if err := validaID(prop); err != nil {
		return err
	}
	if err := perimetre.VerificaCadena(estat.Registre); err != nil {
		return ErrEstatNoValid
	}

	b.mu.RLock()
	if b.root == nil {
		b.mu.RUnlock()
		return ErrTancada
	}
	ref, teRef := b.aturat[prop]
	b.mu.RUnlock()

	var versio uint64
	if teRef {
		versio = ref.versio
		if estat.Perimetre.Aturat != ref.aturat {
			versio++
		}
	} else if estat.Perimetre.Aturat {
		versio = 1
	}

	// Còpia superficial per filtrar secrets de la capa MCP i garantir que en
	// mode per-node cada shard només publica els leases propis del seu node.
	estatSegur := *estat
	estatSegur.MemoriaMCP = perimetre.FiltraMemoriaMCP(estat.MemoriaMCP)
	if b.node != "" && len(estat.LeasesMCP) > 0 {
		propis := make(map[string]perimetre.ResumLeaseMCP, len(estat.LeasesMCP))
		for k, l := range estat.LeasesMCP {
			if l.Node == b.node {
				propis[k] = l
			}
		}
		estatSegur.LeasesMCP = perimetre.PodaLeasesMCP(propis, "")
	} else {
		estatSegur.LeasesMCP = perimetre.PodaLeasesMCP(estat.LeasesMCP, "")
	}

	raw, err := json.Marshal(estatDesat{
		Propietari:   prop,
		Node:         b.node,
		AturatVersio: versio,
		Estat:        &estatSegur,
	})
	if err != nil {
		return ErrEstatNoValid
	}
	if len(raw) > maxEstat {
		return ErrMida
	}

	dir := dirEstat
	name := clau(prop) + extEstat
	if b.segellador != nil {
		raw, err = b.segellador.Segella(ctx, raw)
		if err != nil {
			return err
		}
		if len(raw) == 0 || len(raw) > maxEstat {
			return ErrMida
		}
		dir = path.Join(dirEstat, clau(prop))
		name = clau(b.node) + extBrot
	} else if b.node != "" {
		dir = path.Join(dirEstat, clau(prop))
		name = clau(b.node) + extEstat
	}

	b.mu.RLock()
	if b.root == nil {
		b.mu.RUnlock()
		return ErrTancada
	}
	err = b.escriu(dir, name, raw)
	b.mu.RUnlock()
	if err != nil {
		return err
	}

	b.mu.Lock()
	if cur, ok := b.aturat[prop]; !ok || versio >= cur.versio {
		b.aturat[prop] = aturatRef{versio: versio, aturat: estat.Perimetre.Aturat}
	}
	b.mu.Unlock()
	return nil
}

type fitxerEstat struct {
	stem string
	raw  []byte
}

// llegeixCarpetaEstat llegeix tots els fitxers d'estat per-node amb extensió ext.
func (b *Bustia) llegeixCarpetaEstat(dir, ext string) ([]fitxerEstat, error) {
	fi, err := b.root.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, ErrNoSegur
	}
	d, err := b.root.Open(dir)
	if err != nil {
		return nil, err
	}
	entries, err := d.ReadDir(-1)
	_ = d.Close()
	if err != nil {
		return nil, err
	}
	if len(entries) > maxPerDir {
		return nil, ErrMida
	}
	slices.SortFunc(entries, func(a, c fs.DirEntry) int { return strings.Compare(a.Name(), c.Name()) })
	var out []fitxerEstat
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, prefixTmp) {
			continue
		}
		stem, ok := strings.CutSuffix(name, ext)
		if !ok {
			continue
		}
		if len(stem) != 64 || !segmentValid(name) {
			return nil, ErrEstatNoValid
		}
		if _, err := hex.DecodeString(stem); err != nil {
			return nil, ErrEstatNoValid
		}
		raw, err := b.llegeix(path.Join(dir, name), maxEstat)
		if err != nil {
			return nil, err
		}
		out = append(out, fitxerEstat{stem: stem, raw: raw})
	}
	return out, nil
}

// Carrega carrega i fusiona deterministament tots els fitxers d'estat vàlids
// del propietari i en verifica les signatures i les cadenes d'auditoria.
// Torna ErrNoTrobat si encara no n'hi ha cap.
func (b *Bustia) Carrega(ctx context.Context, propietari string) (*perimetre.EstatColonia, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validaID(propietari); err != nil {
		return nil, err
	}

	b.mu.RLock()
	if b.root == nil {
		b.mu.RUnlock()
		return nil, ErrTancada
	}
	var (
		fitxers   []fitxerEstat
		legacyRaw []byte
		err       error
	)
	dirProp := path.Join(dirEstat, clau(propietari))
	if b.segellador != nil {
		fitxers, err = b.llegeixCarpetaEstat(dirProp, extBrot)
	} else {
		fitxers, err = b.llegeixCarpetaEstat(dirProp, extEstat)
		if err == nil {
			raw, lerr := b.llegeix(path.Join(dirEstat, clau(propietari)+extEstat), maxEstat)
			if lerr == nil {
				legacyRaw = raw
			} else if !errors.Is(lerr, fs.ErrNotExist) {
				err = lerr
			}
		}
	}
	b.mu.RUnlock()
	if err != nil {
		return nil, err
	}

	var shards []estatDesat
	afegeix := func(ed estatDesat) {
		// Cada shard només pot publicar leases del seu propi node (signant verificat).
		if ed.Estat != nil && len(ed.Estat.LeasesMCP) > 0 {
			nets := make(map[string]perimetre.ResumLeaseMCP, len(ed.Estat.LeasesMCP))
			for k, l := range ed.Estat.LeasesMCP {
				if ed.Node != "" && l.Node == ed.Node {
					nets[k] = l
				}
			}
			if len(nets) == 0 {
				nets = nil
			}
			ed.Estat.LeasesMCP = nets
		}
		shards = append(shards, ed)
	}
	if b.segellador != nil {
		for _, f := range fitxers {
			signant, pla, err := b.segellador.Obre(ctx, f.raw)
			if err != nil || signant == "" || clau(signant) != f.stem {
				return nil, ErrEstatNoValid
			}
			ed, err := decodificaEstat(pla, propietari, signant)
			if err != nil {
				return nil, err
			}
			afegeix(ed)
		}
	} else {
		for _, f := range fitxers {
			ed, err := decodificaEstat(f.raw, propietari, "")
			if err != nil || ed.Node == "" || clau(ed.Node) != f.stem {
				return nil, ErrEstatNoValid
			}
			afegeix(ed)
		}
		if legacyRaw != nil {
			ed, err := decodificaEstat(legacyRaw, propietari, "")
			if err != nil {
				return nil, err
			}
			afegeix(ed)
		}
	}

	if len(shards) == 0 {
		return nil, ErrNoTrobat
	}

	estats := make([]*perimetre.EstatColonia, len(shards))
	var maxV uint64
	aturat := false
	for i, s := range shards {
		estats[i] = s.Estat
		switch {
		case s.AturatVersio > maxV:
			maxV = s.AturatVersio
			aturat = s.Estat.Perimetre.Aturat
		case s.AturatVersio == maxV:
			aturat = aturat || s.Estat.Perimetre.Aturat
		}
	}

	merged, err := perimetre.FusionaEstats(estats...)
	if err != nil {
		return nil, ErrEstatNoValid
	}
	merged.Perimetre.Aturat = aturat

	b.mu.Lock()
	b.aturat[propietari] = aturatRef{versio: maxV, aturat: aturat}
	b.mu.Unlock()
	return merged, nil
}
