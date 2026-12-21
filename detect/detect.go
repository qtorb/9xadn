// Package detect holds the fixed detectors of the Xen #1 (doc 26 §2,
// CTO66): pure functions of the nodes a cycle read and of the answers to
// earlier proposals. They decide what is a proposal; the model never does.
// No detector reads text but the paths and the marker already extracted.
// Thresholds never move by themselves: a new threshold is a new table.
package detect

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/qtorb/9xadn/projectes"
)

// Detector names.
const (
	CIRed        = "ci_vermell"
	Dependency   = "alerta_dependencia"
	IssueChanged = "issue_fitxer_canviat"
	PRStalled    = "pr_aturada"
)

// Spec is one detector of the table.
type Spec struct {
	Name     string
	Version  int
	Priority int // 1 first
	Template string
	Days     int // threshold in days
}

// Table is a versioned detector table; its hash goes in the journal header.
type Table struct {
	Name         string
	Detectors    []Spec
	MaxPerCycle  int
	RepeatDays   int // the same detector and node are not proposed again within N days unless the node changed (Rev)
	SilenceNoise int // days a soroll silences the pair
	SilenceLater int // days a no_ara silences the pair
	MinSeverity  int // alerta_dependencia: 3 high, 4 critical
	MaxEvidence  int // node hashes kept as evidence of one proposal
}

// TableV1 is detectors-v1 (CTO66).
func TableV1() Table {
	return Table{
		Name: "detectors-v1",
		Detectors: []Spec{
			{CIRed, 1, 1, projectes.TemplateIssue, 1},
			{Dependency, 1, 2, projectes.TemplateTask, 2},
			{IssueChanged, 1, 3, projectes.TemplateIssue, 7},
			{PRStalled, 1, 4, projectes.TemplateTask, 7},
		},
		MaxPerCycle: projectes.MaxProposals, RepeatDays: 7, SilenceNoise: 30, SilenceLater: 7,
		MinSeverity: 3, MaxEvidence: 20,
	}
}

// Hash is the hex SHA-256 of the canonical JSON of a table.
func Hash(t Table) string {
	raw, _ := json.Marshal(t)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// ByHash returns the table with this hash.
func ByHash(h string) (Table, bool) {
	if t := TableV1(); Hash(t) == h {
		return t, true
	}
	return Table{}, false
}

// Past is an earlier proposal and what the person answered.
type Past struct {
	Day      int
	Detector string // name/version
	Node     string
	Rev      string // Rev of the node when proposed
	Answer   string // empty while unanswered
}

// Proposal is what a detector proposes. Obs are the hashes of the evidence.
type Proposal struct {
	Detector string
	Node     string
	Template string
	Fields   map[string]string
	Obs      []string
	priority int
	key      string
}

// Run returns the proposals of a cycle, at most MaxPerCycle, by priority and,
// within a priority, by an order drawn from the seed. nodes are the nodes the
// cycle read, in reading order: for an ID read twice the last one counts.
func Run(t Table, nodes []projectes.Node, day, cycle int, seed uint64, past []Past) []Proposal {
	last := map[string]projectes.Node{}
	for _, n := range nodes {
		last[n.ID] = n
	}
	ids := slices.Sorted(func(yield func(string) bool) {
		for id := range last {
			if !yield(id) {
				return
			}
		}
	})
	var cands []Proposal
	for _, s := range t.Detectors {
		var got []Proposal
		switch s.Name {
		case CIRed:
			got = ciRed(s, last, ids, day)
		case Dependency:
			got = dependency(t, s, last, ids, day)
		case IssueChanged:
			got = issueChanged(s, last, ids, day)
		case PRStalled:
			got = prStalled(s, last, ids, day)
		}
		for _, p := range got {
			p.Detector, p.Template, p.priority = s.Name+"/"+strconv.Itoa(s.Version), s.Template, s.Priority
			if len(p.Obs) > t.MaxEvidence {
				p.Obs = p.Obs[len(p.Obs)-t.MaxEvidence:]
			}
			slices.Sort(p.Obs)
			p.Obs = slices.Compact(p.Obs)
			p.key = order(seed, cycle, p.Node)
			if !silenced(t, p, last[p.Node].Rev, day, past) {
				cands = append(cands, p)
			}
		}
	}
	slices.SortFunc(cands, func(a, b Proposal) int {
		return cmp.Or(cmp.Compare(a.priority, b.priority), strings.Compare(a.key, b.key), strings.Compare(a.Node, b.Node))
	})
	if len(cands) > t.MaxPerCycle {
		cands = cands[:t.MaxPerCycle]
	}
	return cands
}

func order(seed uint64, cycle int, node string) string {
	b := binary.BigEndian.AppendUint64(nil, seed)
	b = binary.BigEndian.AppendUint64(b, uint64(cycle))
	sum := sha256.Sum256(append(b, node...))
	return hex.EncodeToString(sum[:])
}

// silenced applies the limits against noise (CTO66, R1) with the last
// earlier proposal of the same detector and node.
func silenced(t Table, p Proposal, rev string, day int, past []Past) bool {
	var prev *Past
	for i := range past {
		if past[i].Detector == p.Detector && past[i].Node == p.Node {
			prev = &past[i]
		}
	}
	if prev == nil {
		return false
	}
	ago := day - prev.Day
	switch prev.Answer {
	case projectes.AnswerNoise:
		return ago < t.SilenceNoise
	case projectes.AnswerLater:
		return ago < t.SilenceLater
	case projectes.AnswerYes:
		return prev.Rev == rev // accepted: not again until the node changes (BUILDER168)
	}
	return ago < t.RepeatDays && prev.Rev == rev
}

func ofKind(last map[string]projectes.Node, ids []string, kind string) []projectes.Node {
	var out []projectes.Node
	for _, id := range ids {
		if n := last[id]; n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

func number(id string) int {
	n, _ := strconv.Atoi(id[strings.LastIndex(id, "/")+1:])
	return n
}

// ciRed: the last finished run of a workflow on the default branch failed and
// the first failure in a row is at least Days old.
func ciRed(s Spec, last map[string]projectes.Node, ids []string, day int) []Proposal {
	byFlow := map[string][]projectes.Node{}
	for _, n := range ofKind(last, ids, projectes.NodeRun) {
		c, done := n.Attrs["conclusion"]
		if n.Attrs["default_branch"] != 1 || !done || c > 3 {
			continue
		}
		k := projectes.RepoOf(n.ID) + "#" + strconv.Itoa(n.Attrs["workflow"])
		byFlow[k] = append(byFlow[k], n)
	}
	var out []Proposal
	for _, k := range slices.Sorted(func(y func(string) bool) {
		for k := range byFlow {
			if !y(k) {
				return
			}
		}
	}) {
		runs := byFlow[k]
		slices.SortFunc(runs, func(a, b projectes.Node) int {
			return cmp.Or(cmp.Compare(a.Attrs["created_day"], b.Attrs["created_day"]), cmp.Compare(number(a.ID), number(b.ID)))
		})
		i := len(runs) - 1
		if runs[i].Attrs["conclusion"] != 1 {
			continue
		}
		var ev []string
		for i >= 0 && runs[i].Attrs["conclusion"] == 1 {
			ev = append(ev, projectes.NodeHash(runs[i]))
			i--
		}
		first := runs[i+1]
		if day-first.Attrs["created_day"] < s.Days {
			continue
		}
		out = append(out, Proposal{Node: first.ID, Obs: ev, Fields: map[string]string{
			"workflow": strconv.Itoa(first.Attrs["workflow"]), "since_day": strconv.Itoa(first.Attrs["created_day"]),
			"last_run": runs[len(runs)-1].ID,
		}})
	}
	return out
}

// dependency: an open alert, high or critical, at least Days old.
func dependency(t Table, s Spec, last map[string]projectes.Node, ids []string, day int) []Proposal {
	var out []Proposal
	for _, n := range ofKind(last, ids, projectes.NodeAlert) {
		if n.Attrs["open"] != 1 || n.Attrs["severity"] < t.MinSeverity || day-n.Attrs["created_day"] < s.Days {
			continue
		}
		out = append(out, Proposal{Node: n.ID, Obs: []string{projectes.NodeHash(n)}, Fields: map[string]string{
			"alert": strconv.Itoa(number(n.ID)), "severity": strconv.Itoa(n.Attrs["severity"]),
		}})
	}
	return out
}

// issueChanged: an open issue cites a file that a commit of the default
// branch touched after the issue was last updated, in the last Days.
func issueChanged(s Spec, last map[string]projectes.Node, ids []string, day int) []Proposal {
	commits := ofKind(last, ids, projectes.NodeCommit)
	slices.SortStableFunc(commits, func(a, b projectes.Node) int { return cmp.Compare(b.Attrs["day"], a.Attrs["day"]) })
	var out []Proposal
	for _, is := range ofKind(last, ids, projectes.NodeIssue) {
		if is.Attrs["open"] != 1 {
			continue
		}
	paths:
		for _, p := range is.Paths {
			for _, c := range commits {
				d := c.Attrs["day"]
				if c.Attrs["default_branch"] != 1 || projectes.RepoOf(c.ID) != projectes.RepoOf(is.ID) ||
					d <= is.Attrs["updated_day"] || day-d > s.Days || !slices.Contains(c.Paths, p) {
					continue
				}
				out = append(out, Proposal{Node: is.ID, Obs: []string{projectes.NodeHash(is), projectes.NodeHash(c)}, Fields: map[string]string{
					"issue": is.ID, "file": projectes.FileID(projectes.RepoOf(is.ID), p), "commit": c.ID,
				}})
				break paths
			}
		}
	}
	return out
}

// prStalled: an open PR, not a draft, not updated for at least Days.
func prStalled(s Spec, last map[string]projectes.Node, ids []string, day int) []Proposal {
	var out []Proposal
	for _, n := range ofKind(last, ids, projectes.NodePR) {
		if n.Attrs["open"] != 1 || n.Attrs["draft"] != 0 || day-n.Attrs["updated_day"] < s.Days {
			continue
		}
		out = append(out, Proposal{Node: n.ID, Obs: []string{projectes.NodeHash(n)}, Fields: map[string]string{
			"pr": n.ID, "updated_day": strconv.Itoa(n.Attrs["updated_day"]),
		}})
	}
	return out
}

// History returns the earlier proposals of a journal with their answers,
// for Run. The Rev of each is that of its node among its evidence.
func History(t projectes.Trajectory, store projectes.Store, s projectes.State) []Past {
	var out []Past
	for _, e := range t.Events {
		if e.Kind != projectes.KindProposal {
			continue
		}
		p := Past{Day: e.Day, Detector: e.Detector, Node: e.Node, Answer: s.Answers[e.Seq].Answer}
		for _, h := range e.Obs {
			if n, ok := store[h]; ok && n.ID == e.Node {
				p.Rev = n.Rev
			}
		}
		out = append(out, p)
	}
	return out
}
