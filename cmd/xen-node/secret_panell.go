//go:build !js

package main

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/qtorb/9xadn/perimetre"
)

// campSecret és un text enviat pel panell, amb el nom del camp perquè la
// interfície sàpiga on seleccionar el fragment.
type campSecret struct {
	Nom  string
	Text string
}

// fragmentSecretPanell retorna el fragment emmascarat i la posició UTF-16
// dins el camp. No s'ha d'usar en MCP, registres, telemetria ni auditoria.
func fragmentSecretPanell(camps ...campSecret) (fragment string, camp string, inici, llargada int, ok bool) {
	for _, c := range camps {
		if hit, trobat := perimetre.TrobaSecretDetall(c.Text); trobat {
			return mascaraFragment(hit), c.Nom, utf16Index(c.Text, hit.Inici), utf16Index(c.Text[hit.Inici:hit.Fi], hit.Fi-hit.Inici), true
		}
		if f, trobat := perimetre.TrobaClauSensible(c.Text); trobat {
			i := indexFold(c.Text, f)
			if i < 0 {
				i = 0
			}
			return f, c.Nom, utf16Index(c.Text, i), utf16Index(c.Text[i:i+len(f)], len(f)), true
		}
	}
	return "", "", 0, 0, false
}

func mascaraFragment(hit perimetre.CoincidenciaSecret) string {
	if hit.URL {
		return mascaraURL(hit.Text)
	}
	r := []rune(hit.Text)
	if len(r) <= 12 {
		return hit.Text
	}
	return string(r[:12]) + "…"
}

func mascaraURL(raw string) string {
	scheme := strings.Index(raw, "://")
	if scheme < 0 {
		return "…"
	}
	rest := raw[scheme+3:]
	at := strings.LastIndexByte(rest, '@')
	if at < 0 {
		return "…"
	}
	userinfo := rest[:at]
	host := rest[at+1:]
	user := userinfo
	if colon := strings.IndexByte(userinfo, ':'); colon >= 0 {
		user = userinfo[:colon]
		return user + ":…@" + host
	}
	return user + "@" + host
}

func utf16Index(s string, bytePos int) int {
	if bytePos > len(s) {
		bytePos = len(s)
	}
	if bytePos < 0 {
		bytePos = 0
	}
	n := 0
	for i := 0; i < bytePos; {
		r, size := utf8.DecodeRuneInString(s[i:])
		if size < 1 {
			size = 1
			r = utf8.RuneError
		}
		w := utf16.RuneLen(r)
		if w < 1 {
			w = 1
		}
		n += w
		i += size
	}
	return n
}

func indexFold(s, sub string) int {
	return strings.Index(strings.ToLower(s), strings.ToLower(sub))
}

func respSecretPanell(err error, camps ...campSecret) map[string]any {
	m := map[string]any{"error": err.Error(), "codi": errSecret}
	if frag, camp, inici, llargada, ok := fragmentSecretPanell(camps...); ok {
		m["fragment"] = frag
		m["fragment_camp"] = camp
		m["fragment_inici"] = inici
		m["fragment_llargada"] = llargada
	}
	return m
}
