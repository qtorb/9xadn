package explore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// EngineVersion names the code that interprets Rules.
const EngineVersion = "explore/1"

// DNA trait indexes, in the order the PWA already uses (app.tsx).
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
	Weight int    // strength 0–Scale
}

// Weight derives one score weight from the DNA: Base + v/Div, where v is the
// trait value (or Scale − value when Invert). Trait −1 means a fixed weight.
type Weight struct {
	Base, Trait, Div int
	Invert           bool
}

// Rules is the versioned rule table. Every number the engine uses lives here.
type Rules struct {
	Version    int
	Scale      int      // upper bound of every raw factor and DNA trait
	Langs      []string // default language order
	Properties []Property
	Hubs       []string // classes vetoed as steps by identity
	Banned     []string // meta classes: disambiguation, list, category, template
	MaxDegree  int      // in-degree above which a candidate is a hub
	MaxSteps   int      // pas + torna per cycle
	MaxBudget  int      // hard cap on Source calls per cycle
	MaxFound   int      // troballes per cycle
	StepMin    int      // minimum Total to take a pas
	FindDist   int      // minimum path depth for a troballa
	FindNov    int      // minimum novelty for a troballa
	FindRel    Weight   // minimum relation for a troballa, from prudence
	RelUnit    int      // relation per class shared with the anchor
	NovPenalty int      // novelty lost per class already seen on this cycle's path
	NovVisited int      // novelty of a node already visited in the trajectory
	RepUnit    int      // repetition per earlier use of the same property on the path
	WRel       Weight
	WNov       Weight
	WStr       Weight
	WPref      Weight
	WRep       Weight
	WHub       Weight
	ErrMax     int         // bytes kept from a Source error
	Deepen     [Traits]int // E3 predisposition «Aprofundir»
	Drift      [Traits]int // E3 predisposition «Desviar-se»
}

var v1 = Rules{
	Version: 1,
	Scale:   100,
	Langs:   []string{"ca", "es", "en"},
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
	Banned:     []string{"Q4167410", "Q13406463", "Q4167836", "Q11266439"},
	MaxDegree:  30,
	MaxSteps:   12,
	MaxBudget:  200,
	MaxFound:   1,
	StepMin:    300,
	FindDist:   2,
	FindNov:    40,
	FindRel:    Weight{Base: 30, Trait: TraitPrudence, Div: 5},
	RelUnit:    34, // BUILDER9, provisional: calibrated on the synthetic fixture only
	NovPenalty: 30, // BUILDER9, provisional
	NovVisited: 0,
	RepUnit:    25,
	WRel:       Weight{Base: 1, Trait: TraitSpecialization, Div: 10},
	WNov:       Weight{Base: 1, Trait: TraitCuriosity, Div: 10},
	WStr:       Weight{Base: 3, Trait: -1, Div: 1},
	WPref:      Weight{Base: 2, Trait: -1, Div: 1},
	WRep:       Weight{Base: 1, Trait: TraitPersistence, Div: 20, Invert: true},
	WHub:       Weight{Base: 1, Trait: TraitPrudence, Div: 10},
	ErrMax:     200,
	Deepen:     [Traits]int{20, 50, 50, 50, 50, 90, 50, 50, 50},
	Drift:      [Traits]int{90, 50, 50, 50, 50, 20, 50, 50, 50},
}

// RulesV1 returns a copy of the v1 rule table.
func RulesV1() Rules {
	r := v1
	r.Langs = append([]string(nil), v1.Langs...)
	r.Properties = append([]Property(nil), v1.Properties...)
	r.Hubs = append([]string(nil), v1.Hubs...)
	r.Banned = append([]string(nil), v1.Banned...)
	return r
}

var rulesHash = func() string {
	raw, err := json.Marshal(v1)
	if err != nil {
		panic(err)
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}()

// RulesHash is the SHA-256 of the canonical JSON serialisation of the v1 table.
func RulesHash() string { return rulesHash }

func (w Weight) of(dna []int, scale int) int {
	if w.Trait < 0 {
		return w.Base
	}
	v := dna[w.Trait]
	if w.Invert {
		v = scale - v
	}
	return w.Base + v/w.Div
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
