package ninex

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type node struct{ priv, pub []byte }

func newNode(t *testing.T) node {
	t.Helper()
	priv, pub, err := GenerateNodeKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return node{priv, pub}
}

func sameBlocks(t *testing.T, got map[string][]byte) {
	t.Helper()
	want := sample()
	if len(got) != len(want) {
		t.Fatalf("%d blocks, want %d", len(got), len(want))
	}
	for n, b := range want {
		if !bytes.Equal(got[n], b) {
			t.Fatalf("block %s differs", n)
		}
	}
}

func sealT(t *testing.T, f *File) []byte {
	t.Helper()
	raw, err := f.Seal(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestNodeOnly(t *testing.T) {
	a := newNode(t)
	f, err := NewNode(sample(), a.pub, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw := sealT(t, f)
	g, err := OpenNode(raw, a.priv)
	if err != nil {
		t.Fatal(err)
	}
	sameBlocks(t, g.Blocks)
	if g.KeyID != f.KeyID {
		t.Fatal("key id differs")
	}
	if _, err := Open(raw, pass); !errors.Is(err, ErrNoSlot) {
		t.Fatalf("node-only file with a passphrase: %v", err)
	}
	// The node can add the fallback passphrase and seal again.
	if err := g.AddFrase(pass, rand.Reader); err != nil {
		t.Fatal(err)
	}
	if p, err := Open(sealT(t, g), pass); err != nil {
		t.Fatal(err)
	} else {
		sameBlocks(t, p.Blocks)
	}
}

func TestNodeAndPassphrase(t *testing.T) {
	a := newNode(t)
	f, _ := New(sample(), pass, rand.Reader)
	if err := f.AddNode(a.pub, rand.Reader); err != nil {
		t.Fatal(err)
	}
	raw := sealT(t, f)
	g, err := OpenNode(raw, a.priv)
	if err != nil {
		t.Fatal(err)
	}
	sameBlocks(t, g.Blocks)
	p, err := Open(raw, pass)
	if err != nil {
		t.Fatal(err)
	}
	sameBlocks(t, p.Blocks)
	// Opened with the passphrase, sealed again: the node slot survives byte for byte.
	again := sealT(t, p)
	if _, err := OpenNode(again, a.priv); err != nil {
		t.Fatalf("node slot lost after sealing again with the passphrase: %v", err)
	}
	// The other way round: a node-only file plus AddFrase.
	n, _ := NewNode(sample(), a.pub, rand.Reader)
	if err := n.AddFrase(pass, rand.Reader); err != nil {
		t.Fatal(err)
	}
	raw = sealT(t, n)
	if _, err := OpenNode(raw, a.priv); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(raw, pass); err != nil {
		t.Fatal(err)
	}
}

func TestMultiNode(t *testing.T) {
	nodes := []node{newNode(t), newNode(t), newNode(t)}
	other := newNode(t)
	f, err := NewNode(sample(), nodes[0].pub, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range nodes[1:] {
		if err := f.AddNode(n.pub, rand.Reader); err != nil {
			t.Fatal(err)
		}
	}
	raw := sealT(t, f)
	for i, n := range nodes {
		g, err := OpenNode(raw, n.priv)
		if err != nil {
			t.Fatalf("node %d: %v", i, err)
		}
		sameBlocks(t, g.Blocks)
	}
	if _, err := OpenNode(raw, other.priv); !errors.Is(err, ErrLocked) {
		t.Fatalf("another node opened it: %v", err)
	}
}

func TestNodeLimitsAndKeys(t *testing.T) {
	a := newNode(t)
	for _, bad := range [][]byte{nil, a.pub[:31], append(bytes.Clone(a.pub), 0)} {
		if _, err := NewNode(sample(), bad, rand.Reader); !errors.Is(err, ErrNodeKey) {
			t.Fatalf("bad recipient accepted: %v", err)
		}
	}
	if _, err := NewNode(sample(), make([]byte, 32), rand.Reader); !errors.Is(err, ErrNodeKey) {
		t.Fatalf("low-order recipient accepted: %v", err)
	}
	if _, err := NewNode(nil, a.pub, rand.Reader); !errors.Is(err, ErrBlocks) {
		t.Fatal("no blocks accepted")
	}
	f, _ := NewNode(sample(), a.pub, rand.Reader)
	for len(f.slots) < MaxSlots {
		if err := f.AddNode(a.pub, rand.Reader); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.AddNode(a.pub, rand.Reader); !errors.Is(err, ErrFormat) {
		t.Fatalf("slot 17 accepted: %v", err)
	}
	if err := f.AddFrase(pass, rand.Reader); !errors.Is(err, ErrFormat) {
		t.Fatalf("slot 17 (frase) accepted: %v", err)
	}
	raw := sealT(t, f)
	for _, bad := range [][]byte{nil, a.priv[:5]} {
		if _, err := OpenNode(raw, bad); !errors.Is(err, ErrNodeKey) {
			t.Fatalf("bad private key: %v", err)
		}
	}
	pub, err := NodePublic(a.priv)
	if err != nil || !bytes.Equal(pub, a.pub) {
		t.Fatal("NodePublic")
	}
	v1 := sealV1(t, pass, make([]byte, 16), make([]byte, 12), "life")
	if _, err := OpenNode(v1, a.priv); !errors.Is(err, ErrFormat) {
		t.Fatalf("9X01 with a node key: %v", err)
	}
	p, _ := New(sample(), pass, rand.Reader)
	if _, err := OpenNode(sealT(t, p), a.priv); !errors.Is(err, ErrNoSlot) {
		t.Fatalf("passphrase-only file with a node key: %v", err)
	}
}

func split(raw []byte) (h string, body []byte) {
	hl := int(binary.BigEndian.Uint32(raw[4:8]))
	return string(raw[8 : 8+hl]), raw[8+hl:]
}

func join(h string, body []byte) []byte {
	b := append([]byte(MagicV2), binary.BigEndian.AppendUint32(nil, uint32(len(h)))...)
	b = append(b, h...)
	return append(b, body...)
}

func TestNodeTamperAndMalformed(t *testing.T) {
	a := newNode(t)
	f, _ := NewNode(sample(), a.pub, rand.Reader)
	raw := sealT(t, f)
	for i := range raw {
		bad := bytes.Clone(raw)
		bad[i] ^= 1
		if _, err := OpenNode(bad, a.priv); err == nil {
			t.Fatalf("a flipped bit at %d opened", i)
		}
	}
	h, body := split(raw)
	var s nodeSlot
	start := strings.Index(h, `{"type":"node_x25519"`)
	if err := json.Unmarshal([]byte(h[start:len(h)-2]), &s); err != nil {
		t.Fatal(err)
	}
	zero := base64.StdEncoding.EncodeToString(make([]byte, 32))
	short := base64.StdEncoding.EncodeToString(make([]byte, 31))
	for name, bad := range map[string]string{
		"low-order eph": strings.Replace(h, s.Eph, zero, 1),
		"short eph":     strings.Replace(h, s.Eph, short, 1),
		"bad b64 eph":   strings.Replace(h, s.Eph, "!!!!", 1),
		"bad b64 nonce": strings.Replace(h, s.Nonce, "AAAA", 1),
		"other kdf":     strings.Replace(h, kdfNode, "hkdf-sha512", 1),
		"unknown field": strings.Replace(h, `"kdf"`, `"extra":1,"kdf"`, 1),
		"short wrapped": strings.Replace(h, s.Wrapped, s.Wrapped[:8], 1),
		"unpadded b64":  strings.Replace(h, s.Eph, strings.TrimRight(s.Eph, "="), 1),
	} {
		if _, err := OpenNode(join(bad, body), a.priv); err == nil {
			t.Fatalf("%s opened", name)
		}
	}
	// A malformed node slot is a format error, as for "frase".
	if _, err := OpenNode(join(strings.Replace(h, s.Eph, zero[:4], 1), body), a.priv); !errors.Is(err, ErrFormat) {
		t.Fatal("short eph is not a format error")
	}
	// A malformed node slot does not stop the passphrase from opening the file.
	if err := f.AddFrase(pass, rand.Reader); err != nil {
		t.Fatal(err)
	}
	h2, body2 := split(sealT(t, f))
	if _, err := Open(join(strings.Replace(h2, s.Eph, "!!!!", 1), body2), pass); err != nil {
		t.Fatalf("passphrase refused because of a malformed node slot: %v", err)
	}
}

func signer(t *testing.T) (priv, pub []byte) {
	t.Helper()
	priv, pub, err := GenerateSigner(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv, pub
}

func TestSignAndVerify(t *testing.T) {
	a := newNode(t)
	sp, sv := signer(t)
	f, _ := NewNode(sample(), a.pub, rand.Reader)
	if err := f.AddFrase(pass, rand.Reader); err != nil {
		t.Fatal(err)
	}
	raw := sealT(t, f)
	if err := Verify(raw, sv); !errors.Is(err, ErrSignature) {
		t.Fatalf("unsigned file verified: %v", err)
	}
	signed, err := Sign(raw, sp)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(signed, sv); err != nil {
		t.Fatal(err)
	}
	g, err := OpenNode(signed, a.priv)
	if err != nil {
		t.Fatal(err)
	}
	sameBlocks(t, g.Blocks)
	if _, err := Open(signed, pass); err != nil {
		t.Fatalf("signed file with the passphrase: %v", err)
	}
	// Signing again replaces the signature: still one slot.
	twice, err := Sign(signed, sp)
	if err != nil || !bytes.Equal(twice, signed) {
		t.Fatalf("signing twice changed the file: %v", err)
	}
	// Sealing again changes the body nonce: the old signature does not hold.
	again := sealT(t, g)
	if err := Verify(again, sv); !errors.Is(err, ErrSignature) {
		t.Fatalf("stale signature verified: %v", err)
	}
	if s2, err := Sign(again, sp); err != nil || Verify(s2, sv) != nil {
		t.Fatal("signing again after sealing")
	}
	_, otherPub := signer(t)
	if err := Verify(signed, otherPub); !errors.Is(err, ErrSignature) {
		t.Fatalf("wrong signer accepted: %v", err)
	}
	if err := Verify(signed, sv[:5]); !errors.Is(err, ErrSignerKey) {
		t.Fatal("bad signer key size")
	}
	if _, err := Sign(signed, sp[:5]); !errors.Is(err, ErrSignerKey) {
		t.Fatal("bad private signer key size")
	}
	// Every byte of the signed file is covered.
	for i := range signed {
		bad := bytes.Clone(signed)
		bad[i] ^= 1
		if err := Verify(bad, sv); err == nil {
			t.Fatalf("a flipped bit at %d verified", i)
		}
	}
	if err := Verify(signed[:len(signed)-1], sv); err == nil {
		t.Fatal("truncated file verified")
	}
	// Stripping the signature is detected.
	unsigned, sigs, err := withoutSig(signed)
	if err != nil || len(sigs) != 1 || !bytes.Equal(unsigned, raw) {
		t.Fatal("withoutSig")
	}
	if err := Verify(unsigned, sv); !errors.Is(err, ErrSignature) {
		t.Fatal("stripped signature")
	}
	// Two signature slots: refused.
	h, body := split(signed)
	ss := sigs[0]
	two := strings.Replace(h, string(ss), string(ss)+","+string(ss), 1)
	if err := Verify(join(two, body), sv); !errors.Is(err, ErrSignature) {
		t.Fatalf("two signatures: %v", err)
	}
	for name, bad := range map[string]string{
		"other alg":     strings.Replace(h, `"alg":"ed25519"`, `"alg":"ed448"`, 1),
		"unknown field": strings.Replace(h, `"alg"`, `"x":1,"alg"`, 1),
		"bad b64":       strings.Replace(h, `"sig":"`, `"sig":"!!`, 1),
	} {
		if err := Verify(join(bad, body), sv); !errors.Is(err, ErrSignature) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, err := Sign(unsigned[:4], sp); !errors.Is(err, ErrFormat) {
		t.Fatal("sign a non-file")
	}
}

// A file with a passphrase slot, node slots and a signature still opens in the
// browser with the passphrase, byte-compatible with the Go reader.
func TestNodeSlotsInBrowser(t *testing.T) {
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	a, b := newNode(t), newNode(t)
	sp, sv := signer(t)
	f, _ := New(sample(), pass, rand.Reader)
	_ = f.AddNode(a.pub, rand.Reader)
	_ = f.AddNode(b.pub, rand.Reader)
	signed, err := Sign(sealT(t, f), sp)
	if err != nil || Verify(signed, sv) != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "brot.9x")
	if err := os.WriteFile(path, signed, 0o600); err != nil {
		t.Fatal(err)
	}
	mjs, _ := filepath.Abs("web/ninex.mjs")
	script := `import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
const { open } = await import(pathToFileURL(process.argv[1]));
const o = await open(new Uint8Array(readFileSync(process.argv[2])), process.argv[3]);
console.log(o.version, Object.keys(o.blocks).sort().join(","));`
	out, err := exec.Command(nodeBin, "--input-type=module", "-e", script, mjs, path, pass).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "2 life,obs/ab,trajectoria" {
		t.Fatalf("browser open: %v %s", err, out)
	}
	for _, n := range []node{a, b} {
		if _, err := OpenNode(signed, n.priv); err != nil {
			t.Fatal(err)
		}
	}
}

func FuzzNodeAndSignature(f *testing.F) {
	var a node
	a.priv, a.pub, _ = GenerateNodeKey(rand.Reader)
	sp, sv, _ := GenerateSigner(rand.Reader)
	g, _ := NewNode(sample(), a.pub, rand.Reader)
	_ = g.AddFrase(pass, rand.Reader)
	raw, _ := g.Seal(rand.Reader)
	signed, _ := Sign(raw, sp)
	f.Add(signed)
	f.Add(raw)
	f.Add([]byte("9X02"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if g, err := OpenNode(b, a.priv); err == nil && g.KeyID == "" {
			t.Fatal("opened without key id")
		}
		_, _ = Open(b, pass)
		if err := Verify(b, sv); err == nil {
			s, err := Sign(b, sp)
			if err != nil || Verify(s, sv) != nil {
				t.Fatal("a verified file does not sign again")
			}
		}
	})
}
