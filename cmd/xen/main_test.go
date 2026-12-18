package main

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestResume(t *testing.T) {
	path := t.TempDir() + "/test.json"
	raw, _ := json.Marshal(experiment(1, 180))
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	p, err := resume(path, 1, 365)
	if err != nil || !reflect.DeepEqual(p, experiment(1, 365)) {
		t.Fatal("resume", err)
	}
	if err = os.WriteFile(path, bytes.Replace(raw, []byte("100"), []byte("101"), 1), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = resume(path, 1, 365); err == nil {
		t.Fatal("accepted altered fixture")
	}
}
func TestCohort(t *testing.T) {
	var total, spent, finds [2]int
	wins := 0
	for seed := uint64(1); seed <= 30; seed++ {
		p := experiment(seed, 365)
		if p[0].Current().Confirmed > p[1].Current().Confirmed {
			wins++
		}
		for i, r := range p {
			s := r.Current()
			total[i] += s.Confirmed
			spent[i] += s.Spent
			finds[i] += s.Findings
			if len(r.Log) != 2920 || s.Day != 365 || s.Tick != 8 || s.Findings != s.Confirmed+s.Dropped+s.Pending[0]+s.Pending[1]+s.Pending[2] {
				t.Fatal(seed, s)
			}
			for _, step := range r.Log {
				if step.After.Balance < 0 || step.After.Balance != step.Before.Balance-step.Cost[step.Action] || step.Before.Tick == 0 && step.Before.Balance != 100 {
					t.Fatal(step)
				}
				for _, score := range step.Scores {
					if score > step.Scores[step.Action] {
						t.Fatal(step)
					}
				}
			}
		}
	}
	t.Log("Synthetic paired years, processed", total, "spent", spent, "found", finds, "wins", wins)
}
