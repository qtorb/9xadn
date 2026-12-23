//go:build !js

package main

// B1 (doc 33 §1): the closed list «place → motor». Three SYNTHETIC places:
// each account sees only the one it holds, on every route.

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// idMap is xen-id for the tests: session cookie → account reference. The
// place of each account is in placeOf.
type idMap map[string]string

func (m idMap) Exportacio(context.Context, string, string, string) (int, error) { return 0, nil }

func (m idMap) Compte(_ context.Context, cookie, _ string) (string, string, bool, error) {
	return m[cookie], placeOf[m[cookie]], false, nil
}

// bodies has a well-formed request for every route. A new route without one
// fails TestThreeXens: no route is left out of the fence by forgetting it.
var bodies = map[string]string{
	"/api/xen/avui":      "",
	"/api/xen/resposta":  `{"proposta":7,"resposta":"si"}`,
	"/api/xen/fet":       `{"proposta":7}`,
	"/api/xen/represa":   `{}`,
	"/api/xen/exporta":   "",
	"/api/xen/naixement": "",
	"/api/xen/neix":      `{"repos":["sintetic/alfa"]}`,
}

type threeXens struct {
	h      http.Handler
	motors map[string]*fakeMotor // by account reference
	lg     *bytes.Buffer
}

var (
	refs    = []string{"1111111111111111", "2222222222222222", "3333333333333333"}
	places  = []string{"b01", "b02", "b03"}
	noXen   = "4444444444444444" // a live account with no place
	offList = "5555555555555555" // a live account with a place that is not in the list
	cookies = map[string]string{"sessio-1": refs[0], "sessio-2": refs[1], "sessio-3": refs[2], "sessio-4": noXen, "sessio-5": offList}
	placeOf = map[string]string{refs[0]: places[0], refs[1]: places[1], refs[2]: places[2], offList: "b99"}
)

func newThree(t *testing.T) *threeXens {
	x := &threeXens{motors: map[string]*fakeMotor{}, lg: &bytes.Buffer{}}
	xens := map[string]motor{}
	for i, ref := range refs {
		m := &fakeMotor{reply: fmt.Sprintf(`{"ok":true,"vista":{"versio":1,"xen":%d},"naixement":{"estat":"sense_repos"}}`, i+1)}
		x.motors[ref] = m
		xens[places[i]] = motorClient{path: m.listen(t)}
	}
	x.h = newAPIPlaces(testOrigen, xens, idMap(cookies), log.New(x.lg, "", 0)).Handler()
	return x
}

func (x *threeXens) do(rt ruta, cookie, query string, header ...string) *httptest.ResponseRecorder {
	body, ok := bodies[rt.cami]
	if !ok {
		panic("no body for the route " + rt.cami)
	}
	hr := httptest.NewRequest(rt.metode, rt.cami+query, strings.NewReader(body))
	hr.AddCookie(&http.Cookie{Name: galeta, Value: cookie})
	if rt.metode == http.MethodPost {
		hr.Header.Set("Origin", testOrigen)
		hr.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(header); i += 2 {
		hr.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	x.h.ServeHTTP(w, hr)
	return w
}

func (x *threeXens) counts() string {
	var out []string
	for _, ref := range refs {
		out = append(out, fmt.Sprint(x.motors[ref].count()))
	}
	return strings.Join(out, " ")
}

func TestThreeXens(t *testing.T) {
	for _, rt := range rutes {
		if _, ok := bodies[rt.cami]; !ok {
			t.Fatalf("the route %s has no request in this test", rt.cami)
		}
	}
	x := newThree(t)
	// Every route, for every account: the order reaches its own motor and no
	// other, and the view that comes back is the one of its Xen.
	for _, rt := range rutes {
		for i, ref := range refs {
			before := x.counts()
			w := x.do(rt, fmt.Sprintf("sessio-%d", i+1), "")
			if w.Code != 200 {
				t.Fatalf("%s for account %d: status %d %s", rt.cami, i+1, w.Code, w.Body)
			}
			if rt.cami == "/api/xen/avui" && !strings.Contains(w.Body.String(), fmt.Sprintf(`"xen":%d`, i+1)) {
				t.Fatalf("account %d got the view %s", i+1, w.Body)
			}
			after := strings.Fields(x.counts())
			for k, was := range strings.Fields(before) {
				want := was
				if refs[k] == ref {
					want = fmt.Sprint(x.motors[ref].count()) // its own: one more
					if after[k] == was {
						t.Fatalf("%s for account %d did not reach its motor", rt.cami, i+1)
					}
				}
				if after[k] != want {
					t.Fatalf("%s for account %d reached the motor of account %d", rt.cami, i+1, k+1)
				}
			}
		}
	}
	// An account that is alive but has no Xen in the list: 403 on every
	// route, and no socket is opened.
	before := x.counts()
	for _, rt := range rutes {
		for _, s := range []string{"sessio-4", "sessio-5"} {
			if w := x.do(rt, s, ""); w.Code != 403 || code(t, w) != "compte" {
				t.Errorf("%s for %s, an account with no place in the list: status %d", rt.cami, s, w.Code)
			}
		}
		if w := x.do(rt, "sessio-de-ningu", ""); w.Code != 401 {
			t.Errorf("%s with no session: status %d", rt.cami, w.Code)
		}
	}
	// Nothing in the request chooses the Xen: not a query, not a header.
	for _, q := range []string{"?xen=2", "?compte=" + refs[1], "?placa=b02", "?motor=/run/xen-motors/b02/motor.sock"} {
		if w := x.do(rutes[0], "sessio-1", q); w.Code != 400 {
			t.Errorf("avui%s: status %d", q, w.Code)
		}
	}
	if x.counts() != before {
		t.Fatalf("a refused request reached a motor: %s, was %s", x.counts(), before)
	}
	for _, h := range []string{"X-Xen", "X-Compte", "X-Placa", "X-Forwarded-User"} {
		if w := x.do(rutes[0], "sessio-1", "", h, places[1]); w.Code != 200 || !strings.Contains(w.Body.String(), `"xen":1`) {
			t.Errorf("avui with %s: status %d %s", h, w.Code, w.Body)
		}
	}
	for _, ref := range append([]string{noXen, offList}, refs...) {
		if strings.Contains(x.lg.String(), ref) {
			t.Fatalf("an account reference reached the log: %q", x.lg.String())
		}
	}
}

// A Xen whose motor is down or broken does not touch the others.
func TestOneXenDown(t *testing.T) {
	ok := &fakeMotor{reply: `{"ok":true,"vista":{"versio":1,"xen":2}}`}
	broken := &fakeMotor{reply: `no és JSON`}
	xens := map[string]motor{
		places[0]: motorClient{path: filepath.Join(t.TempDir(), "no-hi-es.sock")},
		places[1]: motorClient{path: ok.listen(t)},
		places[2]: motorClient{path: broken.listen(t)},
	}
	var lg bytes.Buffer
	x := &threeXens{h: newAPIPlaces(testOrigen, xens, idMap(cookies), log.New(&lg, "", 0)).Handler()}
	for i, want := range []int{502, 200, 502} {
		if w := x.do(rutes[0], fmt.Sprintf("sessio-%d", i+1), ""); w.Code != want {
			t.Errorf("account %d: status %d, want %d", i+1, w.Code, want)
		}
	}
	if w := x.do(rutes[0], "sessio-2", ""); w.Code != 200 || ok.count() != 2 {
		t.Fatalf("the Xen that is well stopped answering: %d", w.Code)
	}
}

func TestLlista(t *testing.T) {
	dir := "/run/xen-motors"
	write := func(text string, perm os.FileMode) string {
		t.Helper()
		name := filepath.Join(t.TempDir(), "llista")
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(name, perm); err != nil {
			t.Fatal(err)
		}
		return name
	}
	good := "# compte          socket\n\n" +
		places[0] + " /run/xen-motors/xen-1/motor.sock\n" +
		"  " + places[1] + "\t/run/xen-motors/xen-2/motor.sock  \n" +
		places[2] + " /run/xen-motors/xen-3/motor.sock"
	got, err := llegeixLlista(write(good, 0o640), dir)
	if err != nil || len(got) != 3 || got[places[1]] != "/run/xen-motors/xen-2/motor.sock" {
		t.Fatalf("good list: %v %v", got, err)
	}
	line := func(ref, sock string) string { return ref + " " + sock + "\n" }
	many := ""
	for i := 0; i <= maxXens; i++ {
		many += line(fmt.Sprintf("p%d", i+1), fmt.Sprintf("/run/xen-motors/xen-%d/motor.sock", i))
	}
	for name, c := range map[string]struct {
		text string
		perm os.FileMode
	}{
		"empty":                            {"", 0o600},
		"only comments":                    {"# res\n\n", 0o600},
		"one word":                         {places[0] + "\n", 0o600},
		"three words":                      {line(places[0], "/run/xen-motors/a.sock extra"), 0o600},
		"upper case place":                 {line("B01", "/run/xen-motors/a.sock"), 0o600},
		"a place that starts with a digit": {line("01", "/run/xen-motors/a.sock"), 0o600},
		"an account reference":             {line(refs[0], "/run/xen-motors/a.sock"), 0o600},
		"a path as the place":              {line("../b01", "/run/xen-motors/a.sock"), 0o600},
		"an address":                       {line("sintetic@example.test", "/run/xen-motors/a.sock"), 0o600},
		"account twice":                    {line(places[0], "/run/xen-motors/a.sock") + line(places[0], "/run/xen-motors/b.sock"), 0o600},
		"socket twice":                     {line(places[0], "/run/xen-motors/a.sock") + line(places[1], "/run/xen-motors/a.sock"), 0o600},
		"socket outside":                   {line(places[0], "/run/xen-id/xen-id.sock"), 0o600},
		"folder with a prefix":             {line(places[0], "/run/xen-motors-altres/a.sock"), 0o600},
		"the folder itself":                {line(places[0], "/run/xen-motors"), 0o600},
		"relative":                         {line(places[0], "xen-1/motor.sock"), 0o600},
		"dots":                             {line(places[0], "/run/xen-motors/../xen-id/xen-id.sock"), 0o600},
		"not clean":                        {line(places[0], "/run/xen-motors//a.sock"), 0o600},
		"one good, one bad":                {line(places[0], "/run/xen-motors/a.sock") + line(places[1], "/tmp/b.sock"), 0o600},
		"too many":                         {many, 0o600},
		"too big":                          {"#" + strings.Repeat("x", maxLlista) + "\n" + line(places[0], "/run/xen-motors/a.sock"), 0o600},
		"writable by the group":            {line(places[0], "/run/xen-motors/a.sock"), 0o660},
		"writable by anyone":               {line(places[0], "/run/xen-motors/a.sock"), 0o646},
		"a long line (no token)":           {strings.Repeat("y", 70000), 0o600},
	} {
		got, err := llegeixLlista(write(c.text, c.perm), dir)
		if err == nil || got != nil {
			t.Errorf("%s: accepted %v", name, got)
			continue
		}
	}
	for name, file := range map[string]string{"missing": filepath.Join(t.TempDir(), "no-hi-es"), "a folder": t.TempDir()} {
		if _, err := llegeixLlista(file, dir); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for _, bad := range []string{"", "/", "run/xen-motors", "/run/xen-motors/", "/run/../etc"} {
		if _, err := llegeixLlista(write(good, 0o600), bad); err == nil {
			t.Errorf("folder %q: accepted", bad)
		}
	}
}

func TestFlagsLlista(t *testing.T) {
	name := filepath.Join(t.TempDir(), "llista")
	if err := os.WriteFile(name, []byte(places[0]+" /run/xen-motors/xen-1/motor.sock\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(t.TempDir(), "buida")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	base := []string{"serveix", "--escolta", "127.0.0.1:8080", "--origen", testOrigen}
	for _, c := range []struct {
		args []string
		want string // what the error says, when the list itself was accepted
	}{
		{[]string{"--id", "http://127.0.0.1:8081", "--llista", name}, "usage"},                                                        // no --motors
		{[]string{"--id", "http://127.0.0.1:8081", "--motors", "/run/xen-motors"}, "usage"},                                           // no --llista
		{[]string{"--id", "http://127.0.0.1:8081", "--llista", name, "--motors", "/run/xen-motors", "--compte", testCompte}, "usage"}, // both forms
		{[]string{"--id", "http://127.0.0.1:8081", "--llista", name, "--motors", "/run/xen-motors", "--motor", "/run/m.sock"}, "usage"},
		{[]string{"--id", "http://127.0.0.1:8081"}, "usage"}, // neither form
		{[]string{"--id", "http://127.0.0.1:8081", "--llista", empty, "--motors", "/run/xen-motors"}, "llista: la llista és buida"},
		{[]string{"--id", "http://127.0.0.1:8081", "--llista", name, "--motors", "/run/altres"}, "llista: línia 1"},
		// A good list passes: the next check, a wrong --id, is the one that stops.
		{[]string{"--id", "https://127.0.0.1:8081", "--llista", name, "--motors", "/run/xen-motors"}, "xen-api: id:"},
	} {
		var e bytes.Buffer
		if got := run(append(append([]string{}, base...), c.args...), &e); got != 2 || !strings.Contains(e.String(), c.want) {
			t.Errorf("%v: exit %d %q", c.args, got, e.String())
		}
	}
}

// The place comes from xen-id, with the session (GET /api/estat). What
// xen-id says is checked before it is used.
func TestPlacaDeXenID(t *testing.T) {
	answer := ""
	ids := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, answer)
	}))
	t.Cleanup(ids.Close)
	m := &fakeMotor{reply: `{"ok":true,"vista":{"versio":1,"xen":2}}`}
	h := newAPIPlaces(testOrigen, map[string]motor{"b02": motorClient{path: m.listen(t)}}, newIDClient(ids.URL), log.New(io.Discard, "", 0)).Handler()
	x := &threeXens{h: h}
	for _, c := range []struct {
		answer string
		want   int
	}{
		{`{"Compte":"` + refs[1] + `","Placa":"b02"}`, 200},
		{`{"Compte":"` + refs[1] + `","Placa":"b03"}`, 403}, // a place that is not in the list
		{`{"Compte":"` + refs[1] + `","Placa":""}`, 403},
		{`{"Compte":"` + refs[1] + `"}`, 403}, // an xen-id from before the places
		{`{"Compte":"` + refs[1] + `","Placa":"../b02"}`, 502},
		{`{"Compte":"` + refs[1] + `","Placa":"B02"}`, 502},
		{`{"Compte":"b02","Placa":"b02"}`, 502},
	} {
		answer = c.answer
		before := m.count()
		if w := x.do(rutes[0], "una-sessio", ""); w.Code != c.want {
			t.Errorf("%s: status %d, want %d", c.answer, w.Code, c.want)
		}
		if got := m.count() - before; (c.want == 200) != (got == 1) {
			t.Errorf("%s: %d orders reached the motor", c.answer, got)
		}
	}
}

// With the list, an account reference is never the key: an account whose
// reference happens to be written in the list as a place gets nothing.
func TestNovaAPI(t *testing.T) {
	m := &fakeMotor{reply: `{"ok":true,"vista":{"versio":1}}`}
	xens := map[string]motor{"b01": motorClient{path: m.listen(t)}}
	for _, llista := range []bool{true, false} {
		x := &threeXens{h: novaAPI(llista, testOrigen, xens, idMap(cookies), log.New(io.Discard, "", 0)).Handler()}
		want := map[bool]int{true: 200, false: 403}[llista]
		if w := x.do(rutes[0], "sessio-1", ""); w.Code != want {
			t.Errorf("llista %v: status %d, want %d", llista, w.Code, want)
		}
	}
}

// While the account and its organism are being erased (B6) the organism can
// only be downloaded: every other route, whichever they are, gets 409 and
// sends no order.
func TestEsborrant(t *testing.T) {
	const compta = "/api/exportacio"
	ids := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == compta {
			fmt.Fprint(w, `{"ok":true}`)
			return
		}
		fmt.Fprint(w, `{"Compte":"`+refs[1]+`","Placa":"b02","Esborrat":1800000000,"EsborratCopies":1801000000}`)
	}))
	t.Cleanup(ids.Close)
	m := &fakeMotor{reply: `{"ok":true,"vista":{"versio":1,"xen":2}}`}
	a := newAPIPlaces(testOrigen, map[string]motor{"b02": motorClient{path: m.listen(t)}}, newIDClient(ids.URL), log.New(io.Discard, "", 0))
	x := &threeXens{h: a.Handler()}
	// The two of the birth (B4), whether or not they are in the list yet.
	for _, c := range []struct {
		metode, cami string
		want         int
	}{{"POST", "/api/xen/neix", 409}, {"GET", "/api/xen/naixement", 200}} {
		arriba := false
		hr := httptest.NewRequest(c.metode, c.cami, strings.NewReader("{}"))
		hr.AddCookie(&http.Cookie{Name: galeta, Value: "una-sessio"})
		hr.Header.Set("Origin", testOrigen)
		hr.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.serveix(w, hr, ruta{c.metode, c.cami, func(*api, motor, *http.Request) (any, error) { arriba = true; return "", nil }})
		if w.Code != c.want || arriba != (c.want == 200) {
			t.Errorf("%s: status %d, reached %v", c.cami, w.Code, arriba)
		}
	}
	for _, rt := range rutes {
		if rt.cami == "/api/xen/naixement" {
			continue
		}
		before := m.count()
		w := x.do(rt, "una-sessio", "")
		if rt.cami == "/api/xen/exporta" {
			if w.Code != 200 || m.count() != before+1 {
				t.Errorf("exporta: status %d", w.Code)
			}
			continue
		}
		if w.Code != 409 || code(t, w) != "esborrat" || m.count() != before {
			t.Errorf("%s: status %d, %d orders", rt.cami, w.Code, m.count()-before)
		}
	}
}
