package main

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/qtorb/9xadn/explore"
)

// reasons is the fixed table of phrases for each signal (09 §3.3): no AI, no
// text from the journal other than numbers.
var reasons = map[string]string{
	explore.SignalDrought:  "el cicle %d ha completat una ratxa de cicles seguits sense troballa (#%d)",
	explore.SignalRepeated: "el cicle %d ha trobat una cosa massa semblant a una troballa anterior (#%d)",
	explore.SignalFar:      "el cicle %d ha trobat una cosa gairebé fora de la curiositat (#%d)",
	explore.SignalDeadEnd:  "el cicle %d ha hagut de tornar enrere fins al límit (#%d)",
	explore.SignalRest:     "repòs: cicles seguits sense cap senyal fins al cicle %d (#%d)",
}

func reason(e explore.Event) string { return fmt.Sprintf(reasons[e.Signal], e.Cycle, e.Ref) }

func signed(v int) string { return fmt.Sprintf("%+d", v) }

func adjustLine(e explore.Event) string {
	return fmt.Sprintf("ajust: %s %s (ara %s) perquè %s", e.Axis, signed(e.Delta), signed(e.Value), reason(e))
}

func restoreLine(e explore.Event) string {
	if e.Ref == 0 {
		return "restaura: l'experiència torna a zero"
	}
	return fmt.Sprintf("restaura: l'experiència torna a com estava en tancar el cicle %d", e.Ref)
}

const activateLine = "activa_experiencia: a partir d'aquí, regles v2 amb l'experiència a zero"

func total(c []explore.Event) int {
	v := 0
	for _, e := range c {
		v += e.Delta
	}
	return v
}

func why(c []explore.Event) string {
	parts := make([]string, 0, len(c))
	for _, e := range c {
		parts = append(parts, signed(e.Delta)+" "+reason(e))
	}
	return strings.Join(parts, "; ")
}

// retouched explains, under a step, each weight the experience moved away from
// the DNA and why (09 §3.3).
func retouched(w io.Writer, t explore.Trajectory, c explore.Chain) {
	r, _, ok := explore.RulesByHash(t.Engine.RulesHash)
	if !ok || r.Experiencia == nil || !r.Experiencia.Enabled {
		return
	}
	o, ten := total(c[0]), total(c[1])
	dna, p := explore.Derive(t.DNA), explore.Effective(t.DNA, r, o, ten)
	if p.WNov != dna.WNov {
		fmt.Fprintf(w, "    w_nov %d = ADN %d %s d'experiència · obertura %s: %s\n", p.WNov, dna.WNov, signed(p.WNov-dna.WNov), signed(o), why(c[0]))
		fmt.Fprintf(w, "    w_rel %d = ADN %d %s (mateix motiu)\n", p.WRel, dna.WRel, signed(p.WRel-dna.WRel))
	}
	if p.StepMin != dna.StepMin {
		fmt.Fprintf(w, "    llindar de pas %d = ADN %d %s · tenacitat %s: %s\n", p.StepMin, dna.StepMin, signed(p.StepMin-dna.StepMin), signed(ten), why(c[1]))
	}
}

// showExperience prints the tendencies, their history and the weights they
// retouch now (09 §4).
func showExperience(w, stderr io.Writer, t explore.Trajectory, store explore.Store) int {
	s, err := explore.Replay(t, store)
	if err != nil {
		return fail(stderr, err)
	}
	if !s.Experienced() {
		note := ""
		if s.Activable() {
			note = " (v2-control: es pot activar amb «experiencia activa»)"
		}
		fmt.Fprintf(w, "Xen %s · naixement %s · regles %s · sense experiència%s\n", t.XenID, t.Birth, t.Engine.RulesHash[:12], note)
		return 0
	}
	r := explore.RulesV2() // the same block in v2 and v2-control; an activated journal still names v2-control in its header
	capacity, rest := explore.Bounds(t.DNA, r.Experiencia)
	fmt.Fprintf(w, "Xen %s · naixement %s · regles %s\n", t.XenID, t.Birth, t.Engine.RulesHash[:12])
	fmt.Fprintf(w, "obertura %s, tenacitat %s (sostre %d, repòs %d cicles)\n", signed(s.Openness), signed(s.Tenacity), capacity, rest)
	dna, p := explore.Derive(t.DNA), s.Params()
	fmt.Fprintf(w, "pesos: w_nov %d (ADN %d), w_rel %d (ADN %d), llindar de pas %d (ADN %d)\n", p.WNov, dna.WNov, p.WRel, dna.WRel, p.StepMin, dna.StepMin)
	for _, e := range t.Events {
		switch e.Kind {
		case explore.KindAdjust:
			fmt.Fprintf(w, "#%d dia %d %s\n", e.Seq, e.Day, adjustLine(e))
		case explore.KindRestore:
			fmt.Fprintf(w, "#%d dia %d %s\n", e.Seq, e.Day, restoreLine(e))
		case explore.KindActivate:
			fmt.Fprintf(w, "#%d dia %d %s\n", e.Seq, e.Day, activateLine)
		}
	}
	cycles := slices.Sorted(maps.Keys(s.History()))
	if len(cycles) > 0 {
		fmt.Fprintf(w, "es pot restaurar a: 0 (zero) o a un dels cicles %d–%d\n", cycles[0], cycles[len(cycles)-1])
	}
	return 0
}
