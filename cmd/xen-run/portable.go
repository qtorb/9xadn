package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/app"
)

// portable runs the two commands of the portable copy (E17):
//
//	xen-run exporta --xen ID --out FILE   (passphrase: first line of stdin)
//	xen-run importa --in FILE             (passphrase: first line of stdin)
//
// The passphrase is never an option, so it is not in the process list or the
// shell history. exporta never overwrites a file; importa never overwrites a Xen.
func portable(cmd string, args []string, stdout, stderr io.Writer, e env) int {
	fl := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	dataDir := fl.String("data", defaultData(), "data folder")
	xenID := fl.String("xen", "", "XenID")
	out := fl.String("out", "", ".9x to write")
	in := fl.String("in", "", ".9x to read")
	err := fl.Parse(args)
	if err != nil || fl.NArg() != 0 || *dataDir == "" ||
		(cmd == "exporta" && (*xenID == "" || *out == "" || *in != "")) ||
		(cmd == "importa" && (*in == "" || *out != "" || *xenID != "")) {
		fmt.Fprintln(stderr, "xen-run: usage (exporta --data DIR --xen ID --out FILE | importa --data DIR --in FILE; the passphrase is the first line of stdin)")
		return 2
	}
	pass, err := readPass(e.stdin)
	if err != nil {
		return code(stderr, "bad_passphrase", "at least 12 characters, on the first line of stdin")
	}
	j, err := files.Open(*dataDir)
	if err != nil {
		return fail(stderr, err)
	}
	defer j.Close()
	if cmd == "exporta" {
		v, err := app.Exportar(j, ninex.Archive{}, *xenID, pass, func(raw []byte) error { return writeNew(*out, raw) })
		if err != nil {
			return failPortable(stderr, err)
		}
		fmt.Fprintf(stdout, "còpia 9X02 desada · registre %s\n", v)
		return 0
	}
	raw, err := readSmall(*in, ninex.MaxFile)
	if err != nil {
		return code(stderr, "unreadable", "")
	}
	id, v, err := app.Importar(j, ninex.Archive{}, raw, pass)
	if err != nil {
		return failPortable(stderr, err)
	}
	fmt.Fprintln(stdout, id)
	fmt.Fprintf(stdout, "importat · registre %s · comprova'l amb: xen-run verify --xen %s\n", v, id)
	return 0
}

// readPass reads the first line of r, without its line ending.
func readPass(r io.Reader) (string, error) {
	if r == nil {
		return "", errors.New("no stdin")
	}
	line, err := bufio.NewReaderSize(r, ninex.MaxPass+2).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	if len(line) > ninex.MaxPass || len([]rune(line)) < ninex.MinPass {
		return "", ninex.ErrPass
	}
	return line, nil
}

// writeNew writes a file that must not exist, with mode 0600.
func writeNew(name string, raw []byte) (err error) {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if e := f.Close(); e != nil && err == nil {
			err = e
		}
		if err != nil {
			_ = os.Remove(name)
		}
	}()
	if _, err := f.Write(raw); err != nil {
		return err
	}
	return f.Sync()
}

func failPortable(stderr io.Writer, err error) int {
	switch {
	case errors.Is(err, os.ErrExist):
		return code(stderr, "exists", "the .9x file already exists: nothing was overwritten")
	case errors.Is(err, ninex.ErrLocked):
		return code(stderr, "locked", "wrong passphrase or damaged file")
	case errors.Is(err, ninex.ErrNoSlot):
		return code(stderr, "no_slot", "no slot this program can open")
	case errors.Is(err, ninex.ErrFormat):
		return code(stderr, "not_9x", "")
	case errors.Is(err, ninex.ErrPass):
		return code(stderr, "bad_passphrase", "at least 12 characters")
	case errors.Is(err, app.ErrOnlyLife):
		return code(stderr, "only_life", "a 9X01 copy holds a Life v1, not a Xen journal")
	case errors.Is(err, files.ErrBlock):
		return code(stderr, "unknown_block", "the copy has blocks this program does not know: nothing was imported")
	case errors.Is(err, files.ErrNotEmpty):
		return code(stderr, "busy", "a staging folder (.crea) is in the data folder: another crea or importa is running or crashed")
	}
	return fail(stderr, err)
}
