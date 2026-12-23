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

// The closed list «place → motor» (B1, doc 33 §1): which motor each place
// is. The places are made once, by the installer, and the list never changes
// after: signing up only takes a free place, which xen-id keeps and says
// with the session. It is a file of root that only xen-api reads, one line
// per place:
//
//	<place, e.g. b07>  <socket of its motor>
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
// of it.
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
			return bad("hi ha d'haver dues paraules: la plaça i el socket del seu motor")
		}
		ref, sock := f[0], f[1]
		switch {
		case !nomPlaca(ref):
			return bad("la plaça ha de ser una lletra minúscula seguida de fins a set lletres minúscules o xifres")
		case xens[ref] != "":
			return bad("plaça repetida")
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
