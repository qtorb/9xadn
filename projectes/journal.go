package projectes

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/qtorb/9xadn/explore"
)

// Limits of the journal v2.
const (
	MaxTrajectoryBytes = 4 << 20
	MaxEvents          = 20000
	MaxSources         = 20
	MaxBudget          = 1000
	MaxProposals       = 3 // per cycle (CTO66, R1)
	maxDay             = 1_000_000
	maxObsPerEvent     = 512
	maxFields          = 10
	traits             = 9
	scale              = 100
)

var (
	detectorRe = regexp.MustCompile(`^[a-z_]{1,32}/[1-9][0-9]{0,3}$`)
	fieldRe    = regexp.MustCompile(`^[a-z_]{1,32}$`)
	digitsRe   = regexp.MustCompile(`^(0|[1-9][0-9]{0,17})$`)
	errCodeRe  = regexp.MustCompile(`^[a-z_]{1,32}$`)
)

func invalid(why string) error { return errors.New("invalid trajectory v2: " + why) }

// RulesHash names the table projectes-v1 of §1.5 (rules.go).
func RulesHash() string { return hashOf(RulesV1()) }

func hashOf(v any) string {
	raw, _ := json.Marshal(v)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// MarkerOf is the short hash of a proposta: the line "xen-proposta: <marker>"
// that the app writes at the end of the issue it fills (§1.4).
func MarkerOf(xenID string, seq int) string {
	sum := sha256.Sum256([]byte("xen-proposta|" + xenID + "|" + strconv.Itoa(seq)))
	return hex.EncodeToString(sum[:])[:12]
}

// Create starts a journal v2 over sources, with one anchor per repo.
func Create(xenID string, dna []int, sources []string, detectorsHash string) (Trajectory, error) {
	src := slices.Clone(sources)
	slices.Sort(src)
	t := Trajectory{
		Version: VersionV2, XenID: xenID, Origin: OriginCrea, DNA: slices.Clone(dna),
		Seed:   explore.DefaultSeed(xenID),
		Engine: Engine{Version: EngineVersion, RulesHash: RulesHash(), DetectorsHash: detectorsHash},
		Graph:  GraphProjectes, Sources: src, Anchors: []Anchor{}, Events: []Event{},
	}
	t.Anchors = Anchors(src, nil)
	if _, err := Validate(t, Store{}); err != nil {
		return Trajectory{}, err
	}
	return t, nil
}

// Anchors derives the anchors of a journal from the sources it was made with
// and its events (E25): one per repo of sources, with seq 1, and one per repo
// that a fonts event brings in for the first time, with the seq of that
// event. A repo that leaves keeps its anchor, and gets no other if it comes
// back. It is the only place where anchors are made: Create, the journal
// adapter and Validate all call it.
func Anchors(sources []string, events []Event) []Anchor {
	out := []Anchor{}
	seen := map[string]bool{}
	add := func(src []string, seq int) {
		for _, id := range repos(src) {
			if id != "" && !seen[id] {
				seen[id] = true
				out = append(out, Anchor{Seq: seq, ID: id, Text: strings.TrimPrefix(id, "gh:"), By: "person"})
			}
		}
	}
	add(sources, 1)
	for _, e := range events {
		if e.Kind == KindSources {
			add(e.Sources, e.Seq)
		}
	}
	return out
}

// Encode returns the canonical JSON of a journal.
func Encode(t Trajectory) ([]byte, error) { return json.Marshal(t) }

// Version is the hex SHA-256 of the canonical JSON, as v1.
func Version(t Trajectory) (string, error) {
	raw, err := Encode(t)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// PeekVersion returns the Version field of a journal of any version, so that
// readers pick v1 (explore) or v2 (this package). It decides nothing else.
func PeekVersion(raw []byte) int {
	var h struct{ Version int }
	if len(raw) > MaxTrajectoryBytes || json.Unmarshal(raw, &h) != nil {
		return 0
	}
	return h.Version
}

// Parse decodes a journal v2 strictly (no unknown fields, canonical) and
// validates it. With a nil store the nodes are not checked.
func Parse(raw []byte, store Store) (Trajectory, State, error) {
	var t Trajectory
	if len(raw) > MaxTrajectoryBytes {
		return Trajectory{}, State{}, invalid("too large")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&t) != nil || d.Decode(new(any)) != io.EOF {
		return Trajectory{}, State{}, invalid("not strict JSON")
	}
	if canon, _ := Encode(t); !bytes.Equal(canon, raw) {
		return Trajectory{}, State{}, invalid("not canonical")
	}
	s, err := Validate(t, store)
	if err != nil {
		return Trajectory{}, State{}, err
	}
	return t, s, nil
}

// State is what the journal says now. It is rebuilt, never stored.
type State struct {
	Sources   []string      // in force
	Next      int           // seq of the next event
	LastDay   int           // day of the last event
	Cycle     int           // last cycle
	CycleDay  int           // day of the last cycle
	Paused    bool          // between a pausa and its represa
	Proposals map[int]Event // seq → proposta
	Answers   map[int]Event // seq of the proposta → its resposta
	Actions   map[int]Event // seq of the proposta → its accio
	Complete  bool          // the nodes were checked against a store
}

// Validate checks a journal v2 and, with a store, every node it references.
// Proposals are checked here for their form; that the detectors give them is
// checked by the use case that knows the detector table (app).
func Validate(t Trajectory, store Store) (State, error) {
	if t.Version != VersionV2 || !explore.ValidXenID(t.XenID) || t.Origin != OriginCrea || len(t.DNA) != traits ||
		t.Seed != explore.DefaultSeed(t.XenID) || t.Graph != GraphProjectes {
		return State{}, invalid("header")
	}
	for _, v := range t.DNA {
		if v < 0 || v > scale {
			return State{}, invalid("dna")
		}
	}
	if t.Engine.Version != EngineVersion || t.Engine.RulesHash != RulesHash() || !hashRe.MatchString(t.Engine.DetectorsHash) {
		return State{}, invalid("engine")
	}
	if err := checkSources(t.Sources); err != nil {
		return State{}, err
	}
	if t.Anchors == nil || t.Events == nil || len(t.Events) > MaxEvents {
		return State{}, invalid("lists")
	}
	s := State{
		Sources: slices.Clone(t.Sources), Next: 1, Complete: store != nil,
		Proposals: map[int]Event{}, Answers: map[int]Event{}, Actions: map[int]Event{},
	}
	inForce := map[int][]string{1: t.Sources} // seq → sources from that seq
	var (
		open     bool   // a cycle is open
		closing  bool   // the open cycle reached its proposals
		closedBy string // proposta or sense_troballa
		used     int    // requests of the open cycle
		budget   int
		stopped  bool // a lectura with pressupost was the last read
		props    int
		mode     string
		seen     map[string]bool // IDs of the nodes the open cycle observed
	)
	closeCycle := func() error {
		if open && !closing {
			return invalid("cycle " + strconv.Itoa(s.Cycle) + " not closed")
		}
		open, closing, closedBy, used, budget, stopped, props, mode = false, false, "", 0, 0, false, 0, ""
		seen = map[string]bool{}
		return nil
	}
	nodes := func(e Event) error {
		if len(e.Obs) > maxObsPerEvent || !slices.IsSorted(e.Obs) {
			return invalid("obs of seq " + strconv.Itoa(e.Seq))
		}
		for i, h := range e.Obs {
			if !hashRe.MatchString(h) || (i > 0 && e.Obs[i-1] == h) {
				return invalid("obs hash")
			}
			if store == nil {
				continue
			}
			n, ok := store[h]
			if !ok || NodeHash(n) != h || ValidateNode(n) != nil || !slices.Contains(repos(s.Sources), RepoOf(n.ID)) {
				return invalid("node " + h + " missing, damaged or outside the sources")
			}
			if seen != nil {
				seen[n.ID] = true
			}
		}
		return nil
	}
	for i, e := range t.Events {
		if e.Seq != i+1 || e.Day < 1 || e.Day > maxDay || e.Day < s.LastDay {
			return State{}, invalid("seq or day of event " + strconv.Itoa(i+1))
		}
		if e.Kind != KindMode && e.Cycle != 0 && (!open || e.Cycle != s.Cycle || e.Day != s.CycleDay) {
			return State{}, invalid("event outside its cycle at seq " + strconv.Itoa(e.Seq))
		}
		if e.Cycle == 0 && open {
			if err := closeCycle(); err != nil {
				return State{}, err
			}
		}
		if err := exactFields(e); err != nil {
			return State{}, err
		}
		switch e.Kind {
		case KindMode:
			if err := closeCycle(); err != nil {
				return State{}, err
			}
			if s.Paused || e.Cycle != s.Cycle+1 || (s.Cycle > 0 && e.Day <= s.CycleDay) {
				return State{}, invalid("cycle " + strconv.Itoa(e.Cycle))
			}
			if e.Mode != ModeList && e.Mode != ModeAgenda {
				return State{}, invalid("mode " + e.Mode)
			}
			mode = e.Mode
			if e.Budget < 1 || e.Budget > MaxBudget {
				return State{}, invalid("budget")
			}
			open, budget = true, e.Budget
			s.Cycle, s.CycleDay = e.Cycle, e.Day
		case KindRead, KindFailure, KindStep, KindBack:
			if !open || closing || stopped {
				return State{}, invalid(e.Kind + " at seq " + strconv.Itoa(e.Seq))
			}
			// llista: one request per lectura or font_fallida. agenda: a
			// font_fallida is one request; pas, torna and the last lectura carry
			// the requests made to decide them, which may be none (CTO33).
			walk := e.Kind == KindStep || e.Kind == KindBack || (mode == ModeAgenda && e.Kind == KindRead)
			if (walk && mode != ModeAgenda) || (!walk && (len(e.Req) != 1 || e.Req[0] != 1)) || len(e.Req) > MaxBudget {
				return State{}, invalid(e.Kind + " requests at seq " + strconv.Itoa(e.Seq))
			}
			for _, r := range e.Req {
				if r < 1 {
					return State{}, invalid("requests at seq " + strconv.Itoa(e.Seq))
				}
				used += r
			}
			if used > budget {
				return State{}, invalid("over budget at seq " + strconv.Itoa(e.Seq))
			}
			if e.Reason != "" && e.Reason != ReasonBudget {
				return State{}, invalid("reason of " + e.Kind)
			}
			stopped = e.Reason == ReasonBudget || (mode == ModeAgenda && e.Kind == KindRead)
			switch e.Kind {
			case KindFailure:
				if !slices.Contains(repos(s.Sources), RepoOf(e.Node)) || !errCodeRe.MatchString(e.Err) {
					return State{}, invalid("font_fallida")
				}
			case KindStep, KindBack:
				in := func(id string) bool { return KindOf(id) != "" && slices.Contains(repos(s.Sources), RepoOf(id)) }
				_, rel := RulesV1().relation(e.Via)
				if !in(e.From) || !in(e.To) || e.From == e.To ||
					(e.Kind == KindStep && (!rel || (e.Dir != 1 && e.Dir != -1) || e.Score == nil || e.Cands < 1 || e.Ties < 1 || e.Ties > e.Cands)) {
					return State{}, invalid(e.Kind + " at seq " + strconv.Itoa(e.Seq))
				}
				if err := nodes(e); err != nil {
					return State{}, err
				}
				// A walk goes between nodes the cycle observed: before, or
				// in this step (without a store there is nothing to look in).
				if store != nil && (!seen[e.From] || !seen[e.To]) {
					return State{}, invalid(e.Kind + " to a node not observed at seq " + strconv.Itoa(e.Seq))
				}
			default:
				if err := nodes(e); err != nil {
					return State{}, err
				}
			}
		case KindProposal:
			if !open || closedBy == KindNothing || props >= MaxProposals {
				return State{}, invalid("proposta at seq " + strconv.Itoa(e.Seq))
			}
			if !detectorRe.MatchString(e.Detector) || KindOf(e.Node) == "" || !slices.Contains(repos(s.Sources), RepoOf(e.Node)) ||
				(e.Template != TemplateIssue && e.Template != TemplateTask) || e.Marker != MarkerOf(t.XenID, e.Seq) || len(e.Obs) == 0 {
				return State{}, invalid("proposta at seq " + strconv.Itoa(e.Seq))
			}
			if err := checkFields(e.Fields); err != nil {
				return State{}, err
			}
			if err := nodes(e); err != nil {
				return State{}, err
			}
			closing, closedBy = true, KindProposal
			props++
			s.Proposals[e.Seq] = e
		case KindNothing:
			if !open || closing || e.Reason != ReasonNoDetector {
				return State{}, invalid("sense_troballa at seq " + strconv.Itoa(e.Seq))
			}
			closing, closedBy = true, KindNothing
		case KindAnswer:
			p, ok := s.Proposals[e.Ref]
			if e.Cycle != 0 || !ok || p.Seq >= e.Seq || (e.Answer != AnswerYes && e.Answer != AnswerLater && e.Answer != AnswerNoise) {
				return State{}, invalid("resposta at seq " + strconv.Itoa(e.Seq))
			}
			if _, done := s.Answers[e.Ref]; done {
				return State{}, invalid("second resposta to " + strconv.Itoa(e.Ref))
			}
			s.Answers[e.Ref] = e
		case KindAction:
			a, ok := s.Answers[e.Ref]
			_, done := s.Actions[e.Ref]
			tpl := s.Proposals[e.Ref].Template
			inCycle := e.Cycle != 0
			// A cycle finds the marker of an issue proposal (§1.4); the person
			// marks an encarrec done.
			if !ok || a.Answer != AnswerYes || done ||
				(inCycle && (e.By != "" || KindOf(e.Node) != NodeIssue || RepoOf(e.Node) != RepoOf(s.Proposals[e.Ref].Node) || closing || tpl != TemplateIssue)) ||
				(!inCycle && (e.By != "person" || e.Node != "" || tpl != TemplateTask)) {
				return State{}, invalid("accio at seq " + strconv.Itoa(e.Seq))
			}
			s.Actions[e.Ref] = e
		case KindSources:
			if e.Cycle != 0 {
				return State{}, invalid("fonts inside a cycle")
			}
			if err := checkSources(e.Sources); err != nil {
				return State{}, err
			}
			s.Sources = slices.Clone(e.Sources)
			inForce[e.Seq] = s.Sources
		case KindPause, KindResume:
			if e.Cycle != 0 || s.Paused != (e.Kind == KindResume) {
				return State{}, invalid(e.Kind + " at seq " + strconv.Itoa(e.Seq))
			}
			s.Paused = e.Kind == KindPause
		default:
			return State{}, invalid("kind " + e.Kind + " at seq " + strconv.Itoa(e.Seq))
		}
		s.LastDay, s.Next = e.Day, e.Seq+1
	}
	if err := closeCycle(); err != nil {
		return State{}, err
	}
	if err := checkAnchors(t, s.Sources, inForce); err != nil {
		return State{}, err
	}
	// The header changes in one way only (E25): a fonts event adds the anchor
	// of each repo it brings in. Any other anchor is refused.
	if !slices.Equal(t.Anchors, Anchors(t.Sources, t.Events)) {
		return State{}, invalid("anchors are not the ones of the sources and the fonts events")
	}
	return s, nil
}

// exactFields refuses any field a kind does not use: nothing travels in the
// journal by accident (§1.7).
func exactFields(e Event) error {
	use := map[string][]string{
		KindMode:     {"Mode", "Budget"},
		KindRead:     {"Obs", "Req", "Reason"},
		KindStep:     {"From", "To", "Via", "Dir", "Score", "Cands", "Ties", "Obs", "Req", "Reason"},
		KindBack:     {"From", "To", "Obs", "Req", "Reason"},
		KindFailure:  {"Req", "Node", "Err", "Reason"},
		KindProposal: {"Detector", "Node", "Template", "Fields", "Marker", "Obs"},
		KindNothing:  {"Reason"},
		KindAnswer:   {"Answer", "Ref"},
		KindAction:   {"Ref", "Node", "By"},
		KindSources:  {"Sources"},
		KindPause:    {},
		KindResume:   {},
	}[e.Kind]
	set := map[string]bool{
		"Mode": e.Mode != "", "Budget": e.Budget != 0, "From": e.From != "", "To": e.To != "", "Via": e.Via != "",
		"Dir": e.Dir != 0, "Score": e.Score != nil, "Cands": e.Cands != 0, "Ties": e.Ties != 0, "Obs": e.Obs != nil,
		"Req": e.Req != nil, "Reason": e.Reason != "", "Detector": e.Detector != "", "Node": e.Node != "",
		"Template": e.Template != "", "Fields": e.Fields != nil, "Marker": e.Marker != "", "Answer": e.Answer != "",
		"Ref": e.Ref != 0, "By": e.By != "", "Sources": e.Sources != nil, "Err": e.Err != "",
	}
	for f, on := range set {
		if on && !slices.Contains(use, f) {
			return invalid("field " + f + " on " + e.Kind + " at seq " + strconv.Itoa(e.Seq))
		}
	}
	return nil
}

func checkSources(src []string) error {
	if len(src) < 1 || len(src) > MaxSources || !slices.IsSorted(src) {
		return invalid("sources")
	}
	for i, s := range src {
		if SourceRepo(s) == "" || (i > 0 && src[i-1] == s) {
			return invalid("source " + s)
		}
	}
	return nil
}

func checkFields(f map[string]string) error {
	if len(f) == 0 || len(f) > maxFields {
		return invalid("fields")
	}
	for k, v := range f {
		if !fieldRe.MatchString(k) || (!digitsRe.MatchString(v) && KindOf(v) == "") {
			return invalid("field " + k + ": only numbers, days and node IDs")
		}
	}
	return nil
}

// checkAnchors: one person anchor per repo, each for a repo in force at its seq.
func checkAnchors(t Trajectory, now []string, inForce map[int][]string) error {
	seen := map[string]bool{}
	starts := slices.Sorted(maps.Keys(inForce))
	for i, a := range t.Anchors {
		if a.By != "person" || KindOf(a.ID) != NodeRepo || a.Text != strings.TrimPrefix(a.ID, "gh:") || seen[a.ID] ||
			a.Seq < 1 || (i > 0 && a.Seq < t.Anchors[i-1].Seq) {
			return invalid("anchor " + a.ID)
		}
		seen[a.ID] = true
		var src []string
		for _, s := range starts {
			if s <= a.Seq {
				src = inForce[s]
			}
		}
		if !slices.Contains(repos(src), a.ID) {
			return invalid("anchor " + a.ID + " outside the sources")
		}
	}
	for _, id := range repos(now) {
		if !seen[id] {
			return invalid("repo " + id + " without its anchor")
		}
	}
	return nil
}

func repos(sources []string) []string {
	out := make([]string, 0, len(sources))
	for _, s := range sources {
		out = append(out, SourceRepo(s))
	}
	return out
}

// Repos returns the repo IDs of sources.
func Repos(sources []string) []string { return repos(sources) }
