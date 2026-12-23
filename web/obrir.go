//go:build !js

package web

import (
	"errors"
	"regexp"
)

// Errors of PotObrir. Each says what is missing before sign-ups may open.
var (
	// ErrAvisPendent: the privacy notice of the sign-up is still a draft.
	ErrAvisPendent = errors.New("the privacy notice of the sign-up is not approved (AVIS_PENDENT in web/xen/beta.js)")
	// ErrPolitica: the privacy policy has no address in some language.
	ErrPolitica = errors.New("the privacy policy has no address in the three languages (FORA.politica in web/xen/beta.js)")
)

var (
	reAvisPendent = regexp.MustCompile(`(?m)^const AVIS_PENDENT = (true|false);$`)
	rePolitica    = regexp.MustCompile(`(?m)^  politica: \{ ca: '([^']*)', es: '([^']*)', en: '([^']*)' \},$`)
	reAdreca      = regexp.MustCompile(`^https://[a-z0-9.-]+/[A-Za-z0-9._~/#-]*$`)
)

// PotObrir says whether the page of the sign-up that this binary carries
// may be shown to the public: its notice is approved and the policy has an
// address in the three languages. xen-id altes obre asks it and refuses to
// open otherwise (review of PR 204). It reads the page itself, so what is
// checked is what is served; a line it does not recognise is a refusal.
func PotObrir() error {
	b, err := App.ReadFile("xen/beta.js")
	if err != nil {
		return err
	}
	return potObrir(b)
}

func potObrir(js []byte) error {
	a := reAvisPendent.FindAllSubmatch(js, -1)
	if len(a) != 1 || string(a[0][1]) != "false" {
		return ErrAvisPendent
	}
	p := rePolitica.FindAllSubmatch(js, -1)
	if len(p) != 1 {
		return ErrPolitica
	}
	for _, u := range p[0][1:] {
		if !reAdreca.Match(u) {
			return ErrPolitica
		}
	}
	return nil
}
