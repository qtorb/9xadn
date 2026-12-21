package font

import (
	"context"
	"errors"
	"testing"
)

type src struct{ n int }

func (s *src) Get(ctx context.Context, r Request) (Response, error) {
	s.n++
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	if r.Path == "/fail" {
		return Response{}, errors.New("font test: HTTP 500")
	}
	return Response{Body: []byte(`[` + r.Query["page"] + `]`), More: r.Query["page"] == "1"}, nil
}

func TestKey(t *testing.T) {
	r := Request{Path: "/p", Query: map[string]string{"b": "2", "a": "1"}}
	if r.Key() != "/p?a=1&b=2" || (Request{Path: "/p"}).Key() != "/p" {
		t.Fatalf("key %q", r.Key())
	}
	w := r.With("a", "9")
	if r.Query["a"] != "1" || w.Query["a"] != "9" {
		t.Fatal("With changed the request")
	}
}

func TestRecorder(t *testing.T) {
	s := &src{}
	rec := NewRecorder(s)
	ctx := context.Background()
	all, err := All(ctx, rec, Request{Path: "/list"}, 3)
	if err != nil || len(all) != 2 {
		t.Fatalf("%d %v", len(all), err)
	}
	if _, err := rec.Get(ctx, Request{Path: "/fail"}); err == nil {
		t.Fatal("failure not passed on")
	}
	cut, cancel := context.WithCancel(ctx)
	cancel()
	rec.Get(cut, Request{Path: "/cut"})
	r := rec.Recording("test", "SINTÈTIC", true)
	if len(r.Entries) != 3 || r.Entries[0].Key != "/fail" {
		t.Fatalf("entries %+v (an interruption is not recorded)", r.Entries)
	}
	n := s.n
	rec.Get(ctx, Request{Path: "/list", Query: map[string]string{"page": "1"}})
	if s.n != n {
		t.Fatal("a recorded request reached the source")
	}
}

func TestLoadStrict(t *testing.T) {
	for _, raw := range []string{
		`{"Version":2,"Entries":[]}`,
		`{"Version":1,"Entries":[],"X":1}`,
		`{"Version":1,"Entries":[{"Key":"/a","Resp":{}},{"Key":"/a","Resp":{}}]}`,
		`{"Version":1,"Entries":[{"Key":"","Resp":{}}]}`,
		`{"Version":1,"Entries":[]} {}`,
	} {
		if _, _, err := Load([]byte(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}
