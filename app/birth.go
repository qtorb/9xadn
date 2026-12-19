package app

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/qtorb/9xadn/core"
	"github.com/qtorb/9xadn/explore"
)

// Nursery stores a Xen born in the laboratory: its Life v1 and its new
// trajectory, both or neither (CTO39). adapter/journal/files implements it.
type Nursery interface {
	Neix(t explore.Trajectory, life []byte) (version string, err error)
}

// ErrBadName means the name of a new Xen is empty or longer than a Life allows.
var ErrBadName = errors.New("the name must have 1 to 100 bytes")

// Neixer makes a Xen born in the laboratory (CTO39): it draws the nine values of
// the DNA and the three interests, each uniform over 0..100, and a UUID v4 from
// rnd (crypto/rand in xen-run), takes Born from the clock, and stores the Life
// v1 and the trajectory, with Birth = laboratori, at once. There is no way to
// give or retouch the DNA (MARCA3). It returns the Life that was written.
func Neixer(n Nursery, c explore.Clock, rnd io.Reader, name, rulesHash string) (core.Life, error) {
	if _, _, ok := explore.RulesByHash(rulesHash); !ok {
		return core.Life{}, ErrUnknownRules
	}
	if strings.TrimSpace(name) == "" || len(name) > 100 {
		return core.Life{}, ErrBadName
	}
	id, err := uuid4(rnd)
	if err != nil {
		return core.Life{}, err
	}
	draw := func(k int) ([]int, error) {
		out := make([]int, k)
		for i := range out {
			v, err := uniform101(rnd)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	}
	l := core.Life{Version: 1, ID: id, Name: name, Born: c.Today(), Events: []core.Event{}}
	if l.DNA, err = draw(9); err != nil {
		return core.Life{}, err
	}
	if l.Interests, err = draw(3); err != nil {
		return core.Life{}, err
	}
	raw, err := json.Marshal(l)
	if err != nil {
		return core.Life{}, err
	}
	if _, _, err := core.Parse(string(raw), l.Born); err != nil {
		return core.Life{}, ErrInvalidLife
	}
	t, err := explore.CreateBorn(l.ID, explore.DefaultSeed(l.ID), l.DNA, rulesHash, explore.BirthLab)
	if err != nil {
		return core.Life{}, err
	}
	if _, err := n.Neix(t, raw); err != nil {
		return core.Life{}, err
	}
	return l, nil
}

// uuid4 returns a random UUID v4 (RFC 9562) in lower case.
func uuid4(rnd io.Reader) (string, error) {
	var b [16]byte
	if _, err := io.ReadFull(rnd, b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:], nil
}

// uniform101 returns a value uniform over 0..100: bytes from 202 up are
// rejected, so that every value has two of the 202 accepted bytes.
func uniform101(rnd io.Reader) (int, error) {
	var b [1]byte
	for {
		if _, err := io.ReadFull(rnd, b[:]); err != nil {
			return 0, err
		}
		if b[0] < 202 {
			return int(b[0]) % 101, nil
		}
	}
}
