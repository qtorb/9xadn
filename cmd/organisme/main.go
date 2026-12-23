// organisme fa viure una colònia: li dones un propòsit i un sol repo, i ella
// descobreix la resta del territori del propietari, hi deixa un fill per
// projecte, pensa amb el seu criteri i actua (obre incidències i PR) només on
// té la porta oberta. Tot el que fa queda al registre i es pot desfer.
//
//	organisme crea   --casa D --proposit "…" --propietari P --llavor P/repo --porta P/a --porta P/b
//	organisme cicle  --casa D [--actua]
//	organisme aprova --casa D --regla fitxer.json
//	organisme estat  --data D
//	organisme ordre  --data D --tipus pausa|repren|retira|porta|desfes --objectiu ID [--porta oberta|tancada]
//
// Les ordres queden pendents a D/ordres; el cicle les compleix abans de mirar
// res i abans de cada acte. --data i --casa són el mateix.
//
// El testimoni de GitHub es llegeix de GITHUB_TOKEN i no es desa enlloc.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/qtorb/9xadn/colonia"
)

type llista []string

func (l *llista) String() string     { return strings.Join(*l, ",") }
func (l *llista) Set(s string) error { *l = append(*l, s); return nil }

type casa struct {
	dir  string
	col  colonia.Colonia
	ter  colonia.Territori
	crit []colonia.Regla
	reg  []colonia.Fet
	gh   *github
	ara  func() time.Time
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		var codi errCodi
		if len(os.Args) > 1 && (os.Args[1] == "estat" || os.Args[1] == "ordre") && !errors.As(err, &codi) {
			err = errCodi("error_intern") // aquestes dues les llegeix la web
		}
		fmt.Fprintln(os.Stderr, "organisme:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("crea, cicle, aprova, ordre o estat")
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	var portes llista
	dir := fs.String("casa", "", "carpeta de la colònia")
	proposit := fs.String("proposit", "", "el propòsit, una sola vegada")
	propietari := fs.String("propietari", "", "compte de GitHub")
	llavor := fs.String("llavor", "", "repo de partida")
	fs.Var(&portes, "porta", "repo on pot actuar (repetible)")
	actua := fs.Bool("actua", false, "obre el que ha decidit")
	fs.StringVar(dir, "data", "", "igual que --casa")
	tipus := fs.String("tipus", "", "tipus d'ordre")
	objectiu := fs.String("objectiu", "", "a qui o a què va l'ordre")
	regla := fs.String("regla", "", "regla proposada")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *dir == "" {
		return errors.New("falta --casa")
	}
	k := &casa{dir: *dir, gh: nouGithub(os.Getenv("GITHUB_TOKEN")), ara: time.Now}
	if args[0] == "crea" {
		return k.crea(*proposit, *propietari, *llavor, portes)
	}
	if err := k.obre(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errCodi("sense_colonia")
		}
		return err
	}
	switch args[0] {
	case "cicle":
		return k.cicle(*actua)
	case "aprova":
		return k.aprova(*regla)
	case "ordre":
		if err := k.demana(*tipus, *objectiu, portes.String()); err != nil {
			return err
		}
		fmt.Println(`{"ok":true}`)
		return nil
	case "estat":
		return k.ensenya(os.Stdout)
	}
	return fmt.Errorf("no conec %q", args[0])
}

func (k *casa) avui() string { return k.ara().UTC().Format("2006-01-02") }

func (k *casa) crea(proposit, propietari, llavor string, portes []string) error {
	if proposit == "" || propietari == "" || !strings.HasPrefix(llavor, propietari+"/") {
		return errors.New("calen --proposit, --propietari i una --llavor seva")
	}
	if _, err := os.Stat(filepath.Join(k.dir, "colonia.json")); err == nil {
		return errors.New("aquí ja hi viu una colònia")
	}
	if err := os.MkdirAll(k.dir, 0o700); err != nil {
		return err
	}
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	id := hex.EncodeToString(b)
	k.col = colonia.Colonia{Versio: 1, ID: id, Proposit: proposit, Propietari: propietari, Llavor: llavor,
		Nascuda: k.ara().UTC().Format(time.RFC3339), Portes: portes,
		Membres: []colonia.Membre{{ID: id, Estat: "viu", Nascut: k.avui()}}}
	k.crit = []colonia.Regla{}
	k.anota(id, "neix", "", llavor, proposit)
	return k.desa()
}

func (k *casa) anota(membre, que, regla, on, detall string) {
	k.reg = colonia.Anota(k.reg, colonia.Fet{Quan: k.ara().UTC().Format(time.RFC3339), Membre: membre, Que: que, Regla: regla, On: on, Detall: detall})
}

func (k *casa) obre() error {
	for f, v := range map[string]any{"colonia.json": &k.col, "criteri.json": &k.crit, "territori.json": &k.ter} {
		b, err := os.ReadFile(filepath.Join(k.dir, f))
		if errors.Is(err, os.ErrNotExist) && f == "territori.json" {
			continue
		}
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, v); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
	}
	b, err := os.ReadFile(filepath.Join(k.dir, "registre.jsonl"))
	if err != nil {
		return err
	}
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var f colonia.Fet
		if err := json.Unmarshal([]byte(l), &f); err != nil {
			return fmt.Errorf("registre.jsonl: %w", err)
		}
		k.reg = append(k.reg, f)
	}
	return colonia.Verifica(k.reg)
}

func (k *casa) desa() error {
	var reg strings.Builder
	for _, f := range k.reg {
		b, _ := json.Marshal(f)
		reg.Write(append(b, '\n'))
	}
	if err := escriu(filepath.Join(k.dir, "registre.jsonl"), []byte(reg.String())); err != nil {
		return err
	}
	for f, v := range map[string]any{"colonia.json": k.col, "criteri.json": k.crit, "territori.json": k.ter, "estat.json": k.estat()} {
		b, err := json.MarshalIndent(v, "", " ")
		if err != nil {
			return err
		}
		if err := escriu(filepath.Join(k.dir, f), append(b, '\n')); err != nil {
			return err
		}
	}
	return nil
}

// escriu deixa el fitxer sencer o no el toca.
func escriu(p string, b []byte) error {
	if err := os.WriteFile(p+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

func (k *casa) cicle(actua bool) error {
	if err := k.obeeix(); err != nil {
		return err
	}
	if k.col.Pausa {
		fmt.Println("en pausa: no miro ni toco res")
		return nil
	}
	c := &cau{dir: filepath.Join(k.dir, "cau")}
	ter, err := k.descobreix(c)
	if err != nil {
		return err
	}
	k.ter = ter
	col, nous := colonia.Replica(k.col, ter, k.avui())
	k.col = col
	for _, m := range nous {
		k.anota(m.ID, "neix", "", m.Habitat, strings.Join(m.Repos, " "))
		fmt.Printf("neix %s: %s\n", m.ID, strings.Join(m.Repos, ", "))
	}
	for _, t := range colonia.Pensa(k.col, k.crit, c, k.avui()) {
		abans := colonia.Obert(k.reg, t.Regla.ID)
		millora := branques() && len(t.Regla.Edicions) > 0 && strings.Contains(abans, "/issues/")
		if colonia.Actuat(k.reg, t.Regla.ID) && !millora {
			continue
		}
		for _, p := range t.Proves {
			if p.Membre != k.col.ID && !k.dit(p, t.Regla.ID) {
				k.anota(p.Membre, "missatge", t.Regla.ID, k.enllac(p), p.Condicio.Diu)
			}
		}
		fmt.Printf("troba %s (pont: %v)\n", t.Regla.Titol, t.Pont)
		if !actua {
			continue
		}
		if err := k.obeeix(); err != nil { // una pausa que arriba a mig cicle també val
			return err
		}
		if k.col.Pausa {
			return nil
		}
		if millora && !k.gh.oberta(abans) {
			continue // l'ha tancada algú: no hi torna
		}
		if millora { // el que era una incidència amb el canvi a dins passa a ser una PR
			t.Regla.Fes += "\n\nCloses " + abans
		}
		on, err := k.actua(t, c)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  no actuo: %v\n", err)
			continue
		}
		k.anota(k.col.ID, "obre", t.Regla.ID, on, t.Regla.Titol)
		fmt.Println("  obre", on)
		if err := k.desa(); err != nil { // cada acte queda escrit abans del següent
			return err
		}
	}
	if err := k.desa(); err != nil {
		return err
	}
	return k.obeeix()
}

// branques diu si el propietari li deixa crear branques organisme/….
func branques() bool { return os.Getenv("ORGANISME_BRANQUES") == "si" }

func (k *casa) dit(p colonia.Testimoni, regla string) bool {
	return slices.ContainsFunc(k.reg, func(f colonia.Fet) bool {
		return f.Que == "missatge" && f.Regla == regla && f.Membre == p.Membre && f.Detall == p.Condicio.Diu
	})
}

func (k *casa) aprova(f string) error {
	b, err := os.ReadFile(f)
	if err != nil {
		return err
	}
	var rs []colonia.Regla
	if err := json.Unmarshal(b, &rs); err != nil {
		return err
	}
	c := &cau{dir: filepath.Join(k.dir, "cau")}
	for _, r := range rs {
		if slices.ContainsFunc(k.crit, func(x colonia.Regla) bool { return x.ID == r.ID }) {
			fmt.Println("ja hi és:", r.ID)
			continue
		}
		if err := colonia.Aprova(k.col, r, c, k.avui()); err != nil {
			fmt.Printf("fora %s: %v\n", r.ID, err)
			continue
		}
		k.crit = append(k.crit, r)
		k.anota(k.col.ID, "aprèn", r.ID, "", r.Origen)
		fmt.Println("entra:", r.ID)
	}
	return k.desa()
}

func (k *casa) repo(nom string) (colonia.Repo, bool) {
	i := slices.IndexFunc(k.ter.Repos, func(r colonia.Repo) bool { return r.Nom == nom })
	if i < 0 {
		return colonia.Repo{}, false
	}
	return k.ter.Repos[i], true
}

func (k *casa) enllac(t colonia.Testimoni) string {
	r, _ := k.repo(t.Condicio.Repo)
	if !t.Hi {
		return "https://github.com/" + r.Nom + "/tree/" + r.Commit + "/" + strings.TrimSuffix(filepath.Dir(t.Condicio.Cami), ".")
	}
	u := "https://github.com/" + r.Nom + "/blob/" + r.Commit + "/" + t.Cami
	if t.Linia > 0 {
		u += fmt.Sprintf("?plain=1#L%d", t.Linia)
	}
	return u
}

// cos és el text de la incidència o de la PR: per què, proves i què fer.
func (k *casa) cos(t colonia.Troballa) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n## Proves\n\n", t.Regla.Per)
	for _, p := range t.Proves {
		fmt.Fprintf(&b, "- %s ([%s](%s))\n", p.Condicio.Diu, p.Condicio.Repo, k.enllac(p))
	}
	fmt.Fprintf(&b, "\n## Què faria avui\n\n%s\n\n---\n_Ho ha obert l'organisme de 9xADN. Propòsit: «%s». Regla `%s`, proposada per %s. Si no serveix, tanca-ho: no ho tornarà a obrir._\n",
		t.Regla.Fes, k.col.Proposit, t.Regla.ID, t.Regla.Origen)
	return b.String()
}

func (k *casa) actua(t colonia.Troballa, c *cau) (string, error) {
	r := t.Regla
	if err := k.col.Escriure(r.Obre); err != nil {
		return "", err
	}
	re, ok := k.repo(r.Obre)
	if !ok {
		return "", errors.New("no és al territori")
	}
	if re.Public { // les proves poden venir de repos privats
		return "", fmt.Errorf("%s és públic: no hi escriu sol", r.Obre)
	}
	if len(r.Edicions) == 0 {
		return k.gh.incidencia(r.Obre, r.Titol, k.cos(t)+peu())
	}
	per := map[string][]colonia.Edicio{}
	for _, e := range r.Edicions {
		per[e.Cami] = append(per[e.Cami], e)
	}
	nous := map[string]string{}
	camins, _ := c.Camins(r.Obre)
	for p, eds := range per {
		if !slices.Contains(camins, p) {
			return "", fmt.Errorf("%s no és un fitxer de %s", p, r.Obre)
		}
		text, ok := c.Text(r.Obre, p)
		if !ok {
			return "", fmt.Errorf("no puc llegir %s", p)
		}
		text, err := colonia.Aplica(text, eds)
		if err != nil {
			return "", err
		}
		nous[p] = text
	}
	// Sense permís per crear branques, el canvi va sencer dins d'una incidència.
	if !branques() {
		return k.gh.incidencia(r.Obre, r.Titol, k.cos(t)+canvi(r.Edicions)+peu())
	}
	msg := r.Titol
	if s := os.Getenv("ORGANISME_COMMIT"); s != "" {
		msg += "\n\n" + s
	}
	branca := "organisme/" + r.ID
	if err := c.branca(r.Obre, re.Commit, branca, msg, nous); err != nil {
		return "", fmt.Errorf("no he pogut pujar la branca %s: %w", branca, err)
	}
	return k.gh.pr(r.Obre, re.Branca, branca, r.Titol, os.Getenv("ORGANISME_CAP")+k.cos(t)+peu())
}

// canvi escriu les edicions com un diff per llegir.
func canvi(eds []colonia.Edicio) string {
	var b strings.Builder
	n := map[string]bool{}
	for _, e := range eds {
		n[e.Cami] = true
	}
	fmt.Fprintf(&b, "\nEncara no tinc permís per crear branques; per això el canvi va aquí sencer i no en una PR.\n\n<details><summary>El canvi sencer: %d edicions en %d fitxers</summary>\n\n````diff\n", len(eds), len(n))
	cami := ""
	for _, e := range eds {
		if e.Cami != cami {
			cami = e.Cami
			fmt.Fprintf(&b, "@@ %s @@\n", cami)
		}
		fmt.Fprintf(&b, "-%s\n+%s\n", strings.ReplaceAll(e.Vell, "\n", "\n-"), strings.ReplaceAll(e.Nou, "\n", "\n+"))
	}
	b.WriteString("````\n\n</details>\n")
	return b.String()
}

func peu() string { return os.Getenv("ORGANISME_PEU") }
