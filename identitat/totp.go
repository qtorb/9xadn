package identitat

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"strconv"
	"strings"
)

// TOTP after RFC 6238 with HMAC-SHA-1, 30-second steps, 6 digits and one
// step of tolerance each way (doc 20 §1.1).
const (
	totpPas    = 30
	totpXifres = 6
	totpBytes  = 20
)

// codiTOTP gives the code of step pas with the given number of digits.
func codiTOTP(secret []byte, pas int64, xifres int) string {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(pas))
	m := hmac.New(sha1.New, secret)
	m.Write(b[:])
	s := m.Sum(nil)
	o := s[len(s)-1] & 0x0f
	v := binary.BigEndian.Uint32(s[o:o+4]) & 0x7fffffff
	mod := uint32(1)
	for range xifres {
		mod *= 10
	}
	c := strconv.FormatUint(uint64(v%mod), 10)
	return strings.Repeat("0", xifres-len(c)) + c
}

// comprovaTOTP returns the step a code belongs to, if it is one of the three
// accepted at time ara and later than darrer, the last step used.
func comprovaTOTP(secret []byte, codi string, ara, darrer int64) (int64, bool) {
	if !esXifres(codi, totpXifres) {
		return 0, false
	}
	trobat, pas := 0, int64(0)
	for d := int64(-1); d <= 1; d++ {
		p := ara/totpPas + d
		ok := subtle.ConstantTimeCompare([]byte(codiTOTP(secret, p, totpXifres)), []byte(codi))
		if ok == 1 && p > darrer && trobat == 0 {
			trobat, pas = 1, p
		}
	}
	return pas, trobat == 1
}

func esXifres(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// URI is the otpauth address an authenticator app reads from the QR.
func URI(correu string, secret []byte) string {
	return "otpauth://totp/9xadn:" + escapa(correu) + "?secret=" + b32.EncodeToString(secret) +
		"&issuer=9xadn&algorithm=SHA1&digits=6&period=30"
}

// escapa percent-encodes every byte outside the unreserved set of RFC 3986.
func escapa(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("-._~", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteString("%" + strings.ToUpper(strconv.FormatUint(uint64(c)|0x100, 16)[1:]))
	}
	return b.String()
}
