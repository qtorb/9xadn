package vista

import (
	"slices"

	"github.com/qtorb/9xadn/model"
	"github.com/qtorb/9xadn/projectes"
)

// Evidence is what a model may be told about one proposal (E16, doc 28
// §2.2): the detector, its fields and the paths of its proof.
type Evidence struct {
	Seq int
	model.Evidence
}

// Evidences returns the evidence of each proposal of the cycle of day, in
// the order of the register. It comes from the detector and the fields of
// the register (IDs, numbers and days) and from the paths of the nodes of
// the proof; the title of a node never goes (BUILDER219). The mode, the
// requests and the walk are not in it, so it says nothing of the draw.
func Evidences(t projectes.Trajectory, store projectes.Store, day int) []Evidence {
	var out []Evidence
	for _, e := range t.Events {
		if e.Kind != projectes.KindProposal || e.Day != day {
			continue
		}
		ev := model.Evidence{Detector: e.Detector, Kind: finding(e, store, false).Kind, Node: e.Node, Fields: map[string]string{}}
		for k, v := range e.Fields {
			ev.Fields[k] = v
		}
		for _, h := range e.Obs {
			if n, ok := store[h]; ok {
				ev.Paths = append(ev.Paths, n.Paths...)
			}
		}
		slices.Sort(ev.Paths)
		ev.Paths = slices.Compact(ev.Paths)
		if tr, err := model.Trim(ev); err == nil {
			out = append(out, Evidence{Seq: e.Seq, Evidence: tr})
		}
	}
	return out
}
