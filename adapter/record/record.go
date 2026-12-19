// Package record records what a Graph source answers and serves it again
// (encàrrec 09, B4): wd-sample-v1 is a piece of real Wikidata read once and
// kept in Git, so that the Lab measures the engine on real data without the
// network (CTO36).
//
// An entity is read or expanded at most once (CTO37). When the recorder may not
// spend more requests, or the source fails, the entity is left out of the
// sample and marked: from then on it is answered as an entity with nothing to
// show (no label: it never passes the gate), when recording and when serving
// the sample. The answers depend only on what the sample holds, so serving it
// gives back, call for call, what the recorder gave.
package record

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"

	"github.com/qtorb/9xadn/explore"
)

// MaxBytes bounds a sample file.
const MaxBytes = 64 << 20

// Sample is a recorded piece of a Graph source.
type Sample struct {
	Version  int    // 1
	Real     bool   // true: read from www.wikidata.org, not synthetic
	Note     string // what it is, without any text of a person
	Source   string // www.wikidata.org
	Day      int    // UTC day of the recording (days since 1970-01-01)
	Anchors  []string
	Requests int // requests the recording made
	Failures int // calls of the source that failed (their entities are left out)

	Read     []explore.Observation // read only, sorted by QID number
	Expanded []explore.Observation // with incoming links, sorted by QID number
	OutRead  []string              // left out of the sample when read
	OutExp   []string              // left out of the sample when expanded
}

// Recorder is an explore.Graph that serves what it holds and asks the source
// for the rest while Used stays within Limit.
type Recorder struct {
	Source explore.Graph // nil: serve only (a loaded sample)
	Limit  int           // requests the source may still cost, in all
	Used   int
	Fails  int
	Calls  int // calls answered (including served ones)
	Out    int // entities answered as left out

	read, exp       map[string]explore.Observation
	outRead, outExp map[string]bool
}

// New returns an empty recorder on src.
func New(src explore.Graph, limit int) *Recorder {
	return &Recorder{Source: src, Limit: limit, read: map[string]explore.Observation{}, exp: map[string]explore.Observation{},
		outRead: map[string]bool{}, outExp: map[string]bool{}}
}

// Serve returns a recorder that serves s and never asks a source.
func Serve(s Sample) *Recorder {
	r := New(nil, 0)
	for _, o := range s.Read {
		r.read[o.QID] = o
	}
	for _, o := range s.Expanded {
		r.exp[o.QID] = o
	}
	for _, q := range s.OutRead {
		r.outRead[q] = true
	}
	for _, q := range s.OutExp {
		r.outExp[q] = true
	}
	return r
}

// Observe implements explore.Graph. Served answers cost no request.
func (r *Recorder) Observe(ctx context.Context, read []string, expand string) ([]explore.Observation, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	r.Calls++
	var fetchRead []string
	for _, q := range read {
		if _, ok := r.known(q); !ok && !slices.Contains(fetchRead, q) {
			fetchRead = append(fetchRead, q)
		}
	}
	fetchExp := ""
	if _, ok := r.exp[expand]; expand != "" && !ok && !r.outExp[expand] {
		fetchExp = expand
	}
	cost := 0
	if len(fetchRead) > 0 || fetchExp != "" {
		if r.Source == nil || r.Used+1+min(1, len(fetchExp)) > r.Limit {
			r.leaveOut(fetchRead, fetchExp)
		} else {
			obs, req, err := r.Source.Observe(ctx, fetchRead, fetchExp)
			cost, r.Used = max(0, req), r.Used+max(0, req)
			if ctx.Err() != nil {
				return nil, cost, ctx.Err()
			}
			if err != nil || len(obs) != len(fetchRead)+min(1, len(fetchExp)) {
				r.Fails++
				r.leaveOut(fetchRead, fetchExp)
			} else {
				for _, o := range obs {
					if o.Expanded {
						r.exp[o.QID] = o
					} else {
						r.read[o.QID] = o
					}
				}
			}
		}
	}
	out := make([]explore.Observation, 0, len(read)+1)
	for _, q := range read {
		o, _ := r.known(q)
		out = append(out, o)
	}
	if expand != "" {
		out = append(out, r.expanded(expand))
	}
	return out, cost, nil
}

func (r *Recorder) leaveOut(read []string, expand string) {
	for _, q := range read {
		r.outRead[q] = true
	}
	if expand != "" {
		r.outExp[expand] = true
	}
}

// known is the read answer for q: its read; left out, an entity with nothing
// to show; else its expansion without the incoming links. Left out comes before
// the expansion so that the answer never depends on the order of the calls.
func (r *Recorder) known(q string) (explore.Observation, bool) {
	if o, ok := r.read[q]; ok {
		return o, true
	}
	if r.outRead[q] {
		r.Out++
		return explore.Observation{QID: q}, true
	}
	if o, ok := r.exp[q]; ok {
		o.In, o.InDegree, o.Expanded = nil, 0, false
		return o, true
	}
	return explore.Observation{}, false
}

// expanded is the answer for expanding q; left out, an entity with nothing to
// show and no incoming links, whatever has been read of it.
func (r *Recorder) expanded(q string) explore.Observation {
	if o, ok := r.exp[q]; ok {
		return o
	}
	r.Out++
	return explore.Observation{QID: q, Expanded: true}
}

// Sample returns what the recorder holds, sorted.
func (r *Recorder) Sample() Sample {
	byNum := func(a, b explore.Observation) int { return qnum(a.QID) - qnum(b.QID) }
	s := Sample{Version: 1, Requests: r.Used, Failures: r.Fails}
	for _, o := range r.read {
		s.Read = append(s.Read, o)
	}
	for _, o := range r.exp {
		s.Expanded = append(s.Expanded, o)
	}
	slices.SortFunc(s.Read, byNum)
	slices.SortFunc(s.Expanded, byNum)
	for q := range r.outRead {
		s.OutRead = append(s.OutRead, q)
	}
	for q := range r.outExp {
		s.OutExp = append(s.OutExp, q)
	}
	slices.SortFunc(s.OutRead, func(a, b string) int { return qnum(a) - qnum(b) })
	slices.SortFunc(s.OutExp, func(a, b string) int { return qnum(a) - qnum(b) })
	return s
}

// Parse reads a sample strictly and validates every observation.
func Parse(raw []byte) (Sample, error) {
	var s Sample
	if len(raw) > MaxBytes {
		return s, errors.New("record: sample too large")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil || d.Decode(new(any)) != io.EOF {
		return Sample{}, errors.New("record: sample is not strict JSON")
	}
	if s.Version != 1 || !s.Real || s.Source != "www.wikidata.org" || len(s.Anchors) == 0 {
		return Sample{}, errors.New("record: sample must be version 1, real and from www.wikidata.org, with its anchors")
	}
	langs := explore.RulesV1().Langs
	check := func(list []explore.Observation, expanded bool) error {
		for i, o := range list {
			if o.Expanded != expanded || explore.ValidateObservation(o, langs) != nil || (i > 0 && qnum(list[i-1].QID) >= qnum(o.QID)) {
				return errors.New("record: invalid or unsorted observation " + o.QID)
			}
		}
		return nil
	}
	if err := check(s.Read, false); err != nil {
		return Sample{}, err
	}
	if err := check(s.Expanded, true); err != nil {
		return Sample{}, err
	}
	for _, q := range slices.Concat(s.Anchors, s.OutRead, s.OutExp) {
		if !explore.ValidQID(q) {
			return Sample{}, errors.New("record: invalid QID " + q)
		}
	}
	return s, nil
}

// Encode writes a sample as indented JSON, one stable byte sequence per sample.
func Encode(s Sample) ([]byte, error) { return json.MarshalIndent(s, "", " ") }

func qnum(q string) int {
	n, _ := strconv.Atoi(q[1:])
	return n
}
