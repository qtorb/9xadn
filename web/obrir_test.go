//go:build !js

package web

import (
	"errors"
	"strings"
	"testing"
)

const jsObert = "const AVIS_PENDENT = false;\nconst FORA = {\n  politica: { ca: 'https://9xadn.com/ca/privacitat/', es: 'https://9xadn.com/es/privacidad/', en: 'https://9xadn.com/en/privacy/' },\n};\n"

func TestPotObrir(t *testing.T) {
	if err := potObrir([]byte(jsObert)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		vell, nou string
		vol       error
	}{
		{"AVIS_PENDENT = false", "AVIS_PENDENT = true", ErrAvisPendent},
		{"const AVIS_PENDENT = false;\n", "", ErrAvisPendent},
		{"const AVIS_PENDENT = false;\n", "const AVIS_PENDENT = false;\nconst AVIS_PENDENT = false;\n", ErrAvisPendent},
		{"const AVIS_PENDENT = false;", "const AVIS_PENDENT = !1;", ErrAvisPendent},
		{"https://9xadn.com/ca/privacitat/", "", ErrPolitica},
		{"https://9xadn.com/es/privacidad/", "", ErrPolitica},
		{"https://9xadn.com/en/privacy/", "", ErrPolitica},
		{"https://9xadn.com/en/privacy/", "http://9xadn.com/en/privacy/", ErrPolitica},
		{"https://9xadn.com/en/privacy/", "javascript:alert(1)", ErrPolitica},
		{"https://9xadn.com/en/privacy/", "PENDENT", ErrPolitica},
		{"  politica:", "  politiques:", ErrPolitica},
	} {
		js := strings.Replace(jsObert, c.vell, c.nou, 1)
		if js == jsObert {
			t.Fatalf("%q: not replaced", c.vell)
		}
		if err := potObrir([]byte(js)); !errors.Is(err, c.vol) {
			t.Errorf("%q → %q: %v", c.vell, c.nou, err)
		}
	}
}

// The page this repository carries. While the notice is a draft or the
// policy has no address, PotObrir must refuse; once both are approved it
// must accept. Either way the two lines are there once and are read.
func TestPotObrirDeLaPagina(t *testing.T) {
	b, err := App.ReadFile("xen/beta.js")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(reAvisPendent.FindAll(b, -1)); n != 1 {
		t.Fatalf("AVIS_PENDENT: %d lines", n)
	}
	if n := len(rePolitica.FindAll(b, -1)); n != 1 {
		t.Fatalf("FORA.politica: %d lines", n)
	}
	err = PotObrir()
	t.Logf("PotObrir: %v", err)
	if err != nil && !errors.Is(err, ErrAvisPendent) && !errors.Is(err, ErrPolitica) {
		t.Fatal(err)
	}
}
