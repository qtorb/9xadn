// Package identitat is the domain of the account server xen-id (E18, docs
// 20 and 21, CTO54): password, mandatory TOTP, recovery codes, sessions,
// limits, password reset with a second factor, the 7-day delayed recovery
// and the hash-chained security log.
//
// It holds only the rules. Time, entropy, storage, mail, the server key and
// the password hash come through the ports below, so every rule can be
// tested with a fixed clock. It imports neither net/http nor database/sql
// (doc 20 §7.1), and arch_test.go checks it.
package identitat

import "errors"

// Rellotge gives the current time in Unix seconds.
type Rellotge interface{ Ara() int64 }

// Atzar gives n random bytes (crypto/rand in production).
type Atzar interface{ Llegeix(n int) []byte }

// Hash is the slow password hash (Argon2id, doc 20 annex A). Nom names the
// algorithm and its parameters, and is stored with each hash.
type Hash interface {
	Deriva(secret, sal []byte) []byte
	Nom() string
}

// Caixa seals and opens the TOTP secrets with the server key, which lives
// outside the database (doc 20 §4.4). ad is authenticated, not secret.
type Caixa interface {
	Tanca(dades, ad []byte) ([]byte, error)
	Obre(segell, ad []byte) ([]byte, error)
}

// Comunes says whether a password is on the local list of common passwords.
type Comunes interface{ Comuna(contrasenya string) bool }

// Missatge is one mail. Vars may hold single-use tokens: an adapter puts
// them in the mail and never in a log.
type Missatge struct {
	Plantilla string
	A         string
	Vars      map[string]string
}

// Correu sends a mail.
type Correu interface{ Envia(m Missatge) error }

// Comptes stores the accounts and the security log. Desa checks the version:
// it stores c only if the stored version equals c.Versio (0 for a new
// account), and then the stored version is c.Versio+1.
//
// PerTestimoni returns the account that holds the token hash h, among the
// ones Compte.Testimonis lists, or ErrNoTrobat. An adapter keeps an index
// for it, written in the same step as Desa, so that a request of the app
// does not read every account (BUILDER212, B2 of doc 33).
type Comptes interface {
	Llegeix(id string) (Compte, error)
	PerTestimoni(h []byte) (Compte, error)
	Ids() ([]string, error)
	// Desa stores the account and, in the same step, its place: a place
	// is of the first account stored with it, and of no other (ErrPlaca).
	// Storing an account without its place does not free the place.
	Desa(c Compte) error
	// Esborra erases the account id if its stored version is versio
	// (ErrConflicte if not), with its tokens and its hold on its place, in
	// one step. The entries of the security log stay: they hold no address.
	Esborra(id string, versio int64) error
	// Neteja wipes from the storage the space of what was erased.
	Neteja() error
	// Places returns who has each place: place → id of the account. It is
	// kept apart from the accounts, and it rules: Llegeix and PerTestimoni
	// give each account the place written here, whatever the account says.
	Places() (map[string]string, error)
	Afegeix(e Entrada) error
	Darrera() (Entrada, bool, error)
	Registre() ([]Entrada, error)
	// RegistreDe returns the last max entries of the account with reference
	// ref, oldest first, without reading the entries of the others.
	RegistreDe(ref string, max int) ([]Entrada, error)
	// RegistreDes returns the entries of one kind written after des.
	RegistreDes(tipus string, des int64) ([]Entrada, error)
}

// Errors of the ports.
var (
	ErrNoTrobat   = errors.New("identitat: no trobat")
	ErrConflicte  = errors.New("identitat: versió desfasada")
	ErrPlaca      = errors.New("identitat: la plaça és d'un altre compte")
	ErrCaixa      = errors.New("identitat: segell no vàlid")
	ErrRegistre   = errors.New("identitat: registre trencat")
	ErrJaHiHa     = errors.New("identitat: ja hi ha un compte")
	ErrCorreu     = errors.New("identitat: adreça no vàlida")
	ErrTestimoni  = errors.New("identitat: enllaç no vàlid o caducat")
	ErrSessio     = errors.New("identitat: sessió no vàlida")
	ErrCredencial = errors.New("identitat: credencials incorrectes")
	ErrEstat      = errors.New("identitat: no es pot en aquest estat")
)
