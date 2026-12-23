//go:build !js

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/qtorb/9xadn/adapter/comptes/sqlite"
	"github.com/qtorb/9xadn/identitat"
)

// The orders between xen-id and the task of the server that pauses and
// empties places (B6 of doc 33). They run with the user of xen-id, next to
// the server. They say a place and the reference of its account, which is random.

func obreFeines(db string) (*identitat.Servei, *sqlite.Comptes, error) {
	if _, err := os.Stat(db); err != nil { // Obre would make an empty one
		return nil, nil, errors.New("la base no hi és")
	}
	c, err := sqlite.Obre(db)
	if err != nil {
		return nil, nil, err
	}
	return identitat.Nou(identitat.Ports{Comptes: c, Rellotge: rellotgeFeines{}}, identitat.Config{}), c, nil
}

// araProva names the environment variable with the time of the orders of the
// task in a test build (-ldflags -X). In the real program it is empty and the
// environment is not read.
var araProva = ""

type rellotgeFeines struct{ rellotge }

func (r rellotgeFeines) Ara() int64 {
	if araProva != "" {
		if t, err := strconv.ParseInt(os.Getenv(araProva), 10, 64); err == nil {
			return t
		}
	}
	return r.rellotge.Ara()
}

// feines prints one line for each thing to do: «pausa bNN REF» or
// «buida bNN REF», with the reference of the account.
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
		fmt.Fprintln(stdout, verb, f.Placa, f.Ref)
	}
	return 0
}

// venciments closes the accounts whose 7 days are over.
func venciments(db string, stderr io.Writer) int {
	s, c, err := obreFeines(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	if err := s.TancaVencuts(); err != nil {
		return falla(stderr, "venciments", err)
	}
	return 0
}

// reprograma starts the wait again of the erasures in progress, after a copy
// of the server was restored. The server sends the mails.
func reprograma(db string, stdout, stderr io.Writer) int {
	s, c, err := obreFeines(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	n, err := s.Reprograma()
	if err != nil {
		return falla(stderr, "reprograma", err)
	}
	fmt.Fprintf(stdout, "Esborrats tornats a programar: %d.\n", n)
	return 0
}

// uidRebut is who must own the receipt of an emptied place: root. Only a
// test build changes it (-ldflags -X).
var uidRebut = "0"

// llegeixRebut takes the receipt that the task leaves once it has seen the
// folder of a place empty: one line, «bNN REF». xen-id cannot make one: the
// file must be of root, and writable by nobody else.
func llegeixRebut(cami, placa string) (ref string, err error) {
	f, err := os.OpenFile(cami, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", errors.New("sense rebut")
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return "", err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o022 != 0 || strconv.FormatUint(uint64(st.Uid), 10) != uidRebut {
		return "", errors.New("el rebut no és de root")
	}
	b, err := io.ReadAll(io.LimitReader(f, 64))
	if err != nil {
		return "", err
	}
	ref, ok = strings.CutPrefix(string(b), placa+" ")
	if ref, ok2 := strings.CutSuffix(ref, "\n"); ok && ok2 && len(ref) == 16 {
		return ref, nil
	}
	return "", errors.New("el rebut no és d'aquesta plaça")
}

// feinaFeta is the answer of the task: pausada, or buidada with its receipt.
func feinaFeta(cmd, db, placa, rebut string, stdout, stderr io.Writer) int {
	ref := ""
	if cmd == "buidada" {
		var err error
		if ref, err = llegeixRebut(rebut, placa); err != nil {
			return falla(stderr, "rebut", err)
		}
	}
	s, c, err := obreFeines(db)
	if err != nil {
		return falla(stderr, "obre", err)
	}
	defer c.Tanca()
	f := s.Pausada
	if cmd == "buidada" {
		f = func(placa string) error { return s.Buidada(placa, ref) }
	}
	if err := f(placa); err != nil {
		return falla(stderr, cmd, err)
	}
	fmt.Fprintln(stdout, cmd, placa)
	return 0
}
