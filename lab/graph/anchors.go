package graph

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/qtorb/9xadn/explore"
)

// AnchorFile is the separate file of anchors (encàrrec 04 §6): whoever fixes
// them does it before seeing results (CTO11).
type AnchorFile struct {
	Version int
	Fixture string
	Note    string
	Anchors []struct {
		QID  string
		Note string
	}
}

const maxAnchorFile = 64 << 10

// ParseAnchors reads an anchor file strictly and returns its QIDs in order.
func ParseAnchors(raw []byte) ([]string, error) {
	var f AnchorFile
	if len(raw) > maxAnchorFile {
		return nil, errors.New("lab: anchor file too large")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&f) != nil || d.Decode(new(any)) != io.EOF || f.Version != 1 || len(f.Anchors) == 0 || len(f.Anchors) > 20 {
		return nil, errors.New("lab: invalid anchor file")
	}
	var out []string
	for _, a := range f.Anchors {
		if !explore.ValidQID(a.QID) {
			return nil, errors.New("lab: invalid anchor QID")
		}
		out = append(out, a.QID)
	}
	return out, nil
}
