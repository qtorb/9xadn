// Command xen-beta is the organism in the browser (doc 34 of docs/tech): a
// person writes a public GitHub repository and one llista cycle runs in
// their own browser. There is no server of ours: the register stays in the
// browser (IndexedDB) and the only host asked is api.github.com.
//
// The files without a build tag hold everything that can be tested outside
// a browser; main_js.go is the glue to JavaScript.
package main

import (
	"strings"

	"github.com/qtorb/9xadn/projectes"
)

// parseRepo reads what the person wrote: OWNER/REPO, or the address of the
// repository at github.com (with anything after it). Nothing is asked to the
// network before this says ok.
func parseRepo(text string) (owner, repo string, ok bool) {
	s := strings.TrimSpace(text)
	if len(s) > 300 {
		return "", "", false
	}
	low := strings.ToLower(s)
	for _, p := range []string{"https://", "http://"} {
		if strings.HasPrefix(low, p) {
			s, low = s[len(p):], low[len(p):]
			break
		}
	}
	for _, p := range []string{"www.github.com/", "github.com/"} {
		if strings.HasPrefix(low, p) {
			s = s[len(p):]
			if i := strings.IndexAny(s, "?#"); i >= 0 {
				s = s[:i]
			}
			parts := strings.Split(strings.Trim(s, "/"), "/")
			if len(parts) < 2 {
				return "", "", false
			}
			s = parts[0] + "/" + parts[1]
			break
		}
	}
	s = strings.TrimSuffix(strings.TrimSuffix(s, "/"), ".git")
	owner, repo, found := strings.Cut(strings.ToLower(s), "/")
	if !found || projectes.SourceRepo("github:"+owner+"/"+repo) == "" {
		return "", "", false
	}
	return owner, repo, true
}

// maxTitle bounds a title shown on the page.
const maxTitle = 200

// neteja makes a text of the source fit to show: no control characters, no
// characters that change the direction of the line, at most maxTitle runes.
// The page still writes it with textContent, inside <bdi>.
func neteja(s string) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		switch {
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			continue
		case r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069, r == 0x200e, r == 0x200f, r == 0x061c, r == 0xfeff:
			continue
		case r == 0xfffd:
			continue
		}
		if n == maxTitle {
			b.WriteRune('…')
			break
		}
		b.WriteRune(r)
		n++
	}
	return strings.TrimSpace(b.String())
}
