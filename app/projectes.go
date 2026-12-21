package app

import (
	"context"
	"errors"
	"io"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/detect"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// JournalV2 is the journal of a Xen over projects (doc 26, CTO65).
// adapter/journal/files implements it.
type JournalV2 interface {
	CreateV2(t projectes.Trajectory) (version string, err error)
	LoadV2(xenID string) (projectes.Trajectory, projectes.Store, string, error)
	AppendV2(xenID, expected string, events []projectes.Event, nodes []projectes.Node) (version string, err error)
}

// ErrNoSources means crea got no valid source "github:owner/repo".
var ErrNoSources = errors.New("crea --graph projectes needs 1 to 20 --font github:OWNER/REPO")

// ErrUnknownDetectors means the journal names a detector table this program
// does not have.
var ErrUnknownDetectors = errors.New("unknown detector table")

// CrearProjectes makes a Xen over projects (E14a): a UUID v4 and the nine DNA
// values drawn from rnd (crypto/rand in xen-run), one anchor per repository,
// the rules projectes-v1 and the detectors detectors-v1. Nothing can be given
// but the sources (MARCA3).
func CrearProjectes(j JournalV2, rnd io.Reader, sources []string) (projectes.Trajectory, error) {
	src := make([]string, len(sources))
	for i, s := range sources {
		src[i] = strings.ToLower(s) // GitHub names do not depend on case
	}
	slices.Sort(src)
	src = slices.Compact(src)
	if len(src) == 0 || len(src) > projectes.MaxSources {
		return projectes.Trajectory{}, ErrNoSources
	}
	for _, s := range src {
		if projectes.SourceRepo(s) == "" {
			return projectes.Trajectory{}, ErrNoSources
		}
	}
	id, err := uuid4(rnd)
	if err != nil {
		return projectes.Trajectory{}, err
	}
	dna := make([]int, 9)
	for i := range dna {
		if dna[i], err = uniform101(rnd); err != nil {
			return projectes.Trajectory{}, err
		}
	}
	t, err := projectes.Create(id, dna, src, detect.Hash(detect.TableV1()))
	if err != nil {
		return projectes.Trajectory{}, err
	}
	if _, err := j.CreateV2(t); err != nil {
		return projectes.Trajectory{}, err
	}
	return t, nil
}

// ResultV2 is what a cycle over projects did.
type ResultV2 struct {
	Skipped   bool // the cycle of the day was already done: nothing was written
	Cycle     int
	Requests  int
	Failures  int
	Proposals []projectes.Event
	Version   string
}

var branchRe = regexp.MustCompile(`^[A-Za-z0-9_.:+-]{1,64}$`)

// CicleLlista runs today's cycle in mode llista (doc 26 §1.5): for every
// repository, in order, the repo, the runs of its default branch, the commits
// of the last days (some with their files), the open PRs, the issues updated
// in the last days and the open alerts, within the budget; then the detectors.
// Everything is appended at once; an interruption writes nothing.
func CicleLlista(ctx context.Context, j JournalV2, f font.Font, c explore.Clock, xenID string) (ResultV2, error) {
	t, store, version, err := j.LoadV2(xenID)
	if err != nil {
		return ResultV2{}, err
	}
	s, err := projectes.Validate(t, store)
	if err != nil {
		return ResultV2{}, err
	}
	table, ok := detect.ByHash(t.Engine.DetectorsHash)
	if !ok {
		return ResultV2{}, ErrUnknownDetectors
	}
	if s.Paused {
		return ResultV2{}, ErrPaused
	}
	day := c.Today()
	if s.Cycle > 0 && day <= s.CycleDay {
		return ResultV2{Skipped: true, Cycle: s.Cycle}, nil
	}
	r := projectes.RulesV1()
	cyc := s.Cycle + 1
	events := []projectes.Event{{Seq: s.Next, Day: day, Cycle: cyc, Kind: projectes.KindMode, Mode: projectes.ModeList, Budget: r.Budget}}
	fresh := map[string]projectes.Node{}
	used, failures := 0, 0
	stopped := false

	add := func(e projectes.Event) {
		e.Seq, e.Day, e.Cycle = s.Next+len(events), day, cyc
		events = append(events, e)
	}
	// read makes one request and records it as a lectura or a font_fallida.
	// It returns the body, or nil when nothing was read.
	read := func(repoID string, q font.Request, tr func(font.Response) ([]projectes.Node, error)) (bool, error) {
		if stopped {
			return false, nil
		}
		if used+1 > r.Budget {
			stopped = true
			events[len(events)-1].Reason = projectes.ReasonBudget
			return false, nil
		}
		used++
		resp, err := f.Get(ctx, q)
		if ctx.Err() != nil {
			return false, ErrInterrupted
		}
		if err != nil {
			failures++
			add(projectes.Event{Kind: projectes.KindFailure, Node: repoID, Err: failureCode(err), Req: []int{1}})
			return false, nil
		}
		ns, err := tr(resp)
		if err != nil {
			failures++
			add(projectes.Event{Kind: projectes.KindFailure, Node: repoID, Err: "resposta_invalida", Req: []int{1}})
			return false, nil
		}
		byID := map[string]projectes.Node{}
		for _, n := range ns {
			byID[n.ID] = n
		}
		var hs []string
		for _, n := range byID {
			h := projectes.NodeHash(n)
			hs = append(hs, h)
			if _, old := store[h]; !old {
				fresh[h] = n
			}
		}
		slices.Sort(hs)
		hs = slices.Compact(hs)
		add(projectes.Event{Kind: projectes.KindRead, Obs: hs, Req: []int{1}})
		return true, nil
	}
	list := func(q font.Request) font.Request { return q.With("per_page", itoa(r.PerPage)) }
	since := projectes.Date(day - r.ListDays)

	for _, repoID := range projectes.Repos(s.Sources) {
		owner, name, _ := strings.Cut(strings.TrimPrefix(repoID, "gh:"), "/")
		base := "/repos/" + owner + "/" + name
		var branch string
		if _, err := read(repoID, font.Request{Path: base}, func(resp font.Response) ([]projectes.Node, error) {
			n, b, err := projectes.Repo(repoID, day, resp.ETag, resp.Body)
			branch = b
			return []projectes.Node{n}, err
		}); err != nil {
			return ResultV2{}, err
		}
		if branchRe.MatchString(branch) {
			if _, err := read(repoID, list(font.Request{Path: base + "/actions/runs"}.With("branch", branch)), func(resp font.Response) ([]projectes.Node, error) {
				return projectes.Runs(repoID, branch, day, resp.Body)
			}); err != nil {
				return ResultV2{}, err
			}
		}
		var shas []string
		if _, err := read(repoID, list(font.Request{Path: base + "/commits"}.With("since", since)), func(resp font.Response) ([]projectes.Node, error) {
			ns, ss, err := projectes.Commits(repoID, day, resp.Body)
			shas = ss
			return ns, err
		}); err != nil {
			return ResultV2{}, err
		}
		var known []string
		for _, sha := range shas[:min(len(shas), r.ListCommits)] {
			if _, err := read(repoID, font.Request{Path: base + "/commits/" + sha}, func(resp font.Response) ([]projectes.Node, error) {
				n, err := projectes.Commit(repoID, day, resp.Body)
				known = append(known, n.Paths...)
				return []projectes.Node{n}, err
			}); err != nil {
				return ResultV2{}, err
			}
		}
		if _, err := read(repoID, list(font.Request{Path: base + "/pulls"}.With("state", "open")), func(resp font.Response) ([]projectes.Node, error) {
			return projectes.Pulls(repoID, day, resp.Body)
		}); err != nil {
			return ResultV2{}, err
		}
		if _, err := read(repoID, list(font.Request{Path: base + "/issues"}.With("state", "open").With("since", since)), func(resp font.Response) ([]projectes.Node, error) {
			return projectes.Issues(repoID, day, known, resp.Body)
		}); err != nil {
			return ResultV2{}, err
		}
		if _, err := read(repoID, list(font.Request{Path: base + "/dependabot/alerts"}.With("state", "open")), func(resp font.Response) ([]projectes.Node, error) {
			return projectes.Alerts(repoID, day, resp.Body)
		}); err != nil {
			return ResultV2{}, err
		}
	}

	all := projectes.Store{}
	maps.Copy(all, store)
	maps.Copy(all, fresh)
	tentative := t
	tentative.Events = append(slices.Clip(slices.Clone(t.Events)), events...)
	props := propose(table, tentative, all, len(t.Events))
	for _, p := range props {
		seq := s.Next + len(events)
		add(projectes.Event{Kind: projectes.KindProposal, Detector: p.Detector, Node: p.Node, Template: p.Template,
			Fields: p.Fields, Obs: p.Obs, Marker: projectes.MarkerOf(xenID, seq)})
	}
	if len(props) == 0 {
		add(projectes.Event{Kind: projectes.KindNothing, Reason: projectes.ReasonNoDetector})
	}
	nodes := slices.Collect(maps.Values(fresh))
	slices.SortFunc(nodes, func(a, b projectes.Node) int { return strings.Compare(projectes.NodeHash(a), projectes.NodeHash(b)) })
	v, err := j.AppendV2(xenID, version, events, nodes)
	if err != nil {
		return ResultV2{}, err
	}
	res := ResultV2{Cycle: cyc, Requests: used, Failures: failures, Version: v}
	for _, e := range events {
		if e.Kind == projectes.KindProposal {
			res.Proposals = append(res.Proposals, e)
		}
	}
	return res, nil
}

func failureCode(err error) string {
	if errors.Is(err, font.ErrNotRecorded) {
		return "no_gravat"
	}
	return "font" // the message of a source never enters the journal
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var b []byte
	for ; v > 0; v /= 10 {
		b = append([]byte{byte('0' + v%10)}, b...)
	}
	return string(b)
}

// propose runs the detectors on the cycle that starts at index start of
// t.Events: the nodes its lectures read, in journal order, and the earlier
// proposals with the answers given before the cycle. Verify calls it too, so
// a cycle written and a cycle replayed decide the same.
func propose(table detect.Table, t projectes.Trajectory, store projectes.Store, start int) []detect.Proposal {
	open := t.Events[start]
	var nodes []projectes.Node
	for _, e := range t.Events[start:] {
		if e.Cycle != open.Cycle || e.Kind == projectes.KindProposal || e.Kind == projectes.KindNothing {
			break
		}
		if e.Kind == projectes.KindRead {
			for _, h := range e.Obs {
				nodes = append(nodes, store[h])
			}
		}
	}
	answers := map[int]string{}
	var past []detect.Past
	for _, e := range t.Events[:start] {
		switch e.Kind {
		case projectes.KindAnswer:
			answers[e.Ref] = e.Answer
		}
	}
	for _, e := range t.Events[:start] {
		if e.Kind != projectes.KindProposal {
			continue
		}
		p := detect.Past{Day: e.Day, Detector: e.Detector, Node: e.Node, Answer: answers[e.Seq]}
		for _, h := range e.Obs {
			if n, ok := store[h]; ok && n.ID == e.Node {
				p.Rev = n.Rev
			}
		}
		past = append(past, p)
	}
	return detect.Run(table, nodes, open.Day, open.Cycle, t.Seed, past)
}

// ReportV2 is what VerificarV2 checked.
type ReportV2 struct {
	Cycles, Events, Nodes, Proposals int
}

// VerificarV2 checks a journal v2 without any source (doc 26 §1.6–§1.7):
// it validates the journal and every node, and runs the detectors again on
// each cycle. The proposals must be the same, field by field.
func VerificarV2(j JournalV2, xenID string) (ReportV2, error) {
	t, store, _, err := j.LoadV2(xenID)
	if err != nil {
		return ReportV2{}, err
	}
	if _, err := projectes.Validate(t, store); err != nil {
		return ReportV2{}, err
	}
	table, ok := detect.ByHash(t.Engine.DetectorsHash)
	if !ok {
		return ReportV2{}, ErrUnknownDetectors
	}
	rep := ReportV2{Events: len(t.Events), Nodes: len(store)}
	for i, e := range t.Events {
		if e.Kind != projectes.KindMode {
			continue
		}
		rep.Cycles++
		want := propose(table, t, store, i)
		var got []projectes.Event
		for _, x := range t.Events[i:] {
			if x.Cycle != e.Cycle {
				break
			}
			if x.Kind == projectes.KindProposal {
				got = append(got, x)
			}
		}
		if len(got) != len(want) {
			return ReportV2{}, &MismatchError{Seq: e.Seq}
		}
		for k, p := range want {
			g := got[k]
			if g.Detector != p.Detector || g.Node != p.Node || g.Template != p.Template ||
				!reflect.DeepEqual(g.Fields, p.Fields) || !slices.Equal(g.Obs, p.Obs) {
				return ReportV2{}, &MismatchError{Seq: g.Seq}
			}
		}
		rep.Proposals += len(got)
	}
	return rep, nil
}
