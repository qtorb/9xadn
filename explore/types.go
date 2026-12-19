// Package explore is the domain of open exploration (Trajectory v1).
//
// It has no I/O, no clock, no network and no AI. It never calls a port: it says
// what it needs (Need) and decides with what it is given (Step). The use case
// that talks to the Graph port lives in package app. The journal (Events) plus
// the observations it references are the truth: State is always rebuilt.
package explore

// Trajectory is the v1 contract: an append-only journal of one Xen's exploration.
type Trajectory struct {
	Version int      // 1
	XenID   string   // UUID v4, the same as Life.ID
	DNA     []int    // 9 integers 0–100, copied from the Life when the trajectory starts
	Seed    uint64   // tie-break seed, a recorded fact (default: DefaultSeed(XenID))
	Engine  Engine   // engine and rules that wrote the journal
	Anchors []Anchor // curiosities; may be empty until the first one (BUILDER22)
	Events  []Event  // append only, never rewritten
}

// Engine identifies the code and rules that produced the journal.
type Engine struct {
	Version   string   // EngineVersion
	RulesHash string   // RulesHash() of the rule table in force
	Langs     []string // accepted languages for labels, descriptions and articles
}

// Anchor is a curiosity resolved to an entity, with who resolved it.
type Anchor struct {
	Seq  int    // the anchor applies from the first cycle that opens at or after this seq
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

// Reason recorded on a sense_troballa (why the cycle closed) or a troballa.
const (
	ReasonSteps      = "passos"          // PassosMax reached
	ReasonBacks      = "tornades"        // TornadesMax reached and nothing passes
	ReasonBudget     = "pressupost"      // the request budget ran out
	ReasonNoCands    = "sense_candidats" // nothing passes and there is nowhere to go back to
	ReasonFindingHit = "condicio_troballa"
)

// Event is one journal entry. Fields that do not apply to a kind stay empty.
type Event struct {
	Seq    int
	Day    int // supplied by the caller; the domain never reads a clock
	Cycle  int // 0 for events outside a cycle (feedback, pausa, represa)
	Kind   string
	Budget int      `json:",omitempty"` // first event of a cycle: the request budget of the cycle (BUILDER19)
	From   string   `json:",omitempty"` // QID
	To     string   `json:",omitempty"` // QID
	Via    string   `json:",omitempty"` // PID of the whitelisted property used by a pas
	Dir    int8     `json:",omitempty"` // +1 statement of From, −1 statement of To pointing at From
	Score  *Score   `json:",omitempty"` // winner (pas, troballa) or best unchosen (sense_troballa)
	Cands  int      `json:",omitempty"` // candidates that passed the gate
	Ties   int      `json:",omitempty"` // candidates sharing the winning total
	Path   []int    `json:",omitempty"` // troballa: seqs of the pas events from the anchor
	Obs    []string `json:",omitempty"` // hashes of the observations delivered for this decision, sorted
	Req    []int    `json:",omitempty"` // requests declared by each Graph call whose observations are in Obs, in order (BUILDER19)
	Reason string   `json:",omitempty"`
	Answer string   `json:",omitempty"` // feedback answer
	Ref    int      `json:",omitempty"` // feedback: seq of the troballa it answers
	Err    string   `json:",omitempty"` // font_fallida: error reported through the port
}

// Score is the integer breakdown of one candidate (02 §3.3).
// Total = (Rel·WRel + Nov·WNov + Str·WStr + Pref·WPref + Cont·WCont − Rep·WRep − Hub·WHub) / 100.
type Score struct {
	Rel, Nov, Str, Pref, Cont, Rep, Hub        int
	WRel, WNov, WStr, WPref, WCont, WRep, WHub int
	RelSat                                     int // relation at which Rel stops adding (CTO21): the score uses RelEf
	Total                                      int
}

// Edge is one outgoing statement of an observed entity.
type Edge struct {
	P string // PID
	Q string // target QID
}

// Observation is what the Graph port returns for one entity. It is inert data,
// stored apart from the journal and addressed by ObsHash.
type Observation struct {
	QID       string
	Rev       string            // source revision read
	Day       int               // day the source read it (0 for fixtures)
	Label     map[string]string // lang → label, accepted languages only
	Desc      map[string]string // lang → description, accepted languages only
	Classes   []string          // direct P31/P279
	Edges     []Edge            // outgoing statements
	In        []string          // QIDs that point here, sorted, at most EntrantsMax
	InDegree  int               // total incoming statements
	Sitelinks map[string]string // "cawiki" → title, accepted languages only
}

// Store holds observations by hash.
type Store map[string]Observation

// PathStep is one node of the current path. Path[0] is the anchor.
type PathStep struct {
	QID string
	Via string // property used to arrive (empty for the anchor)
	Seq int    // seq of the pas that arrived (0 for the anchor)
}

// Decision is what Step returns: nothing while it needs observations, or the
// events to append. Done means the cycle is closed.
type Decision struct {
	Events []Event
	Done   bool
	Err    error // internal inconsistency; never a source problem
}

// State is derived from the journal and the observations; it is never stored.
type State struct {
	XenID     string
	DNA       []int
	Seed      uint64
	Langs     []string
	Anchor    Anchor
	Path      []PathStep
	Visited   map[string]bool
	Dead      map[string]bool        // nodes left with torna: never candidates again
	Known     map[string]Observation // QID → observation referenced by the journal
	Findings  []int
	LastDay   int
	LastCycle int
	Next      int  // seq of the next event
	Complete  bool // Known was rebuilt from a store; required to continue
	Paused    bool // between a pausa and its represa no cycle opens (BUILDER23)
	CycleDay  int  // day of the last cycle (0 before the first)

	// Cycle in progress.
	Open                     bool
	Day, Cycle, Steps, Backs int
	Budget, Used             int      // request budget of the cycle and requests recorded so far
	Pending                  []string // hashes delivered and not yet attached to an event
	PendingReq               []int    // cost of each call delivered and not yet attached
	Unchosen                 map[string]Score
	Stepped                  map[string]bool

	anchors    []Anchor
	nextAnchor int
	found      []string // QIDs of the troballes, in order: with the anchors, the base of novelty (CTO19)
	fresh      bool     // the open cycle has no event yet
}
