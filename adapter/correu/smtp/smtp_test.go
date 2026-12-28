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

// The mails of the public sign-up (B3 of doc 33): the text of delivery 15
// of Marca in its three languages, the code in the body and never in the
// subject, and no link at all (no mail link does anything with a GET, and
// these two need none).
func TestRedactaAlta(t *testing.T) {
	for l, vol := range map[string][2]string{
		"ca": {"482915 és el teu codi.", "Ja tens un compte a 9xADN."},
		"es": {"482915 es tu código.", "Ya tienes una cuenta en 9xADN."},
		"en": {"482915 is your code.", "You already have a 9xADN account."},
		"":   {"482915 és el teu codi.", "Ja tens un compte a 9xADN."},
		"xx": {"482915 és el teu codi.", "Ja tens un compte a 9xADN."},
	} {
		for i, p := range []string{"alta_codi", "alta_ja_hi_ha"} {
			a, c, err := Redacta(identitat.Missatge{Plantilla: p, Vars: map[string]string{"codi": "482915", "l": l}}, "https://app.example.org")
			if err != nil || !strings.HasPrefix(c, vol[i]) || strings.Contains(a, "482915") || strings.Contains(c, "http") {
				t.Errorf("%s (%q): %q / %q %v", p, l, a, c, err)
			}
			if p == "alta_ja_hi_ha" && strings.Contains(c, "482915") {
				t.Errorf("%s (%q) carries a code", p, l)
			}
		}
	}
	a, c, err := Redacta(identitat.Missatge{Plantilla: "avis_altes", Vars: map[string]string{"correus": "60", "ips": "31", "xarxes": "7"}}, "")
	if err != nil || a == "" || !strings.Contains(c, "60 correus") || !strings.Contains(c, "31 adreces IP de 7 xarxes") {
		t.Errorf("avis_altes: %q / %q %v", a, c, err)
	}
	a, c, err = Redacta(identitat.Missatge{Plantilla: "avis_places", Vars: map[string]string{"ocupades": "25", "places": "50"}}, "")
	if err != nil || a != "Places ocupades: 25 de 50" || !strings.Contains(c, "25 places ocupades de 50") {
		t.Errorf("avis_places: %q / %q %v", a, c, err)
	}
}

// The mails of an account without an authenticator app (docs/builder/53): the
// code in the body and never in the subject, with no link; the link of a new
// password in the fragment; and each says what to do if it was not you.
func TestRedactaSenseApp(t *testing.T) {
	for _, p := range []string{"codi_entrada", "codi_totp"} {
		a, c, err := Redacta(identitat.Missatge{Plantilla: p, Vars: map[string]string{"codi": "482915"}}, "https://app.example.org")
		if err != nil || !strings.HasPrefix(c, "482915 és el teu codi.") || strings.Contains(a, "482915") || strings.Contains(c, "http") || !strings.Contains(c, "10 minuts") || !strings.Contains(c, "No et demanarem mai aquest codi") || !strings.Contains(c, "Si no ") {
			t.Errorf("%s: %q / %q %v", p, a, c, err)
		}
	}
	a, c, err := Redacta(identitat.Missatge{Plantilla: "restabliment_correu", Vars: map[string]string{"testimoni": "T0k"}}, "https://app.example.org")
	if err != nil || strings.Contains(a, "T0k") || !strings.Contains(c, "https://app.example.org/#contrasenya=T0k\n") || !strings.Contains(c, "Si no ho has demanat tu") {
		t.Errorf("restabliment_correu: %q / %q %v", a, c, err)
	}
	if a, c, err = Redacta(identitat.Missatge{Plantilla: "avis_codis", Vars: map[string]string{"codis": "60"}}, ""); err != nil || a == "" || !strings.Contains(c, "60 codis") {
		t.Errorf("avis_codis: %q / %q %v", a, c, err)
	}
}

// The mails of B6 and S17: the dates come from the server, only the first
// one has a link, and none says anything of the organism.
func TestRedactaEsborrat(t *testing.T) {
	const tok = "AbC-dEf_123"
	v := map[string]string{"testimoni": tok, "fi": "1801008000", "copies": "1802995200", "quan": "1801008000"}
	for p, vol := range map[string][]string{
		"esborrat_demanat":     {"El 27/01/2027 l'esborrarem", "https://app.example.org/#esborrat=" + tok},
		"esborrat_aturat":      {"està en pausa"},
		"esborrat_reprogramat": {"recuperar una còpia", "ho farem el 27/01/2027", "https://app.example.org/#esborrat=" + tok},
		"esborrat_fet":         {"com a molt tard el 19/02/2027", "90 dies"},
		"avis_esborrat":        {"s'ha demanat esborrar-lo", "xen-correu.service"},
		"avis_exportacio":      {"El 27/01/2027 00:00 UTC", "canvia la contrasenya"},
	} {
		a, c, err := Redacta(identitat.Missatge{Plantilla: p, Vars: v}, "https://app.example.org")
		if err != nil || a == "" || strings.Contains(a, tok) {
			t.Errorf("%s: %q %v", p, a, err)
		}
		for _, s := range vol {
			if !strings.Contains(c, s) {
				t.Errorf("%s: no %q in %q", p, s, c)
			}
		}
		if p != "esborrat_demanat" && p != "esborrat_reprogramat" && strings.Contains(c, "http") {
			t.Errorf("%s has a link", p)
		}
	}
}
