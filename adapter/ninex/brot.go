package ninex

// Empaquetador of brots: implements brot.Empaquetador on 9X02 files with
// node_x25519 slots and a signatura_ed25519 slot (node.go). It lives in this
// adapter so that no adapter imports another one.
//
// A brot leaves sealed for the X25519 public key of its target node (and,
// if the owner wants an emergency way in, for the master passphrase) and
// signed by the Ed25519 key of the node that sends it. On arrival the
// signature of the expected sender is checked BEFORE anything is decrypted,
// and the blocks are read back strictly with brot.DescodificaBlocs.
//
// Errors are fixed sentinels: they never carry key material, a passphrase,
// a node id or any byte of the content.

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"maps"

	"github.com/qtorb/9xadn/brot"
)

// Errors of the brot packer.
var (
	// ErrNodeDesconegut means the packer has no key for that node.
	ErrNodeDesconegut = errors.New("ninex: unknown node")
	// ErrSenseClau means the packer has no private key to open or to sign.
	ErrSenseClau = errors.New("ninex: no private key for this operation")
	// ErrBrot means the blocks are not a valid brot.
	ErrBrot = errors.New("ninex: invalid brot blocks")
)

// NodeConfiant is what a node knows of another personal node: its X25519
// public key (to seal for it) and its Ed25519 public key (to check what it
// sends). Either may be nil if that direction is not used.
type NodeConfiant struct {
	X25519  []byte
	Ed25519 []byte
}

// EmpaquetadorBrots seals, signs, verifies and opens brots for one local node.
// The zero value is not usable: build it with NouEmpaquetadorBrots.
type EmpaquetadorBrots struct {
	local    string
	priv     []byte // X25519 private key of the local node
	signant  []byte // Ed25519 private key of the local node
	frase    string // optional master passphrase, emergency fallback
	confia   map[string]NodeConfiant
	aleatori io.Reader
}

// NouEmpaquetadorBrots builds the packer of the local node. priv is its
// X25519 private key and signant its Ed25519 private key; frase is the
// optional master passphrase used as an emergency slot when sealing ("" for
// none). confia maps the perimeter id of each personal node to its public
// keys.
func NouEmpaquetadorBrots(local string, priv, signant []byte, frase string, confia map[string]NodeConfiant) (*EmpaquetadorBrots, error) {
	if local == "" {
		return nil, ErrNodeDesconegut
	}
	if len(priv) != 0 {
		if _, err := NodePublic(priv); err != nil {
			return nil, ErrNodeKey
		}
	}
	if len(signant) != 0 && len(signant) != SignerKeyLen*2 {
		return nil, ErrSignerKey
	}
	if frase != "" {
		if err := checkPass(frase); err != nil {
			return nil, err
		}
	}
	c := make(map[string]NodeConfiant, len(confia))
	for id, n := range confia {
		c[id] = NodeConfiant{X25519: append([]byte(nil), n.X25519...), Ed25519: append([]byte(nil), n.Ed25519...)}
	}
	return &EmpaquetadorBrots{
		local: local, priv: append([]byte(nil), priv...), signant: append([]byte(nil), signant...),
		frase: frase, confia: c, aleatori: rand.Reader,
	}, nil
}

var _ brot.Empaquetador = (*EmpaquetadorBrots)(nil)

// Segella seals blocks for nodeDesti and signs them as the local node.
func (e *EmpaquetadorBrots) Segella(ctx context.Context, blocs map[string][]byte, nodeDesti string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	n, ok := e.confia[nodeDesti]
	if !ok || len(n.X25519) == 0 {
		return nil, ErrNodeDesconegut
	}
	raw, err := SegellaPerNode(blocs, n.X25519, e.frase, e.aleatori)
	if err != nil {
		return nil, err
	}
	return e.Signa(ctx, raw, e.local)
}

// Signa signs raw with the Ed25519 key of the local node. nodeOrigen must be
// the local node: a node never signs as another one.
func (e *EmpaquetadorBrots) Signa(ctx context.Context, raw []byte, nodeOrigen string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if nodeOrigen != e.local {
		return nil, ErrNodeDesconegut
	}
	if len(e.signant) == 0 {
		return nil, ErrSenseClau
	}
	return Sign(raw, e.signant)
}

// Verifica checks that raw is signed by nodeOrigen, a trusted node.
func (e *EmpaquetadorBrots) Verifica(ctx context.Context, raw []byte, nodeOrigen string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	n, ok := e.confia[nodeOrigen]
	if !ok || len(n.Ed25519) == 0 {
		return ErrNodeDesconegut
	}
	return Verify(raw, n.Ed25519)
}

// Obre opens raw for the local node. The caller must have verified the
// signature first (Verifica, or ObreBrot, which always does).
func (e *EmpaquetadorBrots) Obre(ctx context.Context, raw []byte, nodeLocal string) (map[string][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if nodeLocal != e.local {
		return nil, ErrNodeDesconegut
	}
	if len(e.priv) == 0 {
		return nil, ErrSenseClau
	}
	f, err := OpenNode(raw, e.priv)
	if err != nil {
		return nil, err
	}
	return maps.Clone(f.Blocks), nil
}

// SegellaPerNode seals blocks for the X25519 public key desti, adds the
// master passphrase slot when frase is not "", and returns the unsigned
// 9X02. Sign it before publishing.
func SegellaPerNode(blocs map[string][]byte, desti []byte, frase string, r io.Reader) ([]byte, error) {
	if r == nil {
		r = rand.Reader
	}
	f, err := NewNode(blocs, desti, r)
	if err != nil {
		return nil, err
	}
	if frase != "" {
		if err := f.AddFrase(frase, r); err != nil {
			return nil, err
		}
	}
	return f.Seal(r)
}

// SegellaBrot seals and signs b for the X25519 key desti, as signant (the
// Ed25519 private key of the sender). The blocks come from b.CodificaBlocs,
// which refuses an invalid brot or one that carries a secret.
func SegellaBrot(b brot.Brot, desti []byte, frase string, signant []byte, r io.Reader) ([]byte, error) {
	blocs, err := b.CodificaBlocs()
	if err != nil {
		return nil, errors.Join(ErrBrot, err)
	}
	raw, err := SegellaPerNode(blocs, desti, frase, r)
	if err != nil {
		return nil, err
	}
	return Sign(raw, signant)
}

// ObreBrot verifies that raw is signed by the Ed25519 key origen BEFORE
// decrypting it with the X25519 private key priv of the local node, then
// decodes the brot strictly. Errors carry no content.
func ObreBrot(raw, origen, priv []byte) (brot.Brot, error) {
	if err := Verify(raw, origen); err != nil {
		return brot.Brot{}, err
	}
	f, err := OpenNode(raw, priv)
	if err != nil {
		return brot.Brot{}, err
	}
	b, err := brot.DescodificaBlocs(f.Blocks)
	if err != nil {
		return brot.Brot{}, errors.Join(ErrBrot, err)
	}
	return b, nil
}

// ObreBrotAmbFrase is the emergency way in: it verifies the signature of
// origen first, then opens the "frase" slot with the master passphrase.
func ObreBrotAmbFrase(raw, origen []byte, frase string) (brot.Brot, error) {
	if err := Verify(raw, origen); err != nil {
		return brot.Brot{}, err
	}
	f, err := Open(raw, frase)
	if err != nil {
		return brot.Brot{}, err
	}
	b, err := brot.DescodificaBlocs(f.Blocks)
	if err != nil {
		return brot.Brot{}, errors.Join(ErrBrot, err)
	}
	return b, nil
}
