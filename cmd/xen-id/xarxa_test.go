package main

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

func TestXarxaIntents(t *testing.T) {
	for in, want := range map[string]string{
		"203.0.113.7":          "203.0.113.7",
		"::ffff:203.0.113.7":   "203.0.113.7",
		"2001:db8:1:2:3:4:5:6": "2001:db8:1::/48",
		"2001:db8:1:ffff::1":   "2001:db8:1::/48",
		"2001:db8:2::1":        "2001:db8:2::/48",
		"2001:0DB8:0001::1":    "2001:db8:1::/48",
		"fe80::1%eth0":         "fe80::/48",
		"":                     "",
		"no és una adreça":     "no és una adreça",
		"2001:db8:1:2::/64":    "2001:db8:1::/48",
		"2001:db8:1:ffff::/64": "2001:db8:1::/48",
		"2001:db8:2:ffff::/64": "2001:db8:2::/48",
		"203.0.113.7/32":       "203.0.113.7",
		"socket":               "socket",
	} {
		if got := xarxaIntents(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	if config(identitat.Config{FreLlindar: 7}).Xarxa == nil || config(identitat.Config{FreLlindar: 7}).FreLlindar != 7 {
		t.Fatal("config does not set the network, or loses the rest")
	}
}

// Whoever has a /48 cannot keep the owner out by spreading the wrong
// passwords over its /64 (S4, CTO review of PR 183): the ten of the pair are
// counted for the whole /48, so they lock that /48 and nobody else.
func TestBloqueigPerBloc48(t *testing.T) {
	b := nouBanc(t)
	des := func(ip string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set("X-Forwarded-For", ip) }
	}
	cos := `{"correu":"` + adreca + `","contrasenya":"no és la contrasenya"}`
	bloquejat := false
	for i := 0; i < 40 && !bloquejat; i++ {
		r := b.fes("POST", "/api/entrada", cos, des(fmt.Sprintf("2001:db8:1:%x::1", i+1)))
		switch r.codi {
		case 401:
		case 429:
			s := int64(r.cos["segons"].(float64))
			bloquejat = s >= 10*60
			if !bloquejat {
				b.r.t += s
			}
		default:
			t.Fatalf("try %d: %+v", i, r)
		}
	}
	if !bloquejat {
		t.Fatal("forty wrong passwords from forty /64 of one /48 never locked it")
	}
	bo := `{"correu":"` + adreca + `","contrasenya":"` + pw + `"}`
	if r := b.fes("POST", "/api/entrada", bo, des("2001:db8:1:ffff::9")); r.codi != 429 {
		t.Fatalf("another /64 of the locked /48: %+v", r)
	}
	if r := b.fes("POST", "/api/entrada", bo, des("2001:db8:2::9")); r.codi != 200 {
		t.Fatalf("the owner, from another /48: %+v", r)
	}
}
