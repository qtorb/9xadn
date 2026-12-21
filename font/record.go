package font

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"sync"
)

// MaxRecording bounds a recording file.
const MaxRecording = 64 << 20

// Recording holds what a source answered, request by request. A recording of
// a real source holds the person's data: it is kept with the Xen, never in
// Git. The recordings in Git are synthetic and say so in Note.
type Recording struct {
	Version   int    // 1
	Synthetic bool   // true: made by hand or by a generator, not read from a source
	Note      string // what it is, without any text of a person
	Source    string // e.g. api.github.com
	Entries   []Entry
}

// Entry is one recorded answer.
type Entry struct {
	Key  string // Request.Key()
	Resp Response
	Err  string `json:",omitempty"` // a failure is recorded too, by its message
}

// Recorder is a Font that serves what it holds and, when Source is not nil,
// asks Source for the rest and keeps the answer. Serving a recording gives
// back, call for call, what the source gave.
type Recorder struct {
	Source Font // nil: serve only

	mu      sync.Mutex
	entries map[string]Entry
}

// NewRecorder returns an empty recorder on src.
func NewRecorder(src Font) *Recorder { return &Recorder{Source: src, entries: map[string]Entry{}} }

// Load reads a recording strictly and returns a recorder that serves it.
func Load(raw []byte) (*Recorder, Recording, error) {
	var rec Recording
	if len(raw) > MaxRecording {
		return nil, rec, errors.New("font: recording too large")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&rec) != nil || d.Decode(new(any)) != io.EOF || rec.Version != 1 {
		return nil, Recording{}, errors.New("font: not a recording v1")
	}
	r := NewRecorder(nil)
	for _, e := range rec.Entries {
		if _, dup := r.entries[e.Key]; dup || e.Key == "" {
			return nil, Recording{}, errors.New("font: duplicate or empty key in the recording")
		}
		r.entries[e.Key] = e
	}
	return r, rec, nil
}

// Get implements Font.
func (r *Recorder) Get(ctx context.Context, q Request) (Response, error) {
	k := q.Key()
	r.mu.Lock()
	e, ok := r.entries[k]
	r.mu.Unlock()
	if ok {
		if e.Err != "" {
			return Response{}, errors.New(e.Err)
		}
		return clone(e.Resp), nil
	}
	if r.Source == nil {
		return Response{}, ErrNotRecorded
	}
	resp, err := r.Source.Get(ctx, q)
	if ctx.Err() != nil {
		return Response{}, err // an interruption is not an answer of the source
	}
	e = Entry{Key: k, Resp: clone(resp)}
	if err != nil {
		e = Entry{Key: k, Err: err.Error()}
	}
	r.mu.Lock()
	r.entries[k] = e
	r.mu.Unlock()
	return resp, err
}

// Recording returns what the recorder holds, sorted by key.
func (r *Recorder) Recording(source, note string, synthetic bool) Recording {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := Recording{Version: 1, Synthetic: synthetic, Note: note, Source: source, Entries: []Entry{}}
	for _, e := range r.entries {
		rec.Entries = append(rec.Entries, e)
	}
	slices.SortFunc(rec.Entries, func(a, b Entry) int { return cmpString(a.Key, b.Key) })
	return rec
}

func cmpString(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func clone(r Response) Response {
	r.Body = bytes.Clone(r.Body)
	return r
}
