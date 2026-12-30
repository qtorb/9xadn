package perimetre_test

import (
	"strings"
	"testing"

	"github.com/qtorb/9xadn/perimetre"
)

// Les cadenes es construeixen per concatenació perquè l'escàner de secrets
// de GitHub no les prengui per credencials reals.

func ghpSintetic() string { return "ghp_" + strings.Repeat("A1b2", 9) }        // 36
func ghoSintetic() string { return "gho_" + strings.Repeat("C3d4", 9) }        // 36
func patSintetic() string { return "github_pat_" + strings.Repeat("E5f6", 8) } // 32
func skSintetic() string  { return "sk-" + strings.Repeat("G7h8", 8) }         // 32
func skProjSintetic() string {
	return "sk-" + "proj-" + strings.Repeat("I9j0", 6)
}
func xaiSintetic() string  { return "xai-" + strings.Repeat("K1l2", 8) }  // 32
func xoxbSintetic() string { return "xoxb-" + strings.Repeat("3456", 4) } // 16
func aizaSintetic() string { return "AIza" + strings.Repeat("M7n8", 9) }  // 36
func glpatSintetic() string {
	return "glpat-" + strings.Repeat("P9q0", 5)
}
func npmSintetic() string { return "npm_" + strings.Repeat("R1s2", 9) } // 36
func akiaSintetic() string {
	return "AKIA" + strings.Repeat("T3U4", 4)
}
func asiaSintetic() string {
	return "ASIA" + strings.Repeat("V5W6", 4)
}
func bearerSintetic() string {
	return "Bearer " + "eyJ" + strings.Repeat("aB1", 8)
}
func basicSintetic() string {
	return "Basic " + strings.Repeat("QWxh", 4)
}
func pemSintetic() string {
	return "-----" + "BEGIN " + "PRIVATE KEY-----"
}
func urlSintetica() string {
	return "https://" + "usuari:clau" + "@" + "exemple.test/cami"
}

func TestConteSecretPositiusSintetics(t *testing.T) {
	casos := []string{
		ghpSintetic(),
		ghoSintetic(),
		"ghu_" + strings.Repeat("A1b2", 9),
		"ghs_" + strings.Repeat("A1b2", 9),
		"ghr_" + strings.Repeat("A1b2", 9),
		patSintetic(),
		skSintetic(),
		skProjSintetic(),
		xaiSintetic(),
		xoxbSintetic(),
		"xoxp-" + strings.Repeat("7788", 4),
		"xoxa-" + strings.Repeat("9900", 4),
		aizaSintetic(),
		glpatSintetic(),
		npmSintetic(),
		akiaSintetic(),
		asiaSintetic(),
		bearerSintetic(),
		basicSintetic(),
		pemSintetic(),
		urlSintetica(),
		"nota amb " + ghpSintetic() + " al mig",
		`{"token":"` + skSintetic() + `"}`,
		"api_key=" + xaiSintetic(),
		"Authorization: " + bearerSintetic(),
		"linia1\n" + akiaSintetic() + "\nlinia3",
		"abans " + urlSintetica() + " despres",
		"primer https://exemple.test/net i despres " + urlSintetica(),
	}
	for _, s := range casos {
		if !perimetre.ConteSecret(s) {
			t.Errorf("havia de detectar un secret sintètic: %q", s)
		}
		frag, ok := perimetre.TrobaSecret(s)
		if !ok || frag == "" {
			t.Errorf("TrobaSecret sense fragment: %q", s)
		}
	}
}

func TestConteSecretNegatiusLlenguaNormal(t *testing.T) {
	casos := []string{
		"masia",
		"Asia",
		"asia",
		"fantasia",
		"demasiado",
		"La masia de l'Asia és una fantasia.",
		"Eso es demasiado para Asia.",
		"desk-top",
		"task-list",
		"risk-based",
		"el desk-top i el risk-based review",
		"basic plan",
		"Basic plan for the team",
		"bearer of news",
		"the bearer of this letter",
		"npm_install",
		"npm_config",
		"Aizawa",
		"akia-example",
		"asia pacific",
		"tokenizar el texto",
		"el secretari ha confirmat",
		"password policy of the house",
		"https://exemple.test/cami",
		"https://exemple.test/usuari@equip",
		"sk-",
		"ghp_curt",
		"AKIA" + "CURT",
		"ASIA" + "CURT",
		strings.ToLower(akiaSintetic()),
		strings.ToLower(asiaSintetic()),
	}
	for _, s := range casos {
		if perimetre.ConteSecret(s) {
			frag, _ := perimetre.TrobaSecret(s)
			t.Errorf("fals positiu: %q fragment=%q", s, frag)
		}
	}
}

func TestTrobaSecretContextos(t *testing.T) {
	secret := ghpSintetic()
	textos := []string{
		secret,
		"prefix " + secret,
		"clau=" + secret,
		"clau:" + secret,
		`"` + secret + `"`,
		"{\n  \"valor\": \"" + secret + "\"\n}",
		"linia\n" + secret + "\nfi",
	}
	for _, s := range textos {
		frag, ok := perimetre.TrobaSecret(s)
		if !ok {
			t.Errorf("no detectat en context: %q", s)
			continue
		}
		if !strings.Contains(s, frag) {
			t.Errorf("fragment %q no és al text %q", frag, s)
		}
		if !strings.Contains(frag, "ghp_") {
			t.Errorf("fragment inesperat %q per %q", frag, s)
		}
	}
}

func TestConteSecretURLSegonaOcurrencia(t *testing.T) {
	s := "vegeu https://exemple.test/net i després " + urlSintetica()
	if !perimetre.ConteSecret(s) {
		t.Fatal("havia de detectar la URL amb credencials després d'una URL neta")
	}
}
