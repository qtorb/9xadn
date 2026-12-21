package projectes_test

// Tests of the contract v2 (doc 26 §1.1–§1.4, E14a). Every repository, issue
// and file here is SYNTHETIC.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/projectes"
)

const repo = "gh:sintetic/alfa"

func node(t *testing.T, n projectes.Node) projectes.Node {
	t.Helper()
	if err := projectes.ValidateNode(n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDayDate(t *testing.T) {
	for _, d := range []string{"1970-01-01", "2026-12-21", "2000-02-29", "2100-03-01"} {
		day := projectes.Day(d + "T23:59:59Z")
		if projectes.Date(day) != d+"T00:00:00Z" {
			t.Errorf("%s → %d → %s", d, day, projectes.Date(day))
		}
	}
	if projectes.Day("2026-12-19T04:00:00Z") != 20806 {
		t.Fatal("day of 2026-12-19 is 20806, as in xen-run")
	}
	for _, bad := range []string{"", "ahir", "2026-13-01T00:00:00Z", "2026-02-30T00:00:00Z", "2026-1x-01T00:00:00Z"} {
		if projectes.Day(bad) > 0 {
			t.Errorf("%q gave a day", bad)
		}
	}
}

func TestNodeStrict(t *testing.T) {
	n := node(t, projectes.Node{ID: repo + "/issue/3", Kind: projectes.NodeIssue, Rev: "r", Day: 1, Title: "t",
		Attrs: map[string]int{"open": 1}, Paths: []string{"a.go", "src/b.go"}, Marker: "0123456789ab"})
	raw, err := projectes.EncodeNode(n)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := projectes.ParseNode(raw); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string][]byte{
		"unknown field": bytes.Replace(raw, []byte(`{"ID"`), []byte(`{"Body":"x","ID"`), 1),
		"not canonical": bytes.Replace(raw, []byte(`{"ID"`), []byte(`{ "ID"`), 1),
		"two values":    append(slices.Clone(raw), []byte(" {}")...),
	} {
		if _, err := projectes.ParseNode(bad); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	for name, change := range map[string]func(*projectes.Node){
		"kind":              func(n *projectes.Node) { n.Kind = projectes.NodePR },
		"upper id":          func(n *projectes.Node) { n.ID = "gh:Sintetic/alfa/issue/3" },
		"attribute":         func(n *projectes.Node) { n.Attrs = map[string]int{"severity": 4} },
		"no attributes":     func(n *projectes.Node) { n.Attrs = nil },
		"negative":          func(n *projectes.Node) { n.Attrs = map[string]int{"open": -1} },
		"paths unsorted":    func(n *projectes.Node) { n.Paths = []string{"z", "a"} },
		"path up":           func(n *projectes.Node) { n.Paths = []string{"../x"} },
		"path absolute":     func(n *projectes.Node) { n.Paths = []string{"/etc/passwd"} },
		"marker":            func(n *projectes.Node) { n.Marker = "XYZ" },
		"control in title":  func(n *projectes.Node) { n.Title = "a\x1bb" },
		"format in title":   func(n *projectes.Node) { n.Title = "a\u202eb" },
		"edge to other":     func(n *projectes.Node) { n.Edges = []projectes.Edge{{Rel: "te_pr", To: "gh:sintetic/beta/pr/1"}} },
		"in without expand": func(n *projectes.Node) { n.In = []string{repo} },
	} {
		m := n
		m.Attrs = map[string]int{"open": 1}
		change(&m)
		if err := projectes.ValidateNode(m); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestTranslation(t *testing.T) {
	d := projectes.Day("2026-12-21T00:00:00Z")
	c, err := projectes.Commit(repo, d, []byte(`{"sha":"1111111111111111111111111111111111111111","commit":{"committer":{"date":"2026-12-20T10:00:00Z"}},
		"files":[{"filename":"src/b.go","patch":"@@ SINTÈTIC"},{"filename":"../fora","patch":"x"},{"filename":"a.go"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != repo+"/commit/111111111111" || !slices.Equal(c.Paths, []string{"a.go", "src/b.go"}) || c.Attrs["day"] != d-1 {
		t.Fatalf("commit %+v", c)
	}
	if raw, _ := projectes.EncodeNode(c); bytes.Contains(raw, []byte("@@")) || bytes.Contains(raw, []byte("patch")) {
		t.Fatal("a patch reached the node")
	}
	is, err := projectes.Issues(repo, d, c.Paths, []byte(`[
		{"number":3,"title":"Falla\u0000 a src/b.go\u001b[31m","body":"Mira a.go, src/b.go i /etc/passwd.\nCOS SINTÈTIC\nxen-proposta: 0123456789ab\r","state":"open","created_at":"2026-12-01T00:00:00Z","updated_at":"2026-12-19T00:00:00Z"},
		{"number":4,"title":"PR","pull_request":{},"state":"open"},
		{"number":5,"title":"x","body":"no xen-proposta: 0123456789ab al mig","state":"closed"}]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(is) != 2 || is[0].ID != repo+"/issue/3" || is[1].ID != repo+"/issue/5" {
		t.Fatalf("issues %+v", is)
	}
	if !slices.Equal(is[0].Paths, []string{"a.go", "src/b.go"}) || is[0].Marker != "0123456789ab" || is[1].Marker != "" || is[1].Attrs["open"] != 0 {
		t.Fatalf("issue 3 %+v, issue 5 %+v", is[0], is[1])
	}
	if strings.ContainsAny(is[0].Title, "\x00\x1b") {
		t.Fatalf("title %q", is[0].Title)
	}
	for _, n := range is {
		raw, _ := projectes.EncodeNode(n)
		if bytes.Contains(raw, []byte("COS SINTÈTIC")) || bytes.Contains(raw, []byte("passwd")) {
			t.Fatal("the body reached the node")
		}
	}
	runs, err := projectes.Runs(repo, "main", d, []byte(`{"workflow_runs":[
		{"id":1,"head_branch":"main","status":"completed","conclusion":"failure","workflow_id":7},
		{"id":2,"head_branch":"dev","status":"completed","conclusion":"success","workflow_id":7},
		{"id":3,"head_branch":"main","status":"in_progress","workflow_id":7},
		{"id":4,"head_branch":"main","status":"completed","conclusion":"cancelled","workflow_id":8}]}`))
	if err != nil {
		t.Fatal(err)
	}
	got := []int{}
	for _, r := range runs {
		c, done := r.Attrs["conclusion"]
		if !done {
			c = -1
		}
		got = append(got, r.Attrs["default_branch"], c)
	}
	if !slices.Equal(got, []int{1, 1, 0, 0, 1, -1, 1, 2}) {
		t.Fatalf("runs %v", got)
	}
	if _, _, err := projectes.Repo(repo, d, "", []byte(`{"full_name":"sintetic/beta","default_branch":"main"}`)); err == nil {
		t.Fatal("a repo answered for another one")
	}
	for _, bad := range []string{`{`, `[]`, `[{"number":1,"title":"x","state":"open","updated_at":"2026-12-01T00:00:00Z"}] x`} {
		if _, err := projectes.Pulls(repo, d, []byte(bad)); err == nil && bad != `[]` {
			t.Errorf("%q accepted", bad)
		}
	}
	as, err := projectes.Alerts(repo, d, []byte(`[{"number":1,"state":"open","security_advisory":{"severity":"critical"},"security_vulnerability":{"package":{"name":"paquet"}}}]`))
	if err != nil || as[0].Attrs["severity"] != 4 || as[0].Title != "paquet" {
		t.Fatalf("alerts %+v %v", as, err)
	}
}

// vector reads the trajectory of the vector v2 and its nodes.
func vector(t testing.TB) (projectes.Trajectory, projectes.Store, []byte) {
	t.Helper()
	dir := filepath.Join("..", "app", "testdata", "trajectory-v2", "journal", "00000000-0000-4000-8000-000000000000")
	raw, err := os.ReadFile(filepath.Join(dir, "trajectory.json"))
	if err != nil {
		t.Fatal(err)
	}
	store := projectes.Store{}
	files, _ := filepath.Glob(filepath.Join(dir, "obs", "*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		n, err := projectes.ParseNode(b)
		if err != nil {
			t.Fatal(err)
		}
		store[projectes.NodeHash(n)] = n
	}
	tr, _, err := projectes.Parse(raw, store)
	if err != nil {
		t.Fatal(err)
	}
	return tr, store, raw
}

func TestValidate(t *testing.T) {
	tr, store, raw := vector(t)
	s, err := projectes.Validate(tr, store)
	if err != nil || s.Cycle != 2 || len(s.Proposals) != 4 || len(s.Answers) != 2 || len(s.Actions) != 1 {
		t.Fatalf("state %+v %v", s, err)
	}
	if bad := bytes.Replace(raw, []byte(`"Graph":"projectes"`), []byte(`"Graph":"projectes","Host":"vps"`), 1); bytes.Equal(bad, raw) {
		t.Fatal("no header to change")
	} else if _, _, err := projectes.Parse(bad, store); err == nil {
		t.Fatal("an unknown header field was accepted")
	}
	find := func(tr projectes.Trajectory, kind string) int {
		for i, e := range tr.Events {
			if e.Kind == kind {
				return i
			}
		}
		t.Fatalf("no %s", kind)
		return 0
	}
	last := func(tr projectes.Trajectory, kind string) int {
		for i := len(tr.Events) - 1; i >= 0; i-- {
			if tr.Events[i].Kind == kind {
				return i
			}
		}
		t.Fatalf("no %s", kind)
		return 0
	}
	step := func(tr *projectes.Trajectory) *projectes.Event { return &tr.Events[find(*tr, projectes.KindStep)] }
	for name, change := range map[string]func(*projectes.Trajectory){
		"unknown mode":       func(tr *projectes.Trajectory) { tr.Events[0].Mode = "atzar" },
		"walk in llista":     func(tr *projectes.Trajectory) { tr.Events[last(*tr, projectes.KindMode)].Mode = projectes.ModeList },
		"step to itself":     func(tr *projectes.Trajectory) { step(tr).To = step(tr).From },
		"step to no node":    func(tr *projectes.Trajectory) { step(tr).To = "gh:sintetic/alfa/issue/999" },
		"step via unknown":   func(tr *projectes.Trajectory) { step(tr).Via = "segueix" },
		"step without dir":   func(tr *projectes.Trajectory) { step(tr).Dir = 0 },
		"step without score": func(tr *projectes.Trajectory) { step(tr).Score = nil },
		"more ties than cands": func(tr *projectes.Trajectory) {
			step(tr).Ties = step(tr).Cands + 1
		},
		"step with no request": func(tr *projectes.Trajectory) {
			if e := step(tr); len(e.Req) > 0 {
				e.Req[0] = 0
			} else {
				e.Req = []int{0}
			}
		},
		"step reason": func(tr *projectes.Trajectory) { step(tr).Reason = "cansat" },
		"accio in other repo": func(tr *projectes.Trajectory) {
			tr.Events[find(*tr, projectes.KindAction)].Node = "gh:sintetic/beta/issue/60"
		},
		"accio of an encarrec in cycle": func(tr *projectes.Trajectory) {
			tr.Events[find(*tr, projectes.KindAction)].Ref = tr.Events[find(*tr, projectes.KindAnswer)+1].Ref
		},
		"fet of an issue proposal": func(tr *projectes.Trajectory) {
			i := find(*tr, projectes.KindAnswer)
			tr.Events[i].Kind, tr.Events[i].Answer, tr.Events[i].By = projectes.KindAction, "", "person"
			tr.Events[i+1].Ref = tr.Events[i].Ref
			tr.Events[i+1].Answer = projectes.AnswerYes
		},
		"marker":           func(tr *projectes.Trajectory) { tr.Events[find(*tr, projectes.KindProposal)].Marker = "000000000000" },
		"model in a field": func(tr *projectes.Trajectory) { tr.Events[find(*tr, projectes.KindProposal)].Fields["model"] = "x" },
		"free text field": func(tr *projectes.Trajectory) {
			tr.Events[find(*tr, projectes.KindProposal)].Fields["alert"] = "hola món"
		},
		"step in llista": func(tr *projectes.Trajectory) { tr.Events[1].From = repo },
		"reason":         func(tr *projectes.Trajectory) { tr.Events[1].Reason = "cansat" },
		"failure text": func(tr *projectes.Trajectory) {
			tr.Events[find(*tr, projectes.KindFailure)].Err = "HTTP 404 token ghp_x"
		},
		"over budget": func(tr *projectes.Trajectory) { tr.Events[0].Budget = 3 },
		"answer twice": func(tr *projectes.Trajectory) {
			a := tr.Events[find(*tr, projectes.KindAnswer)]
			tr.Events = slices.Insert(tr.Events, find(*tr, projectes.KindAnswer)+1, a)
			for i := range tr.Events {
				tr.Events[i].Seq = i + 1
			}
		},
		"answer in cycle": func(tr *projectes.Trajectory) { tr.Events[find(*tr, projectes.KindAnswer)].Cycle = 1 },
		"bad answer":      func(tr *projectes.Trajectory) { tr.Events[find(*tr, projectes.KindAnswer)].Answer = "potser" },
		"action without si": func(tr *projectes.Trajectory) {
			i := find(*tr, projectes.KindAnswer)
			tr.Events[i].Kind, tr.Events[i].Answer, tr.Events[i].By = projectes.KindAction, "", "person"
		},
		"source outside": func(tr *projectes.Trajectory) { tr.Sources = []string{"github:sintetic/alfa"} },
		"anchor text":    func(tr *projectes.Trajectory) { tr.Anchors[0].Text = "una altra cosa" },
		"dna":            func(tr *projectes.Trajectory) { tr.DNA[0] = 101 },
		"unknown kind":   func(tr *projectes.Trajectory) { tr.Events[1].Kind = "troballa" },
	} {
		var c projectes.Trajectory
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatal(err)
		}
		change(&c)
		if _, err := projectes.Validate(c, store); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	// A node outside the store, or changed, is refused.
	for h, n := range store {
		m := maps(store)
		n.Title += "x"
		m[h] = n
		if _, err := projectes.Validate(tr, m); err == nil {
			t.Fatal("a changed node was accepted")
		}
		delete(m, h)
		if _, err := projectes.Validate(tr, m); err == nil {
			t.Fatal("a missing node was accepted")
		}
		break
	}
}

func maps(s projectes.Store) projectes.Store {
	out := projectes.Store{}
	for k, v := range s {
		out[k] = v
	}
	return out
}

func TestMarker(t *testing.T) {
	a := projectes.MarkerOf("00000000-0000-4000-8000-000000000000", 5)
	if len(a) != 12 || a == projectes.MarkerOf("00000000-0000-4000-8000-000000000000", 6) || a == projectes.MarkerOf("00000000-0000-4000-8000-000000000001", 5) {
		t.Fatal("marker")
	}
}
