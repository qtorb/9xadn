// Package explore is the deterministic core of open exploration (Trajectory v1).
//
// The package has no I/O, no clock, no network and no AI. Everything external
// (graph data, time, persistence) enters through the Source port or through
// explicit parameters such as day and cycle. The journal (Events) is the truth:
// State is always rebuilt from it.
package explore

// Trajectory is the v1 contract: an append-only journal of one Xen's exploration.
type Trajectory struct {
	Version int      // 1
	XenID   string   // UUID v4, the same as Life.ID; also seeds the tie-break
	DNA     []int    // 9 integers 0–100, copied from the Life when the trajectory starts
	Engine  Engine   // engine and rules that wrote the journal
	Anchors []Anchor // curiosities; an anchor applies from the event with its Seq onwards
	Events  []Event  // append only, never rewritten
}

// Engine identifies the code and rules that produced the journal.
type Engine struct {
	Version   string   // EngineVersion
	RulesHash string   // RulesHash() of the rule table in force
	Langs     []string // preferred languages for labels, descriptions and articles
}

// Anchor is a curiosity resolved to an entity, with who resolved it.
type Anchor struct {
	Seq  int    // first event seq the anchor applies to
	Text string // literal curiosity, at most 200 characters
	QID  string
	By   string // person | curator | engine
}

// Event kinds.
const (
	KindStep     = "pas"
	KindFinding  = "troballa"
	KindBack     = "torna"
	KindNothing  = "sense_troballa"
	KindFailure  = "font_fallida"
	KindFeedback = "feedback"
	KindPause    = "pausa"
	KindResume   = "represa"
)

// Reasons for a cycle that ends with sense_troballa.
const (
	ReasonSteps      = "passos"          // the step limit of the cycle was reached
	ReasonBudget     = "pressupost"      // the Source call budget ran out
	ReasonNoCands    = "sense_candidats" // no candidate passed and there is nowhere to go back to
	ReasonFindingHit = "condicio_troballa"
)

// Event is one journal entry. Fields that do not apply to a kind stay empty.
type Event struct {
	Seq    int
	Day    int // virtual or real day supplied by the runner; the core never reads a clock
	Cycle  int // 0 for events outside a cycle (feedback, pausa, represa)
	Kind   string
	From   string   `json:",omitempty"` // QID
	To     string   `json:",omitempty"` // QID
	Via    string   `json:",omitempty"` // PID of the whitelisted property used by a pas
	Dir    int8     `json:",omitempty"` // +1 outgoing statement, -1 incoming
	Score  *Score   `json:",omitempty"` // breakdown of the winner (pas, troballa) or best unchosen (sense_troballa)
	Cands  int      `json:",omitempty"` // candidates that passed the gate
	Ties   int      `json:",omitempty"` // candidates sharing the winning total
	Path   []int    `json:",omitempty"` // troballa: seqs of the pas events from the anchor to the finding
	Obs    []string `json:",omitempty"` // hashes of the observations that took part, sorted
	Reason string   `json:",omitempty"` // rule that closed the cycle (sense_troballa, troballa)
	Answer string   `json:",omitempty"` // feedback answer
	Ref    int      `json:",omitempty"` // feedback: seq of the troballa it answers
	Err    string   `json:",omitempty"` // font_fallida: error reported by the Source
}

// Score is the integer breakdown of one candidate. Raw factors are 0–Scale and
// Total = Rel·WRel + Nov·WNov + Str·WStr + Pref·WPref − Rep·WRep − Hub·WHub.
type Score struct {
	Rel, Nov, Str, Pref, Rep, Hub       int
	WRel, WNov, WStr, WPref, WRep, WHub int
	Total                               int
}

// Sum recomputes Total from the factors and weights.
func (s Score) Sum() int {
	return s.Rel*s.WRel + s.Nov*s.WNov + s.Str*s.WStr + s.Pref*s.WPref - s.Rep*s.WRep - s.Hub*s.WHub
}

// Edge is one whitelisted-or-not statement as delivered by a Source.
type Edge struct {
	P   string // PID
	Q   string // target QID
	Dir int8   // +1 outgoing, -1 incoming
}

// Observation is what a Source returns for one entity. It is inert data.
type Observation struct {
	QID       string
	Rev       string            // source revision read
	Day       int               // day the source read it (0 for fixtures)
	Label     map[string]string // lang → label
	Desc      map[string]string // lang → description
	Classes   []string          // direct P31/P279
	Edges     []Edge
	InDegree  int
	Sitelinks map[string]string // "cawiki" → article title
}

// PathStep is one node of the current path in State.
type PathStep struct {
	QID string
	Via string // property used to arrive (empty for the anchor)
	Seq int    // seq of the pas that arrived (0 for the anchor)
}

// State is derived from the journal and never stored.
type State struct {
	Anchor    Anchor     // anchor in force for the next event
	Path      []PathStep // current path, Path[0] is the anchor
	Visited   map[string]bool
	Dead      map[string]bool // nodes left with torna: never candidates again
	Findings  []int           // seqs of troballa events
	LastDay   int
	LastCycle int
	Next      int // seq of the next event
}
