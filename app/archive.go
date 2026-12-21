package app

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// Archive is the port of the portable copy .9x (06 §4): it seals named
// blocks with a passphrase and opens them again. The adapter is ninex.
type Archive interface {
	Seal(blocks map[string][]byte, pass string) ([]byte, error)
	Open(raw []byte, pass string) (map[string][]byte, error)
}

// Portable is the part of a journal that gives and takes a whole Xen as
// blocks, byte for byte (adapter/journal/files).
type Portable interface {
	Export(xenID string) (map[string][]byte, error)
	Import(blocks map[string][]byte) (xenID, version string, err error)
}

// ErrOnlyLife means the copy has a Life v1 and no journal: a 9X01 of the PWA.
var ErrOnlyLife = errors.New("app: the copy has a Life and no journal")

// Exportar seals a Xen and hands the bytes to save. It returns the version
// of the journal that was sealed.
func Exportar(j Portable, a Archive, xenID, pass string, save func([]byte) error) (string, error) {
	blocks, err := j.Export(xenID)
	if err != nil {
		return "", err
	}
	raw, err := a.Seal(blocks, pass)
	if err != nil {
		return "", err
	}
	if err := save(raw); err != nil {
		return "", err
	}
	sum := sha256.Sum256(blocks["trajectoria"]) // the version is the SHA-256 of trajectory.json
	return hex.EncodeToString(sum[:]), nil
}

// Importar opens a copy and writes its Xen into the journal.
func Importar(j Portable, a Archive, raw []byte, pass string) (xenID, version string, err error) {
	blocks, err := a.Open(raw, pass)
	if err != nil {
		return "", "", err
	}
	if _, ok := blocks["trajectoria"]; !ok && len(blocks) == 1 && blocks["life"] != nil {
		return "", "", ErrOnlyLife
	}
	return j.Import(blocks)
}
