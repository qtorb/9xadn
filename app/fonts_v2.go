package app

import (
	"errors"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/explore"
	"github.com/qtorb/9xadn/projectes"
)

// The 14 days of the validation of v0.1 (CTO62 bis), as UTC days: from
// 2026-12-30 to 2027-01-12, both included. During them the sources of a Xen
// do not change. The dates are here, in the program, by Albert's condition of
// 23/12/2026 (E25): no option, variable or file lifts the refusal. Another
// validation with other dates means changing these two lines, with a review.
const (
	FreezeFirst = 20817 // 2026-12-30
	FreezeLast  = 20830 // 2027-01-12
)

// ErrSourcesFrozen means fonts was asked within the days of the validation.
var ErrSourcesFrozen = errors.New("the sources do not change from 2026-12-30 to 2027-01-12 (UTC)")

// ErrNoCycleYet means fonts was asked of a Xen that has not written anything:
// its anchors would be told apart from the ones of crea by nothing.
var ErrNoCycleYet = errors.New("the register is empty: make the Xen with the right sources instead")

func frozen(day int) bool { return day >= FreezeFirst && day <= FreezeLast }

// CanviarFontsV2 writes one fonts event with the whole new list of sources
// (doc 26 §1.3, E25), outside any cycle and without reading any source. The
// list follows the rules of crea: lower case, sorted, unique, 1 to 20. It
// returns the list in force before and after; when they are the same,
// nothing is written and changed is false. A paused Xen can change its
// sources. Within the days of the validation it always refuses with
// ErrSourcesFrozen and writes nothing: the day checked is the one of the
// clock and the one the event would carry.
func CanviarFontsV2(j JournalV2, c explore.Clock, xenID string, sources []string) (before, after []string, changed bool, err error) {
	src := make([]string, len(sources))
	for i, s := range sources {
		src[i] = strings.ToLower(s)
	}
	slices.Sort(src)
	src = slices.Compact(src)
	if len(src) == 0 || len(src) > projectes.MaxSources {
		return nil, nil, false, ErrNoSources
	}
	for _, s := range src {
		if projectes.SourceRepo(s) == "" {
			return nil, nil, false, ErrNoSources
		}
	}
	t, store, version, err := j.LoadV2(xenID)
	if err != nil {
		return nil, nil, false, err
	}
	s, err := projectes.Validate(t, store)
	if err != nil {
		return nil, nil, false, err
	}
	today := c.Today()
	day := max(today, s.LastDay)
	if frozen(today) || frozen(day) {
		return nil, nil, false, ErrSourcesFrozen
	}
	before = slices.Clone(s.Sources)
	if slices.Equal(before, src) {
		return before, before, false, nil
	}
	if len(t.Events) == 0 {
		return nil, nil, false, ErrNoCycleYet
	}
	e := projectes.Event{Seq: s.Next, Day: day, Kind: projectes.KindSources, Sources: src}
	if _, err := j.AppendV2(xenID, version, []projectes.Event{e}, nil); err != nil {
		return nil, nil, false, err
	}
	return before, src, true, nil
}

// FontsV2 returns the sources in force of a Xen, without reading any.
func FontsV2(j JournalV2, xenID string) ([]string, error) {
	t, store, _, err := j.LoadV2(xenID)
	if err != nil {
		return nil, err
	}
	s, err := projectes.Validate(t, store)
	return s.Sources, err
}
