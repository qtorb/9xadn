//go:build !js

package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/system"
	"github.com/qtorb/9xadn/adapter/github"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/cmd/xen-navegador/motor"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

// The data folder of a home:
//
//	viu/      the organism that lives here (one, or none)
//	arriba/   an arrival being checked; it becomes viu/ with one rename
//	arxiu/    earlier states an arrival replaced; never deleted by itself
//	fora.json written when the organism left in a file
//	carpeta.json, accions.jsonl: see carpeta.go
const (
	dirViu   = "viu"
	dirNou   = "arriba"
	dirArxiu = "arxiu"
	fileFora = "fora.json"

	maxRepos = 3
)

// Codes the page has a text for.
var (
	errBuit     = errors.New("buit")          // no organism lives here
	errHiEs     = errors.New("ja_hi_es")      // one lives here already
	errRepos    = errors.New("repos")         // not 1 to 3 repositories
	errTrobat   = errors.New("no_trobat")     // a repository is not there or is private
	errLimit    = errors.New("limit")         // the anonymous requests of the hour are spent
	errXarxa    = errors.New("xarxa")         // GitHub cannot be reached
	errDespert  = errors.New("despert")       // the copy was not paused: it is still alive elsewhere
	errAltre    = errors.New("altre")         // another organism lives here
	errCamins   = errors.New("camins")        // both have lived on since they parted
	errAquiViu  = errors.New("aqui_despert")  // the one here is awake: it would be replaced while alive
	errFitxer   = errors.New("fitxer")        // not a .9x of an organism over projects
	errTancat   = errors.New("frase_dolenta") // wrong passphrase or damaged file
	errCurta    = errors.New("frase_curta")   // under 12 characters
	errJaAturat = errors.New("ja_aturat")
)

type casa struct {
	mu        sync.Mutex // one use of the folder at a time
	dir       string
	clock     system.Clock
	transport http.RoundTripper // nil: the real one

	kmu    sync.Mutex // one look or one copy of the folder at a time
	stopMu sync.Mutex
	stop   context.CancelFunc // of the copy being made
	// fsys, in the tests, stands between the program and the chosen folder.
	fsys func(fs.FS) fs.FS
}

func (c *casa) path(p ...string) string { return filepath.Join(append([]string{c.dir}, p...)...) }

// prepara makes the data folder and finishes or drops an arrival cut half way:
// viu/ missing with a checked arriba/ means only the last rename was left.
func (c *casa) prepara() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return err
	}
	c.treuBloqueig(runtime.GOOS)
	if _, err := os.Lstat(c.path(dirNou)); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if _, err := quin(c.path(dirViu)); errors.Is(err, errBuit) {
		if id, err := quin(c.path(dirNou)); err == nil {
			if _, err := carrega(c.path(dirNou), id); err == nil {
				if err := os.RemoveAll(c.path(dirViu)); err != nil {
					return err
				}
				return os.Rename(c.path(dirNou), c.path(dirViu))
			}
		}
	}
	return os.RemoveAll(c.path(dirNou))
}

// maxCicle is more than any cycle can last: 40 requests of 30 s at most.
const maxCicle = 30 * time.Minute

// treuBloqueig removes the lock a power cut left in the middle of a cycle.
// Only where the journal cannot tell that its owner is dead (BUILDER261,
// Windows), and only a lock older than any cycle.
func (c *casa) treuBloqueig(goos string) {
	if goos == "linux" {
		return // the journal does it, by looking at the process
	}
	id, err := quin(c.path(dirViu))
	if err != nil {
		return
	}
	p := c.path(dirViu, id, "lock")
	if fi, err := os.Lstat(p); err == nil && fi.Mode().IsRegular() && time.Since(fi.ModTime()) > maxCicle {
		_ = os.Remove(p)
	}
}

// quin is the ID of the one organism of a folder.
func quin(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	for _, e := range entries {
		if explore.ValidXenID(e.Name()) {
			return e.Name(), nil // files.Create and Import allow only one
		}
	}
	return "", errBuit
}

func carrega(dir, id string) (projectes.Trajectory, error) {
	j, err := files.Open(dir)
	if err != nil {
		return projectes.Trajectory{}, err
	}
	defer j.Close()
	t, _, _, err := j.LoadV2(id)
	return t, err
}

// amb runs f on the journal of the organism that lives here.
func (c *casa) amb(f func(j *files.Journal, id string) error) error {
	id, err := quin(c.path(dirViu))
	if err != nil {
		return err
	}
	j, err := files.Open(c.path(dirViu))
	if err != nil {
		return err
	}
	defer j.Close()
	return f(j, id)
}

type fora struct {
	Dia string `json:"dia"`
}

// Estat is what the page shows.
type Estat struct {
	Viu      bool       `json:"viu"`
	EnPausa  bool       `json:"en_pausa"`
	Fora     string     `json:"fora,omitempty"` // the day it left in a file
	AvuiFet  bool       `json:"avui_fet"`
	Cicles   int        `json:"cicles"`
	Repos    []string   `json:"repos"`
	Vista    *vista.Day `json:"vista,omitempty"` // of its last cycle, or of today
	Carpeta  string     `json:"carpeta"`
	Identita string     `json:"identitat,omitempty"`
}

func (c *casa) estat() (Estat, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := Estat{Carpeta: c.dir, Repos: []string{}}
	err := c.amb(func(j *files.Journal, id string) error {
		t, store, _, err := j.LoadV2(id)
		if err != nil {
			return err
		}
		s, err := projectes.Validate(t, store)
		if err != nil {
			return err
		}
		e.Viu, e.EnPausa, e.Cicles, e.Identita = true, s.Paused, s.Cycle, id
		for _, r := range s.Sources {
			e.Repos = append(e.Repos, strings.TrimPrefix(r, "github:"))
		}
		today := c.clock.Today()
		e.AvuiFet = s.Cycle > 0 && s.CycleDay >= today
		if s.Cycle > 0 {
			v := vista.Build(t, store, vista.Options{Day: s.CycleDay})
			e.Vista = &v
		}
		return nil
	})
	if errors.Is(err, errBuit) {
		return e, nil
	}
	if raw, rerr := os.ReadFile(c.path(fileFora)); rerr == nil && e.EnPausa {
		var f fora
		_ = json.Unmarshal(raw, &f)
		e.Fora = f.Dia
	}
	return e, err
}

// neix makes an organism over 1 to 3 public repositories. Nothing is made
// unless GitHub answers for each of them.
func (c *casa) neix(ctx context.Context, in []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := quin(c.path(dirViu)); err == nil {
		return errHiEs
	} else if !errors.Is(err, errBuit) {
		return err
	}
	var repos, src []string
	for _, s := range in {
		if strings.TrimSpace(s) == "" {
			continue
		}
		r, err := motor.NetejaRepo(s)
		if err != nil {
			return errRepos
		}
		if !slices.Contains(repos, r) {
			repos, src = append(repos, r), append(src, "github:"+r)
		}
	}
	if len(repos) == 0 || len(repos) > maxRepos {
		return errRepos
	}
	f, err := c.font(repos)
	if err != nil {
		return errRepos
	}
	for _, r := range repos {
		if _, err := f.Get(ctx, font.Request{Path: "/repos/" + r}); err != nil {
			return codiFont(err)
		}
	}
	j, err := files.Open(c.path(dirViu))
	if err != nil {
		return err
	}
	defer j.Close()
	_, err = app.CrearProjectes(j, rand.Reader, src)
	return err
}

// font reads only the public API of GitHub, with no token: what anyone could
// read without an account.
func (c *casa) font(repos []string) (font.Font, error) {
	return github.New(github.Options{Repos: repos, Transport: c.transport, Now: c.clock.Now})
}

func codiFont(err error) error {
	var st *github.StatusError
	switch {
	case errors.Is(err, github.ErrRateLimit):
		return errLimit
	case errors.As(err, &st) && st.Status == http.StatusNotFound:
		return errTrobat
	}
	return errXarxa
}

// guarda stops the cycle before anything is written when the network is
// down or the requests of the hour are spent: it is tried again later the same
// day, instead of keeping an empty cycle as the cycle of the day.
type guarda struct {
	next   font.Font
	cancel context.CancelFunc
	stop   error
}

func (g *guarda) Get(ctx context.Context, q font.Request) (font.Response, error) {
	r, err := g.next.Get(ctx, q)
	var st *github.StatusError
	if err != nil && (errors.Is(err, github.ErrRateLimit) || !errors.As(err, &st)) {
		g.stop = codiFont(err)
		g.cancel()
	}
	return r, err
}

// cicle runs the cycle of today if it is not done and the organism is awake.
// It says whether it ran one.
func (c *casa) cicle(ctx context.Context) (ran bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	err = c.amb(func(j *files.Journal, id string) error {
		t, store, _, err := j.LoadV2(id)
		if err != nil {
			return err
		}
		s, err := projectes.Validate(t, store)
		if err != nil {
			return err
		}
		if s.Paused || (s.Cycle > 0 && s.CycleDay >= c.clock.Today()) {
			return nil
		}
		var repos []string
		for _, r := range s.Sources {
			repos = append(repos, strings.TrimPrefix(r, "github:"))
		}
		f, err := c.font(repos)
		if err != nil {
			return err
		}
		// As in the beta of the browser: the first cycle reads the whole
		// list, and from the second on it picks its own path.
		mode := projectes.ModeAgenda
		if s.Cycle == 0 {
			mode = projectes.ModeList
		}
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		g := &guarda{next: f, cancel: cancel}
		res, err := app.CicleProjectes(ctx, j, g, c.clock, id, mode)
		if g.stop != nil {
			return g.stop
		}
		ran = err == nil && !res.Skipped
		return err
	})
	return ran, err
}

func (c *casa) respon(seq int, answer string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.amb(func(j *files.Journal, id string) error { return app.RespondreV2(j, c.clock, id, seq, answer) })
}

func (c *casa) fet(seq int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.amb(func(j *files.Journal, id string) error { return app.FetV2(j, c.clock, id, seq) })
}

// atura stops everything: a copy being made, and every cycle until desperta.
func (c *casa) atura() error {
	c.talla()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.amb(func(j *files.Journal, id string) error { return app.PausarV2(j, c.clock, id) })
}

func (c *casa) talla() {
	c.stopMu.Lock()
	defer c.stopMu.Unlock()
	if c.stop != nil {
		c.stop()
	}
}

func (c *casa) desperta() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.amb(func(j *files.Journal, id string) error { return app.ReprendreV2(j, c.clock, id) }); err != nil {
		return err
	}
	return treu(c.path(fileFora))
}

func treu(p string) error {
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// marxa pauses the organism and gives it sealed, to carry to another
// machine. It is paused first: from then on it lives in the file, not here.
func (c *casa) marxa(pass string) (raw []byte, err error) {
	if len([]rune(pass)) < ninex.MinPass || len(pass) > ninex.MaxPass {
		return nil, errCurta
	}
	c.talla()
	c.mu.Lock()
	defer c.mu.Unlock()
	err = c.amb(func(j *files.Journal, id string) error {
		if err := app.PausarV2(j, c.clock, id); err != nil && !errors.Is(err, app.ErrPaused) {
			return err
		}
		_, err := app.Exportar(j, ninex.Archive{}, id, pass, func(b []byte) error { raw = b; return nil })
		return err
	})
	if err != nil {
		return nil, err
	}
	note, _ := json.Marshal(fora{Dia: system.Date(c.clock.Today())})
	return raw, os.WriteFile(c.path(fileFora), note, 0o600)
}

// arriba checks a .9x and lets its organism live here. The rules are those of
// doc 29 §2.1: what arrives must be paused; if the same organism is here, it
// must be paused too and be an exact prefix of the one that arrives. What it
// replaces goes to arxiu/, and is not deleted.
func (c *casa) arriba(raw []byte, pass string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.RemoveAll(c.path(dirNou)); err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(c.path(dirNou))
		}
	}()
	id, err := c.obreCopia(raw, pass)
	if err != nil {
		return err
	}
	nou, err := carrega(c.path(dirNou), id)
	if err != nil {
		return errFitxer
	}
	if s, err := projectes.Validate(nou, nil); err != nil || !s.Paused {
		return errDespert
	}
	switch aqui, err := quin(c.path(dirViu)); {
	case errors.Is(err, errBuit):
	case err != nil:
		return err
	case aqui != id:
		return errAltre
	default:
		vell, err := carrega(c.path(dirViu), id)
		if err != nil {
			return err
		}
		s, err := projectes.Validate(vell, nil)
		if err != nil {
			return err
		}
		if !s.Paused {
			return errAquiViu
		}
		if !conte(nou, vell) {
			return errCamins
		}
		enc, err := projectes.Encode(vell)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(enc)
		if err := os.MkdirAll(c.path(dirArxiu), 0o700); err != nil {
			return err
		}
		to := c.path(dirArxiu, id+"-"+hex.EncodeToString(sum[:6]))
		if err := os.RemoveAll(to); err != nil { // the same state, archived before
			return err
		}
		if err := os.Rename(c.path(dirViu), to); err != nil {
			return err
		}
	}
	// From here a cut is finished by prepara: the arrival is whole.
	keep = true
	if err := os.RemoveAll(c.path(dirViu)); err != nil { // an empty folder at most
		return err
	}
	if err := os.Rename(c.path(dirNou), c.path(dirViu)); err != nil {
		return err
	}
	if err := c.amb(func(j *files.Journal, id string) error { return app.ReprendreV2(j, c.clock, id) }); err != nil {
		return err
	}
	return treu(c.path(fileFora))
}

func (c *casa) obreCopia(raw []byte, pass string) (string, error) {
	j, err := files.Open(c.path(dirNou))
	if err != nil {
		return "", err
	}
	defer j.Close()
	id, _, err := app.Importar(j, ninex.Archive{}, raw, pass)
	switch {
	case errors.Is(err, ninex.ErrPass):
		return "", errCurta
	case errors.Is(err, ninex.ErrLocked):
		return "", errTancat
	case err != nil:
		return "", errFitxer
	}
	if _, err := app.VerificarV2(j, id); err != nil {
		return "", errFitxer
	}
	return id, nil
}

// conte reports whether old is an exact prefix of t, with the same origin
// (the rule of `xen-run identitat --conte`; here the sources never change, so
// the anchors must be equal).
func conte(t, old projectes.Trajectory) bool {
	n := len(old.Events)
	if n > len(t.Events) {
		return false
	}
	a, b := t, old
	a.Events, b.Events = nil, nil
	return reflect.DeepEqual(a, b) && (n == 0 || reflect.DeepEqual(t.Events[:n], old.Events))
}

// viu tries the cycle of the day at the start and every pas, while ctx lives.
func (c *casa) viu(ctx context.Context, pas time.Duration, log io.Writer) {
	t := time.NewTicker(pas)
	defer t.Stop()
	for {
		if ran, err := c.cicle(ctx); err != nil && !errors.Is(err, errBuit) && ctx.Err() == nil {
			io.WriteString(log, "Avui encara no ha pogut mirar res ("+codi(err)+"). Ho tornarà a provar.\n")
		} else if ran {
			io.WriteString(log, "Ha fet el cicle d'avui.\n")
		}
		// The folder, once a day too.
		if k, err := c.llegeixCarpeta(); err == nil && k.Mira != "" && c.ara().Sub(k.Mirada) > 24*time.Hour {
			_ = c.mira(ctx) // paused, or busy: at the next pas
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// codi is the short code of an error. Unknown errors have no detail: they
// could carry a path or data of the register.
func codi(err error) string {
	for _, e := range []error{errBuit, errHiEs, errRepos, errTrobat, errLimit, errXarxa, errDespert, errAltre, errCamins, errAquiViu, errFitxer, errTancat, errCurta, errJaAturat,
		errRuta, errMassaGran, errDins, errSenseDest, errCaducada, errCanviat, errAturada, errGran, errCopia, errRegistre, errCopiant, errProjecte, errNoLlegit} {
		if errors.Is(err, e) {
			return e.Error()
		}
	}
	switch {
	case errors.Is(err, app.ErrPaused):
		return errJaAturat.Error()
	case errors.Is(err, app.ErrNoProposal), errors.Is(err, app.ErrNotPaused):
		return "ja_fet"
	case errors.Is(err, explore.ErrBusy):
		return "ocupat"
	}
	return "intern"
}
