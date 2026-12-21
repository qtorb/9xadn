package detect_test

// The detectors of detectors-v1 (CTO66) on SYNTHETIC nodes.

import (
	"slices"
	"strconv"
	"testing"

	"github.com/qtorb/9xadn/detect"
	"github.com/qtorb/9xadn/projectes"
)

const (
	repo = "gh:sintetic/alfa"
	day  = 20808
	seed = 42
)

func run(id, rev string, created, conclusion, workflow int) projectes.Node {
	return projectes.Node{ID: repo + "/run/" + id, Kind: projectes.NodeRun, Rev: rev, Day: day,
		Attrs: map[string]int{"default_branch": 1, "created_day": created, "conclusion": conclusion, "workflow": workflow}}
}

func alert(n, sev, created int) projectes.Node {
	return projectes.Node{ID: repo + "/alert/" + strconv.Itoa(n), Kind: projectes.NodeAlert, Rev: "r", Day: day,
		Attrs: map[string]int{"open": 1, "severity": sev, "created_day": created}}
}

func pr(n, updated, draft int) projectes.Node {
	return projectes.Node{ID: repo + "/pr/" + strconv.Itoa(n), Kind: projectes.NodePR, Rev: "r" + strconv.Itoa(updated), Day: day,
		Attrs: map[string]int{"open": 1, "draft": draft, "updated_day": updated}}
}

func issue(n, updated int, paths ...string) projectes.Node {
	return projectes.Node{ID: repo + "/issue/" + strconv.Itoa(n), Kind: projectes.NodeIssue, Rev: "r", Day: day,
		Attrs: map[string]int{"open": 1, "updated_day": updated}, Paths: paths}
}

func commit(sha string, d int, paths ...string) projectes.Node {
	return projectes.Node{ID: repo + "/commit/" + sha, Kind: projectes.NodeCommit, Rev: sha, Day: day,
		Attrs: map[string]int{"day": d, "default_branch": 1}, Paths: paths}
}

func names(ps []detect.Proposal) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Detector+" "+p.Node)
	}
	return out
}

func TestDetectors(t *testing.T) {
	tb := detect.TableV1()
	for _, c := range []struct {
		name  string
		nodes []projectes.Node
		want  []string
	}{
		{"red ci since yesterday", []projectes.Node{run("1", "a", day-3, 0, 7), run("2", "b", day-1, 1, 7), run("3", "c", day, 1, 7)},
			[]string{"ci_vermell/1 " + repo + "/run/2"}},
		{"red ci today only", []projectes.Node{run("1", "a", day-3, 0, 7), run("2", "b", day, 1, 7)}, nil},
		{"green again", []projectes.Node{run("2", "b", day-2, 1, 7), run("3", "c", day-1, 0, 7)}, nil},
		{"other workflow red", []projectes.Node{run("2", "b", day-2, 1, 8), run("3", "c", day-1, 0, 7)},
			[]string{"ci_vermell/1 " + repo + "/run/2"}},
		{"cancelled is not red", []projectes.Node{run("2", "b", day-2, 2, 7)}, nil},
		{"alert high 2 days", []projectes.Node{alert(1, 3, day-2)}, []string{"alerta_dependencia/1 " + repo + "/alert/1"}},
		{"alert medium", []projectes.Node{alert(1, 2, day-9)}, nil},
		{"alert new", []projectes.Node{alert(1, 4, day-1)}, nil},
		{"pr stalled", []projectes.Node{pr(5, day-7, 0)}, []string{"pr_aturada/1 " + repo + "/pr/5"}},
		{"pr recent", []projectes.Node{pr(5, day-6, 0)}, nil},
		{"pr draft", []projectes.Node{pr(5, day-30, 1)}, nil},
		{"issue file changed after", []projectes.Node{issue(3, day-4, "a.go"), commit("aaaaaaaaaaaa", day-2, "a.go")},
			[]string{"issue_fitxer_canviat/1 " + repo + "/issue/3"}},
		{"issue updated after the commit", []projectes.Node{issue(3, day-1, "a.go"), commit("aaaaaaaaaaaa", day-2, "a.go")}, nil},
		{"commit too old", []projectes.Node{issue(3, day-20, "a.go"), commit("aaaaaaaaaaaa", day-8, "a.go")}, nil},
		{"other file", []projectes.Node{issue(3, day-4, "a.go"), commit("aaaaaaaaaaaa", day-2, "b.go")}, nil},
	} {
		if got := names(detect.Run(tb, c.nodes, day, 1, seed, nil)); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestLimitsAndOrder(t *testing.T) {
	tb := detect.TableV1()
	var nodes []projectes.Node
	for i := 1; i <= 6; i++ {
		nodes = append(nodes, pr(i, day-10, 0))
	}
	nodes = append(nodes, alert(9, 4, day-3))
	got := detect.Run(tb, nodes, day, 1, seed, nil)
	if len(got) != 3 || got[0].Detector != "alerta_dependencia/1" {
		t.Fatalf("got %v", names(got))
	}
	// The order within a priority comes from the seed and the cycle, and is
	// the same every time.
	rev := slices.Clone(nodes)
	slices.Reverse(rev)
	again := detect.Run(tb, rev, day, 1, seed, nil)
	if !slices.Equal(names(got), names(again)) {
		t.Fatal("order depends on the reading order")
	}
	differs := false
	for c := 2; c < 20 && !differs; c++ {
		differs = !slices.Equal(names(got), names(detect.Run(tb, nodes, day, c, seed, nil)))
	}
	if !differs {
		t.Fatal("the cycle never changes the order")
	}
	// The last reading of a node counts.
	stale := []projectes.Node{pr(5, day-10, 0), pr(5, day, 0)}
	if got := detect.Run(tb, stale, day, 1, seed, nil); len(got) != 0 {
		t.Fatalf("an older reading counted: %v", names(got))
	}
}

func TestSilence(t *testing.T) {
	tb := detect.TableV1()
	n := pr(5, day-10, 0)
	node := n.ID
	for _, c := range []struct {
		name   string
		past   detect.Past
		day    int
		silent bool
	}{
		{"repeat within 7 days", detect.Past{Day: day - 6, Detector: "pr_aturada/1", Node: node, Rev: n.Rev}, day, true},
		{"repeat after 7 days", detect.Past{Day: day - 7, Detector: "pr_aturada/1", Node: node, Rev: n.Rev}, day, false},
		{"changed since", detect.Past{Day: day - 1, Detector: "pr_aturada/1", Node: node, Rev: "old"}, day, false},
		{"soroll 29 days", detect.Past{Day: day - 29, Detector: "pr_aturada/1", Node: node, Rev: "old", Answer: projectes.AnswerNoise}, day, true},
		{"soroll 30 days", detect.Past{Day: day - 30, Detector: "pr_aturada/1", Node: node, Answer: projectes.AnswerNoise}, day, false},
		{"no_ara 6 days", detect.Past{Day: day - 6, Detector: "pr_aturada/1", Node: node, Rev: "old", Answer: projectes.AnswerLater}, day, true},
		{"no_ara 7 days", detect.Past{Day: day - 7, Detector: "pr_aturada/1", Node: node, Rev: n.Rev, Answer: projectes.AnswerLater}, day, false},
		{"si same rev", detect.Past{Day: day - 90, Detector: "pr_aturada/1", Node: node, Rev: n.Rev, Answer: projectes.AnswerYes}, day, true},
		{"si changed", detect.Past{Day: day - 1, Detector: "pr_aturada/1", Node: node, Rev: "old", Answer: projectes.AnswerYes}, day, false},
		{"other detector", detect.Past{Day: day - 1, Detector: "ci_vermell/1", Node: node, Rev: n.Rev, Answer: projectes.AnswerNoise}, day, false},
	} {
		got := detect.Run(tb, []projectes.Node{n}, c.day, 2, seed, []detect.Past{c.past})
		if (len(got) == 0) != c.silent {
			t.Errorf("%s: %v", c.name, names(got))
		}
	}
}

func TestHash(t *testing.T) {
	h := detect.Hash(detect.TableV1())
	if tb, ok := detect.ByHash(h); !ok || tb.Name != "detectors-v1" {
		t.Fatal("ByHash")
	}
	other := detect.TableV1()
	other.Detectors[3].Days = 8
	if detect.Hash(other) == h {
		t.Fatal("a new threshold kept the hash")
	}
	if _, ok := detect.ByHash(detect.Hash(other)); ok {
		t.Fatal("an unknown table was found")
	}
}
