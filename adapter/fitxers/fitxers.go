//go:build !js

// Package fitxers és l'adaptador de l'òrgan de fitxers locals del Protocol de
// Brots .9x (PR 6): mira una carpeta personal d'origen i la compara amb una
// carpeta de destí, i copia només els fitxers nous o canviats que el
// propietari ha aprovat explícitament.
//
// Invariants (aprèsos de cmd/xen-casa, PR #211):
//   - Les dues carpetes s'obren amb os.Root: cap camí amb "..", absolut o
//     enllaç simbòlic que surti de l'arrel no hi pot accedir.
//   - Els enllaços simbòlics no se segueixen mai, ni a dins de l'arrel.
//   - Els fitxers ocults i sensibles (.git, .env, .ssh, claus privades,
//     node_modules, temporals...) es deixen fora per defecte, i qualsevol nom
//     que sembli un secret (perimetre.ConteSecret / ClauSensible) també.
//   - Només es proposen fitxers el contingut (SHA-256) dels quals és diferent
//     al destí: si tot és idèntic, no hi ha cap proposta.
//   - Mai no s'escriu sobre un fitxer del destí sense que la proposta ho
//     digui (substitució) i sense que el destí sigui encara exactament el que
//     es va ensenyar. L'escriptura és atòmica (temporal + rename dins l'arrel
//     del destí) i es verifica el SHA-256 després d'escriure.
//   - L'escaneig només llegeix noms, mides i resums; el contingut només es
//     llegeix per copiar, després del sí.
package fitxers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/qtorb/9xadn/perimetre"
)

const (
	MaxFitxers  = 20000   // fitxers mirats com a màxim a cada carpeta
	MaxBytes    = 2 << 30 // bytes d'un sol fitxer
	MaxEntrades = 200000  // entrades recorregudes com a màxim
	prefixTemp  = ".xen-tmp-"
)

var (
	ErrCarpetaNoValida = errors.New("fitxers: carpeta no valida")
	ErrCarpetesSolapen = errors.New("fitxers: les carpetes d'origen i desti no poden ser la mateixa ni estar l'una dins l'altra")
	ErrRutaNoSegura    = errors.New("fitxers: ruta relativa no segura")
	ErrCanviat         = errors.New("fitxers: el fitxer ha canviat des de la proposta")
	ErrDestiCanviat    = errors.New("fitxers: el desti ha canviat des de la proposta")
	ErrMassaGran       = errors.New("fitxers: carpeta massa gran per mirar-la sencera")
)

// Canvi és un fitxer de l'origen que falta o és diferent al destí.
type Canvi struct {
	Ruta        string `json:"ruta"` // relativa, amb "/"
	Mida        int64  `json:"mida"`
	SHA256      string `json:"sha256"`
	Substitueix bool   `json:"substitueix,omitempty"`  // al destí hi ha una versió diferent
	DestiSHA256 string `json:"desti_sha256,omitempty"` // resum del destí que se substituiria
}

// Pla és el resultat d'una mirada: què caldria copiar i què s'ha deixat fora.
type Pla struct {
	Canvis   []Canvi
	Bytes    int64
	Identics int
	Exclosos int
	Empremta string // SHA-256 de la llista de canvis (ruta, resum, destí)
}

// carpetesIgnorades són carpetes que no es miren mai.
var carpetesIgnorades = map[string]bool{
	"node_modules": true, "__pycache__": true, ".venv": true, "venv": true,
	"$recycle.bin": true, "system volume information": true,
}

// extensionsSensibles són extensions de claus i credencials.
var extensionsSensibles = []string{".pem", ".key", ".p12", ".pfx", ".kdbx", ".ppk", ".keystore", ".jks", ".9x", ".clau", ".asc", ".gpg"}

// nomsSensibles són noms de fitxer que solen contenir credencials.
var nomsSensibles = []string{"credentials", "credentials.json", "secrets", "secret", "id_rsa", "id_dsa", "id_ecdsa", "id_ed25519", ".netrc", "_netrc"}

// Ignorat diu si un nom d'entrada (un sol segment) es deixa fora per defecte.
func Ignorat(nom string) bool {
	low := strings.ToLower(nom)
	switch {
	case nom == "" || strings.HasPrefix(nom, "."):
		return true // ocults: .git, .env, .ssh, .config...
	case carpetesIgnorades[low]:
		return true
	case strings.HasPrefix(low, prefixTemp) || strings.HasSuffix(low, "~") || strings.HasSuffix(low, ".tmp") ||
		strings.HasSuffix(low, ".swp") || strings.HasSuffix(low, ".part") || strings.HasSuffix(low, ".crdownload"):
		return true
	case slices.Contains(nomsSensibles, low) || strings.HasPrefix(low, "secret"):
		return true
	case perimetre.ConteSecret(nom) || perimetre.ClauSensible(nom):
		return true
	}
	for _, ext := range extensionsSensibles {
		if strings.HasSuffix(low, ext) {
			return true
		}
	}
	for _, r := range nom {
		if unicode.IsControl(r) || r == '\\' || r == ':' {
			return true
		}
	}
	return false
}

// RutaSegura comprova una ruta relativa guardada en una proposta: segments
// locals, sense "..", sense absoluts i cap segment ignorat.
func RutaSegura(rel string) bool {
	if rel == "" || rel == "." || !fs.ValidPath(rel) || strings.Contains(rel, "\\") || path.IsAbs(rel) {
		return false
	}
	for _, seg := range strings.Split(rel, "/") {
		if Ignorat(seg) {
			return false
		}
	}
	return true
}

// resol torna la ruta absoluta i resolta d'una carpeta existent.
func resol(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", ErrCarpetaNoValida
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", ErrCarpetaNoValida
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", ErrCarpetaNoValida
	}
	fi, err := os.Stat(real)
	if err != nil || !fi.IsDir() {
		return "", ErrCarpetaNoValida
	}
	return real, nil
}

func dins(p, base string) bool {
	r, err := filepath.Rel(base, p)
	return err == nil && (r == "." || filepath.IsLocal(r))
}

// ComprovaCarpetes resol les dues carpetes i refusa que se solapin.
func ComprovaCarpetes(origen, desti string) (string, string, error) {
	o, err := resol(origen)
	if err != nil {
		return "", "", err
	}
	d, err := resol(desti)
	if err != nil {
		return "", "", err
	}
	if dins(o, d) || dins(d, o) {
		return "", "", ErrCarpetesSolapen
	}
	return o, d, nil
}

// fitxer és una entrada regular trobada.
type fitxer struct {
	mida int64
	sum  string
}

func sumaFitxer(root *os.Root, rel string) (string, int64, error) {
	f, err := root.Open(rel)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return "", 0, ErrRutaNoSegura
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return "", 0, err
	}
	if n > MaxBytes {
		return "", 0, ErrMassaGran
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// llista recorre una arrel sense seguir enllaços i torna els fitxers regulars
// no ignorats, amb el seu resum, i quants se n'han deixat fora.
func llista(root *os.Root) (map[string]fitxer, int, error) {
	out := map[string]fitxer{}
	exclosos, entrades := 0, 0
	err := fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == "." {
				return err
			}
			exclosos++
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if p == "." {
			return nil
		}
		entrades++
		if entrades > MaxEntrades {
			return ErrMassaGran
		}
		if Ignorat(d.Name()) || !RutaSegura(p) {
			exclosos++
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() { // enllaços, sockets, dispositius...
			exclosos++
			return nil
		}
		if len(out) >= MaxFitxers {
			return ErrMassaGran
		}
		sum, n, err := sumaFitxer(root, p)
		if err != nil {
			exclosos++
			return nil
		}
		out[p] = fitxer{mida: n, sum: sum}
		return nil
	})
	return out, exclosos, err
}

// paresSegurs comprova que cada carpeta pare de rel dins root és una carpeta
// real (no un enllaç ni un fitxer). Si algun pare no existeix, torna
// (false, nil): el fitxer és nou i els pares es crearan en copiar.
func paresSegurs(root *os.Root, rel string) (bool, error) {
	dir := path.Dir(rel)
	if dir == "." {
		return true, nil
	}
	cur := ""
	for _, seg := range strings.Split(dir, "/") {
		cur = path.Join(cur, seg)
		fi, err := root.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !fi.IsDir() {
			return false, ErrRutaNoSegura
		}
	}
	return true, nil
}

// llista recorre una arrel sense seguir enllaços i torna els fitxers regulars
func Escaneja(origen, desti string) (Pla, error) {
	o, d, err := ComprovaCarpetes(origen, desti)
	if err != nil {
		return Pla{}, err
	}
	ro, err := os.OpenRoot(o)
	if err != nil {
		return Pla{}, ErrCarpetaNoValida
	}
	defer ro.Close()
	rd, err := os.OpenRoot(d)
	if err != nil {
		return Pla{}, ErrCarpetaNoValida
	}
	defer rd.Close()
	fo, exO, err := llista(ro)
	if err != nil {
		return Pla{}, err
	}
	fd, exD, err := llista(rd)
	if err != nil {
		return Pla{}, err
	}
	pla := Pla{Exclosos: exO + exD}
	for _, rel := range slices.Sorted(maps.Keys(fo)) {
		src := fo[rel]
		if _, err := paresSegurs(rd, rel); err != nil {
			pla.Exclosos++
			continue
		}
		fi, err := rd.Lstat(rel)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			pla.Canvis = append(pla.Canvis, Canvi{Ruta: rel, Mida: src.mida, SHA256: src.sum})
		case err != nil:
			pla.Exclosos++
		case !fi.Mode().IsRegular():
			pla.Exclosos++ // un enllaç o carpeta al destí no se substitueix mai
		default:
			dst, ok := fd[rel]
			if !ok {
				s, _, err := sumaFitxer(rd, rel)
				if err != nil {
					pla.Exclosos++
					continue
				}
				dst = fitxer{sum: s}
			}
			if dst.sum == src.sum {
				pla.Identics++
				continue
			}
			pla.Canvis = append(pla.Canvis, Canvi{Ruta: rel, Mida: src.mida, SHA256: src.sum, Substitueix: true, DestiSHA256: dst.sum})
		}
		pla.Bytes += src.mida
	}
	pla.Empremta = Empremta(pla.Canvis)
	return pla, nil
}

// Empremta és el SHA-256 de la llista ordenada de canvis.
func Empremta(cs []Canvi) string {
	h := sha256.New()
	cs = slices.Clone(cs)
	slices.SortFunc(cs, func(a, b Canvi) int { return strings.Compare(a.Ruta, b.Ruta) })
	for _, c := range cs {
		fmt.Fprintf(h, "%q %d %s %t %s\n", c.Ruta, c.Mida, c.SHA256, c.Substitueix, c.DestiSHA256)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Resultat diu com ha acabat un fitxer aprovat.
type Resultat struct {
	Ruta   string
	Copiat bool
	Motiu  string // "" si s'ha copiat; si no, per què s'ha saltat
}

// Copia copia els canvis aprovats d'origen a destí. Cada fitxer es torna a
// comprovar: l'origen ha de tenir encara el resum aprovat i el destí ha de
// ser exactament com es va ensenyar (absent, o amb el resum anterior). Un
// fitxer que ha canviat es salta, mai no s'escriu a cegues. atura, si no és
// nil, es crida abans de cada fitxer; si torna error, la còpia s'atura.
func Copia(origen, desti string, canvis []Canvi, atura func() error) ([]Resultat, error) {
	o, d, err := ComprovaCarpetes(origen, desti)
	if err != nil {
		return nil, err
	}
	ro, err := os.OpenRoot(o)
	if err != nil {
		return nil, ErrCarpetaNoValida
	}
	defer ro.Close()
	rd, err := os.OpenRoot(d)
	if err != nil {
		return nil, ErrCarpetaNoValida
	}
	defer rd.Close()
	var out []Resultat
	for _, c := range canvis {
		if atura != nil {
			if err := atura(); err != nil {
				return out, err
			}
		}
		r := Resultat{Ruta: c.Ruta}
		if err := unFitxer(ro, rd, c); err != nil {
			r.Motiu = motiu(err)
		} else {
			r.Copiat = true
		}
		out = append(out, r)
	}
	return out, nil
}

func motiu(err error) string {
	switch {
	case errors.Is(err, ErrCanviat):
		return "canviat_des_de_la_proposta"
	case errors.Is(err, ErrDestiCanviat):
		return "desti_canviat"
	case errors.Is(err, ErrRutaNoSegura):
		return "ruta_no_segura"
	}
	return "no_copiat"
}

func creaPares(root *os.Root, rel string) error {
	dir := path.Dir(rel)
	if dir == "." {
		return nil
	}
	cur := ""
	for _, seg := range strings.Split(dir, "/") {
		cur = path.Join(cur, seg)
		fi, err := root.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			if err := root.Mkdir(cur, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
			fi, err = root.Lstat(cur)
		}
		if err != nil {
			return err
		}
		if !fi.IsDir() {
			return ErrRutaNoSegura
		}
	}
	return nil
}

func unFitxer(ro, rd *os.Root, c Canvi) (err error) {
	if !RutaSegura(c.Ruta) {
		return ErrRutaNoSegura
	}
	if ok, err := paresSegurs(ro, c.Ruta); err != nil || !ok {
		return ErrCanviat
	}
	fi, err := ro.Lstat(c.Ruta)
	if err != nil || !fi.Mode().IsRegular() {
		return ErrCanviat
	}
	in, err := ro.Open(c.Ruta)
	if err != nil {
		return ErrCanviat
	}
	defer in.Close()
	if fi, err := in.Stat(); err != nil || !fi.Mode().IsRegular() {
		return ErrCanviat
	}

	// Estat actual del destí.
	if err := creaPares(rd, c.Ruta); err != nil {
		return err
	}
	dfi, derr := rd.Lstat(c.Ruta)
	switch {
	case errors.Is(derr, fs.ErrNotExist):
		if c.Substitueix {
			return ErrDestiCanviat
		}
	case derr != nil:
		return derr
	case !dfi.Mode().IsRegular():
		return ErrRutaNoSegura
	default:
		s, _, err := sumaFitxer(rd, c.Ruta)
		if err != nil {
			return err
		}
		if s == c.SHA256 {
			return nil // ja hi és idèntic: idempotent
		}
		if !c.Substitueix || s != c.DestiSHA256 {
			return ErrDestiCanviat
		}
	}

	dir := path.Dir(c.Ruta)
	var rb [8]byte
	if _, err := rand.Read(rb[:]); err != nil {
		return err
	}
	tmp := path.Join(dir, prefixTemp+hex.EncodeToString(rb[:]))
	out, err := rd.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	fet := false
	defer func() {
		if !fet {
			_ = rd.Remove(tmp)
		}
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(in, MaxBytes+1))
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if n > MaxBytes || hex.EncodeToString(h.Sum(nil)) != c.SHA256 {
		return ErrCanviat
	}
	// Torna a mirar el destí just abans de donar-li el nom.
	dfi, derr = rd.Lstat(c.Ruta)
	switch {
	case errors.Is(derr, fs.ErrNotExist):
		if c.Substitueix {
			return ErrDestiCanviat
		}
	case derr != nil:
		return derr
	case !dfi.Mode().IsRegular():
		return ErrRutaNoSegura
	default:
		s, _, err := sumaFitxer(rd, c.Ruta)
		if err != nil {
			return err
		}
		if !c.Substitueix || s != c.DestiSHA256 {
			return ErrDestiCanviat
		}
	}
	if err := rd.Rename(tmp, c.Ruta); err != nil {
		return err
	}
	fet = true
	s, _, err := sumaFitxer(rd, c.Ruta)
	if err != nil || s != c.SHA256 {
		return ErrCanviat
	}
	return nil
}
