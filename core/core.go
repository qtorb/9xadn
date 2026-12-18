package core

import (
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type Event struct {
	Day, Card int
	Action    string
}
type Life struct {
	Version        int
	ID, Name       string
	Born           int
	DNA, Interests []int
	Events         []Event
}

// Choice exposes the winning score without persisting derived data.
type Choice struct {
	Base, RepeatPenalty, Continuity, LastPenalty, Total, Ties int
}
type State struct {
	Reason           Choice
	Week             [3]int
	Traits, Affinity []int
	Next, Remaining  int
	Saved            [12]bool
	Changes          []string
}

var invalid = errors.New("invalid history")
var id = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$")

func Parse(raw string, day int) (Life, State, error) {
	var l Life
	var s State
	if len(raw) > 1000000 {
		return l, s, invalid
	}
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&l) != nil || d.Decode(new(any)) != io.EOF || l.Version != 1 || !id.MatchString(l.ID) || strings.TrimSpace(l.Name) == "" || len(l.Name) > 100 || l.Born < 1 || day < l.Born || day > 100000 || len(l.DNA) != 9 || len(l.Interests) != 3 || len(l.Events) > 10000 || l.Events == nil {
		return l, s, invalid
	}
	for _, v := range append(l.DNA[:len(l.DNA):len(l.DNA)], l.Interests...) {
		if v < 0 || v > 100 {
			return l, s, invalid
		}
	}
	s.Traits = append([]int{}, l.DNA...)
	s.Affinity = append([]int{}, l.Interests...)
	t := s.Traits
	last := l.Born
	var seen [12]int
	used := 0
	decay := func(now int) {
		if now > last {
			used = 0
		}
		for i, v := range s.Affinity {
			delta := v - l.Interests[i]
			loss := (now - last) * (100 - t[6]) / 25
			s.Affinity[i] = l.Interests[i] + max(0, delta-loss) + min(0, delta+loss)
		}
		last = now
	}
	for _, e := range l.Events {
		if e.Day < last || e.Day > day || e.Card < 0 || e.Card >= 12 {
			return l, s, invalid
		}
		decay(e.Day)
		if used >= 6+t[7]/20 {
			return l, s, invalid
		}
		used++
		if day-e.Day < 7 {
			s.Week[e.Card%3]++
		}
		i := e.Card % 3
		seen[e.Card]++
		k := 1 + t[3]/25
		before := s.Affinity[i]
		switch e.Action {
		case "Explora":
			t[0] = min(100, t[0]+1)
		case "Aprofundeix":
			k *= 2
			t[5] = min(100, t[5]+1)
		case "Guarda":
			s.Saved[e.Card] = true
		case "Descarta":
			k = -k
			t[1] = min(100, t[1]+1)
		case "Canvia":
			k = -1
		default:
			return l, s, invalid
		}
		s.Affinity[i] = min(100, max(0, before+k))
		s.Changes = append(s.Changes, fmtChange(before, s.Affinity[i]))
	}
	decay(day)
	s.Remaining = 6 + t[7]/20 - used
	best := -100000000
	for j := 0; j < 12; j++ {
		c := (j + day - l.Born) % 12
		i := c % 3
		r := Choice{Base: s.Affinity[i] * (100 + t[5]) / 100, RepeatPenalty: seen[c] * (100 + t[0] - t[1]), Ties: 1}
		if n := len(l.Events); n > 0 {
			prev := l.Events[n-1]
			if prev.Card == c {
				r.LastPenalty = 10000
			}
			if prev.Card%3 == i {
				if prev.Action == "Canvia" {
					r.Continuity = -500
				} else {
					r.Continuity = t[2] / 10
				}
			}
		}
		r.Total = r.Base - r.RepeatPenalty + r.Continuity - r.LastPenalty
		if r.Total == best {
			s.Reason.Ties++
		}
		if r.Total > best {
			s.Reason = r
			best = r.Total
			s.Next = c
		}
	}
	return l, s, nil
}
func fmtChange(a, b int) string { return strconv.Itoa(a) + " → " + strconv.Itoa(b) }
