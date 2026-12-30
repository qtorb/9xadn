package perimetre

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// ConteSecret comprova de manera determinista i sense expressions regulars
// (zero risc de backtracking) si un text sembla contenir una clau o token.
//
// Els prefixos distintius (ghp_, github_pat_, AKIA, AIza, PEM, etc.) no
// exigeixen límit de paraula al davant: la caixa del prefix i la forma del
// cos ja els separen de la prosa. sk- i xai- sí que el demanen; si van
// enganxats a una lletra, un dígit o '_', només es bloquegen quan el cos
// sembla aleatori (vegeu cosAleatoriSK). Davant el dubte es bloqueja.
// AKIA i ASIA només es reconeixen en majúscules, tal com les emet AWS.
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
	for i := 0; i < len(s); i++ {
		if frag, ok := trobaSecretA(s, i); ok {
			return retallaFragment(frag), true
		}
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
	// AWS: només majúscules i exactament 16 A-Z0-9. Sense límit esquerre,
	// perquè «clauAKIA…» continua sent una clau. A la dreta, '_' és límit.
	if frag, ok := credencialExactaAWS(s, i, "AKIA"); ok {
		return frag, true
	}
	if frag, ok := credencialExactaAWS(s, i, "ASIA"); ok {
		return frag, true
	}
	// GitHub clàssic: prefix en minúscules + 36 [A-Za-z0-9]. Es bloqueja
	// des de 16 per atrapar un enganxat truncat. Sense límit esquerre.
	for _, p := range []string{"ghp_", "gho_", "ghu_", "ghs_", "ghr_"} {
		if frag, ok := credencialMin(s, i, p, false, 16, 64, esAlnumGuioBaix); ok {
			return frag, true
		}
	}
	// github_pat_: prefix + 22 alfanumèrics + '_' + 59 (93 en total). Mínim 16.
	if frag, ok := credencialMin(s, i, "github_pat_", false, 16, 120, esAlnumGuioBaix); ok {
		return frag, true
	}
	// OpenAI / Anthropic: "sk-" + cos [A-Za-z0-9_-].
	// Amb límit de paraula: mínim 16 (sk-proj-…). Enganxat a lletra/dígit/_:
	// només si el cos sembla aleatori, per no bloquejar desk-, task-, risk-
	// ni slugs kebab-case llargs.
	if frag, ok := credencialSK(s, i, "sk-"); ok {
		return frag, true
	}
	if frag, ok := credencialSK(s, i, "xai-"); ok {
		return frag, true
	}
	// Slack: xoxb-/xoxp-/xoxa- + cos amb dígits i guions. Mínim 10.
	for _, p := range []string{"xoxb-", "xoxp-", "xoxa-"} {
		if frag, ok := credencialMin(s, i, p, false, 10, 128, esAlnumGuio); ok {
			return frag, true
		}
	}
	// Google API: "AIza" + 35 [A-Za-z0-9_-]. Qualsevol caixa del prefix;
	// el cos mínim de 20 evita la prosa (Aizawa, etc.).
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
	// Authorization: Bearer / Basic + espai, tabulador o salt de línia.
	// Sense límit esquerre: «xBearer <token>» continua sent una credencial.
	// Una paraula plana de com a màxim 24 lletres no es bloqueja, excepte
	// darrere d'Authorization: o Authorization=.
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

func credencialExactaAWS(s string, i int, prefix string) (string, bool) {
	if !tePrefix(s, i, prefix, false) {
		return "", false
	}
	j := i + len(prefix)
	const n = 16
	if j+n > len(s) {
		return "", false
	}
	for k := 0; k < n; k++ {
		if !esAZ09Maj(s[j+k]) {
			return "", false
		}
	}
	fi := j + n
	if fi < len(s) && esAZ09Maj(s[fi]) {
		return "", false
	}
	return s[i:fi], true
}

func credencialMin(s string, i int, prefix string, fold bool, min, max int, alfabet func(byte) bool) (string, bool) {
	cos, fi, ok := llegeixCos(s, i, prefix, fold, max, alfabet)
	if !ok || len(cos) < min {
		return "", false
	}
	return s[i:fi], true
}

// credencialSK aplica la regla de sk- i xai-.
// Límit de paraula al davant: cos de 16 o més.
// Enganxat a lletra, dígit o '_': cos de 20 o més amb dígit i caixa mixta.
func credencialSK(s string, i int, prefix string) (string, bool) {
	cos, fi, ok := llegeixCos(s, i, prefix, false, 256, esAlnumGuio)
	if !ok {
		return "", false
	}
	if limitParaulaAbans(s, i) {
		if len(cos) < 16 {
			return "", false
		}
		return s[i:fi], true
	}
	if !cosAleatoriSK(cos) {
		return "", false
	}
	return s[i:fi], true
}

// cosAleatoriSK: almenys 20 caràcters, un dígit, una majúscula i una minúscula.
// Els slugs kebab-case habituals són minúscules i no passen aquest filtre.
func cosAleatoriSK(cos string) bool {
	if len(cos) < 20 {
		return false
	}
	var digit, maj, min bool
	for i := 0; i < len(cos); i++ {
		c := cos[i]
		switch {
		case c >= '0' && c <= '9':
			digit = true
		case c >= 'A' && c <= 'Z':
			maj = true
		case c >= 'a' && c <= 'z':
			min = true
		}
	}
	return digit && maj && min
}

func llegeixCos(s string, i int, prefix string, fold bool, max int, alfabet func(byte) bool) (string, int, bool) {
	if !tePrefix(s, i, prefix, fold) {
		return "", 0, false
	}
	j := i + len(prefix)
	k := 0
	for j+k < len(s) && k < max && alfabet(s[j+k]) {
		k++
	}
	return s[j : j+k], j + k, true
}

func credencialEsquema(s string, i int, esquema string, min int, alfabet func(byte) bool) (string, bool) {
	if !tePrefix(s, i, esquema, true) {
		return "", false
	}
	j := i + len(esquema)
	if j >= len(s) || !esSeparadorEsquema(s[j]) {
		return "", false
	}
	for j < len(s) && esSeparadorEsquema(s[j]) {
		j++
	}
	k := 0
	for j+k < len(s) && alfabet(s[j+k]) {
		k++
	}
	if k < min {
		return "", false
	}
	tok := s[j : j+k]
	// Una paraula plana (només lletres, minúscules o només la primera
	// majúscula, com a màxim 24) no és una credencial, tret que l'esquema
	// vagi just darrere d'Authorization: o Authorization=.
	if paraulaPlanaEsquema(tok) && !preceditPerAuthorization(s, i) {
		return "", false
	}
	return s[i : j+k], true
}

// paraulaPlanaEsquema diu si el token és prosa: lletres ASCII, tot en
// minúscules o només la primera majúscula, i com a màxim 24 lletres.
// Un punt final de frase no compta; un punt interior sí que impedeix
// considerar-lo paraula plana.
func paraulaPlanaEsquema(tok string) bool {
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

// preceditPerAuthorization: authorization, cometes i espais opcionals, i
// ':' o '=', just abans de l'esquema. Qualsevol caixa.
func preceditPerAuthorization(s string, schemeStart int) bool {
	i := schemeStart
	i = saltaEspaisEsquema(s, i)
	if i > 0 && (s[i-1] == '"' || s[i-1] == '\'') {
		i--
	}
	i = saltaEspaisEsquema(s, i)
	if i == 0 || (s[i-1] != ':' && s[i-1] != '=') {
		return false
	}
	i--
	i = saltaEspaisEsquema(s, i)
	if i > 0 && (s[i-1] == '"' || s[i-1] == '\'') {
		i--
	}
	i = saltaEspaisEsquema(s, i)
	const mot = "authorization"
	if i < len(mot) {
		return false
	}
	return tePrefix(s, i-len(mot), mot, true)
}

func saltaEspaisEsquema(s string, i int) int {
	for i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
		i--
	}
	return i
}

func esSeparadorEsquema(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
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
