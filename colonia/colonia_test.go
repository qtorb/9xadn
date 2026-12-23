package colonia

import (
	"errors"
	"strings"
	"testing"
)

// mon és un territori sintètic: repo → camí → text.
type mon map[string]map[string]string

func (m mon) Camins(repo string) ([]string, bool) {
	f, ok := m[repo]
	var out []string
	for p := range f {
		out = append(out, p)
	}
	return out, ok
}

func (m mon) Text(repo, cami string) (string, bool) { t, ok := m[repo][cami]; return t, ok }

func prova() (Colonia, Regla, mon) {
	c := Colonia{ID: "m", Propietari: "ana", Portes: []string{"ana/un"}, Membres: []Membre{
		{ID: "m", Estat: "viu"},
		{ID: "m.un", Mare: "m", Habitat: "un", Repos: []string{"ana/un"}, Estat: "viu"},
		{ID: "m.dos", Mare: "m", Habitat: "dos", Repos: []string{"ana/dos"}, Estat: "viu"}}}
	r := Regla{ID: "r-1", Titol: "t", Fes: "f", Origen: "o", Obre: "ana/un",
		Cal: []Condicio{{Repo: "ana/un", Cami: "a.md", Patro: "^promesa", Diu: "ho promet"}, {Repo: "ana/dos", Cami: "*.md", Patro: "ajornada", Diu: "ho ajorna"}},
		No:  []Condicio{{Repo: "ana/un", Cami: "avis.md", Diu: "no ho avisa"}}}
	return c, r, mon{"ana/un": {"a.md": "x\npromesa"}, "ana/dos": {"b.md": "ajornada"}}
}

func TestPontNomesAmbProves(t *testing.T) {
	c, r, m := prova()
	got := Pensa(c, []Regla{r}, m, "2026-12-23")
	if len(got) != 1 || !got[0].Pont || got[0].Proves[0].Linia != 2 || got[0].Proves[1].Membre != "m.dos" {
		t.Fatalf("%+v", got)
	}
	calla := func(nom string, c Colonia, r Regla, m mon, avui string) {
		t.Helper()
		if n := len(Pensa(c, []Regla{r}, m, avui)); n != 0 {
			t.Errorf("%s: %d troballes", nom, n)
		}
	}
	m["ana/un"]["avis.md"] = "avisat"
	calla("ja avisat", c, r, m, "2026-12-23")
	delete(m["ana/un"], "avis.md")
	c.Pausa = true
	calla("en pausa", c, r, m, "2026-12-23")
	c.Pausa = false
	r.Fins = "2026-12-22"
	calla("caducada", c, r, m, "2026-12-23")
	r.Fins = ""
	c.Membres[2].Estat = "pausa"
	calla("fill en pausa", c, r, m, "2026-12-23")
	c.Membres[2].Estat = "viu"
	delete(m, "ana/dos")
	calla("repo que no es pot llegir", c, r, m, "2026-12-23")
}

func TestAprovaEsLaFrontera(t *testing.T) {
	c, r, m := prova()
	if err := Aprova(c, r, m, "2026-12-23"); err != nil {
		t.Fatal(err)
	}
	for nom, canvia := range map[string]func(*Regla){
		"repo d'un altre":    func(r *Regla) { r.Obre = "pau/un" },
		"prefix enganyós":    func(r *Regla) { r.Obre = "ana/../pau" },
		"porta tancada":      func(r *Regla) { r.Obre = "ana/dos" },
		"id que surt":        func(r *Regla) { r.ID = "../main" },
		"camí que surt":      func(r *Regla) { r.Edicions = []Edicio{{Cami: "../x"}} },
		"camí absolut":       func(r *Regla) { r.Edicions = []Edicio{{Cami: "/etc/passwd"}} },
		"fluxos de GitHub":   func(r *Regla) { r.Edicions = []Edicio{{Cami: ".github/workflows/x.yml"}} },
		"sense qui l'ha dit": func(r *Regla) { r.Origen = "" },
	} {
		dolenta := r
		canvia(&dolenta)
		if Aprova(c, dolenta, m, "2026-12-23") == nil {
			t.Errorf("%s: ha entrat", nom)
		}
	}
	r.Cal[0].Patro = "inventat"
	if err := Aprova(c, r, m, "2026-12-23"); !errors.Is(err, ErrSenseProva) {
		t.Errorf("prova inventada: %v", err)
	}
}

func TestAplicaTotORes(t *testing.T) {
	if s, err := Aplica("a b", []Edicio{{Vell: "a", Nou: "c"}}); err != nil || s != "c b" {
		t.Error(s, err)
	}
	for _, v := range []string{"", "x", "a"} {
		if _, err := Aplica("a a", []Edicio{{Vell: v, Nou: "c"}}); err == nil {
			t.Errorf("%q: ha editat", v)
		}
	}
}

func TestReplica(t *testing.T) {
	ter := Territori{Repos: []Repo{
		{Nom: "ana/un-app", Porta: "llegible", Dominis: []string{"un.cat"}},
		{Nom: "ana/Un_web", Des: "ana/un-app", Porta: "llegible"},
		{Nom: "ana/eina", Des: "ana/un-app", Porta: "llegible"},
		{Nom: "ana/secret", Des: "ana/un-app", Porta: "tancada"}}}
	c, nous := Replica(Colonia{ID: "m"}, ter, "2026-12-23")
	if len(nous) != 1 || nous[0].Habitat != "un" || strings.Join(nous[0].Repos, " ") != "ana/Un_web ana/eina ana/un-app" {
		t.Fatalf("%+v", nous)
	}
	c.Membres[0].Estat = "retirat"
	if c, nous = Replica(c, ter, "2026-12-24"); len(nous) != 0 || c.Membres[0].Estat != "retirat" {
		t.Error("un fill retirat ha tornat")
	}
}

func TestRegistre(t *testing.T) {
	reg := Anota(Anota(nil, Fet{Que: "obre", Regla: "r", On: "u"}), Fet{Que: "desfa", Regla: "r", On: "u"})
	if err := Verifica(reg); err != nil {
		t.Fatal(err)
	}
	if Obert(reg, "r") != "" || Obert(reg[:1], "r") != "u" || !Actuat(reg, "r") {
		t.Error("el que s'ha desfet no es torna a obrir")
	}
	reg[0].On = "un altre"
	if Verifica(reg) == nil {
		t.Error("registre tocat i donat per bo")
	}
}
