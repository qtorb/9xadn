//go:build !js

package main

// Ús senzill des del panell (PR 11): en un sol ordinador, triar una carpeta
// des del panell (un clic explícit del propietari) activa la vigilància sense
// passar per «germina»: si cal, s'afegeix l'òrgan fitxers_locals i es fa
// néixer un brot local d'aquest node cap a ell mateix, pel mateix camí del
// perímetre que «germina» (replicació i activació), aprovant només les
// sol·licituds que ha obert aquest mateix pas. Si la colònia està aturada o
// el propietari ha denegat alguna cosa, no s'activa res.

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/qtorb/9xadn/adapter/fitxers"
	"github.com/qtorb/9xadn/brot"
)

const (
	propositLocal     = "copia de carpetes en aquest ordinador"
	fitxerVigilaLocal = "vigila-local.json"
	cadaPolsFons      = 45 * time.Second
	nomCopiesDefecte  = "Copies 9xADN"
)

var ErrVigilanciaLocal = errors.New("xen-node: no s'ha pogut activar la vigilancia de la carpeta en aquest ordinador")

// vigilaLocal és vigila-local.json: recorda que la vigilància la va activar el
// propietari des del panell, per poder renovar el brot local quan caduqui.
type vigilaLocal struct {
	Versio   int    `json:"versio"`
	Brot     string `json:"brot,omitempty"`
	Denegada bool   `json:"denegada,omitempty"`
}

func (n *node) carregaVigilaLocal() *vigilaLocal {
	raw, err := llegeixPrivat(n.casa, fitxerVigilaLocal)
	if err != nil {
		return nil
	}
	var v vigilaLocal
	if descodificaEstricte(raw, &v) != nil || v.Versio != versioNode {
		return nil
	}
	return &v
}

// activaOrganFitxers afegeix fitxers_locals al node (node.json, 0600).
func (n *node) activaOrganFitxers() error {
	if n.teOrganFitxers() {
		return nil
	}
	deixa, err := n.pany()
	if err != nil {
		return err
	}
	defer deixa()
	raw, err := llegeixPrivat(n.casa, fitxerNode)
	if err != nil {
		return err
	}
	var cfg config
	if err := descodificaEstricte(raw, &cfg); err != nil {
		return ErrCasaNoValida
	}
	if !slices.Contains(cfg.Organs, organFitxers) {
		cfg.Organs = append(cfg.Organs, organFitxers)
		slices.Sort(cfg.Organs)
	}
	if err := desaJSON(n.casa, fitxerNode, cfg); err != nil {
		return err
	}
	n.cfg.Organs = cfg.Organs
	return nil
}

func (n *node) recarrega() error {
	m, err := obreNode(n.casa, n.frase, n.log)
	if err != nil {
		return err
	}
	n.cfg = m.cfg
	return nil
}

// aturatAra diu si la colònia està aturada.
func (n *node) aturatAra(ctx context.Context, dirBustia string) bool {
	deixa, err := n.pany()
	if err != nil {
		return true
	}
	defer deixa()
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return true
	}
	defer b.Tanca()
	return e.Perimetre.Aturat
}

func (n *node) aprovaSiPendent(ctx context.Context, dirBustia, sol string) error {
	if sol == "" {
		return nil
	}
	r, err := n.estat(ctx, dirBustia)
	if err != nil {
		return err
	}
	for _, p := range r.Pendents {
		if p.ID == sol && !p.Aprovada {
			return n.aprova(ctx, dirBustia, sol, "aprova")
		}
	}
	return nil
}

// asseguraVigilanciaLocal deixa el node amb l'òrgan fitxers_locals i un brot
// actiu que autoritza la vigilància. Amb renova, només actua si la vigilància
// local ja s'havia activat des del panell i el brot local ha caducat.
func (n *node) asseguraVigilanciaLocal(ctx context.Context, dirBustia string, o opcions, renova bool) error {
	if err := n.recarrega(); err != nil {
		return err
	}
	vl := n.carregaVigilaLocal()
	if renova {
		if vl == nil || vl.Denegada {
			return nil
		}
	}
	if n.aturatAra(ctx, dirBustia) {
		return nil
	}
	if !renova {
		if err := n.activaOrganFitxers(); err != nil {
			return err
		}
	}
	if !n.teOrganFitxers() {
		return ErrSenseOrganFitxers
	}
	l, err := n.carregaLocal()
	if err != nil {
		return err
	}
	d := dia(n.ara())
	if brotAutoritza(l, n.cfg.Node, d) != "" {
		return nil
	}
	if renova {
		// Només es renova un brot local caducat; si el propietari l'ha aturat
		// o completat, o encara és viu esperant una decisió, no es toca.
		bl, ok := l.Brots[vl.Brot]
		if !ok || bl.Brot.Manifest.Estat != brot.EstatCaducat {
			return nil
		}
	} else {
		// Un brot propi pendent d'activar d'abans: no se n'obre un altre.
		for _, id := range slices.Sorted(maps.Keys(l.Brots)) {
			bl := l.Brots[id]
			m := bl.Brot.Manifest
			if m.NodeDesti == n.cfg.Node && m.Proposit == propositLocal && m.Estat == brot.EstatQuarantena && d <= m.CaducaDia {
				if bl.Solicitud != "" {
					return nil // espera una decisió anterior del propietari
				}
			}
		}
	}
	g, err := n.germina(ctx, dirBustia, peticioGermina{Desti: n.cfg.Node, Proposit: propositLocal, TTL: brot.MaxTTLDies, Organs: []brot.Organ{brot.OrganFitxersLocals}}, o)
	if err != nil {
		return err
	}
	nou := &vigilaLocal{Versio: versioNode}
	if g.Resultat == "denegat" {
		return ErrVigilanciaLocal
	}
	if g.Solicitud != "" {
		if err := n.aprovaSiPendent(ctx, dirBustia, g.Solicitud); err != nil {
			return err
		}
	}
	for i := 0; i < 4; i++ {
		if _, err := n.pols(ctx, dirBustia, o); err != nil {
			return err
		}
		l, err = n.carregaLocal()
		if err != nil {
			return err
		}
		if id := brotAutoritza(l, n.cfg.Node, dia(n.ara())); id != "" {
			nou.Brot = id
			return desaJSON(n.casa, fitxerVigilaLocal, nou)
		}
		// Activació pendent: aprova només la sol·licitud del brot local propi.
		aprovat := false
		for _, id := range slices.Sorted(maps.Keys(l.Brots)) {
			bl := l.Brots[id]
			m := bl.Brot.Manifest
			if m.NodeDesti == n.cfg.Node && m.NodeOrigen == n.cfg.Node && m.Proposit == propositLocal && m.Estat == brot.EstatQuarantena && bl.Solicitud != "" {
				if err := n.aprovaSiPendent(ctx, dirBustia, bl.Solicitud); err != nil {
					return err
				}
				aprovat = true
			}
		}
		if !aprovat && i >= 2 {
			break
		}
	}
	return ErrVigilanciaLocal
}

// destiPerDefecte crea (0700) la carpeta de còpies per defecte: «Copies 9xADN»
// dins la carpeta personal, o al costat de la casa del node si l'origen és
// dins la carpeta personal o la conté.
func (n *node) destiPerDefecte(origen string) (string, error) {
	base, err := os.UserHomeDir()
	if err != nil || base == "" {
		base = filepath.Dir(n.casa)
	}
	candidats := []string{filepath.Join(base, nomCopiesDefecte), filepath.Join(filepath.Dir(n.casa), nomCopiesDefecte)}
	o, err := filepath.Abs(origen)
	if err != nil {
		return "", ErrCarpetaFitxers
	}
	if real, err := filepath.EvalSymlinks(o); err == nil {
		o = real
	}
	for _, c := range candidats {
		if dinsCarpeta(c, o) || dinsCarpeta(o, c) {
			continue
		}
		if fi, err := os.Lstat(c); err == nil {
			if !fi.IsDir() {
				continue
			}
		} else if err := os.MkdirAll(c, 0o700); err != nil {
			continue
		}
		if _, _, err := fitxers.ComprovaCarpetes(o, c); err == nil {
			return c, nil
		}
	}
	return "", ErrCarpetaFitxers
}

// polsDeFons fa un pols suau cada 45 s mentre el panell és obert.
func (p *panell) polsDeFons(ctx context.Context) {
	t := time.NewTicker(cadaPolsFons)
	defer t.Stop()
	p.unPolsDeFons(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.unPolsDeFons(ctx)
		}
	}
}

func (p *panell) unPolsDeFons(ctx context.Context) {
	if t, err := p.n.carregaFitxers(); err == nil && t != nil {
		_ = p.n.asseguraVigilanciaLocal(ctx, p.bustia, p.o, true)
	}
	_, _ = p.n.pols(ctx, p.bustia, p.o)
}

// ---- selector visual de carpetes ----

type carpetaVista struct {
	Nom  string `json:"nom"`
	Ruta string `json:"ruta"`
}

type carpetesResp struct {
	Ruta      string         `json:"ruta,omitempty"`
	Pare      string         `json:"pare,omitempty"`
	Suggerits []carpetaVista `json:"suggerits"`
	Carpetes  []carpetaVista `json:"carpetes"`
	Desti     string         `json:"desti_per_defecte,omitempty"`
}

const maxCarpetesLlista = 300

func (n *node) casaReal() string {
	casa, _ := filepath.Abs(n.casa)
	if real, err := filepath.EvalSymlinks(casa); err == nil {
		casa = real
	}
	return casa
}

func nomProhibit(nom string) bool {
	if nom == "" || strings.HasPrefix(nom, ".") {
		return true
	}
	for _, r := range nom {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func carpetaReal(p string) (string, bool) {
	fi, err := os.Lstat(p)
	if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return "", false
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", false
	}
	return real, true
}

// carpetesPerTriar llista carpetes per triar amb clics. Només noms de
// carpetes: mai continguts, mai carpetes ocultes, mai enllaços, mai la casa
// privada del node.
func (n *node) carpetesPerTriar(ruta string) (carpetesResp, error) {
	out := carpetesResp{Suggerits: []carpetaVista{}, Carpetes: []carpetaVista{}}
	casa := n.casaReal()
	prohibida := func(real string) bool { return dinsCarpeta(real, casa) }
	if ruta == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return out, errors.New("xen-node: no s'ha trobat la carpeta personal")
		}
		if real, ok := carpetaReal(home); ok && !prohibida(real) {
			out.Suggerits = append(out.Suggerits, carpetaVista{Nom: "La teva carpeta personal", Ruta: real})
		}
		vist := map[string]bool{}
		for _, g := range []struct {
			noms []string
			etiq string
		}{
			{[]string{"Documents", "Documentos"}, "Documents"},
			{[]string{"Desktop", "Escriptori", "Escritorio", "Bureau"}, "Escriptori"},
			{[]string{"Downloads", "Baixades", "Descargas", "Descàrregues"}, "Baixades"},
			{[]string{"Pictures", "Imatges", "Imágenes", "Fotos"}, "Imatges"},
		} {
			for _, nom := range g.noms {
				real, ok := carpetaReal(filepath.Join(home, nom))
				if !ok || prohibida(real) || vist[real] {
					continue
				}
				vist[real] = true
				out.Suggerits = append(out.Suggerits, carpetaVista{Nom: g.etiq, Ruta: real})
				break
			}
		}
		return out, nil
	}
	if !filepath.IsAbs(ruta) || len(ruta) > 1024 || strings.ContainsFunc(ruta, unicode.IsControl) {
		return out, errors.New("xen-node: cal la ruta absoluta de la carpeta")
	}
	real, ok := carpetaReal(filepath.Clean(ruta))
	if !ok {
		return out, errors.New("xen-node: carpeta no disponible")
	}
	if prohibida(real) {
		return out, errors.New("xen-node: carpeta privada del node")
	}
	out.Ruta = real
	if pare := filepath.Dir(real); pare != real {
		out.Pare = pare
	}
	f, err := os.Open(real)
	if err != nil {
		return out, errors.New("xen-node: carpeta no disponible")
	}
	defer f.Close()
	ents, _ := f.ReadDir(maxCarpetesLlista * 4)
	for _, e := range ents {
		if len(out.Carpetes) >= maxCarpetesLlista {
			break
		}
		if nomProhibit(e.Name()) || e.Type()&os.ModeSymlink != 0 || !e.IsDir() {
			continue
		}
		sub, ok := carpetaReal(filepath.Join(real, e.Name()))
		if !ok || prohibida(sub) {
			continue
		}
		out.Carpetes = append(out.Carpetes, carpetaVista{Nom: e.Name(), Ruta: sub})
	}
	slices.SortFunc(out.Carpetes, func(a, b carpetaVista) int { return strings.Compare(strings.ToLower(a.Nom), strings.ToLower(b.Nom)) })
	return out, nil
}

// connexioMCP és el que cal per connectar un assistent d'IA: només rutes
// locals i arguments. Mai claus, tokens ni valors de memòria.
type connexioMCP struct {
	Executable string   `json:"executable"`
	Casa       string   `json:"casa"`
	Bustia     string   `json:"bustia"`
	Arguments  []string `json:"arguments"`
	Sistema    string   `json:"sistema"`
}
