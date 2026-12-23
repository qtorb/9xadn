//go:build !js

package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/qtorb/9xadn/adapter/comptes/sqlite"
	"github.com/qtorb/9xadn/identitat"
)

// The three orders between xen-id and the task of the server that pauses and
// empties places (B6 of doc 33). They run with the user of xen-id, next to
// the server. They say a place and nothing else of its account.

func obreFeines(db string) (*identitat.Servei, *sqlite.Comptes, error) {
	if _, err := os.Stat(db); err != nil { // Obre would make an empty one
		return nil, nil, errors.New("la base no hi és")
	}
	c, err := sqlite.Obre(db)
	if err != nil {
		return nil, nil, err
	}
	return identitat.Nou(identitat.Ports{Comptes: c, Rellotge: rellotge{}}, identitat.Config{}), c, nil
}

// feines prints one line for each thing to do: «pausa bNN» or «buida bNN».
func feines(db string, stdout, stderr io.Writer) int {
	s, c, err := obreFeines(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	fs, err := s.Feines()
	if err != nil {
		return falla(stderr, "feines", err)
	}
	for _, f := range fs {
		verb := "pausa"
		if f.Buida {
			verb = "buida"
		}
		fmt.Fprintln(stdout, verb, f.Placa)
	}
	return 0
}

// feinaFeta is the answer of the task: pausada or buidada.
func feinaFeta(cmd, db, placa string, stdout, stderr io.Writer) int {
	s, c, err := obreFeines(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	f := s.Pausada
	if cmd == "buidada" {
		f = s.Buidada
	}
	if err := f(placa); err != nil {
		return falla(stderr, cmd, err)
	}
	fmt.Fprintln(stdout, cmd, placa)
	return 0
}
