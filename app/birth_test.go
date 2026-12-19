package app

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"testing"

	"github.com/qtorb/9xadn/adapter/clock/fixed"
	"github.com/qtorb/9xadn/core"
	"github.com/qtorb/9xadn/explore"
)

type nursery struct {
	t    explore.Trajectory
	life []byte
	n    int
}

func (n *nursery) Neix(t explore.Trajectory, life []byte) (string, error) {
	n.t, n.life, n.n = t, life, n.n+1
	return explore.Version(t)
}

// CTO39: DNA and interests in 0..100, a UUID v4, Born from the clock, the
// Life readable by core.Parse with the DNA of the journal, Birth laboratori.
func TestNeixer(t *testing.T) {
	n := &nursery{}
	l, err := Neixer(n, fixed.Clock(20806), rand.Reader, "Sintètic", explore.RulesHashV2())
	if err != nil || n.n != 1 {
		t.Fatal(err)
	}
	if !explore.ValidXenID(l.ID) || l.Born != 20806 || len(l.DNA) != 9 || len(l.Interests) != 3 {
		t.Fatalf("Life: %+v", l)
	}
	for _, v := range append(append([]int{}, l.DNA...), l.Interests...) {
		if v < 0 || v > 100 {
			t.Fatalf("value %d out of 0..100", v)
		}
	}
	life, _, err := core.Parse(string(n.life), 20806)
	if err != nil || life.ID != n.t.XenID || n.t.Birth != explore.BirthLab || n.t.Engine.RulesHash != explore.RulesHashV2() {
		t.Fatalf("stored Life or journal: %v %+v", err, n.t)
	}
	for i := range life.DNA {
		if life.DNA[i] != n.t.DNA[i] || life.DNA[i] != l.DNA[i] {
			t.Fatal("the Life and the journal have different DNA")
		}
	}
	if _, err := Neixer(n, fixed.Clock(1), rand.Reader, "  ", explore.RulesHashV2()); !errors.Is(err, ErrBadName) {
		t.Fatalf("empty name: %v", err)
	}
	if _, err := Neixer(n, fixed.Clock(1), rand.Reader, "Sintètic", "00"); !errors.Is(err, ErrUnknownRules) {
		t.Fatalf("unknown rules: %v", err)
	}
	if n.n != 1 {
		t.Fatal("a refused birth reached the nursery")
	}
}

// The random source failing halfway stores nothing.
func TestNeixerRandomFails(t *testing.T) {
	for cut := 0; cut < 16+12; cut += 5 {
		n := &nursery{}
		r := io.LimitReader(rand.Reader, int64(cut))
		if _, err := Neixer(n, fixed.Clock(1), r, "Sintètic", explore.RulesHashV2()); err == nil || n.n != 0 {
			t.Fatalf("cut at byte %d: %v, %d stored", cut, err, n.n)
		}
	}
}

// Each value 0..100 comes from exactly two of the 202 accepted bytes; bytes
// 202..255 are drawn again.
func TestUniform101(t *testing.T) {
	count := make([]int, 101)
	for b := 0; b < 256; b++ {
		v, err := uniform101(bytes.NewReader([]byte{byte(b), 7}))
		if err != nil {
			t.Fatal(err)
		}
		if b >= 202 {
			if v != 7 {
				t.Fatalf("byte %d not drawn again", b)
			}
			continue
		}
		count[v]++
	}
	for v, c := range count {
		if c != 2 {
			t.Fatalf("value %d from %d bytes", v, c)
		}
	}
}
