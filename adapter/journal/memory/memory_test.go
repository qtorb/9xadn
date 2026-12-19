package memory_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/qtorb/9xadn/adapter/journal/memory"
	"github.com/qtorb/9xadn/explore"
)

const xen = "00000000-0000-4000-8000-000000000001"

func fresh(t *testing.T) (*memory.Journal, string) {
	t.Helper()
	d := explore.RulesV1().Balanced
	tr, err := explore.New(xen, 1, d[:], explore.Anchor{Text: "curiositat sintètica", QID: "Q901001", By: "person"})
	if err != nil {
		t.Fatal(err)
	}
	j := memory.New()
	v, err := j.Create(tr)
	if err != nil {
		t.Fatal(err)
	}
	return j, v
}

func ev(seq, day int, kind string) []explore.Event {
	return []explore.Event{{Seq: seq, Day: day, Kind: kind}}
}

// C5
func TestStaleVersion(t *testing.T) {
	j, v1 := fresh(t)
	v2, err := j.Append(xen, v1, nil, ev(1, 1, explore.KindPause), nil)
	if err != nil || v2 == v1 {
		t.Fatalf("append: %v", err)
	}
	before, _ := j.Raw(xen)
	if _, err := j.Append(xen, v1, nil, ev(2, 2, explore.KindResume), nil); !errors.Is(err, explore.ErrStale) {
		t.Fatalf("stale version accepted: %v", err)
	}
	if after, _ := j.Raw(xen); !bytes.Equal(before, after) {
		t.Fatal("a stale append wrote")
	}
	_, _, v, err := j.Load(xen)
	if err != nil || v != v2 {
		t.Fatalf("version after load: %v", err)
	}
	tr, _, _, _ := j.Load(xen)
	if want, _ := explore.Version(tr); want != v2 {
		t.Fatal("version is not the SHA-256 of the canonical journal")
	}
}

func TestRejectWithoutWriting(t *testing.T) {
	j, v := fresh(t)
	tr, _, _, _ := j.Load(xen)
	if _, err := j.Create(tr); !errors.Is(err, explore.ErrExists) {
		t.Fatalf("create twice: %v", err)
	}
	if _, _, _, err := j.Load("00000000-0000-4000-8000-000000000002"); !errors.Is(err, explore.ErrNoXen) {
		t.Fatalf("unknown Xen: %v", err)
	}
	before, _ := j.Raw(xen)
	orphan := explore.Observation{QID: "Q1", Rev: "1", Label: map[string]string{"ca": "sintètic"}}
	bad := map[string]func() error{
		"invalid event": func() error { _, err := j.Append(xen, v, nil, ev(1, 1, explore.KindResume), nil); return err },
		"seq gap":       func() error { _, err := j.Append(xen, v, nil, ev(3, 1, explore.KindPause), nil); return err },
		"unreferenced observation": func() error {
			_, err := j.Append(xen, v, nil, ev(1, 1, explore.KindPause), []explore.Observation{orphan})
			return err
		},
		"second waiting anchor": func() error {
			_, err := j.Append(xen, v, []explore.Anchor{{Seq: 1, Text: "x", QID: "Q2", By: "person"}}, nil, nil)
			return err
		},
	}
	for name, f := range bad {
		if f() == nil {
			t.Errorf("%s accepted", name)
		}
		if after, _ := j.Raw(xen); !bytes.Equal(before, after) {
			t.Errorf("%s wrote", name)
		}
	}
}

func TestLock(t *testing.T) {
	j, _ := fresh(t)
	unlock, err := j.Lock(xen)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.Lock(xen); !errors.Is(err, explore.ErrBusy) {
		t.Fatalf("second lock: %v", err)
	}
	if err := unlock(); err != nil {
		t.Fatal(err)
	}
	again, err := j.Lock(xen)
	if err != nil {
		t.Fatal(err)
	}
	again()
}
