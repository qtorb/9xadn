// Package explore is the domain of open exploration (Trajectory v1).
//
// It has no I/O, no clock, no network and no AI. It never calls a port: it says
// what it needs (Need) and decides with what it is given (Step). The use case
// that talks to the Graph port lives in package app. The journal (Events) plus
// the observations it references are the truth: State is always rebuilt.
package explore

import "slices"

// Trajectory is the v1 contract: an append-only journal of one Xen's exploration.
type Trajectory struct {
	Version int      // 1
	XenID   string   // UUID v4, the same as Life.ID
	Birth   string   // BirthLab or BirthLife: how the Xen was born (CTO39); header, never changes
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
	KindAdjust   = "ajust"              // rules v2: a tendency moved when a cycle closed (09 §3.1)
	KindRestore  = "restaura"           // rules v2: the person restores the tendencies of a closed cycle (09 §4)
	KindActivate = "activa_experiencia" // v2-control → v2: the person turns the experience on (CTO29)
)

// Axes and signals of an ajust (09 §1.1 and §2.2).
const (
	AxisOpenness = "obertura"
	AxisTenacity = "tenacitat"

	SignalDrought  = "sequera"
	SignalRepeated = "zona_repetida"
	SignalFar      = "troballa_llunyana"
	SignalDeadEnd  = "atzucac"
	SignalRest     = "repos"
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
	Ref    int      `json:",omitempty"` // feedback: seq of the troballa it answers; ajust: seq of the signal; restaura: cycle (0 = zero)
	Err    string   `json:",omitempty"` // font_fallida: error reported through the port
	Axis   string   `json:",omitempty"` // ajust: obertura | tenacitat
	Delta  int      `json:",omitempty"` // ajust: −1 | +1
	Signal string   `json:",omitempty"` // ajust: sequera | zona_repetida | troballa_llunyana | atzucac | repos
	Value  int      `json:",omitempty"` // ajust: the tendency after the change
	Rules  string   `json:",omitempty"` // activa_experiencia: hash of the rules it switches to (CTO29)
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
	In        []string          // QIDs that point here, sorted, at most EntrantsMax; expanded only
	InDegree  int               // total incoming statements; expanded only
	Sitelinks map[string]string // "cawiki" → title, accepted languages only
	Wikis     int               // sitelinks on every wiki, whatever the language (CTO34)
	Expanded  bool              // read with its incoming links (CTO33); a read-only entity has no In and no InDegree
}

// Request is what the domain needs before its next decision (CTO33): the
// entities to read, without incoming links, and at most one to expand, with
// them. The Graph port answers the reads in order and then the expansion.
type Request struct {
	Read   []string
	Expand string
}

// Empty reports whether nothing is needed.
func (r Request) Empty() bool { return len(r.Read) == 0 && r.Expand == "" }

// QIDs lists the request in the order the port answers it.
func (r Request) QIDs() []string {
	out := slices.Clone(r.Read)
	if r.Expand != "" {
		out = append(out, r.Expand)
	}
	return out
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

	// Experience (rules v2, 09 §2.2): rebuilt from the journal, never stored.
	Openness, Tenacity int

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
	pref       map[string]int // relation group → preference in thousandths (CTO35)
	findGroup  map[int]string // seq of a troballa → group of the pas that reached it (CTO35)
	found      []string       // QIDs of the troballes, in order: with the anchors, the base of novelty (CTO19)
	fresh      bool           // the open cycle has no event yet

	exp       *Experience    // nil without experience (v1, v2-control before activa_experiencia)
	control   bool           // v2-control journal, experience not activated yet (CTO29)
	quiet     [2]int         // cycles without a signal, per axis, since the last move or signal
	drought   int            // closed cycles without troballa in a row, neutral ones skipped (CTO26)
	history   map[int][2]int // closed cycle → tendencies after its ajust
	expect    []Event        // ajust the closed cycle owes, in order (complete state)
	adjusting bool           // incomplete state: the last cycle just closed, ajust may follow
	adjAxes   [2]bool        // incomplete state: axes already adjusted after the last cycle
	first     int            // seq of the first event of the open or last cycle
	lastBack  int            // seq of the last torna of the open or last cycle
}
