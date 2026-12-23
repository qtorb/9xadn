package app

import (
	"context"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/qtorb/9xadn/detect"
	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/font"
	"github.com/qtorb/9xadn/projectes"
)

// ErrBadMode means a cycle was asked in a mode that is not agenda or llista.
var ErrBadMode = errors.New("mode is agenda or llista")

var branchRe = regexp.MustCompile(`^[A-Za-z0-9_.:+-]{1,64}$`)

// CicleLlista runs today's cycle in mode llista.
func CicleLlista(ctx context.Context, j JournalV2, f font.Font, c explore.Clock, xenID string) (ResultV2, error) {
	return CicleProjectes(ctx, j, f, c, xenID, projectes.ModeList)
}

// CicleProjectes runs today's cycle in mode llista or agenda (doc 26 §1.5).
//
// llista: for every repository, in order, the repo, the runs of its default
// branch, the commits of the last days (some with their files), the open PRs,
// the issues updated in the last days and the open alerts, each a lectura.
//
// agenda: the same reads for one repository, the anchor of the cycle
// (AgendaAnchor), and then the walk of projectes.Walk: each node it stands on
// is expanded (with a request for a PR, a run or a commit without its files),
// and each pas or torna carries what was read to decide it.
//
// Then, in both, an accio for each issue that carries the marker of an
// accepted proposal (§1.4), and the detectors. Everything is appended at
// once, within the budget; an interruption writes nothing.
func CicleProjectes(ctx context.Context, j JournalV2, f font.Font, c explore.Clock, xenID, mode string, opts ...Opcio) (ResultV2, error) {
	if mode != projectes.ModeList && mode != projectes.ModeAgenda {
		return ResultV2{}, ErrBadMode
	}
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
	cr := &cycleRun{ctx: ctx, f: f, r: r, store: store, next: s.Next, day: day, cyc: s.Cycle + 1, mode: mode, fresh: map[string]projectes.Node{}}
	for _, o := range opts {
		o(cr)
	}
	cr.events = []projectes.Event{{Seq: s.Next, Day: day, Cycle: cr.cyc, Kind: projectes.KindMode, Mode: mode, Budget: r.Budget}}
	if mode == projectes.ModeList {
		for _, repoID := range projectes.Repos(s.Sources) {
			if _, _, err := cr.repoBlock(repoID); err != nil {
				return ResultV2{}, err
			}
		}
	} else if err := cr.agenda(t); err != nil {
		return ResultV2{}, err
	}

	all := projectes.Store{}
	maps.Copy(all, store)
	maps.Copy(all, cr.fresh)
	start := len(t.Events)
	tentative := t
	tentative.Events = append(slices.Clip(slices.Clone(t.Events)), cr.events...)
	for _, a := range actions(tentative, all, start) {
		cr.add(a)
	}
	tentative.Events = append(slices.Clip(slices.Clone(t.Events)), cr.events...)
	props := propose(table, tentative, all, start)
	for _, p := range props {
		seq := cr.nextSeq()
		cr.add(projectes.Event{Kind: projectes.KindProposal, Detector: p.Detector, Node: p.Node, Template: p.Template,
			Fields: p.Fields, Obs: p.Obs, Marker: projectes.MarkerOf(xenID, seq)})
	}
	if len(props) == 0 {
		cr.add(projectes.Event{Kind: projectes.KindNothing, Reason: projectes.ReasonNoDetector})
	}
	nodes := slices.Collect(maps.Values(cr.fresh))
	slices.SortFunc(nodes, func(a, b projectes.Node) int { return strings.Compare(projectes.NodeHash(a), projectes.NodeHash(b)) })
	v, err := j.AppendV2(xenID, version, cr.events, nodes)
	if err != nil {
		return ResultV2{}, err
	}
	res := ResultV2{Cycle: cr.cyc, Mode: mode, Requests: cr.used, Failures: cr.failures, Version: v}
	for _, e := range cr.events {
		switch e.Kind {
		case projectes.KindProposal:
			res.Proposals = append(res.Proposals, e)
		case projectes.KindAction:
			res.Actions = append(res.Actions, e)
		case projectes.KindStep:
			res.Steps++
		}
	}
	return res, nil
}

// Opcio changes how one cycle reads, without touching the rules, their hash
// or what a cycle without options writes.
type Opcio func(*cycleRun)

// SenseAlertes makes a cycle that does not ask for the Dependabot alerts of
// a repository (B4 of doc 33, point 6): GitHub answers 403 for the
// repositories of others, and every day would carry a failed source. The
// request is not made and nothing is written for it.
func SenseAlertes() Opcio { return func(c *cycleRun) { c.senseAlertes = true } }

// cycleRun holds a cycle being made.
type cycleRun struct {
	ctx   context.Context
	f     font.Font
	r     projectes.Rules
	store projectes.Store
	next  int
	day   int
	cyc   int
	mode  string

	events   []projectes.Event
	fresh    map[string]projectes.Node
	used     int
	failures int
	stopped  bool // the budget ended the reads
	// senseAlertes: the route of the alerts is not asked (SenseAlertes).
	senseAlertes bool

	// agenda: what was read since the last pas or torna, and the walk.
	pending    []string
	pendingReq []int
	walk       *projectes.Walk
}

func (c *cycleRun) nextSeq() int { return c.next + len(c.events) }

func (c *cycleRun) add(e projectes.Event) {
	e.Seq, e.Day, e.Cycle = c.nextSeq(), c.day, c.cyc
	c.events = append(c.events, e)
}

// keep stores nodes and returns their hashes, sorted. In agenda they also go
// to the walk and wait for the next pas or torna.
func (c *cycleRun) keep(ns []projectes.Node, req int) []string {
	byID := map[string]projectes.Node{}
	for _, n := range ns {
		byID[n.ID] = n
	}
	var hs []string
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		n := byID[id]
		h := projectes.NodeHash(n)
		hs = append(hs, h)
		if _, old := c.store[h]; !old {
			c.fresh[h] = n
		}
		if c.walk != nil {
			c.walk.Learn(n)
		}
	}
	slices.Sort(hs)
	hs = slices.Compact(hs)
	if c.mode == projectes.ModeAgenda {
		c.pending = append(c.pending, hs...)
		if req > 0 {
			c.pendingReq = append(c.pendingReq, req)
		}
	}
	return hs
}

// read makes one request and records it: in llista as a lectura, in agenda
// as pending reads; a failure is a font_fallida in both. ok is false when
// nothing was read.
func (c *cycleRun) read(repoID string, q font.Request, tr func(font.Response) ([]projectes.Node, error)) (bool, error) {
	if c.stopped {
		return false, nil
	}
	if c.used+1 > c.r.Budget {
		c.stopBudget()
		return false, nil
	}
	c.used++
	resp, err := c.f.Get(c.ctx, q)
	if c.ctx.Err() != nil {
		return false, ErrInterrupted
	}
	code := ""
	var ns []projectes.Node
	if err != nil {
		code = failureCode(err)
	} else if ns, err = tr(resp); err != nil {
		code = "resposta_invalida"
	}
	if code != "" {
		c.failures++
		c.add(projectes.Event{Kind: projectes.KindFailure, Node: repoID, Err: code, Req: []int{1}})
		return false, nil
	}
	hs := c.keep(ns, 1)
	if c.mode == projectes.ModeList {
		c.add(projectes.Event{Kind: projectes.KindRead, Obs: hs, Req: []int{1}})
	}
	return true, nil
}

// stopBudget ends the reads: the last read event says pressupost. In agenda
// with reads pending, the closing lectura says it (flush).
func (c *cycleRun) stopBudget() {
	if c.stopped {
		return
	}
	c.stopped = true
	last := &c.events[len(c.events)-1]
	if len(c.pending) == 0 && last.Kind != projectes.KindMode {
		last.Reason = projectes.ReasonBudget
	}
}

// flush writes the reads no pas or torna carried, as the closing lectura of
// an agenda walk.
func (c *cycleRun) flush() {
	if c.mode != projectes.ModeAgenda {
		return
	}
	last := c.events[len(c.events)-1]
	needReason := c.stopped && (last.Kind == projectes.KindMode || len(c.pending) > 0)
	if len(c.pending) == 0 && !needReason {
		return
	}
	e := projectes.Event{Kind: projectes.KindRead}
	if len(c.pending) > 0 {
		e.Obs = sortedSet(c.pending)
	}
	if len(c.pendingReq) > 0 {
		e.Req = c.pendingReq
	}
	if needReason {
		e.Reason = projectes.ReasonBudget
	}
	c.add(e)
	c.pending, c.pendingReq = nil, nil
}

func sortedSet(hs []string) []string {
	out := slices.Clone(hs)
	slices.Sort(out)
	return slices.Compact(out)
}

func (c *cycleRun) list(q font.Request) font.Request {
	return q.With("per_page", strconv.Itoa(c.r.PerPage))
}

func split(repoID string) string {
	owner, name, _ := strings.Cut(strings.TrimPrefix(repoID, "gh:"), "/")
	return "/repos/" + owner + "/" + name
}

// repoBlock reads the list of §1.5 for one repository. It returns the repo
// node (nil if it could not be read) and every other node read.
func (c *cycleRun) repoBlock(repoID string) (*projectes.Node, []projectes.Node, error) {
	base := split(repoID)
	day := c.day
	since := projectes.Date(day - c.r.ListDays)
	var repo *projectes.Node
	var children []projectes.Node
	collect := func(ns []projectes.Node, err error) ([]projectes.Node, error) {
		if err == nil {
			children = append(children, ns...)
		}
		return ns, err
	}
	var branch string
	if _, err := c.read(repoID, font.Request{Path: base}, func(resp font.Response) ([]projectes.Node, error) {
		n, b, err := projectes.Repo(repoID, day, resp.ETag, resp.Body)
		if err == nil {
			repo, branch = &n, b
		}
		return []projectes.Node{n}, err
	}); err != nil {
		return nil, nil, err
	}
	if branchRe.MatchString(branch) {
		if _, err := c.read(repoID, c.list(font.Request{Path: base + "/actions/runs"}.With("branch", branch)), func(resp font.Response) ([]projectes.Node, error) {
			return collect(projectes.Runs(repoID, branch, day, resp.Body))
		}); err != nil {
			return nil, nil, err
		}
	}
	var shas []string
	if _, err := c.read(repoID, c.list(font.Request{Path: base + "/commits"}.With("since", since)), func(resp font.Response) ([]projectes.Node, error) {
		ns, ss, err := projectes.Commits(repoID, day, resp.Body)
		shas = ss
		return collect(ns, err)
	}); err != nil {
		return nil, nil, err
	}
	var known []string
	for _, sha := range shas[:min(len(shas), c.r.ListCommits)] {
		if _, err := c.read(repoID, font.Request{Path: base + "/commits/" + sha}, func(resp font.Response) ([]projectes.Node, error) {
			n, err := projectes.Commit(repoID, day, resp.Body)
			known = append(known, n.Paths...)
			return collect([]projectes.Node{n}, err)
		}); err != nil {
			return nil, nil, err
		}
	}
	if _, err := c.read(repoID, c.list(font.Request{Path: base + "/pulls"}.With("state", "open")), func(resp font.Response) ([]projectes.Node, error) {
		return collect(projectes.Pulls(repoID, day, resp.Body))
	}); err != nil {
		return nil, nil, err
	}
	if _, err := c.read(repoID, c.list(font.Request{Path: base + "/issues"}.With("state", "open").With("since", since)), func(resp font.Response) ([]projectes.Node, error) {
		return collect(projectes.Issues(repoID, day, known, resp.Body))
	}); err != nil {
		return nil, nil, err
	}
	if c.senseAlertes {
		return repo, children, nil
	}
	if _, err := c.read(repoID, c.list(font.Request{Path: base + "/dependabot/alerts"}.With("state", "open")), func(resp font.Response) ([]projectes.Node, error) {
		return collect(projectes.Alerts(repoID, day, resp.Body))
	}); err != nil {
		return nil, nil, err
	}
	return repo, children, nil
}

// agenda reads the anchor and walks from it.
func (c *cycleRun) agenda(t projectes.Trajectory) error {
	tent := t
	tent.Events = append(slices.Clip(slices.Clone(t.Events)), c.events...)
	start := len(t.Events)
	anchor := projectes.AgendaAnchor(tent, start)
	c.walk = projectes.NewWalk(tent, c.store, start, anchor)
	repo, children, err := c.repoBlock(anchor)
	if err != nil {
		return err
	}
	if repo != nil {
		c.keep([]projectes.Node{projectes.ExpandRepo(*repo, children)}, 0)
	}
	w := c.walk
	for repo != nil && !c.stopped {
		top := w.Known[w.Top()]
		if !w.Done() && !top.Expanded {
			if err := c.expand(top); err != nil {
				return err
			}
			if c.stopped {
				break
			}
		}
		e, ok := w.Decide(c.nextSeq())
		if !ok {
			break
		}
		if len(c.pending) > 0 {
			e.Obs = sortedSet(c.pending)
		}
		if len(c.pendingReq) > 0 {
			e.Req = c.pendingReq
		}
		c.pending, c.pendingReq = nil, nil
		c.add(e)
		w.Apply(e)
	}
	c.flush()
	return nil
}

// expand reads what a node needs to be expanded and keeps its expanded
// version. When the budget cannot pay for it, the walk stops.
func (c *cycleRun) expand(n projectes.Node) error {
	w := c.walk
	repoID := projectes.RepoOf(n.ID)
	base := split(repoID)
	day := c.day
	pay := func(cost int) bool {
		if c.used+cost > c.r.Budget {
			c.stopBudget()
			return false
		}
		return true
	}
	synth := func(x projectes.Node, extra []projectes.Node) {
		c.keep(append([]projectes.Node{x}, extra...), 0)
	}
	switch n.Kind {
	case projectes.NodeIssue:
		synth(projectes.ExpandPaths(n, day))
	case projectes.NodeAlert, projectes.NodeRepo:
		synth(projectes.ExpandLeaf(n), nil)
	case projectes.NodeFile:
		synth(projectes.ExpandFile(n, w.Known), nil)
	case projectes.NodeCommit:
		if n.Paths == nil && !c.detailed(n.ID) {
			if !pay(1) {
				return nil
			}
			if _, err := c.read(repoID, font.Request{Path: base + "/commits/" + n.Rev}, func(resp font.Response) ([]projectes.Node, error) {
				d, err := projectes.Commit(repoID, day, resp.Body)
				if err == nil && d.ID != n.ID {
					err = projectes.ErrResponse
				}
				return []projectes.Node{d}, err
			}); err != nil {
				return err
			}
		}
		synth(projectes.ExpandPaths(w.Known[n.ID], day))
	case projectes.NodePR:
		if !pay(1) {
			return nil
		}
		var paths []string
		num := n.ID[strings.LastIndex(n.ID, "/")+1:]
		ok, err := c.read(repoID, c.list(font.Request{Path: base + "/pulls/" + num + "/files"}), func(resp font.Response) ([]projectes.Node, error) {
			ps, err := projectes.PullFiles(resp.Body)
			paths = ps
			return nil, err
		})
		if err != nil {
			return err
		}
		x := n
		if ok {
			x.Paths = paths
		}
		synth(projectes.ExpandPaths(x, day))
	case projectes.NodeRun:
		if !pay(1) {
			return nil
		}
		var sha string
		num := n.ID[strings.LastIndex(n.ID, "/")+1:]
		if _, err := c.read(repoID, font.Request{Path: base + "/actions/runs/" + num}, func(resp font.Response) ([]projectes.Node, error) {
			s, err := projectes.RunCommit(n.ID, resp.Body)
			sha = s
			return nil, err
		}); err != nil {
			return err
		}
		commit := ""
		if sha != "" {
			commit = repoID + "/commit/" + sha[:12]
			if _, known := w.Known[commit]; !known {
				if c.used+1 > c.r.Budget {
					commit = ""
				} else if ok, err := c.read(repoID, font.Request{Path: base + "/commits/" + sha}, func(resp font.Response) ([]projectes.Node, error) {
					d, err := projectes.Commit(repoID, day, resp.Body)
					return []projectes.Node{d}, err
				}); err != nil {
					return err
				} else if !ok {
					commit = ""
				}
			}
		}
		synth(projectes.ExpandRun(n, commit), nil)
	}
	return nil
}

// detailed reports whether the cycle read the files of a commit.
func (c *cycleRun) detailed(id string) bool {
	n, ok := c.walk.Known[id]
	return ok && n.Paths != nil
}

// actions finds the accio of the cycle that starts at index start: each
// issue read in the cycle whose marker is that of a proposal of template
// issue, answered si before the cycle and still without accio, and created
// on or after the day of the proposal (§1.4). Verify calls it too.
func actions(t projectes.Trajectory, store projectes.Store, start int) []projectes.Event {
	open := t.Events[start]
	props, yes, done := map[string]projectes.Event{}, map[int]bool{}, map[int]bool{}
	for _, e := range t.Events[:start] {
		switch e.Kind {
		case projectes.KindProposal:
			if e.Template == projectes.TemplateIssue {
				props[e.Marker] = e
			}
		case projectes.KindAnswer:
			yes[e.Ref] = e.Answer == projectes.AnswerYes
		case projectes.KindAction:
			done[e.Ref] = true
		}
	}
	found := map[int]string{}
	for _, e := range t.Events[start:] {
		if e.Cycle != open.Cycle || e.Kind == projectes.KindAction || e.Kind == projectes.KindProposal || e.Kind == projectes.KindNothing {
			break
		}
		for _, h := range e.Obs {
			n, ok := store[h]
			if !ok || n.Kind != projectes.NodeIssue || n.Marker == "" {
				continue
			}
			p, ok := props[n.Marker]
			if !ok || !yes[p.Seq] || done[p.Seq] || n.Attrs["created_day"] < p.Day || projectes.RepoOf(n.ID) != projectes.RepoOf(p.Node) {
				continue
			}
			if old, ok := found[p.Seq]; !ok || n.ID < old {
				found[p.Seq] = n.ID // two issues with one marker: the lowest ID counts
			}
		}
	}
	var out []projectes.Event
	for _, ref := range slices.Sorted(maps.Keys(found)) {
		out = append(out, projectes.Event{Kind: projectes.KindAction, Ref: ref, Node: found[ref]})
	}
	return out
}

// ErrNoProposal means a resposta or fet names no proposal that can take it.
var ErrNoProposal = errors.New("no proposal with that seq can take this")

// RespondreV2 writes the answer of the person to the proposal ref: si,
// no_ara or soroll, once (doc 26 §1.3). The day is today's.
func RespondreV2(j JournalV2, c explore.Clock, xenID string, ref int, answer string) error {
	return appendOne(j, c, xenID, func(s projectes.State) (projectes.Event, error) {
		if answer != projectes.AnswerYes && answer != projectes.AnswerLater && answer != projectes.AnswerNoise {
			return projectes.Event{}, ErrBadAnswer
		}
		if _, ok := s.Proposals[ref]; !ok {
			return projectes.Event{}, ErrNoProposal
		}
		if _, done := s.Answers[ref]; done {
			return projectes.Event{}, ErrNoProposal
		}
		return projectes.Event{Kind: projectes.KindAnswer, Answer: answer, Ref: ref}, nil
	})
}

// FetV2 writes that the person did the encarrec of proposal ref, which they
// had accepted (accio by person, §1.3). An issue proposal is not marked by
// hand: a cycle finds its marker.
func FetV2(j JournalV2, c explore.Clock, xenID string, ref int) error {
	return appendOne(j, c, xenID, func(s projectes.State) (projectes.Event, error) {
		p, ok := s.Proposals[ref]
		_, done := s.Actions[ref]
		if !ok || done || s.Answers[ref].Answer != projectes.AnswerYes || p.Template != projectes.TemplateTask {
			return projectes.Event{}, ErrNoProposal
		}
		return projectes.Event{Kind: projectes.KindAction, Ref: ref, By: "person"}, nil
	})
}

// appendOne appends one event outside a cycle, dated today.
func appendOne(j JournalV2, c explore.Clock, xenID string, make func(projectes.State) (projectes.Event, error)) error {
	t, store, version, err := j.LoadV2(xenID)
	if err != nil {
		return err
	}
	s, err := projectes.Validate(t, store)
	if err != nil {
		return err
	}
	e, err := make(s)
	if err != nil {
		return err
	}
	e.Seq, e.Day = s.Next, max(c.Today(), s.LastDay)
	_, err = j.AppendV2(xenID, version, []projectes.Event{e}, nil)
	return err
}

// PausarV2 writes a pausa: no cycle runs until ReprendreV2. Answers and fet
// are still written: they are the person's, not the cycle's.
func PausarV2(j JournalV2, c explore.Clock, xenID string) error {
	return appendOne(j, c, xenID, func(s projectes.State) (projectes.Event, error) {
		if s.Paused {
			return projectes.Event{}, ErrPaused
		}
		return projectes.Event{Kind: projectes.KindPause}, nil
	})
}

// ReprendreV2 writes a represa.
func ReprendreV2(j JournalV2, c explore.Clock, xenID string) error {
	return appendOne(j, c, xenID, func(s projectes.State) (projectes.Event, error) {
		if !s.Paused {
			return projectes.Event{}, ErrNotPaused
		}
		return projectes.Event{Kind: projectes.KindResume}, nil
	})
}

// PausadaV2 reports whether the Xen is paused, without reading any source.
func PausadaV2(j JournalV2, xenID string) (bool, error) {
	t, store, _, err := j.LoadV2(xenID)
	if err != nil {
		return false, err
	}
	s, err := projectes.Validate(t, store)
	return s.Paused, err
}
