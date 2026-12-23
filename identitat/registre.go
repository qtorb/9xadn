package identitat

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Entrada is one step of the security log (doc 20 §10.1.7, doc 21 §1.6 R):
// each entry carries the hash of the one before, so deleting or changing a
// step shows. It never holds a password, a code, a token or an address: the
// account appears by its random reference.
type Entrada struct {
	N        int64
	Ara      int64
	Tipus    string
	Compte   string // Compte.Ref, or "" when there is no account
	IP       string
	Resultat string
	// Vegades is how many requests the entry stands for, when it is more
	// than one: the tries against addresses with no account are written as
	// one entry per kind and hour, not one per request (S3 of the
	// independent review). Left out when zero, so older entries keep their hash.
	Vegades int `json:",omitempty"`
	Prev    string
	Hash    string
}

// hashEntrada is SHA-256 over the canonical JSON of the entry without Hash.
func hashEntrada(e Entrada) string {
	e.Hash = ""
	b, _ := json.Marshal(e)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// encadena fills N, Prev and Hash after the last entry, if there is one.
func encadena(e Entrada, darrera *Entrada) Entrada {
	e.N, e.Prev = 1, ""
	if darrera != nil {
		e.N, e.Prev = darrera.N+1, darrera.Hash
	}
	e.Hash = hashEntrada(e)
	return e
}

// VerificaRegistre checks that the log is one unbroken chain from entry 1.
func VerificaRegistre(r []Entrada) error {
	prev := ""
	for i, e := range r {
		if e.N != int64(i+1) || e.Prev != prev || e.Hash != hashEntrada(e) {
			return fmt.Errorf("%w a l'entrada %d", ErrRegistre, i+1)
		}
		prev = e.Hash
	}
	return nil
}
