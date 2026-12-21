// Package contrasenyes is the Comunes port of identitat: a local list of
// common passwords, checked without sending anything to an outside service
// (doc 20 §1.1). comunes.txt holds, in lower case and in order of
// frequency, the first 10,000 entries of 12 to 128 printable ASCII
// characters of xato-net-10-million-passwords-1000000.txt from SecLists
// (MIT licence, see LLICENCIA.md). Shorter ones are refused by length
// anyway. BUILDER205.
package contrasenyes

import (
	_ "embed"
	"strings"
)

//go:embed comunes.txt
var comunes string

// Llista implements identitat.Comunes.
type Llista struct{ set map[string]struct{} }

// Nova loads the embedded list.
func Nova() *Llista {
	l := &Llista{set: map[string]struct{}{}}
	for _, p := range strings.Split(comunes, "\n") {
		if p != "" {
			l.set[p] = struct{}{}
		}
	}
	return l
}

// Mida is the number of entries.
func (l *Llista) Mida() int { return len(l.set) }

func (l *Llista) Comuna(c string) bool {
	_, ok := l.set[strings.ToLower(c)]
	return ok
}
