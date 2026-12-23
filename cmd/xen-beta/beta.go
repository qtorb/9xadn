package main

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/qtorb/9xadn/adapter/github"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// Codes of what the page must say when something stops a cycle.
const (
	errRepo     = "repo_invalid" // what was written is not a repository
	errNoTrobat = "no_trobat"    // 404: it does not exist or it is private
	errLimit    = "limit"        // rate limit of GitHub for this IP
	errXarxa    = "xarxa"        // the network, a timeout or a server error
	errCanviNom = "canvi_nom"    // the repository answered with a redirect
	errDanyat   = "danyat"       // the register kept does not pass the checks
	errDesar    = "desar"        // the browser could not write the register
	errIntern   = "intern"
)

// Beta is the organism of one page.
type Beta struct {
	// Font builds the GitHub source for one repository ("owner/repo").
	Font func(repo string) (font.Font, error)
	// Reset says, after a rate limit, when GitHub lets this IP ask again
	// (epoch seconds), or 0.
	Reset func() int64
	Clock explore.Clock
	Rand  io.Reader
	M     magatzem // nil: the browser cannot keep anything

	j *registre
}

// Obre shows what the browser keeps. If the day has changed, it runs the
// cycle of today first.
func (b *Beta) Obre(ctx context.Context) Pantalla {
	b.j = &registre{m: b.M}
	if err := b.j.carrega(); err != nil {
		if errors.Is(err, errCorrupt) {
			return b.falla(errDanyat)
		}
		// The store failed: carry on without it, and say so.
		b.M, b.j = nil, &registre{}
	}
	if !b.j.te {
		return b.pantalla("buit")
	}
	if _, err := app.VerificarV2(b.j, b.j.t.XenID); err != nil {
		b.j = &registre{m: b.M}
		return b.falla(errDanyat)
	}
	return b.cicle(ctx, nil)
}

// Comenca makes the organism for the repository the person wrote and runs
// its first cycle. If there is one already, it only shows it.
func (b *Beta) Comenca(ctx context.Context, text string) Pantalla {
	if b.j == nil {
		b.j = &registre{m: b.M}
	}
	if b.j.te {
		return b.cicle(ctx, nil)
	}
	owner, repo, ok := parseRepo(text)
	if !ok {
		return b.falla(errRepo)
	}
	f, err := b.Font(owner + "/" + repo)
	if err != nil {
		return b.falla(errRepo)
	}
	// One request before anything is made: does the repository answer?
	q := font.Request{Path: "/repos/" + owner + "/" + repo}
	resp, err := f.Get(ctx, q)
	if err != nil {
		return b.falla(b.codi(err, false))
	}
	if _, err := app.CrearProjectes(b.j, b.Rand, []string{"github:" + owner + "/" + repo}); err != nil {
		if errors.Is(err, errVersio) {
			// Another tab made it first: show that one.
			return b.Obre(ctx)
		}
		return b.falla(errDesar)
	}
	return b.cicle(ctx, &fontBeta{f: f, primera: map[string]font.Response{q.Key(): resp}})
}

// codi turns an error of a read into what the page says.
func (b *Beta) codi(err error, limit bool) string {
	var se *github.StatusError
	switch {
	case limit || errors.Is(err, github.ErrRateLimit):
		return errLimit
	case errors.As(err, &se) && se.Status == 404:
		return errNoTrobat
	case errors.As(err, &se) && (se.Status == 0 || (se.Status >= 300 && se.Status < 400)):
		return errCanviNom
	}
	return errXarxa
}

// cicle runs the cycle of today, if it is not done, and builds the page.
func (b *Beta) cicle(ctx context.Context, fb *fontBeta) Pantalla {
	t := b.j.t
	if fb == nil {
		repos := projectes.Repos(t.Sources)
		if len(repos) != 1 {
			return b.falla(errDanyat)
		}
		f, err := b.Font(repos[0][len("gh:"):])
		if err != nil {
			return b.falla(errDanyat)
		}
		fb = &fontBeta{f: f}
	}
	b.j.refusa = func() bool { return fb.migs }
	res, err := app.CicleProjectes(ctx, b.j, fb, b.Clock, t.XenID, projectes.ModeList)
	b.j.refusa = nil
	switch {
	case errors.Is(err, errMigs):
		p := b.pantalla("fet")
		p.Error, p.Reprova = b.codi(nil, fb.limit), b.reset(fb.limit)
		return p
	case errors.Is(err, errVersio):
		// Another tab wrote the cycle of today: show what it wrote.
		if b.j.carrega() != nil || !b.j.te {
			return b.falla(errDanyat)
		}
		return b.pantalla("fet")
	case err != nil:
		p := b.pantalla("fet")
		p.Error = errDesar
		if errors.Is(err, app.ErrInterrupted) {
			p.Error = errXarxa
		}
		return p
	}
	p := b.pantalla("fet")
	p.Nou = !res.Skipped
	return p
}

func (b *Beta) reset(limit bool) int64 {
	if !limit || b.Reset == nil {
		return 0
	}
	return b.Reset()
}

func (b *Beta) falla(code string) Pantalla {
	p := b.pantalla("buit")
	p.Error = code
	if code == errLimit {
		p.Reprova = b.reset(true)
	}
	return p
}

// Rellotge is the clock of the browser: UTC days since 1970.
type Rellotge struct{}

func (Rellotge) Today() int { return int(time.Now().Unix() / 86400) }
