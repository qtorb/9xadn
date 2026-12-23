package ninex

// Node slots and origin signatures of 9X02, for the "Protocol de Brots .9x":
// a brot is sealed for one or more personal nodes (X25519) and signed by the
// node or owner that made it (Ed25519). Both are ordinary slots of the 9X02
// header, so a file with a "frase" slot still opens with the passphrase in Go
// and in the browser (adapter/ninex/web/ninex.mjs skips unknown slot types
// and keeps them).
//
// Slot "node_x25519" (the type alphabet is [a-z0-9_]{1,32}, so "_", not "-"):
//
//	{"type":"node_x25519","kdf":"hkdf-sha256","eph":"<b64, 32>","nonce":"<b64, 12>","wrapped":"<b64, 48>"}
//
// An ephemeral X25519 key pair is drawn for each slot. The wrapping key is
// HKDF-SHA-256(ikm = X25519(eph, recipient), salt = eph ‖ recipient,
// info = "9xadn/ninex/node_x25519" ‖ key id). wrapped = AES-256-GCM(key, nonce,
// data key, AAD = "9X02" ‖ key id ‖ "node_x25519" ‖ eph ‖ recipient). The
// recipient public key is not stored: a node tries its own key on each slot.
//
// Slot "signatura_ed25519":
//
//	{"type":"signatura_ed25519","alg":"ed25519","signer":"<b64, 32>","sig":"<b64, 64>"}
//
// sig = Ed25519(signer, "9xadn/ninex/signatura_ed25519" ‖ 0x00 ‖ the whole
// file as it would be without any signatura_ed25519 slot). It covers the
// magic, the key id, every other slot and the body nonce and ciphertext.
// There is at most one. Sealing again draws a new body nonce, so a file that
// is sealed again must be signed again; Verify says so.

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"slices"
)

const (
	slotNode     = "node_x25519"
	kdfNode      = "hkdf-sha256"
	slotSig      = "signatura_ed25519"
	algSig       = "ed25519"
	NodeKeyLen   = 32 // an X25519 private or public key
	SignerKeyLen = ed25519.PublicKeySize
	infoNode     = "9xadn/ninex/node_x25519"
	contextSig   = "9xadn/ninex/signatura_ed25519\x00"
	sigLen       = ed25519.SignatureSize
)

var (
	// ErrNodeKey means an X25519 key is not 32 bytes or is not a valid key.
	ErrNodeKey = errors.New("ninex: invalid node key")
	// ErrSignature means the file has no valid signature by the expected signer.
	ErrSignature = errors.New("ninex: missing or invalid signature")
	// ErrSignerKey means an Ed25519 key is not of the right size.
	ErrSignerKey = errors.New("ninex: invalid signer key")
)

type nodeSlot struct {
	Type    string `json:"type"`
	KDF     string `json:"kdf"`
	Eph     string `json:"eph"`
	Nonce   string `json:"nonce"`
	Wrapped string `json:"wrapped"`
}

type sigSlot struct {
	Type   string `json:"type"`
	Alg    string `json:"alg"`
	Signer string `json:"signer"`
	Sig    string `json:"sig"`
}

func slotType(s json.RawMessage) string {
	var kind struct {
		Type string `json:"type"`
	}
	_ = json.Unmarshal(s, &kind)
	return kind.Type
}

// GenerateNodeKey draws a new X25519 key pair for a node from r.
func GenerateNodeKey(r io.Reader) (priv, pub []byte, err error) {
	k, err := ecdh.X25519().GenerateKey(r)
	if err != nil {
		return nil, nil, err
	}
	return k.Bytes(), k.PublicKey().Bytes(), nil
}

// NodePublic returns the X25519 public key of a node private key.
func NodePublic(priv []byte) ([]byte, error) {
	k, err := ecdh.X25519().NewPrivateKey(priv)
	if err != nil {
		return nil, ErrNodeKey
	}
	return k.PublicKey().Bytes(), nil
}

// GenerateSigner draws a new Ed25519 key pair for signing brots from r.
func GenerateSigner(r io.Reader) (priv, pub []byte, err error) {
	pub, priv, err = ed25519.GenerateKey(r)
	if err != nil {
		return nil, nil, err
	}
	return priv, pub, nil
}

// NewNode makes a 9X02 File with a fresh data key and key id and one
// "node_x25519" slot for the recipient's X25519 public key, with no
// passphrase. Randomness from r: data key (32), key id (16), then the slot.
// Add "frase" slots with AddFrase and more nodes with AddNode.
func NewNode(blocks map[string][]byte, recipient []byte, r io.Reader) (*File, error) {
	if err := checkBlocks(blocks); err != nil {
		return nil, err
	}
	if _, err := ecdh.X25519().NewPublicKey(recipient); err != nil {
		return nil, ErrNodeKey
	}
	key, id := make([]byte, keyLen), make([]byte, keyIDLen)
	if _, err := io.ReadFull(r, key); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(r, id); err != nil {
		return nil, err
	}
	f := &File{Version: 2, KeyID: hex.EncodeToString(id), Blocks: blocks, key: key}
	if err := f.AddNode(recipient, r); err != nil {
		return nil, err
	}
	return f, nil
}

// AddNode adds a "node_x25519" slot for the recipient's X25519 public key,
// drawn from r (ephemeral private key, then nonce). The data key and the
// other slots do not change. A signature slot already there stays; sign again
// after sealing.
func (f *File) AddNode(recipient []byte, r io.Reader) error {
	to, err := ecdh.X25519().NewPublicKey(recipient)
	if err != nil {
		return ErrNodeKey
	}
	if f.key == nil {
		return ErrNoSlot
	}
	if len(f.slots) >= MaxSlots {
		return ErrFormat
	}
	eph, err := ecdh.X25519().GenerateKey(r)
	if err != nil {
		return err
	}
	nonce := make([]byte, nonceLen)
	if _, err := io.ReadFull(r, nonce); err != nil {
		return err
	}
	id, _ := hex.DecodeString(f.KeyID)
	wk, err := nodeWrapKey(eph.PublicKey(), to, eph, to, id)
	if err != nil {
		return ErrNodeKey
	}
	gcm, err := newGCM(wk)
	if err != nil {
		return err
	}
	ephPub := eph.PublicKey().Bytes()
	b64 := base64.StdEncoding.EncodeToString
	slot, err := json.Marshal(nodeSlot{
		Type: slotNode, KDF: kdfNode, Eph: b64(ephPub), Nonce: b64(nonce),
		Wrapped: b64(gcm.Seal(nil, nonce, f.key, nodeAAD(id, ephPub, to.Bytes()))),
	})
	if err != nil {
		return err
	}
	f.slots = append(f.slots, slot)
	return nil
}

// nodeWrapKey derives the wrapping key. salt is eph ‖ recipient on both sides.
func nodeWrapKey(ephPub, to *ecdh.PublicKey, a *ecdh.PrivateKey, b *ecdh.PublicKey, id []byte) ([]byte, error) {
	shared, err := a.ECDH(b) // fails on low-order points
	if err != nil {
		return nil, err
	}
	salt := append(bytes.Clone(ephPub.Bytes()), to.Bytes()...)
	return hkdf.Key(sha256.New, shared, salt, infoNode+string(id), keyLen)
}

func nodeAAD(id, eph, to []byte) []byte {
	a := slotAAD(id, slotNode)
	a = append(a, eph...)
	return append(a, to...)
}

// unwrapNode returns ErrFormat for a malformed slot and ErrLocked when priv
// does not open it.
func unwrapNode(raw json.RawMessage, id []byte, priv *ecdh.PrivateKey) ([]byte, error) {
	var s nodeSlot
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil || dec.More() || s.KDF != kdfNode {
		return nil, ErrFormat
	}
	eph, e1 := base64.StdEncoding.Strict().DecodeString(s.Eph)
	nonce, e2 := base64.StdEncoding.Strict().DecodeString(s.Nonce)
	wrapped, e3 := base64.StdEncoding.Strict().DecodeString(s.Wrapped)
	if e1 != nil || e2 != nil || e3 != nil || len(eph) != NodeKeyLen || len(nonce) != nonceLen || len(wrapped) != wrappedLen {
		return nil, ErrFormat
	}
	ephPub, err := ecdh.X25519().NewPublicKey(eph)
	if err != nil {
		return nil, ErrFormat
	}
	wk, err := nodeWrapKey(ephPub, priv.PublicKey(), priv, ephPub, id)
	if err != nil {
		return nil, ErrLocked // low-order ephemeral point
	}
	gcm, err := newGCM(wk)
	if err != nil {
		return nil, err
	}
	key, err := gcm.Open(nil, nonce, wrapped, nodeAAD(id, eph, priv.PublicKey().Bytes()))
	if err != nil {
		return nil, ErrLocked
	}
	return key, nil
}

// parseV2 checks the frame and the header of a 9X02 as openV2 does, without
// opening any slot.
func parseV2(raw []byte) (header, error) {
	var h header
	if len(raw) > MaxFile || len(raw) < 8 || string(raw[:4]) != MagicV2 {
		return h, ErrFormat
	}
	hl := binary.BigEndian.Uint32(raw[4:8])
	if hl > MaxHeader || uint64(len(raw)) < 8+uint64(hl)+nonceLen+16 {
		return h, ErrFormat
	}
	hraw := raw[8 : 8+hl]
	dec := json.NewDecoder(bytes.NewReader(hraw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&h); err != nil || dec.More() || h.Version != 2 || !hexRe.MatchString(h.KeyID) || len(h.Slots) == 0 || len(h.Slots) > MaxSlots {
		return h, ErrFormat
	}
	if !bytes.Equal(encodeHeader(h.KeyID, h.Slots), hraw) {
		return h, ErrFormat
	}
	for _, s := range h.Slots {
		var kind struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(s, &kind); err != nil || !typeRe.MatchString(kind.Type) {
			return h, ErrFormat
		}
	}
	return h, nil
}

// OpenNode reads a 9X02 with a node's X25519 private key, without the
// passphrase. It does not check the origin: call Verify first on a brot that
// came from elsewhere.
func OpenNode(raw []byte, priv []byte) (*File, error) {
	k, err := ecdh.X25519().NewPrivateKey(priv)
	if err != nil {
		return nil, ErrNodeKey
	}
	if len(raw) < 4 || string(raw[:4]) != MagicV2 {
		return nil, ErrFormat
	}
	h, err := parseV2(raw)
	if err != nil {
		return nil, err
	}
	id, _ := hex.DecodeString(h.KeyID)
	var key []byte
	known := false
	for _, s := range h.Slots {
		if slotType(s) != slotNode {
			continue
		}
		known = true
		if key != nil {
			continue
		}
		kk, err := unwrapNode(s, id, k)
		if errors.Is(err, ErrFormat) {
			return nil, err
		}
		if err == nil {
			key = kk
		}
	}
	if !known {
		return nil, ErrNoSlot
	}
	if key == nil {
		return nil, ErrLocked
	}
	hl := binary.BigEndian.Uint32(raw[4:8])
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	body := raw[8+hl:]
	plain, err := gcm.Open(nil, body[:nonceLen], body[nonceLen:], bodyAAD(id))
	if err != nil {
		return nil, ErrLocked
	}
	blocks, err := decodeBlocks(plain)
	if err != nil {
		return nil, err
	}
	return &File{Version: 2, KeyID: h.KeyID, Blocks: blocks, key: key, slots: h.Slots}, nil
}

// withoutSig returns the file bytes without its signatura_ed25519 slots and
// those slots.
func withoutSig(raw []byte) ([]byte, []json.RawMessage, error) {
	h, err := parseV2(raw)
	if err != nil {
		return nil, nil, err
	}
	hl := int(binary.BigEndian.Uint32(raw[4:8]))
	var keep, sigs []json.RawMessage
	for _, s := range h.Slots {
		if slotType(s) == slotSig {
			sigs = append(sigs, s)
		} else {
			keep = append(keep, s)
		}
	}
	if len(keep) == 0 {
		return nil, nil, ErrFormat
	}
	nh := encodeHeader(h.KeyID, keep)
	out := append([]byte(MagicV2), binary.BigEndian.AppendUint32(nil, uint32(len(nh)))...)
	out = append(out, nh...)
	out = append(out, raw[8+hl:]...)
	return out, sigs, nil
}

func sigMessage(unsigned []byte) []byte {
	return append([]byte(contextSig), unsigned...)
}

// Sign returns raw, a 9X02, with a "signatura_ed25519" slot by priv (an
// Ed25519 private key of 64 bytes) in place of any signature slot it had.
func Sign(raw []byte, priv []byte) ([]byte, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, ErrSignerKey
	}
	unsigned, _, err := withoutSig(raw)
	if err != nil {
		return nil, err
	}
	h, _ := parseV2(unsigned)
	if len(h.Slots) >= MaxSlots {
		return nil, ErrFormat
	}
	b64 := base64.StdEncoding.EncodeToString
	pk := ed25519.PrivateKey(priv)
	slot, err := json.Marshal(sigSlot{
		Type: slotSig, Alg: algSig,
		Signer: b64(pk.Public().(ed25519.PublicKey)),
		Sig:    b64(ed25519.Sign(pk, sigMessage(unsigned))),
	})
	if err != nil {
		return nil, err
	}
	return rebuild(unsigned, append(slices.Clone(h.Slots), slot))
}

// rebuild writes unsigned (without signature slots) with slots.
func rebuild(unsigned []byte, slots []json.RawMessage) ([]byte, error) {
	h, err := parseV2(unsigned)
	if err != nil {
		return nil, err
	}
	hl := int(binary.BigEndian.Uint32(unsigned[4:8]))
	nh := encodeHeader(h.KeyID, slots)
	if len(nh) > MaxHeader {
		return nil, ErrFormat
	}
	out := append([]byte(MagicV2), binary.BigEndian.AppendUint32(nil, uint32(len(nh)))...)
	out = append(out, nh...)
	out = append(out, unsigned[8+hl:]...)
	if len(out) > MaxFile {
		return nil, ErrFormat
	}
	return out, nil
}

// Verify checks that raw, a 9X02, carries exactly one valid signature by the
// Ed25519 public key signer (32 bytes). It returns ErrSignature otherwise.
func Verify(raw []byte, signer []byte) error {
	if len(signer) != ed25519.PublicKeySize {
		return ErrSignerKey
	}
	unsigned, sigs, err := withoutSig(raw)
	if err != nil {
		return err
	}
	if len(sigs) != 1 {
		return ErrSignature
	}
	var s sigSlot
	dec := json.NewDecoder(bytes.NewReader(sigs[0]))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil || dec.More() || s.Alg != algSig {
		return ErrSignature
	}
	who, e1 := base64.StdEncoding.Strict().DecodeString(s.Signer)
	sig, e2 := base64.StdEncoding.Strict().DecodeString(s.Sig)
	if e1 != nil || e2 != nil || len(who) != ed25519.PublicKeySize || len(sig) != sigLen {
		return ErrSignature
	}
	if !bytes.Equal(who, signer) {
		return ErrSignature
	}
	if !ed25519.Verify(ed25519.PublicKey(signer), sigMessage(unsigned), sig) {
		return ErrSignature
	}
	return nil
}
