//go:build !js

package main

// P1 (doc 31 §2, point 8): more than one account. Two SYNTHETIC accounts on
// one server: each session sees its own account and nothing of the other.

import (
	"encoding/base32"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/argon2id"
	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/comptes/memoria"
	"github.com/qtorb/9xadn/adapter/contrasenyes"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/identitat"
)

const (
	adreca2 = "segona@example.org"
	pw2     = "una altra frase de pas ben llarga"
)

func secretDe(t *testing.T, uri string) []byte {
	t.Helper()
	q := uri[strings.Index(uri, "secret=")+7:]
	sec, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(q[:strings.IndexByte(q, '&')])
	if err != nil {
		t.Fatal(err)
	}
	return sec
}

func TestDosComptes(t *testing.T) {
	k, _ := caixa.Nova(make([]byte, 32))
	r := &rellotgeProva{1798761600}
	m := fitxer.Nou(t.TempDir())
	// The Config of serveix.
	s := identitat.Nou(identitat.Ports{Comptes: memoria.Nou(), Correu: m, Caixa: k, Rellotge: r, Atzar: atzar{}, Hash: argon2id.Lleuger(), Comunes: contrasenyes.Nova()}, config(identitat.Config{}))
	uri1, _, err := s.Alta(adreca, pw)
	if err != nil {
		t.Fatal(err)
	}
	uri2, _, err := s.Alta(adreca2, pw2)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Alta(strings.ToUpper(adreca2), pw2); err != identitat.ErrJaHiHa {
		t.Fatalf("the same address twice: %v", err)
	}
	a := &api{s: s, origen: origenProva, ara: func() time.Time { return time.Unix(r.t, 0) }, ips: map[string]*comptador{}, log: log.New(io.Discard, "", 0), proxy: true}
	b := &banc{t: t, srv: httptest.NewServer(a.Handler()), r: r, correu: m}
	t.Cleanup(b.srv.Close)
	entra := func(correu, contrasenya string, secret []byte) *http.Cookie {
		t.Helper()
		x := b.fes("POST", "/api/entrada", `{"correu":"`+correu+`","contrasenya":"`+contrasenya+`"}`, nil)
		if x.codi != 200 {
			t.Fatalf("entrada de %s: %+v", correu, x)
		}
		x = b.fes("POST", "/api/entrada/segon", `{"repte":"`+x.cos["repte"].(string)+`","codi":"`+codiTOTP(secret, r.t)+`"}`, nil)
		if x.codi != 200 || len(x.galetes) != 1 {
			t.Fatalf("segon factor de %s: %+v", correu, x)
		}
		r.t += 30
		return x.galetes[0]
	}
	sec1, sec2 := secretDe(t, uri1), secretDe(t, uri2)
	// The password and the second factor of one do not open the other.
	if x := b.fes("POST", "/api/entrada", `{"correu":"`+adreca+`","contrasenya":"`+pw2+`"}`, nil); x.codi != 401 {
		t.Fatalf("the password of the second account opens the first: %+v", x)
	}
	r.t += 2
	x := b.fes("POST", "/api/entrada", `{"correu":"`+adreca+`","contrasenya":"`+pw+`"}`, nil)
	if x.codi != 200 {
		t.Fatalf("entrada: %+v", x)
	}
	if y := b.fes("POST", "/api/entrada/segon", `{"repte":"`+x.cos["repte"].(string)+`","codi":"`+codiTOTP(sec2, r.t)+`"}`, nil); y.codi == 200 {
		t.Fatalf("the second factor of the second account opens the first: %+v", y)
	}
	r.t += 60
	g1, g2 := entra(adreca, pw, sec1), entra(adreca2, pw2, sec2)
	e1, e2 := b.fes("GET", "/api/estat", "", amb(g1)), b.fes("GET", "/api/estat", "", amb(g2))
	if e1.cos["Correu"] != adreca || e2.cos["Correu"] != adreca2 || e1.cos["Compte"] == e2.cos["Compte"] || len(fmt.Sprint(e2.cos["Compte"])) != 16 {
		t.Fatalf("estat: %+v %+v", e1.cos, e2.cos)
	}
	// What xen-api asks: the reference of the session, each its own.
	v1, _ := s.Sessio(g1.Value)
	v2, _ := s.Sessio(g2.Value)
	if v1.Compte != e1.cos["Compte"] || v2.Compte != e2.cos["Compte"] {
		t.Fatalf("references: %q %q", v1.Compte, v2.Compte)
	}
	// The security log of each shows its own entries only.
	for i, g := range []*http.Cookie{g1, g2} {
		raw, _ := http.NewRequest("GET", b.srv.URL+"/api/registre", nil)
		raw.AddCookie(g)
		res, err := http.DefaultClient.Do(raw)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		other := []any{e2.cos["Compte"], e1.cos["Compte"]}[i]
		if res.StatusCode != 200 || strings.Contains(string(body), fmt.Sprint(other)) {
			t.Fatalf("the log of account %d shows the other: %s", i+1, body)
		}
	}
	// A change in one account, with the second factor of the other: refused.
	if x := b.fes("POST", "/api/contrasenya", `{"actual":"`+pw+`","codi":"`+codiTOTP(sec2, r.t)+`","nova":"una frase nova prou llarga"}`, amb(g1)); x.codi == 200 {
		t.Fatalf("change with the second factor of the other: %+v", x)
	}
	// One signs out: the other stays in.
	if x := b.fes("POST", "/api/sortida", `{}`, amb(g1)); x.codi != 200 {
		t.Fatalf("sortida: %+v", x)
	}
	if x := b.fes("GET", "/api/estat", "", amb(g1)); x.codi != 401 {
		t.Fatalf("after signing out: %+v", x)
	}
	if x := b.fes("GET", "/api/estat", "", amb(g2)); x.codi != 200 || x.cos["Correu"] != adreca2 {
		t.Fatalf("the other session fell: %+v", x)
	}
	// A reset of the first changes nothing in the second.
	b.fes("POST", "/api/restabliment", `{"correu":"`+adreca+`"}`, nil)
	ms, _ := m.Tots()
	last := ms[len(ms)-1]
	if last.A != adreca {
		t.Fatalf("the reset mail went to %q", last.A)
	}
	r.t += 30
	if x := b.fes("POST", "/api/restabliment/fi", `{"testimoni":"`+last.Vars["testimoni"]+`","codi":"`+codiTOTP(sec2, r.t)+`","nova":"una frase nova prou llarga"}`, nil); x.codi == 200 {
		t.Fatalf("reset with the second factor of the other: %+v", x)
	}
	if x := b.fes("GET", "/api/estat", "", amb(g2)); x.codi != 200 {
		t.Fatalf("the second session fell with the reset of the first: %+v", x)
	}
}

// Too many sign-ins at once (identitat.ErrSaturat) is a 503 with a
// Retry-After, never «wrong password», whatever it comes joined with.
func TestSaturat(t *testing.T) {
	a := &api{ara: time.Now, log: log.New(io.Discard, "", 0)}
	for _, err := range []error{identitat.ErrSaturat, errors.Join(identitat.ErrCredencial, identitat.ErrSaturat)} {
		w := httptest.NewRecorder()
		a.error(w, httptest.NewRequest("POST", "/api/entrada", nil), err)
		if w.Code != 503 || w.Header().Get("Retry-After") != "5" || strings.TrimSpace(w.Body.String()) != `{"error":"ocupat"}` {
			t.Errorf("%v: %d %q %s", err, w.Code, w.Header().Get("Retry-After"), w.Body.String())
		}
	}
}
