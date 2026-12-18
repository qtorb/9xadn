package explore

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"unicode/utf8"
)

// Source is the port through which the core obtains graph data. Implementations
// (fixture, record/replay, network) live outside this package. The core never
// executes or renders what a Source returns.
type Source interface {
	Get(qid string) (Observation, error)
}

// Limits for observations. They bound memory before anything else is read.
const (
	MaxObservationBytes = 256 << 10
	maxLangs            = 16
	maxText             = 400
	maxTitle            = 255
	maxClasses          = 64
	maxEdges            = 1000
	maxInDegree         = 1_000_000_000
)

var (
	qidRe   = regexp.MustCompile(`^Q[1-9][0-9]{0,9}$`)
	pidRe   = regexp.MustCompile(`^P[1-9][0-9]{0,9}$`)
	langRe  = regexp.MustCompile(`^[a-z]{2,3}$`)
	siteRe  = regexp.MustCompile(`^[a-z]{2,3}wiki$`)
	revRe   = regexp.MustCompile(`^[0-9]{0,20}$`)
	hashRe  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	uuidRe  = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)
	errObsv = errors.New("invalid observation")
)

// ValidQID reports whether s is a well formed Wikidata item id.
func ValidQID(s string) bool { return qidRe.MatchString(s) }

// ValidPID reports whether s is a well formed Wikidata property id.
func ValidPID(s string) bool { return pidRe.MatchString(s) }

// ValidateObservation checks an observation against the strict v1 schema.
func ValidateObservation(o Observation) error {
	if !ValidQID(o.QID) || !revRe.MatchString(o.Rev) || o.Day < 0 || o.InDegree < 0 || o.InDegree > maxInDegree {
		return errObsv
	}
	texts := func(m map[string]string, key *regexp.Regexp, limit int) bool {
		if len(m) > maxLangs {
			return false
		}
		for k, v := range m {
			if !key.MatchString(k) || v == "" || len(v) > limit || !utf8.ValidString(v) {
				return false
			}
		}
		return true
	}
	if !texts(o.Label, langRe, maxText) || !texts(o.Desc, langRe, maxText) || !texts(o.Sitelinks, siteRe, maxTitle) {
		return errObsv
	}
	if len(o.Classes) > maxClasses || len(o.Edges) > maxEdges {
		return errObsv
	}
	for _, c := range o.Classes {
		if !ValidQID(c) {
			return errObsv
		}
	}
	for _, e := range o.Edges {
		if !ValidPID(e.P) || !ValidQID(e.Q) || (e.Dir != 1 && e.Dir != -1) {
			return errObsv
		}
	}
	return nil
}

// ParseObservation decodes one observation strictly and validates it.
func ParseObservation(raw []byte) (Observation, error) {
	var o Observation
	if len(raw) > MaxObservationBytes {
		return o, errObsv
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&o) != nil || d.Decode(new(any)) != io.EOF {
		return Observation{}, errObsv
	}
	if err := ValidateObservation(o); err != nil {
		return Observation{}, err
	}
	return o, nil
}

// ObsHash is the content address of an observation: SHA-256 of its canonical
// JSON (struct field order, sorted map keys).
func ObsHash(o Observation) string {
	raw, err := json.Marshal(o)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}
