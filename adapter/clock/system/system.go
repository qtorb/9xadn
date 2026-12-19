// Package system is the Clock of the runner (B5): the UTC day of the system
// clock, as days since 1970-01-01.
package system

import "time"

// Clock implements explore.Clock. Now, when set, replaces time.Now (tests).
type Clock struct{ Now func() time.Time }

// Today returns the current UTC day.
func (c Clock) Today() int { return Day(c.now()) }

func (c Clock) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// Day is the UTC day of t, as days since 1970-01-01.
func Day(t time.Time) int { return int(t.UTC().Unix() / 86400) }

// Date is the UTC calendar date of day d (YYYY-MM-DD).
func Date(d int) string { return time.Unix(int64(d)*86400, 0).UTC().Format(time.DateOnly) }
