package projectes

import "github.com/qtorb/9xadn/explore"

// Rules is the table projectes-v1 (doc 26 §1.5). Every number the cycle
// uses lives here, and its hash goes in the header. The agenda part (E14b)
// is in the table already so that the hash of a Xen made with E14a does not
// change when the agenda arrives (BUILDER167).
type Rules struct {
	Name     string
	Revision int

	Budget       int // requests to GitHub per cycle; a 304 counts too
	Steps        int // agenda: steps per cycle
	MaxFound     int // 0: the engine makes no troballes, the detectors propose
	MaxProposals int

	// Mode llista: per repo of Sources and in this order (§1.5).
	List        []string
	ListDays    int // commits and issues of the last N days
	ListCommits int // commits read with their files
	PerPage     int // one page of each list

	// Agenda (E14b): the v1 algorithm with these components.
	RelDecay                             int // Rel = 100 − RelDecay·(days since updated_day), at least 0
	Relations                            []Relation
	PrefYes                              int // thousandths of PrefMax that a si adds to the group (CTO35)
	PrefLater                            int // no_ara
	PrefNoise                            int // soroll
	PrefMax                              int
	PrefOblit                            int
	RepUnit                              int
	RepWindow                            int
	WNov, WRel, WStr, WPref, WCont, WRep explore.Formula
	StepMin, NovMin, BacksMax            explore.Formula
}

// Relation is one relation the agenda can follow, with its strength (Str).
type Relation struct {
	Rel    string
	Group  string
	Weight int
}

// List items of the mode llista.
const (
	ListRepo    = "repo"
	ListRuns    = "execucions"
	ListCommits = "commits"
	ListPulls   = "prs"
	ListIssues  = "issues"
	ListAlerts  = "alertes"
)

// RulesV1 returns the table projectes-v1. The formulas are those of the
// explore v1 table; the relation strengths are the Builder's (BUILDER167),
// for the CTO to confirm before the first real cycle.
func RulesV1() Rules {
	v := explore.RulesV1()
	return Rules{
		Name: "projectes-v1", Revision: 1,
		Budget: 40, Steps: 12, MaxFound: 0, MaxProposals: MaxProposals,
		List:     []string{ListRepo, ListRuns, ListCommits, ListPulls, ListIssues, ListAlerts},
		ListDays: 7, ListCommits: 5, PerPage: 30,
		RelDecay: 10,
		Relations: []Relation{
			{"te_issue", "feina", 70},
			{"te_pr", "feina", 80},
			{"cita_fitxer", "feina", 60},
			{"te_execucio", "ci", 90},
			{"execucio_de", "ci", 50},
			{"te_alerta", "dependencies", 90},
			{"te_commit", "canvis", 60},
			{"toca_fitxer", "canvis", 50},
		},
		PrefYes: 250, PrefLater: 0, PrefNoise: -250, PrefMax: 1000, PrefOblit: v.PrefOblit,
		RepUnit: v.RepUnit, RepWindow: v.RepWindow,
		WNov: v.WNov, WRel: v.WRel, WStr: v.WStr, WPref: v.WPref, WCont: v.WCont, WRep: v.WRep,
		StepMin: v.StepMin, NovMin: v.NovMin, BacksMax: v.BacksMax,
	}
}
