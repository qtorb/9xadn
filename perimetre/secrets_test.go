package perimetre_test

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/qtorb/9xadn/perimetre"
)

// Les cadenes es construeixen per concatenació perquè l'escàner de secrets
// de GitHub no les prengui per credencials reals.

func ghpSintetic() string { return "ghp_" + strings.Repeat("A1b2", 9) } // 36
func ghoSintetic() string { return "gho_" + strings.Repeat("C3d4", 9) }
func ghuSintetic() string { return "ghu_" + strings.Repeat("A1b2", 9) }
func ghsSintetic() string { return "ghs_" + strings.Repeat("A1b2", 9) }
func ghrSintetic() string { return "ghr_" + strings.Repeat("A1b2", 9) }
func patSintetic() string {
	// github_pat_ (11) + 22 + '_' + 59 = 93
	return "github_pat_" + strings.Repeat("E5f6", 5) + "E5" + "_" + strings.Repeat("G7h8", 14) + "G7h"
}
func skSintetic() string { return "sk-" + strings.Repeat("G7h8", 8) }
func skProjSintetic() string {
	// ~164: sk- + proj- + cos
	return "sk-" + "proj-" + strings.Repeat("I9j0KlMn", 19) + "I9j0Kl"
}
func skAntSintetic() string {
	// ~108: sk-ant- + cos
	return "sk-" + "ant-" + "api03-" + strings.Repeat("P9q0Rs", 15) + "P9q0R"
}
func xaiSintetic() string  { return "xai-" + strings.Repeat("K1l2MnOp", 10) } // 84
func xoxbSintetic() string { return "xoxb-" + strings.Repeat("3456", 4) }
func xoxpSintetic() string { return "xoxp-" + strings.Repeat("7788", 4) }
func xoxaSintetic() string { return "xoxa-" + strings.Repeat("9900", 4) }
func aizaSintetic() string { return "AIza" + strings.Repeat("M7n8", 9) }
func glpatSintetic() string {
	return "glpat-" + strings.Repeat("P9q0", 5)
}
func npmSintetic() string { return "npm_" + strings.Repeat("R1s2", 9) }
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

func clausSintetiques() []string {
	return []string{
		ghpSintetic(), ghoSintetic(), ghuSintetic(), ghsSintetic(), ghrSintetic(),
		patSintetic(),
		skSintetic(), skProjSintetic(), skAntSintetic(),
		xaiSintetic(),
		xoxbSintetic(), xoxpSintetic(), xoxaSintetic(),
		aizaSintetic(), glpatSintetic(), npmSintetic(),
		akiaSintetic(), asiaSintetic(),
		bearerSintetic(), basicSintetic(),
		pemSintetic(),
		urlSintetica(),
	}
}

func TestConteSecretPositiusSintetics(t *testing.T) {
	for _, s := range clausSintetiques() {
		if !perimetre.ConteSecret(s) {
			t.Errorf("havia de detectar un secret sintètic: %q", s)
		}
		frag, ok := perimetre.TrobaSecret(s)
		if !ok || frag == "" {
			t.Errorf("TrobaSecret sense fragment: %q", s)
		}
	}
	if n := len(patSintetic()); n != 93 {
		t.Errorf("github_pat sintètic: llargada %d, volíem 93", n)
	}
	if n := len(skProjSintetic()); n < 160 || n > 168 {
		t.Errorf("sk-proj sintètic: llargada %d, volíem ~164", n)
	}
	if n := len(skAntSintetic()); n < 104 || n > 112 {
		t.Errorf("sk-ant sintètic: llargada %d, volíem ~108", n)
	}
	if n := len(xaiSintetic()); n != 84 {
		t.Errorf("xai sintètic: llargada %d, volíem 84", n)
	}
}

func TestConteSecretContextosTotsElsFormats(t *testing.T) {
	prefixos := []string{"", "=", ":", `"`, "x", "é", "9", "_", "clau", `{"k":"line\n`}
	sufixos := []string{"", ",", `"`, "_", "."}
	for _, clau := range clausSintetiques() {
		for _, pre := range prefixos {
			for _, suf := range sufixos {
				s := pre + clau + suf
				if !perimetre.ConteSecret(s) {
					t.Errorf("no detectat: prefix=%q sufix=%q clau=%q", pre, suf, retallaTest(clau))
				}
			}
		}
	}
}

func TestConteSecretNegatiusLlenguaNormal(t *testing.T) {
	casos := []string{
		"masia",
		"La masia de l'exemple",
		"Asia",
		"asia",
		"asiatic",
		"Eurasia",
		"fantasia",
		"demasiado",
		"gimnasia",
		"La masia de l'Asia és una fantasia.",
		"Eso es demasiado para Asia.",
		"desk-top",
		"task-list",
		"risk-based",
		"el desk-top i el risk-based review",
		"task-list-for-the-new-project-2026",
		"risk-based-approach-to-planning",
		"task-management-for-small-teams-2027",
		"disk-usage-report-for-the-shared-volume-2027",
		"KEY_task-list-for-the-new-project-2026",
		"sk-prova",
		"basic plan",
		"Basic plan for the team",
		"basic understanding",
		"basic requirements",
		"Basic configuration",
		"basic infrastructure",
		"Basic\nRequirements",
		"the bearer responsibilities",
		"basic understanding.",
		"Basic configuration.",
		"Basic Requirements",
		"Bearer Responsibilities",
		"the bearer responsibilities.",
		"bearer of news",
		"the bearer of this letter",
		"npm_install",
		"npm_config",
		"Aizawa",
		"la clau aiza no és una clau de Google",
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
		"akia" + "abcdefghijklmnop",
		"asia" + "abcdefghijklmnop",
		"El projecte de la masia vol un calendari compartit. L'Asia porta les visites i la fantasia queda fora. El secretari apunta les dates i ningú no hi posa cap clau.",
		"El proyecto de la masía es demasiado grande para improvisar. En Asia hay otra finca y la fantasía no ayuda. El secretario anota las visitas y no se guarda ninguna clave.",
		"The masia project needs a shared calendar. Asia is a place name here, not a key, and the fantasy stays out of the notes. The secretary writes the visits; nobody stores a password.",
	}
	for _, s := range casos {
		if perimetre.ConteSecret(s) {
			frag, _ := perimetre.TrobaSecret(s)
			t.Errorf("fals positiu: %q fragment=%q", s, frag)
		}
	}
}

func TestConteSecretBearerSeparadors(t *testing.T) {
	tok := "eyJ" + strings.Repeat("aB1", 8)
	for _, s := range []string{
		"Bearer " + tok,
		"Bearer\t" + tok,
		"Bearer\n" + tok,
		"Bearer\r\n" + tok,
		"xBearer " + tok,
		"Authorization: Bearer\n" + tok,
	} {
		if !perimetre.ConteSecret(s) {
			t.Errorf("Bearer no detectat: %q", s)
		}
	}
	b64 := strings.Repeat("QWxh", 4)
	for _, s := range []string{"Basic " + b64, "Basic\t" + b64, "Basic\n" + b64, "xBasic " + b64} {
		if !perimetre.ConteSecret(s) {
			t.Errorf("Basic no detectat: %q", s)
		}
	}
}

func TestConteSecretBasicBearerParaulaPlana(t *testing.T) {
	mixed := strings.Repeat("QWxh", 4)            // Base64 amb caixa mixta, sense dígit
	ambDigit := strings.Repeat("QWxh", 3) + "Q1x" // 15, caixa mixta i dígit
	jwt := "eyJ" + strings.Repeat("aB1", 8)
	llarg := strings.Repeat("ab", 13) // 26 lletres minúscules
	for _, s := range []string{
		"Basic " + mixed,
		"Basic " + ambDigit,
		"Bearer " + jwt,
		"Bearer " + llarg,
		"Basic " + llarg,
		"Authorization: Basic " + "abcdefghijkl",
		"Authorization: Basic " + "Understanding",
		"authorization=Bearer " + "responsibilities",
		`"Authorization": "Basic ` + "abcdefghijkl" + `"`,
		"Basic " + "underStanding1",
		"Bearer " + "abc.def.ghi.jklmn",
	} {
		if !perimetre.ConteSecret(s) {
			t.Errorf("havia de bloquejar: %q", s)
		}
	}
}

func TestConteSecretSKEnganxatNomesSiAleatori(t *testing.T) {
	aleatori := "sk-" + strings.Repeat("A1b2", 6) // 24, dígit i caixa mixta
	if !perimetre.ConteSecret("KEY_" + aleatori) {
		t.Fatal("sk- enganxat amb cos aleatori havia de bloquejar")
	}
	if perimetre.ConteSecret("KEY_task-list-for-the-new-project-2026") {
		t.Fatal("un slug kebab-case no és una clau")
	}
	if !perimetre.ConteSecret("nota " + "sk-" + "proj-" + strings.Repeat("ab", 8)) {
		t.Fatal("sk- amb límit de paraula i 16+ havia de bloquejar")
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
		`{"k":"line\n` + secret + `"}`,
		"x_" + secret,
		"é" + secret,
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

func TestConteSecretRevisioAWSAuthorizationISK(t *testing.T) {
	akia := akiaSintetic()
	for _, s := range []string{akia + "Q", akia + "7", "clau" + akia, strings.ToLower(akia), "AkIa" + "t3u4t3u4t3u4t3u4"} {
		if !perimetre.ConteSecret(s) {
			t.Errorf("AWS no detectat: %q", s)
		}
	}
	lletres := "abcdefghijkl"
	for _, s := range []string{
		"Authorization:\nBasic " + lletres,
		"Authorization:\r\nBearer " + "responsibilities",
		`{"h":"Authorization:\nBasic ` + lletres + `"}`,
		"GHP_" + strings.Repeat("A1b2", 9),
		"SK-" + strings.Repeat("G7H8", 8),
		"NPM_" + strings.Repeat("R1S2", 9),
	} {
		if !perimetre.ConteSecret(s) {
			t.Errorf("havia de detectar: %q", s)
		}
	}
	mixta := "sk-" + strings.Repeat("AbCd", 8) // 32, sense dígit, caixa mixta
	if !perimetre.ConteSecret("x" + mixta) {
		t.Fatal("sk- enganxat, llarg i amb caixa mixta, havia de bloquejar")
	}
}

func FuzzConteSecretClauEnganxada(f *testing.F) {
	f.Add(0, 0, 0)
	f.Add(3, 2, 1)
	f.Fuzz(func(t *testing.T, idx, glue, casing int) {
		claus := clausSintetiques()
		if idx < 0 {
			idx = -idx
		}
		clau := claus[idx%len(claus)]
		switch casing % 3 {
		case 1:
			clau = strings.ToUpper(clau)
		case 2:
			clau = strings.ToLower(clau)
		}
		prefixos := []string{"x", "9", "é", "_", `\` + "n"}
		if glue < 0 {
			glue = -glue
		}
		s := prefixos[glue%len(prefixos)] + clau
		if !perimetre.ConteSecret(s) {
			if excepcioBasicBearer(clau) {
				return
			}
			t.Fatalf("clau enganxada no detectada: %q", s)
		}
	})
}

func excepcioBasicBearer(clau string) bool {
	low := strings.ToLower(clau)
	var tok string
	switch {
	case strings.HasPrefix(low, "bearer"):
		tok = strings.TrimLeft(clau[len("bearer"):], " \t\n\r")
	case strings.HasPrefix(low, "basic"):
		tok = strings.TrimLeft(clau[len("basic"):], " \t\n\r")
	default:
		return false
	}
	return paraulaPlanaTest(tok)
}

func paraulaPlanaTest(tok string) bool {
	if tok == "" {
		return false
	}
	if tok[len(tok)-1] == '.' {
		tok = tok[:len(tok)-1]
	}
	if tok == "" || len(tok) > 24 {
		return false
	}
	for i := 0; i < len(tok); i++ {
		c := tok[i]
		if c >= 'a' && c <= 'z' {
			continue
		}
		if i == 0 && c >= 'A' && c <= 'Z' {
			continue
		}
		return false
	}
	return true
}

func TestConteSecretURLSegonaOcurrencia(t *testing.T) {
	s := "vegeu https://exemple.test/net i després " + urlSintetica()
	if !perimetre.ConteSecret(s) {
		t.Fatal("havia de detectar la URL amb credencials després d'una URL neta")
	}
}

func TestConteSecretDiferencialIncrustat(t *testing.T) {
	r := rand.New(rand.NewSource(333))
	alfabet := []byte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 .,;:!?-_")
	for n := 0; n < 200; n++ {
		clau := clausSintetiques()[n%len(clausSintetiques())]
		esq := textAleatori(r, alfabet, r.Intn(40))
		dre := textAleatori(r, alfabet, r.Intn(40))
		// Espais al voltant: una clau AWS de 16 no pot créixer amb el text veí.
		s := esq + " " + clau + " " + dre
		if !perimetre.ConteSecret(s) {
			t.Fatalf("clau incrustada no detectada: %q", s)
		}
	}
}

func FuzzConteSecretClauIncrustada(f *testing.F) {
	f.Add("hola mon", 0, 3)
	f.Add("text amb espais i signes!", 5, 10)
	f.Fuzz(func(t *testing.T, text string, idx, cut int) {
		if !utf8.ValidString(text) {
			return
		}
		claus := clausSintetiques()
		if idx < 0 {
			idx = -idx
		}
		clau := claus[idx%len(claus)]
		if cut < 0 {
			cut = -cut
		}
		runes := []rune(text)
		if len(runes) == 0 {
			if !perimetre.ConteSecret(clau) {
				t.Fatalf("clau sola no detectada")
			}
			return
		}
		cut = cut % (len(runes) + 1)
		s := string(runes[:cut]) + " " + clau + " " + string(runes[cut:])
		if !perimetre.ConteSecret(s) {
			t.Fatalf("clau incrustada no detectada")
		}
	})
}

func textAleatori(r *rand.Rand, alfabet []byte, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alfabet[r.Intn(len(alfabet))]
	}
	return string(b)
}

func retallaTest(s string) string {
	if len(s) <= 24 {
		return s
	}
	return s[:24]
}
