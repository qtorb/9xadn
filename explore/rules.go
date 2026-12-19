package explore

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"strconv"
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
	Revision    int // 1: each cycle starts at the anchor (CTO18), novelty against anchors and troballes (CTO19); 2: relation saturates at RelSat (CTO21)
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
	RelSatMul   int      // RelSat = RelSatMul·RelacióMin: relation beyond it adds nothing to the score (CTO21)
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
	RelSat                                     int // RelSatMul·RelMin (CTO21)
	StepsMax, BacksMax, Oblit                  int
}

func v1() Rules {
	return Rules{
		Version:  1,
		Revision: 2,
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
		RelSatMul:   2,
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

// priorRules maps the hash of each earlier revision of the v1 table to its
// revision. A journal written with one of them does not replay: revision 0
// continued cycles from the last node and measured novelty against every
// visited node (fixed by CTO18, CTO19); revision 1 let the raw relation weigh
// without a ceiling (fixed by CTO21).
func priorRules(hash string) (int, bool) {
	switch hash {
	case "ad16ba7c05573b7f94dc9b633596eaeda0f3dff52e4cc9d551b175efa3810aa3":
		return 0, true
	case "8f789a8bf96b742fdbe812e23a38dcb28ece3e15b182bfca21272bee80e4aae5":
		return 1, true
	}
	return 0, false
}

// RulesRevisionError rejects a journal written with an earlier revision of the
// v1 rules. Callers recognise it with errors.As.
type RulesRevisionError struct{ Revision int }

func (e RulesRevisionError) Error() string {
	return "invalid trajectory: rules hash of v1 revision " + strconv.Itoa(e.Revision) +
		"; this engine replays only v1 revision " + strconv.Itoa(v1().Revision) + " (CTO18, CTO19, CTO21) and does not migrate journals"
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
		StepMin: f(r.StepMin), FindMin: f(r.FindMin), NovMin: f(r.NovMin), RelMin: f(r.RelMin), RelSat: r.RelSatMul * f(r.RelMin),
		StepsMax: f(r.StepsMax), BacksMax: f(r.BacksMax), Oblit: f(r.Oblit),
	}
}

// RelEf is the relation that counts in the score: Rel saturates at RelSat
// (CTO21). The raw Rel still decides the troballa condition and the metrics.
func (s Score) RelEf() int { return min(Scale, Scale*s.Rel/max(1, s.RelSat)) }

// Sum recomputes Total: the weighted factors divided by Scale (02 §3.3), with
// the saturated relation (CTO21).
func (s Score) Sum() int {
	return (s.RelEf()*s.WRel + s.Nov*s.WNov + s.Str*s.WStr + s.Pref*s.WPref + s.Cont*s.WCont - s.Rep*s.WRep - s.Hub*s.WHub) / Scale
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
