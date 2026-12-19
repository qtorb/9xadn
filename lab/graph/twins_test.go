package graph

import (
	"context"
	"testing"
)

func twinsConfig(t testing.TB, seeds, long int) TwinsConfig {
	return TwinsConfig{Normal: loadFile(t, "twins-v3.json"), Barren: loadFile(t, "twins-v3-erm.json"), NormalHash: "test", BarrenHash: "test",
		AnchorR: "Q930001", AnchorS: "Q940001", Seeds: seeds, Phase: 20, Budget: 60, LongCycles: long, Return: 120}
}

// F2–F5 and F7 (09 §5): the twins protocol on the synthetic twins worlds. The
// criteria are reported, not asserted (CTO11); what is asserted is that the
// protocol ran on the engine (every trajectory verified) and that E1, E3 and
// E6, which hold by construction of the contract, hold.
func TestTwins(t *testing.T) {
	seeds, long := 30, 10000
	if testing.Short() || raceOn {
		seeds, long = 3, 500
	}
	res, err := Twins(context.Background(), twinsConfig(t, seeds, long))
	if err != nil {
		t.Fatal(err)
	}
	if !res.E1.Passed || !res.E3.Passed || !res.E6.Passed || res.Verified == 0 {
		t.Fatalf("E1 %v E3 %+v E6 %+v", res.E1.Passed, res.E3, res.E6)
	}
	t.Logf("%s", res.Summary())
	t.Logf("E2: mean Jaccard evolution %d, control %d (‰); lower in %d of %d; obertura B > A in %d (need %d)",
		res.E2.MeanEvo, res.E2.MeanCtl, res.E2.Lower, seeds, res.E2.Opener, res.E2.Need)
	t.Logf("E3: %d retouched steps in phase 2, %d explained, %d links from phase 1", res.E3.Retouched, res.E3.Explained, res.E3.FromPhase1)
	t.Logf("E4: %d barren cycles, obertura %d…%d, tenacitat ≤ %d (cap %d), weights in range %v; return: %d cycles × %d seeds, %d windows, %d violations, %d of %d seeds with a window (need %d), %d cycles' signals checked",
		res.E4.Cycles, res.E4.MinOpen, res.E4.MaxOpen, res.E4.MaxTenac, res.E4.Cap, res.E4.WeightsInRange, res.E4.ReturnCycles, len(res.E4.Rows), res.E4.Windows, res.E4.Violations, res.E4.WithWindow, len(res.E4.Rows), res.E4.Need, res.E4.SignalsChecked)
	t.Logf("%d trajectories verified", res.Verified)
}
