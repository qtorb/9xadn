//go:build race

package graph

// raceOn makes the long protocols run reduced under the race detector, which
// is how CI runs every test; the full protocol runs with plain go test and
// with the CLI (VERIFICATION.md).
const raceOn = true
