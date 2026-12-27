//go:build !js

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/adapter/caixa"
	"github.com/qtorb/9xadn/adapter/correu/cua"
	"github.com/qtorb/9xadn/adapter/correu/fitxer"
	"github.com/qtorb/9xadn/adapter/correu/smtp"
	"github.com/qtorb/9xadn/identitat"
)

// B8 of doc 33: the real xen-obre, with the real xen-id and xen-run, on a
// real organism. systemd-run and setpriv run the order as we are. SYNTHETIC.
type obre struct {
	*tasca
	cua, clau string
}

func novaObre(t *testing.T, b *bancB6) *obre {
	x := &obre{tasca: novaTasca(t, b), cua: t.TempDir()}
	x.clau = filepath.Join(t.TempDir(), "cua-clau")
	x.escriu(x.clau, strings.Repeat("ab", 32))
	if err := os.Chmod(x.cua, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(x.bin, "systemd-run"), []byte("#!/bin/sh\necho \"systemd-run $*\" >>\"$REGISTRE\"\nwhile [ \"$1\" != -- ]; do shift; done; shift\nexec \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return x
}

func (x *obre) obre(entrada string, args ...string) (stdout, stderr, registre string, err error) {
	x.t.Helper()
	reg := filepath.Join(x.bin, "registre")
	os.Remove(reg)
	cmd := exec.Command(x.ordre, append([]string{filepath.Join("..", "..", "deploy", "beta", "xen-obre")}, args...)...)
	cmd.Env = append(os.Environ(), "PATH="+x.bin+":"+os.Getenv("PATH"), "REGISTRE="+reg, "XEN_BETA_VOLUM="+x.volum, "XEN_BETA_DB="+x.b.db,
		"XEN_BETA_ID="+x.xenID, "XEN_BETA_RUN="+x.xenRun, "XEN_BETA_CUA="+x.cua, "XEN_BETA_CUA_CLAU="+x.clau, "XEN_BETA_ARA=1800438120")
	cmd.Stdin = strings.NewReader(entrada)
	var o, e strings.Builder
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	b, _ := os.ReadFile(reg)
	return o.String(), e.String(), string(b), err
}

// correus sends what waits in the queue and returns it.
func (x *obre) correus() []identitat.Missatge {
	x.t.Helper()
	k, err := caixa.DelFitxer(x.clau)
	if err != nil {
		x.t.Fatal(err)
	}
	m := fitxer.Nou(x.t.TempDir())
	q, err := cua.NovaCompartida(x.cua, k, m, nil)
	if err != nil {
		x.t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(x.t.Context(), 20*time.Second)
	defer stop()
	go q.Treballa(ctx)
	for q.Pendents() > 0 && ctx.Err() == nil {
		time.Sleep(10 * time.Millisecond)
	}
	ms, _ := m.Tots()
	return ms
}

const (
	motiuBo = "El cicle del 20/01 es va aturar a mig fer."
	bona    = "Núria Exemple Prat\npersona\navaria\n" + motiuBo + "\n"
)

func TestXenObre(t *testing.T) {
	b := nouBancB6(t)
	x := novaObre(t, b)
	b.alta(adreca) // b01
	id := x.organisme("b01")
	x.organisme("b02") // of no account

	obertures := func() []any {
		t.Helper()
		r := b.fes("GET", "/api/estat", "", amb(b.ses))
		if r.codi != 200 {
			t.Fatalf("%+v", r)
		}
		os, _ := r.cos["Obertures"].([]any)
		return os
	}

	// Without a whole record nothing is opened, noted or sent.
	for nom, c := range map[string]struct {
		entrada string
		args    []string
	}{
		"no answers":      {"", []string{"b01", "show"}},
		"no note":         {"Núria Exemple\npersona\navaria\n\n", []string{"b01", "show"}},
		"no surname":      {"Núria\npersona\navaria\n" + motiuBo + "\n", []string{"b01", "show"}},
		"another reason":  {"Núria Exemple\npersona\ncuriositat\n" + motiuBo + "\n", []string{"b01", "show"}},
		"neither of both": {"Núria Exemple\nrobot\navaria\n" + motiuBo + "\n", []string{"b01", "show"}},
		"an escape":       {"Núria Exemple\npersona\navaria\nEl cicle \x1b[2J es va aturar.\n", []string{"b01", "show"}},
		"no account":      {bona, []string{"b02", "show"}},
		"empty place":     {bona, []string{"b03", "show"}},
		"the Xen #1":      {bona, []string{"x1", "show"}},
		"no file":         {bona, []string{"b01", "fitxer", id + "/cap"}},
		"outside":         {bona, []string{"b01", "fitxer", "../b02/x"}},
		"absolute":        {bona, []string{"b01", "fitxer", "/etc/passwd"}},
		"another order":   {bona, []string{"b01", "exporta"}},
	} {
		out, _, reg, err := x.obre(c.entrada, c.args...)
		if err == nil || out != "" || strings.Contains(reg, "xen-run") || strings.Contains(reg, " cat ") {
			t.Errorf("%s: %v\n%s\n%s", nom, err, out, reg)
		}
	}
	if o := obertures(); len(o) != 0 {
		t.Fatalf("noted with nothing opened: %v", o)
	}
	// The queue cannot be written: nothing is opened, and the app says nothing.
	bo := x.cua
	x.cua = filepath.Join(t.TempDir(), "no-hi-es")
	if out, _, _, err := x.obre(bona, "b01", "show"); err == nil || out != "" {
		t.Fatalf("opened with no mail: %v %s", err, out)
	}
	x.cua = bo
	if o := obertures(); len(o) != 0 || len(x.correus()) != 0 {
		t.Fatalf("an opening that did not happen: %v", o)
	}

	// Each of the ways of opening notes one and sends one.
	altri := arbre(t, x.volum)
	for i, args := range [][]string{{"b01", "show"}, {"b01", "vista"}, {"b01", "fitxer", id + "/trajectory.json"}} {
		out, e, reg, err := x.obre(bona, args...)
		if err != nil || !strings.Contains(out, map[bool]string{true: `"versio": 1`, false: "sentinella"}[args[1] == "vista"]) {
			t.Fatalf("%v: %v\n%s\n%s", args, err, out, e)
		}
		if strings.Contains(reg, "Núria") || strings.Contains(reg, "20/01") {
			t.Fatalf("who and why are on a command line: %s", reg)
		}
		if n := len(obertures()); n != i+1 {
			t.Fatalf("%v: %d openings", args, n)
		}
		ms := x.correus()
		if len(ms) != 1 || ms[0].A != adreca || ms[0].Plantilla != "obertura" {
			t.Fatalf("%v: mails %+v", args, ms)
		}
		s, cos, err := smtp.Redacta(ms[0], origenProva)
		if err != nil || s != "Hem obert el teu registre" || !strings.Contains(cos, "Qui: Núria Exemple Prat\n") ||
			!strings.Contains(cos, "Per què: per arreglar una avaria. "+motiuBo) || !strings.Contains(cos, "20/01/2027") || strings.Contains(cos, "sentinella") {
			t.Fatalf("mail: %v %s\n%s", err, s, cos)
		}
	}
	if arbre(t, x.volum) != altri {
		t.Fatal("opening changed something")
	}
	if r := b.fes("POST", "/api/obertures/vistes", `{"fins":1800438120}`, nil); r.codi != 401 {
		t.Fatalf("seen by nobody: %+v", r)
	}
	if r := b.fes("POST", "/api/obertures/vistes", `{"fins":1800438120}`, amb(b.ses)); r.codi != 200 {
		t.Fatalf("%+v", r)
	}
	for _, o := range obertures() {
		m := o.(map[string]any)
		if m["Vista"] != true || m["Sal"] != nil {
			t.Fatalf("%v", m)
		}
	}
	es, err := b.c.Registre()
	if err != nil || identitat.VerificaRegistre(es) != nil {
		t.Fatalf("the chain: %v", err)
	}
	for _, e := range es {
		if strings.Contains(e.Resultat, "Núria") || strings.Contains(e.Resultat, "cicle") {
			t.Fatalf("the log says who or why: %+v", e)
		}
	}
}
