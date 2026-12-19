package graph

import "testing"

// CTO22 (doc 17 §3, option D): the same number of moves for engine and random,
// in journal order, across the cycles of the week; a step back is not a move;
// k < 7 leaves the anchor out.
func TestDiversitySameSteps(t *testing.T) {
	mv := func(groups ...string) []Move {
		var out []Move
		for _, g := range groups {
			out = append(out, Move{Group: g})
		}
		return out
	}
	// Engine: 8 moves in two cycles, 4 groups in the first 8. Random: 10 moves,
	// 3 groups in the first 8 and a fourth only at move 9: k = 8 cuts it off.
	engine := []CycleRec{{Cycle: 1, Moves: mv("a", "b", "a"), Found: true, Dists: []int{1, 2, 1, 2}}, {Cycle: 2, Moves: mv("c", "a", "d", "a", "a")}}
	random := []CycleRec{{Cycle: 1, Moves: mv("a", "a", "b", "b", "c", "a", "b", "c", "d", "d")}}
	de, dr, k, ok := sameSteps(engine, random)
	if !ok || k != 8 || de != 4 || dr != 3 {
		t.Fatalf("de %d dr %d k %d ok %v", de, dr, k, ok)
	}
	// Fewer than 7 common moves: left out.
	if _, _, k, ok := sameSteps(engine, []CycleRec{{Moves: mv("a", "b", "c", "d", "e", "f")}}); ok || k != 6 {
		t.Fatalf("k %d ok %v", k, ok)
	}
}
