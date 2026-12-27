package vista_test

import (
	"reflect"
	"testing"

	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

// proposa adds a proposal by hand: the fixture proposes each node only once.
func (d *diari) proposa(day int, detector, node string, fields map[string]string) int {
	return d.add(projectes.Event{Day: day, Cycle: d.cycle, Kind: projectes.KindProposal, Detector: detector, Node: node, Fields: fields})
}

func (d *diari) respon(day, seq int, answer string) {
	d.add(projectes.Event{Day: day, Kind: projectes.KindAnswer, Ref: seq, Answer: answer})
}

// Before the first cycle there is nothing to count, and on day one the counts
// are those of what was read, with what failed before set apart.
func TestComVaPrimerDia(t *testing.T) {
	d := nouDiari()
	if v := d.vista(day); v.ComVa != nil {
		t.Fatalf("no cycle: %+v", v.ComVa)
	}
	d.cicle(day, false, run(1, day-3, 0), run(2, day-2, 1), pr(4, day-8), commit(1, day), commit(2, day-9))
	c := d.vista(day).ComVa
	want := vista.ComVa{Since: "2026-12-21", Days: 1, ReadDays: 1, Read: 1,
		Changes:  vista.Canvis{Total: 5, Commits: 2, PRs: 1, Runs: 2},
		Findings: vista.Balanc{Total: 2, NoAnswer: 2, Provable: 2},
		Notice:   vista.Avis{Days: []int{}, Before: 1},
		PerDay:   []vista.DiaVa{{Date: "2026-12-21", Read: true, Changes: 5, Findings: 2}}}
	if !reflect.DeepEqual(*c, want) {
		t.Fatalf("%+v", *c)
	}
}

// Along the days: a thing read twice counts once, a day without a cycle is
// said, a solved finding counts on the day a reading proves it, and a failure
// that began with the organism there gives its days.
func TestComVaDies(t *testing.T) {
	d := nouDiari()
	d.cicle(day, false, run(1, day, 0), pr(4, day-8))
	d.cicle(day+2, false, run(1, day, 0), run(2, day+1, 1), pr(4, day-8))
	d.cicle(day+3, false, run(2, day+1, 1), run(3, day+3, 0))
	c := d.vista(day + 3).ComVa
	if c.Days != 4 || c.ReadDays != 3 || c.Changes.Total != 4 || !reflect.DeepEqual(c.Notice, vista.Avis{Days: []int{1}}) {
		t.Fatalf("%+v", c)
	}
	if c.Findings != (vista.Balanc{Total: 2, NoAnswer: 2, Solved: 2, Provable: 2}) {
		t.Fatalf("%+v", c.Findings)
	}
	want := []vista.DiaVa{{Date: "2026-12-21", Read: true, Changes: 2, Findings: 1}, {Date: "2026-12-22"},
		{Date: "2026-12-23", Read: true, Changes: 1, Findings: 1}, {Date: "2026-12-24", Read: true, Changes: 1, Solved: 2}}
	if !reflect.DeepEqual(c.PerDay, want) {
		t.Fatalf("%+v", c.PerDay)
	}
	// The view of an earlier day does not know what came after.
	if c := d.vista(day + 2).ComVa; c.Findings.Solved != 0 || c.Days != 3 || len(c.PerDay) != 3 {
		t.Fatalf("day three: %+v", c)
	}
}

// The first failure is not certain when no run that passed was read before
// it, or when a cancelled run hides an older failure: no days are given.
func TestComVaNoSeSap(t *testing.T) {
	for name, runs := range map[string][]projectes.Node{
		"cap de bona": {run(2, day+1, 1)},
		"cancel·lada": {run(1, day, 1), run(2, day, 2), run(3, day+1, 1)},
	} {
		d := nouDiari()
		d.cicle(day, false)
		d.cicle(day+2, false, runs...)
		if c := d.vista(day + 2).ComVa; !reflect.DeepEqual(c.Notice, vista.Avis{Days: []int{}, Unknown: 1}) {
			t.Fatalf("%s: %+v", name, c.Notice)
		}
	}
}

// The same problem proposed again is one finding, with its last answer; one
// that was over and came back is another.
func TestComVaMateixaTroballa(t *testing.T) {
	d := nouDiari()
	ci := func(since string) map[string]string { return map[string]string{"workflow": "7", "since_day": since} }
	d.cicle(day, false, run(1, day, 0))
	d.cicle(day+2, false, run(1, day, 0), run(2, day+1, 1))
	seq := len(d.t.Events)
	d.respon(day+2, seq, projectes.AnswerLater)
	d.cicle(day+9, false, run(2, day+1, 1))
	d.proposa(day+9, "ci_vermell/1", alfa+"/run/2", ci("20809"))
	d.respon(day+9, len(d.t.Events), projectes.AnswerNoise)
	if c := d.vista(day + 9).ComVa; c.Findings != (vista.Balanc{Total: 1, Noise: 1, Provable: 1}) {
		t.Fatalf("while it lasts: %+v", c.Findings)
	}
	d.cicle(day+10, false, run(3, day+10, 0))
	d.cicle(day+12, false, run(3, day+10, 0), run(4, day+11, 1))
	c := d.vista(day + 12).ComVa
	if c.Findings != (vista.Balanc{Total: 2, Noise: 1, NoAnswer: 1, Solved: 1, Provable: 2}) || !reflect.DeepEqual(c.Notice.Days, []int{1, 1}) {
		t.Fatalf("back again: %+v %+v", c.Findings, c.Notice)
	}
	if len(c.Taste) != 1 || c.Taste[0].Group != "ci" || c.Taste[0].Weight >= 0 {
		t.Fatalf("criteri: %+v", c.Taste)
	}
}

// An issue that cites a changed file cannot be proved over, and a reading
// that failed in part proves nothing.
func TestComVaNoComprovable(t *testing.T) {
	d := nouDiari()
	d.cicle(day, false, pr(4, day-8))
	d.proposa(day, "issue_fitxer_canviat/1", alfa+"/issue/9", map[string]string{"issue": alfa + "/issue/9"})
	d.cicle(day+1, true)
	if c := d.vista(day + 1).ComVa; c.Findings != (vista.Balanc{Total: 2, NoAnswer: 2, Provable: 1}) {
		t.Fatalf("%+v", c.Findings)
	}
}

// The list of days has an end; the totals do not.
func TestComVaTopall(t *testing.T) {
	d := nouDiari()
	d.cicle(day, false, commit(1, day))
	c := d.vista(day + 199).ComVa
	if c.Days != 200 || len(c.PerDay) != 90 || c.Changes.Total != 1 || c.PerDay[0].Read {
		t.Fatalf("%d %d %+v", c.Days, len(c.PerDay), c.Changes)
	}
}
