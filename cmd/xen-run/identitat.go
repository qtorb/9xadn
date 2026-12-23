package main

// xen-run identitat (M1, doc 29 §2.3) says who a Xen over projects is and
// whether it still holds another copy of itself, and writes nothing.
//
//	xen-run identitat --data DIR --xen ID [--conte FITXER]
//
// One line per field: the XenID, the SHA-256 of the header, the hash of the
// register (the SHA-256 of trajectory.json, the one exporta and importa
// print), the number of cycles, the day of the last one and whether it is
// paused. With --conte, whether the register of the other file (a .9x, with
// its passphrase on the first line of stdin, or a trajectory.json) is an
// exact prefix of this one: same header, and its events are the first events
// here. It never says the mode of a cycle nor how many events or requests
// there are: within the validation that is blind (CTO62 bis).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"

	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/adapter/ninex"
	"github.com/qtorb/9xadn/projectes"
)

const identitatUsage = "xen-run: usage (identitat --data DIR --xen ID [--conte FITXER]; FITXER is a .9x, with its passphrase on the first line of stdin, or a trajectory.json)"

// headerHash is the SHA-256 of the canonical JSON of the register without
// its events: who the Xen is, apart from what it has lived (BUILDER274). Only
// the anchors of crea (seq 1) enter it: the ones a fonts event adds are part
// of what the Xen has lived, and the hash does not change with them (E25).
func headerHash(t projectes.Trajectory) (string, error) {
	t.Events = nil
	born := []projectes.Anchor{}
	for _, a := range t.Anchors {
		if a.Seq == 1 {
			born = append(born, a)
		}
	}
	t.Anchors = born
	raw, err := projectes.Encode(t)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// holds reports whether old is an exact prefix of t: the same events, one by
// one, and the same header. The anchors of old must be an exact prefix of
// the ones of t, and each one t adds must have a seq after the last event of
// old: it comes from a fonts event that old had not lived yet (E25).
func holds(t, old projectes.Trajectory) bool {
	n, m := len(old.Events), len(old.Anchors)
	if n > len(t.Events) || m > len(t.Anchors) || !slices.Equal(t.Anchors[:m], old.Anchors) {
		return false
	}
	last := 0
	if n > 0 {
		last = old.Events[n-1].Seq
	}
	for _, a := range t.Anchors[m:] {
		if a.Seq <= last {
			return false
		}
	}
	a, b := t, old
	a.Events, b.Events, a.Anchors, b.Anchors = nil, nil, nil, nil
	return reflect.DeepEqual(a, b) && (n == 0 || reflect.DeepEqual(t.Events[:n], old.Events))
}

func identitat(args []string, stdout, stderr io.Writer, e env) int {
	fl := flag.NewFlagSet("identitat", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	dataDir := fl.String("data", defaultData(), "data folder")
	xenID := fl.String("xen", "", "XenID")
	other := fl.String("conte", "", ".9x or trajectory.json that this register should hold")
	if fl.Parse(args) != nil || fl.NArg() != 0 || *dataDir == "" || *xenID == "" {
		fmt.Fprintln(stderr, identitatUsage)
		return 2
	}
	// Read only: not even the data folder is made.
	if fi, err := os.Stat(*dataDir); err != nil || !fi.IsDir() {
		return code(stderr, "no_data", "the data folder is not there")
	}
	j, err := files.Open(*dataDir)
	if err != nil {
		return fail(stderr, err)
	}
	defer j.Close()
	if v, err := j.VersionOf(*xenID); err == nil && v != 2 {
		return code(stderr, "journal_v1", "identitat is for a Xen over projects")
	}
	t, store, _, err := j.LoadV2(*xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	s, err := projectes.Validate(t, store)
	if err != nil {
		return failV2(stderr, err)
	}
	blocks, err := j.Export(*xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	head, err := headerHash(t)
	if err != nil {
		return failV2(stderr, err)
	}
	sum := sha256.Sum256(blocks["trajectoria"])
	last := "cap"
	if s.Cycle > 0 {
		last = projectes.Date(s.CycleDay)[:10]
	}
	fmt.Fprintf(stdout, "XenID: %s\ncapçalera: %s\nregistre: %s\ncicles: %d\núltim cicle: %s\nen pausa: %s\n",
		t.XenID, head, hex.EncodeToString(sum[:]), s.Cycle, last, map[bool]string{true: "sí", false: "no"}[s.Paused])
	if *other == "" {
		return 0
	}
	raw, err := readSmall(*other, ninex.MaxFile)
	if err != nil {
		return code(stderr, "unreadable", "")
	}
	if bytes.HasPrefix(raw, []byte("9X0")) {
		pass, err := readPass(e.stdin)
		if err != nil {
			return code(stderr, "bad_passphrase", "at least 12 characters, on the first line of stdin")
		}
		opened, err := ninex.Archive{}.Open(raw, pass)
		if err != nil {
			return failPortable(stderr, err)
		}
		if raw = opened["trajectoria"]; raw == nil {
			return code(stderr, "only_life", "a 9X01 copy holds a Life v1, not a register")
		}
	}
	old, _, err := projectes.Parse(raw, nil)
	if err != nil {
		return code(stderr, "not_a_register", "the file of --conte is not a .9x nor a trajectory.json of a Xen over projects")
	}
	if !holds(t, old) {
		fmt.Fprintln(stdout, "conté l'altre registre com a prefix exacte: no")
		return 1
	}
	fmt.Fprintln(stdout, "conté l'altre registre com a prefix exacte: sí")
	return 0
}
