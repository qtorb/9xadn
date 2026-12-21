// Package ninex is the Go adapter of the Archive port (06 §4): the portable,
// encrypted .9x copy of a Xen.
//
// It writes 9X02 (doc 20 §3.2, CTO30.3; doc 25, E17) and reads 9X02 and 9X01.
// The format is specified in docs/builder/15_e17_9x_v2.md:
//
//	"9X02" | u32 BE header length | header (JSON) | body nonce (12) | body
//
// A random 256-bit data key encrypts the body, a list of named blocks, with
// AES-256-GCM and "9X02" || key id as associated data. The header carries the
// key id and one or more slots: each slot is the data key wrapped with another
// key. Only the slot type "frase" exists here (PBKDF2-SHA-256, 600,000
// iterations), wrapped with AES-256-GCM and "9X02" || key id || type as
// associated data. A slot of an unknown type is kept byte for byte when the
// file is sealed again.
//
// 9X01 (storage.ts, the PWA of today) is read as a single block "life".
//
// Nothing here logs, and errors never carry the passphrase, keys or contents.
package ninex

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"slices"
	"unicode/utf8"
)

const (
	MagicV1 = "9X01"
	MagicV2 = "9X02"

	// Iterations of PBKDF2-SHA-256 for a new "frase" slot, as in 9X01.
	Iterations = 600000
	// MaxIterations bounds the work an opened file can ask for.
	MaxIterations = 10_000_000

	// MinPass and MaxPass bound the passphrase, in characters and in bytes.
	// MinPass is the 12 of storage.ts.
	MinPass = 12
	MaxPass = 1024

	MaxFile    = 256 << 20 // a whole 9X02 file
	MaxFileV1  = 1000048   // a whole 9X01 file, as storage.ts
	MaxHeader  = 64 << 10
	MaxSlots   = 16
	MaxBlocks  = 1 << 17
	MaxName    = 128
	keyLen     = 32
	keyIDLen   = 16
	saltLen    = 16
	nonceLen   = 12
	wrappedLen = keyLen + 16
	slotFrase  = "frase"
	kdfFrase   = "pbkdf2-sha256"
)

var (
	// ErrFormat means the bytes are not a well-formed 9X01 or 9X02 file.
	ErrFormat = errors.New("ninex: not a valid .9x file")
	// ErrLocked means no slot opened with this passphrase, or the body does
	// not authenticate. It does not tell which.
	ErrLocked = errors.New("ninex: wrong passphrase or damaged file")
	// ErrNoSlot means the file has no slot of a type this program opens.
	ErrNoSlot = errors.New("ninex: no slot this program can open")
	// ErrPass means the passphrase is shorter than MinPass characters or
	// longer than MaxPass bytes, or is not UTF-8.
	ErrPass = errors.New("ninex: the passphrase must have at least 12 characters")
	// ErrBlocks means a block name or the set of blocks is not acceptable.
	ErrBlocks = errors.New("ninex: invalid blocks")
)

// File is an opened .9x: its blocks and what is needed to seal it again with
// the same data key and slots.
type File struct {
	Version int               // 1 or 2: the format it was read from (2 for a new one)
	KeyID   string            // 32 lowercase hex characters; empty for 9X01
	Blocks  map[string][]byte // by name

	key   []byte
	slots []json.RawMessage // in header order, byte for byte
}

type header struct {
	Version int               `json:"version"`
	KeyID   string            `json:"key_id"`
	Slots   []json.RawMessage `json:"slots"`
}

type fraseSlot struct {
	Type       string `json:"type"`
	KDF        string `json:"kdf"`
	Iterations int    `json:"iterations"`
	Salt       string `json:"salt"`
	Nonce      string `json:"nonce"`
	Wrapped    string `json:"wrapped"`
}

var (
	nameRe = regexp.MustCompile(`^[a-z0-9_-][a-z0-9._-]*(/[a-z0-9_-][a-z0-9._-]*)*$`)
	typeRe = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)
	hexRe  = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

// Archive implements the Archive port with crypto/rand.
type Archive struct{}

// Seal implements the port: a new 9X02 with a fresh data key and one "frase" slot.
func (Archive) Seal(blocks map[string][]byte, pass string) ([]byte, error) {
	f, err := New(blocks, pass, rand.Reader)
	if err != nil {
		return nil, err
	}
	return f.Seal(rand.Reader)
}

// Open implements the port.
func (Archive) Open(raw []byte, pass string) (map[string][]byte, error) {
	f, err := Open(raw, pass)
	if err != nil {
		return nil, err
	}
	return f.Blocks, nil
}

// New makes a 9X02 File with a data key, a key id and one "frase" slot for
// pass, all drawn from r in this order: data key (32), key id (16), salt
// (16), slot nonce (12). The vectors in testdata depend on this order.
func New(blocks map[string][]byte, pass string, r io.Reader) (*File, error) {
	if err := checkPass(pass); err != nil {
		return nil, err
	}
	if err := checkBlocks(blocks); err != nil {
		return nil, err
	}
	key, id := make([]byte, keyLen), make([]byte, keyIDLen)
	if _, err := io.ReadFull(r, key); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(r, id); err != nil {
		return nil, err
	}
	f := &File{Version: 2, KeyID: hex.EncodeToString(id), Blocks: blocks, key: key}
	slot, err := wrapFrase(key, id, pass, Iterations, r)
	if err != nil {
		return nil, err
	}
	f.slots = []json.RawMessage{slot}
	return f, nil
}

// AddFrase adds a "frase" slot for pass, drawn from r (salt, then nonce).
// The data key and the other slots do not change.
func (f *File) AddFrase(pass string, r io.Reader) error {
	if err := checkPass(pass); err != nil {
		return err
	}
	if f.key == nil {
		return ErrNoSlot
	}
	if len(f.slots) >= MaxSlots {
		return ErrFormat
	}
	id, _ := hex.DecodeString(f.KeyID)
	slot, err := wrapFrase(f.key, id, pass, Iterations, r)
	if err != nil {
		return err
	}
	f.slots = append(f.slots, slot)
	return nil
}

// Seal writes f as 9X02 with its data key and its slots, byte for byte, and a
// body nonce drawn from r. A File read from 9X01 has no data key: make a new
// one with New.
func (f *File) Seal(r io.Reader) ([]byte, error) {
	if f.key == nil || len(f.slots) == 0 {
		return nil, ErrNoSlot
	}
	if err := checkBlocks(f.Blocks); err != nil {
		return nil, err
	}
	h := encodeHeader(f.KeyID, f.slots)
	if len(h) > MaxHeader {
		return nil, ErrFormat
	}
	nonce := make([]byte, nonceLen)
	if _, err := io.ReadFull(r, nonce); err != nil {
		return nil, err
	}
	id, _ := hex.DecodeString(f.KeyID)
	gcm, err := newGCM(f.key)
	if err != nil {
		return nil, err
	}
	out := append([]byte(MagicV2), binary.BigEndian.AppendUint32(nil, uint32(len(h)))...)
	out = append(out, h...)
	out = append(out, nonce...)
	out = gcm.Seal(out, nonce, encodeBlocks(f.Blocks), bodyAAD(id))
	if len(out) > MaxFile {
		return nil, ErrFormat
	}
	return out, nil
}

// Open reads a 9X02 or a 9X01 file with pass.
func Open(raw []byte, pass string) (*File, error) {
	if len(raw) < 4 {
		return nil, ErrFormat
	}
	if err := checkPass(pass); err != nil {
		return nil, err
	}
	switch string(raw[:4]) {
	case MagicV1:
		return openV1(raw, pass)
	case MagicV2:
		return openV2(raw, pass)
	}
	return nil, ErrFormat
}

func openV2(raw []byte, pass string) (*File, error) {
	if len(raw) > MaxFile || len(raw) < 8 {
		return nil, ErrFormat
	}
	hl := binary.BigEndian.Uint32(raw[4:8])
	if hl > MaxHeader || uint64(len(raw)) < 8+uint64(hl)+nonceLen+16 {
		return nil, ErrFormat
	}
	hraw := raw[8 : 8+hl]
	var h header
	dec := json.NewDecoder(bytes.NewReader(hraw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&h); err != nil || dec.More() || h.Version != 2 || !hexRe.MatchString(h.KeyID) || len(h.Slots) == 0 || len(h.Slots) > MaxSlots {
		return nil, ErrFormat
	}
	if !bytes.Equal(encodeHeader(h.KeyID, h.Slots), hraw) {
		return nil, ErrFormat // the header must be compact, in field order, with nothing else
	}
	id, _ := hex.DecodeString(h.KeyID)
	var key []byte
	known := false
	for _, s := range h.Slots {
		var kind struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(s, &kind); err != nil || !typeRe.MatchString(kind.Type) {
			return nil, ErrFormat
		}
		if kind.Type != slotFrase {
			continue // kept intact, not opened here
		}
		known = true
		if key != nil {
			continue
		}
		k, err := unwrapFrase(s, id, pass)
		if errors.Is(err, ErrFormat) {
			return nil, err
		}
		if err == nil {
			key = k
		}
	}
	if !known {
		return nil, ErrNoSlot
	}
	if key == nil {
		return nil, ErrLocked
	}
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

// openV1 reads storage.ts's format: "9X01" | salt (16) | iv (12) | AES-GCM of
// the Life v1 text with a key from PBKDF2-SHA-256 (600,000) of the passphrase.
func openV1(raw []byte, pass string) (*File, error) {
	if len(raw) > MaxFileV1 || len(raw) < 4+saltLen+nonceLen+16 {
		return nil, ErrFormat
	}
	k, err := pbkdf2.Key(sha256.New, pass, raw[4:20], Iterations, keyLen)
	if err != nil {
		return nil, err
	}
	gcm, err := newGCM(k)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, raw[20:32], raw[32:], nil)
	if err != nil {
		return nil, ErrLocked
	}
	if !utf8.Valid(plain) {
		return nil, ErrFormat
	}
	return &File{Version: 1, Blocks: map[string][]byte{"life": plain}}, nil
}

func wrapFrase(key, id []byte, pass string, iter int, r io.Reader) (json.RawMessage, error) {
	salt, nonce := make([]byte, saltLen), make([]byte, nonceLen)
	if _, err := io.ReadFull(r, salt); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(r, nonce); err != nil {
		return nil, err
	}
	wk, err := pbkdf2.Key(sha256.New, pass, salt, iter, keyLen)
	if err != nil {
		return nil, err
	}
	gcm, err := newGCM(wk)
	if err != nil {
		return nil, err
	}
	b64 := base64.StdEncoding.EncodeToString
	return json.Marshal(fraseSlot{
		Type: slotFrase, KDF: kdfFrase, Iterations: iter,
		Salt: b64(salt), Nonce: b64(nonce),
		Wrapped: b64(gcm.Seal(nil, nonce, key, slotAAD(id, slotFrase))),
	})
}

// unwrapFrase returns ErrFormat for a malformed slot and ErrLocked when pass
// does not open it.
func unwrapFrase(raw json.RawMessage, id []byte, pass string) ([]byte, error) {
	var s fraseSlot
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil || dec.More() || s.KDF != kdfFrase || s.Iterations < Iterations || s.Iterations > MaxIterations {
		return nil, ErrFormat
	}
	salt, e1 := base64.StdEncoding.Strict().DecodeString(s.Salt)
	nonce, e2 := base64.StdEncoding.Strict().DecodeString(s.Nonce)
	wrapped, e3 := base64.StdEncoding.Strict().DecodeString(s.Wrapped)
	if e1 != nil || e2 != nil || e3 != nil || len(salt) != saltLen || len(nonce) != nonceLen || len(wrapped) != wrappedLen {
		return nil, ErrFormat
	}
	wk, err := pbkdf2.Key(sha256.New, pass, salt, s.Iterations, keyLen)
	if err != nil {
		return nil, err
	}
	gcm, err := newGCM(wk)
	if err != nil {
		return nil, err
	}
	key, err := gcm.Open(nil, nonce, wrapped, slotAAD(id, slotFrase))
	if err != nil {
		return nil, ErrLocked
	}
	return key, nil
}

// encodeHeader writes the header as compact JSON, with each slot byte for byte.
func encodeHeader(keyID string, slots []json.RawMessage) []byte {
	h := []byte(`{"version":2,"key_id":"` + keyID + `","slots":[`)
	for i, s := range slots {
		if i > 0 {
			h = append(h, ',')
		}
		h = append(h, s...)
	}
	return append(h, "]}"...)
}

func newGCM(key []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

func bodyAAD(id []byte) []byte { return append([]byte(MagicV2), id...) }

func slotAAD(id []byte, kind string) []byte {
	return append(bodyAAD(id), kind...)
}

func checkPass(pass string) error {
	if !utf8.ValidString(pass) || utf8.RuneCountInString(pass) < MinPass || len(pass) > MaxPass {
		return ErrPass
	}
	return nil
}

// ValidName reports whether s can name a block: 1 to 128 bytes, segments of
// [a-z0-9._-] separated by "/", none empty or starting with ".".
func ValidName(s string) bool { return len(s) <= MaxName && nameRe.MatchString(s) }

func checkBlocks(blocks map[string][]byte) error {
	if len(blocks) == 0 || len(blocks) > MaxBlocks {
		return ErrBlocks
	}
	for n, b := range blocks {
		if !ValidName(n) || len(b) > MaxFile {
			return ErrBlocks
		}
	}
	return nil
}

// encodeBlocks writes the blocks sorted by name, each as
// u16 BE name length | name | u32 BE data length | data.
func encodeBlocks(blocks map[string][]byte) []byte {
	names := make([]string, 0, len(blocks))
	for n := range blocks {
		names = append(names, n)
	}
	slices.Sort(names)
	var out []byte
	for _, n := range names {
		out = binary.BigEndian.AppendUint16(out, uint16(len(n)))
		out = append(out, n...)
		out = binary.BigEndian.AppendUint32(out, uint32(len(blocks[n])))
		out = append(out, blocks[n]...)
	}
	return out
}

// decodeBlocks is the strict inverse of encodeBlocks: names valid and in
// strictly increasing order, no trailing bytes.
func decodeBlocks(b []byte) (map[string][]byte, error) {
	blocks := map[string][]byte{}
	prev := ""
	for len(b) > 0 {
		if len(b) < 2 {
			return nil, ErrFormat
		}
		nl := int(binary.BigEndian.Uint16(b))
		b = b[2:]
		if len(b) < nl+4 {
			return nil, ErrFormat
		}
		n := string(b[:nl])
		b = b[nl:]
		dl := binary.BigEndian.Uint32(b)
		b = b[4:]
		if uint64(len(b)) < uint64(dl) || !ValidName(n) || (len(blocks) > 0 && n <= prev) || len(blocks) >= MaxBlocks {
			return nil, ErrFormat
		}
		blocks[n] = bytes.Clone(b[:dl])
		b = b[dl:]
		prev = n
	}
	if len(blocks) == 0 {
		return nil, ErrFormat
	}
	return blocks, nil
}
