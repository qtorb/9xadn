package main

import (
	"context"
	"errors"
	"strings"

	"github.com/qtorb/9xadn/adapter/github"
	"github.com/qtorb/9xadn/font"
)

// fontBeta is the source of a cycle in the browser, around the GitHub client.
//
// It never asks for the dependency alerts: without a permission on the
// repository GitHub answers 403, so the read is refused here, before the
// network, with font.ErrNoPermission. The register then says the truth: it
// was not read.
//
// It also remembers whether a read failed for a reason that has nothing to
// do with the repository (the rate limit, the network, a timeout, a server
// error). Such a cycle is not saved: see registre.AppendV2.
type fontBeta struct {
	f       font.Font
	primera map[string]font.Response // answers already read by the check, used once
	migs    bool                     // a read failed for a passing reason
	limit   bool                     // … and it was the rate limit
}

// propiDelRepo reports whether err is an answer of the repository itself
// (empty, gone, blocked), which a later try would get again.
func propiDelRepo(err error) bool {
	var se *github.StatusError
	if !errors.As(err, &se) {
		return false
	}
	switch se.Status {
	case 404, 409, 410, 422, 451:
		return true
	}
	return false
}

func (b *fontBeta) Get(ctx context.Context, r font.Request) (font.Response, error) {
	if strings.HasSuffix(r.Path, "/dependabot/alerts") || strings.Contains(r.Path, "/dependabot/") {
		return font.Response{}, font.ErrNoPermission
	}
	if resp, ok := b.primera[r.Key()]; ok {
		delete(b.primera, r.Key())
		return resp, nil
	}
	resp, err := b.f.Get(ctx, r)
	if err != nil && !propiDelRepo(err) {
		b.migs = true
		if errors.Is(err, github.ErrRateLimit) {
			b.limit = true
		}
	}
	return resp, err
}
