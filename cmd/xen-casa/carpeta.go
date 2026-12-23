//go:build !js

package main

// The folder the person chose (CASA2) and the one action (CASA3): copying a
// project of it to another folder they chose. Both approved by Albert on
// 23/12/2026.
//
// What is looked at: names, sizes, dates and the state of git, read from the
// files of .git. git itself is never run: the configuration of a repository
// can make it run programs. Contents are read only to copy, after a yes.
//
// None of this enters the register of the organism, nor its .9x: a folder
// belongs to a machine, and its names stay there.

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	fileCarpeta = "carpeta.json"
	fileAccions = "accions.jsonl"
	dirCopies   = "Còpies de 9xADN"

	maxFondaria  = 4      // folders below the chosen one where a project is looked for
	maxEntrades  = 100000 // entries of a whole look
	maxFitxers   = 50000  // files of one copy
	maxBytes     = 2 << 30
	maxGit       = 1 << 20 // one text file of .git
	maxTroballes = 3
	tempsMirada  = time.Minute
	validesaSi   = 24 * time.Hour      // how long a proposal can be said yes to
	silenciNo    = 30 * 24 * time.Hour // after a no
	silenciCopia = 7 * 24 * time.Hour  // after a copy, if the project changes
)

var (
	errRuta      = errors.New("ruta")           // not a folder that can be looked at
	errMassaGran = errors.New("massa_oberta")   // the whole disk or the home folder
	errDins      = errors.New("dins")           // one of the two folders is inside the other
	errSenseDest = errors.New("sense_desti")    // nowhere to copy to
	errCaducada  = errors.New("caducada")       // no such proposal now
	errCanviat   = errors.New("ha_canviat")     // the project is not what was shown
	errAturada   = errors.New("copia_aturada")  // stopped by the person
	errGran      = errors.New("projecte_gran")  // over the limits
	errCopia     = errors.New("copia_falla")    // the copy could not be made
	errRegistre  = errors.New("registre_tocat") // accions.jsonl does not chain
	errProjecte  = errors.New("es_projecte")    // the folder is one project, not the one that holds them
	errCopiant   = errors.New("copiant")        // a copy is being made
	errNoLlegit  = errors.New("no_llegit")      // something of the project cannot be read: no copy, rather than one with a hole
)

// Kinds of finding.
const (
	senseRemot = "sense_remot" // git, with no remote: its history is only here
	sensePujar = "sense_pujar" // the branch moved on from what was pushed
	senseGit   = "sense_git"   // a folder with no git: no copy is known
)

// Troballa is a project of the folder that may exist only on this machine.
type Troballa struct {
	ID       string   `json:"id"` // of this state of the project and this destination
	Tipus    string   `json:"tipus"`
	Projecte string   `json:"projecte"` // path within the folder
	Branca   string   `json:"branca,omitempty"`
	Tocat    string   `json:"tocat"` // AAAA-MM-DD of its newest file
	Fitxers  int      `json:"fitxers"`
	Bytes    int64    `json:"bytes"`
	Fora     []string `json:"fora"` // what a copy leaves out, at most 5 names
	NFora    int      `json:"n_fora"`
	Gran     bool     `json:"gran"` // over the limits: it cannot be copied
	// NoLlegit is what could not be read, at most 5 names: with any, the
	// project cannot be copied, since the copy would not be whole.
	NoLlegit  []string  `json:"no_llegit,omitempty"`
	NNoLlegit int       `json:"n_no_llegit,omitempty"`
	A         string    `json:"a,omitempty"`
	Vista     time.Time `json:"vista"`
}

type resposta struct {
	// Que is no or copiada. A "copia" was written by the second version of
	// the program, which could leave out a folder it could not read and say
	// nothing: it is no answer, and the project is proposed again.
	Que string    `json:"que"`
	Dia time.Time `json:"dia"`
}

// Carpeta is carpeta.json.
type Carpeta struct {
	Mira      string     `json:"mira"`
	Desti     string     `json:"desti,omitempty"`
	Mirada    time.Time  `json:"mirada"`
	Projectes int        `json:"projectes"` // looked at
	Tallada   bool       `json:"tallada"`   // the limits were reached
	Troballes []Troballa `json:"troballes"`
	// NoLlegit is what could not be read of the whole folder, at most 5 names.
	NoLlegit  []string            `json:"no_llegit,omitempty"`
	NNoLlegit int                 `json:"n_no_llegit,omitempty"`
	Respostes map[string]resposta `json:"respostes"` // by project
}

func (c *casa) ara() time.Time {
	if c.clock.Now != nil {
		return c.clock.Now().UTC()
	}
	return time.Now().UTC()
}

func (c *casa) llegeixCarpeta() (Carpeta, error) {
	var k Carpeta
	raw, err := os.ReadFile(c.path(fileCarpeta))
	if errors.Is(err, fs.ErrNotExist) {
		return k, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &k)
	}
	return k, err
}

func (c *casa) desaCarpeta(k Carpeta) error {
	raw, err := json.Marshal(k)
	if err != nil {
		return err
	}
	tmp := c.path(fileCarpeta + ".nou")
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, c.path(fileCarpeta))
}

// ruta checks a folder written by the person. Windows copies a path with
// quotes around it.
func (c *casa) ruta(s string) (string, error) {
	s = strings.Trim(strings.TrimSpace(s), `"`)
	if !filepath.IsAbs(s) {
		return "", errRuta
	}
	p, err := filepath.EvalSymlinks(filepath.Clean(s))
	if err != nil {
		return "", errRuta
	}
	if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
		return "", errRuta
	}
	home, _ := os.UserHomeDir()
	if h, err := filepath.EvalSymlinks(home); err == nil {
		home = h
	}
	// Never the whole disk, nor the home folder or anything above it.
	if filepath.Dir(p) == p || (home != "" && dins(home, p)) {
		return "", errMassaGran
	}
	return p, nil
}

// dins reports whether p is base or is inside it.
func dins(p, base string) bool {
	r, err := filepath.Rel(base, p)
	return err == nil && (r == "." || filepath.IsLocal(r))
}

// tria sets the folder to look at and, if given, the one copies go to.
// An empty mira forgets both, and what was seen.
func (c *casa) tria(mira, desti string) error {
	if !c.kmu.TryLock() {
		return errCopiant
	}
	defer c.kmu.Unlock()
	if strings.TrimSpace(mira) == "" {
		return treu(c.path(fileCarpeta))
	}
	m, err := c.ruta(mira)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(m, ".git")); err == nil {
		return errProjecte
	}
	k := Carpeta{Mira: m, Respostes: map[string]resposta{}}
	data, err := filepath.EvalSymlinks(c.dir)
	if err != nil {
		return err
	}
	if dins(data, m) || dins(m, data) {
		return errDins
	}
	if strings.TrimSpace(desti) != "" {
		d, err := c.ruta(desti)
		if err != nil {
			return err
		}
		if dins(d, m) || dins(m, d) || dins(d, data) {
			return errDins
		}
		k.Desti = d
	}
	if old, err := c.llegeixCarpeta(); err == nil && old.Mira == m && old.Respostes != nil {
		k.Respostes = old.Respostes
	}
	return c.desaCarpeta(k)
}

// saltada are folders that are never looked into nor copied: they are made
// again by a tool.
var saltada = map[string]bool{"node_modules": true, "__pycache__": true, ".venv": true, "$recycle.bin": true, "system volume information": true}

// reSecret names files that usually hold a key or a password.
var reSecret = regexp.MustCompile(`(?i)^(\.env(\..*)?|\.netrc|_netrc|\.npmrc|\.pypirc|\.git-credentials|\.htpasswd|credentials(\.json)?|secrets?(\.[a-z]+)?|id_(rsa|dsa|ecdsa|ed25519)|.*\.(pem|key|p12|pfx|kdbx|ppk|keystore|jks|9x))$`)

// reClau is a key inside the configuration of git.
var reClau = regexp.MustCompile(`(?i)(://[^/\s@]*:[^/\s@]+@|://[^/\s:@]{20,}@|extraheader|password\s*=)`)

// mapa is a project as a copy would take it.
type mapa struct {
	files, dirs []string // paths within the project
	sizes       map[string]int64
	bytes       int64
	newest      time.Time
	fora        []string
	hash        string
	gran        bool
	mal         []string // could not be read
}

type mirador struct {
	ctx  context.Context
	fsys fs.FS
	left int
	cut  bool
	mal  []string // what could not be read, in order, maybe twice
}

func (c *casa) mirador(ctx context.Context, root *os.Root) *mirador {
	m := &mirador{ctx: ctx, fsys: root.FS(), left: maxEntrades}
	if c.fsys != nil {
		m.fsys = c.fsys(m.fsys)
	}
	return m
}

func conjunt(l []string) []string {
	l = slices.Clone(l)
	slices.Sort(l)
	return slices.Compact(l)
}

// dir lists a folder. With no entries left, or no time, it lists nothing. One
// that cannot be read, whole, is noted in mal: it is not an empty one.
func (m *mirador) dir(p string) []fs.DirEntry {
	if m.left <= 0 || m.ctx.Err() != nil {
		m.cut = true
		return nil
	}
	l, err := fs.ReadDir(m.fsys, p)
	if err != nil {
		m.mal = append(m.mal, p)
		return nil
	}
	m.left -= len(l) + 1
	return l
}

// mapa walks a project. Symbolic links and anything that is not a plain file
// or folder are left out, and so are the files that look like keys.
func (m *mirador) mapa(project string) mapa {
	x := mapa{sizes: map[string]int64{}}
	h := sha256.New()
	before := len(m.mal)
	var walk func(rel string)
	walk = func(rel string) {
		for _, e := range m.dir(path.Join(project, rel)) {
			if x.gran {
				return
			}
			p := path.Join(rel, e.Name())
			fi, err := e.Info()
			switch {
			case e.IsDir() && saltada[strings.ToLower(e.Name())]:
				x.fora = append(x.fora, p)
			case e.IsDir():
				x.dirs = append(x.dirs, p)
				walk(p)
			case err != nil || !fi.Mode().IsRegular() || reSecret.MatchString(e.Name()) || (p == ".git/config" && m.clau(path.Join(project, p))):
				x.fora = append(x.fora, p)
			default:
				x.files = append(x.files, p)
				x.sizes[p] = fi.Size()
				x.bytes += fi.Size()
				if fi.ModTime().After(x.newest) {
					x.newest = fi.ModTime()
				}
				fmt.Fprintf(h, "%q %d %d\n", p, fi.Size(), fi.ModTime().UnixNano())
				x.gran = len(x.files) > maxFitxers || x.bytes > maxBytes
			}
		}
	}
	walk("")
	for _, p := range x.fora {
		fmt.Fprintf(h, "fora %q\n", p)
	}
	for _, p := range conjunt(m.mal[before:]) {
		if p != project {
			p = strings.TrimPrefix(p, project+"/")
		}
		x.mal = append(x.mal, p)
		fmt.Fprintf(h, "mal %q\n", p)
	}
	x.hash = hex.EncodeToString(h.Sum(nil))
	return x
}

func (m *mirador) text(p string) string {
	f, err := m.fsys.Open(p)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) && fs.ValidPath(p) {
			m.mal = append(m.mal, p)
		}
		return ""
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() || fi.Size() > maxGit {
		return ""
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxGit))
	if err != nil {
		m.mal = append(m.mal, p)
		return ""
	}
	return string(raw)
}

// clau reports whether a configuration of git holds a key. One that cannot
// be read counts as if it did.
func (m *mirador) clau(p string) bool {
	t := m.text(p)
	return t == "" || reClau.MatchString(t)
}

var (
	reSha    = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
	reRemote = regexp.MustCompile(`(?m)^\s*\[remote "([A-Za-z0-9._/-]+)"\]`)
	reBranch = regexp.MustCompile(`^ref: refs/heads/([^\s]+)\s*$`)
)

func (m *mirador) ref(git, name string) string {
	if s := strings.TrimSpace(m.text(path.Join(git, name))); reSha.MatchString(s) {
		return s
	}
	sc := bufio.NewScanner(strings.NewReader(m.text(path.Join(git, "packed-refs"))))
	for sc.Scan() {
		if sha, ref, ok := strings.Cut(sc.Text(), " "); ok && ref == name && reSha.MatchString(sha) {
			return sha
		}
	}
	return ""
}

// git says whether the history of a project may be only here. It answers only
// what it can prove from the files of .git: that there is no remote, or that
// what was pushed is an earlier state of the branch, by the branch's own
// reflog. Anything else gives no finding.
func (m *mirador) git(project string) (kind, branch string) {
	git := path.Join(project, ".git")
	head := reBranch.FindStringSubmatch(m.text(path.Join(git, "HEAD")))
	if head == nil || !fs.ValidPath(head[1]) {
		return "", ""
	}
	branch = head[1]
	here := m.ref(git, "refs/heads/"+branch)
	if here == "" {
		return "", "" // no commit yet
	}
	remotes := reRemote.FindAllStringSubmatch(m.text(path.Join(git, "config")), -1)
	if len(remotes) == 0 {
		if m.text(path.Join(git, "config")) == "" {
			return "", ""
		}
		return senseRemot, branch
	}
	log := m.text(path.Join(git, "logs/refs/heads", branch))
	behind := false
	for _, r := range remotes {
		there := m.ref(git, "refs/remotes/"+r[1]+"/"+branch)
		if there == here {
			return "", ""
		}
		behind = behind || there != "" && passat(log, there, here)
	}
	if behind {
		return sensePujar, branch
	}
	return "", ""
}

// passat reports whether old was a state of the branch before it came to be
// at now, by its reflog.
func passat(log, old, now string) bool {
	seen, last := false, ""
	for _, l := range strings.Split(log, "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		seen, last = seen || f[0] == old || last == old, f[1]
	}
	return seen && last == now
}

// mira looks at the folder and keeps at most maxTroballes findings. The
// organism must live here and be awake.
func (c *casa) mira(ctx context.Context) error {
	if !c.kmu.TryLock() {
		return errCopiant
	}
	defer c.kmu.Unlock()
	if err := c.despert(); err != nil {
		return err
	}
	k, err := c.llegeixCarpeta()
	if err != nil || k.Mira == "" {
		return err
	}
	root, err := os.OpenRoot(k.Mira)
	if err != nil {
		return errRuta
	}
	defer root.Close()
	ctx, cancel := context.WithTimeout(ctx, tempsMirada)
	defer cancel()
	m := c.mirador(ctx, root)
	type found struct {
		project, kind, branch string
	}
	var all []found
	n := 0
	// look returns whether there is a project at or under p.
	var look func(p string, depth int) bool
	look = func(p string, depth int) bool {
		before := len(m.mal)
		l := m.dir(p)
		for _, e := range l {
			if e.Name() == ".git" && p != "." {
				n++
				if e.IsDir() {
					if kind, branch := m.git(p); kind != "" {
						all = append(all, found{p, kind, branch})
					}
				} // a file: a worktree of another repository
				return true
			}
		}
		any := false
		if depth < maxFondaria {
			for _, e := range l {
				if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !saltada[strings.ToLower(e.Name())] {
					any = look(path.Join(p, e.Name()), depth+1) || any
				}
			}
		}
		// A folder of the first level with no git at all inside. If a part of
		// it could not be read, that is not known.
		if depth == 1 && !any && len(l) > 0 && len(m.mal) == before {
			n++
			all = append(all, found{p, senseGit, ""})
			return true
		}
		return any
	}
	look(".", 0)
	if slices.Contains(m.mal, ".") {
		return errRuta
	}
	now := c.ara()
	var out []Troballa
	for _, f := range all {
		r, answered := k.Respostes[f.project]
		if answered && (r.Que == "no" && now.Sub(r.Dia) < silenciNo || r.Que == "copiada" && now.Sub(r.Dia) < silenciCopia) {
			continue
		}
		x := m.mapa(f.project)
		if m.cut {
			break // seen in part: it is not shown as if it were whole
		}
		if len(x.files) == 0 || (answered && r.Que == "copiada" && !x.newest.After(r.Dia)) {
			continue
		}
		out = append(out, k.troballa(f.project, f.kind, f.branch, x, now))
	}
	order := map[string]int{senseRemot: 0, sensePujar: 1, senseGit: 2}
	slices.SortStableFunc(out, func(a, b Troballa) int {
		return cmp.Or(cmp.Compare(order[a.Tipus], order[b.Tipus]), cmp.Compare(b.Tocat, a.Tocat), cmp.Compare(a.Projecte, b.Projecte))
	})
	k.Mirada, k.Projectes, k.Tallada, k.Troballes = now, n, m.cut, out[:min(len(out), maxTroballes)]
	mal := conjunt(m.mal)
	k.NoLlegit, k.NNoLlegit = mal[:min(len(mal), 5)], len(mal)
	return c.desaCarpeta(k)
}

func (k Carpeta) troballa(project, kind, branch string, x mapa, now time.Time) Troballa {
	sum := sha256.Sum256([]byte(strings.Join([]string{project, kind, branch, x.hash, k.Mira, k.Desti}, "\x00")))
	t := Troballa{ID: hex.EncodeToString(sum[:16]), Tipus: kind, Projecte: project, Branca: branch, Tocat: x.newest.UTC().Format(time.DateOnly),
		Fitxers: len(x.files), Bytes: x.bytes, NFora: len(x.fora), Fora: append([]string{}, x.fora[:min(len(x.fora), 5)]...), Gran: x.gran,
		NoLlegit: x.mal[:min(len(x.mal), 5)], NNoLlegit: len(x.mal), Vista: now}
	if k.Desti != "" {
		t.A = filepath.Join(k.Desti, dirCopies)
	}
	return t
}

// despert is nil if an organism lives here and is not paused.
func (c *casa) despert() error {
	e, err := c.estat()
	switch {
	case err != nil:
		return err
	case !e.Viu:
		return errBuit
	case e.EnPausa:
		return errJaAturat
	}
	return nil
}

func (k *Carpeta) treu(id string) (Troballa, bool) {
	i := slices.IndexFunc(k.Troballes, func(t Troballa) bool { return t.ID == id })
	if i < 0 {
		return Troballa{}, false
	}
	t := k.Troballes[i]
	k.Troballes = slices.Delete(slices.Clone(k.Troballes), i, i+1)
	if k.Respostes == nil {
		k.Respostes = map[string]resposta{}
	}
	return t, true
}

// deixa is a no: silence about that project for a while.
func (c *casa) deixa(id string) error {
	if !c.kmu.TryLock() {
		return errCopiant
	}
	defer c.kmu.Unlock()
	k, err := c.llegeixCarpeta()
	if err != nil {
		return err
	}
	t, ok := k.treu(id)
	if !ok {
		return errCaducada
	}
	k.Respostes[t.Projecte] = resposta{"no", c.ara()}
	return c.desaCarpeta(k)
}

// copia is the yes to one proposal: the only action there is. It copies that
// project, as it was shown, to a new folder. It never writes over, moves
// or deletes anything of the person. The yes is spent before the copy starts.
func (c *casa) copia(ctx context.Context, id string) (err error) {
	if !c.kmu.TryLock() {
		return errCopiant
	}
	defer c.kmu.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	// Before asking whether it is awake: a pause that comes after the answer
	// finds something to cancel.
	c.stopMu.Lock()
	c.stop = cancel
	c.stopMu.Unlock()
	defer func() { c.stopMu.Lock(); c.stop = nil; c.stopMu.Unlock() }()
	if err := c.despert(); err != nil {
		return err
	}
	k, err := c.llegeixCarpeta()
	if err != nil {
		return err
	}
	now := c.ara()
	t, ok := k.treu(id)
	switch {
	case !ok || now.Sub(t.Vista) > validesaSi || now.Before(t.Vista):
		return errCaducada
	case k.Desti == "":
		return errSenseDest
	case t.Gran:
		return errGran
	case t.NNoLlegit > 0:
		return errNoLlegit
	}
	if err := c.desaCarpeta(k); err != nil {
		return err
	}
	src, err := os.OpenRoot(filepath.Join(k.Mira, filepath.FromSlash(t.Projecte)))
	if err != nil {
		return noObert(err)
	}
	defer src.Close()
	m := c.mirador(ctx, src)
	x := m.mapa(".")
	if ctx.Err() != nil {
		return errAturada
	}
	if len(x.mal) > 0 {
		return errNoLlegit
	}
	if m.cut || k.troballa(t.Projecte, t.Tipus, t.Branca, x, now).ID != t.ID {
		return errCanviat
	}
	name := path.Base(t.Projecte) + "-" + now.Format("2006-01-02-150405")
	a := accio{Que: "copia", Projecte: t.Projecte, A: filepath.Join(k.Desti, dirCopies, name), Fitxers: len(x.files), Bytes: x.bytes}
	if err := c.apunta(a, "comença"); err != nil {
		return err
	}
	if err = fesCopia(ctx, src, k.Desti, name, x); err != nil {
		how := "falla"
		if errors.Is(err, errAturada) {
			how = "aturada"
		}
		var f *errFitxerA
		if errors.As(err, &f) {
			a.Fitxer = f.p
		}
		return errors.Join(err, c.apunta(a, how))
	}
	k.Respostes[t.Projecte] = resposta{"copiada", now}
	return errors.Join(c.apunta(a, "feta"), c.desaCarpeta(k))
}

// fesCopia writes the copy in a folder of its own, reads it back, and only
// then gives it its name. Cut or failed, it removes that new folder only.
func fesCopia(ctx context.Context, src *os.Root, dest, name string, x mapa) (err error) {
	d, err := os.OpenRoot(dest)
	if err != nil {
		return errCopia
	}
	defer d.Close()
	if err := d.Mkdir(dirCopies, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return errCopia
	}
	if fi, err := d.Lstat(dirCopies); err != nil || !fi.IsDir() {
		return errCopia
	}
	if _, err := d.Lstat(filepath.Join(dirCopies, name)); !errors.Is(err, fs.ErrNotExist) {
		return errCopia
	}
	part := filepath.Join(dirCopies, name+".a-mitges")
	if err := d.Mkdir(part, 0o700); err != nil {
		return errCopia // it exists: it is not ours to remove
	}
	defer func() {
		if err != nil {
			_ = d.RemoveAll(part)
		}
	}()
	for _, p := range x.dirs {
		if err := d.Mkdir(filepath.Join(part, filepath.FromSlash(p)), 0o700); err != nil {
			return errCopia
		}
	}
	for _, p := range x.files {
		if ctx.Err() != nil {
			return errAturada
		}
		if err := unFitxer(ctx, src, d, filepath.FromSlash(p), filepath.Join(part, filepath.FromSlash(p)), x.sizes[p]); err != nil {
			if ctx.Err() != nil {
				return errAturada
			}
			return &errFitxerA{p, err}
		}
	}
	if err := d.Rename(part, filepath.Join(dirCopies, name)); err != nil {
		return errCopia
	}
	return nil
}

// errFitxerA is the file a copy failed at.
type errFitxerA struct {
	p   string
	err error
}

func (e *errFitxerA) Error() string { return e.err.Error() }
func (e *errFitxerA) Unwrap() error { return e.err }

// noObert is why something of the project could not be opened: it went away
// since it was shown, or it is there and cannot be read (no permission, or
// another program holds it).
func noObert(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return errCanviat
	}
	return errNoLlegit
}

type lector struct {
	ctx context.Context
	r   io.Reader
	mal bool // the read failed, not the write
}

func (l *lector) Read(p []byte) (int, error) {
	if err := l.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := l.r.Read(p)
	l.mal = l.mal || err != nil && err != io.EOF
	return n, err
}

func unFitxer(ctx context.Context, src, d *os.Root, from, to string, size int64) error {
	in, err := src.Open(from)
	if err != nil {
		return noObert(err)
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil || !fi.Mode().IsRegular() || fi.Size() != size {
		return errCanviat
	}
	out, err := d.OpenFile(to, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return errCopia
	}
	defer out.Close()
	h, back := sha256.New(), sha256.New()
	l := &lector{ctx: ctx, r: io.LimitReader(in, size+1)}
	n, err := io.Copy(io.MultiWriter(out, h), l)
	if err != nil {
		if l.mal {
			return errNoLlegit
		}
		return errCopia
	}
	if n != size {
		return errCanviat
	}
	if out.Sync() != nil {
		return errCopia
	}
	if _, err := out.Seek(0, io.SeekStart); err != nil {
		return errCopia
	}
	if _, err := io.Copy(back, &lector{ctx: ctx, r: out}); err != nil || !bytes.Equal(h.Sum(nil), back.Sum(nil)) {
		return errCopia
	}
	return nil
}

// accio is one line of accions.jsonl: what the organism did, each line
// chained to the one before by its hash.
type accio struct {
	Seq      int       `json:"seq"`
	Hora     time.Time `json:"hora"`
	Que      string    `json:"que"`
	Projecte string    `json:"projecte"`
	A        string    `json:"a"`
	Fitxers  int       `json:"fitxers"`
	Bytes    int64     `json:"bytes"`
	Com      string    `json:"com"`              // comença, feta, aturada or falla
	Fitxer   string    `json:"fitxer,omitempty"` // the one it failed at
	Anterior string    `json:"anterior"`
}

func (c *casa) accions() (l []accio, last string, err error) {
	raw, err := os.ReadFile(c.path(fileAccions))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	for i, line := range bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n")) {
		var a accio
		if json.Unmarshal(line, &a) != nil || a.Seq != i+1 || a.Anterior != last {
			return l, last, errRegistre
		}
		sum := sha256.Sum256(line)
		l, last = append(l, a), hex.EncodeToString(sum[:])
	}
	return l, last, nil
}

// apunta adds a line. With a register that does not chain it refuses, and so
// nothing is done.
func (c *casa) apunta(a accio, how string) error {
	l, last, err := c.accions()
	if err != nil {
		return err
	}
	a.Seq, a.Hora, a.Com, a.Anterior = len(l)+1, c.ara(), how, last
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(c.path(fileAccions), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	return errors.Join(err, f.Sync(), f.Close())
}

// EstatCarpeta is what the page shows of the folder.
type EstatCarpeta struct {
	Carpeta
	Accions []accio `json:"accions"` // the last ones, newest first
}

func (c *casa) carpeta() (EstatCarpeta, error) {
	k, err := c.llegeixCarpeta()
	if err != nil {
		return EstatCarpeta{}, err
	}
	l, _, err := c.accions()
	slices.Reverse(l)
	e := EstatCarpeta{Carpeta: k, Accions: append([]accio{}, l[:min(len(l), 10)]...)}
	e.Respostes = nil
	return e, err
}
