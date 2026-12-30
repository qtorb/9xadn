package perimetre

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// ConteSecret comprova de manera determinista i sense expressions regulars
// (zero risc de backtracking) si un text sembla contenir una clau o token.
//
// Cada prefix exigeix un límit de paraula al davant i una forma creïble de
// credencial (longitud i alfabet), documentada a cada regla. Davant el dubte
// es bloqueja. AKIA i ASIA només es reconeixen en majúscules, tal com les
// emet AWS.
func ConteSecret(s string) bool {
	_, ok := TrobaSecret(s)
	return ok
}

// TrobaSecret retorna el primer fragment que sembla una credencial.
// El fragment només s'ha de mostrar al panell local; no s'ha d'escriure a
// registres, telemetria, auditoria ni respostes MCP.
func TrobaSecret(s string) (string, bool) {
	if s == "" {
		return "", false
	}
	if frag, ok := trobaURLAmbCredencials(s); ok {
		return frag, true
	}
	for i := 0; i < len(s); {
		if frag, ok := trobaSecretA(s, i); ok {
			return retallaFragment(frag), true
		}
		_, n := utf8.DecodeRuneInString(s[i:])
		if n < 1 {
			n = 1
		}
		i += n
	}
	return "", false
}

const maxFragmentSecret = 96

func retallaFragment(s string) string {
	if len(s) <= maxFragmentSecret {
		return s
	}
	n := maxFragmentSecret
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func trobaSecretA(s string, i int) (string, bool) {
	if !limitParaulaAbans(s, i) {
		return "", false
	}
	// AWS: només majúscules, límit de paraula i exactament 16 A-Z0-9.
	if frag, ok := credencialExacta(s, i, "AKIA", 16, esAZ09Maj); ok {
		return frag, true
	}
	if frag, ok := credencialExacta(s, i, "ASIA", 16, esAZ09Maj); ok {
		return frag, true
	}
	// GitHub clàssic: prefix en minúscules + 36 [A-Za-z0-9]. Es bloqueja
	// des de 16 per atrapar un enganxat truncat. El cos sintètic dels tests
	// pot dur '_'; l'alfabet el permet per no deixar passar un fragment llarg.
	for _, p := range []string{"ghp_", "gho_", "ghu_", "ghs_", "ghr_"} {
		if frag, ok := credencialMin(s, i, p, false, 16, 64, esAlnumGuioBaix); ok {
			return frag, true
		}
	}
	// github_pat_: prefix + 22 alfanumèrics + '_' + 59. Mínim 16 del cos.
	if frag, ok := credencialMin(s, i, "github_pat_", false, 16, 120, esAlnumGuioBaix); ok {
		return frag, true
	}
	// OpenAI / Anthropic / project keys: "sk-" + cos [A-Za-z0-9_-].
	// El límit de paraula evita desk-, task- i risk-. Mínim 16 (sk-proj-…).
	if frag, ok := credencialMin(s, i, "sk-", false, 16, 128, esAlnumGuio); ok {
		return frag, true
	}
	// xAI: "xai-" + cos alfanumèric. Mínim 16.
	if frag, ok := credencialMin(s, i, "xai-", false, 16, 128, esAlnumGuio); ok {
		return frag, true
	}
	// Slack: xoxb-/xoxp-/xoxa- + cos amb dígits i guions. Mínim 10.
	for _, p := range []string{"xoxb-", "xoxp-", "xoxa-"} {
		if frag, ok := credencialMin(s, i, p, false, 10, 128, esAlnumGuio); ok {
			return frag, true
		}
	}
	// Google API: "AIza" + 35 [A-Za-z0-9_-]. S'accepta qualsevol caixa del
	// prefix; el cos mínim és 20.
	if frag, ok := credencialMin(s, i, "AIza", true, 20, 64, esAlnumGuio); ok {
		return frag, true
	}
	// GitLab PAT: "glpat-" + 20 caràcters. Mínim 16.
	if frag, ok := credencialMin(s, i, "glpat-", false, 16, 64, esAlnumGuio); ok {
		return frag, true
	}
	// npm: "npm_" + 36 alfanumèrics. Mínim 20.
	if frag, ok := credencialMin(s, i, "npm_", false, 20, 64, esAlnum); ok {
		return frag, true
	}
	// Capçalera Authorization: Bearer / Basic + credencial.
	if frag, ok := credencialEsquema(s, i, "bearer", 16, esTokenBearer); ok {
		return frag, true
	}
	if frag, ok := credencialEsquema(s, i, "basic", 12, esBase64); ok {
		return frag, true
	}
	if frag, ok := credencialPEM(s, i); ok {
		return frag, true
	}
	return "", false
}

func credencialExacta(s string, i int, prefix string, n int, alfabet func(byte) bool) (string, bool) {
	if !tePrefix(s, i, prefix, false) {
		return "", false
	}
	j := i + len(prefix)
	if j+n > len(s) {
		return "", false
	}
	for k := 0; k < n; k++ {
		if !alfabet(s[j+k]) {
			return "", false
		}
	}
	fi := j + n
	if !limitParaulaDespres(s, fi) {
		return "", false
	}
	return s[i:fi], true
}

func credencialMin(s string, i int, prefix string, fold bool, min, max int, alfabet func(byte) bool) (string, bool) {
	if !tePrefix(s, i, prefix, fold) {
		return "", false
	}
	j := i + len(prefix)
	k := 0
	for j+k < len(s) && k < max && alfabet(s[j+k]) {
		k++
	}
	if k < min {
		return "", false
	}
	fi := j + k
	// Si el cos arriba al màxim i encara continua l'alfabet, es bloqueja igual.
	if k < max && !limitParaulaDespres(s, fi) {
		return "", false
	}
	return s[i:fi], true
}

func credencialEsquema(s string, i int, esquema string, min int, alfabet func(byte) bool) (string, bool) {
	if !tePrefix(s, i, esquema, true) {
		return "", false
	}
	j := i + len(esquema)
	if j >= len(s) || s[j] != ' ' {
		return "", false
	}
	j++
	for j < len(s) && s[j] == ' ' {
		j++
	}
	k := 0
	for j+k < len(s) && alfabet(s[j+k]) {
		k++
	}
	if k < min {
		return "", false
	}
	fi := j + k
	if !limitParaulaDespres(s, fi) {
		return "", false
	}
	return s[i:fi], true
}

func credencialPEM(s string, i int) (string, bool) {
	const prefix = "-----begin "
	if !tePrefix(s, i, prefix, true) {
		return "", false
	}
	j := i + len(prefix)
	k := 0
	for j+k < len(s) && (esLletra(s[j+k]) || s[j+k] == ' ') {
		k++
	}
	if k < 3 {
		return "", false
	}
	return s[i : j+k], true
}

// trobaURLAmbCredencials detecta scheme://user:pass@host (i scheme://user@host,
// com feia el filtre anterior) a qualsevol punt del text, no només el primer ://.
func trobaURLAmbCredencials(s string) (string, bool) {
	for i := 0; i+3 <= len(s); i++ {
		if s[i] != ':' || s[i+1] != '/' || s[i+2] != '/' {
			continue
		}
		inici := i
		for inici > 0 && esEsquemaURL(s[inici-1]) {
			inici--
		}
		rest := s[i+3:]
		fi := len(rest)
		for j := 0; j < len(rest); j++ {
			c := rest[j]
			if c == '/' || c == '?' || c == '#' || c == '"' || c == '\'' || c == ' ' || c == '\t' || c == '\n' || c == '\r' {
				fi = j
				break
			}
		}
		auth := rest[:fi]
		if strings.Contains(auth, "@") {
			return retallaFragment(s[inici : i+3+fi]), true
		}
	}
	return "", false
}

func tePrefix(s string, i int, prefix string, fold bool) bool {
	if i+len(prefix) > len(s) {
		return false
	}
	for j := 0; j < len(prefix); j++ {
		a, b := s[i+j], prefix[j]
		if fold {
			a = asciiMinus(a)
			b = asciiMinus(b)
		}
		if a != b {
			return false
		}
	}
	return true
}

func limitParaulaAbans(s string, i int) bool {
	if i <= 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return !esMot(r)
}

func limitParaulaDespres(s string, i int) bool {
	if i >= len(s) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return !esMot(r)
}

func esMot(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func asciiMinus(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}

func esAZ09Maj(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func esAlnum(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

func esAlnumGuio(c byte) bool {
	return esAlnum(c) || c == '-' || c == '_'
}

func esAlnumGuioBaix(c byte) bool {
	return esAlnum(c) || c == '_'
}

func esTokenBearer(c byte) bool {
	return esAlnum(c) || c == '-' || c == '_' || c == '.' || c == '~' || c == '+' || c == '/' || c == '='
}

func esBase64(c byte) bool {
	return esAlnum(c) || c == '+' || c == '/' || c == '='
}

func esLletra(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

func esEsquemaURL(c byte) bool {
	return esAlnum(c) || c == '+' || c == '-' || c == '.'
}

// clausSensibles són noms de camp que no poden transportar dades dins un cuc.
var clausSensibles = []string{
	"token",
	"secret",
	"password",
	"passwd",
	"contrasenya",
	"api_key",
	"apikey",
	"private_key",
	"clau_privada",
	"authorization",
	"cookie",
	"totp",
	"credential",
	"credencial",
}

// ClauSensible retorna true si el nom d'un camp suggereix una credencial.
func ClauSensible(k string) bool {
	_, ok := TrobaClauSensible(k)
	return ok
}

// TrobaClauSensible retorna la paraula sensible trobada, per mostrar-la
// només al panell local.
func TrobaClauSensible(k string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(k))
	for _, bad := range clausSensibles {
		if strings.Contains(low, bad) {
			return bad, true
		}
	}
	return "", false
}

// InspeccionaSecrets rebutja qualsevol mapa de metadades que contingui noms de
// clau sensibles, valors amb patrons de credencial o massa camps.
func InspeccionaSecrets(camps map[string]string) error {
	if len(camps) > MaxMetadades {
		return ErrSecretDetectat
	}
	for k, v := range camps {
		if ClauSensible(k) || ConteSecret(k) || ConteSecret(v) {
			return ErrSecretDetectat
		}
	}
	return nil
}
