package ninex

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the vectors in testdata")

// Shared vectors (SYNTHETIC): the same files are checked by WebCrypto in
// testdata/webcrypto.mjs, so Go and the browser read and write the same bytes.
type vectors struct {
	Note string `json:"note"`
	V2   struct {
		File   string            `json:"file"`
		Pass   string            `json:"pass"`
		Random string            `json:"random"` // hex: data key, key id, salt, slot nonce, body nonce
		Blocks map[string]string `json:"blocks"` // base64
		SHA256 string            `json:"sha256"`
	} `json:"v2"`
	V1 struct {
		File   string `json:"file"`
		Pass   string `json:"pass"`
		Salt   string `json:"salt"` // hex
		IV     string `json:"iv"`   // hex
		Life   string `json:"life"`
		SHA256 string `json:"sha256"`
	} `json:"v1"`
}

func loadVectors(t *testing.T) vectors {
	t.Helper()
	raw, err := os.ReadFile("testdata/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectors
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func sum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// sealV1 writes 9X01 as storage.ts does, with a given salt and iv.
func sealV1(t *testing.T, pass string, salt, iv []byte, life string) []byte {
	t.Helper()
	k, err := pbkdf2.Key(sha256.New, pass, salt, Iterations, 32)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := aes.NewCipher(k)
	g, _ := cipher.NewGCM(b)
	out := append([]byte(MagicV1), salt...)
	out = append(out, iv...)
	return g.Seal(out, iv, []byte(life), nil)
}

func TestVectors(t *testing.T) {
	v := loadVectors(t)
	blocks := map[string][]byte{}
	for n, b := range v.V2.Blocks {
		d, err := base64.StdEncoding.DecodeString(b)
		if err != nil {
			t.Fatal(err)
		}
		blocks[n] = d
	}
	r := bytes.NewReader(unhex(t, v.V2.Random))
	f, err := New(blocks, v.V2.Pass, r)
	if err != nil {
		t.Fatal(err)
	}
	v2, err := f.Seal(r)
	if err != nil {
		t.Fatal(err)
	}
	if r.Len() != 0 {
		t.Fatalf("%d random bytes left", r.Len())
	}
	v1 := sealV1(t, v.V1.Pass, unhex(t, v.V1.Salt), unhex(t, v.V1.IV), v.V1.Life)
	if *update {
		os.WriteFile(filepath.Join("testdata", v.V2.File), v2, 0o644)
		os.WriteFile(filepath.Join("testdata", v.V1.File), v1, 0o644)
		t.Logf("v2 %s\nv1 %s", sum(v2), sum(v1))
		return
	}
	for _, c := range []struct {
		file, hash string
		made       []byte
	}{{v.V2.File, v.V2.SHA256, v2}, {v.V1.File, v.V1.SHA256, v1}} {
		disk, err := os.ReadFile(filepath.Join("testdata", c.file))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(disk, c.made) || sum(disk) != c.hash {
			t.Fatalf("%s: the vector does not match what Go writes", c.file)
		}
	}
	g, err := Open(v2, v.V2.Pass)
	if err != nil || g.Version != 2 || len(g.Blocks) != len(blocks) {
		t.Fatalf("open v2: %v", err)
	}
	for n, b := range blocks {
		if !bytes.Equal(g.Blocks[n], b) {
			t.Fatalf("block %s differs", n)
		}
	}
	h, err := Open(v1, v.V1.Pass)
	if err != nil || h.Version != 1 || string(h.Blocks["life"]) != v.V1.Life || len(h.Blocks) != 1 {
		t.Fatalf("open v1: %v", err)
	}
	if _, err := h.Seal(r); !errors.Is(err, ErrNoSlot) {
		t.Fatal("a 9X01 has no data key to seal again with")
	}
}

type counter struct{ n byte }

func (c *counter) Read(p []byte) (int, error) {
	for i := range p {
		c.n++
		p[i] = c.n
	}
	return len(p), nil
}

const pass = "frase sintètica de prova"

func sample() map[string][]byte {
	return map[string][]byte{"trajectoria": []byte(`{"x":1}`), "life": []byte(`{}`), "obs/ab": []byte("o")}
}

func TestWrongPassAndTamper(t *testing.T) {
	f, err := New(sample(), pass, &counter{})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := f.Seal(&counter{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(raw, "una altra frase llarga"); !errors.Is(err, ErrLocked) {
		t.Fatalf("wrong passphrase: %v", err)
	}
	if _, err := Open(raw, "curta"); !errors.Is(err, ErrPass) {
		t.Fatalf("short passphrase: %v", err)
	}
	hl := int(binary.BigEndian.Uint32(raw[4:8]))
	for _, i := range []int{0, 5, 8 + 20, 8 + hl + 3, len(raw) - 1} {
		bad := bytes.Clone(raw)
		bad[i] ^= 1
		if _, err := Open(bad, pass); err == nil {
			t.Fatalf("a flipped bit at %d opened", i)
		}
	}
	if _, err := Open(raw[:len(raw)-1], pass); err == nil {
		t.Fatal("a truncated file opened")
	}
}

// A slot of a type this program does not know survives opening and sealing
// again, byte for byte; a file with only unknown slots does not open.
func TestUnknownSlotKept(t *testing.T) {
	f, err := New(sample(), pass, &counter{})
	if err != nil {
		t.Fatal(err)
	}
	unknown := json.RawMessage(`{"type":"compte","wrapped":"QUJD","futur":[1,2,3]}`)
	f.slots = append([]json.RawMessage{unknown}, f.slots...)
	raw, err := f.Seal(&counter{})
	if err != nil {
		t.Fatal(err)
	}
	g, err := Open(raw, pass)
	if err != nil {
		t.Fatal(err)
	}
	again, err := g.Seal(&counter{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, raw) {
		t.Fatal("sealing again changed the file")
	}
	if !bytes.Contains(again, unknown) {
		t.Fatal("the unknown slot is not kept byte for byte")
	}
	f.slots = []json.RawMessage{unknown}
	only, _ := f.Seal(&counter{})
	if _, err := Open(only, pass); !errors.Is(err, ErrNoSlot) {
		t.Fatalf("only unknown slots: %v", err)
	}
}

func TestAddFrase(t *testing.T) {
	f, _ := New(sample(), pass, &counter{})
	if err := f.AddFrase("segona frase sintètica", &counter{n: 100}); err != nil {
		t.Fatal(err)
	}
	raw, _ := f.Seal(&counter{})
	for _, p := range []string{pass, "segona frase sintètica"} {
		g, err := Open(raw, p)
		if err != nil || g.KeyID != f.KeyID {
			t.Fatalf("%q: %v", p, err)
		}
	}
}

func TestStrictHeaderAndBlocks(t *testing.T) {
	f, _ := New(sample(), pass, &counter{})
	raw, _ := f.Seal(&counter{})
	hl := int(binary.BigEndian.Uint32(raw[4:8]))
	h := string(raw[8 : 8+hl])
	for _, bad := range []string{
		strings.Replace(h, `{"version":2,`, `{"version":2, `, 1),              // not compact
		strings.Replace(h, `"slots"`, `"extra":1,"slots"`, 1),                 // unknown field
		strings.Replace(h, `"iterations":600000`, `"iterations":1000`, 1),     // weak KDF
		strings.Replace(h, `"iterations":600000`, `"iterations":99999999`, 1), // too much work
		strings.Replace(h, `"type":"frase"`, `"type":"Frase!"`, 1),            // bad type
	} {
		b := append([]byte(MagicV2), binary.BigEndian.AppendUint32(nil, uint32(len(bad)))...)
		b = append(append(b, bad...), raw[8+hl:]...)
		if _, err := Open(b, pass); !errors.Is(err, ErrFormat) {
			t.Fatalf("%s: %v", bad, err)
		}
	}
	for _, names := range [][]string{{"../x"}, {"a//b"}, {".x"}, {"A"}, {""}, {strings.Repeat("a", 129)}} {
		if _, err := New(map[string][]byte{names[0]: nil}, pass, &counter{}); !errors.Is(err, ErrBlocks) {
			t.Fatalf("name %q accepted", names[0])
		}
	}
	if _, err := New(nil, pass, &counter{}); !errors.Is(err, ErrBlocks) {
		t.Fatal("no blocks accepted")
	}
	// The block list decodes strictly.
	enc := encodeBlocks(sample())
	if _, err := decodeBlocks(append(bytes.Clone(enc), 0)); err == nil {
		t.Fatal("trailing byte accepted")
	}
	twice := append(bytes.Clone(enc), enc...)
	if _, err := decodeBlocks(twice); err == nil {
		t.Fatal("repeated or unsorted names accepted")
	}
}

func FuzzOpen(f *testing.F) {
	g, _ := New(sample(), pass, &counter{})
	raw, _ := g.Seal(&counter{})
	f.Add(raw)
	f.Add([]byte("9X01"))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, _ = Open(b, pass) // no panic; a valid header costs one PBKDF2
		_, _ = decodeBlocks(b)
	})
}
