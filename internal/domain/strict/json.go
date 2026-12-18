package strict

import (
	"bytes"
	"encoding/json"
	"errors"
	"unicode/utf8"
)

// Reject duplicate keys, aliases, nulls and trailing documents before binding.
func Decode(b []byte, dst any) error {
	bad := errors.New("invalid JSON contract")
	if !utf8.Valid(b) || !json.Valid(b) {
		return bad
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var walk func(int) error
	walk = func(depth int) error {
		if depth > 16 {
			return bad
		}
		t, e := d.Token()
		if e != nil || t == nil {
			return bad
		}
		if t != json.Delim('{') && t != json.Delim('[') {
			return nil
		}
		seen := map[string]bool{}
		for d.More() {
			if t == json.Delim('{') {
				k, e := d.Token()
				key, ok := k.(string)
				if e != nil || !ok || seen[key] {
					return bad
				}
				for _, r := range key {
					if !(r >= 'a' && r <= 'z' || r == '_' || r >= '0' && r <= '9') {
						return bad
					}
				}
				seen[key] = true
			}
			if e := walk(depth + 1); e != nil {
				return e
			}
		}
		_, e = d.Token()
		return e
	}
	if e := walk(0); e != nil {
		return e
	}
	d = json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(dst)
}
