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
)

// The closed list «account → motor» (P1, doc 31 §2): which Xen each account
// sees. It is a file of root that only the user of xen-api reads, one line
// per Xen:
//
//	<reference of the account, 16 hex>  <socket of its motor>
//
// Lines that start with # and empty lines are skipped. The list is read once,
// at start: xen-api is restarted to read it again. Nothing of a request
// chooses the Xen: it comes out of the session.

const (
	maxLlista = 64 << 10 // bytes of the file
	maxXens   = 256      // lines of the list
)

// llegeixLlista reads and checks the list at name. Every socket must be an
// absolute, clean path inside dir, the folder of the motors. A list that is
// empty or wrong in any line is an error: xen-api does not start with part
// of it. An error names the line, never an account.
func llegeixLlista(name, dir string) (map[string]string, error) {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || dir == "/" {
		return nil, errors.New("la carpeta dels motors ha de ser un camí absolut i net")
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
	// Only its owner may write it: a list that the group or anyone can
	// change is not closed.
	if fi.Mode().Perm()&0o022 != 0 {
		return nil, errors.New("el fitxer el pot escriure algú més que el seu propietari")
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxLlista+1))
	if err != nil || len(raw) > maxLlista {
		return nil, errors.New("massa gran o il·legible")
	}
	xens, sockets := map[string]string{}, map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		bad := func(why string) (map[string]string, error) {
			return nil, fmt.Errorf("línia %d: %s", n, why)
		}
		f := strings.Fields(line)
		if len(f) != 2 {
			return bad("hi ha d'haver dues paraules: la referència del compte i el socket del motor")
		}
		ref, sock := f[0], f[1]
		switch {
		case !refCompte(ref):
			return bad("la referència del compte ha de tenir 16 xifres hexadecimals en minúscula")
		case xens[ref] != "":
			return bad("compte repetit")
		case !socketNet(sock) || !strings.HasPrefix(sock, dir+"/"):
			return bad("el socket ha de ser un camí absolut i net dins de la carpeta dels motors")
		case sockets[sock]:
			return bad("socket repetit")
		case len(xens) >= maxXens:
			return bad("massa Xens")
		}
		xens[ref], sockets[sock] = sock, true
	}
	if sc.Err() != nil {
		return nil, errors.New("il·legible")
	}
	if len(xens) == 0 {
		return nil, errors.New("la llista és buida")
	}
	return xens, nil
}
