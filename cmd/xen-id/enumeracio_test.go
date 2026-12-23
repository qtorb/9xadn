//go:build !js

package main

import (
	"fmt"
	"maps"
	"net/http"
	"os"
	"reflect"
	"slices"
	"testing"
)

// BUILDER214 and S4/S6 of the independent review: nothing a browser sees
// says whether an address has an account. The same requests are sent for
// an address with a TOTP, for one with the codes by mail and for one with no
// account, each from its own IP, and every answer must be the same: status,
// body and headers. SYNTHETIC addresses.
func TestEnumeracio(t *testing.T) {
	b, _, sw := bancAlta(t, "b01")
	os.WriteFile(sw, []byte(altesObertes), 0o644)
	altaHTTP(t, b, "nova@example.org")
	des := func(ip string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set("X-Forwarded-For", ip) }
	}
	type vist struct {
		codi  int
		cos   map[string]any
		capc  []string
		retry string
	}
	mira := func(r resposta) vist {
		if len(r.galetes) != 0 {
			t.Fatalf("a cookie in an answer without a sign-in: %+v", r)
		}
		return vist{r.codi, r.cos, slices.Sorted(maps.Keys(r.capc)), r.capc.Get("Retry-After")}
	}
	passos := func(correu, ip string) (vs []vist) {
		entra := fmt.Sprintf(`{"correu":%q,"contrasenya":"no és la contrasenya"}`, correu)
		sol := fmt.Sprintf(`{"correu":%q}`, correu)
		// Wrong passwords: the first ones, inside a wait, after it, and on
		// to the lock. Then a reset and a recovery, twice each.
		for _, salt := range []int64{0, 0, 1, 2, 4, 8, 16, 32, 61, 61, 61, 61, 0} {
			b.r.t += salt
			vs = append(vs, mira(b.fes("POST", "/api/entrada", entra, des(ip))))
		}
		for range 2 {
			vs = append(vs, mira(b.fes("POST", "/api/restabliment", sol, des(ip))))
			vs = append(vs, mira(b.fes("POST", "/api/recuperacio", sol, des(ip))))
		}
		return vs
	}
	t0 := b.r.t
	amb := passos(adreca, "198.51.100.21")
	b.r.t = t0
	sense := passos("ningu@example.org", "198.51.100.22")
	b.r.t = t0
	correu := passos("nova@example.org", "198.51.100.23")
	codis := map[int]int{}
	for i := range amb {
		if !reflect.DeepEqual(amb[i], sense[i]) || !reflect.DeepEqual(correu[i], sense[i]) {
			t.Errorf("step %d: with a TOTP %+v, with the codes by mail %+v, without an account %+v", i, amb[i], correu[i], sense[i])
		}
		codis[amb[i].codi]++
	}
	// The comparison covers a wrong password, a wait and the answer of the
	// two requests by mail.
	if codis[401] == 0 || codis[429] == 0 || codis[200]+codis[202]+codis[204] != 4 {
		t.Fatalf("the steps did not cover every kind of answer: %v", codis)
	}
	var lock bool
	for _, v := range amb {
		if s, _ := v.cos["segons"].(float64); s >= 600 {
			lock = true
		}
	}
	if !lock {
		t.Fatal("the steps never got to a lock")
	}
}
