// Package colonia és el nucli pur d'una colònia d'organismes: un propòsit
// donat una sola vegada, un territori descobert, un criteri fet de regles que
// es tornen a comprovar i un registre encadenat. No llegeix ni escriu res, no
// sap quina hora és i no coneix cap model: el model, quan n'hi ha, només pot
// proposar regles, i una regla sense proves literals no entra (Aprova).
package colonia

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Colonia és tot el que sobreviu a un canvi de model o de màquina.
type Colonia struct {
	Versio     int      `json:"versio"`
	ID         string   `json:"id"`
	Proposit   string   `json:"proposit"`
	Propietari string   `json:"propietari"` // compte de GitHub; fora d'aquí no s'escriu mai
	Llavor     string   `json:"llavor"`     // l'únic repo que se li dona
	Nascuda    string   `json:"nascuda"`
	Pausa      bool     `json:"pausa"`
	Portes     []string `json:"portes"` // repos on el propietari deixa actuar
	Membres    []Membre `json:"membres"`
}

// Membre és un organisme de la colònia. La mare no té hàbitat: ajunta els
// testimonis dels fills.
type Membre struct {
	ID      string   `json:"id"`
	Mare    string   `json:"mare,omitempty"`
	Habitat string   `json:"habitat,omitempty"`
	Repos   []string `json:"repos,omitempty"`
	Estat   string   `json:"estat"` // viu, pausa o retirat
	Nascut  string   `json:"nascut"`
}

// Repo és un lloc descobert.
type Repo struct {
	Nom       string   `json:"nom"`
	Des       string   `json:"des_de"` // on n'ha trobat la primera menció
	Porta     string   `json:"porta"`  // llegible o tancada
	Public    bool     `json:"public"`
	Branca    string   `json:"branca,omitempty"`
	Commit    string   `json:"commit,omitempty"`
	Data      string   `json:"darrer_commit,omitempty"`
	Fitxers   int      `json:"fitxers"`
	Dominis   []string `json:"dominis,omitempty"`
	Dependeix []string `json:"dependencies,omitempty"`
}

// Territori és el mapa que la colònia s'ha fet sola.
type Territori struct {
	Vist  string `json:"vist"`
	Repos []Repo `json:"repos"`
}

// Condicio és una prova literal: un patró que ha de sortir (o no) en un
// fitxer d'un repo. Patro buit vol dir que el fitxer existeixi.
type Condicio struct {
	Repo  string `json:"repo"`
	Cami  string `json:"cami"`
	Patro string `json:"patro,omitempty"`
	Diu   string `json:"diu"` // què demostra, en una frase
}

// Edicio és un canvi literal. Vell ha de sortir exactament un cop.
type Edicio struct {
	Cami string `json:"cami"`
	Vell string `json:"vell"`
	Nou  string `json:"nou"`
}

// Regla és un tros de criteri: dades, no codi ni memòria d'un model.
type Regla struct {
	ID       string     `json:"id"`
	Titol    string     `json:"titol"`
	Obre     string     `json:"obre"` // repo on actua
	Fins     string     `json:"fins,omitempty"`
	Cal      []Condicio `json:"cal"`
	No       []Condicio `json:"no,omitempty"`
	Per      string     `json:"per_que"`
	Fes      string     `json:"fes"`
	Edicions []Edicio   `json:"edicions,omitempty"` // si n'hi ha, obre una PR
	Origen   string     `json:"origen"`             // qui la va proposar i quan
}

// Testimoni és el que un membre diu a la mare d'una condició del seu hàbitat.
type Testimoni struct {
	Membre   string   `json:"membre"`
	Condicio Condicio `json:"condicio"`
	Cami     string   `json:"cami,omitempty"`
	Linia    int      `json:"linia,omitempty"`
	Hi       bool     `json:"hi_es"`
}

// Troballa és una regla que es compleix avui, amb les seves proves.
type Troballa struct {
	Regla  Regla       `json:"regla"`
	Proves []Testimoni `json:"proves"`
	Pont   bool        `json:"pont"` // les proves venen de més d'un membre
}

// Lector dona els fitxers d'un repo. El fals vol dir «no el puc llegir».
type Lector interface {
	Camins(repo string) ([]string, bool)
	Text(repo, cami string) (string, bool)
}

var ErrSenseProva = errors.New("la regla no es compleix literalment")

// Mira comprova una condició. Llegible és fals si el repo no es pot llegir:
// llavors no se sap res, i no saber no és una prova.
func Mira(l Lector, c Condicio) (t Testimoni, llegible bool) {
	t.Condicio = c
	camins, ok := l.Camins(c.Repo)
	if !ok {
		return t, false
	}
	re, err := regexp.Compile(c.Patro)
	if err != nil {
		return t, false
	}
	for _, p := range camins {
		if casa, _ := path.Match(c.Cami, p); !casa {
			continue
		}
		if c.Patro == "" {
			t.Cami, t.Hi = p, true
			return t, true
		}
		text, ok := l.Text(c.Repo, p)
		if !ok {
			return t, false
		}
		for i, linia := range strings.Split(text, "\n") {
			if re.MatchString(linia) {
				t.Cami, t.Linia, t.Hi = p, i+1, true
				return t, true
			}
		}
	}
	return t, true
}

// De diu quin membre viu cuida un repo.
func (c Colonia) De(repo string) (string, bool) {
	for _, m := range c.Membres {
		if m.Estat == "viu" && slices.Contains(m.Repos, repo) {
			return m.ID, true
		}
	}
	return "", false
}

// Pensa fa que cada fill miri només el seu hàbitat i que la mare ajunti els
// testimonis. Una condició que no cuida cap membre viu, o que no es pot
// llegir, fa callar la regla.
func Pensa(c Colonia, regles []Regla, l Lector, avui string) []Troballa {
	var out []Troballa
	if c.Pausa {
		return nil
	}
regla:
	for _, r := range regles {
		if len(r.Cal) == 0 || r.Fins != "" && avui > r.Fins {
			continue
		}
		tr := Troballa{Regla: r}
		veus := map[string]bool{}
		for i, cond := range append(slices.Clone(r.Cal), r.No...) {
			m, ok := c.De(cond.Repo)
			if !ok {
				continue regla
			}
			t, ok := Mira(l, cond)
			if !ok || t.Hi != (i < len(r.Cal)) {
				continue regla
			}
			t.Membre = m
			veus[m] = true
			tr.Proves = append(tr.Proves, t)
		}
		tr.Pont = len(veus) > 1
		out = append(out, tr)
	}
	return out
}

var idRegla = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,80}$`)

// Aprova deixa entrar una regla proposada (per un model o per una persona)
// només si avui es compleix literalment i actua dins del territori.
func Aprova(c Colonia, r Regla, l Lector, avui string) error {
	if r.ID == "" || r.Titol == "" || r.Fes == "" || r.Origen == "" {
		return errors.New("falten camps: id, titol, fes i origen")
	}
	if !idRegla.MatchString(r.ID) { // també és el nom de la branca
		return errors.New("id: només minúscules, xifres i guions")
	}
	for _, e := range r.Edicions {
		if e.Cami == "" || path.IsAbs(e.Cami) || path.Clean(e.Cami) != e.Cami || strings.HasPrefix(e.Cami, "../") || strings.HasPrefix(e.Cami, ".git") {
			return fmt.Errorf("no edito %q", e.Cami)
		}
	}
	if err := c.Escriure(r.Obre); err != nil {
		return err
	}
	c.Pausa = false
	if len(Pensa(c, []Regla{r}, l, avui)) == 0 {
		return ErrSenseProva
	}
	return nil
}

// Escriure és la frontera: només repos del propietari i amb la porta oberta.
func (c Colonia) Escriure(repo string) error {
	amo, nom, ok := strings.Cut(repo, "/")
	if !ok || amo == "" || nom == "" || strings.Contains(nom, "/") || amo != c.Propietari {
		return fmt.Errorf("%q és fora del territori de %s", repo, c.Propietari)
	}
	if !slices.Contains(c.Portes, repo) {
		return fmt.Errorf("%s no té la porta oberta", repo)
	}
	return nil
}

// Aplica fa les edicions d'un fitxer. Si un text no hi surt exactament un
// cop, no en fa cap.
func Aplica(text string, eds []Edicio) (string, error) {
	for _, e := range eds {
		if n := strings.Count(text, e.Vell); e.Vell == "" || n != 1 {
			return "", fmt.Errorf("%s: el text vell hi surt %d cops", e.Cami, n)
		}
		text = strings.Replace(text, e.Vell, e.Nou, 1)
	}
	return text, nil
}

// Habitats reparteix els repos llegibles en projectes: la primera paraula del
// nom (masover-lab i Masover_lite són masover).
func Habitats(t Territori) map[string][]string {
	h, des, de, web := map[string][]string{}, map[string]string{}, map[string]string{}, map[string]bool{}
	for _, r := range t.Repos {
		if r.Porta != "llegible" {
			continue
		}
		_, nom, _ := strings.Cut(strings.ToLower(r.Nom), "/")
		clau := strings.FieldsFunc(nom, func(c rune) bool { return c == '-' || c == '_' || c == '.' })[0]
		if strings.HasPrefix(clau, "uxm") {
			clau = "uxm"
		}
		h[clau] = append(h[clau], r.Nom)
		des[r.Nom], de[r.Nom] = r.Des, clau
		web[clau] = web[clau] || len(r.Dominis) > 0
	}
	// Un repo sol i sense web pròpia no és un projecte: és d'on l'han trobat.
	for _, r := range t.Repos {
		if k := de[r.Nom]; k != "" && len(h[k]) == 1 && !web[k] && de[des[r.Nom]] != "" && de[des[r.Nom]] != k {
			h[de[des[r.Nom]]] = append(h[de[des[r.Nom]]], r.Nom)
			delete(h, k)
		}
	}
	return h
}

// Replica fa néixer un fill per hàbitat nou i dona als que ja hi són els
// repos nous. Un fill retirat no torna sol.
func Replica(c Colonia, t Territori, avui string) (Colonia, []Membre) {
	c.Membres = slices.Clone(c.Membres)
	var nous []Membre
	h := Habitats(t)
	claus := make([]string, 0, len(h))
	for k := range h {
		claus = append(claus, k)
	}
	slices.Sort(claus)
	for _, k := range claus {
		slices.Sort(h[k])
		i := slices.IndexFunc(c.Membres, func(m Membre) bool { return m.Habitat == k })
		if i >= 0 {
			c.Membres[i].Repos = h[k]
			continue
		}
		m := Membre{ID: c.ID + "." + k, Mare: c.ID, Habitat: k, Repos: h[k], Estat: "viu", Nascut: avui}
		c.Membres = append(c.Membres, m)
		nous = append(nous, m)
	}
	return c, nous
}

// Fet és una línia del registre. Cada una porta el hash de l'anterior.
type Fet struct {
	N       int    `json:"n"`
	Quan    string `json:"quan"`
	Membre  string `json:"membre"`
	Que     string `json:"que"`
	Regla   string `json:"regla,omitempty"`
	On      string `json:"on,omitempty"`
	Detall  string `json:"detall,omitempty"`
	Abans   string `json:"abans"`
	Empremt string `json:"hash"`
}

func (f Fet) hash() string {
	f.Empremt = ""
	b, _ := json.Marshal(f)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// Anota afegeix un fet al registre.
func Anota(reg []Fet, f Fet) []Fet {
	f.N = len(reg) + 1
	f.Abans = ""
	if len(reg) > 0 {
		f.Abans = reg[len(reg)-1].Empremt
	}
	f.Empremt = f.hash()
	return append(reg, f)
}

// Verifica diu si ningú ha tocat el registre.
func Verifica(reg []Fet) error {
	abans := ""
	for i, f := range reg {
		if f.N != i+1 || f.Abans != abans || f.Empremt != f.hash() {
			return fmt.Errorf("registre trencat a la línia %d", i+1)
		}
		abans = f.Empremt
	}
	return nil
}

// Obert diu on és oberta avui l'acció d'una regla, si n'hi ha.
func Obert(reg []Fet, regla string) string {
	on := ""
	for _, f := range reg {
		if f.Regla != regla {
			continue
		}
		switch f.Que {
		case "obre":
			on = f.On
		case "desfa":
			on = ""
		}
	}
	return on
}

// Actuat diu si la colònia ja ha actuat mai per aquesta regla: el que el
// propietari ha desfet no es torna a obrir.
func Actuat(reg []Fet, regla string) bool {
	return slices.ContainsFunc(reg, func(f Fet) bool { return f.Regla == regla && f.Que == "obre" })
}

// Ordena posa els repos per nom, perquè dos mapes iguals siguin iguals.
func Ordena(t *Territori) {
	slices.SortFunc(t.Repos, func(a, b Repo) int { return cmp.Compare(a.Nom, b.Nom) })
}
