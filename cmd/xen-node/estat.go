//go:build !js

package main

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/brot"
	"github.com/qtorb/9xadn/perimetre"
)

func (n *node) verificaSignatura(raw, pub []byte) bool { return ninex.Verify(raw, pub) == nil }

type nodeVista struct {
	ID      string   `json:"id"`
	Classe  string   `json:"classe"`
	Organs  []string `json:"organs,omitempty"`
	Local   bool     `json:"local"`
	X25519  string   `json:"x25519_publica,omitempty"`
	Ed25519 string   `json:"ed25519_publica,omitempty"`
}

type brotVista struct {
	ID          string                  `json:"id"`
	Estat       brot.EstatBrot          `json:"estat"`
	PareID      string                  `json:"pare_id"`
	Profunditat int                     `json:"profunditat"`
	Origen      string                  `json:"node_origen"`
	Desti       string                  `json:"node_desti"`
	Proposit    string                  `json:"proposit"`
	CreatDia    int                     `json:"creat_dia"`
	CaducaDia   int                     `json:"caduca_dia"`
	TTLDies     int                     `json:"ttl_dies"`
	Organs      []brot.Organ            `json:"organs_requerits,omitempty"`
	Direccio    string                  `json:"direccio"`
	Motiu       string                  `json:"motiu,omitempty"`
	Solicitud   string                  `json:"solicitud,omitempty"`
	Coneixement []perimetre.NodeConegut `json:"coneixement,omitempty"`
	Intents     int                     `json:"intents"`
}

type pendentVista struct {
	ID        string               `json:"id"`
	Fitxers   *propostaVista       `json:"fitxers,omitempty"`
	MCP       *propostaMCPVista    `json:"mcp,omitempty"`
	CucID     string               `json:"cuc_id"`
	Tipus     perimetre.TipusAccio `json:"tipus"`
	DestiID   string               `json:"desti_id"`
	CreatDia  int                  `json:"creat_dia"`
	CaducaDia int                  `json:"caducitat_dia"`
	Aprovada  bool                 `json:"aprovada"`
}

// resum is what estat and the panel show. It never contains private keys.
type resum struct {
	Node          string          `json:"node"`
	Versio        string          `json:"versio,omitempty"`
	Propietari    string          `json:"propietari"`
	Dia           int             `json:"dia"`
	Aturat        bool            `json:"aturat"`
	Cadena        string          `json:"cadena"`
	Entrades      int             `json:"entrades_registre"`
	Nodes         []nodeVista     `json:"nodes"`
	Brots         []brotVista     `json:"brots"`
	PerEstat      map[string]int  `json:"brots_per_estat"`
	Pendents      []pendentVista  `json:"aprovacions_pendents"`
	DarrerPols    string          `json:"darrer_pols,omitempty"`
	Notificador   bool            `json:"notificador_remot"`
	Fitxers       *fitxersVista   `json:"fitxers,omitempty"`
	MCP           *mcpVista       `json:"mcp,omitempty"`
	Auditoria     *auditoriaVista `json:"auditoria,omitempty"`
	ConnexioMCP   *connexioMCP    `json:"connexio_mcp,omitempty"`
	CarpetaCopies string          `json:"carpeta_copies,omitempty"`
	Executable    string          `json:"executable,omitempty"`
}

// connexioMCP prepara les dades per connectar assistents d'IA.
func (n *node) connexioMCP(dirBustia string) *connexioMCP {
	exe, err := os.Executable()
	if err != nil {
		exe = "xen-node"
	}
	if pref := executableMCPPreferit(); pref != "" {
		exe = pref
	}
	casa, _ := filepath.Abs(n.casa)
	b, _ := filepath.Abs(dirBustia)
	return &connexioMCP{Executable: exe, Casa: casa, Bustia: b, Arguments: []string{"mcp", "--casa", casa, "--bustia", b}, Sistema: runtime.GOOS}
}

func (n *node) estat(ctx context.Context, dirBustia string) (resum, error) {
	deixa, err := n.pany()
	if err != nil {
		return resum{}, err
	}
	defer deixa()
	b, e, err := n.obreBustia(ctx, dirBustia)
	if err != nil {
		return resum{}, err
	}
	defer b.Tanca()
	l, err := n.carregaLocal()
	if err != nil {
		return resum{}, err
	}
	d := dia(n.ara())
	r := resum{Node: n.cfg.Node, Versio: versioApp, Propietari: n.cfg.Propietari, Dia: d, Aturat: e.Perimetre.Aturat,
		Entrades: len(e.Registre), PerEstat: map[string]int{}, DarrerPols: l.DarrerPols, Notificador: n.avis != nil,
		Nodes: []nodeVista{}, Brots: []brotVista{}, Pendents: []pendentVista{}}
	r.Cadena = "verificada"
	if perimetre.VerificaCadena(e.Registre) != nil {
		r.Cadena = "alterada"
	}
	r.Nodes = append(r.Nodes, nodeVista{ID: n.cfg.Node, Classe: n.cfg.Classe, Organs: n.cfg.Organs, Local: true, X25519: n.cfg.X25519, Ed25519: n.cfg.Ed25519})
	for _, id := range slices.Sorted(maps.Keys(n.cfg.Parells)) {
		p := n.cfg.Parells[id]
		r.Nodes = append(r.Nodes, nodeVista{ID: id, Classe: p.Classe, X25519: p.X25519, Ed25519: p.Ed25519})
	}
	for _, id := range slices.Sorted(maps.Keys(l.Brots)) {
		bl := l.Brots[id]
		m := bl.Brot.Manifest
		dir := "enviat"
		if bl.Rebut {
			dir = "rebut"
		}
		ttl := max(m.CaducaDia-d, 0)
		if m.Estat.Terminal() {
			ttl = 0
		}
		r.Brots = append(r.Brots, brotVista{ID: m.ID, Estat: m.Estat, PareID: m.PareID, Profunditat: m.Profunditat, Origen: m.NodeOrigen,
			Desti: m.NodeDesti, Proposit: m.Proposit, CreatDia: m.CreatDia, CaducaDia: m.CaducaDia, TTLDies: ttl, Organs: m.OrgansRequerits,
			Direccio: dir, Motiu: bl.Motiu, Solicitud: bl.Solicitud, Coneixement: bl.Coneixement, Intents: len(bl.Intents)})
		r.PerEstat[string(m.Estat)]++
	}
	t, err := n.carregaFitxers()
	if err != nil {
		return resum{}, err
	}
	r.Fitxers = vistaFitxers(t, e, l, n.cfg.Node, d)
	r.MCP = n.vistaMCP(e, d)
	r.Auditoria = n.vistaAuditoria(ctx, r.MCP)
	r.ConnexioMCP = n.connexioMCP(dirBustia)
	if exe, err := os.Executable(); err == nil {
		r.Executable = exe
	}
	propostesMCP := propostesPerID(r.MCP)
	for _, id := range slices.Sorted(maps.Keys(e.Pendents)) {
		s := e.Pendents[id]
		if s.Consumida || s.Denegada || d > s.CaducitatDia {
			continue
		}
		pv := pendentVista{ID: s.ID, MCP: propostesMCP[s.ID], CucID: s.CucID, Tipus: s.Tipus, DestiID: s.DestiID, CreatDia: s.CreatDia, CaducaDia: s.CaducitatDia, Aprovada: s.Aprovada}
		if r.Fitxers != nil && r.Fitxers.Proposta != nil && r.Fitxers.Proposta.Solicitud == s.ID {
			pv.Fitxers = r.Fitxers.Proposta
		}
		r.Pendents = append(r.Pendents, pv)
	}
	return r, nil
}
