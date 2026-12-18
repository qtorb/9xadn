package ids

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
)

var pattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

func New() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func Validate(id string) error {
	if !pattern.MatchString(id) {
		return fmt.Errorf("id must be 32 lowercase hex chars, got %q", id)
	}
	return nil
}
