//go:build !js

package main

// PR 9: la cabina única de l'Empremta. Llegeix, sense modificar res, l'estat
// de la porta MCP (propostes de mcp-porta.json, leases d'intents actius de
// leases.json —mai el token— i la memòria compartida de memoria.json —només
// nombre, claus i autors, mai valors—) i l'auditoria d'agents dels
// repositoris Git locals configurats amb "audita" (adapter/agents, només
// lectura), i ho posa tot a l'estat del panell.
//
//	xen-node audita --casa D --repo DIR [--treu]

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/qtorb/9xadn/adapter/agents"
	"github.com/qtorb/9xadn/perimetre"
)

const (
	fitxerAudita     = "audita.json"
	maxReposAudita   = 10
	maxMemoriaRecent = 5
	maxRecentsMCP    = 5
)

var (
	ErrRepoAudita   = errors.New("xen-node: la carpeta no es un repositori Git local, o conte o es dins de la carpeta privada del node")
	ErrMassaRepos   = errors.New("xen-node: massa repositoris auditats (maxim 10)")
	ErrRepoNoAudita = errors.New("xen-node: aquest repositori no s'audita")
)

// ---- configuració: audita.json ----

type configAudita struct {
	Versio int      `json:"versio"`
	Repos  []string `json:"repos"`
}

func (n *node) carregaAudita() (*configAudita, error) {
	c := &configAudita{Versio: versioNode}
	raw, err := llegeixPrivat(n.casa, fitxerAudita)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if err := descodificaEstricte(raw, c); err != nil || c.Versio != versioNode {
		return nil, ErrFitxerNoSegur
	}
	return c, nil
}

func camiReal(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	if real, err := filepath.EvalSymlinks(a); err == nil {
		return real
	}
	return a
}

// configuraAudita afegeix (o, amb treu, treu) un repositori Git de la llista
// d'auditoria. Torna la llista resultant.
func (n *node) configuraAudita(repo string, treu bool) ([]string, error) {
	deixa, err := n.pany()
	if err != nil {
		return nil, err
	}
	defer deixa()
	c, err := n.carregaAudita()
	if err != nil {
		return nil, err
	}
	repo = strings.TrimSpace(repo)
	if repo == "" || !filepath.IsAbs(repo) {
		return nil, ErrRepoAudita
	}
	if treu {
		// Es pot treure per la ruta donada o per l'arrel desada.
		donada := camiReal(repo)
		arrel, _ := agents.ComprovaRepo(repo)
		nous := []string{}
		tret := false
		for _, r := range c.Repos {
			if r == donada || (arrel != "" && r == arrel) {
				tret = true
				continue
			}
			nous = append(nous, r)
		}
		if !tret {
			return nil, ErrRepoNoAudita
		}
		c.Repos = nous
	} else {
		arrel, err := agents.ComprovaRepo(repo)
		if err != nil {
			return nil, ErrRepoAudita
		}
		casa := camiReal(n.casa)
		// La carpeta privada del node (claus) no pot ser dins del repositori, ni el repositori dins d'ella.
		if dinsCarpeta(casa, arrel) || dinsCarpeta(arrel, casa) || dinsCarpeta(casa, camiReal(repo)) {
			return nil, ErrRepoAudita
		}
		if !slices.Contains(c.Repos, arrel) {
			if len(c.Repos) >= maxReposAudita {
				return nil, ErrMassaRepos
			}
			c.Repos = append(c.Repos, arrel)
		}
		sort.Strings(c.Repos)
	}
	if len(c.Repos) == 0 {
		root, err := os.OpenRoot(n.casa)
		if err != nil {
			return nil, ErrCasaNoValida
		}
		defer root.Close()
		if err := root.Remove(fitxerAudita); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		return []string{}, nil
	}
	if err := desaJSON(n.casa, fitxerAudita, c); err != nil {
		return nil, err
	}
	return c.Repos, nil
}

// ---- vistes ----

type propostaMCPVista struct {
	Solicitud string `json:"solicitud"`
	Agent     string `json:"agent"`
	Accio     string `json:"accio"`
	Recurs    string `json:"recurs,omitempty"`
	Resum     string `json:"resum"`
	Creada    string `json:"creada,omitempty"`
	Estat     string `json:"estat,omitempty"` // recent: aprovada, denegada, caducada, feta
	// v0.03.2: organisme digital de la proposta i evidències declarades.
	OrganismeID string   `json:"organisme_id,omitempty"`
	Evidencies  []string `json:"evidencies,omitempty"`
	// v0.04.4 PR 2: metadades de l'execució proposada (sense continguts sensibles).
	Execucio map[string]any `json:"execucio,omitempty"`
}

type leaseVista struct {
	Recurs   string `json:"recurs"`
	Agent    string `json:"agent"`
	Node     string `json:"node,omitempty"`
	Remot    bool   `json:"remot,omitempty"`
	Proposit string `json:"proposit"`
	Caduca   string `json:"caduca"`
}

type memoriaVista struct {
	Clau        string `json:"clau"`
	Autor       string `json:"autor"`
	NodeOrigen  string `json:"node_origen,omitempty"`
	Actualitzat string `json:"actualitzat"`
}

type mcpVista struct {
	PropostesPendents []propostaMCPVista `json:"propostes_pendents"`
	PropostesRecents  []propostaMCPVista `json:"propostes_recents"`
	Leases            []leaseVista       `json:"leases_actius"`
	MemoriaEntrades   int                `json:"memoria_entrades"`
	MemoriaRecent     []memoriaVista     `json:"memoria_recent"`
}

type repoAuditatVista struct {
	Repo      string             `json:"repo"`
	Branca    string             `json:"branca,omitempty"`
	Error     string             `json:"error,omitempty"`
	Commits   int                `json:"commits"`
	Activitat []agents.Activitat `json:"activitat"`
	Colisions []agents.Colisio   `json:"colisions"`
	Recents   []commitVista      `json:"commits_recents"`
}

type commitVista struct {
	Hash     string   `json:"hash"`
	Quan     string   `json:"quan"`
	Assumpte string   `json:"assumpte"`
	Agents   []string `json:"agents"`
	Fitxers  int      `json:"fitxers"`
}

type auditoriaVista struct {
	Repos     []repoAuditatVista `json:"repos"`
	Colisions int                `json:"colisions"`
}

func amaga(s string) string {
	if perimetre.ConteSecret(s) || perimetre.ClauSensible(s) {
		return "[amagat]"
	}
	return s
}

// vistaMCP llegeix l'estat de la porta MCP. Un fitxer il·legible es mostra
// buit: el panell no deixa de funcionar per això.
func (n *node) vistaMCP(e *perimetre.EstatColonia, d int) *mcpVista {
	p := &portaMCP{n: n}
	v := &mcpVista{PropostesPendents: []propostaMCPVista{}, PropostesRecents: []propostaMCPVista{}, Leases: []leaseVista{}, MemoriaRecent: []memoriaVista{}}
	hiHa := false
	for _, f := range []string{fitxerMCP, fitxerLeases, fitxerMemoria} {
		if _, err := os.Lstat(filepath.Join(n.casa, f)); err == nil {
			hiHa = true
		}
	}
	araStr := ara(n.ara())
	var remots map[string]perimetre.ResumLeaseMCP
	var memColonia map[string]perimetre.MemoriaMCP
	if e != nil {
		remots = perimetre.PodaLeasesMCP(e.LeasesMCP, araStr)
		memColonia = perimetre.FiltraMemoriaMCP(e.MemoriaMCP)
	}
	for _, rl := range remots {
		if rl.Node != n.cfg.Node {
			hiHa = true
			break
		}
	}
	if len(memColonia) > 0 {
		hiHa = true
	}
	if !hiHa {
		return nil
	}
	leasesByRec := map[string]leaseVista{}
	for _, k := range slices.Sorted(maps.Keys(remots)) {
		x := remots[k]
		if x.Node == n.cfg.Node {
			continue
		}
		leasesByRec[x.Recurs] = leaseVista{Recurs: amaga(x.Recurs), Agent: x.Agent, Node: x.Node, Remot: true, Proposit: amaga(x.Proposit), Caduca: x.Caduca}
	}
	if ls, err := p.carregaLeases(); err == nil {
		for _, k := range slices.Sorted(maps.Keys(ls.Leases)) {
			x := ls.Leases[k]
			leasesByRec[x.Recurs] = leaseVista{Recurs: amaga(x.Recurs), Agent: x.Agent, Node: n.cfg.Node, Remot: false, Proposit: amaga(x.Proposit), Caduca: x.Caduca}
		}
	}
	for _, k := range slices.Sorted(maps.Keys(leasesByRec)) {
		v.Leases = append(v.Leases, leasesByRec[k])
	}
	localsMem := map[string]perimetre.MemoriaMCP{}
	if m, err := p.carregaMemoria(); err == nil {
		for k, x := range m.Entrades {
			orig := x.NodeOrigen
			if orig == "" {
				orig = n.cfg.Node
			}
			localsMem[k] = perimetre.MemoriaMCP{Clau: x.Clau, Valor: x.Valor, Autor: x.Autor, NodeOrigen: orig, Actualitzat: x.Actualitzat, Versio: x.Versio, SHA256: x.SHA256}
		}
	}
	fusionadaMem := perimetre.FusionaMemoriaMCP(localsMem, memColonia)
	v.MemoriaEntrades = len(fusionadaMem)
	ents := make([]perimetre.MemoriaMCP, 0, len(fusionadaMem))
	for _, x := range fusionadaMem {
		ents = append(ents, x)
	}
	sort.Slice(ents, func(i, j int) bool {
		if c := perimetre.ComparaInstantsRFC3339(ents[i].Actualitzat, ents[j].Actualitzat); c != 0 {
			return c > 0
		}
		return ents[i].Clau < ents[j].Clau
	})
	for _, x := range ents[:min(len(ents), maxMemoriaRecent)] {
		v.MemoriaRecent = append(v.MemoriaRecent, memoriaVista{Clau: amaga(x.Clau), Autor: x.Autor, NodeOrigen: x.NodeOrigen, Actualitzat: x.Actualitzat})
	}
	if f, err := p.carregaPropostes(); err == nil {
		totes := []propostaMCP{}
		for _, x := range f.Propostes {
			totes = append(totes, x)
		}
		sort.Slice(totes, func(i, j int) bool {
			if totes[i].Creada != totes[j].Creada {
				return totes[i].Creada > totes[j].Creada
			}
			return totes[i].Solicitud < totes[j].Solicitud
		})
		for _, x := range totes {
			pv := propostaMCPVista{Solicitud: x.Solicitud, Agent: x.Agent, Accio: amaga(x.Accio), Recurs: amaga(x.Recurs), Resum: amaga(x.Resum), Creada: x.Creada, OrganismeID: x.OrganismeID, Evidencies: evidenciesVisibles(x.Evidencies), Execucio: n.vistaExecucioPanell(x.Solicitud)}
			s, ok := e.Pendents[x.Solicitud]
			switch {
			case ok && !s.Consumida && !s.Denegada && !s.Aprovada && d <= s.CaducitatDia:
				v.PropostesPendents = append(v.PropostesPendents, pv)
			case len(v.PropostesRecents) < maxRecentsMCP:
				switch {
				case !ok:
					pv.Estat = "tancada"
				case s.Denegada:
					pv.Estat = "denegada"
				case s.Consumida:
					pv.Estat = "feta"
				case s.Aprovada:
					pv.Estat = "aprovada"
				default:
					pv.Estat = "caducada"
				}
				v.PropostesRecents = append(v.PropostesRecents, pv)
			}
		}
		// Les pendents, la més antiga primer (ordre de decisió).
		slices.Reverse(v.PropostesPendents)
	}
	return v
}

func propostesPerID(v *mcpVista) map[string]*propostaMCPVista {
	m := map[string]*propostaMCPVista{}
	if v == nil {
		return m
	}
	for i := range v.PropostesPendents {
		m[v.PropostesPendents[i].Solicitud] = &v.PropostesPendents[i]
	}
	for i := range v.PropostesRecents {
		if _, ok := m[v.PropostesRecents[i].Solicitud]; !ok {
			m[v.PropostesRecents[i].Solicitud] = &v.PropostesRecents[i]
		}
	}
	return m
}

// vistaAuditoria audita els repositoris configurats, creuant les col·lisions
// amb els leases actius de la porta MCP.
func (n *node) vistaAuditoria(ctx context.Context, mcp *mcpVista) *auditoriaVista {
	c, err := n.carregaAudita()
	if err != nil {
		return &auditoriaVista{Repos: []repoAuditatVista{{Error: "no s'ha pogut llegir la configuració de l'auditoria"}}}
	}
	if len(c.Repos) == 0 {
		return nil
	}
	var leases []agents.Lease
	if mcp != nil {
		for _, l := range mcp.Leases {
			leases = append(leases, agents.Lease{Recurs: l.Recurs, Agent: l.Agent})
		}
	}
	v := &auditoriaVista{Repos: []repoAuditatVista{}}
	for _, r := range c.Repos {
		rv := repoAuditatVista{Repo: r, Activitat: []agents.Activitat{}, Colisions: []agents.Colisio{}, Recents: []commitVista{}}
		inf, err := agents.Audita(ctx, r, n.ara(), leases)
		if err != nil {
			rv.Error = "no s'ha pogut llegir el repositori"
			v.Repos = append(v.Repos, rv)
			continue
		}
		rv.Branca = inf.Branca
		rv.Commits = len(inf.Commits)
		rv.Activitat = inf.Activitat
		rv.Colisions = inf.Colisions
		for _, cm := range inf.Commits[:min(len(inf.Commits), 10)] {
			rv.Recents = append(rv.Recents, commitVista{Hash: cm.Hash, Quan: cm.Quan, Assumpte: cm.Assumpte, Agents: cm.Agents, Fitxers: len(cm.Fitxers)})
		}
		v.Colisions += len(inf.Colisions)
		v.Repos = append(v.Repos, rv)
	}
	return v
}

// auditaCmd executa xen-node audita.
func (n *node) auditaCmd(ctx context.Context, repo string, treu bool) (any, error) {
	repos, err := n.configuraAudita(repo, treu)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"audita": len(repos) > 0, "repos": repos}
	if !treu {
		mcp := n.vistaMCP(&perimetre.EstatColonia{}, dia(n.ara()))
		if a := n.vistaAuditoria(ctx, mcp); a != nil {
			out["auditoria"] = a
		}
	}
	return out, nil
}
