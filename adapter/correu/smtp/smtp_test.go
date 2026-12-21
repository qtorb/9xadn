package smtp

import (
	"strings"
	"testing"

	"github.com/qtorb/9xadn/identitat"
)

func TestRedacta(t *testing.T) {
	tok := "AbC-dEf_123"
	for _, p := range []string{"avis_contrasenya", "avis_2fa", "avis_codi", "avis_bloqueig", "avis_segon_factor", "restabliment", "recuperacio_avis", "recuperacio_final", "recuperacio_aturada", "recuperacio_limit", "recuperacio_alliberada", "fre_global", "avis_servei"} {
		a, c, err := Redacta(identitat.Missatge{Plantilla: p, Vars: map[string]string{"testimoni": tok, "atura": tok, "confirma": tok, "dia": "1", "dies": "7", "fi": "1799366400", "servei": "xen-motor.service"}}, "https://app.example.org")
		if err != nil || a == "" || c == "" || strings.Contains(a, tok) {
			t.Errorf("%s: %q %v", p, a, err)
		}
		if strings.Contains(c, tok) && !strings.Contains(c, "https://app.example.org/#") {
			t.Errorf("%s: el testimoni no va al fragment", p)
		}
	}
	if _, _, err := Redacta(identitat.Missatge{Plantilla: "cap"}, ""); err == nil {
		t.Error("plantilla desconeguda")
	}
}

func TestMissatge(t *testing.T) {
	c := Nou(Config{De: "xen@example.org", Origen: "https://app.example.org"})
	for _, a := range []string{"a@example.org\r\nBcc: b@example.org", "a@example.org>, b@example.org", ""} {
		if _, err := c.Missatge(identitat.Missatge{Plantilla: "avis_2fa", A: a}); err == nil {
			t.Errorf("adreça %q acceptada", a)
		}
	}
	m, err := c.Missatge(identitat.Missatge{Plantilla: "restabliment", A: "a@example.org", Vars: map[string]string{"testimoni": "T0k"}})
	if err != nil {
		t.Fatal(err)
	}
	s := string(m)
	if !strings.Contains(s, "To: a@example.org\r\n") || !strings.Contains(s, "Subject: Restabliment de la contrasenya\r\n") || !strings.Contains(s, "#restabliment=3DT0k") {
		t.Fatalf("%s", s)
	}
}
