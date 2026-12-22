package caixa

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

func TestCaixa(t *testing.T) {
	k, err := Nova(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	s1, _ := k.Tanca([]byte("secret"), []byte("ad"))
	s2, _ := k.Tanca([]byte("secret"), []byte("ad"))
	if bytes.Equal(s1, s2) || bytes.Contains(s1, []byte("secret")) {
		t.Fatal("el nonce no és aleatori o el text es veu")
	}
	if d, err := k.Obre(s1, []byte("ad")); err != nil || string(d) != "secret" {
		t.Fatal(err)
	}
	for _, c := range []struct {
		s, ad []byte
	}{{s1, []byte("altra")}, {append(bytes.Clone(s1[:len(s1)-1]), s1[len(s1)-1]^1), []byte("ad")}, {s1[:10], []byte("ad")}} {
		if _, err := k.Obre(c.s, c.ad); !errors.Is(err, identitat.ErrCaixa) {
			t.Errorf("%v", err)
		}
	}
	altra, _ := Nova(bytes.Repeat([]byte{8}, 32))
	if _, err := altra.Obre(s1, []byte("ad")); !errors.Is(err, identitat.ErrCaixa) {
		t.Error("una altra clau l'obre")
	}
	if _, err := Nova(make([]byte, 16)); err == nil {
		t.Error("clau de 16 bytes")
	}
	dir := t.TempDir()
	f := filepath.Join(dir, "clau")
	os.WriteFile(f, []byte(strings.Repeat("ab", 32)+"\n"), 0o400)
	if _, err := DelFitxer(f); err != nil {
		t.Fatal(err)
	}
	os.Chmod(f, 0o644)
	if _, err := DelFitxer(f); err == nil || !strings.Contains(err.Error(), "altres") {
		t.Fatalf("fitxer llegible per altres: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "mala"), []byte("no-hex"), 0o400)
	if _, err := DelFitxer(filepath.Join(dir, "mala")); err == nil {
		t.Fatal("clau no hexadecimal")
	}
}

// systemd shows a credential as 0440 when the unit has User= (the group bit is
// the mask of the ACL): found in the rehearsal of the E21b on Ubuntu 26.04.
func TestDelFitxerCredencial(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "clau")
	if err := os.WriteFile(f, []byte(strings.Repeat("ab", 32)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		dir  string
		mode os.FileMode
		ok   bool
	}{
		{dir, 0o440, true},
		{dir + "/", 0o440, true},
		{dir, 0o460, false},
		{dir, 0o444, false},
		{"", 0o440, false},
		{filepath.Dir(dir), 0o440, false},
	} {
		if err := os.Chmod(f, c.mode); err != nil {
			t.Fatal(err)
		}
		t.Setenv("CREDENTIALS_DIRECTORY", c.dir)
		if _, err := DelFitxer(f); (err == nil) != c.ok {
			t.Errorf("CREDENTIALS_DIRECTORY=%q %o: %v", c.dir, c.mode, err)
		}
	}
}
