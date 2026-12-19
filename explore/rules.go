package explore

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"strconv"
)

// EngineVersion names the code that interprets Rules. A journal records the
// engine version of its rules: "explore/1" for v1, EngineVersion for v2 and
// v2-control (BUILDER58).
const EngineVersion = "explore/2"

// engineV1 is the engine version that v1 journals record, now and before B3b.
const engineV1 = "explore/1"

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
	Revision    int // 1: each cycle starts at the anchor (CTO18), novelty against anchors and troballes (CTO19); 2: relation saturates at RelSat (CTO21); 3: read or expand (CTO33), Wikis (CTO34), preference by group (CTO35)
	Scale       int // 100: factors, traits and the final division of the score
	Langs       []string
	Properties  []Property
	Hubs        []string // vetoed by identity
	Banned      []string // meta classes: disambiguation, list, category, template
	WikisCap    int      // wikis with an article above which a candidate is a hub; below it Hub grows in proportion (CTO34)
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

	// Preference by relation group (CTO35), in thousandths of PrefMax: what
	// each answer to a troballa adds to the group of its last pas, the bound
	// of every group, and what each group comes back to 0 per Oblit in the
	// first cycle of a new day. Pref = preference·Scale/PrefMax.
	PrefFollow, PrefKeep, PrefNot, PrefMax, PrefOblit int

	WNov, WRel, WStr, WPref, WCont, WRep, WHub Formula
	StepMin, FindMin, NovMin, RelMin           Formula // LlindarPas, LlindarTroballa, NovetatMin, RelacióMin
	StepsMax, BacksMax, Oblit                  Formula // PassosMax, TornadesMax, Oblit

	Balanced, Deepen, Drift [Traits]int // reference DNAs

	// Experiencia is the experience block of rules v2 (09 §2.3). Nil in v1,
	// so the v1 table and its hash do not change.
	Experiencia *Experience `json:",omitempty"`
}

// Experience holds the formulas and constants of the Xen's own experience
// (09 §1.1 and §2.3, CTO12). They are the CTO's: the Builder does not tune them.
type Experience struct {
	Revision int     // 1: sequera counts in runs of Repòs cycles without troballa (CTO26)
	Enabled  bool    // false in v2-control: the same table, no experience
	Cap      Formula // bound of each tendency: 2 + 4·Pla/100
	Rest     Formula // quiet cycles for one step back to 0: 1 + Con/25
	Step     int     // most a tendency moves in one cycle: 1

	UnitNov, UnitRel, UnitStepMin int // w_nov + 3·O, w_rel − 3·O, LlindarPas − 2·T

	RepeatJaccard int // zona repetida: Jaccard of direct classes ≥ 50…
	RepeatWindow  int // …with one of the previous 5 troballes
	FarMargin     int // troballa llunyana: Rel < RelacióMin + 10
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
		Revision: 3,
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
		WikisCap:    250,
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

		PrefFollow: 250,
		PrefKeep:   125,
		PrefNot:    -250,
		PrefMax:    1000,
		PrefOblit:  25,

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
		Oblit:    Formula{0, 4, TraitRetention, true}, // (100 − Con)/25: the preference fades PrefOblit·Oblit per new day (CTO35)

		Balanced: [Traits]int{50, 50, 50, 50, 50, 50, 50, 50, 50},
		Deepen:   [Traits]int{20, 60, 80, 50, 50, 90, 50, 50, 50},
		Drift:    [Traits]int{90, 40, 20, 50, 50, 20, 50, 50, 50},
	}
}

// v2Revision counts the revisions of the v2 tables as a whole: 0 (B3b),
// 1 (sequera by runs, CTO26) and 2 (v1 revision 3 underneath, CTO33–CTO35).
const v2Revision = 2

// v2 is v1 plus the experience block (09 §2.3); control switches it off.
func v2(enabled bool) Rules {
	r := v1()
	r.Version = 2
	r.Experiencia = &Experience{
		Revision:      1,
		Enabled:       enabled,
		Cap:           Formula{2, 4, TraitPlasticity, false},
		Rest:          Formula{1, 4, TraitRetention, false}, // 1 + Con/25
		Step:          1,
		UnitNov:       3,
		UnitRel:       3,
		UnitStepMin:   2,
		RepeatJaccard: 50,
		RepeatWindow:  5,
		FarMargin:     10,
	}
	return r
}

// RulesV1 returns a fresh copy of the v1 rule table.
func RulesV1() Rules { return v1() }

// priorRules maps the hash of each earlier revision of a rule table to its
// version and revision. A journal written with one of them does not replay.
// v1: revision 0 continued cycles from the last node and measured novelty
// against every visited node (fixed by CTO18, CTO19); revision 1 let the raw
// relation weigh without a ceiling (fixed by CTO21); revision 2 read every
// candidate with its incoming links, measured hubs by in-degree and ignored
// feedback (fixed by CTO33–CTO35). v2 and v2-control: revision 0 counted every
// cycle without troballa as a sequera (fixed by CTO26); revision 1 sat on v1
// revision 2 (fixed by CTO33–CTO35).
func priorRules(hash string) (version, revision int, old bool) {
	switch hash {
	case "ad16ba7c05573b7f94dc9b633596eaeda0f3dff52e4cc9d551b175efa3810aa3":
		return 1, 0, true
	case "8f789a8bf96b742fdbe812e23a38dcb28ece3e15b182bfca21272bee80e4aae5":
		return 1, 1, true
	case "72146f9407cbbd75c6e55d88361ba154c94b222b9f2b1d61a8bbdd77635e2cce":
		return 1, 2, true
	case "7ea276c7bbe4c46d97e79258b75f8b5a794da851dc0f2b66294bb63af156d246", // v2
		"fbd678aad54ac6f7b240baa9dce81146a278ab42f82d94fd47176fd1ca3935bd": // v2-control
		return 2, 0, true
	case "194a39e3a8d56f270f768ec9004388870c387e6eee6c0918d6116c144054f489", // v2
		"11f05707b6a77bfa63066a568bb6cd89ca85beb963837e883c286f632eb4f109": // v2-control
		return 2, 1, true
	}
	return 0, 0, false
}

// RulesRevisionError rejects a journal written with an earlier revision of a
// rule table. Callers recognise it with errors.As.
type RulesRevisionError struct{ Version, Revision int }

func (e RulesRevisionError) Error() string {
	now, why := v1().Revision, "CTO33, CTO34, CTO35"
	if e.Version == 2 {
		now, why = v2Revision, "CTO26 on v1 revision 3"
	}
	return "invalid trajectory: rules hash of v" + strconv.Itoa(e.Version) + " revision " + strconv.Itoa(e.Revision) +
		"; this engine replays only v" + strconv.Itoa(e.Version) + " revision " + strconv.Itoa(now) + " (" + why + ") and does not migrate journals"
}

// RulesV2 returns a fresh copy of the v2 rule table: v1 plus experience.
func RulesV2() Rules { return v2(true) }

// RulesV2Control returns v2 with the experience block switched off. It has its
// own hash and is meant for the Lab only (encàrrec 03 §2).
func RulesV2Control() Rules { return v2(false) }

// HashOf is the SHA-256 of the canonical JSON serialisation of a rule table.
func HashOf(r Rules) string {
	raw, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}

// RulesHash is the hash of the v1 table.
func RulesHash() string { return HashOf(v1()) }

// RulesHashV2 and RulesHashV2Control are the hashes of the v2 tables.
func RulesHashV2() string        { return HashOf(v2(true)) }
func RulesHashV2Control() string { return HashOf(v2(false)) }

// RulesByHash is the registry of rule tables: a journal is replayed with the
// table its RulesHash names, whatever the version of the code (09 §3.1). It
// also returns the engine version such a journal records. An unknown hash is
// not found.
func RulesByHash(hash string) (Rules, string, bool) {
	for _, r := range []Rules{v1(), v2(true), v2(false)} {
		if HashOf(r) == hash {
			if r.Experiencia == nil {
				return r, engineV1, true
			}
			return r, EngineVersion, true
		}
	}
	return Rules{}, "", false
}

// DefaultSeed is the seed a runner records when it creates a Xen: the first
// 8 bytes of SHA-256(XenID), big-endian. The domain never derives it itself.
func DefaultSeed(xenID string) uint64 {
	h := sha256.Sum256([]byte(xenID))
	return binary.BigEndian.Uint64(h[:])
}

// derive evaluates a formula for a DNA.
func derive(x Formula, dna []int) int {
	if x.Trait < 0 {
		return x.Base
	}
	v := dna[x.Trait]
	if x.Invert {
		v = Scale - v
	}
	return x.Base + x.Mul*v/Scale
}

// Derive computes the weights and thresholds of a DNA (02 §3.6).
func Derive(dna []int) Params {
	r := v1()
	f := func(x Formula) int { return derive(x, dna) }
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
