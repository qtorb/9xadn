package main

// The organism of a place of the beta (B4 of doc 33). Two commands, both run
// by the systemd units of the place, as its own user:
//
//	neix-placa --data DIR   when the motor has left a request in DIR: checks
//	                        each repository at GitHub, creates the organism
//	                        and runs its first cycle.
//	tick --data DIR --beta  each day: the cycle of the one organism of DIR.
//
// Both read api.github.com with the token of the beta (public repositories
// only), the first cycle in llista and the others in agenda, with no draw, no external model and no Dependabot route.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/qtorb/9xadn/adapter/github"
	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/naixement"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// tokenBetaCredential is the name of the systemd credential with the token
// of the beta: one that sees public repositories only and has no other
// permission. It is not the name of the credential of the Xen #1, so a unit
// of a place given that one by mistake does not use it.
const tokenBetaCredential = "github-beta"

// liveGitHubBeta is api.github.com for a place of the beta. Under systemd
// the credential must be there; without systemd it reads without a token,
// which sees public repositories too.
func liveGitHubBeta(repos []string) (font.Font, error) {
	token := ""
	if os.Getenv("CREDENTIALS_DIRECTORY") != "" {
		var err error
		if token, err = github.TokenFromCredentials(tokenBetaCredential); err != nil {
			return nil, err
		}
		if token == "" {
			return nil, errors.New("xen-run: the credential of the beta is empty")
		}
	}
	return github.New(github.Options{Token: token, Repos: repos, SenseAlertes: true})
}

// xenDe returns the one organism of the folder of a place, or "".
func xenDe(data string) (string, error) {
	entries, err := os.ReadDir(data)
	if err != nil {
		return "", err
	}
	id := ""
	for _, e := range entries {
		if !explore.ValidXenID(e.Name()) {
			continue
		}
		if id != "" {
			return "", errors.New("more than one organism in the folder of a place")
		}
		id = e.Name()
	}
	return id, nil
}

// noDisponible reports whether GitHub says the token cannot see a
// repository: it is not there, it is private, or it was taken down.
func noDisponible(err error) bool {
	// A renamed or moved repository answers with a redirect, which the
	// client never follows: under the name asked there is nothing. A 403 is
	// not here: GitHub also answers it for a secondary limit, and the person
	// would be told that their repository is gone. It counts as «github».
	var s *github.StatusError
	return errors.Is(err, github.ErrRedirect) || (errors.As(err, &s) && (s.Status == 404 || s.Status == 451))
}

// comprova asks GitHub for the repository itself and says whether it may be
// read: "" if it is there and public, MotiuNoDisponible if it is not there
// or is private, MotiuGitHub if GitHub did not say. «Public» is read from
// the answer («private»: false) and never supposed: the token of the beta
// sees only public repositories, and this is the second fence if one day it
// saw more. It is asked before the birth and before every cycle (S28): a
// repository that was public yesterday may be private today.
func comprova(ctx context.Context, f font.Font, r string) string {
	resp, err := f.Get(ctx, font.Request{Path: "/repos/" + r})
	if ctx.Err() != nil {
		return naixement.MotiuGitHub
	}
	if noDisponible(err) {
		return naixement.MotiuNoDisponible
	} else if err != nil {
		return naixement.MotiuGitHub
	}
	var v struct {
		Private  *bool  `json:"private"`
		FullName string `json:"full_name"`
	}
	if json.Unmarshal(resp.Body, &v) != nil || v.Private == nil {
		return naixement.MotiuGitHub
	}
	// A private one, or another repository under the name asked (GitHub
	// follows a rename): the same answer as one that is not there.
	if *v.Private || strings.ToLower(v.FullName) != r {
		return naixement.MotiuNoDisponible
	}
	return ""
}

// neixBeta serves the request of the place, if there is one. Whatever
// happens the request is taken away at the end with how it went, so the
// unit that watches it is not started again for the same request.
func neixBeta(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, data string, e env) int {
	repos, err := naixement.Solicitud(data)
	if errors.Is(err, naixement.ErrCap) {
		fmt.Fprintln(stdout, "cap sol·licitud")
		return 0
	}
	acaba := func(repo, motiu string) int {
		if err := naixement.Acaba(data, repo, motiu); err != nil {
			return code(stderr, "estat_no_escrit", "")
		}
		if motiu != "" {
			fmt.Fprintln(stdout, "sol·licitud acabada sense organisme: "+motiu)
		}
		return 0
	}
	if err != nil {
		return acaba("", naixement.MotiuIntern)
	}
	// A place has one organism: a second request never makes another.
	if id, err := xenDe(data); err != nil {
		return acaba("", naixement.MotiuIntern)
	} else if id != "" {
		return acaba("", "")
	}
	f, err := e.githubBeta(repos)
	if err != nil {
		return acaba("", naixement.MotiuGitHub)
	}
	// Each repository must be there and public, said by GitHub itself and
	// read from its answer: the token of the beta sees only public ones, and
	// this is the second fence if one day it saw more.
	for _, r := range repos {
		if m := comprova(ctx, f, r); m != "" {
			if ctx.Err() != nil {
				return acaba("", naixement.MotiuGitHub)
			}
			return acaba(r, m)
		}
	}
	src := make([]string, len(repos))
	for i, r := range repos {
		src[i] = "github:" + r
	}
	t, err := app.CrearProjectes(j, rand.Reader, src)
	if err != nil {
		return acaba("", naixement.MotiuIntern)
	}
	fmt.Fprintf(stdout, "organisme creat amb %d fonts\n", len(t.Sources))
	// The first reading, of all of them, now and not tomorrow. If it fails the organism is
	// there all the same, and the cycle of every day will read.
	c := cicleBeta(ctx, stdout, stderr, j, data, f, e.clock(), t.XenID, repos, projectes.ModeList, false)
	if r := acaba("", ""); r != 0 {
		return r
	}
	return c
}

// tickBeta runs today's cycle of the one organism of the place.
func tickBeta(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, data string, e env) int {
	id, err := xenDe(data)
	if err != nil {
		return fail(stderr, err)
	}
	if id == "" {
		fmt.Fprintln(stdout, "plaça sense organisme: cap lectura")
		return 0
	}
	sources, err := app.FontsV2(j, id)
	if err != nil {
		return failV2(stderr, err)
	}
	// The fence of a place: its sources are what a sign-up may choose.
	var repos []string
	for _, s := range sources {
		repos = append(repos, strings.TrimPrefix(s, "github:"))
	}
	if canon, err := naixement.Repos(repos); err != nil || len(canon) != len(repos) {
		return failV2(stderr, errNotAllowed)
	}
	if paused, err := app.PausadaV2(j, id); err != nil {
		return failV2(stderr, err)
	} else if paused {
		fmt.Fprintln(stdout, "Xen en pausa: cap lectura, cap cicle")
		return 0
	}
	f, err := e.githubBeta(repos)
	if err != nil {
		return code(stderr, "font_unavailable", "")
	}
	return cicleBeta(ctx, stdout, stderr, j, data, f, e.clock(), id, repos, projectes.ModeAgenda, true)
}

// cicleBeta is one cycle of a place, with no draw and no alerts. The first
// one is a llista: the person has just chosen up to 3 repositories and sees
// all of them read, not one (as the beta of the browser does). From the second
// on it is an agenda, and the organism chooses. With
// comprovar (S28), before the first request of the cycle each repository
// must still be there and public; one that is not, or that GitHub does not
// answer for, is closed for this cycle and nothing under it is asked. The
// birth has just checked them and passes false. After the cycle, the
// repositories GitHub no longer shows are noted for the app, so a
// repository that went private or away is said as such and not as a day
// with nothing.
func cicleBeta(ctx context.Context, stdout, stderr io.Writer, j *files.Journal, data string, f font.Font, clock explore.Clock, xenID string, repos []string, mode string, comprovar bool) int {
	o := &observa{f: f, llista: repos, repos: map[string]bool{}, estat: map[string]bool{}, tancats: map[string]string{}, comprovat: !comprovar}
	for _, r := range repos {
		o.repos["/repos/"+r] = true
	}
	day := clock.Today()
	res, err := app.CicleProjectes(ctx, j, o, clock, xenID, mode, app.SenseAlertes())
	if err != nil {
		return failV2(stderr, err)
	}
	if !res.Skipped {
		var fora []string
		for _, r := range repos {
			if o.tancats[r] == naixement.MotiuNoDisponible || o.estat["/repos/"+r] {
				fora = append(fora, r)
			}
		}
		if ctx.Err() != nil {
			return failV2(stderr, app.ErrInterrupted)
		}
		if err := naixement.DesaFonts(data, day, fora); err != nil {
			fmt.Fprintln(stderr, "xen-run: avís fonts_estat_no_escrit")
		}
	}
	printCicleBeta(stdout, res, day)
	return 0
}

// printCicleBeta writes what a cycle of a place did: counts and nothing
// else. The output goes to the journal of the server, and the nodes of a
// proposal or of an action carry the name of a person's repository.
func printCicleBeta(w io.Writer, res app.ResultV2, day int) {
	if res.Skipped {
		fmt.Fprintf(w, "cicle %d ja fet el dia %d: no s'ha escrit res\n", res.Cycle, day)
		return
	}
	fmt.Fprintf(w, "cicle %d: %d peticions, %d fallides, %d propostes, %d accions\n", res.Cycle, res.Requests, res.Failures, len(res.Proposals), len(res.Actions))
}

// observa passes on the requests of the open repositories and refuses,
// without asking GitHub, those of a closed one. For the own route of each
// repository of the organism it notes whether GitHub answered that it is
// not there (true) or anything else (false).
type observa struct {
	f      font.Font
	llista []string
	mu     sync.Mutex
	repos  map[string]bool // the routes "/repos/owner/name" of the organism
	estat  map[string]bool
	// comprovat: the check before the cycle is done. It runs at the first
	// request, so a day whose cycle is already done asks nothing.
	comprovat bool
	tancats   map[string]string // "owner/name" → why it is closed for this cycle
}

// repoDe returns the "owner/name" of a route "/repos/owner/name[/…]".
func repoDe(path string) string {
	parts := strings.SplitN(strings.TrimPrefix(path, "/repos/"), "/", 3)
	if !strings.HasPrefix(path, "/repos/") || len(parts) < 2 {
		return ""
	}
	return parts[0] + "/" + parts[1]
}

func (o *observa) Get(ctx context.Context, r font.Request) (font.Response, error) {
	o.mu.Lock()
	if !o.comprovat {
		o.comprovat = true
		for _, repo := range o.llista {
			if m := comprova(ctx, o.f, repo); m != "" {
				o.tancats[repo] = m
			}
		}
	}
	m, tancat := o.tancats[repoDe(r.Path)]
	o.mu.Unlock()
	if tancat {
		// The cycle notes a failed source, with no content.
		if m == naixement.MotiuNoDisponible {
			return font.Response{}, &github.StatusError{Status: 404}
		}
		return font.Response{}, &github.StatusError{Status: 503}
	}
	resp, err := o.f.Get(ctx, r)
	if o.repos[r.Path] && len(r.Query) == 0 {
		o.mu.Lock()
		o.estat[r.Path] = o.estat[r.Path] || noDisponible(err)
		o.mu.Unlock()
	}
	// The runs GitHub makes by itself are not the CI of the project, as in
	// the beta of the browser.
	if err == nil && r.Path == "/repos/"+repoDe(r.Path)+"/actions/runs" {
		resp.Body = github.SensDinamics(resp.Body)
	}
	return resp, err
}
