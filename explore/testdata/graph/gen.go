//go:build ignore

// gen writes synthetic-v1.json: a hand-designed SYNTHETIC graph for explore tests.
// No real data. Node QIDs are fictitious (Q900000+). The only real QIDs are
// referenced, never served: hub classes (Q5, Q6256) and Wikimedia meta classes
// (disambiguation Q4167410, list Q13406463), so that the v1 rules can veto them.
//
//	go run explore/testdata/graph/gen.go > explore/testdata/graph/synthetic-v1.json
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/qtorb/9xadn/source/fixture"
)

const perRegion = 80

var props = []string{"P361", "P527", "P828", "P1542", "P737", "P366", "P2283", "P800", "P170", "P101", "P138", "P921", "P1269", "P135", "P61"}

func q(n int) string { return fmt.Sprintf("Q%d", n) }

// Regions 1..3 (A, B, C), zone 4 (Z, no articles).
func entity(region, i int) string   { return q(900000 + region*1000 + i) }
func regionClass(region int) string { return q(900000 + region) }
func subClass(region, k int) string { return q(900000 + region*10 + k) }

const (
	crossClass = "Q900090" // shared by some nodes of every region
	zoneClass  = "Q900091"
	disamb     = "Q905001"
	list       = "Q905002"
	unlabeled  = "Q905003"
	bigHub     = "Q905004"
	noArticle  = "Q905005"
)

func node(id, ca, en, desc string) fixture.Node {
	n := fixture.Node{QID: id, Rev: "1", Label: map[string]string{}, Desc: map[string]string{}}
	if ca != "" {
		n.Label["ca"], n.Label["en"] = ca, en
	}
	if desc != "" {
		n.Desc["ca"] = desc
	}
	return n
}

func main() {
	var nodes []fixture.Node
	names := map[int]string{1: "A", 2: "B", 3: "C"}
	// Classes: very high in-degree, like real classes.
	for r := 1; r <= 3; r++ {
		c := node(regionClass(r), "Classe sintètica "+names[r], "Synthetic class "+names[r], "Classe fictícia de prova")
		c.ExtraInDegree = 5000
		nodes = append(nodes, c)
		for k := 1; k <= 4; k++ {
			s := node(subClass(r, k), fmt.Sprintf("Subclasse sintètica %s%d", names[r], k), fmt.Sprintf("Synthetic subclass %s%d", names[r], k), "Subclasse fictícia de prova")
			s.Classes = []string{regionClass(r)}
			s.Edges = []fixture.Out{{"P279", regionClass(r)}}
			s.ExtraInDegree = 500
			nodes = append(nodes, s)
		}
	}
	for _, c := range []fixture.Node{
		node(crossClass, "Classe sintètica compartida", "Shared synthetic class", "Classe fictícia comuna a les tres regions"),
		node(zoneClass, "Classe sintètica Z", "Synthetic class Z", "Classe fictícia de la zona sense troballes"),
	} {
		c.ExtraInDegree = 500
		nodes = append(nodes, c)
	}
	// Regions A, B, C.
	for r := 1; r <= 3; r++ {
		for i := 1; i <= perRegion; i++ {
			n := node(entity(r, i), fmt.Sprintf("Entitat sintètica %s%d", names[r], i), fmt.Sprintf("Synthetic entity %s%d", names[r], i),
				fmt.Sprintf("Node fictici de prova de la regió %s", names[r]))
			n.Classes = []string{subClass(r, 1+i%4), regionClass(r)}
			if i%5 == 0 {
				n.Classes = append(n.Classes, crossClass)
			}
			if i%9 != 0 {
				n.Sitelinks = map[string]string{"cawiki": n.Label["ca"], "enwiki": n.Label["en"]}
			}
			n.Edges = []fixture.Out{{"P31", n.Classes[0]}, {"P31", n.Classes[1]}, {props[i%len(props)], entity(r, i%perRegion+1)}}
			if j := (i*7)%perRegion + 1; j != i && j != i%perRegion+1 {
				n.Edges = append(n.Edges, fixture.Out{props[(i+3)%len(props)], entity(r, j)})
			}
			if i%4 == 0 { // bridge to another region, alternating direction
				other := r%3 + 1
				if i%8 == 0 {
					other = (r+1)%3 + 1
				}
				n.Edges = append(n.Edges, fixture.Out{"P921", entity(other, i)})
			}
			if i%13 == 0 { // excluded property and hub classes
				n.Edges = append(n.Edges, fixture.Out{"P17", "Q6256"}, fixture.Out{"P138", "Q5"})
			}
			if i%20 == 5 {
				n.Edges = append(n.Edges, fixture.Out{"P361", disamb})
			}
			if i%20 == 15 {
				n.Edges = append(n.Edges, fixture.Out{"P527", list})
			}
			if i%25 == 7 {
				n.Edges = append(n.Edges, fixture.Out{"P366", unlabeled})
			}
			if i%16 == 3 {
				n.Edges = append(n.Edges, fixture.Out{"P101", bigHub})
			}
			if r == 1 && i == 3 { // explicit short cycle A1 → A2 → A3 → A1
				n.Edges = append(n.Edges, fixture.Out{"P361", entity(1, 1)})
			}
			if r == 1 && i == 2 {
				n.Edges = append(n.Edges, fixture.Out{"P737", noArticle})
			}
			nodes = append(nodes, n)
		}
	}
	// Zone Z: labelled, described, no article anywhere, closed except vetoed nodes.
	for i := 1; i <= 20; i++ {
		n := node(entity(4, i), fmt.Sprintf("Entitat sintètica Z%d", i), fmt.Sprintf("Synthetic entity Z%d", i), "Node fictici sense article")
		n.Classes = []string{zoneClass}
		n.Edges = []fixture.Out{{"P31", zoneClass}, {props[i%len(props)], entity(4, i%20+1)}}
		if j := (i*3)%20 + 1; j != i && j != i%20+1 {
			n.Edges = append(n.Edges, fixture.Out{props[(i+5)%len(props)], entity(4, j)})
		}
		if i%4 == 0 {
			n.Edges = append(n.Edges, fixture.Out{"P138", "Q5"}, fixture.Out{"P361", disamb})
		}
		nodes = append(nodes, n)
	}
	// Special nodes.
	d := node(disamb, "Desambiguació sintètica", "Synthetic disambiguation", "Pàgina de desambiguació fictícia")
	d.Classes = []string{"Q4167410"}
	l := node(list, "Llista sintètica", "Synthetic list", "Article de llista fictici")
	l.Classes = []string{"Q13406463"}
	u := node(unlabeled, "", "", "")
	u.Label = map[string]string{"de": "Synthetische Entität ohne Etikett"}
	u.Classes = []string{subClass(1, 1), regionClass(1)}
	h := node(bigHub, "Hub sintètic", "Synthetic hub", "Node fictici amb grau d'entrada artificial")
	h.Classes = []string{regionClass(1)}
	h.Sitelinks = map[string]string{"cawiki": "Hub sintètic"}
	h.ExtraInDegree = 900
	na := node(noArticle, "Entitat sintètica sense article", "Synthetic entity without article", "Node fictici sense article a cap llengua")
	na.Classes = []string{subClass(1, 2), regionClass(1)}
	na.Edges = []fixture.Out{{"P366", entity(1, 40)}}
	nodes = append(nodes, d, l, u, h, na)

	f := fixture.File{Version: 1, Synthetic: true,
		Note:  "Graf SINTÈTIC fet a mà per a proves de explore. Cap dada real; QID ficticis Q900000+. Regions A, B, C, zona Z sense articles, hubs, desambiguació, llista, cicle, node sense etiqueta i node sense article.",
		Nodes: nodes}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	if err := enc.Encode(f); err != nil {
		panic(err)
	}
}
