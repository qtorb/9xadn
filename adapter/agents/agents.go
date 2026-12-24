//go:build !js

// Package agents és l'òrgan d'auditoria d'agents (PR 9): mira, només en
// lectura, un repositori Git local i diu quins agents (Claude, Cursor, Codex,
// Grok, Copilot o una persona) hi han fet commits recents, quins fitxers han
// tocat i si dos agents diferents han tocat el mateix fitxer (col·lisió).
//
// Només executa ordres de git de lectura (rev-parse, symbolic-ref, log), amb
// els bloquejos opcionals desactivats, sense paginador, sense fsmonitor,
// sense signatures, sense ajudants de credencials i amb el protocol "ext"
// desactivat; no fa servir cap shell. No llegeix ni torna mai el contingut
// dels fitxers ni modifica el repositori. Els assumptes dels commits que
// semblen contenir un secret (perimetre.ConteSecret) o un nom sensible es
// substitueixen per un text neutre.
//
// Només biblioteca estàndard i el domini pur perimetre.
package agents

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/qtorb/9xadn/perimetre"
)

// Agents reconeguts. Huma és qualsevol commit sense cap marca d'agent.
const (
	AgentClaude  = "claude"
	AgentCursor  = "cursor"
	AgentCodex   = "codex"
	AgentGrok    = "grok"
	AgentCopilot = "copilot"
	AgentHuma    = "huma"
)

// Finestra per defecte de l'auditoria.
const (
	MaxCommits   = 20
	DiesFinestra = 7
	maxSortida   = 4 << 20
	maxFitxersC  = 2000
	TempsMaxim   = 20 * time.Second
)

const (
	assumpteAmagat = "[amagat: l'assumpte sembla contenir un secret]"
	brancaAmagada  = "[amagat: la branca sembla contenir un secret]"
)

var (
	ErrNoRepo    = errors.New("agents: la carpeta no és un repositori Git local")
	ErrGit       = errors.New("agents: no s'ha pogut llegir el repositori Git")
	ErrSenseGit  = errors.New("agents: git no està instal·lat")
	ErrMassaGran = errors.New("agents: historial massa gran per auditar-lo")
)

// Commit és un commit recent amb els agents que hi han deixat petjada.
type Commit struct {
	Hash     string   `json:"hash"`
	Quan     string   `json:"quan"`
	Assumpte string   `json:"assumpte"`
	Agents   []string `json:"agents"`
	Fitxers  []string `json:"fitxers"`
	quan     time.Time
}

// Activitat és el recompte de commits recents d'un agent.
type Activitat struct {
	Agent   string `json:"agent"`
	Commits int    `json:"commits"`
	Darrer  string `json:"darrer,omitempty"`
}

// Lease és un lease d'intent actiu de la porta MCP, per creuar-lo amb els fitxers.
type Lease struct {
	Recurs string
	Agent  string
}

// Colisio és un fitxer tocat per dos o més agents diferents a la finestra.
type Colisio struct {
	Fitxer      string   `json:"fitxer"`
	Agents      []string `json:"agents"`
	Commits     int      `json:"commits"`
	LeaseAgent  string   `json:"lease_agent,omitempty"`
	LeaseRecurs string   `json:"lease_recurs,omitempty"`
}

// Informe és el resultat de l'auditoria d'un repositori.
type Informe struct {
	Arrel     string      `json:"arrel"`
	Branca    string      `json:"branca"`
	Des       string      `json:"des_de"`
	Commits   []Commit    `json:"commits"`
	Activitat []Activitat `json:"activitat"`
	Colisions []Colisio   `json:"colisions"`
}

// ComprovaRepo valida que dir és una carpeta d'un repositori Git local (un
// arbre de treball) i en torna l'arrel absoluta amb els enllaços resolts.
func ComprovaRepo(dir string) (string, error) {
	if dir == "" || !filepath.IsAbs(dir) {
		return "", ErrNoRepo
	}
	fi, err := os.Stat(dir)
	if err != nil || !fi.IsDir() {
		return "", ErrNoRepo
	}
	ctx, cancel := context.WithTimeout(context.Background(), TempsMaxim)
	defer cancel()
	out, err := git(ctx, dir, "rev-parse", "--is-inside-work-tree", "--show-toplevel")
	if err != nil {
		if errors.Is(err, ErrSenseGit) {
			return "", err
		}
		return "", ErrNoRepo
	}
	linies := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(linies) != 2 || strings.TrimSpace(linies[0]) != "true" {
		return "", ErrNoRepo
	}
	arrel := strings.TrimSpace(linies[1])
	if real, err := filepath.EvalSymlinks(arrel); err == nil {
		arrel = real
	}
	return filepath.Clean(arrel), nil
}

// git executa una ordre de git de només lectura dins dir.
func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	bin, err := exec.LookPath("git")
	if err != nil {
		return nil, ErrSenseGit
	}
	base := []string{
		"--no-pager", "--no-optional-locks",
		"-c", "core.fsmonitor=false",
		"-c", "core.hooksPath=" + os.DevNull,
		"-c", "log.showSignature=false",
		"-c", "credential.helper=",
		"-c", "protocol.ext.allow=never",
		"-c", "core.quotepath=false",
		"-C", dir,
	}
	cmd := exec.CommandContext(ctx, bin, append(base, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_PAGER=cat",
		"GIT_CONFIG_NOSYSTEM=1",
		"LC_ALL=C",
	)
	cmd.Stdin = nil
	var out limitada
	cmd.Stdout = &out
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		if out.massa {
			return nil, ErrMassaGran
		}
		return nil, ErrGit
	}
	if out.massa {
		return nil, ErrMassaGran
	}
	return out.b.Bytes(), nil
}

type limitada struct {
	b     bytes.Buffer
	massa bool
}

func (l *limitada) Write(p []byte) (int, error) {
	if l.b.Len()+len(p) > maxSortida {
		l.massa = true
		return 0, ErrMassaGran
	}
	return l.b.Write(p)
}

// marques d'agent, en minúscules. Es busquen com a paraula (lletres i xifres
// al voltant no compten) a l'autor, al correu, als coautors i a la branca.
var marques = []struct {
	agent string
	mot   []string
}{
	{AgentClaude, []string{"claude", "anthropic"}},
	{AgentCursor, []string{"cursor", "cursoragent"}},
	{AgentCodex, []string{"codex"}},
	{AgentGrok, []string{"grok"}},
	{AgentCopilot, []string{"copilot"}},
}

func esMot(r byte) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
}

func conteMot(text, mot string) bool {
	for i := 0; ; {
		j := strings.Index(text[i:], mot)
		if j < 0 {
			return false
		}
		j += i
		abans := j == 0 || !esMot(text[j-1])
		desp := j+len(mot) == len(text) || !esMot(text[j+len(mot)])
		if abans && desp {
			return true
		}
		i = j + 1
	}
}

// agentsEn torna els agents amb marca dins text.
func agentsEn(text string) []string {
	low := strings.ToLower(text)
	var out []string
	for _, m := range marques {
		for _, mot := range m.mot {
			if conteMot(low, mot) {
				out = append(out, m.agent)
				break
			}
		}
	}
	return out
}

// Classifica torna, ordenats, els agents d'un commit a partir de l'autor i
// el seu correu, dels trailers Co-Authored-By / Generated-By i, si no hi ha
// cap marca, del prefix de la branca (p. ex. "claude/panell"). Sense cap
// marca, torna ["huma"].
func Classifica(autor, correu, missatge, branca string) []string {
	set := map[string]bool{}
	for _, a := range agentsEn(autor + " " + correu) {
		set[a] = true
	}
	for _, l := range strings.Split(missatge, "\n") {
		t := strings.ToLower(strings.TrimSpace(l))
		for _, p := range []string{"co-authored-by:", "generated-by:", "assisted-by:", "agent:"} {
			if strings.HasPrefix(t, p) {
				for _, a := range agentsEn(t) {
					set[a] = true
				}
			}
		}
	}
	if len(set) == 0 {
		prefix, _, _ := strings.Cut(strings.ToLower(branca), "/")
		for _, a := range agentsEn(prefix) {
			set[a] = true
		}
	}
	if len(set) == 0 {
		return []string{AgentHuma}
	}
	out := make([]string, 0, len(set))
	for a := range set {
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

func neteja(s string) string {
	s = strings.ToValidUTF8(s, "?")
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	if len(s) > 200 {
		s = s[:200]
		for !utf8.ValidString(s) {
			s = s[:len(s)-1]
		}
	}
	return s
}

func assumpteSegur(s string) string {
	if perimetre.ConteSecret(s) || perimetre.ClauSensible(s) {
		return assumpteAmagat
	}
	return neteja(s)
}

func brancaSegura(s string) string {
	if perimetre.ConteSecret(s) {
		return brancaAmagada
	}
	return neteja(s)
}

// Audita llegeix els últims MaxCommits commits dels últims DiesFinestra dies
// de l'arbre de treball de dir i en fa l'informe. leases són els leases
// d'intents actius de la porta MCP (opcional) per creuar-los amb les col·lisions.
func Audita(ctx context.Context, dir string, ara time.Time, leases []Lease) (*Informe, error) {
	arrel, err := ComprovaRepo(dir)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, TempsMaxim)
	defer cancel()
	inf := &Informe{Arrel: arrel, Commits: []Commit{}, Activitat: []Activitat{}, Colisions: []Colisio{}}
	brancaCrua := ""
	if out, err := git(ctx, arrel, "symbolic-ref", "--short", "-q", "HEAD"); err == nil {
		brancaCrua = strings.TrimSpace(string(out))
		inf.Branca = brancaSegura(brancaCrua)
	} else {
		inf.Branca = "(HEAD separat)"
	}
	des := ara.Add(-DiesFinestra * 24 * time.Hour)
	inf.Des = des.UTC().Format(time.RFC3339)
	// %x1e separa commits, %x1f camps, %x00 el missatge dels fitxers (-z).
	out, err := git(ctx, arrel, "log", "HEAD", "-z", "--no-color", "--no-decorate", "--no-show-signature",
		"--name-only", "--root", "-n", itoa(MaxCommits), "--since="+inf.Des,
		"--format=%x1e%H%x1f%an%x1f%ae%x1f%cI%x1f%s%x1f%B%x1f")
	if err != nil {
		// Un repositori sense cap commit encara: informe buit.
		if _, e2 := git(ctx, arrel, "rev-parse", "--verify", "-q", "HEAD"); e2 != nil {
			return inf, nil
		}
		return nil, err
	}
	inf.Commits = parseja(out, brancaCrua)
	inf.Activitat, inf.Colisions = resumeix(inf.Commits, leases)
	return inf, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func parseja(out []byte, branca string) []Commit {
	res := []Commit{}
	for _, rec := range strings.Split(string(out), "\x1e") {
		if strings.TrimSpace(rec) == "" {
			continue
		}
		camps := strings.SplitN(rec, "\x1f", 7)
		if len(camps) != 7 {
			continue
		}
		c := Commit{Hash: camps[0], Fitxers: []string{}}
		if len(c.Hash) > 12 {
			c.Hash = c.Hash[:12]
		}
		if t, err := time.Parse(time.RFC3339, camps[3]); err == nil {
			c.quan = t
			c.Quan = t.UTC().Format(time.RFC3339)
		}
		c.Assumpte = assumpteSegur(camps[4])
		c.Agents = Classifica(camps[1], camps[2], camps[5], branca)
		for _, f := range strings.Split(camps[6], "\x00") {
			f = strings.TrimPrefix(f, "\n")
			if f == "" || len(c.Fitxers) >= maxFitxersC {
				continue
			}
			if perimetre.ConteSecret(f) {
				f = "[fitxer amagat]"
			}
			c.Fitxers = append(c.Fitxers, neteja(f))
		}
		res = append(res, c)
	}
	return res
}

func resumeix(commits []Commit, leases []Lease) ([]Activitat, []Colisio) {
	act := map[string]*Activitat{}
	tocats := map[string]map[string]bool{}
	nCommits := map[string]int{}
	for _, c := range commits {
		for _, a := range c.Agents {
			x := act[a]
			if x == nil {
				x = &Activitat{Agent: a}
				act[a] = x
			}
			x.Commits++
			if x.Darrer == "" || c.quan.After(parsejaTemps(x.Darrer)) {
				x.Darrer = c.Quan
			}
		}
		for _, f := range c.Fitxers {
			if tocats[f] == nil {
				tocats[f] = map[string]bool{}
			}
			for _, a := range c.Agents {
				tocats[f][a] = true
			}
			nCommits[f]++
		}
	}
	activitat := []Activitat{}
	for _, a := range claus(act) {
		activitat = append(activitat, *act[a])
	}
	sort.SliceStable(activitat, func(i, j int) bool { return activitat[i].Commits > activitat[j].Commits })
	colisions := []Colisio{}
	for _, f := range claus(tocats) {
		if len(tocats[f]) < 2 {
			continue
		}
		col := Colisio{Fitxer: f, Commits: nCommits[f], Agents: []string{}}
		for a := range tocats[f] {
			col.Agents = append(col.Agents, a)
		}
		sort.Strings(col.Agents)
		for _, l := range leases {
			if coincideix(l.Recurs, f) {
				col.LeaseAgent, col.LeaseRecurs = neteja(l.Agent), neteja(l.Recurs)
				break
			}
		}
		colisions = append(colisions, col)
	}
	return activitat, colisions
}

func parsejaTemps(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

func claus[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// coincideix diu si un recurs de lease (p. ex. "repo/docs/a.md", "docs/a.md"
// o una ruta absoluta) es refereix al fitxer f del repositori.
func coincideix(recurs, f string) bool {
	r := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(recurs)), "./")
	if r == "" || f == "" {
		return false
	}
	return r == f || strings.HasSuffix(r, "/"+f)
}
