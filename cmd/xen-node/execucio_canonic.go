//go:build !js

package main

// JSON canònic: claus ordenades, sense espais, números tal com arriben.
// El SHA-256 de la càrrega aprovada es calcula sempre sobre aquests bytes.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
)

func jsonCanonic(raw []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("json extra")
	}
	var buf bytes.Buffer
	if err := escriuCanonic(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func escriuCanonic(buf *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if x {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case json.Number:
		buf.WriteString(x.String())
	case string:
		b, err := json.Marshal(x)
		if err != nil {
			return err
		}
		buf.Write(b)
	case []any:
		buf.WriteByte('[')
		for i, el := range x {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := escriuCanonic(buf, el); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case map[string]any:
		buf.WriteByte('{')
		for i, k := range slices.Sorted(maps.Keys(x)) {
			if i > 0 {
				buf.WriteByte(',')
			}
			kb, err := json.Marshal(k)
			if err != nil {
				return err
			}
			buf.Write(kb)
			buf.WriteByte(':')
			if err := escriuCanonic(buf, x[k]); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	default:
		return fmt.Errorf("tipus json no suportat")
	}
	return nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func recullStringsJSON(v any, dst *[]string) {
	switch x := v.(type) {
	case string:
		*dst = append(*dst, x)
	case []any:
		for _, el := range x {
			recullStringsJSON(el, dst)
		}
	case map[string]any:
		for k, el := range x {
			*dst = append(*dst, k)
			recullStringsJSON(el, dst)
		}
	}
}

func jsonTeSecret(raw []byte) bool {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return true
	}
	var ss []string
	recullStringsJSON(v, &ss)
	return teSecret(ss...)
}
