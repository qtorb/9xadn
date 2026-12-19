package system

import (
	"testing"
	"time"
)

func TestDay(t *testing.T) {
	late := time.Date(2026, 12, 19, 23, 59, 59, 0, time.FixedZone("UTC-5", -5*3600)) // already 20/12 in UTC
	if d := (Clock{Now: func() time.Time { return late }}).Today(); d != 20807 || Date(d) != "2026-12-20" {
		t.Fatalf("day %d %s", d, Date(d))
	}
	if Day(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)) != 0 {
		t.Fatal("epoch")
	}
}
