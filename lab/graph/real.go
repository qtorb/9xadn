package graph

import (
	"context"
	"errors"
)

// RealLabel goes on every CTO36 table: real data recorded once from Wikidata,
// virtual cycles.
const RealLabel = "virtual · dades reals gravades (wd-sample-v1)"

// AlarmMin is the CTO36 alarm: the engine must beat random on troballes in at
// least this many anchors, each judged at 25 of 30 seeds.
const AlarmMin = 3

// AnchorT is experiment T on one anchor (CTO36).
type AnchorT struct {
	Anchor     string
	T          TResult
	BeatsFinds bool // the engine wins troballes in at least T.Need seeds
}

// RealResult is CTO36 on a recorded sample.
type RealResult struct {
	Version   int
	Label     string
	Engine    string
	RulesHash string
	Sample    string // SHA-256 of the sample file
	Seeds     int
	Cycles    int
	Budget    int
	Verified  int
	Anchors   []AnchorT
	Passed    int  // anchors where T passes with the CTO24 rule
	BeatFinds int  // anchors where the engine beats random on troballes
	Alarm     bool // BeatFinds < AlarmMin
}

// RealT runs T per anchor over cfg.Source with cfg.Anchors, one anchor at a
// time and in their order, and judges the alarm. Nothing is tuned. before, if
// set, is called before each anchor (xen-record gives each its share of the
// cap there).
func RealT(ctx context.Context, cfg Config, before func(i int)) (RealResult, error) {
	if cfg.Source == nil {
		return RealResult{}, errors.New("lab: CTO36 needs a recorded source")
	}
	out := RealResult{Version: 1, Label: RealLabel, Sample: cfg.FixtureHash, Seeds: cfg.Seeds, Cycles: cfg.Cycles, Budget: cfg.Budget}
	for i, a := range cfg.Anchors {
		if before != nil {
			before(i)
		}
		one := cfg
		one.Anchors, one.OnlyT = []string{a}, true
		res, err := Experiments(ctx, one)
		if err != nil {
			return RealResult{}, err
		}
		out.Engine, out.RulesHash, out.Verified = res.Engine, res.RulesHash, out.Verified+res.Verified
		row := AnchorT{Anchor: a, T: res.T, BeatsFinds: res.T.WinsFindings >= res.T.Need}
		if res.T.Passed {
			out.Passed++
		}
		if row.BeatsFinds {
			out.BeatFinds++
		}
		out.Anchors = append(out.Anchors, row)
	}
	out.Alarm = out.BeatFinds < AlarmMin
	return out, nil
}
