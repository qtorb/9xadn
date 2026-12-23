package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/qtorb/9xadn/colonia"
)

const maxRepos, maxText = 60, 2 << 20

// cau guarda una còpia superficial de cada repo del territori.
type cau struct {
	dir    string
	camins map[string][]string
}

func (c *cau) ruta(repo string) string { return filepath.Join(c.dir, filepath.FromSlash(repo)) }

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_LFS_SKIP_SMUDGE=1")
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func (c *cau) porta(repo string) error {
	d := c.ruta(repo)
	if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
		if _, err := git(d, "fetch", "-q", "--depth", "1", "origin", "HEAD"); err != nil {
			return err
		}
		_, err := git(d, "reset", "-q", "--hard", "FETCH_HEAD")
		return err
	}
	if err := os.MkdirAll(filepath.Dir(d), 0o700); err != nil {
		return err
	}
	abs, err := filepath.Abs(d)
	if err != nil {
		return err
	}
	_, err = git(c.dir, "clone", "-q", "--depth", "1", "https://github.com/"+repo, abs)
	return err
}

func (c *cau) Camins(repo string) ([]string, bool) {
	if p, ok := c.camins[repo]; ok {
		return p, true
	}
	if _, err := os.Stat(filepath.Join(c.ruta(repo), ".git")); err != nil {
		return nil, false
	}
	out, err := git(c.ruta(repo), "ls-files", "-z")
	if err != nil {
		return nil, false
	}
	p := strings.Split(strings.Trim(out, "\x00"), "\x00")
	if c.camins == nil {
		c.camins = map[string][]string{}
	}
	c.camins[repo] = p
	return p, true
}

func (c *cau) Text(repo, cami string) (string, bool) {
	p := filepath.Join(c.ruta(repo), filepath.FromSlash(cami))
	fi, err := os.Lstat(p) // un enllaç no surt mai del repo
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxText {
		return "", false
	}
	b, err := os.ReadFile(p)
	return string(b), err == nil
}

var (
	canonic  = regexp.MustCompile(`<link rel="canonical" href="https://([a-z0-9.-]+)/`)
	mencions = regexp.MustCompile(`\.(md|json|ya?ml|html|txt|go|js|mjs|ts|py|php|toml|sh)$`)
)

// descobreix surt de la llavor i segueix les mencions a altres repos del
// mateix propietari. El que no és seu no se segueix.
func (k *casa) descobreix(c *cau) (colonia.Territori, error) {
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return colonia.Territori{}, err
	}
	re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(k.col.Propietari) + `/([a-z0-9][a-z0-9._-]{1,60})`)
	t := colonia.Territori{Vist: k.ara().UTC().Format(time.RFC3339)}
	type pas struct{ nom, des string }
	cua, vist := []pas{{k.col.Llavor, ""}}, map[string]bool{strings.ToLower(k.col.Llavor): true}
	for len(cua) > 0 && len(t.Repos) < maxRepos {
		p := cua[0]
		cua = cua[1:]
		r := colonia.Repo{Nom: p.nom, Des: p.des, Porta: "llegible", Public: true}
		if info, err := k.gh.repo(p.nom); err == nil {
			r.Nom, r.Public, r.Branca = info.Nom, !info.Privat, info.Branca
		}
		if err := c.porta(r.Nom); err != nil {
			if r.Branca != "" || p.des == "" {
				r.Porta = "tancada"
				t.Repos = append(t.Repos, r)
			}
			continue // una menció que no porta enlloc
		}
		d := c.ruta(r.Nom)
		if r.Branca == "" {
			r.Branca, _ = git(d, "rev-parse", "--abbrev-ref", "HEAD")
		}
		r.Commit, _ = git(d, "rev-parse", "HEAD")
		r.Data, _ = git(d, "log", "-1", "--format=%cs")
		camins, _ := c.Camins(r.Nom)
		r.Fitxers = len(camins)
		for _, f := range camins {
			base := filepath.Base(f)
			if base != "CNAME" && !mencions.MatchString(f) {
				continue
			}
			text, ok := c.Text(r.Nom, f)
			if !ok {
				continue
			}
			for _, m := range re.FindAllStringSubmatch(text, -1) {
				nom := strings.TrimSuffix(strings.TrimRight(m[1], "._-"), ".git")
				if clau := strings.ToLower(k.col.Propietari + "/" + nom); nom != "" && !vist[clau] {
					vist[clau] = true
					cua = append(cua, pas{k.col.Propietari + "/" + nom, r.Nom})
				}
			}
			if m := canonic.FindStringSubmatch(text); m != nil && (base == "index.html") {
				r.Dominis = append(r.Dominis, m[1])
			}
			switch {
			case base == "CNAME":
				r.Dominis = append(r.Dominis, strings.TrimSpace(text))
			case f == "package.json":
				var j struct{ Dependencies map[string]string }
				if json.Unmarshal([]byte(text), &j) == nil {
					for d := range j.Dependencies {
						r.Dependeix = append(r.Dependeix, d)
					}
				}
			case f == "go.mod":
				for _, l := range strings.Split(text, "\n") {
					if w := strings.Fields(l); len(w) == 2 && strings.HasPrefix(l, "\t") {
						r.Dependeix = append(r.Dependeix, w[0])
					}
				}
			}
		}
		for _, l := range []*[]string{&r.Dominis, &r.Dependeix} {
			slices.Sort(*l)
			*l = slices.Compact(*l)
		}
		fmt.Printf("descobreix %s (des de %s)\n", r.Nom, p.des)
		t.Repos = append(t.Repos, r)
	}
	colonia.Ordena(&t)
	return t, nil
}

type github struct {
	testimoni, base string
	http            *http.Client
}

func nouGithub(testimoni string) *github {
	return &github{testimoni, "https://api.github.com", &http.Client{Timeout: 30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (g *github) crida(metode, ruta string, cos, out any) error {
	var b io.Reader
	if cos != nil {
		j, err := json.Marshal(cos)
		if err != nil {
			return err
		}
		b = bytes.NewReader(j)
	}
	req, err := http.NewRequest(metode, g.base+ruta, b)
	if err != nil {
		return err
	}
	if g.testimoni != "" {
		req.Header.Set("Authorization", "Bearer "+g.testimoni)
	}
	if cos != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "9xadn-organisme")
	res, err := g.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("%s %s: %d", metode, ruta, res.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(out)
}

type infoRepo struct {
	Nom    string `json:"full_name"`
	Privat bool   `json:"private"`
	Branca string `json:"default_branch"`
}

func (g *github) repo(nom string) (r infoRepo, err error) {
	return r, g.crida("GET", "/repos/"+nom, nil, &r)
}

type obert struct {
	URL string `json:"html_url"`
}

func (g *github) incidencia(repo, titol, cos string) (string, error) {
	var o obert
	err := g.crida("POST", "/repos/"+repo+"/issues", map[string]string{"title": titol, "body": cos}, &o)
	return o.URL, err
}

// pr puja una branca ja feta i n'obre la PR. No fusiona res.
func (g *github) pr(repo, base, branca, titol, cos string) (string, error) {
	var o obert
	err := g.crida("POST", "/repos/"+repo+"/pulls", map[string]string{"title": titol, "head": branca, "base": base, "body": cos}, &o)
	return o.URL, err
}

// branca fa un sol commit amb els fitxers nous i el puja a una branca nova. No
// toca mai la branca principal, no força res i deixa el cau com era.
func (c *cau) branca(repo, commit, branca, missatge string, nous map[string]string) (err error) {
	d := c.ruta(repo)
	defer func() {
		if _, e := git(d, "checkout", "-q", "-f", "--detach", commit); err == nil {
			err = e
		}
	}()
	if _, err := git(d, "checkout", "-q", "-B", branca, commit); err != nil {
		return err
	}
	for p, t := range nous {
		if err := os.WriteFile(filepath.Join(d, filepath.FromSlash(p)), []byte(t), 0o644); err != nil {
			return err
		}
		if _, err := git(d, "add", "--", p); err != nil {
			return err
		}
	}
	if _, err := git(d, "commit", "-q", "-m", missatge); err != nil {
		return err
	}
	_, err = git(d, "push", "-q", "origin", "refs/heads/"+branca+":refs/heads/"+branca)
	return err
}

// oberta diu si una incidència pròpia encara és oberta.
func (g *github) oberta(on string) bool {
	var o struct {
		State string `json:"state"`
	}
	err := g.crida("GET", "/repos"+strings.TrimPrefix(on, "https://github.com"), nil, &o)
	return err == nil && o.State == "open"
}

// tanca desfà un acte propi: tanca la incidència o la PR. No esborra res.
func (g *github) tanca(on string) error {
	u, err := url.Parse(on)
	if err != nil {
		return err
	}
	p := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(p) != 4 {
		return fmt.Errorf("no sé desfer %s", on)
	}
	tipus := map[string]string{"issues": "issues", "pull": "pulls"}[p[2]]
	if tipus == "" {
		return fmt.Errorf("no sé desfer %s", on)
	}
	return g.crida("PATCH", "/repos/"+p[0]+"/"+p[1]+"/"+tipus+"/"+p[3], map[string]string{"state": "closed"}, nil)
}
