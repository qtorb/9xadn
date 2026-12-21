// Package argon2id is the Hash port of identitat: Argon2id with 64 MiB, 3
// passes and 1 lane (doc 20 annex A), at most 4 at a time (doc 21 §4.3),
// because each one takes 64 MiB and without a bound a burst of false
// sign-ins would exhaust the memory.
package argon2id

import (
	"fmt"

	"golang.org/x/crypto/argon2"
)

// The parameters of doc 20 annex A.
const (
	Memoria   = 64 * 1024 // KiB
	Passades  = 3
	Fils      = 1
	Longitud  = 32
	Concurren = 4
)

// Hash implements identitat.Hash.
type Hash struct {
	sem       chan struct{}
	mem, pass uint32
	dins      func(int32) // tests: called with +1 and -1 around each hash
}

// Nou returns the hash with the parameters of the annex.
func Nou() *Hash { return &Hash{sem: make(chan struct{}, Concurren), mem: Memoria, pass: Passades} }

// Lleuger returns a hash with small parameters, for tests only.
func Lleuger() *Hash { return &Hash{sem: make(chan struct{}, Concurren), mem: 64, pass: 1} }

func (h *Hash) Deriva(secret, sal []byte) []byte {
	h.sem <- struct{}{}
	defer func() { <-h.sem }()
	if h.dins != nil {
		h.dins(1)
		defer h.dins(-1)
	}
	return argon2.IDKey(secret, sal, h.pass, h.mem, Fils, Longitud)
}

func (h *Hash) Nom() string { return fmt.Sprintf("argon2id-m%d-t%d-p%d", h.mem, h.pass, Fils) }
