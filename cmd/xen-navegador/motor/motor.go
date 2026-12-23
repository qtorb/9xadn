// Package motor is the engine of the public beta, which runs whole inside the
// browser of the person (cmd/xen-navegador, WebAssembly): one public
// repository, no token, no account and no server.
//
// It composes what already exists and changes none of it: app (the cycle),
// adapter/github (GET to api.github.com only, CTO51), projectes, detect and
// vista. The register leaves this package only as the text the page keeps in
// the browser.
package motor

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/qtorb/9xadn/adapter/clock/system"
	"github.com/qtorb/9xadn/adapter/github"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

// Errors the page has a text for.
var (
	ErrRepo   = errors.New("repo")      // not OWNER/REPO
	ErrTrobat = errors.New("no_trobat") // GitHub answers 404: it does not exist or it is private
	ErrLimit  = errors.New("limit")     // the 60 requests per hour are spent
	ErrXarxa  = errors.New("xarxa")     // GitHub could not be reached
	ErrFet    = errors.New("ja_fet")    // the cycle of the day was already done
)

// Motor runs cycles. Transport and Rand come from outside; Now is for tests.
type Motor struct {
	Transport http.RoundTripper
	Rand      io.Reader
	Now       func() time.Time
	Reset     string // epoch seconds when GitHub gives requests again, after ErrLimit
}

// Vista is what the page shows. Titols are untrusted text: the page must only
// write them as text, never as HTML.
type Vista struct {
	Repo      string       `json:"repo"`
	Cicle     int          `json:"cicle"`
	Dia       string       `json:"dia"`
	Avui      bool         `json:"avui"` // the cycle of today (UTC) is done
	Mode      string       `json:"mode"`
	Peticions int          `json:"peticions"`
	Llegit    vista.Counts `json:"llegit"`
	Fallides  []string     `json:"fallides"`
	Troballes []Troballa   `json:"troballes"`
	Passos    []Pas        `json:"passos"`
	Mirat     []Mirat      `json:"mirat"`
}

// Troballa is one proposal: the detector and its fields, for the page to word.
type Troballa struct {
	Seq       int               `json:"seq"`
	Detector  string            `json:"detector"`
	Camps     map[string]string `json:"camps"`
	Titol     string            `json:"titol,omitempty"` // untrusted, of the node proposed
	Fitxer    string            `json:"fitxer,omitempty"`
	Enllacos  []string          `json:"enllacos"`
	Plantilla string            `json:"plantilla"`
	Resposta  string            `json:"resposta,omitempty"`
}

// Pas is one step of the walk of an agenda cycle.
type Pas struct {
	De    Mirat  `json:"de"`
	A     Mirat  `json:"a"`
	Grup  string `json:"grup,omitempty"`
	Torna bool   `json:"torna,omitempty"`
}

// Mirat is one thing the cycle read.
type Mirat struct {
	Tipus string         `json:"tipus"`
	Ref   string         `json:"ref"` // number, short SHA or path
	Titol string         `json:"titol,omitempty"`
	URL   string         `json:"url,omitempty"`
	Atrs  map[string]int `json:"atrs,omitempty"`
}

var repoRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}/[A-Za-z0-9._-]{1,100}$`)

// NetejaRepo takes OWNER/REPO or the address of a repository on github.com.
func NetejaRepo(s string) (string, error) {
	s = strings.TrimSpace(s)
	for _, p := range []string{"https://", "http://", "www.", "github.com/"} {
		if len(s) >= len(p) && strings.EqualFold(s[:len(p)], p) {
			s = s[len(p):]
		}
	}
	s, _, _ = strings.Cut(s, "?")
	s, _, _ = strings.Cut(s, "#")
	parts := strings.Split(strings.Trim(s, "/"), "/")
	if len(parts) < 2 {
		return "", ErrRepo
	}
	s = strings.ToLower(parts[0] + "/" + strings.TrimSuffix(parts[1], ".git"))
	if !repoRe.MatchString(s) || projectes.SourceRepo("github:"+s) == "" {
		return "", ErrRepo
	}
	return s, nil
}

// Comenca makes an organism for a public repository and runs its first cycle,
// which reads the whole list. Nothing is returned to keep unless GitHub
// answered for the repository.
func (m *Motor) Comenca(ctx context.Context, repo string) (string, error) {
	repo, err := NetejaRepo(repo)
	if err != nil {
		return "", err
	}
	r := &registre{}
	t, err := app.CrearProjectes(r, m.Rand, []string{"github:" + repo})
	if err != nil {
		return "", err
	}
	return m.cicle(ctx, r, t.XenID, repo, projectes.ModeList)
}

// Continua runs the cycle of another day. From the second on the organism
// picks its own path (agenda).
func (m *Motor) Continua(ctx context.Context, saved string) (string, error) {
	r, _, err := obre(saved)
	if err != nil {
		return "", err
	}
	t, _, _, err := r.LoadV2("")
	if err != nil {
		return "", err
	}
	if len(t.Sources) != 1 {
		return "", ErrDesat
	}
	return m.cicle(ctx, r, t.XenID, strings.TrimPrefix(t.Sources[0], "github:"), projectes.ModeAgenda)
}

func (m *Motor) clock() system.Clock { return system.Clock{Now: m.Now} }

func (m *Motor) cicle(ctx context.Context, r *registre, id, repo, mode string) (string, error) {
	c, err := github.New(github.Options{Repos: []string{repo}, Transport: &capcaleres{next: m.Transport, m: m}, Now: m.Now})
	if err != nil {
		return "", ErrRepo
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	f := &fontVigilada{next: c, base: "/repos/" + repo, cancel: cancel}
	res, err := app.CicleProjectes(ctx, r, f, m.clock(), id, mode)
	switch {
	case f.stop != nil:
		return "", f.stop
	case err != nil:
		return "", err
	case res.Skipped:
		return "", ErrFet
	}
	return r.desa(f.fallides)
}

// fontVigilada stops the cycle, before anything is written, when there is no
// repository to read or no requests left: a half-read cycle would be kept as
// the cycle of the day. The other failures stay in the register as always.
type fontVigilada struct {
	next     font.Font
	base     string
	cancel   context.CancelFunc
	stop     error
	fallides []string
}

func (f *fontVigilada) Get(ctx context.Context, q font.Request) (font.Response, error) {
	resp, err := f.next.Get(ctx, q)
	if err == nil {
		if q.Path == f.base+"/actions/runs" {
			resp.Body = sensDinamics(resp.Body)
		}
		return resp, nil
	}
	var st *github.StatusError
	switch {
	case errors.Is(err, github.ErrRateLimit):
		f.stop = ErrLimit
	case !errors.As(err, &st):
		f.stop = ErrXarxa
	case q.Path == f.base && st.Status == http.StatusNotFound:
		f.stop = ErrTrobat
	case q.Path == f.base:
		f.stop = ErrXarxa
	}
	if f.stop != nil {
		f.cancel()
		return resp, err
	}
	what, _, _ := strings.Cut(strings.TrimPrefix(q.Path, f.base+"/"), "/")
	if !slices.Contains(f.fallides, what) {
		f.fallides = append(f.fallides, what)
	}
	return resp, err
}

// sensDinamics takes out the runs GitHub makes by itself (Dependabot updates,
// Pages: their workflow is under dynamic/, not in the repository). They are not
// the CI of the project, and the detector would propose them as a CI in red.
func sensDinamics(body []byte) []byte {
	var l struct {
		Runs []json.RawMessage `json:"workflow_runs"`
	}
	if json.Unmarshal(body, &l) != nil {
		return body
	}
	keep := []json.RawMessage{}
	for _, r := range l.Runs {
		var x struct {
			Path string `json:"path"`
		}
		if json.Unmarshal(r, &x) == nil && strings.HasPrefix(x.Path, "dynamic/") {
			continue
		}
		keep = append(keep, r)
	}
	out, err := json.Marshal(map[string]any{"workflow_runs": keep})
	if err != nil {
		return body
	}
	return out
}

// capcaleres asks fetch to refuse redirects and send no cookies (in a browser
// the client cannot refuse a redirect by itself), sends no header that needs a
// preflight, and notes when GitHub gives requests again.
type capcaleres struct {
	next http.RoundTripper
	m    *Motor
}

func (c *capcaleres) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	// Safari and Firefox send a User-Agent set by the program, and then ask
	// GitHub first (OPTIONS) whether they may. With Accept alone the request is
	// a simple one in every browser: no preflight. The browser sends its own
	// User-Agent, and the API version is the default of GitHub.
	r.Header.Del("User-Agent")
	r.Header.Del("X-GitHub-Api-Version")
	r.Header.Set("js.fetch:redirect", "error")
	r.Header.Set("js.fetch:credentials", "omit")
	resp, err := c.next.RoundTrip(r)
	if err == nil {
		if n, e := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); e == nil {
			c.m.Reset = strconv.FormatInt(n, 10)
		}
	}
	return resp, err
}

// Respon writes the answer of the person to a proposal.
func (m *Motor) Respon(saved string, seq int, answer string) (string, error) {
	r, fallides, err := obre(saved)
	if err != nil {
		return "", err
	}
	t, _, _, err := r.LoadV2("")
	if err != nil {
		return "", err
	}
	if err := app.RespondreV2(r, m.clock(), t.XenID, seq, answer); err != nil {
		return "", err
	}
	return r.desa(fallides)
}

// Mostra is the view of the last cycle.
func (m *Motor) Mostra(saved string) (Vista, error) {
	r, fallides, err := obre(saved)
	if err != nil {
		return Vista{}, err
	}
	t, store, _, err := r.LoadV2("")
	if err != nil {
		return Vista{}, err
	}
	start := -1
	for i, e := range t.Events {
		if e.Kind == projectes.KindMode {
			start = i
		}
	}
	if start < 0 || len(t.Sources) != 1 {
		return Vista{}, ErrDesat
	}
	open := t.Events[start]
	d := vista.Build(t, store, vista.Options{Day: open.Day})
	v := Vista{Repo: strings.TrimPrefix(t.Sources[0], "github:"), Cicle: open.Cycle, Dia: d.Date, Mode: open.Mode,
		Avui: open.Day >= m.clock().Today(), Fallides: slices.Clone(fallides), Troballes: []Troballa{}, Passos: []Pas{}, Mirat: []Mirat{}}
	if v.Fallides == nil {
		v.Fallides = []string{}
	}
	if d.Requests != nil {
		v.Peticions = *d.Requests
	}
	if d.Read != nil {
		v.Llegit = *d.Read
	}
	links := map[int][]string{}
	for _, f := range d.Findings {
		links[f.Seq] = f.Links
	}
	answers := map[int]string{}
	last := map[string]projectes.Node{}
	var order []string
	for _, e := range t.Events[start:] {
		if e.Kind == projectes.KindAnswer {
			answers[e.Ref] = e.Answer
		}
		if e.Cycle != open.Cycle || e.Kind == projectes.KindProposal {
			continue
		}
		for _, h := range e.Obs {
			n := store[h]
			if _, ok := last[n.ID]; !ok {
				order = append(order, n.ID)
			}
			last[n.ID] = n
		}
	}
	for _, e := range t.Events[start:] {
		if e.Cycle != open.Cycle {
			continue
		}
		switch e.Kind {
		case projectes.KindProposal:
			name, _, _ := strings.Cut(e.Detector, "/")
			x := Troballa{Seq: e.Seq, Detector: name, Camps: e.Fields, Enllacos: links[e.Seq], Plantilla: e.Template, Resposta: answers[e.Seq], Titol: last[e.Node].Title}
			for _, h := range e.Obs {
				n := store[h]
				for _, p := range n.Paths {
					if e.Fields["file"] != "" && projectes.FileID(projectes.RepoOf(n.ID), p) == e.Fields["file"] {
						x.Fitxer = p
					}
				}
			}
			v.Troballes = append(v.Troballes, x)
		case projectes.KindStep:
			v.Passos = append(v.Passos, Pas{De: mirat(e.From, last), A: mirat(e.To, last), Grup: projectes.RelGroup(e.Via)})
		case projectes.KindBack:
			v.Passos = append(v.Passos, Pas{De: mirat(e.From, last), A: mirat(e.To, last), Torna: true})
		}
	}
	for _, id := range order {
		if k := projectes.KindOf(id); k != projectes.NodeRepo && k != projectes.NodeFile {
			v.Mirat = append(v.Mirat, mirat(id, last))
		}
	}
	return v, nil
}

// mirat names a node. The address is built from its ID, never from the source.
func mirat(id string, read map[string]projectes.Node) Mirat {
	n := read[id]
	x := Mirat{Tipus: projectes.KindOf(id), Titol: n.Title, Atrs: n.Attrs, Ref: id[strings.LastIndex(id, "/")+1:]}
	page := "https://github.com/" + strings.TrimPrefix(projectes.RepoOf(id), "gh:")
	switch x.Tipus {
	case projectes.NodeRepo:
		x.Ref, x.URL = strings.TrimPrefix(id, "gh:"), page
	case projectes.NodeIssue:
		x.URL = page + "/issues/" + x.Ref
	case projectes.NodePR:
		x.URL = page + "/pull/" + x.Ref
	case projectes.NodeRun:
		x.URL = page + "/actions/runs/" + x.Ref
	case projectes.NodeCommit:
		x.URL = page + "/commit/" + x.Ref
		x.Ref = x.Ref[:7]
	}
	return x
}
