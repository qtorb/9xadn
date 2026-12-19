// Package fixed is a Clock that always returns the same day, for tests, the
// Lab and the CLI's --day. The system clock arrives with B5.
package fixed

// Clock implements explore.Clock.
type Clock int

// Today returns the fixed day.
func (c Clock) Today() int { return int(c) }
