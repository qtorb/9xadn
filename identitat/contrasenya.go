package identitat

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"strings"
	"unicode/utf8"
)

// The password rules of doc 20 §1.1: 12 to 128 characters, no composition
// rules, not on the local list of common passwords.
const (
	contrasenyaMin = 12
	contrasenyaMax = 128
)

// ErrContrasenya is a password the policy refuses; the message says why.
type ErrContrasenya struct {
	Motiu string
	// Tipus is a fixed code of the reason, for the app to say it in its
	// language: invalida, curta, llarga or comuna.
	Tipus string
}

func (e ErrContrasenya) Error() string { return "identitat: contrasenya refusada: " + e.Motiu }

// ComprovaContrasenya applies the policy.
func ComprovaContrasenya(c string, comunes Comunes) error {
	if !utf8.ValidString(c) {
		return ErrContrasenya{"no és text vàlid", "invalida"}
	}
	n := utf8.RuneCountInString(c)
	switch {
	case n < contrasenyaMin:
		return ErrContrasenya{"massa curta (mínim 12 caràcters)", "curta"}
	case n > contrasenyaMax:
		return ErrContrasenya{"massa llarga (màxim 128 caràcters)", "llarga"}
	case comunes.Comuna(strings.ToLower(c)):
		return ErrContrasenya{"és a la llista de contrasenyes comunes", "comuna"}
	}
	return nil
}

// NormalitzaCorreu gives the key of an address: trimmed and in lower case.
// It checks only the shape (one @, something on each side, no spaces or
// control characters, at most 254 bytes); the mail proves the rest.
func NormalitzaCorreu(c string) (string, error) {
	c = strings.ToLower(strings.TrimSpace(c))
	at := strings.IndexByte(c, '@')
	if len(c) > 254 || at < 1 || at != strings.LastIndexByte(c, '@') || at == len(c)-1 || !strings.Contains(c[at:], ".") {
		return "", ErrCorreu
	}
	for _, r := range c {
		if r <= ' ' || r == 0x7f || r == '<' || r == '>' || r == ',' || r == ';' || r == '"' {
			return "", ErrCorreu
		}
	}
	return c, nil
}

// Recovery codes (doc 20 §1.1 and annex A): 10 codes of 16 base32
// characters, 80 random bits each, shown once.
const (
	codisN      = 10
	codiBytes   = 10
	codiLletres = 16
)

// FormatCodi groups a code by four for display: ABCD-EFGH-IJKL-MNOP.
func FormatCodi(c string) string {
	if len(c) != codiLletres {
		return c
	}
	return c[0:4] + "-" + c[4:8] + "-" + c[8:12] + "-" + c[12:16]
}

// normalitzaCodi accepts a code with or without dashes or spaces, in any case.
func normalitzaCodi(c string) (string, bool) {
	c = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(c))
	if len(c) != codiLletres {
		return "", false
	}
	if _, err := b32.DecodeString(c); err != nil {
		return "", false
	}
	return c, true
}

// hashCodi is SHA-256 of the account's salt and the code. The codes carry 80
// random bits, so a fast hash is enough (BUILDER206).
func hashCodi(sal []byte, codi string) []byte {
	h := sha256.New()
	h.Write(sal)
	h.Write([]byte(codi))
	return h.Sum(nil)
}

// Tokens (sessions, links, the step between password and second factor):
// 256 random bits, base64url; the server keeps SHA-256 of the text.
const testimoniBytes = 32

func nouTestimoni(a Atzar) (string, []byte) {
	t := base64.RawURLEncoding.EncodeToString(a.Llegeix(testimoniBytes))
	return t, hashTestimoni(t)
}

func hashTestimoni(t string) []byte {
	s := sha256.Sum256([]byte(t))
	return s[:]
}

func igual(a, b []byte) bool { return len(a) > 0 && subtle.ConstantTimeCompare(a, b) == 1 }

// esTestimoni tells a well-formed token from anything else, before any lookup.
func esTestimoni(t string) bool {
	b, err := base64.RawURLEncoding.DecodeString(t)
	return err == nil && len(b) == testimoniBytes
}
