// Package caixa is the Caixa port of identitat: AES-256-GCM with the server
// key, read from a file outside the database (a systemd credential, 0400;
// doc 20 §4.4). The nonce is random and goes before the ciphertext.
package caixa

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/qtorb/9xadn/identitat"
)

// Caixa implements identitat.Caixa.
type Caixa struct{ aead cipher.AEAD }

// Nova builds the box from a 32-byte key.
func Nova(clau []byte) (*Caixa, error) {
	if len(clau) != 32 {
		return nil, errors.New("caixa: la clau ha de tenir 32 bytes")
	}
	b, err := aes.NewCipher(clau)
	if err != nil {
		return nil, err
	}
	a, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	return &Caixa{aead: a}, nil
}

// DelFitxer reads the key as 64 hex characters from path. It refuses a file
// that others can read.
//
// A systemd credential is the exception for the group bit: with User=, systemd
// leaves it to root:root and gives the service its access with an ACL, so its
// mode reads 0440 (the mask), and only root and the service can read it.
func DelFitxer(path string) (*Caixa, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	vetat := os.FileMode(0o077)
	if d := os.Getenv("CREDENTIALS_DIRECTORY"); d != "" && filepath.Dir(path) == filepath.Clean(d) {
		vetat = 0o037
	}
	if st.Mode().Perm()&vetat != 0 {
		return nil, fmt.Errorf("caixa: %s es pot llegir per altres (permisos %o)", path, st.Mode().Perm())
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	clau, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil {
		return nil, errors.New("caixa: la clau no és hexadecimal")
	}
	return Nova(clau)
}

func (c *Caixa) Tanca(dades, ad []byte) ([]byte, error) {
	n := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(n); err != nil {
		return nil, err
	}
	return c.aead.Seal(n, n, dades, ad), nil
}

func (c *Caixa) Obre(segell, ad []byte) ([]byte, error) {
	n := c.aead.NonceSize()
	if len(segell) < n+c.aead.Overhead() {
		return nil, identitat.ErrCaixa
	}
	d, err := c.aead.Open(nil, segell[:n], segell[n:], ad)
	if err != nil {
		return nil, identitat.ErrCaixa
	}
	return d, nil
}
