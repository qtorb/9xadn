package explore

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
)

// EngineVersion names the code that interprets Rules.
const EngineVersion = "explore/1"

// Scale bounds every factor and trait; the score total is divided by it.
const Scale = 100

// DNA trait indexes, in the Life v1 order (02 §3.6).
const (
	TraitCuriosity = iota
	TraitPrudence
	TraitPersistence
	TraitPlasticity
	TraitSocial
	TraitSpecialization
	TraitRetention
	TraitEfficiency
	TraitAutonomy
	Traits
)

// Property is one whitelisted relation: only these become steps.
type Property struct {
	PID    string
	Group  string // relation type
	Phrase string // how the step is explained
	Weight int    // strength 0–100
}

// Formula derives a value from the DNA: Base + Mul·trait/100 (integer division).
// Invert uses 100 − trait. Trait −1 is a constant (Base).
type Formula struct {
	Base, Mul, Trait int
	Invert           bool
}

// Rules is the versioned rule table (02 §3.6). Every number the engine uses lives here.
type Rules struct {
	Version     int
	Revision    int // 1: each cycle starts at the anchor (CTO18) and novelty is measured against anchors and troballes (CTO19)
	Scale       int // 100: factors, traits and the final division of the score
	Langs       []string
	Properties  []Property
	Hubs        []string // vetoed by identity
	Banned      []string // meta classes: disambiguation, list, category, template
	CapGrau     int      // in-degree above which a candidate is a hub
	DistMin     int      // minimum path depth of a troballa
	EntrantsMax int      // incoming links kept per observation
	RepUnit     int      // repetition per matching step
	RepWindow   int      // last steps looked at for repetition
	MaxFound    int      // troballes per cycle
	MaxBudget   int      // hard cap of requests per cycle
	BatchMax    int      // QIDs per Graph.Observe call
	CallMax     int      // most requests one Observe call may declare
	ErrMax      int      // bytes kept from a port error

	WNov, WRel, WStr, WPref, WCont, WRep, WHub Formula
	StepMin, FindMin, NovMin, RelMin           Formula // LlindarPas, LlindarTroballa, NovetatMin, RelacióMin
	StepsMax, BacksMax, Oblit                  Formula // PassosMax, TornadesMax, Oblit

	Balanced, Deepen, Drift [Traits]int // reference DNAs
}

// Params are the values derived from one DNA.
type Params struct {
	WNov, WRel, WStr, WPref, WCont, WRep, WHub int
	StepMin, FindMin, NovMin, RelMin           int
	StepsMax, BacksMax, Oblit                  int
}

func v1() Rules {
	return Rules{
		Version:  1,
		Revision: 1,
		Scale:    Scale,
		Langs:    []string{"ca", "es", "en"},
		Properties: []Property{
			{"P31", "taxonomia", "és un tipus de", 40},
			{"P279", "taxonomia", "és un tipus de", 40},
			{"P361", "composicio", "forma part de", 70},
			{"P527", "composicio", "forma part de", 70},
			{"P828", "causa", "hi porta / ve de", 90},
			{"P1542", "causa", "hi porta / ve de", 90},
			{"P737", "influencia", "va influir en", 85},
			{"P135", "influencia", "va influir en", 60},
			{"P366", "us", "es fa servir per a", 80},
			{"P2283", "us", "es fa servir per a", 80},
			{"P61", "persones_obres", "ho va fer", 75},
			{"P800", "persones_obres", "ho va fer", 75},
			{"P170", "persones_obres", "ho va fer", 75},
			{"P101", "persones_obres", "ho va fer", 60},
			{"P138", "nom", "porta el nom de", 65},
			{"P921", "tema", "tracta de", 70},
			{"P1269", "tema", "tracta de", 60},
		},
		// Human, country, city, year, gender, generic academic discipline.
		Hubs: []string{"Q5", "Q6256", "Q515", "Q577", "Q48264", "Q11862829"},
		// Disambiguation page, list article, category, template.
		Banned:      []string{"Q4167410", "Q13406463", "Q4167836", "Q11266439"},
		CapGrau:     5000,
		DistMin:     2,
		EntrantsMax: 20,
		RepUnit:     25,
		RepWindow:   4,
		MaxFound:    1,
		MaxBudget:   200,
		BatchMax:    50,
		CallMax:     2,
		ErrMax:      200,

		WNov:  Formula{20, 60, TraitCuriosity, false},
		WRel:  Formula{20, 60, TraitSpecialization, false},
		WStr:  Formula{30, 0, -1, false},
		WPref: Formula{10, 40, TraitPlasticity, false},
		WCont: Formula{0, 30, TraitPersistence, false},
		WRep:  Formula{10, 30, TraitCuriosity, false},
		WHub:  Formula{10, 50, TraitPrudence, false},

		StepMin: Formula{10, 20, TraitPrudence, false},
		FindMin: Formula{40, 30, TraitPrudence, false},
		NovMin:  Formula{50, 0, -1, false},
		RelMin:  Formula{5, 25, TraitSpecialization, false},

		StepsMax: Formula{8, 4, TraitEfficiency, false},
		BacksMax: Formula{1, 2, TraitAutonomy, false}, // 1 + Aut/50
		Oblit:    Formula{0, 4, TraitRetention, true}, // (100 − Con)/25 per day; unused until feedback scores

		Balanced: [Traits]int{50, 50, 50, 50, 50, 50, 50, 50, 50},
		Deepen:   [Traits]int{20, 60, 80, 50, 50, 90, 50, 50, 50},
		Drift:    [Traits]int{90, 40, 20, 50, 50, 20, 50, 50, 50},
	}
}

// RulesV1 returns a fresh copy of the v1 rule table.
func RulesV1() Rules { return v1() }

// rulesHashR0 is the hash of the v1 table before revision 1 (encàrrec 05). A
// journal written with it does not replay: its cycles continued from the last
// node and its novelty counted every visited node.
const rulesHashR0 = "ad16ba7c05573b7f94dc9b633596eaeda0f3dff52e4cc9d551b175efa3810aa3"

// RulesRevision0Error rejects a journal written with the v1 rules before
// revision 1. Callers recognise it with errors.As.
type RulesRevision0Error struct{}

func (RulesRevision0Error) Error() string {
	return "invalid trajectory: rules hash ad16ba7c… is v1 revision 0 (cycles continued from the last node, novelty against every visited node); this engine replays only v1 revision 1 (CTO18, CTO19) and does not migrate journals"
}

// RulesHash is the SHA-256 of the canonical JSON serialisation of the v1 table.
func RulesHash() string {
	raw, err := json.Marshal(v1())
	if err != nil {
		panic(err)
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}

// DefaultSeed is the seed a runner records when it creates a Xen: the first
// 8 bytes of SHA-256(XenID), big-endian. The domain never derives it itself.
func DefaultSeed(xenID string) uint64 {
	h := sha256.Sum256([]byte(xenID))
	return binary.BigEndian.Uint64(h[:])
}

// Derive computes the weights and thresholds of a DNA (02 §3.6).
func Derive(dna []int) Params {
	r := v1()
	f := func(x Formula) int {
		if x.Trait < 0 {
			return x.Base
		}
		v := dna[x.Trait]
		if x.Invert {
			v = r.Scale - v
		}
		return x.Base + x.Mul*v/r.Scale
	}
	return Params{
		WNov: f(r.WNov), WRel: f(r.WRel), WStr: f(r.WStr), WPref: f(r.WPref), WCont: f(r.WCont), WRep: f(r.WRep), WHub: f(r.WHub),
		StepMin: f(r.StepMin), FindMin: f(r.FindMin), NovMin: f(r.NovMin), RelMin: f(r.RelMin),
		StepsMax: f(r.StepsMax), BacksMax: f(r.BacksMax), Oblit: f(r.Oblit),
	}
}

// Sum recomputes Total: the weighted factors divided by Scale (02 §3.3).
func (s Score) Sum() int {
	return (s.Rel*s.WRel + s.Nov*s.WNov + s.Str*s.WStr + s.Pref*s.WPref + s.Cont*s.WCont - s.Rep*s.WRep - s.Hub*s.WHub) / Scale
}

func (r Rules) property(pid string) (Property, bool) {
	for _, p := range r.Properties {
		if p.PID == pid {
			return p, true
		}
	}
	return Property{}, false
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
