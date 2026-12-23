package projectes

// The draw of the validation (CTO62, doc 26 §1.3): 14 days, 7 in agenda and
// 7 in llista, in an order drawn from a seed and kept in the repository
// (validacio/sorteig.json) before day 1. It is not part of the journal; each
// mode event of those days must match it, and verify checks it.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"slices"

	"github.com/qtorb/9xadn/explore"
)

// DrawDays is the length of the validation.
const DrawDays = 14

// Draw is the file validacio/sorteig.json.
type Draw struct {
	Version int    // 1
	XenID   string // the Xen it is for
	Start   int    // UTC day of day 1
	Seed    uint64 // drawn with crypto/rand when it was made
	Modes   []string
}

// ErrDraw means a draw file is not valid.
var ErrDraw = errors.New("sorteig: not a valid draw")

// NewDraw makes the draw of a seed: 7 agenda and 7 llista shuffled with
// PCG(seed, 0).
func NewDraw(xenID string, start int, seed uint64) Draw {
	modes := make([]string, 0, DrawDays)
	for i := range DrawDays {
		if i < DrawDays/2 {
			modes = append(modes, ModeAgenda)
		} else {
			modes = append(modes, ModeList)
		}
	}
	r := rand.New(rand.NewPCG(seed, 0))
	r.Shuffle(len(modes), func(i, j int) { modes[i], modes[j] = modes[j], modes[i] })
	return Draw{Version: 1, XenID: xenID, Start: start, Seed: seed, Modes: modes}
}

// EncodeDraw is the canonical JSON of a draw, with a final newline.
func EncodeDraw(d Draw) []byte {
	raw, _ := json.MarshalIndent(d, "", " ")
	return append(raw, '\n')
}

// ParseDraw reads a draw strictly: no unknown field, canonical, and its modes
// are those of its seed.
func ParseDraw(raw []byte) (Draw, error) {
	var d Draw
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if len(raw) > 4096 || dec.Decode(&d) != nil || dec.Decode(new(any)) != io.EOF || d.Version != 1 ||
		!explore.ValidXenID(d.XenID) || d.Start < 1 || d.Start > maxDay {
		return Draw{}, ErrDraw
	}
	want := NewDraw(d.XenID, d.Start, d.Seed)
	if !slices.Equal(d.Modes, want.Modes) || !bytes.Equal(EncodeDraw(want), raw) {
		return Draw{}, ErrDraw
	}
	return d, nil
}

// ModeOn returns the mode of day, or false outside the 14 days.
func (d Draw) ModeOn(day int) (string, bool) {
	if day < d.Start || day >= d.Start+DrawDays {
		return "", false
	}
	return d.Modes[day-d.Start], true
}

// CheckDraw reports the first mode event of t, within the days of the draw,
// whose mode is not the drawn one (seq), or 0.
func CheckDraw(t Trajectory, d Draw) (int, error) {
	if d.XenID != t.XenID {
		return 0, ErrDraw
	}
	for _, e := range t.Events {
		if m, ok := d.ModeOn(e.Day); ok && e.Kind == KindMode && e.Mode != m {
			return e.Seq, nil
		}
	}
	return 0, nil
}

// CheckDrawSources reports the first fonts event of t within the days of the
// draw (seq), or 0: the sources do not change during the validation (E25).
func CheckDrawSources(t Trajectory, d Draw) int {
	for _, e := range t.Events {
		if _, ok := d.ModeOn(e.Day); ok && e.Kind == KindSources {
			return e.Seq
		}
	}
	return 0
}

// The empremta of the draw (CTO62 bis): until it is revealed, only the
// SHA-256 of the exact bytes of sorteig.json is public. The file of the
// empremta is one line in the format of sha256sum, so that sha256sum -c
// checks the revealed file: 64 lowercase hex, two spaces, the file name.

// ErrDigest is a draw that does not match its empremta, or an empremta that
// cannot be read.
var ErrDigest = errors.New("the draw does not match its empremta")

// EncodeDigest is the empremta file of raw, a draw saved as name (a base
// name, without folders).
func EncodeDigest(raw []byte, name string) []byte {
	sum := sha256.Sum256(raw)
	return []byte(hex.EncodeToString(sum[:]) + "  " + name + "\n")
}

// CheckDigest reports whether digest is a well-formed empremta of raw. The
// name in it is not compared: the file can be moved or renamed.
func CheckDigest(raw, digest []byte) error {
	line, ok := bytes.CutSuffix(digest, []byte("\n"))
	if !ok || len(line) < 64+3 || bytes.ContainsAny(line, "\n\r") || string(line[64:66]) != "  " {
		return ErrDigest
	}
	want, err := hex.DecodeString(string(line[:64]))
	if err != nil || string(line[:64]) != hex.EncodeToString(want) {
		return ErrDigest
	}
	sum := sha256.Sum256(raw)
	if !bytes.Equal(sum[:], want) {
		return ErrDigest
	}
	return nil
}
