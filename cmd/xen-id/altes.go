//go:build !js

package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/qtorb/9xadn/identitat"
	"github.com/qtorb/9xadn/web"
)

// The switch of the public sign-ups (B3 of doc 33, point 7) is one small
// file. Sign-ups are open only while it holds exactly the word below; a
// file that is missing, that cannot be read, that is not a regular file or
// that says anything else means closed. The server reads it at every
// request of a sign-up, so the command takes effect at the next one and
// nothing is restarted. Nothing creates the file open: after an install,
// sign-ups are closed.
const (
	altesObertes = "obertes\n"
	altesMida    = 64
)

// altesFitxer answers identitat.Config.Altes from the file at name.
func altesFitxer(name string) func() bool {
	return func() bool {
		if name == "" {
			return false
		}
		fi, err := os.Lstat(name)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > altesMida {
			return false
		}
		b, err := os.ReadFile(name)
		return err == nil && string(b) == altesObertes
	}
}

// potObrir is web.PotObrir; a test of the switch itself replaces it.
var potObrir = web.PotObrir

// altes is the command: xen-id altes obre|tanca|estat --fitxer F.
func altes(verb, name string, stdout, stderr io.Writer) int {
	switch verb {
	case "estat":
		if altesFitxer(name)() {
			fmt.Fprintln(stdout, "altes: obertes")
		} else {
			fmt.Fprintln(stdout, "altes: tancades")
		}
		return 0
	case "tanca":
		// Removing it is enough, and it cannot be left half written.
		if err := os.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			return falla(stderr, "altes", err)
		}
		fmt.Fprintln(stdout, "altes: tancades")
		return 0
	case "obre":
		// Not while the page of the sign-up shows a notice that is a draft
		// or has no policy to link to (review of PR 204).
		if err := potObrir(); err != nil {
			fmt.Fprintln(stderr, "xen-id: altes: no s'obren:", err)
			return 1
		}
		// Written whole under another name and renamed: the server never
		// reads half a word. Readable by the server's user, written by
		// whoever runs the command.
		tmp := name + ".nou"
		if err := os.WriteFile(tmp, []byte(altesObertes), 0o644); err != nil {
			return falla(stderr, "altes", err)
		}
		if err := os.Rename(tmp, name); err != nil {
			os.Remove(tmp)
			return falla(stderr, "altes", err)
		}
		fmt.Fprintln(stdout, "altes: obertes")
		return 0
	}
	fmt.Fprintln(stderr, us)
	return 2
}

// The places a sign-up may take (B1 of doc 33) come from a file, read once
// at start: the first word of each line is a place. Lines that start with #
// and empty lines are skipped, so the list «place → motor» of xen-api reads
// the same here. A wrong line is an error: xen-id does not start with part
// of the list. Only b01 to b99 are kept: any other place of the list, like
// the one of the Xen #1, is never given in a sign-up (identitat.PlacaAlta).
const (
	placesMida = 64 << 10
	placesMax  = 256
)

func nomPlaca(s string) bool {
	if len(s) == 0 || len(s) > 8 || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func llegeixPlaces(name string) ([]string, error) {
	if !filepath.IsAbs(name) {
		return nil, errors.New("el fitxer de places ha de ser un camí absolut")
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, errors.New("no es pot obrir")
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return nil, errors.New("no és un fitxer")
	}
	if fi.Mode().Perm()&0o022 != 0 {
		return nil, errors.New("el fitxer el pot escriure algú més que el seu propietari")
	}
	raw, err := io.ReadAll(io.LimitReader(f, placesMida+1))
	if err != nil || len(raw) > placesMida {
		return nil, errors.New("massa gran o il·legible")
	}
	var places []string
	vist := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := strings.Fields(line)[0]
		switch {
		case !nomPlaca(p):
			return nil, fmt.Errorf("línia %d: la plaça ha de ser una lletra minúscula seguida de fins a set lletres minúscules o xifres", n)
		case vist[p]:
			return nil, fmt.Errorf("línia %d: plaça repetida", n)
		case len(places) == placesMax:
			return nil, errors.New("massa places")
		}
		vist[p] = true
		if identitat.PlacaAlta(p) {
			places = append(places, p)
		}
	}
	if sc.Err() != nil {
		return nil, errors.New("il·legible")
	}
	return places, nil
}
