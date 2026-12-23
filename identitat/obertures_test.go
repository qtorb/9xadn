package identitat_test

import (
	"strings"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

func obertura() identitat.Obertura {
	return identitat.Obertura{Qui: "Núria Exemple", Motiu: identitat.MotiuAvaria, Nota: "El cicle es va aturar a mig fer."}
}

// B8: a mail that cannot wait in the queue leaves no opening in the app, and
// the log keeps the try. SYNTHETIC accounts.
func TestOberturaSenseCorreu(t *testing.T) {
	b, sessio := nouBancE(t)
	b.ct.no = "obertura"
	if err := b.s.AnotaObertura("b01", obertura()); err == nil {
		t.Fatal("noted with no mail")
	}
	b.ct.no = ""
	if v, err := b.s.Sessio(sessio); err != nil || len(v.Obertures) != 0 {
		t.Fatalf("%v %v", v.Obertures, err)
	}
	r, _ := b.m.Registre()
	if n := len(r); r[n-2].Tipus != "obertura" || r[n-1].Tipus != "obertura_no_feta" || r[n-1].Resultat != r[n-2].Resultat || identitat.VerificaRegistre(r) != nil {
		t.Fatalf("log: %+v", r[n-2:])
	}
}

func TestOberturesVistes(t *testing.T) {
	b, sessio := nouBancE(t)
	if err := b.s.AnotaObertura("b02", obertura()); err == nil {
		t.Fatal("a place of nobody")
	}
	if err := b.s.AnotaObertura("x1", obertura()); err == nil {
		t.Fatal("the place of the Xen #1")
	}
	for range 2 {
		b.r.t += 60
		if err := b.s.AnotaObertura("b01", obertura()); err != nil {
			t.Fatal(err)
		}
	}
	// «Entesos» on the first, with the second already there: it stays as new.
	if err := b.s.OberturesVistes(sessio, b.r.t-60); err != nil {
		t.Fatal(err)
	}
	v, err := b.s.Sessio(sessio)
	if err != nil || len(v.Obertures) != 2 || v.Obertures[0].Ara != b.r.t || v.Obertures[0].Vista || !v.Obertures[1].Vista || v.Obertures[0].Sal != nil {
		t.Fatalf("%+v %v", v.Obertures, err)
	}
	r, _ := b.m.Registre()
	var hs []string
	for _, e := range r {
		if e.Tipus == "obertura" {
			hs = append(hs, e.Resultat)
		}
	}
	if len(hs) != 2 || hs[0] == hs[1] || !strings.HasPrefix(hs[0], "avaria ") {
		t.Fatalf("log: %v", hs)
	}
}

func TestOberturaValida(t *testing.T) {
	b, _ := nouBancE(t)
	for _, f := range []func(o *identitat.Obertura){
		func(o *identitat.Obertura) { o.Qui = "Núria" },
		func(o *identitat.Obertura) { o.Qui = "Núria\nExemple" },
		func(o *identitat.Obertura) { o.Qui = strings.Repeat("a", 60) + " " + strings.Repeat("b", 60) },
		func(o *identitat.Obertura) { o.Motiu = "" },
		func(o *identitat.Obertura) { o.Nota = "curta" },
		func(o *identitat.Obertura) { o.Nota = "dues\nlínies, i més text" },
		func(o *identitat.Obertura) { o.Nota = strings.Repeat("a", 201) },
		func(o *identitat.Obertura) { o.Nota = " amb un espai davant" },
	} {
		o := obertura()
		f(&o)
		if err := b.s.AnotaObertura("b01", o); err != identitat.ErrObertura {
			t.Errorf("%+v: %v", o, err)
		}
	}
}
