package core

import (
	"reflect"
	"strings"
	"testing"
)

// Synthetic fixture. No participant data.
const example = `{"Version":1,"ID":"00000000-0000-4000-8000-000000000000","Name":"Test","Born":20,"DNA":[80,65,75,70,45,55,60,70,40],"Interests":[70,50,45],"Events":[{"Card":0,"Day":20,"Action":"Explora"}]}`

func TestReplay(t *testing.T) {
	l, s, err := Parse(example, 20)
	if err != nil || s.Affinity[0] != 73 || s.Traits[0] != 81 || l.DNA[0] != 80 || s.Next == 0 || s.Remaining != 8 {
		t.Fatal(s, err)
	}
	_, other, _ := Parse(example, 20)
	if !reflect.DeepEqual(s, other) {
		t.Fatal(other)
	}
	_, later, _ := Parse(example, 25)
	if later.Affinity[0] != 70 || later.Remaining != 9 {
		t.Fatal(later)
	}
	_, reject, _ := Parse(strings.Replace(example, "Explora", "Descarta", 1), 20)
	if reject.Affinity[0] != 67 {
		t.Fatal(reject)
	}
}
func TestReject(t *testing.T) {
	for _, bad := range []string{example + "{}", strings.Replace(example, "Explora", "Execute", 1), strings.Replace(example, "80,", "101,", 1), strings.Replace(example, "Card", "Unknown", 1), strings.Replace(example, "Card\":0", "Card\":12", 1), strings.Replace(example, "Day\":20", "Day\":21", 1)} {
		if _, _, err := Parse(bad, 20); err == nil {
			t.Fatal("accepted invalid input")
		}
	}
}
func FuzzParse(f *testing.F) {
	f.Add(example)
	f.Add("{}")
	f.Fuzz(func(t *testing.T, raw string) { Parse(raw, 20) })
}

func TestExplanation(t *testing.T) {
	_, s, err := Parse(example, 20)
	if err != nil || s.Next != 3 || s.Reason != (Choice{Base: 113, Continuity: 7, Total: 120, Ties: 3}) {
		t.Fatal(s, err)
	}
	_, changed, err := Parse(strings.Replace(example, "Explora", "Canvia", 1), 20)
	if err != nil || changed.Next%3 != 1 || changed.Reason.Total != 77 || changed.Reason.Continuity != 0 {
		t.Fatal(changed, err)
	}
	for _, day := range []int{26, 27} {
		_, later, err := Parse(example, day)
		if err != nil || (later.Week[0] == 1) != (day == 26) || len(later.Changes) != 1 {
			t.Fatal(later, err)
		}
	}
}
