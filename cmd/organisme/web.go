package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/colonia"
)

// estat és el que llegeix la web. No porta cap testimoni ni el criteri sencer.
func (k *casa) estat() map[string]any {
	type obj = map[string]any
	estatCol := "activa"
	if k.col.Pausa {
		estatCol = "pausada"
	}
	territori, dominis, deps := []obj{}, map[string]string{}, map[string][]string{}
	for _, r := range k.ter.Repos {
		m, _ := k.col.De(r.Nom)
		if m == "" {
			m = k.col.ID
		}
		porta, permis := "trobada", "llegir"
		if r.Porta == "tancada" {
			porta = "tancada"
		}
		if k.col.Escriure(r.Nom) == nil {
			porta = "oberta"
			if !r.Public {
				permis = "actuar"
			}
		}
		des, motiu := "", "és el repo de partida"
		if r.Des != "" {
			des, motiu = "github:"+r.Des, "s'hi parla a "+r.Des
		}
		territori = append(territori, obj{"id": "github:" + r.Nom, "tipus": "repo", "nom": r.Nom, "url": "https://github.com/" + r.Nom,
			"porta": porta, "permis": permis, "public": r.Public, "trobat_per": m, "trobat_a": des, "motiu": motiu, "quan": k.ter.Vist, "darrer_commit": r.Data})
		for _, d := range r.Dominis {
			dominis[d] = r.Nom
		}
		for _, d := range r.Dependeix {
			deps[d] = append(deps[d], r.Nom)
		}
	}
	for _, d := range claus(dominis) {
		territori = append(territori, obj{"id": "web:" + d, "tipus": "web", "nom": d, "url": "https://" + d + "/", "porta": "trobada", "permis": "llegir",
			"trobat_per": k.col.ID, "trobat_a": "github:" + dominis[d], "motiu": "es publica des de " + dominis[d], "quan": k.ter.Vist})
	}
	for _, d := range claus(deps) {
		if len(deps[d]) > 1 {
			territori = append(territori, obj{"id": "dependencia:" + d, "tipus": "dependencia", "nom": d, "url": "", "porta": "trobada", "permis": "llegir",
				"trobat_per": k.col.ID, "trobat_a": "github:" + deps[d][0], "motiu": "la fan servir " + strings.Join(deps[d], " i "), "quan": k.ter.Vist})
		}
	}
	ultim := map[string]string{}
	fets := []obj{}
	for _, f := range k.reg {
		ultim[f.Membre] = f.Quan
		o := obj{"id": fmt.Sprintf("f%d", f.N), "membre": f.Membre, "quan": f.Quan, "titol": f.Detall, "motiu": f.Regla, "proves": []string{}, "url": "", "desfer": "no"}
		switch f.Que {
		case "obre":
			o["tipus"], o["url"], o["desfer"] = "obre_issue", f.On, "fet"
			if strings.Contains(f.On, "/pull/") {
				o["tipus"] = "obre_pr"
			}
			if colonia.Obert(k.reg, f.Regla) == f.On {
				o["desfer"] = "disponible"
			}
			proves := []string{}
			for _, g := range k.reg {
				if g.Que == "missatge" && g.Regla == f.Regla {
					proves = append(proves, g.On)
				}
			}
			o["proves"] = proves
		case "missatge":
			o["tipus"], o["per_a"], o["proves"] = "missatge", k.col.ID, []string{f.On}
		case "desfa":
			o["tipus"], o["url"] = "desfa", f.On
		case "neix":
			o["tipus"] = "neix"
		case "aprèn":
			o["tipus"] = "troba"
			if i := slices.IndexFunc(k.crit, func(r colonia.Regla) bool { return r.ID == f.Regla }); i >= 0 {
				o["titol"], o["motiu"] = "Ha après a vigilar: "+k.crit[i].Titol, "proposat per "+f.Detall
			}
		default:
			o["tipus"] = "troba"
			o["titol"] = f.Que + ": " + f.Detall
		}
		fets = append(fets, o)
	}
	maquina, _ := os.Hostname()
	if s := os.Getenv("ORGANISME_MAQUINA"); s != "" {
		maquina = s
	}
	membres := []obj{}
	for _, m := range k.col.Membres {
		nom, habitat := "mare", any(nil)
		if m.Habitat != "" {
			nom, habitat = m.Habitat, m.Repos
		}
		var mare any
		if m.Mare != "" {
			mare = m.Mare
		}
		membres = append(membres, obj{"id": m.ID, "nom": nom, "mare": mare, "habitat": habitat, "criteri": k.col.Proposit,
			"estat": map[string]string{"viu": "actiu", "pausa": "pausat", "retirat": "retirat"}[m.Estat], "maquina": maquina, "model": nil,
			"neix": m.Nascut, "ultim": ultim[m.ID], "seguent": nil})
	}
	return obj{"versio": 1,
		"colonia":   obj{"id": k.col.ID, "estat": estatCol, "proposit": k.col.Proposit, "creada": k.col.Nascuda, "actualitzat": k.ara().UTC().Format("2006-01-02T15:04:05Z")},
		"territori": territori, "membres": membres, "fets": fets}
}

func claus[V any](m map[string]V) []string {
	var out []string
	for c := range m {
		out = append(out, c)
	}
	slices.Sort(out)
	return out
}

type ordre struct {
	ID       string            `json:"id"`
	Quan     string            `json:"quan"`
	Tipus    string            `json:"tipus"`
	Objectiu string            `json:"objectiu"`
	Dades    map[string]string `json:"dades,omitempty"`
	Estat    string            `json:"estat"`
	Resposta string            `json:"resposta,omitempty"`
}

// errCodi és un error que la web sap llegir: «organisme: CODI».
type errCodi string

func (e errCodi) Error() string { return string(e) }

func (k *casa) dirOrdres() string { return filepath.Join(k.dir, "ordres") }

// ordres les llegeix totes, de la més vella a la més nova.
func (k *casa) ordres() ([]ordre, error) {
	fs, err := filepath.Glob(filepath.Join(k.dirOrdres(), "*.json"))
	if err != nil {
		return nil, err
	}
	out := []ordre{}
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var o ordre
		if json.Unmarshal(b, &o) != nil || o.ID+".json" != filepath.Base(f) {
			continue // no és una ordre: no la toco
		}
		out = append(out, o)
	}
	slices.SortStableFunc(out, func(a, b ordre) int { return strings.Compare(a.Quan+a.ID, b.Quan+b.ID) })
	return out, nil
}

func (k *casa) desaOrdre(o ordre) error {
	if err := os.MkdirAll(k.dirOrdres(), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(o, "", " ")
	return escriu(filepath.Join(k.dirOrdres(), o.ID+".json"), append(b, '\n'))
}

// demana deixa una ordre pendent. No toca la colònia: ho fa el cicle.
func (k *casa) demana(tipus, objectiu, porta string) error {
	if !slices.Contains([]string{"pausa", "repren", "retira", "porta", "desfes"}, tipus) {
		return errCodi("tipus_desconegut")
	}
	if objectiu == "" || len(objectiu) > 200 || (tipus == "porta") != (porta == "oberta" || porta == "tancada") {
		return errCodi("ordre_incompleta")
	}
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	ara := k.ara().UTC()
	o := ordre{ID: "o" + ara.Format("20060102150405") + hex.EncodeToString(b), Quan: ara.Format("2006-01-02T15:04:05.000Z"), Tipus: tipus, Objectiu: objectiu, Estat: "pendent"}
	if porta != "" {
		o.Dades = map[string]string{"porta": porta}
	}
	return k.desaOrdre(o)
}

// obeeix compleix les ordres pendents i hi escriu la resposta.
func (k *casa) obeeix() error {
	totes, err := k.ordres()
	if err != nil {
		return err
	}
	for _, o := range totes {
		if o.Estat != "pendent" {
			continue
		}
		o.Estat, o.Resposta = "feta", "Fet."
		if err := k.compleix(o); err != nil {
			o.Estat, o.Resposta = "refusada", err.Error()
		}
		if err := k.desa(); err != nil {
			return err
		}
		if err := k.desaOrdre(o); err != nil {
			return err
		}
		fmt.Printf("ordre %s %s: %s\n", o.Tipus, o.Objectiu, o.Estat)
	}
	return nil
}

// ensenya escriu l'estat i les últimes ordres, la més nova primer.
func (k *casa) ensenya(w io.Writer) error {
	totes, err := k.ordres()
	if err != nil {
		return err
	}
	slices.Reverse(totes)
	e := k.estat()
	e["ordres"] = totes[:min(len(totes), 100)]
	return json.NewEncoder(w).Encode(e)
}

func (k *casa) compleix(o ordre) error {
	estats := map[string]string{"pausa": "pausa", "repren": "viu", "retira": "retirat"}
	switch o.Tipus {
	case "crea":
		return errors.New("aquí ja hi viu una colònia, amb el propòsit «" + k.col.Proposit + "»")
	case "pausa", "repren", "retira":
		if o.Objectiu == k.col.ID {
			if o.Tipus == "retira" {
				return errors.New("la colònia sencera no es retira des d'aquí: posa-la en pausa")
			}
			k.col.Pausa = o.Tipus == "pausa"
			k.anota(k.col.ID, o.Tipus, "", "", "la colònia")
			return nil
		}
		i := slices.IndexFunc(k.col.Membres, func(m colonia.Membre) bool { return m.ID == o.Objectiu })
		if i < 0 {
			return errors.New("no conec aquest membre")
		}
		k.col.Membres[i].Estat = estats[o.Tipus]
		k.anota(o.Objectiu, o.Tipus, "", "", k.col.Membres[i].Habitat)
		return nil
	case "porta":
		repo, ok := strings.CutPrefix(o.Objectiu, "github:")
		if _, hi := k.repo(repo); !ok || !hi || !strings.HasPrefix(repo, k.col.Propietari+"/") {
			return errors.New("només puc obrir portes dels teus repos que ja he trobat")
		}
		k.col.Portes = slices.DeleteFunc(k.col.Portes, func(p string) bool { return p == repo })
		switch o.Dades["porta"] {
		case "oberta":
			k.col.Portes = append(k.col.Portes, repo)
		case "tancada":
		default:
			return errors.New("porta: oberta o tancada")
		}
		k.anota(k.col.ID, "porta", "", repo, repo+" "+o.Dades["porta"])
		return nil
	case "desfes":
		i := slices.IndexFunc(k.reg, func(f colonia.Fet) bool { return fmt.Sprintf("f%d", f.N) == o.Objectiu && f.Que == "obre" })
		if i < 0 || colonia.Obert(k.reg, k.reg[i].Regla) != k.reg[i].On {
			return errors.New("aquí no hi ha res per desfer")
		}
		f := k.reg[i]
		if err := k.gh.tanca(f.On); err != nil {
			return err
		}
		k.anota(k.col.ID, "desfa", f.Regla, f.On, f.Detall)
		return nil
	}
	return fmt.Errorf("encara no sé fer %q", o.Tipus)
}
