package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/naixement"
)

// B4 of doc 33: the two routes of the birth. SYNTHETIC repositories.

func TestNeixHTTP(t *testing.T) {
	r := newRig(t)
	r.m.reply = `{"ok":true}`
	// As owner/name or as the address; canonical, sorted and once to the motor.
	w := r.do(post("/api/xen/neix", `{"repos":["sintetic/beta","sintetic/alfa","sintetic/alfa"]}`))
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"ok":true}` {
		t.Fatalf("neix: %d %s", w.Code, w.Body)
	}
	o := r.m.last()
	if o["ordre"] != "neix" || !reflect.DeepEqual(o["repos"], []any{"sintetic/alfa", "sintetic/beta"}) || len(o) != 2 {
		t.Fatalf("order to the motor: %v", o)
	}
	n := r.m.count()
	for _, body := range []string{
		`{}`, `{"repos":[]}`, `{"repos":null}`, `{"repos":["sintetic"]}`, `{"repos":["a/a","b/b","c/c","d/d"]}`,
		`{"repos":["a/a","a/a","a/a","a/a"]}`, `{"repos":["http://github.com/a/a"]}`, `{"repos":["https://example.org/a/a"]}`,
		`{"repos":["a/a"],"xen":"x"}`, `{"repos":"a/a"}`, `{"repos":["a/a/../b"]}`, `no`,
		// The app sends them canonical: an address or capitals are wrong here.
		`{"repos":["https://github.com/a/a"]}`, `{"repos":["A/a"]}`, `{"repos":[" a/a"]}`, `{"repos":["a/.."]}`, `{"repos":["a/."]}`, `{"repos":[""]}`,
	} {
		if w := r.do(post("/api/xen/neix", body)); w.Code != 400 || code(t, w) != "format" {
			t.Errorf("%s: %d %s", body, w.Code, w.Body)
		}
	}
	if r.m.count() != n {
		t.Fatalf("a refused request reached the motor")
	}
	// Not without the session, not from another origin, not with GET.
	q := post("/api/xen/neix", `{"repos":["a/a"]}`)
	q.cookie = ""
	if w := r.do(q); w.Code != 401 {
		t.Errorf("no session: %d", w.Code)
	}
	q = post("/api/xen/neix", `{"repos":["a/a"]}`)
	q.origin = "https://altre.example.org"
	if w := r.do(q); w.Code != 403 {
		t.Errorf("another origin: %d", w.Code)
	}
	if w := r.do(get("/api/xen/neix")); w.Code != 405 {
		t.Errorf("GET: %d", w.Code)
	}
	if r.m.count() != n {
		t.Fatalf("a refused request reached the motor")
	}
	// What the motor says, as a state of the account.
	for _, c := range []struct {
		reply  string
		status int
		code   string
	}{
		{`{"ok":false,"error":"ja_nascut"}`, 409, "ja_nascut"},
		{`{"ok":false,"error":"preparant"}`, 409, "preparant"},
		{`{"ok":false,"error":"massa_intents"}`, 429, "massa_intents"},
		{`{"ok":false,"error":"bad_request"}`, 400, "format"},
		{`{"ok":false,"error":"refused"}`, 502, "motor"},
	} {
		r.m.reply = c.reply
		if w := r.do(post("/api/xen/neix", `{"repos":["a/a"]}`)); w.Code != c.status || code(t, w) != c.code {
			t.Errorf("%s: %d %s", c.reply, w.Code, w.Body)
		}
	}
}

func TestNaixementHTTP(t *testing.T) {
	r := newRig(t)
	for _, reply := range []string{
		`{"ok":true,"naixement":{"estat":"sense_repos"}}`,
		`{"ok":true,"naixement":{"estat":"preparant","repos":["sintetic/alfa"]}}`,
		`{"ok":true,"naixement":{"estat":"a_punt","repos":["sintetic/alfa","sintetic/beta"],"no_disponibles":["sintetic/beta"]}}`,
		`{"ok":true,"naixement":{"estat":"error","repo":"sintetic/beta","motiu":"no_disponible"}}`,
		`{"ok":true,"naixement":{"estat":"error","motiu":"github"}}`,
	} {
		r.m.reply = reply
		w := r.do(get("/api/xen/naixement"))
		var want struct{ Naixement json.RawMessage }
		json.Unmarshal([]byte(reply), &want)
		if w.Code != 200 || strings.TrimSpace(w.Body.String()) != string(want.Naixement) {
			t.Errorf("%s: %d %s", reply, w.Code, w.Body)
		}
		if o := r.m.last(); o["ordre"] != "naixement" || len(o) != 1 {
			t.Fatalf("order to the motor: %v", o)
		}
	}
	// A motor that says anything else is not passed on.
	for _, reply := range []string{
		`{"ok":true}`,
		`{"ok":true,"naixement":{"estat":"altre"}}`,
		`{"ok":true,"naixement":{"estat":"error","repo":"<script>","motiu":"github"}}`,
		`{"ok":true,"naixement":{"estat":"error","motiu":"un text lliure"}}`,
		`{"ok":true,"naixement":{"estat":"a_punt","repos":["Sintetic/Alfa"]}}`,
		`{"ok":true,"naixement":{"estat":"a_punt","repos":["a/a"],"no_disponibles":["../x"]}}`,
	} {
		r.m.reply = reply
		if w := r.do(get("/api/xen/naixement")); w.Code != 502 || strings.Contains(w.Body.String(), "script") {
			t.Errorf("%s: %d %s", reply, w.Code, w.Body)
		}
	}
	if w := r.do(get("/api/xen/naixement?x=1")); w.Code != 400 {
		t.Errorf("with a query: %d", w.Code)
	}
	q := get("/api/xen/naixement")
	q.cookie = ""
	if w := r.do(q); w.Code != 401 {
		t.Errorf("no session: %d", w.Code)
	}
}

// xen-api does not import adapter/naixement, so its closed form of a
// repository is a copy. They must say the same of what is already canonical.
func TestRepoComElDeNaixement(t *testing.T) {
	if maxRepos != naixement.MaxRepos {
		t.Fatalf("maxRepos %d, naixement %d", maxRepos, naixement.MaxRepos)
	}
	for _, s := range []string{
		"sintetic/alfa", "a-b/c.d_e-f", "a/a", "", "alfa", "sintetic/alfa/issues", "-sintetic/alfa", "sintetic-/alfa", "sin--tetic/alfa",
		"sintetic/..", "sintetic/.", "sintetic/...", "sintetic/.a", "sintetic/al fa", "sintetic/alfa?x=1", "sintetic/alfa#x", "../sintetic/alfa",
		"sintetic/" + strings.Repeat("a", 100), "sintetic/" + strings.Repeat("a", 101), strings.Repeat("a", 39) + "/alfa", strings.Repeat("a", 40) + "/alfa",
		"sintètic/alfa", "sintetic/alfa.git", "sintetic/.git", "sintetic/alfa\n", "0/0", "sintetic/-", "sintetic/_",
	} {
		if got, want := esRepo(s), naixement.Repo(s) == s && s != ""; got != want {
			t.Errorf("%q: xen-api says %v and naixement %v", s, got, want)
		}
	}
}
