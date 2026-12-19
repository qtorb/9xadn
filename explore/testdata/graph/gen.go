//go:build ignore

// gen writes synthetic-v1.json: a hand-designed SYNTHETIC graph for explore tests.
// No real data. Node QIDs are fictitious (Q900000+). The only real QIDs are
// referenced, never served: hub classes (Q5, Q6256) and Wikimedia meta classes
// (disambiguation Q4167410, list Q13406463), so that the v1 rules can veto them.
//
//	go run explore/testdata/graph/gen.go > explore/testdata/graph/synthetic-v1.json
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

const perRegion = 80

var props = []string{"P361", "P527", "P828", "P1542", "P737", "P366", "P2283", "P800", "P170", "P101", "P138", "P921", "P1269", "P135", "P61"}

func q(n int) string { return fmt.Sprintf("Q%d", n) }

// Regions 1..3 (A, B, C), zone 4 (Z, no articles).
func entity(region, i int) string   { return q(900000 + region*1000 + i) }
func regionClass(region int) string { return q(900000 + region) }
func subClass(region, k int) string { return q(900000 + region*10 + k) }
func tie(i int) string              { return q(905010 + i) }

const (
	crossClass = "Q900090" // shared by some nodes of every region
	zoneClass  = "Q900091"
	disamb     = "Q905001"
	list       = "Q905002"
	unlabeled  = "Q905003"
	bigHub     = "Q905004"
	noArticle  = "Q905005"
)

type node struct {
	fixture.Node
	extra int // simulated incoming statements from outside the fixture
}

func newNode(id, ca, en, desc string) *node {
	n := &node{Node: fixture.Node{QID: id, Rev: "1", Label: map[string]string{}, Desc: map[string]string{}}}
	if ca != "" {
		n.Label["ca"], n.Label["en"] = ca, en
	}
	if desc != "" {
		n.Desc["ca"] = desc
	}
	return n
}

func (n *node) to(p, target string) { n.Edges = append(n.Edges, fixture.Link{P: p, Q: target}) }

func main() {
	var nodes []*node
	names := map[int]string{1: "A", 2: "B", 3: "C"}
	// Classes: very high in-degree, like real classes, so they are hubs.
	for r := 1; r <= 3; r++ {
		c := newNode(regionClass(r), "Classe sintètica "+names[r], "Synthetic class "+names[r], "Classe fictícia de prova")
		c.extra = 6000
		nodes = append(nodes, c)
		for k := 1; k <= 4; k++ {
			s := newNode(subClass(r, k), fmt.Sprintf("Subclasse sintètica %s%d", names[r], k), fmt.Sprintf("Synthetic subclass %s%d", names[r], k), "Subclasse fictícia de prova")
			s.Classes = []string{regionClass(r)}
			s.to("P279", regionClass(r))
			s.extra = 6000
			nodes = append(nodes, s)
		}
	}
	for _, c := range []*node{
		newNode(crossClass, "Classe sintètica compartida", "Shared synthetic class", "Classe fictícia comuna a les tres regions"),
		newNode(zoneClass, "Classe sintètica Z", "Synthetic class Z", "Classe fictícia de la zona sense troballes"),
	} {
		c.extra = 6000
		nodes = append(nodes, c)
	}
	// Regions A, B, C.
	for r := 1; r <= 3; r++ {
		for i := 1; i <= perRegion; i++ {
			n := newNode(entity(r, i), fmt.Sprintf("Entitat sintètica %s%d", names[r], i), fmt.Sprintf("Synthetic entity %s%d", names[r], i),
				fmt.Sprintf("Node fictici de prova de la regió %s", names[r]))
			n.Classes = []string{subClass(r, 1+i%4), regionClass(r)}
			if i%5 == 0 {
				n.Classes = append(n.Classes, crossClass)
			}
			if i%9 != 0 {
				n.Sitelinks = map[string]string{"cawiki": n.Label["ca"], "enwiki": n.Label["en"]}
			}
			if i%11 == 0 { // languages outside Engine.Langs: the adapter must drop them
				n.Label["fr"] = fmt.Sprintf("Entité synthétique %s%d", names[r], i)
				n.Sitelinks["frwiki"] = n.Label["fr"]
			}
			n.to("P31", n.Classes[0])
			n.to("P31", n.Classes[1])
			n.to(props[i%len(props)], entity(r, i%perRegion+1))
			if j := (i*7)%perRegion + 1; j != i && j != i%perRegion+1 {
				n.to(props[(i+3)%len(props)], entity(r, j))
			}
			if i%4 == 0 { // bridge to another region, alternating direction
				other := r%3 + 1
				if i%8 == 0 {
					other = (r+1)%3 + 1
				}
				n.to("P921", entity(other, i))
			}
			if i%13 == 0 { // excluded property and hub classes
				n.to("P17", "Q6256")
				n.to("P138", "Q5")
			}
			if i%20 == 5 {
				n.to("P361", disamb)
			}
			if i%20 == 15 {
				n.to("P527", list)
			}
			if i%25 == 7 {
				n.to("P366", unlabeled)
			}
			if i%16 == 3 {
				n.to("P101", bigHub)
			}
			if r == 1 && i == 3 { // explicit short cycle A1 → A2 → A3 → A1
				n.to("P361", entity(1, 1))
			}
			if r == 1 && i == 2 {
				n.to("P737", noArticle)
			}
			if r == 1 && i == 1 { // four symmetric neighbours: exact ties for the seed
				for k := 1; k <= 4; k++ {
					n.to("P828", tie(k))
				}
			}
			nodes = append(nodes, n)
		}
	}
	for k := 1; k <= 4; k++ {
		n := newNode(tie(k), fmt.Sprintf("Entitat sintètica simètrica T%d", k), fmt.Sprintf("Synthetic symmetric entity T%d", k), "Node fictici per provocar empats")
		n.Classes = []string{subClass(1, 3), regionClass(1)}
		n.Sitelinks = map[string]string{"cawiki": n.Label["ca"]}
		n.to("P361", entity(1, 20+k*10))
		nodes = append(nodes, n)
	}
	// Zone Z: labelled, described, no article anywhere, closed except vetoed nodes.
	for i := 1; i <= 20; i++ {
		n := newNode(entity(4, i), fmt.Sprintf("Entitat sintètica Z%d", i), fmt.Sprintf("Synthetic entity Z%d", i), "Node fictici sense article")
		n.Classes = []string{zoneClass}
		n.to("P31", zoneClass)
		n.to(props[i%len(props)], entity(4, i%20+1))
		if j := (i*3)%20 + 1; j != i && j != i%20+1 {
			n.to(props[(i+5)%len(props)], entity(4, j))
		}
		if i%4 == 0 {
			n.to("P138", "Q5")
			n.to("P361", disamb)
		}
		nodes = append(nodes, n)
	}
	// Special nodes.
	d := newNode(disamb, "Desambiguació sintètica", "Synthetic disambiguation", "Pàgina de desambiguació fictícia")
	d.Classes = []string{"Q4167410"}
	l := newNode(list, "Llista sintètica", "Synthetic list", "Article de llista fictici")
	l.Classes = []string{"Q13406463"}
	u := newNode(unlabeled, "", "", "")
	u.Label = map[string]string{"de": "Synthetische Entität ohne Etikett"}
	u.Classes = []string{subClass(1, 1), regionClass(1)}
	h := newNode(bigHub, "Hub sintètic", "Synthetic hub", "Node fictici amb grau d'entrada artificial")
	h.Classes = []string{regionClass(1)}
	h.Sitelinks = map[string]string{"cawiki": "Hub sintètic"}
	h.extra = 9000
	na := newNode(noArticle, "Entitat sintètica sense article", "Synthetic entity without article", "Node fictici sense article a cap llengua")
	na.Classes = []string{subClass(1, 2), regionClass(1)}
	na.to("P366", entity(1, 40))
	nodes = append(nodes, d, l, u, h, na)

	// Incoming links: whitelisted statements only, like a haswbstatement search,
	// sorted by number and capped at EntrantsMax; InDegree is the total.
	r := explore.RulesV1()
	white := func(p string) bool {
		return slices.ContainsFunc(r.Properties, func(x explore.Property) bool { return x.PID == p })
	}
	byQID := map[string]*node{}
	for _, n := range nodes {
		byQID[n.QID] = n
	}
	for _, n := range nodes {
		for _, e := range n.Edges {
			if t, ok := byQID[e.Q]; ok && white(e.P) {
				t.In = append(t.In, fixture.Link{P: e.P, Q: n.QID})
			}
		}
	}
	// One stale incoming link (A14): B33 is listed as pointing to A10 but declares nothing.
	byQID[entity(1, 10)].In = append(byQID[entity(1, 10)].In, fixture.Link{P: "P361", Q: entity(2, 33), Stale: true})
	num := func(s string) int { v, _ := strconv.Atoi(s[1:]); return v }
	var out []fixture.Node
	for _, n := range nodes {
		slices.SortFunc(n.In, func(a, b fixture.Link) int {
			return cmp.Or(cmp.Compare(num(a.Q), num(b.Q)), cmp.Compare(num(a.P), num(b.P)))
		})
		n.In = slices.CompactFunc(n.In, func(a, b fixture.Link) bool { return a.Q == b.Q })
		n.InDegree = len(n.In) + n.extra
		n.In = n.In[:min(len(n.In), r.EntrantsMax)]
		out = append(out, n.Node)
	}
	f := fixture.File{Version: 1, Synthetic: true,
		Note: "Graf SINTÈTIC fet a mà per a proves de explore. Cap dada real; QID ficticis Q900000+. Regions A, B, C, zona Z sense articles, hubs, " +
			"desambiguació, llista, cicle, node sense etiqueta, node sense article, quatre nodes simètrics per a empats i un entrant obsolet.",
		Nodes: out}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	if err := enc.Encode(f); err != nil {
		panic(err)
	}
}
