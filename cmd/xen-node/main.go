//go:build !js

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const us = "xen-node: ús: inicialitza | aparella | germina | pols | delta | completa | aprova | repren | estat | panell | vigila | mcp | audita (amb --casa D)"

func main() {
	preparaConsolaCLI()
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func escriuJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

type comuns struct {
	casa, bustia, frase *string
	bateria             *int
	carregant           *bool
	aprovacio           *string
}

func afegeixComuns(fl *flag.FlagSet, ambBustia bool) *comuns {
	c := &comuns{}
	c.casa = fl.String("casa", "", "carpeta privada del node")
	c.frase = fl.String("frase", "", "nom de la variable d'entorn amb la frase mestra de reserva")
	if ambBustia {
		c.bustia = fl.String("bustia", "", "carpeta de la bústia personal")
		c.bateria = fl.Int("bateria", -1, "% de bateria (-1 = sense bateria)")
		c.carregant = fl.Bool("carregant", false, "el dispositiu està carregant")
		c.aprovacio = fl.String("aprovacio", "", "identificador d'una aprovació ja resolta")
	}
	return c
}

func (c *comuns) opcions() opcions {
	o := opcions{Bateria: -1}
	if c.bateria != nil {
		o.Bateria = *c.bateria
	}
	if c.carregant != nil {
		o.Carregant = *c.carregant
	}
	if c.aprovacio != nil {
		o.Aprovacio = *c.aprovacio
	}
	return o
}

func (c *comuns) obre(stderr io.Writer) (*node, bool) {
	frase, err := fraseDe(*c.frase)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return nil, false
	}
	n, err := obreNode(*c.casa, frase, stderr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return nil, false
	}
	return n, true
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		// Doble clic: mode aplicació (PR 11).
		return modeApp(stdout, stderr)
	}
	switch args[0] {
	case "--help", "-h", "ajuda", "help":
		fmt.Fprintln(stdout, us)
		return 0
	case "--safata", "--tray":
		return modeAppSafata(stdout, stderr)
	case "--uninstall":
		return modeDesinstallacio(args[1:])
	}
	cmd, rest := args[0], args[1:]
	fl := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	ctx := context.Background()
	falla := func(err error) int {
		fmt.Fprintln(stderr, err)
		return 1
	}
	usErr := func() int {
		fmt.Fprintln(stderr, us)
		return 2
	}

	switch cmd {
	case "inicialitza":
		c := afegeixComuns(fl, false)
		id := fl.String("node", "", "identificador del node (dispositiu:..., nuvol:..., repo:...)")
		prop := fl.String("propietari", "", "empremta del propietari")
		organs := fl.String("organs", "", "òrgans del node, separats per comes")
		classe := fl.String("classe", "", "dispositiu, nuvol o repo")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *id == "" || *prop == "" {
			return usErr()
		}
		cfg, err := inicialitza(*c.casa, *id, *prop, *organs, *classe)
		if err != nil {
			return falla(err)
		}
		escriuJSON(stdout, map[string]any{"node": cfg.Node, "propietari": cfg.Propietari, "classe": cfg.Classe, "organs": cfg.Organs,
			"x25519": cfg.X25519, "ed25519": cfg.Ed25519})
		return 0

	case "aparella":
		c := afegeixComuns(fl, false)
		bustiaDir := fl.String("bustia", "", "bústia on autoritzar el node aparellat")
		id := fl.String("node", "", "identificador del node parell")
		x := fl.String("x25519", "", "clau pública X25519 del parell (base64)")
		ed := fl.String("ed25519", "", "clau pública Ed25519 del parell (base64)")
		classe := fl.String("classe", "", "dispositiu, nuvol o repo")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *id == "" || *x == "" || *ed == "" {
			return usErr()
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		if err := n.aparella(ctx, *id, *x, *ed, *classe, *bustiaDir); err != nil {
			return falla(err)
		}
		escriuJSON(stdout, map[string]any{"aparellat": *id, "node": n.cfg.Node})
		return 0

	case "germina":
		c := afegeixComuns(fl, true)
		desti := fl.String("desti", "", "node destí")
		prop := fl.String("proposit", "", "propòsit acotat del brot")
		ttl := fl.Int("ttl", 3, "dies de vida")
		organs := fl.String("organs", "", "òrgans requerits, separats per comes")
		pare := fl.String("pare", "", "identificador del pare (per defecte organisme-arrel)")
		prof := fl.Int("profunditat", 0, "profunditat del pare")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *c.bustia == "" || *desti == "" || *prop == "" {
			return usErr()
		}
		orgs, err := parseOrgans(*organs)
		if err != nil {
			return falla(err)
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		r, err := n.germina(ctx, *c.bustia, peticioGermina{Desti: *desti, Proposit: *prop, TTL: *ttl, Organs: orgs, PareID: *pare, Profunditat: *prof}, c.opcions())
		if err != nil {
			return falla(err)
		}
		escriuJSON(stdout, r)
		if r.Resultat == "denegat" {
			return 3
		}
		return 0

	case "pols":
		c := afegeixComuns(fl, true)
		cada := fl.Duration("cada", 0, "repeteix el pols cada interval (p. ex. 30s) fins a SIGINT/SIGTERM")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *c.bustia == "" || *cada < 0 {
			return usErr()
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		if *cada == 0 {
			r, err := n.pols(ctx, *c.bustia, c.opcions())
			if err != nil {
				return falla(err)
			}
			escriuJSON(stdout, r)
			return 0
		}
		if *cada < time.Second {
			return usErr()
		}
		ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		t := time.NewTicker(*cada)
		defer t.Stop()
		for {
			r, err := n.pols(ctx, *c.bustia, c.opcions())
			if err != nil && ctx.Err() == nil {
				fmt.Fprintln(stderr, err)
			} else if err == nil {
				escriuJSON(stdout, r)
			}
			select {
			case <-ctx.Done():
				return 0
			case <-t.C:
			}
		}

	case "delta":
		c := afegeixComuns(fl, true)
		id := fl.String("brot", "", "identificador del brot")
		resum := fl.String("resum", "", "estat observat d'aquest node")
		organs := fl.String("organs", "", "capacitats observades, separades per comes")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *c.bustia == "" || *id == "" {
			return usErr()
		}
		orgs, err := parseOrgans(*organs)
		if err != nil {
			return falla(err)
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		if err := n.publicaDelta(ctx, *c.bustia, *id, *resum, orgs); err != nil {
			return falla(err)
		}
		escriuJSON(stdout, map[string]any{"delta_publicat": *id})
		return 0

	case "completa":
		c := afegeixComuns(fl, true)
		id := fl.String("brot", "", "identificador del brot")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *id == "" {
			return usErr()
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		if err := n.completa(*id); err != nil {
			return falla(err)
		}
		escriuJSON(stdout, map[string]any{"completat": *id})
		return 0

	case "vigila":
		c := afegeixComuns(fl, false)
		origen := fl.String("origen", "", "carpeta personal que es mira")
		desti := fl.String("desti", "", "carpeta on es copien els fitxers aprovats")
		treu := fl.Bool("treu", false, "oblida la carpeta vigilada")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || (!*treu && (*origen == "" || *desti == "")) {
			return usErr()
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		t, err := n.configuraFitxers(*origen, *desti, *treu)
		if err != nil {
			return falla(err)
		}
		if t == nil {
			escriuJSON(stdout, map[string]any{"vigila": false})
			return 0
		}
		escriuJSON(stdout, map[string]any{"vigila": true, "origen": t.Origen, "desti": t.Desti})
		return 0

	case "aprova":
		c := afegeixComuns(fl, true)
		sol := fl.String("solicitud", "", "identificador de la sol·licitud")
		dec := fl.String("decisio", "", "aprova, denega o atura_tot")
		_ = fl.String("motiu", "", "motiu opcional (només informatiu)")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *c.bustia == "" || *dec == "" {
			return usErr()
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		if err := n.aprova(ctx, *c.bustia, *sol, *dec); err != nil {
			return falla(err)
		}
		escriuJSON(stdout, map[string]any{"decisio": *dec, "solicitud": *sol})
		return 0

	case "repren":
		c := afegeixComuns(fl, true)
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *c.bustia == "" {
			return usErr()
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		if err := n.repren(ctx, *c.bustia); err != nil {
			return falla(err)
		}
		escriuJSON(stdout, map[string]any{"repres": n.cfg.Node})
		return 0

	case "estat":
		c := afegeixComuns(fl, true)
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *c.bustia == "" {
			return usErr()
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		r, err := n.estat(ctx, *c.bustia)
		if err != nil {
			return falla(err)
		}
		escriuJSON(stdout, r)
		return 0

	case "mcp":
		c := afegeixComuns(fl, false)
		bustiaDir := fl.String("bustia", "", "carpeta de la bústia personal")
		addr := fl.String("addr", "", "adreça loopback per a MCP sobre HTTP (buit = stdio)")
		if fl.Parse(rest) != nil || fl.NArg() != 0 {
			return usErr()
		}
		// v0.06.6: sense --casa, «mcp» fa servir la carpeta de dades per defecte
		// de l'app en cada sistema (i la crea si encara no hi és), perquè un
		// paquet .mcpb de Claude Desktop el pugui engegar sense arguments.
		if *c.casa == "" {
			arrel, err := carpetaDadesApp()
			if err != nil {
				return falla(err)
			}
			d, err := preparaApp(arrel)
			if err != nil {
				return falla(err)
			}
			*c.casa = d.casa
			if *bustiaDir == "" {
				*bustiaDir = d.bustia
			}
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		return n.mcpCmd(ctx, *bustiaDir, *addr, os.Stdin, stdout, stderr)

	case "audita":
		c := afegeixComuns(fl, false)
		repo := fl.String("repo", "", "repositori Git local que s'audita (només lectura)")
		treu := fl.Bool("treu", false, "deixa d'auditar el repositori")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *repo == "" {
			return usErr()
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		res, err := n.auditaCmd(ctx, *repo, *treu)
		if err != nil {
			return falla(err)
		}
		escriuJSON(stdout, res)
		return 0

	case "panell":
		c := afegeixComuns(fl, true)
		addr := fl.String("addr", "127.0.0.1:18790", "adreça loopback")
		if fl.Parse(rest) != nil || fl.NArg() != 0 || *c.casa == "" || *c.bustia == "" {
			return usErr()
		}
		n, ok := c.obre(stderr)
		if !ok {
			return 1
		}
		return n.panell(ctx, *c.bustia, *addr, c.opcions(), stdout, stderr)
	}
	return usErr()
}
