package vista

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/qtorb/9xadn/detect"
	"github.com/qtorb/9xadn/projectes"
)

// How the organism is doing: counts of its own register since its first
// cycle, for the screen «Com va». Nothing is estimated and no request is made.
// What cannot be told is left out or counted apart, never written as a zero.
// Only for a place of the beta (Options.Placa), and never when blind.

const maxPerDia = 90 // days of PerDia; the totals count them all

// ComVa are the counts.
type ComVa struct {
	Since    string   `json:"des_de"` // day of the first cycle
	Days     int      `json:"dies"`   // from it to the day of the view, both included
	ReadDays int      `json:"dies_llegits"`
	Read     int      `json:"projectes_llegits"` // projects of today read at least once
	Changes  Canvis   `json:"canvis"`
	Findings Balanc   `json:"troballes"`
	Notice   Avis     `json:"avis"`
	PerDay   []DiaVa  `json:"per_dia"`           // oldest first
	Taste    []Inclin `json:"criteri,omitempty"` // what the answers made it look at sooner or later
}

// Canvis are the distinct things read, each counted once however many cycles
// read it. It is what was read, not all that happened: a list has 30.
type Canvis struct {
	Total   int `json:"total"`
	Commits int `json:"commits"`
	PRs     int `json:"pr"`
	Runs    int `json:"execucions"`
	Issues  int `json:"issues"`
}

// Balanc counts findings. A problem proposed again while it lasts is the same
// finding; one that was over and came back is another. Yes, Later, Noise and
// NoAnswer add up to Total, by the last answer to each.
type Balanc struct {
	Total    int `json:"total"`
	Yes      int `json:"si"`
	Later    int `json:"ara_no"`
	Noise    int `json:"soroll"`
	NoAnswer int `json:"sense_resposta"`
	// Solved are those that a later reading proves are over, whoever did it.
	// Provable are the findings of a detector for which that can be proved.
	Solved   int `json:"resoltes"`
	Provable int `json:"comprovables"`
}

// Avis is how long the failing CI took to be told: days from the first
// failure to the finding, in the order found. Before are the ones that failed
// already when the organism began, and Unknown those whose first failure is
// not certain, because no run that passed was read before it.
type Avis struct {
	Days    []int `json:"dies"`
	Before  int   `json:"ja_hi_eren"`
	Unknown int   `json:"no_se_sap"`
}

// DiaVa is one day. Without a cycle (Read false) the zeros say nothing.
type DiaVa struct {
	Date     string `json:"data"`
	Read     bool   `json:"llegit"`
	Changes  int    `json:"canvis"` // read for the first time
	Findings int    `json:"troballes"`
	Solved   int    `json:"resoltes"`
}

// Inclin is a group of things and its weight, −1000 to 1000. It moves the
// order in which the agenda looks, and no threshold of a detector.
type Inclin struct {
	Group  string `json:"grup"`
	Weight int    `json:"pes"`
}

// afer is a finding along its life: the proposals about the same thing until
// a reading proves it is over.
type afer struct {
	first, last projectes.Event
	answer      string
	solved      int // day, 0 while not
}

func comva(t projectes.Trajectory, store projectes.Store, repos []string, ls map[string][]lectura, day int) *ComVa {
	start := 0
	cycles := map[int]bool{}
	firstSeen := map[string]int{}
	end := -1
	c := &ComVa{Notice: Avis{Days: []int{}}, PerDay: []DiaVa{}}
	for i, e := range t.Events {
		if e.Day > day {
			break
		}
		end = i
		if e.Kind == projectes.KindMode {
			if start == 0 {
				start = e.Day
			}
			cycles[e.Day] = true
		}
		if e.Cycle == 0 || e.Kind == projectes.KindProposal || e.Kind == projectes.KindAction {
			continue
		}
		for _, h := range e.Obs {
			n, ok := store[h]
			if _, seen := firstSeen[n.ID]; !ok || seen {
				continue
			}
			switch n.Kind {
			case projectes.NodeCommit:
				c.Changes.Commits++
			case projectes.NodePR:
				c.Changes.PRs++
			case projectes.NodeRun:
				c.Changes.Runs++
			case projectes.NodeIssue:
				c.Changes.Issues++
			default:
				continue
			}
			firstSeen[n.ID] = e.Day
			c.Changes.Total++
		}
	}
	if start == 0 {
		return nil
	}
	c.Since, c.Days, c.ReadDays = date(start), day-start+1, len(cycles)
	for _, r := range repos {
		if len(ls[r]) > 0 {
			c.Read++
		}
	}

	found, solved := map[int]int{}, map[int]int{}
	for _, a := range afers(t.Events[:end+1], ls) {
		c.Findings.Total++
		found[a.first.Day]++
		switch a.answer {
		case projectes.AnswerYes:
			c.Findings.Yes++
		case projectes.AnswerLater:
			c.Findings.Later++
		case projectes.AnswerNoise:
			c.Findings.Noise++
		default:
			c.Findings.NoAnswer++
		}
		name := detectorName(a.first)
		if name == detect.CIRed || name == detect.PRStalled {
			c.Findings.Provable++
		}
		if a.solved > 0 {
			c.Findings.Solved++
			solved[a.solved]++
		}
		if name == detect.CIRed {
			switch since := atoi(a.first.Fields["since_day"]); {
			case since < start:
				c.Notice.Before++
			case !comencaClar(a.first, ls[projectes.RepoOf(a.first.Node)]):
				c.Notice.Unknown++
			default:
				c.Notice.Days = append(c.Notice.Days, a.first.Day-since)
			}
		}
	}

	news := map[int]int{}
	for _, d := range firstSeen {
		news[d]++
	}
	for d := max(start, day-maxPerDia+1); d <= day; d++ {
		c.PerDay = append(c.PerDay, DiaVa{Date: date(d), Read: cycles[d], Changes: news[d], Findings: found[d], Solved: solved[d]})
	}
	pref := projectes.Preferences(t, store, end)
	for g, w := range pref {
		c.Taste = append(c.Taste, Inclin{Group: g, Weight: w})
	}
	slices.SortFunc(c.Taste, func(a, b Inclin) int { return cmp.Compare(a.Group, b.Group) })
	return c
}

func detectorName(e projectes.Event) string {
	name, _, _ := strings.Cut(e.Detector, "/")
	return name
}

// afers follows each finding through the events and the readings, in order.
func afers(events []projectes.Event, ls map[string][]lectura) []*afer {
	var out []*afer
	open, bySeq := map[string]*afer{}, map[int]*afer{}
	// close ends a finding with the first reading after its last proposal,
	// and not after day, that proves it is over.
	closeBy := func(a *afer, day int) {
		for _, l := range ls[projectes.RepoOf(a.last.Node)] {
			if a.solved > 0 || l.day <= a.last.Day || l.day > day {
				continue
			}
			if s, _ := situacio(a.last, detectorName(a.last), l); s == arreglat {
				a.solved = l.day
			}
		}
	}
	last := 0
	for _, e := range events {
		last = e.Day
		switch e.Kind {
		case projectes.KindProposal:
			a := open[clau(e)]
			if a != nil {
				closeBy(a, e.Day)
			}
			if a == nil || a.solved > 0 {
				a = &afer{first: e}
				open[clau(e)] = a
				out = append(out, a)
			}
			a.last, bySeq[e.Seq] = e, a
		case projectes.KindAnswer:
			if a := bySeq[e.Ref]; a != nil {
				a.answer = e.Answer
			}
		}
	}
	for _, a := range out {
		closeBy(a, last)
	}
	return out
}

// comencaClar says that the first failure of a proposal of the CI is certain:
// in the reading that made it, the run before that failure passed.
func comencaClar(e projectes.Event, ls []lectura) bool {
	for _, l := range ls {
		if l.day != e.Day {
			continue
		}
		for _, w := range fluxos(l) {
			if strconv.Itoa(w.id) == e.Fields["workflow"] && w.falla && w.clar {
				return true
			}
		}
	}
	return false
}
