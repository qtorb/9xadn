// Package font is the port of the sources a Xen reads about a person's own
// projects (doc 25 §2, CTO51): GitHub first, later others. A source is always
// read only. The port speaks of requests by path and query, never of URLs, so
// that each adapter decides by itself, against its own allowlist, what it may
// ask for and where it may connect.
//
// Like explore, the package is pure: no network, files, clock or randomness.
package font

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// Request is one read of a source: a path and a query, always GET.
type Request struct {
	Path  string            // e.g. /repos/OWNER/REPO/issues
	Query map[string]string // e.g. state=open, per_page=100
}

// Key is the canonical text of a request: the path and the query sorted by
// name. Recordings and caches are keyed by it.
func (r Request) Key() string {
	names := make([]string, 0, len(r.Query))
	for k := range r.Query {
		names = append(names, k)
	}
	slices.Sort(names)
	var b strings.Builder
	b.WriteString(r.Path)
	for i, k := range names {
		if i == 0 {
			b.WriteByte('?')
		} else {
			b.WriteByte('&')
		}
		b.WriteString(k + "=" + r.Query[k])
	}
	return b.String()
}

// With returns a copy of r with the query value name set.
func (r Request) With(name, value string) Request {
	q := make(map[string]string, len(r.Query)+1)
	for k, v := range r.Query {
		q[k] = v
	}
	q[name] = value
	return Request{Path: r.Path, Query: q}
}

// Response is what a source answered.
type Response struct {
	Body        []byte // JSON
	ETag        string // validator of Body, if the source gave one
	NotModified bool   // the source answered 304 and Body is the cached copy
	More        bool   // there is a next page (page+1)
}

// Font is a source, read only. Get never writes anything anywhere.
type Font interface {
	Get(ctx context.Context, r Request) (Response, error)
}

// ErrNotRecorded means a recording was asked for a request it does not hold.
var ErrNotRecorded = errors.New("font: request not in the recording")

// ErrNoPermission means the source was not asked, because whoever reads has
// no permission to that part of it (the dependency alerts of a repository
// read without an account). It is a limit, not a fault of the source.
var ErrNoPermission = errors.New("font: no permission to read this")

// ErrTooManyPages means All would need more pages than it may read.
var ErrTooManyPages = errors.New("font: more pages than allowed")

// All reads every page of a list (query page=1, 2, …) and joins the JSON
// arrays, reading at most maxPages pages.
func All(ctx context.Context, f Font, r Request, maxPages int) ([]json.RawMessage, error) {
	var out []json.RawMessage
	for page := 1; ; page++ {
		if page > maxPages {
			return nil, ErrTooManyPages
		}
		resp, err := f.Get(ctx, r.With("page", strconv.Itoa(page)))
		if err != nil {
			return nil, err
		}
		var items []json.RawMessage
		if err := json.Unmarshal(resp.Body, &items); err != nil {
			return nil, errors.New("font: a page is not a JSON array")
		}
		out = append(out, items...)
		if !resp.More || len(items) == 0 {
			return out, nil
		}
	}
}
