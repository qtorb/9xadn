package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/adapter/naixement"
)

// B4 of doc 33: the orders neix and naixement. SYNTHETIC repositories.

func TestNeix(t *testing.T) {
	data := filepath.Join(t.TempDir(), "b01") // the folder of an empty place
	send, _ := start(t, &motor{data: data, clock: fixed.Clock(day)})
	estat := func() Naixement {
		t.Helper()
		r := send(`{"ordre":"naixement"}`)
		if !r.OK || r.Birth == nil || r.View != nil || r.Blocks != nil {
			t.Fatalf("naixement: %+v", r)
		}
		return *r.Birth
	}
	if n := estat(); n.Estat != "sense_repos" || n.Repos != nil {
		t.Fatalf("empty place: %+v", n)
	}
	// Only canonical names, 1 to 3, and nothing else in the order.
	for _, q := range []string{
		`{"ordre":"neix"}`,
		`{"ordre":"neix","repos":[]}`,
		`{"ordre":"neix","repos":["Sintetic/Alfa"]}`,
		`{"ordre":"neix","repos":["https://github.com/sintetic/alfa"]}`,
		`{"ordre":"neix","repos":["sintetic/beta","sintetic/alfa"]}`,
		`{"ordre":"neix","repos":["sintetic/alfa","sintetic/alfa"]}`,
		`{"ordre":"neix","repos":["a/a","b/b","c/c","d/d"]}`,
		`{"ordre":"neix","repos":["../../etc/passwd"]}`,
		`{"ordre":"neix","repos":["sintetic/alfa"],"dia":1}`,
		`{"ordre":"neix","repos":["sintetic/alfa"],"proposta":1}`,
		`{"ordre":"naixement","repos":["sintetic/alfa"]}`,
		`{"ordre":"vista","repos":["sintetic/alfa"]}`,
		`{"ordre":"exporta","repos":[]}`,
	} {
		if r := send(q); r.OK || r.Error != "bad_request" {
			t.Errorf("%s: %+v", q, r)
		}
	}
	if _, err := os.Stat(data); !os.IsNotExist(err) {
		t.Fatalf("a refused order wrote in the place: %v", err)
	}
	if r := send(`{"ordre":"neix","repos":["sintetic/alfa","sintetic/beta"]}`); !r.OK || r.Birth != nil {
		t.Fatalf("neix: %+v", r)
	}
	if fi, err := os.Stat(filepath.Join(data, naixement.FitxerSolicitud)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the request: %v %v", fi, err)
	}
	if n := estat(); n.Estat != "preparant" || !slices.Equal(n.Repos, []string{"sintetic/alfa", "sintetic/beta"}) {
		t.Fatalf("waiting: %+v", n)
	}
	if r := send(`{"ordre":"neix","repos":["sintetic/alfa"]}`); r.OK || r.Error != "preparant" {
		t.Fatalf("a second request: %+v", r)
	}
	// The other orders still say the place is empty.
	if r := send(`{"ordre":"vista"}`); r.OK || r.Error != "sense_organisme" {
		t.Fatalf("vista: %+v", r)
	}
	// The process of the place ends the request with an error.
	if err := naixement.Acaba(data, "sintetic/beta", naixement.MotiuNoDisponible); err != nil {
		t.Fatal(err)
	}
	if n := estat(); n.Estat != "error" || n.Repo != "sintetic/beta" || n.Motiu != "no_disponible" || n.Repos != nil {
		t.Fatalf("error: %+v", n)
	}
	// It can be asked again, up to the limit of the day.
	for i := 2; i <= naixement.MaxIntents; i++ {
		if r := send(`{"ordre":"neix","repos":["sintetic/alfa"]}`); !r.OK {
			t.Fatalf("request %d: %+v", i, r)
		}
		naixement.Acaba(data, "", naixement.MotiuGitHub)
	}
	if r := send(`{"ordre":"neix","repos":["sintetic/alfa"]}`); r.OK || r.Error != "massa_intents" {
		t.Fatalf("over the limit: %+v", r)
	}
	send2, _ := start(t, &motor{data: data, clock: fixed.Clock(day + 1)})
	if r := send2(`{"ordre":"neix","repos":["sintetic/alfa"]}`); !r.OK {
		t.Fatalf("the next day: %+v", r)
	}
}

func TestNeixAmbOrganisme(t *testing.T) {
	data, id := newXen(t)
	send, _ := start(t, &motor{data: data, clock: fixed.Clock(day)})
	if r := send(`{"ordre":"neix","repos":["sintetic/gamma"]}`); r.OK || r.Error != "ja_nascut" {
		t.Fatalf("a place with an organism: %+v", r)
	}
	if naixement.Pendent(data) {
		t.Fatal("a request was left in a place with an organism")
	}
	r := send(`{"ordre":"naixement"}`)
	if !r.OK || r.Birth.Estat != "a_punt" || !slices.Equal(r.Birth.Repos, []string{"sintetic/alfa", "sintetic/beta"}) || r.Birth.NoDisponibles != nil {
		t.Fatalf("born: %+v", r.Birth)
	}
	// What the last cycle did not find: only repositories of this organism.
	if err := naixement.DesaFonts(data, day, []string{"sintetic/alfa", "altre/repo"}); err != nil {
		t.Fatal(err)
	}
	if r := send(`{"ordre":"naixement"}`); !slices.Equal(r.Birth.NoDisponibles, []string{"sintetic/alfa"}) {
		t.Fatalf("not found: %+v", r.Birth)
	}
	// A request left behind does not hide the organism.
	os.WriteFile(filepath.Join(data, naixement.FitxerSolicitud), []byte(`{"repos":["sintetic/gamma"]}`), 0o600)
	if r := send(`{"ordre":"naixement"}`); r.Birth.Estat != "a_punt" {
		t.Fatalf("with a request left behind: %+v", r.Birth)
	}
	// The motor of one organism (--xen: the Xen #1) takes no request.
	one, _ := start(t, &motor{data: t.TempDir(), xenID: id, clock: fixed.Clock(day)})
	if r := one(`{"ordre":"neix","repos":["sintetic/gamma"]}`); r.OK || r.Error != "refused" {
		t.Fatalf("the motor of one organism: %+v", r)
	}
}
