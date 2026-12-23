package app

import (
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/detect"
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
	Mode      string
	Steps     int
	Actions   []projectes.Event
	Requests  int
	Failures  int
	Proposals []projectes.Event
	Version   string
}

func failureCode(err error) string {
	if errors.Is(err, font.ErrNotRecorded) {
		return "no_gravat"
	}
	if errors.Is(err, font.ErrNoPermission) {
		return "sense_permis"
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
		if e.Cycle != open.Cycle || e.Kind == projectes.KindAction || e.Kind == projectes.KindProposal || e.Kind == projectes.KindNothing {
			break
		}
		if e.Kind == projectes.KindRead || e.Kind == projectes.KindStep || e.Kind == projectes.KindBack {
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
	Cycles, Walks, Events, Nodes, Proposals, Actions int
}

// VerificarV2 checks a journal v2 without any source (doc 26 §1.6–§1.7):
// it validates the journal and every node, replays the walk of each agenda
// cycle, finds the accio of each cycle again and runs the detectors again.
// The pas, torna, accio and proposals must be the same, field by field.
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
	for _, e := range t.Events {
		if e.Kind == projectes.KindAction && e.By == "person" {
			rep.Actions++
		}
	}
	for i, e := range t.Events {
		if e.Kind != projectes.KindMode {
			continue
		}
		rep.Cycles++
		if e.Mode == projectes.ModeAgenda {
			var we *projectes.WalkError
			if err := projectes.ReplayAgenda(t, store, i); errors.As(err, &we) {
				return ReportV2{}, &MismatchError{Seq: we.Seq}
			} else if err != nil {
				return ReportV2{}, err
			}
			rep.Walks++
		}
		wantActs := actions(t, store, i)
		var gotActs []projectes.Event
		for _, x := range t.Events[i:] {
			if x.Cycle != e.Cycle {
				break
			}
			if x.Kind == projectes.KindAction {
				gotActs = append(gotActs, x)
			}
		}
		if len(gotActs) != len(wantActs) {
			return ReportV2{}, &MismatchError{Seq: e.Seq}
		}
		for k, a := range wantActs {
			if gotActs[k].Ref != a.Ref || gotActs[k].Node != a.Node {
				return ReportV2{}, &MismatchError{Seq: gotActs[k].Seq}
			}
		}
		rep.Actions += len(gotActs)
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
