//go:build !js

// Command xen-node is the pull-first daemon of the Protocol de Brots .9x
// (PR 4): one personal node of the owner. It keeps the node's keys in its
// own folder ("casa"), pairs the other personal nodes by their public keys,
// germinates brots for them through the perimeter, and on every pulse pulls
// from the personal mailbox (adapter/bustia) the global freeze orders, the
// brots addressed to it and the append-only deltas. Nothing is pushed to
// another machine and no executable ever travels: only sealed, signed .9x.
//
//	xen-node inicialitza --casa D --node ID --propietari FP [--organs a,b] [--classe dispositiu|nuvol|repo]
//	xen-node aparella    --casa D --node PEER --x25519 B64 --ed25519 B64 [--classe C] [--bustia B]
//	xen-node germina     --casa D --bustia B --desti ID --proposit TEXT [--ttl N] [--organs ...] [--pare ID] [--profunditat N] [--aprovacio ID] ...
//	xen-node pols        --casa D --bustia B [--cada 30s] ...
//	xen-node delta       --casa D --bustia B --brot ID [--resum TEXT] [--organs ...]
//	xen-node completa    --casa D --bustia B --brot ID
//	xen-node aprova      --casa D --bustia B [--solicitud ID] --decisio aprova|denega|atura_tot
//	xen-node repren      --casa D --bustia B
//	xen-node estat       --casa D --bustia B
//	xen-node panell      --casa D --bustia B [--addr 127.0.0.1:18790]
//	xen-node vigila      --casa D --origen DIR --desti DIR | --treu
//
// The remote notifier (adapter/notifica) is configured only by environment:
// XEN_NODE_NOTIFICA_URL, XEN_NODE_NOTIFICA_HOSTS (comma separated),
// XEN_NODE_NOTIFICA_TESTIMONI and XEN_NODE_NOTIFICA_APP. The optional master
// passphrase comes from the environment variable named by --frase.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/qtorb/9xadn/adapter/bustia"
	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/adapter/notifica"
	"github.com/qtorb/9xadn/adapter/telemetria"
	"github.com/qtorb/9xadn/brot"
	"github.com/qtorb/9xadn/perimetre"
)

const (
	fitxerNode   = "node.json"
	fitxerX      = "x25519.clau"
	fitxerEd     = "ed25519.clau"
	fitxerEstat  = "estat-node.json"
	fitxerPany   = ".xen-node.pany"
	versioNode   = 1
	versioApp    = "0.06.12"
	maxFitxer    = 16 << 20
	blocDelta    = "brot/delta.json"
	blocOrdre    = "ordre/atura_tot.json"
	blocEstat    = "colonia/estat.json"
	pareDefecte  = "organisme-arrel"
	maxParella   = 13 // node slots of a .9x: 16 slots minus frase and signature, minus margin
	tempsPanyMax = 10 * time.Second
)

// Errors of the node, short and without paths, keys or content.
var (
	ErrCasaNoValida    = errors.New("xen-node: carpeta del node no valida o no inicialitzada")
	ErrJaInicialitzat  = errors.New("xen-node: el node ja esta inicialitzat")
	ErrNodeNoValid     = errors.New("xen-node: identificador de node no valid")
	ErrClauNoValida    = errors.New("xen-node: clau publica no valida")
	ErrClasseNoValida  = errors.New("xen-node: classe no valida (dispositiu, nuvol o repo)")
	ErrFrase           = errors.New("xen-node: la variable de la frase mestra es buida o la frase no es valida")
	ErrNotificador     = errors.New("xen-node: configuracio del notificador no valida")
	ErrPany            = errors.New("xen-node: el node esta ocupat per un altre proces")
	ErrBrotDesconegut  = errors.New("xen-node: brot desconegut en aquest node")
	ErrOrdreNoValida   = errors.New("xen-node: ordre no valida")
	ErrPropietariDifer = errors.New("xen-node: el node i la colonia tenen propietaris diferents")
	ErrFitxerNoSegur   = errors.New("xen-node: fitxer del node no segur")
)

// parell is what a node knows of another personal node: public keys only.
type parell struct {
	X25519  string `json:"x25519"`
	Ed25519 string `json:"ed25519"`
	Classe  string `json:"classe"`
}

// config is node.json: never a private key.
type config struct {
	Versio     int               `json:"versio"`
	Node       string            `json:"node"`
	Propietari string            `json:"propietari"`
	Classe     string            `json:"classe"`
	Organs     []string          `json:"organs"`
	X25519     string            `json:"x25519_publica"`
	Ed25519    string            `json:"ed25519_publica"`
	Parells    map[string]parell `json:"parells"`
}

// brotLocal is a brot this node knows, with its own memory.
type brotLocal struct {
	Brot        brot.Brot                   `json:"brot"`
	Coneixement []perimetre.NodeConegut     `json:"coneixement,omitempty"`
	Intents     []perimetre.Intent          `json:"intents,omitempty"`
	Cadena      []perimetre.EntradaRegistre `json:"cadena,omitempty"`
	Rebut       bool                        `json:"rebut"`
	Publicat    bool                        `json:"publicat"`
	Avisat      string                      `json:"avisat,omitempty"`
	Motiu       string                      `json:"motiu,omitempty"`
	Solicitud   string                      `json:"solicitud,omitempty"`
}

// germinacio keeps what a pending germination asked, to repeat it once approved.
type germinacio struct {
	Solicitud   string   `json:"solicitud"`
	PareID      string   `json:"pare_id"`
	Profunditat int      `json:"profunditat"`
	Desti       string   `json:"desti"`
	Organs      []string `json:"organs,omitempty"`
	Proposit    string   `json:"proposit"`
	TTL         int      `json:"ttl"`
	Avisat      bool     `json:"avisat"`
}

// estatLocal is estat-node.json: the brots, the pending germinations and the
// freeze orders this node has already acknowledged by resuming.
type estatLocal struct {
	Versio       int                    `json:"versio"`
	Brots        map[string]*brotLocal  `json:"brots"`
	Germinacions map[string]*germinacio `json:"germinacions"`
	OrdresVistes []string               `json:"ordres_vistes"`
	Cicle        int                    `json:"cicle"`
	DarrerPols   string                 `json:"darrer_pols,omitempty"`
}

// node is an open node: its folder, its configuration and its private keys.
type node struct {
	casa    string
	cfg     config
	xpriv   []byte
	edpriv  []byte
	edpub   []byte
	frase   string
	ara     func() time.Time
	log     io.Writer
	avis    perimetre.NotificadorAprovacio
	avisErr error
	// ambitHist: organisme de l'historial de memòria. Buit = l'actiu.
	ambitHist string
	// v0.04.1: mètriques d'ús anònimes (opt-out).
	tel      *telemetria.Client
	telUnCop sync.Once
	// v0.04.4: límits locals de 9x_comprova_executa (mai persistits).
	execMu    sync.Mutex
	execHores map[string][]time.Time
	execConc  map[string]int
	// v0.04.7: exploració programada (un sol run per organisme).
	explora *motorExplora
	// bustiaFons: bústia del panell, per aturar els bucles amb Atura tot.
	bustiaFons string
	// v0.04.9: com a molt un error de rèplica de fons per hora.
	replicaTelMu  sync.Mutex
	replicaErrTel time.Time
}

func dia(t time.Time) int { return int(t.UTC().Unix() / 86400) }

func classePerimetre(c string) (perimetre.ClasseDesti, bool) {
	switch c {
	case "dispositiu":
		return perimetre.ClasseDispositiu, true
	case "nuvol", "nuvol_personal":
		return perimetre.ClasseNuvolPersonal, true
	case "repo", "repositori_personal":
		return perimetre.ClasseRepositoriPersonal, true
	}
	return "", false
}

func classeDefecte(id string) string {
	p, _, _ := strings.Cut(id, ":")
	if p == "nuvol" || p == "repo" {
		return p
	}
	return "dispositiu"
}

func normalitzaNode(id string) (string, error) {
	n, err := perimetre.NormalitzaDesti(id)
	if err != nil {
		return "", ErrNodeNoValid
	}
	return n, nil
}

func parseOrgans(s string) ([]brot.Organ, error) {
	var out []brot.Organ
	for _, o := range strings.Split(s, ",") {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		out = append(out, brot.Organ(o))
	}
	if len(out) > brot.MaxOrgans {
		return nil, brot.ErrBrotNoValid
	}
	return out, nil
}

func organsText(os []brot.Organ) []string {
	out := make([]string, 0, len(os))
	for _, o := range os {
		out = append(out, string(o))
	}
	return out
}

func organsDe(ss []string) []brot.Organ {
	out := make([]brot.Organ, 0, len(ss))
	for _, s := range ss {
		out = append(out, brot.Organ(s))
	}
	return out
}

// escriuPrivat writes data to casa/name atomically, with permissions 0600.
func escriuPrivat(casa, name string, data []byte) error {
	root, err := os.OpenRoot(casa)
	if err != nil {
		return ErrCasaNoValida
	}
	defer root.Close()
	if fi, err := root.Lstat(name); err == nil && !fi.Mode().IsRegular() {
		return ErrFitxerNoSegur
	}
	var r [8]byte
	if _, err := rand.Read(r[:]); err != nil {
		return err
	}
	tmp := ".tmp-" + hex.EncodeToString(r[:])
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = root.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := root.Rename(tmp, name); err != nil {
		return err
	}
	ok = true
	_ = root.Chmod(name, 0o600)
	return restringeixPrivatACL(filepath.Join(casa, name), false)
}

// llegeixPrivat reads a regular file of casa, without following links.
func llegeixPrivat(casa, name string) ([]byte, error) {
	root, err := os.OpenRoot(casa)
	if err != nil {
		return nil, ErrCasaNoValida
	}
	defer root.Close()
	fi, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, ErrFitxerNoSegur
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxFitxer+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxFitxer {
		return nil, ErrFitxerNoSegur
	}
	return raw, nil
}

func descodificaEstricte(raw []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return ErrFitxerNoSegur
	}
	return nil
}

func desaJSON(casa, name string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return escriuPrivat(casa, name, append(raw, '\n'))
}

// fraseDe reads the master passphrase from the environment variable named.
func fraseDe(nom string) (string, error) {
	if nom == "" {
		return "", nil
	}
	f := os.Getenv(nom)
	if f == "" {
		return "", ErrFrase
	}
	return f, nil
}

// notificadorDe builds the remote notifier from the environment, or nil.
func notificadorDe() (perimetre.NotificadorAprovacio, error) {
	u := os.Getenv("XEN_NODE_NOTIFICA_URL")
	if u == "" {
		return nil, nil
	}
	var hosts []string
	for _, h := range strings.Split(os.Getenv("XEN_NODE_NOTIFICA_HOSTS"), ",") {
		if h = strings.TrimSpace(h); h != "" {
			hosts = append(hosts, h)
		}
	}
	n, err := notifica.NouNtfy(notifica.Config{
		URL: u, HostsPermesos: hosts,
		Testimoni: os.Getenv("XEN_NODE_NOTIFICA_TESTIMONI"),
		AppURL:    os.Getenv("XEN_NODE_NOTIFICA_APP"),
	})
	if err != nil {
		return nil, ErrNotificador
	}
	return n, nil
}

// inicialitza creates the node's folder, keys (0600) and node.json.
func inicialitza(casa, id, propietari, organs, classe string) (*config, error) {
	id, err := normalitzaNode(id)
	if err != nil {
		return nil, err
	}
	propietari = strings.TrimSpace(propietari)
	if _, err := perimetre.NouEstat(propietari, perimetre.PressupostDefecte()); err != nil {
		return nil, err
	}
	if classe == "" {
		classe = classeDefecte(id)
	}
	if _, ok := classePerimetre(classe); !ok {
		return nil, ErrClasseNoValida
	}
	orgs, err := parseOrgans(organs)
	if err != nil {
		return nil, err
	}
	if casa == "" {
		return nil, ErrCasaNoValida
	}
	if err := os.MkdirAll(casa, 0o700); err != nil {
		return nil, ErrCasaNoValida
	}
	_ = restringeixPrivatACL(casa, true)
	if _, err := os.Lstat(filepath.Join(casa, fitxerNode)); err == nil {
		return nil, ErrJaInicialitzat
	}
	xp, xpub, err := ninex.GenerateNodeKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	sp, spub, err := ninex.GenerateSigner(rand.Reader)
	if err != nil {
		return nil, err
	}
	if err := escriuPrivat(casa, fitxerX, []byte(base64.StdEncoding.EncodeToString(xp))); err != nil {
		return nil, err
	}
	if err := escriuPrivat(casa, fitxerEd, []byte(base64.StdEncoding.EncodeToString(sp))); err != nil {
		return nil, err
	}
	cfg := config{
		Versio: versioNode, Node: id, Propietari: propietari, Classe: classe,
		Organs:  organsText(orgs),
		X25519:  base64.StdEncoding.EncodeToString(xpub),
		Ed25519: base64.StdEncoding.EncodeToString(spub),
		Parells: map[string]parell{},
	}
	slices.Sort(cfg.Organs)
	cfg.Organs = slices.Compact(cfg.Organs)
	if err := desaJSON(casa, fitxerNode, cfg); err != nil {
		return nil, err
	}
	if err := desaJSON(casa, fitxerEstat, estatLocal{Versio: versioNode, Brots: map[string]*brotLocal{}, Germinacions: map[string]*germinacio{}}); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func decodeKey(s string, n int) ([]byte, error) {
	b, err := base64.StdEncoding.Strict().DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != n {
		return nil, ErrClauNoValida
	}
	return b, nil
}

// obreNode loads the node from its folder. The private keys stay in memory.
func obreNode(casa, frase string, log io.Writer) (*node, error) {
	if casa == "" {
		return nil, ErrCasaNoValida
	}
	raw, err := llegeixPrivat(casa, fitxerNode)
	if err != nil {
		return nil, ErrCasaNoValida
	}
	var cfg config
	if err := descodificaEstricte(raw, &cfg); err != nil || cfg.Versio != versioNode {
		return nil, ErrCasaNoValida
	}
	if _, err := normalitzaNode(cfg.Node); err != nil {
		return nil, ErrCasaNoValida
	}
	if cfg.Parells == nil {
		cfg.Parells = map[string]parell{}
	}
	kx, err := llegeixPrivat(casa, fitxerX)
	if err != nil {
		return nil, ErrCasaNoValida
	}
	ke, err := llegeixPrivat(casa, fitxerEd)
	if err != nil {
		return nil, ErrCasaNoValida
	}
	xpriv, err := decodeKey(string(kx), ninex.NodeKeyLen)
	if err != nil {
		return nil, ErrClauNoValida
	}
	edpriv, err := decodeKey(string(ke), ninex.SignerKeyLen*2)
	if err != nil {
		return nil, ErrClauNoValida
	}
	edpub, err := decodeKey(cfg.Ed25519, ninex.SignerKeyLen)
	if err != nil || !bytes.Equal(edpriv[32:], edpub) {
		return nil, ErrClauNoValida
	}
	n := &node{casa: casa, cfg: cfg, xpriv: xpriv, edpriv: edpriv, edpub: edpub, frase: frase, ara: time.Now, log: log}
	n.avis, n.avisErr = notificadorDe()
	n.recuperaExecucionsInterrompudes()
	n.explora = nouMotorExplora(n)
	return n, nil
}

func (n *node) carregaLocal() (*estatLocal, error) {
	raw, err := llegeixPrivat(n.casa, fitxerEstat)
	if errors.Is(err, os.ErrNotExist) {
		return &estatLocal{Versio: versioNode, Brots: map[string]*brotLocal{}, Germinacions: map[string]*germinacio{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var e estatLocal
	if err := descodificaEstricte(raw, &e); err != nil || e.Versio != versioNode {
		return nil, ErrFitxerNoSegur
	}
	if e.Brots == nil {
		e.Brots = map[string]*brotLocal{}
	}
	if e.Germinacions == nil {
		e.Germinacions = map[string]*germinacio{}
	}
	return &e, nil
}

func (n *node) desaLocal(e *estatLocal) error { return desaJSON(n.casa, fitxerEstat, e) }

// pany serializes writers on the same node folder across processes (CLI,
// daemon loop and panel) with a lock file created with O_EXCL. A lock older
// than a minute is taken as left by a crashed process.
var panyMu sync.Mutex

func (n *node) pany() (func(), error) {
	panyMu.Lock()
	p := filepath.Join(n.casa, fitxerPany)
	limit := time.Now().Add(tempsPanyMax)
	for {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(p); panyMu.Unlock() }, nil
		}
		if !errors.Is(err, os.ErrExist) {
			panyMu.Unlock()
			return nil, err
		}
		if fi, err := os.Lstat(p); err == nil && time.Since(fi.ModTime()) > time.Minute {
			_ = os.Remove(p)
			continue
		}
		if time.Now().After(limit) {
			panyMu.Unlock()
			return nil, ErrPany
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// confia returns the public keys of every known personal node, this one included.
func (n *node) confia() (map[string]ninex.NodeConfiant, error) {
	x, err := decodeKey(n.cfg.X25519, ninex.NodeKeyLen)
	if err != nil {
		return nil, err
	}
	out := map[string]ninex.NodeConfiant{n.cfg.Node: {X25519: x, Ed25519: n.edpub}}
	for id, p := range n.cfg.Parells {
		px, err1 := decodeKey(p.X25519, ninex.NodeKeyLen)
		pe, err2 := decodeKey(p.Ed25519, ninex.SignerKeyLen)
		if err1 != nil || err2 != nil {
			return nil, ErrClauNoValida
		}
		out[id] = ninex.NodeConfiant{X25519: px, Ed25519: pe}
	}
	return out, nil
}

func (n *node) empaquetador() (*ninex.EmpaquetadorBrots, error) {
	c, err := n.confia()
	if err != nil {
		return nil, err
	}
	return ninex.NouEmpaquetadorBrots(n.cfg.Node, n.xpriv, n.edpriv, n.frase, c)
}

// segellaPerTots seals blocks for every known personal node (so that any of
// them can read a delta or a freeze order) and signs them as this node.
func (n *node) segellaPerTots(blocs map[string][]byte) ([]byte, error) {
	c, err := n.confia()
	if err != nil {
		return nil, err
	}
	ids := slices.Sorted(maps.Keys(c))
	if len(ids) > maxParella {
		ids = ids[:maxParella]
	}
	f, err := ninex.NewNode(blocs, c[ids[0]].X25519, rand.Reader)
	if err != nil {
		return nil, err
	}
	for _, id := range ids[1:] {
		if err := f.AddNode(c[id].X25519, rand.Reader); err != nil {
			return nil, err
		}
	}
	if n.frase != "" {
		if err := f.AddFrase(n.frase, rand.Reader); err != nil {
			return nil, ErrFrase
		}
	}
	raw, err := f.Seal(rand.Reader)
	if err != nil {
		return nil, err
	}
	return ninex.Sign(raw, n.edpriv)
}

// verificaIObre finds which known personal node signed raw, verifies the
// signature BEFORE decrypting, and opens it with this node's X25519 key.
// It returns the sender id and the blocks.
func (n *node) verificaIObre(ctx context.Context, emp *ninex.EmpaquetadorBrots, raw []byte) (string, map[string][]byte, error) {
	c, err := n.confia()
	if err != nil {
		return "", nil, err
	}
	for _, id := range slices.Sorted(maps.Keys(c)) {
		if len(c[id].Ed25519) == 0 {
			continue
		}
		if err := emp.Verifica(ctx, raw, id); err != nil {
			continue
		}
		blocs, err := emp.Obre(ctx, raw, n.cfg.Node)
		if err != nil {
			return id, nil, err
		}
		return id, blocs, nil
	}
	return "", nil, ninex.ErrSignature
}

func sumaOrdre(raw []byte) string {
	s := sha256.Sum256(raw)
	return hex.EncodeToString(s[:])
}

// segelladorEstat seals and opens per-node colony state files as signed .9x
// containers for every known personal node.
type segelladorEstat struct {
	n   *node
	emp *ninex.EmpaquetadorBrots
}

func (s segelladorEstat) Segella(_ context.Context, raw []byte) ([]byte, error) {
	return s.n.segellaPerTots(map[string][]byte{blocEstat: raw})
}

func (s segelladorEstat) Obre(ctx context.Context, raw []byte) (string, []byte, error) {
	remitent, blocs, err := s.n.verificaIObre(ctx, s.emp, raw)
	if err != nil {
		return "", nil, err
	}
	pla, ok := blocs[blocEstat]
	if !ok || len(blocs) != 1 {
		return "", nil, bustia.ErrEstatNoValid
	}
	return remitent, pla, nil
}

// obreBustia opens the mailbox and loads (or creates) the colony state,
// making sure this node and its paired nodes are registered destinations.
func (n *node) obreBustia(ctx context.Context, dir string) (*bustia.Bustia, *perimetre.EstatColonia, error) {
	if dir == "" {
		return nil, nil, errors.New("xen-node: cal --bustia")
	}
	emp, err := n.empaquetador()
	if err != nil {
		return nil, nil, err
	}
	b, err := bustia.Obre(dir, bustia.AmbNode(n.cfg.Node), bustia.AmbSegellador(segelladorEstat{n: n, emp: emp}))
	if err != nil {
		return nil, nil, err
	}
	e, err := b.Carrega(ctx, n.cfg.Propietari)
	if errors.Is(err, bustia.ErrNoTrobat) {
		e, err = perimetre.NouEstat(n.cfg.Propietari, perimetre.PressupostDefecte())
	}
	if err != nil {
		_ = b.Tanca()
		return nil, nil, err
	}
	if e.Perimetre.Propietari != n.cfg.Propietari {
		_ = b.Tanca()
		return nil, nil, ErrPropietariDifer
	}
	if n.registraDestins(e) {
		if err := b.Desa(ctx, e); err != nil {
			_ = b.Tanca()
			return nil, nil, err
		}
	}
	return b, e, nil
}

// registraDestins adds this node and the paired nodes to the perimeter if
// they are not there yet. It never re-authorizes a destination the owner
// has changed.
func (n *node) registraDestins(e *perimetre.EstatColonia) bool {
	te := func(id string) bool {
		for _, d := range e.Perimetre.Destins {
			if d.ID == id {
				return true
			}
		}
		return false
	}
	canvi := false
	afegeix := func(id, classe string) {
		if te(id) {
			return
		}
		c, ok := classePerimetre(classe)
		if !ok {
			c, _ = classePerimetre(classeDefecte(id))
		}
		if err := e.AfegeixDesti(perimetre.Desti{ID: id, Classe: c, Propietari: n.cfg.Propietari, Autoritzat: true, AfegitDia: dia(n.ara())}); err == nil {
			canvi = true
		}
	}
	afegeix(n.cfg.Node, n.cfg.Classe)
	for _, id := range slices.Sorted(maps.Keys(n.cfg.Parells)) {
		afegeix(id, n.cfg.Parells[id].Classe)
	}
	return canvi
}

// aparella registers a peer's public keys, and authorizes it in the colony
// when a mailbox is given.
func (n *node) aparella(ctx context.Context, id, x, ed, classe, dirBustia string) error {
	id, err := normalitzaNode(id)
	if err != nil {
		return err
	}
	if id == n.cfg.Node {
		return ErrNodeNoValid
	}
	xb, err := decodeKey(x, ninex.NodeKeyLen)
	if err != nil {
		return err
	}
	eb, err := decodeKey(ed, ninex.SignerKeyLen)
	if err != nil {
		return err
	}
	if classe == "" {
		classe = classeDefecte(id)
	}
	cp, ok := classePerimetre(classe)
	if !ok {
		return ErrClasseNoValida
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	raw, err := llegeixPrivat(n.casa, fitxerNode)
	if err != nil {
		return err
	}
	var cfg config
	if err := descodificaEstricte(raw, &cfg); err != nil {
		return ErrCasaNoValida
	}
	if cfg.Parells == nil {
		cfg.Parells = map[string]parell{}
	}
	cfg.Parells[id] = parell{X25519: base64.StdEncoding.EncodeToString(xb), Ed25519: base64.StdEncoding.EncodeToString(eb), Classe: classe}
	if err := desaJSON(n.casa, fitxerNode, cfg); err != nil {
		return err
	}
	n.cfg = cfg
	if dirBustia == "" {
		return nil
	}
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return err
	}
	defer b.Tanca()
	if err := e.AfegeixDesti(perimetre.Desti{ID: id, Classe: cp, Propietari: n.cfg.Propietari, Autoritzat: true, AfegitDia: dia(n.ara())}); err != nil {
		return err
	}
	return b.Desa(ctx, e)
}
