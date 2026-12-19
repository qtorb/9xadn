package explore

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"slices"
	"strconv"
	"unicode/utf8"
)

// Limits for observations. They bound memory before anything else is read.
const (
	MaxObservationBytes = 256 << 10
	maxText             = 400
	maxTitle            = 255
	maxClasses          = 64
	maxEdges            = 1000
	maxInDegree         = 1_000_000_000
	maxWikis            = 10_000 // sitelinks of one entity: far above any real one
	maxEngineLangs      = 5
)

var (
	qidRe  = regexp.MustCompile(`^Q[1-9][0-9]{0,9}$`)
	pidRe  = regexp.MustCompile(`^P[1-9][0-9]{0,9}$`)
	langRe = regexp.MustCompile(`^[a-z]{2,3}$`)
	revRe  = regexp.MustCompile(`^[0-9]{0,20}$`)
	hashRe = regexp.MustCompile(`^[0-9a-f]{64}$`)
	uuidRe = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)
)

// ValidQID reports whether s is a well formed Wikidata item id.
func ValidQID(s string) bool { return qidRe.MatchString(s) }

// ValidXenID reports whether s is a UUID v4 in the Life v1 form.
func ValidXenID(s string) bool { return uuidRe.MatchString(s) }

// ValidPID reports whether s is a well formed Wikidata property id.
func ValidPID(s string) bool { return pidRe.MatchString(s) }

func validLangs(langs []string) bool {
	if len(langs) < 1 || len(langs) > maxEngineLangs {
		return false
	}
	for i, l := range langs {
		if !langRe.MatchString(l) || slices.Contains(langs[:i], l) {
			return false
		}
	}
	return true
}

func qnum(q string) int {
	n, _ := strconv.Atoi(q[1:])
	return n
}

// ValidateObservation checks an observation against the strict v1 schema.
// Labels, descriptions and sitelinks may only use the accepted languages
// (minimisation, 02 §4); In must be sorted by number, unique and capped.
func ValidateObservation(o Observation, langs []string) error {
	bad := errors.New("invalid observation")
	r := v1()
	if !validLangs(langs) || !ValidQID(o.QID) || !revRe.MatchString(o.Rev) || o.Day < 0 || o.InDegree < 0 || o.InDegree > maxInDegree {
		return bad
	}
	texts := func(m map[string]string, suffix string, limit int) bool {
		for k, v := range m {
			if len(k) <= len(suffix) || k[len(k)-len(suffix):] != suffix || !slices.Contains(langs, k[:len(k)-len(suffix)]) ||
				v == "" || len(v) > limit || !utf8.ValidString(v) {
				return false
			}
		}
		return true
	}
	if !texts(o.Label, "", maxText) || !texts(o.Desc, "", maxText) || !texts(o.Sitelinks, "wiki", maxTitle) {
		return bad
	}
	if len(o.Classes) > maxClasses || len(o.Edges) > maxEdges || len(o.In) > r.EntrantsMax || len(o.In) > o.InDegree ||
		o.Wikis < 0 || o.Wikis > maxWikis || (!o.Expanded && (o.In != nil || o.InDegree != 0)) {
		return bad
	}
	for _, c := range o.Classes {
		if !ValidQID(c) {
			return bad
		}
	}
	for _, e := range o.Edges {
		if !ValidPID(e.P) || !ValidQID(e.Q) {
			return bad
		}
	}
	for i, q := range o.In {
		if !ValidQID(q) || q == o.QID || (i > 0 && qnum(o.In[i-1]) >= qnum(q)) {
			return bad
		}
	}
	return nil
}

// ParseObservation decodes one observation strictly and validates it.
func ParseObservation(raw []byte, langs []string) (Observation, error) {
	var o Observation
	if len(raw) > MaxObservationBytes {
		return o, errors.New("observation too large")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&o) != nil || d.Decode(new(any)) != io.EOF {
		return Observation{}, errors.New("observation is not strict JSON")
	}
	if err := ValidateObservation(o, langs); err != nil {
		return Observation{}, err
	}
	return o, nil
}

// EncodeObservation returns the canonical JSON of an observation: the bytes a
// store keeps and ObsHash hashes.
func EncodeObservation(o Observation) ([]byte, error) { return json.Marshal(o) }

// ObsHash is the content address of an observation: SHA-256 of its canonical
// JSON (struct field order, sorted map keys).
func ObsHash(o Observation) string {
	raw, err := EncodeObservation(o)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}
