// Package naixement is how a place of the beta is asked to be born and how
// it says how that went (B4 of doc 33). The motor of a place has no network:
// on the order neix it leaves a request in the folder of the place, and a
// process of the same place, started by systemd when the request appears,
// checks the repositories at GitHub and creates the organism. The two speak
// through three small files in that folder, and nothing else:
//
//	neix.json         the request: the repositories. It is there while the
//	                  place is being prepared, and only then.
//	neix-estat.json   how the last request ended, and how many there were today.
//	fonts-estat.json  the repositories that the last cycle did not find.
//
// Nothing here is a name of a person: only names of public repositories.
package naixement

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/projectes"
)

const (
	// MaxRepos is how many repositories a place of the beta may read.
	MaxRepos = 3
	// MaxIntents is how many requests a place may make in one day. Each
	// one costs up to MaxRepos requests to GitHub with the token of all.
	MaxIntents = 10

	fitxerSolicitud = "neix.json"
	fitxerEstat     = "neix-estat.json"
	fitxerFonts     = "fonts-estat.json"
	maxFitxer       = 4 << 10
)

// FitxerSolicitud is the name of the request in the folder of the place:
// the file the systemd unit of the place watches.
const FitxerSolicitud = fitxerSolicitud

// Reasons a request ended without an organism.
const (
	// MotiuNoDisponible: GitHub does not show the repository to the token
	// of the beta. It does not exist, or it is private: GitHub answers the
	// same in both cases, and so does this code.
	MotiuNoDisponible = "no_disponible"
	// MotiuGitHub: GitHub did not answer, or answered something else.
	MotiuGitHub = "github"
	// MotiuIntern: the organism could not be created.
	MotiuIntern = "intern"
)

var (
	// ErrPendent means a request is already waiting.
	ErrPendent = errors.New("naixement: a request is already waiting")
	// ErrMassaIntents means the place made MaxIntents requests today.
	ErrMassaIntents = errors.New("naixement: too many requests today")
	// ErrRepos means the list is not 1 to MaxRepos valid repositories.
	ErrRepos = errors.New("naixement: 1 to 3 repositories owner/name")
	// ErrCap means there is no request.
	ErrCap = errors.New("naixement: no request")
)

// repoRe is the closed form of a repository: the owner as GitHub allows a
// login (letters, digits and single hyphens inside, up to 39) and the name
// (up to 100 of letters, digits, dot, hyphen and underscore), in lowercase.
var repoRe = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9]|-[a-z0-9]){0,38}/[a-z0-9._-]{1,100}$`)

// hosts are the ways an address of GitHub starts when a person pastes it.
var hosts = []string{"https://github.com/", "https://www.github.com/", "github.com/", "www.github.com/"}

// Repo returns the canonical owner/name of what a person typed: owner/name
// or the address of the repository at GitHub, also that of one of its
// pages (…/tree/main, ?tab=…, #readme). "" if it is neither. Only an
// address may carry more than owner/name: «a/b/c» alone is not a repository.
func Repo(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) > 200 {
		return ""
	}
	for _, h := range hosts {
		r, ok := strings.CutPrefix(s, h)
		if !ok {
			continue
		}
		if i := strings.IndexAny(r, "?#"); i >= 0 {
			r = r[:i]
		}
		parts := strings.SplitN(r, "/", 3)
		if len(parts) < 2 {
			return ""
		}
		s = parts[0] + "/" + strings.TrimSuffix(parts[1], ".git")
		break
	}
	if !repoRe.MatchString(s) || projectes.SourceRepo("github:"+s) == "" {
		return ""
	}
	return s
}

// Repos returns the canonical list: each one valid, sorted, none twice.
func Repos(list []string) ([]string, error) {
	out := make([]string, 0, len(list))
	for _, s := range list {
		r := Repo(s)
		if r == "" {
			return nil, ErrRepos
		}
		out = append(out, r)
	}
	slices.Sort(out)
	out = slices.Compact(out)
	if len(out) < 1 || len(out) > MaxRepos {
		return nil, ErrRepos
	}
	return out, nil
}

type solicitud struct {
	Repos []string `json:"repos"`
}

// Estat is how the last request of a place ended.
type Estat struct {
	Dia     int    `json:"dia"`             // the UTC day of the last request
	Intents int    `json:"intents"`         // requests made that day
	Repo    string `json:"repo,omitempty"`  // the repository the request failed at, if one
	Motiu   string `json:"motiu,omitempty"` // "" while it waits or when it went well
}

// Fonts are the repositories of the organism that its last cycle did not find.
type Fonts struct {
	Dia           int      `json:"dia"`
	NoDisponibles []string `json:"no_disponibles"`
}

func llegeix(dir, nom string, v any) error {
	f, err := os.Open(filepath.Join(dir, nom))
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxFitxer+1))
	if err != nil {
		return err
	}
	if len(raw) > maxFitxer {
		return errors.New("naixement: " + nom + " is too big")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.More() {
		return errors.New("naixement: " + nom + " cannot be read")
	}
	return nil
}

// desa writes the file whole or not at all, readable only by its owner.
func desa(dir, nom string, v any) (err error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".neix-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(f.Name())
		}
	}()
	if _, err = f.Write(append(raw, '\n')); err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, nom))
}

// LlegeixEstat returns how the last request ended; the zero Estat if there
// was none.
func LlegeixEstat(dir string) (Estat, error) {
	var e Estat
	err := llegeix(dir, fitxerEstat, &e)
	if errors.Is(err, fs.ErrNotExist) {
		return Estat{}, nil
	}
	return e, err
}

// Demana leaves a request in the folder of the place on the day avui. The
// state is written first: if the request cannot be left, the try counts.
func Demana(dir string, repos []string, avui int) error {
	repos, err := Repos(repos)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(dir, fitxerSolicitud)); err == nil {
		return ErrPendent
	}
	e, err := LlegeixEstat(dir)
	if err != nil {
		e = Estat{} // a state that cannot be read does not close the place
	}
	if e.Dia != avui {
		e = Estat{Dia: avui}
	}
	if e.Intents >= MaxIntents {
		return ErrMassaIntents
	}
	e.Intents, e.Repo, e.Motiu = e.Intents+1, "", ""
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := desa(dir, fitxerEstat, e); err != nil {
		return err
	}
	return desa(dir, fitxerSolicitud, solicitud{repos})
}

// Solicitud returns the repositories of the request that waits, or ErrCap.
// A request that cannot be read or is not valid is ErrRepos: it is still
// there, and Acaba must take it away.
func Solicitud(dir string) ([]string, error) {
	var s solicitud
	err := llegeix(dir, fitxerSolicitud, &s)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrCap
	} else if err != nil {
		return nil, ErrRepos
	}
	repos, err := Repos(s.Repos)
	if err != nil || !slices.Equal(repos, s.Repos) {
		return nil, ErrRepos
	}
	return repos, nil
}

// Pendent says whether a request waits.
func Pendent(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, fitxerSolicitud))
	return err == nil
}

// Acaba writes how the request ended (motiu "" if an organism was born) and
// takes the request away, in that order: while the request is there the
// place is being prepared, and when it goes the answer is already written.
func Acaba(dir, repo, motiu string) error {
	e, err := LlegeixEstat(dir)
	if err != nil {
		e = Estat{}
	}
	e.Repo, e.Motiu = repo, motiu
	err = desa(dir, fitxerEstat, e)
	if rerr := os.Remove(filepath.Join(dir, fitxerSolicitud)); err == nil && !errors.Is(rerr, fs.ErrNotExist) {
		err = rerr
	}
	return err
}

// DesaFonts writes the repositories the cycle of the day did not find; with
// none, the file goes.
func DesaFonts(dir string, dia int, noDisponibles []string) error {
	if len(noDisponibles) == 0 {
		err := os.Remove(filepath.Join(dir, fitxerFonts))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	list := slices.Clone(noDisponibles)
	slices.Sort(list)
	return desa(dir, fitxerFonts, Fonts{dia, slices.Compact(list)})
}

// LlegeixFonts returns what DesaFonts wrote; the zero Fonts if nothing.
func LlegeixFonts(dir string) (Fonts, error) {
	var f Fonts
	err := llegeix(dir, fitxerFonts, &f)
	if errors.Is(err, fs.ErrNotExist) {
		return Fonts{}, nil
	}
	if err != nil {
		return Fonts{}, err
	}
	for _, r := range f.NoDisponibles {
		if Repo(r) != r {
			return Fonts{}, errors.New("naixement: " + fitxerFonts + " cannot be read")
		}
	}
	return f, nil
}
