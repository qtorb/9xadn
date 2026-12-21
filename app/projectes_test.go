package app_test

// Tests of the Xen over projects (E14a) with the files journal and a
// SYNTHETIC source: the repositories, issues and alerts below are invented.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/app"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

type today int

func (d today) Today() int { return int(d) }

// synth is a synthetic GitHub: a map from request key to answer.
type synth map[string]font.Response

func (s synth) Get(_ context.Context, q font.Request) (font.Response, error) {
	r, ok := s[q.Key()]
	if !ok {
		return font.Response{}, font.ErrNotRecorded
	}
	return r, nil
}

func ts(day int) string { return projectes.Date(day) + "T10:00:00Z" }

func js(t testing.TB, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type obj = map[string]any

const (
	sha1 = "1111111111111111111111111111111111111111"
	sha2 = "2222222222222222222222222222222222222222"
	sha3 = "3333333333333333333333333333333333333333"
)

// world returns a synthetic source with its facts dated around day d, as
// asked on day d+after: in sintetic/alfa a red CI, a critical alert, an issue
// citing a file changed the day before d and a stalled PR; sintetic/beta is
// quiet and has no alerts route (a failure).
func world(t testing.TB, d int, after ...int) synth {
	since := projectes.Date(d - 7)
	if len(after) == 1 {
		since = projectes.Date(d + after[0] - 7)
	}
	s := synth{}
	put := func(q font.Request, v any) { s[q.Key()] = font.Response{Body: js(t, v), ETag: `W/"e"`} }
	list := func(path string, kv ...string) font.Request {
		q := font.Request{Path: path}.With("per_page", "30")
		for i := 0; i < len(kv); i += 2 {
			q = q.With(kv[i], kv[i+1])
		}
		return q
	}
	for _, repo := range []string{"sintetic/alfa", "sintetic/beta"} {
		base := "/repos/" + repo
		put(font.Request{Path: base}, obj{"full_name": repo, "default_branch": "main", "open_issues_count": 2})
		put(list(base+"/pulls", "state", "open"), []obj{})
		put(list(base+"/issues", "state", "open", "since", since), []obj{})
		put(list(base+"/actions/runs", "branch", "main"), obj{"workflow_runs": []obj{}})
		put(list(base+"/commits", "since", since), []obj{})
	}
	a := "/repos/sintetic/alfa"
	put(list(a+"/actions/runs", "branch", "main"), obj{"workflow_runs": []obj{
		{"id": 30, "name": "ci", "head_branch": "main", "status": "completed", "conclusion": "failure", "workflow_id": 7, "created_at": ts(d - 1), "updated_at": ts(d - 1)},
		{"id": 20, "name": "ci", "head_branch": "main", "status": "completed", "conclusion": "failure", "workflow_id": 7, "created_at": ts(d - 3), "updated_at": ts(d - 3)},
		{"id": 10, "name": "ci", "head_branch": "main", "status": "completed", "conclusion": "success", "workflow_id": 7, "created_at": ts(d - 5), "updated_at": ts(d - 5)},
	}})
	put(list(a+"/commits", "since", since), []obj{
		{"sha": sha1, "commit": obj{"committer": obj{"date": ts(d - 1)}}},
		{"sha": sha2, "commit": obj{"committer": obj{"date": ts(d - 4)}}},
	})
	put(font.Request{Path: a + "/commits/" + sha1}, obj{"sha": sha1, "commit": obj{"committer": obj{"date": ts(d - 1)}},
		"files": []obj{{"filename": "src/parser.go", "patch": "@@ -1 +1 @@ SINTÈTIC: mai es desa"}}})
	put(font.Request{Path: a + "/commits/" + sha2}, obj{"sha": sha2, "commit": obj{"committer": obj{"date": ts(d - 4)}},
		"files": []obj{{"filename": "README.md", "patch": "SINTÈTIC"}}})
	put(list(a+"/pulls", "state", "open"), []obj{
		{"number": 5, "title": "PR sintètica", "state": "open", "draft": false, "created_at": ts(d - 20), "updated_at": ts(d - 10)},
	})
	put(list(a+"/issues", "state", "open", "since", since), []obj{
		{"number": 3, "title": "Issue sintètica", "body": "Falla a src/parser.go i a /etc/passwd.\nCOS SINTÈTIC QUE NO ES DESA", "state": "open",
			"comments": 1, "created_at": ts(d - 6), "updated_at": ts(d - 2)},
		{"number": 5, "title": "PR sintètica", "pull_request": obj{}, "state": "open", "created_at": ts(d - 20), "updated_at": ts(d - 10)},
	})
	put(list(a+"/dependabot/alerts", "state", "open"), []obj{
		{"number": 1, "state": "open", "created_at": ts(d - 5), "updated_at": ts(d - 5),
			"security_advisory": obj{"severity": "critical"}, "security_vulnerability": obj{"package": obj{"name": "paquet-sintetic"}}},
	})
	// What the agenda reads to expand a PR or a run (E14b).
	put(list(a+"/pulls/5/files"), []obj{{"filename": "src/parser.go", "patch": "@@ SINTÈTIC"}, {"filename": "docs/guia.md"}})
	for id, sha := range map[string]string{"30": sha1, "20": sha2, "10": sha3} {
		put(font.Request{Path: a + "/actions/runs/" + id}, obj{"id": json.Number(id), "head_sha": sha, "name": "ci"})
	}
	put(font.Request{Path: a + "/commits/" + sha3}, obj{"sha": sha3, "commit": obj{"committer": obj{"date": ts(d - 5)}},
		"files": []obj{{"filename": "src/parser.go"}, {"filename": "go.mod"}}})
	return s
}

var day0 = projectes.Day("2026-12-21T00:00:00Z")

// zeros is a reader of zeros: a fixed XenID and DNA, for tests only.
type zeros struct{}

func (zeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

func newProjectes(t testing.TB, sources ...string) (*files.Journal, string, string) {
	t.Helper()
	dir := t.TempDir()
	j, err := files.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := app.CrearProjectes(j, zeros{}, sources)
	if err != nil {
		t.Fatal(err)
	}
	return j, tr.XenID, dir
}

func TestCrearProjectes(t *testing.T) {
	j, id, _ := newProjectes(t, "github:sintetic/beta", "github:sintetic/alfa", "github:sintetic/alfa")
	tr, store, _, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tr.Sources, []string{"github:sintetic/alfa", "github:sintetic/beta"}) || len(tr.Anchors) != 2 || len(store) != 0 {
		t.Fatalf("sources %v anchors %v", tr.Sources, tr.Anchors)
	}
	for _, bad := range [][]string{nil, {"github:Sintetic/Alfa/x"}, {"wikidata:Q1"}, {"github:../x"}} {
		if _, err := app.CrearProjectes(j, zeros{}, bad); !errors.Is(err, app.ErrNoSources) {
			t.Errorf("%v: %v", bad, err)
		}
	}
}

func TestCicleLlista(t *testing.T) {
	j, id, dir := newProjectes(t, "github:sintetic/alfa", "github:sintetic/beta")
	res, err := app.CicleLlista(ctx, j, world(t, day0), today(day0), id)
	if err != nil {
		t.Fatal(err)
	}
	// alfa: repo, runs, commits, 2 details, pulls, issues, alerts = 8;
	// beta: repo, runs, commits, pulls, issues, alerts (failure) = 6.
	if res.Requests != 14 || res.Failures != 1 || res.Cycle != 1 {
		t.Fatalf("requests %d failures %d cycle %d", res.Requests, res.Failures, res.Cycle)
	}
	var got []string
	for _, p := range res.Proposals {
		got = append(got, p.Detector+" "+p.Node)
	}
	want := []string{
		"ci_vermell/1 gh:sintetic/alfa/run/20",
		"alerta_dependencia/1 gh:sintetic/alfa/alert/1",
		"issue_fitxer_canviat/1 gh:sintetic/alfa/issue/3",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("proposals\n got %v\nwant %v", got, want)
	}
	tr, store, _, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range res.Proposals {
		if p.Marker != projectes.MarkerOf(id, p.Seq) {
			t.Errorf("marker of %d", p.Seq)
		}
	}
	last := tr.Events[len(tr.Events)-4]
	if last.Kind != projectes.KindFailure || last.Node != "gh:sintetic/beta" || last.Err != "no_gravat" {
		t.Errorf("failure event %+v", last)
	}
	// The issue keeps the file it cites that the cycle saw, not /etc/passwd;
	// neither its body nor any patch reaches the journal.
	for _, n := range store {
		if n.ID == "gh:sintetic/alfa/issue/3" && !slices.Equal(n.Paths, []string{"src/parser.go"}) {
			t.Errorf("issue paths %v", n.Paths)
		}
	}
	raw := dump(t, dir)
	for _, secret := range []string{"SINTÈTIC", "passwd", "@@"} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Errorf("%q reached the journal", secret)
		}
	}
	rep, err := app.VerificarV2(j, id)
	if err != nil || rep.Cycles != 1 || rep.Proposals != 3 {
		t.Fatalf("verify %+v %v", rep, err)
	}
	// The same day again: nothing is written.
	again, err := app.CicleLlista(ctx, j, world(t, day0), today(day0), id)
	if err != nil || !again.Skipped {
		t.Fatalf("second cycle of the day %+v %v", again, err)
	}
}

// dump concatenates every file of the journal directory.
func dump(t testing.TB, dir string) []byte {
	t.Helper()
	var out []byte
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		out = append(out, b...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCicleLlistaRepeat(t *testing.T) {
	j, id, _ := newProjectes(t, "github:sintetic/alfa")
	if _, err := app.CicleLlista(ctx, j, world(t, day0), today(day0), id); err != nil {
		t.Fatal(err)
	}
	// Next day, same source: the 3 proposals of yesterday are not repeated
	// (7 days, same Rev); the fourth candidate, the stalled PR, comes now.
	res, err := app.CicleLlista(ctx, j, world(t, day0, 1), today(day0+1), id)
	if err != nil {
		t.Fatal(err)
	}
	if res.Failures != 0 || len(res.Proposals) != 1 || res.Proposals[0].Node != "gh:sintetic/alfa/pr/5" {
		t.Fatalf("day 2 proposals %+v", res.Proposals)
	}
	if _, err := app.VerificarV2(j, id); err != nil {
		t.Fatal(err)
	}
}

func TestCicleLlistaBudget(t *testing.T) {
	srcs := []string{}
	w := synth{}
	for i := range 8 {
		repo := "sintetic/r" + strconv.Itoa(i)
		srcs = append(srcs, "github:"+repo)
		maps.Copy(w, rename(t, world(t, day0), "sintetic/beta", repo))
	}
	j, id, _ := newProjectes(t, srcs...)
	res, err := app.CicleLlista(ctx, j, w, today(day0), id)
	if err != nil {
		t.Fatal(err)
	}
	if res.Requests != projectes.RulesV1().Budget {
		t.Fatalf("requests %d", res.Requests)
	}
	tr, _, _, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range tr.Events {
		if e.Reason == projectes.ReasonBudget {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d events with pressupost", n)
	}
}

// rename copies the routes of repo from into repo to.
func rename(t testing.TB, s synth, from, to string) synth {
	out := synth{}
	for k, v := range s {
		if strings.HasPrefix(k, "/repos/"+from) {
			k = "/repos/" + to + strings.TrimPrefix(k, "/repos/"+from)
			v.Body = bytes.ReplaceAll(v.Body, []byte(from), []byte(to))
			out[k] = v
		}
	}
	return out
}

type cancelling struct {
	synth
	cancel context.CancelFunc
	after  int
}

func (c *cancelling) Get(cx context.Context, q font.Request) (font.Response, error) {
	if c.after--; c.after == 0 {
		c.cancel()
		return font.Response{}, cx.Err()
	}
	return c.synth.Get(cx, q)
}

func TestCicleLlistaInterrupt(t *testing.T) {
	j, id, _ := newProjectes(t, "github:sintetic/alfa")
	_, _, before, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	cx, cancel := context.WithCancel(ctx)
	defer cancel()
	if _, err := app.CicleLlista(cx, j, &cancelling{world(t, day0), cancel, 4}, today(day0), id); !errors.Is(err, app.ErrInterrupted) {
		t.Fatalf("got %v", err)
	}
	if _, _, after, _ := j.LoadV2(id); after != before {
		t.Fatal("an interrupted cycle wrote")
	}
}

func TestVerificarV2Tampered(t *testing.T) {
	j, id, _ := newProjectes(t, "github:sintetic/alfa")
	if _, err := app.CicleLlista(ctx, j, world(t, day0), today(day0), id); err != nil {
		t.Fatal(err)
	}
	tr, store, v, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	// A proposal changed to another node of the cycle, and its marker kept
	// valid: the journal validates, the replay disagrees.
	for i, e := range tr.Events {
		if e.Kind == projectes.KindProposal && e.Detector == "alerta_dependencia/1" {
			tr.Events[i].Fields = map[string]string{"alert": "1", "severity": "3"}
		}
	}
	if _, err := projectes.Validate(tr, store); err != nil {
		t.Fatal(err)
	}
	m := &memV2{tr: tr, store: store, v: v}
	var mm *app.MismatchError
	if _, err := app.VerificarV2(m, id); !errors.As(err, &mm) {
		t.Fatalf("got %v", err)
	}
}

type memV2 struct {
	tr    projectes.Trajectory
	store projectes.Store
	v     string
}

func (m *memV2) CreateV2(projectes.Trajectory) (string, error) { return "", errors.ErrUnsupported }
func (m *memV2) LoadV2(string) (projectes.Trajectory, projectes.Store, string, error) {
	return m.tr, m.store, m.v, nil
}
func (m *memV2) AppendV2(string, string, []projectes.Event, []projectes.Node) (string, error) {
	return "", errors.ErrUnsupported
}

func TestCicleAgenda(t *testing.T) {
	j, id, dir := newProjectes(t, "github:sintetic/alfa", "github:sintetic/beta")
	w := world(t, day0)
	res, err := app.CicleProjectes(ctx, j, w, today(day0), id, projectes.ModeAgenda)
	if err != nil {
		t.Fatal(err)
	}
	tr, store, _, err := j.LoadV2(id)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("agenda: %d requests, %d steps, %d proposals, anchor %s", res.Requests, res.Steps, len(res.Proposals), projectes.AgendaAnchor(tr, 0))
	for _, e := range tr.Events {
		t.Logf("%d %s %s→%s via %s %v req %v %s", e.Seq, e.Kind, e.From, e.To, e.Via, e.Score != nil, e.Req, e.Reason)
	}
	if res.Mode != projectes.ModeAgenda || res.Requests > projectes.RulesV1().Budget {
		t.Fatalf("result %+v", res)
	}
	rep, err := app.VerificarV2(j, id)
	if err != nil || rep.Walks != 1 {
		t.Fatalf("verify %+v %v", rep, err)
	}
	for _, secret := range []string{"SINTÈTIC", "passwd", "@@"} {
		if bytes.Contains(dump(t, dir), []byte(secret)) {
			t.Errorf("%q reached the journal", secret)
		}
	}
	// The other repo is the anchor of the next agenda cycle.
	res2, err := app.CicleProjectes(ctx, j, world(t, day0, 1), today(day0+1), id, projectes.ModeAgenda)
	if err != nil {
		t.Fatal(err)
	}
	tr, store, _, _ = j.LoadV2(id)
	second := slices.IndexFunc(tr.Events, func(e projectes.Event) bool { return e.Kind == projectes.KindMode && e.Cycle == 2 })
	if a1, a2 := projectes.AgendaAnchor(tr, 0), projectes.AgendaAnchor(tr, second); a1 == a2 {
		t.Fatalf("both cycles anchored at %s", a1)
	}
	if _, err := app.VerificarV2(j, id); err != nil {
		t.Fatal(err)
	}
	for _, e := range tr.Events[second:] {
		t.Logf("%d %s %s→%s via %s req %v %s %s", e.Seq, e.Kind, e.From, e.To, e.Via, e.Req, e.Reason, e.Node)
	}
	if res2.Steps < 3 || res2.Requests != 10 {
		t.Fatalf("second agenda: %+v", res2)
	}
	// A pas changed to another candidate does not verify.
	for i, e := range tr.Events {
		if e.Kind == projectes.KindStep {
			sc := *e.Score
			sc.Total++
			tr.Events[i].Score = &sc
			break
		}
	}
	var mm *app.MismatchError
	if _, err := app.VerificarV2(&memV2{tr: tr, store: store}, id); !errors.As(err, &mm) {
		t.Fatalf("a changed pas verified: %v", err)
	}
}
