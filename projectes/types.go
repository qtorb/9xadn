// Package projectes is the domain of the Xen #1 over its person's projects:
// the journal v2 (doc 26 §1, CTO65). It is pure like explore: no I/O, clock,
// network or AI. The journal v1 (explore) does not change.
//
// The journal keeps the minimum: titles, numbers, states, days and file
// paths. Never the body of an issue or a PR, comments, the code of a change
// (patch), authors or e-mails, and never anything of the model or the machine
// (doc 26 §1.7). Unknown fields are refused, so that nothing of the kind can
// creep in.
package projectes

// Trajectory is the journal v2.
type Trajectory struct {
	Version int      // 2
	XenID   string   // UUID v4
	Origin  string   // OriginCrea: the only way a v2 Xen is made
	DNA     []int    // 9 integers 0–100, drawn at random by crea (MARCA3)
	Seed    uint64   // explore.DefaultSeed(XenID)
	Engine  Engine   // rules and detectors that wrote the journal
	Graph   string   // GraphProjectes
	Sources []string // "github:owner/repo", sorted, unique: only these are read
	Anchors []Anchor // one per repo of Sources
	Events  []Event  // append only
}

// Engine names the code and tables in force.
type Engine struct {
	Version       string // EngineVersion
	RulesHash     string // RulesHash() of the table projectes-v1
	DetectorsHash string // hash of the detector table (package detect)
}

// Anchor is a repository the person gave, from the event with seq Seq.
type Anchor struct {
	Seq  int
	ID   string // node ID of the repo: gh:owner/repo
	Text string // owner/repo
	By   string // person
}

// Header values.
const (
	VersionV2      = 2
	OriginCrea     = "crea"
	GraphProjectes = "projectes"
	EngineVersion  = "projectes/1"
)

// Event kinds of v2 (doc 26 §1.3). troballa and feedback of v1 do not exist.
const (
	KindMode     = "mode"
	KindRead     = "lectura"
	KindStep     = "pas"
	KindBack     = "torna"
	KindProposal = "proposta"
	KindAnswer   = "resposta"
	KindAction   = "accio"
	KindSources  = "fonts"
	KindNothing  = "sense_troballa"
	KindFailure  = "font_fallida"
	KindPause    = "pausa"
	KindResume   = "represa"
)

// Modes of a cycle (CTO62: alternate days, drawn before day 1).
const (
	ModeAgenda = "agenda"
	ModeList   = "llista"
)

// Reasons.
const (
	ReasonNoDetector = "cap_detector" // sense_troballa: the cycle read and no detector fired
	ReasonBudget     = "pressupost"   // lectura: the budget ended the list here
)

// Answers of a resposta.
const (
	AnswerYes   = "si"
	AnswerLater = "no_ara"
	AnswerNoise = "soroll"
)

// Templates of a proposta.
const (
	TemplateIssue = "issue"
	TemplateTask  = "encarrec"
)

// Event is one journal entry. Fields that do not apply stay empty.
type Event struct {
	Seq      int
	Day      int
	Cycle    int // 0 outside a cycle (resposta, accio by the person, fonts, pausa, represa)
	Kind     string
	Mode     string            `json:",omitempty"` // mode
	Budget   int               `json:",omitempty"` // mode: requests of the cycle
	From     string            `json:",omitempty"` // pas, torna: node ID (agenda, E14b)
	To       string            `json:",omitempty"` // pas: node ID
	Via      string            `json:",omitempty"` // pas: Rel
	Dir      int8              `json:",omitempty"` // pas: +1 out, −1 in
	Score    *Score            `json:",omitempty"` // pas: winner
	Cands    int               `json:",omitempty"`
	Ties     int               `json:",omitempty"`
	Obs      []string          `json:",omitempty"` // lectura, pas, proposta: node hashes, sorted
	Req      []int             `json:",omitempty"` // lectura, pas: requests of each call
	Reason   string            `json:",omitempty"`
	Detector string            `json:",omitempty"` // proposta: name/version
	Node     string            `json:",omitempty"` // proposta, accio, font_fallida: node ID
	Template string            `json:",omitempty"` // proposta: issue | encarrec
	Fields   map[string]string `json:",omitempty"` // proposta: IDs, numbers and days only, never text
	Marker   string            `json:",omitempty"` // proposta: short hash written in the issue (§1.4)
	Answer   string            `json:",omitempty"` // resposta
	Ref      int               `json:",omitempty"` // resposta, accio: seq of the proposta
	By       string            `json:",omitempty"` // accio: person, or empty when a cycle found the marker
	Sources  []string          `json:",omitempty"` // fonts: the whole new list
	Err      string            `json:",omitempty"` // font_fallida: a short code, never a message of the source
}

// Score is the integer breakdown of a pas (agenda, E14b), as v1.
type Score struct {
	Rel, Nov, Str, Pref, Cont, Rep, Hub        int
	WRel, WNov, WStr, WPref, WCont, WRep, WHub int
	Total                                      int
}

// Node is what a source read becomes (doc 26 §1.2): inert data, stored apart
// from the journal and addressed by its hash.
type Node struct {
	ID       string
	Kind     string
	Rev      string         // ETag or updated_at of the source
	Day      int            // UTC day it was read
	Title    string         // untrusted text: shown escaped, decides nothing
	Attrs    map[string]int // closed list per kind
	Paths    []string       `json:",omitempty"` // issue: cited and known paths; commit, pr: files touched
	Marker   string         `json:",omitempty"` // issue: xen-proposta marker found in it
	Edges    []Edge         `json:",omitempty"`
	In       []string       `json:",omitempty"` // agenda (E14b): who points here; expanded only
	InDegree int            `json:",omitempty"`
	Expanded bool           `json:",omitempty"`
}

// Edge is one relation of a node.
type Edge struct {
	Rel string
	To  string
}

// Store holds nodes by hash.
type Store map[string]Node
