//go:build ignore

// gen-v2 writes synthetic-v2.json, the SYNTHETIC validation world of encàrrec
// 05 (CTO20, doc 16 §4). No real data. Node QIDs are fictitious and outside the
// v1 range: Q920000–Q969999. The only real QIDs are referenced, never served:
// hub classes and Wikimedia meta classes, so that the v1 rules veto them.
//
//	go run explore/testdata/graph/gen-v2.go > explore/testdata/graph/synthetic-v2.json
//	go run explore/testdata/graph/gen-v2.go -v3 > explore/testdata/graph/synthetic-v3.json
//
// -v3 is the validation world of encàrrec 06 (CTO23): the same recipe with
// seed 20261220. The v2 world, already looked at, is development data.
//
//	go run explore/testdata/graph/gen-v2.go -v4 > explore/testdata/graph/synthetic-v4.json
//
// -v4 is the validation world of encàrrec 07 (CTO25): the same recipe with
// seed 20261223, Albert's decision instead of the 20261221 of doc 18, which
// the twins worlds of B3b already use. The v3 becomes development data.
//
//	go run explore/testdata/graph/gen-v2.go -twins > explore/testdata/graph/twins-v2.json
//	go run explore/testdata/graph/gen-v2.go -twins -erm > explore/testdata/graph/twins-v2-erm.json
//
// -twins writes the worlds of the twins test of B3b (encàrrec 03, 09 §5; doc 16
// §5.1), fixed before any engine run on them: the same recipe with seed
// 20261221, and region A made an island R. No statement leaves A for B, C or
// Z, and none of B or C enters A: a draw that would cross is kept inside its
// own region (A) or sent to the other region (B ↔ C), A's links into Z are
// dropped, and A's generic entities take generic classes of their own
// (Q920951–Q920970) instead of the shared ones, so that not even a class joins
// R to the rest; the random draws are the same as without the island. With
// -erm, R is barren: A's entities have no description and no article, so none
// can be a troballa. B, C and Z, where S (anchor Q940001) lies, are byte for
// byte the same in both files. Without -twins the output is unchanged.
//
//	go run explore/testdata/graph/gen-v2.go -twins3 > explore/testdata/graph/twins-v3.json
//	go run explore/testdata/graph/gen-v2.go -twins3 -erm > explore/testdata/graph/twins-v3-erm.json
//
// -twins3 writes the twins validation worlds of encàrrec 08 (CTO28): the same
// recipe as -twins with seed 20261222. twins-v2 becomes development data.
//
// Recipe (doc 16 §4, fixed before any engine result on this world):
//   - deterministic, PCG seeded with 20261219;
//   - three regions (A, B, C), each with Subs ≥ 12 specific subclasses, links
//     between regions, and a zone Z without articles;
//   - the v1 trap types: hubs, lists, disambiguations, nodes without article,
//     nodes without label, and the zone without articles;
//   - capacity (C-a … C-d) is checked by lab/graph TestCapacityV2, which runs
//     the random baseline only, never the engine.
//
// Node kinds in a region (the size knobs below are the only thing tuned, and
// only against C-a … C-d; the attempts are logged in docs/builder/05_correccio_lab.md):
//   - head: entity 1, the region's main topic: {sub 1, region class}, description, article;
//   - gem: {sub k, region class}, description, article; GemsPerSub per subclass;
//   - topic: {sub k, region class}, description, no article;
//   - generic: one of the shared generic classes, description, article;
//   - trap: list, disambiguation, no label or artificial hub.
package main

import (
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"

	"github.com/qtorb/9xadn/adapter/fixture"
	"github.com/qtorb/9xadn/explore"
)

// Size knobs (CTO20 §4.6).
const (
	Seed       = 20261219 // v2; -v3 uses SeedV3
	SeedV3     = 20261220
	SeedV4     = 20261223
	SeedTwins  = 20261221 // -twins and -twins -erm
	SeedTwins3 = 20261222 // -twins3 and -twins3 -erm (CTO28)
	Regions    = 3
	PerRegion  = 600 // entities per region
	Subs       = 12  // specific subclasses per region
	GemsPerSub = 2   // gems per subclass
	TopicPct   = 30  // % of the remaining entities that are topic nodes without article
	TrapPct    = 12  // % of the remaining entities that are gate traps
	OutEdges   = 3   // whitelisted outgoing edges per entity
	CrossPct   = 4   // % of edges that go to another region
	Generics   = 20  // shared generic classes
	ZoneSize   = 60
)

var props = []string{"P361", "P527", "P828", "P1542", "P737", "P366", "P2283", "P800", "P170", "P101", "P138", "P921", "P1269", "P135", "P61"}

func q(n int) string { return "Q" + strconv.Itoa(n) }

func qnum(s string) int { v, _ := strconv.Atoi(s[1:]); return v }

func regionClass(r int) string  { return q(920000 + r) }
func subClass(r, k int) string  { return q(920000 + r*100 + k) }
func genericClass(g int) string { return q(920900 + g) }
func islandClass(g int) string  { return q(920950 + g) }           // -twins: A's own generic classes
func entity(r, i int) string    { return q(920000 + r*10000 + i) } // A: Q930001…, B: Q940001…, C: Q950001…, Z (r = 4): Q960001…
func names(r int) string        { return string(rune('A' + r - 1)) }
func zoneClass() string         { return q(920990) }
func disambClass() string       { return "Q4167410" }
func listClass() string         { return "Q13406463" }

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

func (n *node) article() {
	n.Sitelinks = map[string]string{"cawiki": n.Label["ca"], "enwiki": n.Label["en"]}
}

func main() {
	v3 := flag.Bool("v3", false, "write the v3 world (CTO23): seed 20261220")
	v4 := flag.Bool("v4", false, "write the v4 world (CTO25): seed 20261223")
	twins := flag.Bool("twins", false, "write the twins world (B3b): seed 20261221, region A an island R")
	twins3 := flag.Bool("twins3", false, "write the twins v3 world (CTO28): -twins with seed 20261222")
	erm := flag.Bool("erm", false, "with -twins or -twins3: region R barren")
	flag.Parse()
	if *twins && *twins3 {
		fmt.Fprintln(os.Stderr, "gen-v2: -twins and -twins3 exclude each other")
		os.Exit(2)
	}
	tv := "v2"
	if *twins3 {
		*twins, tv = true, "v3"
	}
	if *erm && !*twins || *twins && (*v3 || *v4) || *v3 && *v4 {
		fmt.Fprintln(os.Stderr, "gen-v2: -erm needs -twins, and -v3, -v4 and -twins exclude each other")
		os.Exit(2)
	}
	seed, note := uint64(Seed), "Graf SINTÈTIC v2 de validació (encàrrec 05, CTO20), generat amb gen-v2.go i la llavor 20261219. "
	switch {
	case *v3:
		seed, note = SeedV3, "Graf SINTÈTIC v3 de validació (encàrrec 06, CTO23), generat amb gen-v2.go -v3 i la llavor 20261220. "
	case *erm && tv == "v3":
		seed, note = SeedTwins3, "Graf SINTÈTIC dels bessons v3 de validació, món erm (encàrrec 08, CTO28), generat amb gen-v2.go -twins3 -erm i la llavor 20261222: la regió A és una illa R sense descripcions ni articles. "
	case *twins && tv == "v3":
		seed, note = SeedTwins3, "Graf SINTÈTIC dels bessons v3 de validació, món normal (encàrrec 08, CTO28), generat amb gen-v2.go -twins3 i la llavor 20261222: la regió A és una illa R. "
	case *erm:
		seed, note = SeedTwins, "Graf SINTÈTIC dels bessons, món erm (B3b, encàrrec 03), generat amb gen-v2.go -twins -erm i la llavor 20261221: la regió A és una illa R sense descripcions ni articles. "
	case *twins:
		seed, note = SeedTwins, "Graf SINTÈTIC dels bessons, món normal (B3b, encàrrec 03), generat amb gen-v2.go -twins i la llavor 20261221: la regió A és una illa R. "
	case *v4:
		seed, note = SeedV4, "Graf SINTÈTIC v4 de validació (encàrrec 07, CTO25), generat amb gen-v2.go -v4 i la llavor 20261223. "
	}
	rng := rand.New(rand.NewPCG(seed, 0))
	var nodes []*node
	class := func(id, ca, en string) {
		c := newNode(id, ca, en, "Classe fictícia de prova")
		c.extra = 6000 // like real classes: hubs, never steps
		nodes = append(nodes, c)
	}
	for r := 1; r <= Regions; r++ {
		class(regionClass(r), "Classe sintètica v2 "+names(r), "Synthetic v2 class "+names(r))
		for k := 1; k <= Subs; k++ {
			class(subClass(r, k), fmt.Sprintf("Subclasse sintètica v2 %s%d", names(r), k), fmt.Sprintf("Synthetic v2 subclass %s%d", names(r), k))
			nodes[len(nodes)-1].Classes = []string{regionClass(r)}
			nodes[len(nodes)-1].to("P279", regionClass(r))
		}
	}
	for g := 1; g <= Generics; g++ {
		class(genericClass(g), fmt.Sprintf("Classe sintètica v2 genèrica %d", g), fmt.Sprintf("Synthetic v2 generic class %d", g))
	}
	class(zoneClass(), "Classe sintètica v2 Z", "Synthetic v2 class Z")
	if *twins {
		for g := 1; g <= Generics; g++ {
			class(islandClass(g), fmt.Sprintf("Classe sintètica v2 genèrica de l'illa R %d", g), fmt.Sprintf("Synthetic v2 generic class of island R %d", g))
		}
	}

	for r := 1; r <= Regions; r++ {
		// Kinds: entity 1 is the head; gems and the rest are placed at shuffled indexes.
		kind := make([]string, PerRegion+1)
		sub := make([]int, PerRegion+1)
		idx := rng.Perm(PerRegion - 1)
		for j := range idx {
			idx[j] += 2
		}
		kind[1], sub[1] = "head", 1
		p := 0
		for k := 1; k <= Subs; k++ {
			for g := 0; g < GemsPerSub; g++ {
				kind[idx[p]], sub[idx[p]] = "gem", k
				p++
			}
		}
		rest := idx[p:]
		for j, i := range rest {
			switch {
			case j < len(rest)*TrapPct/100:
				kind[i] = "trap"
			case j < len(rest)*(TrapPct+TopicPct)/100:
				kind[i], sub[i] = "topic", 1+rng.IntN(Subs)
			default:
				kind[i] = "generic"
			}
		}
		traps := 0
		for i := 1; i <= PerRegion; i++ {
			id := entity(r, i)
			ca, en := fmt.Sprintf("Entitat sintètica v2 %s%d", names(r), i), fmt.Sprintf("Synthetic v2 entity %s%d", names(r), i)
			n := newNode(id, ca, en, fmt.Sprintf("Node fictici de prova de la regió %s (v2)", names(r)))
			switch kind[i] {
			case "head", "gem":
				n.Classes = []string{subClass(r, sub[i]), regionClass(r)}
				n.article()
			case "topic":
				n.Classes = []string{subClass(r, sub[i]), regionClass(r)}
			case "generic":
				n.Classes = []string{genericClass(1 + rng.IntN(Generics))}
				if *twins && r == 1 {
					n.Classes[0] = islandClass(qnum(n.Classes[0]) - 920900)
				}
				n.article()
			case "trap":
				switch traps % 4 {
				case 0:
					n.Classes = []string{listClass()}
					n.article()
				case 1:
					n.Classes = []string{disambClass()}
					n.article()
				case 2:
					n.Label = map[string]string{"de": "Synthetische Entität ohne Etikett v2"}
					n.Classes = []string{subClass(r, 1+rng.IntN(Subs)), regionClass(r)}
				case 3:
					n.Classes = []string{subClass(r, 1+rng.IntN(Subs)), regionClass(r)}
					n.article()
					n.extra = 7000 // artificial hub
				}
				traps++
			}
			for _, c := range n.Classes {
				n.to("P31", c)
			}
			for e := 0; e < OutEdges; e++ {
				tr, ti := r, 1+rng.IntN(PerRegion)
				if rng.IntN(100) < CrossPct {
					tr = 1 + (r+rng.IntN(Regions-1))%Regions
				}
				switch { // the island R: A stays in A, B and C do not enter A
				case *twins && r == 1:
					tr = 1
				case *twins && tr == 1:
					tr = 5 - r // B ↔ C
				}
				if tr == r && ti == i {
					continue
				}
				n.to(props[rng.IntN(len(props))], entity(tr, ti))
			}
			if i%50 == 0 { // into the zone without articles
				if z := entity(4, 1+rng.IntN(ZoneSize)); !*twins || r != 1 {
					n.to("P921", z)
				}
			}
			if *erm && r == 1 { // barren R: no description, no article
				n.Desc, n.Sitelinks = map[string]string{}, nil
			}
			if i%37 == 0 { // excluded property and vetoed hub classes, referenced only
				n.to("P17", "Q6256")
				n.to("P138", "Q5")
			}
			nodes = append(nodes, n)
		}
	}
	// Zone Z: labelled, described, no article anywhere.
	for i := 1; i <= ZoneSize; i++ {
		n := newNode(entity(4, i), fmt.Sprintf("Entitat sintètica v2 Z%d", i), fmt.Sprintf("Synthetic v2 entity Z%d", i), "Node fictici sense article (v2)")
		n.Classes = []string{zoneClass()}
		n.to("P31", zoneClass())
		for e := 0; e < 2; e++ {
			if j := 1 + rng.IntN(ZoneSize); j != i {
				n.to(props[rng.IntN(len(props))], entity(4, j))
			}
		}
		nodes = append(nodes, n)
	}

	// Incoming links: whitelisted statements only, sorted by number and capped
	// at EntrantsMax; InDegree is the total (as gen.go).
	rules := explore.RulesV1()
	white := func(p string) bool {
		return slices.ContainsFunc(rules.Properties, func(x explore.Property) bool { return x.PID == p })
	}
	byQID := map[string]*node{}
	for _, n := range nodes {
		byQID[n.QID] = n
	}
	for _, n := range nodes {
		n.Edges = slices.CompactFunc(n.Edges, func(a, b fixture.Link) bool { return a == b })
		for _, e := range n.Edges {
			if t, ok := byQID[e.Q]; ok && white(e.P) {
				t.In = append(t.In, fixture.Link{P: e.P, Q: n.QID})
			}
		}
	}
	num := func(s string) int { v, _ := strconv.Atoi(s[1:]); return v }
	var out []fixture.Node
	for _, n := range nodes {
		slices.SortFunc(n.In, func(a, b fixture.Link) int {
			return cmp.Or(cmp.Compare(num(a.Q), num(b.Q)), cmp.Compare(num(a.P), num(b.P)))
		})
		n.In = slices.CompactFunc(n.In, func(a, b fixture.Link) bool { return a.Q == b.Q })
		n.InDegree = len(n.In) + n.extra
		n.In = n.In[:min(len(n.In), rules.EntrantsMax)]
		out = append(out, n.Node)
	}
	f := fixture.File{Version: 1, Synthetic: true,
		Note: note + "Cap dada real; QID ficticis Q920000–Q969999. " +
			"Regions A, B, C amb 12 subclasses cadascuna, enllaços entre regions, zona Z sense articles, hubs, llistes, desambiguacions, nodes sense etiqueta i sense article.",
		Nodes: out}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	if err := enc.Encode(f); err != nil {
		panic(err)
	}
}
