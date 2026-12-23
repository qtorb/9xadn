//go:build !js

package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/qtorb/9xadn/identitat"
)

// obertura records that a person is about to open the journal of a place,
// and leaves the mail to its owner in the queue. Who and why come on stdin,
// four lines (name and surname, persona or agent, the reason, the note): on
// the command line they would stay 90 days in the journal of the system.
// xen-obre opens nothing unless this ends with 0.
func obertura(db, placa string, m identitat.Correu, stdin io.Reader, stdout, stderr io.Writer) int {
	b, err := io.ReadAll(io.LimitReader(stdin, 4096))
	l := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if err != nil || len(l) != 4 || l[1] != "persona" && l[1] != "agent" {
		return falla(stderr, "obertura", identitat.ErrObertura)
	}
	s, c, err := obreFeines(db, m)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	err = s.AnotaObertura(placa, identitat.Obertura{Qui: l[0], Agent: l[1] == "agent", Motiu: l[2], Nota: l[3]})
	if errors.Is(err, identitat.ErrNoTrobat) {
		err = errors.New("la plaça no és de cap compte")
	}
	if err != nil {
		return falla(stderr, "obertura", err)
	}
	fmt.Fprintln(stdout, "anotada", placa)
	return 0
}
