//go:build !js

package main

// Replicació local-first entre dispositius autoritzats (v0.04.7).
// El propietari tria una carpeta de sincronització (iCloud Drive, OneDrive,
// Dropbox, Syncthing, NAS o una carpeta local). Cap SaaS obligatori.
// Només s'importen instantànies de device_id autoritzats amb SHA-256 vàlid.
// Les regles humanes read_only mai no se sobreescriuen en silenci: un
// conflicte es desa com a proposta per a aprovació humana.

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/qtorb/9xadn/adapter/telemetria"
)

const (
	fitxerReplicaCfg   = "replica-config.json"
	fitxerReplicaDisp  = "replica-dispositiu.json"
	fitxerReplicaConf  = "replica-conflictes.json"
	fitxerReplicaClau  = "replica-ed25519.clau"
	carpetaReplica     = "9xadn-replica"
	maxReplicaCfg      = 64 << 10
	maxSnapshotReplica = 12 << 20
	pasSyncReplica     = 60 * time.Second
	maxNomDispositiu   = 80
	maxConflictes      = 50
)

type identitatDispositiu struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
}

type dispositiuAutoritzat struct {
	DeviceID    string `json:"device_id"`
	DeviceName  string `json:"device_name,omitempty"`
	ClauPublica string `json:"clau_publica,omitempty"`
	ClauX25519  string `json:"clau_x25519,omitempty"`
	Autoritzat  bool   `json:"autoritzat"`
	AfegitEl    string `json:"afegit_el,omitempty"`
}

type configReplica struct {
	Versio                 int                    `json:"versio"`
	Carpeta                string                 `json:"carpeta"`
	DispositiusAutoritzats []dispositiuAutoritzat `json:"dispositius_autoritzats"`
	DarreraSync            string                 `json:"darrera_sync,omitempty"`
	DarrerEstat            string                 `json:"darrer_estat,omitempty"`
	Revisio                int                    `json:"revisio"`
	DarreraRevisio         map[string]int         `json:"darrera_revisio,omitempty"`
	DarrerConjunt          string                 `json:"darrer_conjunt,omitempty"`
	AvisLegacy             bool                   `json:"avis_legacy,omitempty"`
	AvisReaparellar        bool                   `json:"avis_reaparellar,omitempty"`
}

type instantaniaReplica struct {
	Versio     int             `json:"versio"`
	DeviceID   string          `json:"device_id"`
	DeviceName string          `json:"device_name"`
	Revisio    int             `json:"revisio"`
	CreatEl    string          `json:"creat_el"`
	SHA256     string          `json:"sha256"`
	Signatura  string          `json:"signatura"`
	Payload    json.RawMessage `json:"payload"`
}

type payloadReplica struct {
	Organismes []organismeReplica `json:"organismes"`
}

type organismeReplica struct {
	ID            string           `json:"id"`
	Nom           string           `json:"nom"`
	Missio        string           `json:"missio"`
	Estat         string           `json:"estat"`
	ReglesHumanes []reglaHumana    `json:"regles_humanes"`
	Notes         []entradaMemoria `json:"notes"`
	ActualitzatEl string           `json:"actualitzat_el"`
}

type conflicteReplica struct {
	ID          string `json:"id"`
	OrganismeID string `json:"organisme_id"`
	Mena        string `json:"mena"` // regla | nota
	Clau        string `json:"clau"`
	Local       string `json:"local"`
	Remot       string `json:"remot"`
	DeviceID    string `json:"device_id"`
	CreatEl     string `json:"creat_el"`
}

type fitxerConflictes struct {
	Versio     int                `json:"versio"`
	Conflictes []conflicteReplica `json:"conflictes"`
}

var replicaMu sync.Mutex

func uuidNou() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

func nomDispositiuLocal() string {
	host, _ := os.Hostname()
	host = strings.TrimSpace(host)
	if host == "" {
		host = "device"
	}
	s := host + " · " + runtime.GOOS
	if utf8.RuneCountInString(s) > maxNomDispositiu {
		s = string([]rune(s)[:maxNomDispositiu])
	}
	return s
}

func (n *node) carregaIdentitatDispositiu() (*identitatDispositiu, error) {
	raw, err := llegeixPrivat(n.casa, fitxerReplicaDisp)
	if errors.Is(err, os.ErrNotExist) {
		id, err := uuidNou()
		if err != nil {
			return nil, err
		}
		d := &identitatDispositiu{DeviceID: id, DeviceName: nomDispositiuLocal()}
		if err := desaJSON(n.casa, fitxerReplicaDisp, d); err != nil {
			return nil, err
		}
		return d, nil
	}
	if err != nil {
		return nil, err
	}
	var d identitatDispositiu
	if err := descodificaEstricte(raw, &d); err != nil || d.DeviceID == "" {
		return nil, ErrFitxerNoSegur
	}
	return &d, nil
}

func (n *node) carregaConfigReplica() (*configReplica, error) {
	f := &configReplica{Versio: 1, DispositiusAutoritzats: []dispositiuAutoritzat{}, DarreraRevisio: map[string]int{}}
	raw, err := llegeixPrivat(n.casa, fitxerReplicaCfg)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxReplicaCfg {
		return nil, ErrFitxerNoSegur
	}
	if err := descodificaEstricte(raw, f); err != nil || f.Versio != 1 {
		return nil, ErrFitxerNoSegur
	}
	if f.DispositiusAutoritzats == nil {
		f.DispositiusAutoritzats = []dispositiuAutoritzat{}
	}
	if f.DarreraRevisio == nil {
		f.DarreraRevisio = map[string]int{}
	}
	return f, nil
}

func (n *node) desaConfigReplica(f *configReplica) error {
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if len(raw) > maxReplicaCfg {
		return errOrgMassa
	}
	return escriuPrivat(n.casa, fitxerReplicaCfg, raw)
}

func carpetaSistemaProhibida(p string) bool {
	net := filepath.Clean(p)
	low := strings.ToLower(strings.ReplaceAll(net, `\`, `/`))
	exacts := []string{
		"/", "/etc", "/usr", "/bin", "/sbin", "/lib", "/lib64", "/boot", "/dev",
		"/proc", "/sys", "/root", "/system", "/library", "/private", "/private/etc",
		"/applications", "c:/windows", "c:/program files", "c:/program files (x86)",
		"c:/programdata",
	}
	for _, x := range exacts {
		if low == x || strings.HasPrefix(low, x+"/") {
			return true
		}
	}
	if low == "c:" || low == "c:/" {
		return true
	}
	return false
}

func camiSyncValid(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", errOrgPeticio
	}
	if !filepath.IsAbs(p) {
		return "", errOrgPeticio
	}
	net := filepath.Clean(p)
	if net == string(filepath.Separator) || net == "/" || net == `\` {
		return "", errOrgPeticio
	}
	vol := filepath.VolumeName(net)
	if vol != "" && (net == vol || net == vol+`\` || net == vol+"/") {
		return "", errOrgPeticio
	}
	if strings.Contains(net, "..") {
		return "", errOrgPeticio
	}
	if carpetaSistemaProhibida(net) {
		return "", errOrgPeticio
	}
	fi, err := os.Lstat(net)
	if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return "", errOrgPeticio
	}
	real, err := filepath.EvalSymlinks(net)
	if err != nil {
		return "", errOrgPeticio
	}
	if carpetaSistemaProhibida(real) {
		return "", errOrgPeticio
	}
	return real, nil
}

// camiSegurSota rebutja qualsevol component que sigui un enllaç i exigeix
// que el camí resolt quedi dins de l'arrel resolta.
func camiSegurSota(arrel, cami string, haExistir bool) error {
	rootReal, err := filepath.EvalSymlinks(arrel)
	if err != nil {
		return errOrgPeticio
	}
	net := filepath.Clean(cami)
	if !dinsCarpeta(net, filepath.Clean(arrel)) && !dinsCarpeta(net, rootReal) {
		return errOrgPeticio
	}
	rel, err := filepath.Rel(filepath.Clean(arrel), net)
	if err != nil {
		rel, err = filepath.Rel(rootReal, net)
		if err != nil {
			return errOrgPeticio
		}
	}
	cur := filepath.Clean(arrel)
	if rel != "." {
		for _, part := range strings.Split(rel, string(filepath.Separator)) {
			if part == "" || part == "." {
				continue
			}
			if part == ".." {
				return errOrgPeticio
			}
			cur = filepath.Join(cur, part)
			fi, err := os.Lstat(cur)
			if err != nil {
				if !haExistir && os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if fi.Mode()&os.ModeSymlink != 0 {
				return ErrFitxerNoSegur
			}
		}
	}
	if haExistir {
		real, err := filepath.EvalSymlinks(net)
		if err != nil {
			return err
		}
		if !dinsCarpeta(real, rootReal) {
			return errOrgPeticio
		}
	}
	return nil
}

func (n *node) carregaClauPrivadaReplica() (ed25519.PrivateKey, error) {
	raw, err := llegeixPrivat(n.casa, fitxerReplicaClau)
	if err != nil {
		return nil, err
	}
	b, err := hex.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(b) != ed25519.PrivateKeySize {
		return nil, ErrFitxerNoSegur
	}
	return ed25519.PrivateKey(b), nil
}

func (n *node) asseguraClauPrivadaReplica() (ed25519.PrivateKey, error) {
	priv, err := n.carregaClauPrivadaReplica()
	if err == nil {
		return priv, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	_, priv, err = ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	if err := escriuPrivat(n.casa, fitxerReplicaClau, []byte(hex.EncodeToString(priv)+"\n")); err != nil {
		return nil, err
	}
	return priv, nil
}

func clauPublicaDe(priv ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey))
}

func parseClauPublica(s string) (ed25519.PublicKey, error) {
	s = strings.TrimSpace(s)
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != ed25519.PublicKeySize {
		b, err = hex.DecodeString(s)
		if err != nil || len(b) != ed25519.PublicKeySize {
			return nil, errOrgPeticio
		}
	}
	return ed25519.PublicKey(b), nil
}

func missatgeSignatura(deviceID string, revisio int, creatEl string, payload []byte) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%d\n%s\n", deviceID, revisio, creatEl)
	b.Write(payload)
	return []byte(b.String())
}

func signaInstantania(priv ed25519.PrivateKey, deviceID string, revisio int, creatEl string, payload []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(priv, missatgeSignatura(deviceID, revisio, creatEl, payload)))
}

func verificaSignatura(pub ed25519.PublicKey, deviceID string, revisio int, creatEl string, payload []byte, sigB64 string) bool {
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(pub, missatgeSignatura(deviceID, revisio, creatEl, payload), sig)
}

func (n *node) clauPublicaAutoritzada(cfg *configReplica, deviceID string) (ed25519.PublicKey, bool) {
	for _, d := range cfg.DispositiusAutoritzats {
		if d.DeviceID == deviceID && d.Autoritzat && d.ClauPublica != "" {
			pub, err := parseClauPublica(d.ClauPublica)
			if err != nil {
				return nil, false
			}
			return pub, true
		}
	}
	return nil, false
}

func (n *node) destinatarisXifrats(cfg *configReplica, joID string, joX *ecdh.PrivateKey) ([]destinatariXifrat, bool) {
	out := []destinatariXifrat{{DeviceID: joID, Pub: joX.PublicKey().Bytes()}}
	falta := false
	for _, d := range cfg.DispositiusAutoritzats {
		if !d.Autoritzat || d.DeviceID == joID {
			continue
		}
		if d.ClauX25519 == "" {
			falta = true
			continue
		}
		pub, err := parseClauPublicaX(d.ClauX25519)
		if err != nil {
			falta = true
			continue
		}
		out = append(out, destinatariXifrat{DeviceID: d.DeviceID, Pub: pub})
	}
	return destinatarisOrdenats(out), falta
}

func conjuntDestinataris(dests []destinatariXifrat) string {
	var b strings.Builder
	for _, d := range dests {
		b.WriteString(d.DeviceID)
		b.WriteByte(':')
		b.WriteString(base64.StdEncoding.EncodeToString(d.Pub))
		b.WriteByte('\n')
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func esborraSegur(cami string) error {
	fi, err := os.Lstat(cami)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !fi.Mode().IsRegular() || fi.Mode()&os.ModeSymlink != 0 {
		return ErrFitxerNoSegur
	}
	f, err := os.OpenFile(cami, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	n := fi.Size()
	if n > 0 {
		buf := make([]byte, n)
		if _, err := rand.Read(buf); err != nil {
			_ = f.Close()
			return err
		}
		if _, err := f.Write(buf); err != nil {
			_ = f.Close()
			return err
		}
		_ = f.Sync()
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Remove(cami)
}

func escriuAtomicPrivat(cami string, data []byte) error {
	dir := filepath.Dir(cami)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var r [8]byte
	if _, err := rand.Read(r[:]); err != nil {
		return err
	}
	tmp := filepath.Join(dir, ".tmp-"+hex.EncodeToString(r[:]))
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmp)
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
	if err := os.Rename(tmp, cami); err != nil {
		return err
	}
	ok = true
	_ = os.Chmod(cami, 0o600)
	_ = os.Chmod(dir, 0o700)
	return restringeixPrivatACL(cami, false)
}

func hashPayload(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (n *node) recullPayloadReplica() (*payloadReplica, error) {
	if _, err := os.Lstat(filepath.Join(n.casa, fitxerOrganismes)); os.IsNotExist(err) {
		if deixa, err := n.pany(); err == nil {
			if reg, err := n.carregaOrganismes(); err == nil {
				_ = n.desaOrganismes(reg)
			}
			deixa()
		}
	}
	reg, err := n.carregaOrganismes()
	if err != nil {
		return nil, err
	}
	out := &payloadReplica{}
	for _, o := range reg.Organismes {
		item := organismeReplica{
			ID: o.ID, Nom: o.Nom, Missio: o.Missio, Estat: o.Estat,
			ReglesHumanes: append([]reglaHumana{}, o.ReglesHumanes...),
			ActualitzatEl: o.ActualitzatEl,
		}
		p := &portaMCP{n: n, ambit: o.ID}
		if m, err := p.carregaMemoria(); err == nil {
			for _, e := range m.Entrades {
				if esNotaDefensa(e.Clau, e.Valor) {
					continue
				}
				item.Notes = append(item.Notes, e)
			}
			sort.Slice(item.Notes, func(i, j int) bool { return item.Notes[i].Clau < item.Notes[j].Clau })
		}
		out.Organismes = append(out.Organismes, item)
	}
	return out, nil
}

func (n *node) escriuInstantaniaReplica() error {
	_, err := n.escriuInstantaniaSiCal()
	return err
}

func (n *node) escriuInstantaniaSiCal() (bool, error) {
	cfg, err := n.carregaConfigReplica()
	if err != nil {
		return false, err
	}
	if cfg.Carpeta == "" {
		return false, errOrgPeticio
	}
	arrel, err := camiSyncValid(cfg.Carpeta)
	if err != nil {
		return false, err
	}
	id, err := n.carregaIdentitatDispositiu()
	if err != nil {
		return false, err
	}
	payload, err := n.recullPayloadReplica()
	if err != nil {
		return false, err
	}
	rawPay, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}
	can, err := jsonCanonic(rawPay)
	if err != nil {
		can = rawPay
	}
	priv, err := n.asseguraClauPrivadaReplica()
	if err != nil {
		return false, err
	}
	privX, err := n.asseguraClauXReplica()
	if err != nil {
		return false, err
	}
	hash := hashPayload(can)
	dests, faltaX := n.destinatarisXifrats(cfg, id.DeviceID, privX)
	cfg.AvisReaparellar = faltaX
	conjunt := conjuntDestinataris(dests)
	destiPrev := filepath.Join(arrel, carpetaReplica, id.DeviceID, "snapshot.json")
	if id.DeviceID != "" {
		if prev, err := n.llegeixInstantaniaPropia(destiPrev, arrel, priv.Public().(ed25519.PublicKey), privX, id.DeviceID); err == nil && prev != nil && prev.SHA256 == hash && cfg.DarrerConjunt == conjunt {
			return false, n.desaConfigReplica(cfg)
		}
	}
	cfg.Revisio++
	creat := n.ara().UTC().Format(time.RFC3339)
	snap, err := xifraInstantania(priv, id.DeviceID, id.DeviceName, cfg.Revisio, creat, can, dests)
	if err != nil {
		return false, err
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return false, err
	}
	base := filepath.Join(arrel, carpetaReplica)
	if err := camiSegurSota(arrel, base, false); err != nil {
		return false, err
	}
	if err := os.MkdirAll(base, 0o700); err != nil {
		return false, err
	}
	if err := camiSegurSota(arrel, base, true); err != nil {
		return false, err
	}
	dir := filepath.Join(base, id.DeviceID)
	if err := camiSegurSota(arrel, dir, false); err != nil {
		return false, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, err
	}
	if err := camiSegurSota(arrel, dir, true); err != nil {
		return false, err
	}
	desti := filepath.Join(dir, "snapshot.json")
	if err := camiSegurSota(arrel, desti, false); err != nil {
		return false, err
	}
	if err := n.substitueixInstantania(desti, append(raw, '\n')); err != nil {
		return false, err
	}
	cfg.DarrerConjunt = conjunt
	if err := n.desaConfigReplica(cfg); err != nil {
		return false, err
	}
	return true, nil
}

func (n *node) substitueixInstantania(desti string, data []byte) error {
	if fi, err := os.Lstat(desti); err == nil && fi.Mode().IsRegular() && fi.Mode()&os.ModeSymlink == 0 && fi.Size() <= maxSnapshotReplica {
		if raw, err := os.ReadFile(desti); err == nil {
			if versio, _, err := llegeixCapcaleraInstantania(raw); err == nil && versio == 1 {
				if err := esborraSegur(desti); err != nil {
					return err
				}
			}
		}
	}
	return escriuAtomicPrivat(desti, data)
}

func (n *node) llegeixInstantaniaPropia(cami, arrel string, pub ed25519.PublicKey, privX *ecdh.PrivateKey, joID string) (*instantaniaReplica, error) {
	return n.llegeixInstantaniaXifrada(cami, arrel, pub, privX, joID, "")
}

func (n *node) llegeixInstantaniaXifrada(cami, arrel string, pub ed25519.PublicKey, privX *ecdh.PrivateKey, joID, esperaID string) (*instantaniaReplica, error) {
	if err := camiSegurSota(arrel, cami, true); err != nil {
		return nil, err
	}
	fi, err := os.Lstat(cami)
	if err != nil || !fi.Mode().IsRegular() || fi.Mode()&os.ModeSymlink != 0 {
		return nil, ErrFitxerNoSegur
	}
	if fi.Size() > maxSnapshotReplica {
		return nil, ErrFitxerNoSegur
	}
	raw, err := os.ReadFile(cami)
	if err != nil {
		return nil, err
	}
	versio, format, err := llegeixCapcaleraInstantania(raw)
	if err != nil {
		return nil, err
	}
	if versio == 1 {
		return nil, errLegacyClar
	}
	if versio != versioInstantaniaX || format != formatReplicaX {
		return nil, errReplicaXifrada
	}
	var snap instantaniaXifrada
	if err := descodificaEstricte(raw, &snap); err != nil {
		return nil, err
	}
	if snap.DeviceID == "" || snap.Signatura == "" {
		return nil, ErrFitxerNoSegur
	}
	if esperaID != "" && snap.DeviceID != esperaID {
		return nil, errors.New("device_id")
	}
	// Cifrar y después firmar: la firma cubre el sobre cifrado.
	if !verificaSignaturaX(pub, &snap) {
		return nil, errors.New("signatura")
	}
	return desxifraInstantania(privX, joID, &snap)
}

func instantaniaLegacySignada(cami, arrel string, pub ed25519.PublicKey, esperaID string) bool {
	if err := camiSegurSota(arrel, cami, true); err != nil {
		return false
	}
	fi, err := os.Lstat(cami)
	if err != nil || !fi.Mode().IsRegular() || fi.Mode()&os.ModeSymlink != 0 || fi.Size() > maxSnapshotReplica {
		return false
	}
	raw, err := os.ReadFile(cami)
	if err != nil {
		return false
	}
	var snap instantaniaReplica
	if err := json.Unmarshal(raw, &snap); err != nil {
		return false
	}
	if snap.Versio != 1 || snap.DeviceID != esperaID || snap.SHA256 == "" || snap.Signatura == "" {
		return false
	}
	can, err := jsonCanonic(snap.Payload)
	if err != nil {
		can = snap.Payload
	}
	if !verificaSignatura(pub, snap.DeviceID, snap.Revisio, snap.CreatEl, can, snap.Signatura) {
		return false
	}
	return hashPayload(can) == snap.SHA256
}

func (n *node) dispositiuAutoritzat(cfg *configReplica, id string) bool {
	for _, d := range cfg.DispositiusAutoritzats {
		if d.DeviceID == id && d.Autoritzat {
			return true
		}
	}
	return false
}

func (n *node) carregaConflictes() *fitxerConflictes {
	f := &fitxerConflictes{Versio: 1, Conflictes: []conflicteReplica{}}
	raw, err := llegeixPrivat(n.casa, fitxerReplicaConf)
	if err != nil {
		return f
	}
	_ = descodificaEstricte(raw, f)
	if f.Conflictes == nil {
		f.Conflictes = []conflicteReplica{}
	}
	return f
}

func (n *node) desaConflictes(f *fitxerConflictes) {
	if len(f.Conflictes) > maxConflictes {
		f.Conflictes = f.Conflictes[len(f.Conflictes)-maxConflictes:]
	}
	_ = desaJSON(n.casa, fitxerReplicaConf, f)
}

func (n *node) afegeixConflicte(c conflicteReplica) {
	f := n.carregaConflictes()
	for _, prev := range f.Conflictes {
		if prev.OrganismeID == c.OrganismeID && prev.Mena == c.Mena && prev.Clau == c.Clau &&
			prev.Local == c.Local && prev.Remot == c.Remot && prev.DeviceID == c.DeviceID {
			return
		}
	}
	c.ID = "c" + n.ara().UTC().Format("20060102150405") + fmt.Sprintf("%d", len(f.Conflictes)+1)
	c.CreatEl = n.ara().UTC().Format(time.RFC3339)
	f.Conflictes = append(f.Conflictes, c)
	n.desaConflictes(f)
}

func notaReplicaValida(rn entradaMemoria) bool {
	clau := strings.TrimSpace(rn.Clau)
	if strings.ContainsAny(clau, "\n\r") {
		return false
	}
	if !textValid(clau, maxClauMemoria, false) || !textValid(rn.Valor, maxValorMemoria, true) {
		return false
	}
	if teSecret(clau, rn.Valor) {
		return false
	}
	return true
}

func notaReplicaNeta(rn entradaMemoria, deviceID string, araStr string) entradaMemoria {
	sum := sha256.Sum256([]byte(rn.Valor))
	return entradaMemoria{
		Clau: strings.TrimSpace(rn.Clau), Valor: rn.Valor,
		Autor: "replica", NodeOrigen: deviceID, Actualitzat: araStr,
		Versio: 1, SHA256: hex.EncodeToString(sum[:]),
		NomesLectura: false, Projecte: rn.Projecte, Tier: rn.Tier,
	}
}

func (n *node) fusionaInstantania(snap *instantaniaReplica) error {
	var pay payloadReplica
	if err := json.Unmarshal(snap.Payload, &pay); err != nil {
		return err
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return err
	}
	canvi := false
	for _, rem := range pay.Organismes {
		if !slugOrganismeValid(rem.ID) {
			continue
		}
		loc := trobaOrganisme(reg, rem.ID)
		if loc == nil {
			continue // no crear organismes nous des d'una rèplica
		}
		if aturatOrg(*loc) {
			continue
		}
		// Regles humanes: mai sobreescriure en silenci.
		for _, rr := range rem.ReglesHumanes {
			trobada := false
			for i, lr := range loc.ReglesHumanes {
				if lr.ID != rr.ID {
					continue
				}
				trobada = true
				if lr.Regla != rr.Regla || lr.Titol != rr.Titol || lr.Excepcio != rr.Excepcio {
					n.afegeixConflicte(conflicteReplica{
						OrganismeID: loc.ID, Mena: "regla", Clau: lr.ID,
						Local: lr.Regla, Remot: rr.Regla, DeviceID: snap.DeviceID,
					})
				}
				_ = i
				break
			}
			if !trobada && reglaValida(rr) && len(loc.ReglesHumanes) < maxReglesHumanes {
				n.afegeixConflicte(conflicteReplica{
					OrganismeID: loc.ID, Mena: "regla", Clau: rr.ID,
					Local: "", Remot: rr.Regla, DeviceID: snap.DeviceID,
				})
			}
		}
		p := &portaMCP{n: n, ambit: loc.ID}
		mem, err := p.carregaMemoria()
		if err != nil {
			continue
		}
		memCanvi := false
		araStr := n.ara().UTC().Format(time.RFC3339)
		for _, rn := range rem.Notes {
			if !notaReplicaValida(rn) {
				continue
			}
			clau := strings.TrimSpace(rn.Clau)
			prev, ok := mem.Entrades[clau]
			if !ok {
				if rn.NomesLectura || rn.Autor == autorHuma {
					n.afegeixConflicte(conflicteReplica{
						OrganismeID: loc.ID, Mena: "nota", Clau: clau,
						Local: "", Remot: rn.Valor, DeviceID: snap.DeviceID,
					})
					continue
				}
				if len(mem.Entrades) >= maxEntradesMem {
					continue
				}
				mem.Entrades[clau] = notaReplicaNeta(rn, snap.DeviceID, araStr)
				memCanvi = true
				continue
			}
			if prev.Valor == rn.Valor {
				continue
			}
			n.afegeixConflicte(conflicteReplica{
				OrganismeID: loc.ID, Mena: "nota", Clau: clau,
				Local: prev.Valor, Remot: rn.Valor, DeviceID: snap.DeviceID,
			})
		}
		if memCanvi {
			if err := desaJSON(n.casa, fitxerMemoriaDe(loc.ID, "memoria"), mem); err == nil {
				n.marcaImportacioMemoria(loc.ID)
			}
		}
		_ = canvi
	}
	return nil
}

func (n *node) importaRepliquesAutoritzades() (int, error) {
	cfg, err := n.carregaConfigReplica()
	if err != nil {
		return 0, err
	}
	if cfg.Carpeta == "" {
		return 0, nil
	}
	arrel, err := camiSyncValid(cfg.Carpeta)
	if err != nil {
		return 0, err
	}
	jo, err := n.carregaIdentitatDispositiu()
	if err != nil {
		return 0, err
	}
	privX, err := n.asseguraClauXReplica()
	if err != nil {
		return 0, err
	}
	cfg.AvisLegacy = false
	base := filepath.Join(arrel, carpetaReplica)
	if err := camiSegurSota(arrel, base, true); err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	ents, err := os.ReadDir(base)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	importades := 0
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		dev := e.Name()
		if dev == jo.DeviceID {
			continue
		}
		pub, ok := n.clauPublicaAutoritzada(cfg, dev)
		if !ok {
			n.anotaDecisio(decisioHarness{Agent: "xen-node", Eina: "replica", Resultat: resDenegat, Regla: "dispositiu_no_autoritzat", Detall: "device ignored"}, true)
			continue
		}
		dirDev := filepath.Join(base, dev)
		if err := camiSegurSota(arrel, dirDev, true); err != nil {
			n.anotaDecisio(decisioHarness{Agent: "xen-node", Eina: "replica", Resultat: resDenegat, Regla: "cami", Detall: "snapshot rejected"}, true)
			continue
		}
		cami := filepath.Join(dirDev, "snapshot.json")
		snap, err := n.llegeixInstantaniaXifrada(cami, arrel, pub, privX, jo.DeviceID, dev)
		if err != nil {
			if errors.Is(err, errLegacyClar) {
				if instantaniaLegacySignada(cami, arrel, pub, dev) {
					cfg.AvisLegacy = true
					n.anotaDecisio(decisioHarness{Agent: "xen-node", Eina: "replica", Resultat: resDenegat, Regla: "legacy_clar", Detall: "snapshot rejected"}, true)
				} else {
					n.anotaDecisio(decisioHarness{Agent: "xen-node", Eina: "replica", Resultat: resDenegat, Regla: "signatura", Detall: "snapshot rejected"}, true)
				}
				continue
			}
			regla := "signatura"
			if cfg.DarreraRevisio[dev] > 0 && errors.Is(err, errReplicaXifrada) {
				regla = "xifrat"
			}
			n.anotaDecisio(decisioHarness{Agent: "xen-node", Eina: "replica", Resultat: resDenegat, Regla: regla, Detall: "snapshot rejected"}, true)
			continue
		}
		if snap.DeviceID != dev {
			continue
		}
		if cfg.DarreraRevisio[dev] >= snap.Revisio {
			n.anotaDecisio(decisioHarness{Agent: "xen-node", Eina: "replica", Resultat: resDenegat, Regla: "replay", Detall: "snapshot rejected"}, true)
			continue
		}
		if err := n.fusionaInstantania(snap); err != nil {
			continue
		}
		cfg.DarreraRevisio[dev] = snap.Revisio
		_ = n.desaConfigReplica(cfg)
		importades++
		n.anotaDecisio(decisioHarness{Agent: "xen-node", Eina: "replica", Resultat: resPermes, Regla: reglaOK, Detall: "imported authorized snapshot"}, true)
	}
	_ = n.desaConfigReplica(cfg)
	return importades, nil
}

func (n *node) sincronitzaReplica() (map[string]any, error) {
	return n.sincronitzaReplicaAmb(false)
}

func (n *node) sincronitzaReplicaManual() (map[string]any, error) {
	return n.sincronitzaReplicaAmb(true)
}

func (n *node) telemetriaErrorReplica() {
	n.replicaTelMu.Lock()
	ara := n.ara()
	if !n.replicaErrTel.IsZero() && ara.Sub(n.replicaErrTel) < time.Hour {
		n.replicaTelMu.Unlock()
		return
	}
	n.replicaErrTel = ara
	n.replicaTelMu.Unlock()
	n.registraTelemetria(telemetria.EventReplicationDone, map[string]string{"result": "failed"})
	n.registraTelemetria(telemetria.EventError, map[string]string{"area": "replication", "code": "io_error"})
}

func (n *node) sincronitzaReplicaAmb(manual bool) (map[string]any, error) {
	if n.aturaTotActiu() {
		return nil, errOrgPeticio
	}
	replicaMu.Lock()
	defer replicaMu.Unlock()
	exportat, err := n.escriuInstantaniaSiCal()
	if err != nil {
		cfg, _ := n.carregaConfigReplica()
		if cfg != nil {
			cfg.DarrerEstat = "write_failed"
			cfg.DarreraSync = n.ara().UTC().Format(time.RFC3339)
			_ = n.desaConfigReplica(cfg)
		}
		if manual {
			n.registraTelemetria(telemetria.EventReplicationDone, map[string]string{"result": "failed"})
			n.registraTelemetria(telemetria.EventError, map[string]string{"area": "replication", "code": "io_error"})
		} else {
			n.telemetriaErrorReplica()
		}
		return nil, err
	}
	imp, err := n.importaRepliquesAutoritzades()
	cfg, _ := n.carregaConfigReplica()
	if cfg != nil {
		cfg.DarreraSync = n.ara().UTC().Format(time.RFC3339)
		if err != nil {
			cfg.DarrerEstat = "import_failed"
		} else {
			cfg.DarrerEstat = fmt.Sprintf("ok imported=%d", imp)
		}
		_ = n.desaConfigReplica(cfg)
	}
	if err != nil {
		if manual {
			n.registraTelemetria(telemetria.EventReplicationDone, map[string]string{"result": "failed"})
			n.registraTelemetria(telemetria.EventError, map[string]string{"area": "replication", "code": "io_error"})
		} else {
			n.telemetriaErrorReplica()
		}
		return nil, err
	}
	if manual || exportat || imp > 0 {
		n.registraTelemetria(telemetria.EventReplicationDone, map[string]string{"result": "ok"})
	}
	return n.vistaReplica()
}

func (n *node) vistaReplica() (map[string]any, error) {
	id, err := n.carregaIdentitatDispositiu()
	if err != nil {
		return nil, err
	}
	priv, err := n.asseguraClauPrivadaReplica()
	if err != nil {
		return nil, err
	}
	privX, err := n.asseguraClauXReplica()
	if err != nil {
		return nil, err
	}
	pub := clauPublicaDe(priv)
	pubX := clauPublicaXDe(privX)
	xRaw, err := parseClauPublicaX(pubX)
	if err != nil {
		return nil, err
	}
	lligam := signaLligamParell(priv, id.DeviceID, xRaw)
	cfg, err := n.carregaConfigReplica()
	if err != nil {
		return nil, err
	}
	conf := n.carregaConflictes()
	return map[string]any{
		"device_id": id.DeviceID, "device_name": id.DeviceName,
		"clau_publica": pub, "clau_x25519": pubX,
		"parell":  textParellDispositiuX(id.DeviceID, pub, pubX, lligam),
		"carpeta": cfg.Carpeta, "dispositius": cfg.DispositiusAutoritzats,
		"darrera_sync": cfg.DarreraSync, "darrer_estat": cfg.DarrerEstat,
		"revisio": cfg.Revisio, "conflictes": conf.Conflictes,
		"avis_legacy": cfg.AvisLegacy, "avis_reaparellar": cfg.AvisReaparellar,
		"xifrat": true,
	}, nil
}

func (n *node) configuraCarpetaReplica(cami string) error {
	replicaMu.Lock()
	defer replicaMu.Unlock()
	if strings.TrimSpace(cami) == "" {
		cfg, err := n.carregaConfigReplica()
		if err != nil {
			return err
		}
		cfg.Carpeta = ""
		return n.desaConfigReplica(cfg)
	}
	net, err := camiSyncValid(cami)
	if err != nil {
		return err
	}
	cfg, err := n.carregaConfigReplica()
	if err != nil {
		return err
	}
	cfg.Carpeta = net
	priv, err := n.asseguraClauPrivadaReplica()
	if err != nil {
		return err
	}
	privX, err := n.asseguraClauXReplica()
	if err != nil {
		return err
	}
	id, err := n.carregaIdentitatDispositiu()
	if err != nil {
		return err
	}
	pub := clauPublicaDe(priv)
	pubX := clauPublicaXDe(privX)
	trobat := false
	for i, d := range cfg.DispositiusAutoritzats {
		if d.DeviceID == id.DeviceID {
			cfg.DispositiusAutoritzats[i].Autoritzat = true
			cfg.DispositiusAutoritzats[i].DeviceName = id.DeviceName
			cfg.DispositiusAutoritzats[i].ClauPublica = pub
			cfg.DispositiusAutoritzats[i].ClauX25519 = pubX
			trobat = true
		}
	}
	if !trobat {
		cfg.DispositiusAutoritzats = append(cfg.DispositiusAutoritzats, dispositiuAutoritzat{
			DeviceID: id.DeviceID, DeviceName: id.DeviceName, ClauPublica: pub, ClauX25519: pubX, Autoritzat: true, AfegitEl: n.ara().UTC().Format(time.RFC3339),
		})
	}
	n.anotaDecisio(decisioHarness{Agent: "huma", Eina: "replica", Resultat: resPermes, Regla: reglaOK, Detall: "sync folder set"}, true)
	return n.desaConfigReplica(cfg)
}

func deviceIDReplicaValid(id string) bool {
	if id == "" || len(id) > 64 || strings.Contains(id, "..") {
		return false
	}
	for _, r := range id {
		if r <= 0x20 || r == 0x7f || r == '/' || r == '\\' {
			return false
		}
	}
	return true
}

func (n *node) autoritzaDispositiu(deviceID, nom, clauPublica, clauX25519, lligam string, autoritza bool) error {
	deviceID = strings.TrimSpace(deviceID)
	if !deviceIDReplicaValid(deviceID) {
		return errOrgPeticio
	}
	replicaMu.Lock()
	defer replicaMu.Unlock()
	if autoritza {
		pub, err := parseClauPublica(clauPublica)
		if err != nil {
			return errOrgPeticio
		}
		xPub, err := parseClauPublicaX(clauX25519)
		if err != nil {
			return errOrgPeticio
		}
		if lligam != "" && !verificaLligamParell(pub, deviceID, xPub, lligam) {
			return errOrgPeticio
		}
		if lligam == "" {
			return errOrgPeticio
		}
	}
	cfg, err := n.carregaConfigReplica()
	if err != nil {
		return err
	}
	araStr := n.ara().UTC().Format(time.RFC3339)
	trobat := false
	for i, d := range cfg.DispositiusAutoritzats {
		if d.DeviceID == deviceID {
			cfg.DispositiusAutoritzats[i].Autoritzat = autoritza
			if nom != "" {
				cfg.DispositiusAutoritzats[i].DeviceName = retalla(nom, maxNomDispositiu)
			}
			if clauPublica != "" {
				cfg.DispositiusAutoritzats[i].ClauPublica = strings.TrimSpace(clauPublica)
			}
			if autoritza {
				cfg.DispositiusAutoritzats[i].ClauX25519 = strings.TrimSpace(clauX25519)
			} else {
				cfg.DispositiusAutoritzats[i].ClauX25519 = ""
			}
			trobat = true
		}
	}
	if !trobat {
		d := dispositiuAutoritzat{
			DeviceID: deviceID, DeviceName: retalla(nom, maxNomDispositiu), ClauPublica: strings.TrimSpace(clauPublica), Autoritzat: autoritza, AfegitEl: araStr,
		}
		if autoritza {
			d.ClauX25519 = strings.TrimSpace(clauX25519)
		}
		cfg.DispositiusAutoritzats = append(cfg.DispositiusAutoritzats, d)
	}
	regla := "dispositiu_autoritzat"
	if !autoritza {
		regla = "dispositiu_revocat"
	}
	n.anotaDecisio(decisioHarness{Agent: "huma", Eina: "replica", Resultat: resPermes, Regla: regla, Detall: deviceID}, true)
	if err := n.desaConfigReplica(cfg); err != nil {
		return err
	}
	if cfg.Carpeta != "" {
		_, _ = n.escriuInstantaniaSiCal()
	}
	return nil
}

func (n *node) bucleReplica(ctxDone <-chan struct{}) {
	t := time.NewTicker(pasSyncReplica)
	defer t.Stop()
	for {
		select {
		case <-ctxDone:
			return
		case <-t.C:
			if n.aturaTotActiu() {
				continue
			}
			cfg, err := n.carregaConfigReplica()
			if err != nil || cfg.Carpeta == "" {
				continue
			}
			_, _ = n.sincronitzaReplica()
		}
	}
}

func (n *node) llistaDispositiusVistos() []dispositiuAutoritzat {
	cfg, err := n.carregaConfigReplica()
	if err != nil || cfg.Carpeta == "" {
		return nil
	}
	arrel, err := camiSyncValid(cfg.Carpeta)
	if err != nil {
		return nil
	}
	base := filepath.Join(arrel, carpetaReplica)
	if err := camiSegurSota(arrel, base, true); err != nil {
		return nil
	}
	ents, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	// v0.06.5: aquest ordinador es desa com a autoritzat quan es tria la
	// carpeta, però no és «un altre dispositiu»: no surt a la llista. Cada
	// identificador hi surt un sol cop.
	jo := ""
	if id, err := n.carregaIdentitatDispositiu(); err == nil && id != nil {
		jo = id.DeviceID
	}
	vist := map[string]dispositiuAutoritzat{}
	propis := map[string]bool{}
	if jo != "" {
		propis[jo] = true
	}
	for _, d := range cfg.DispositiusAutoritzats {
		if propis[d.DeviceID] {
			continue
		}
		if _, ok := vist[d.DeviceID]; ok {
			continue
		}
		vist[d.DeviceID] = d
	}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		id := e.Name()
		if propis[id] {
			continue
		}
		if _, ok := vist[id]; ok {
			continue
		}
		dirDev := filepath.Join(base, id)
		if err := camiSegurSota(arrel, dirDev, true); err != nil {
			continue
		}
		// El nom del dispositiu viatja xifrat: no es llegeix del fitxer de sync.
		vist[id] = dispositiuAutoritzat{DeviceID: id, DeviceName: id, Autoritzat: false}
	}
	out := make([]dispositiuAutoritzat, 0, len(vist))
	for _, d := range vist {
		out = append(out, d)
	}
	return out
}

func (n *node) resolConflicteReplica(id, decisio string) error {
	id = strings.TrimSpace(id)
	if id == "" || (decisio != "local" && decisio != "replica") {
		return errOrgPeticio
	}
	f := n.carregaConflictes()
	idx := -1
	var c conflicteReplica
	for i, x := range f.Conflictes {
		if x.ID == id {
			idx, c = i, x
			break
		}
	}
	if idx < 0 {
		return errOrgNoHi
	}
	if decisio == "replica" {
		if err := n.aplicaConflicteReplica(c); err != nil {
			return err
		}
	}
	f.Conflictes = append(f.Conflictes[:idx], f.Conflictes[idx+1:]...)
	n.desaConflictes(f)
	n.anotaDecisio(decisioHarness{OrganismeID: c.OrganismeID, Agent: "huma", Eina: "replica", Resultat: resPermes, Regla: "conflicte_" + decisio, Detall: c.Clau}, true)
	return nil
}

func (n *node) aplicaConflicteReplica(c conflicteReplica) error {
	if !slugOrganismeValid(c.OrganismeID) {
		return errOrgPeticio
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	reg, err := n.carregaOrganismes()
	if err != nil {
		return err
	}
	loc := trobaOrganisme(reg, c.OrganismeID)
	if loc == nil {
		return errOrgNoHi
	}
	switch c.Mena {
	case "regla":
		if !textOrganismeValid(c.Remot, maxTextRegla, false) || teSecretOrganisme(c.Remot) {
			return errOrgPeticio
		}
		trobada := false
		for i, r := range loc.ReglesHumanes {
			if r.ID == c.Clau {
				loc.ReglesHumanes[i].Regla = c.Remot
				loc.ReglesHumanes[i].ActualitzatEl = n.ara().UTC().Format(time.RFC3339)
				trobada = true
				break
			}
		}
		if !trobada {
			r := reglaHumana{ID: c.Clau, Regla: c.Remot, ActualitzatEl: n.ara().UTC().Format(time.RFC3339)}
			if r.ID == "" {
				r.ID = idReglaNou()
			}
			if !reglaValida(r) || len(loc.ReglesHumanes) >= maxReglesHumanes {
				return errOrgPeticio
			}
			loc.ReglesHumanes = append(loc.ReglesHumanes, r)
		}
		if err := n.desaOrganismes(reg); err != nil {
			return err
		}
		n.marcaImportacioMemoria(loc.ID)
		return nil
	case "nota":
		rn := entradaMemoria{Clau: c.Clau, Valor: c.Remot}
		if !notaReplicaValida(rn) {
			return errOrgPeticio
		}
		p := &portaMCP{n: n, ambit: loc.ID}
		mem, err := p.carregaMemoria()
		if err != nil {
			return err
		}
		if _, ok := mem.Entrades[c.Clau]; !ok && len(mem.Entrades) >= maxEntradesMem {
			return errOrgMassa
		}
		mem.Entrades[c.Clau] = notaReplicaNeta(rn, c.DeviceID, n.ara().UTC().Format(time.RFC3339))
		if err := desaJSON(n.casa, fitxerMemoriaDe(loc.ID, "memoria"), mem); err != nil {
			return err
		}
		n.marcaImportacioMemoria(loc.ID)
		return nil
	}
	return errOrgPeticio
}
