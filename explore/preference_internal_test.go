package explore

import "testing"

// CTO35: each answer moves the group of its troballa by its amount, within
// ±PrefMax; ja_ho_sabia moves nothing; a new day brings every group
// PrefOblit·Oblit closer to 0 and never past it.
func TestPreferenceArithmetic(t *testing.T) {
	r := v1()
	s := State{DNA: r.Balanced[:], pref: map[string]int{}, findGroup: map[int]string{7: "causa", 9: "tema"}}
	fb := func(answer string, ref int) { prefer(&s, Event{Kind: KindFeedback, Answer: answer, Ref: ref}) }
	fb("segueix", 7)
	fb("guarda", 7)
	fb("ja_ho_sabia", 9)
	if s.pref["causa"] != 375 || s.pref["tema"] != 0 {
		t.Fatalf("after segueix, guarda and ja_ho_sabia: %v", s.pref)
	}
	for range 10 {
		fb("segueix", 7)
		fb("per_aqui_no", 9)
	}
	if s.pref["causa"] != r.PrefMax || s.pref["tema"] != -r.PrefMax {
		t.Fatalf("bounds: %v", s.pref)
	}
	step := r.PrefOblit * s.Params().Oblit // 50 with Con 50
	if step != 50 {
		t.Fatalf("PrefOblit·Oblit = %d with the balanced DNA", step)
	}
	s.pref = map[string]int{"causa": 120, "tema": -30, "us": -500}
	forget(&s)
	if s.pref["causa"] != 70 || s.pref["us"] != -450 {
		t.Fatalf("forget: %v", s.pref)
	}
	if _, ok := s.pref["tema"]; ok {
		t.Fatalf("a group within one step of 0 did not reach it: %v", s.pref)
	}
	// Con 100 forgets nothing (Oblit 0).
	s.DNA = append([]int(nil), r.Balanced[:]...)
	s.DNA[TraitRetention] = 100
	forget(&s)
	if s.pref["causa"] != 70 {
		t.Fatalf("Con 100 forgot: %v", s.pref)
	}
}
