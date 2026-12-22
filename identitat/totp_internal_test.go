package identitat

import "testing"

// TestRFC6238 checks the SHA-1 vectors of RFC 6238 appendix B (8 digits)
// and their last 6 digits, which are what the service accepts.
func TestRFC6238(t *testing.T) {
	secret := []byte("12345678901234567890")
	for _, v := range []struct {
		t    int64
		codi string
	}{
		{59, "94287082"}, {1111111109, "07081804"}, {1111111111, "14050471"},
		{1234567890, "89005924"}, {2000000000, "69279037"}, {20000000000, "65353130"},
	} {
		if got := codiTOTP(secret, v.t/30, 8); got != v.codi {
			t.Errorf("T=%d: %s, volia %s", v.t, got, v.codi)
		}
		if got := codiTOTP(secret, v.t/30, 6); got != v.codi[2:] {
			t.Errorf("T=%d (6): %s, volia %s", v.t, got, v.codi[2:])
		}
	}
}

func TestComprovaTOTP(t *testing.T) {
	secret := []byte("12345678901234567890")
	ara := int64(1111111111)
	pas := ara / 30
	for _, c := range []struct {
		desc   string
		codi   string
		darrer int64
		ok     bool
		pas    int64
	}{
		{"pas actual", codiTOTP(secret, pas, 6), 0, true, pas},
		{"un pas abans", codiTOTP(secret, pas-1, 6), 0, true, pas - 1},
		{"un pas després", codiTOTP(secret, pas+1, 6), 0, true, pas + 1},
		{"dos passos abans", codiTOTP(secret, pas-2, 6), 0, false, 0},
		{"dos passos després", codiTOTP(secret, pas+2, 6), 0, false, 0},
		{"ja fet servir", codiTOTP(secret, pas, 6), pas, false, 0},
		{"anterior a un de fet servir", codiTOTP(secret, pas-1, 6), pas, false, 0},
		{"lletres", "12a456", 0, false, 0},
		{"curt", "12345", 0, false, 0},
		{"llarg", "1234567", 0, false, 0},
		{"xifres unicode", "١٢٣٤٥٦", 0, false, 0},
	} {
		p, ok := comprovaTOTP(secret, c.codi, ara, c.darrer)
		if ok != c.ok || p != c.pas {
			t.Errorf("%s: (%d, %v), volia (%d, %v)", c.desc, p, ok, c.pas, c.ok)
		}
	}
}

func TestDiesAvis(t *testing.T) {
	for w, want := range map[int][]int{7: {0, 1, 3, 5, 6, 7}, 14: {0, 1, 3, 5, 7, 9, 11, 13, 14}} {
		got := DiesAvis(w)
		if len(got) != len(want) {
			t.Fatalf("%d: %v, volia %v", w, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%d: %v, volia %v", w, got, want)
			}
		}
	}
}

func TestEscapa(t *testing.T) {
	if got := escapa("a.b+c@d.cat"); got != "a.b%2Bc%40d.cat" {
		t.Fatal(got)
	}
}
