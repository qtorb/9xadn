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
// Els prefixos es reconeixen sense distingir majúscules, perquè brot
// passa els noms d'òrgan a minúscules abans de filtrar. AKIA i ASIA en
// majúscules accepten 16 A-Z0-9; en minúscules o caixa mixta, 16
// alfanumèrics amb almenys dos dígits.
func ConteSecret(s string) bool {
	_, ok := TrobaSecret(s)
	return ok
}

// TrobaSecret retorna el primer fragment que sembla una credencial.
// El fragment només s'ha de mostrar al panell local; no s'ha d'escriure a
// registres, telemetria, auditoria ni respostes MCP.
func TrobaSecret(s string) (string, bool) {
	c, ok := TrobaSecretDetall(s)
	if !ok {
		return "", false
	}
	return retallaFragment(c.Text), true
}

// CoincidenciaSecret és el tram exacte del text que sembla una credencial.
// Inici i Fi són índexs de byte.
type CoincidenciaSecret struct {
	Text  string
	Inici int
	Fi    int
	URL   bool
}

// TrobaSecretDetall retorna la coincidència sense retallar, amb la posició.
func TrobaSecretDetall(s string) (CoincidenciaSecret, bool) {
	if s == "" {
		return CoincidenciaSecret{}, false
	}
	if inici, fi, ok := trobaURLAmbCredencials(s); ok {
		return CoincidenciaSecret{Text: s[inici:fi], Inici: inici, Fi: fi, URL: true}, true
	}
	for i := 0; i < len(s); i++ {
		if frag, ok := trobaSecretA(s, i); ok {
			return CoincidenciaSecret{Text: frag, Inici: i, Fi: i + len(frag)}, true
		}
	}
	return CoincidenciaSecret{}, false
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
	// AWS: 16 caràcters darrere d'AKIA/ASIA. Sense límit esquerre ni dret:
	// «clauAKIA…» i una clau seguida d'una altra lletra continuen sent claus.
	if frag, ok := credencialExactaAWS(s, i, "AKIA"); ok {
		return frag, true
	}
	if frag, ok := credencialExactaAWS(s, i, "ASIA"); ok {
		return frag, true
	}
	// GitHub clàssic: prefix + 36 [A-Za-z0-9]. Es bloqueja des de 16.
	// El prefix no distingeix majúscules.
	for _, p := range []string{"ghp_", "gho_", "ghu_", "ghs_", "ghr_"} {
		if frag, ok := credencialMin(s, i, p, true, 16, 64, esAlnumGuioBaix); ok {
			return frag, true
		}
	}
	// github_pat_: prefix + 22 alfanumèrics + '_' + 59 (93 en total). Mínim 16.
	if frag, ok := credencialMin(s, i, "github_pat_", true, 16, 120, esAlnumGuioBaix); ok {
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
		if frag, ok := credencialMin(s, i, p, true, 10, 128, esAlnumGuio); ok {
			return frag, true
		}
	}
	// Google API: "AIza" + 35 [A-Za-z0-9_-]. Qualsevol caixa del prefix;
	// el cos mínim de 20 evita la prosa (Aizawa, etc.).
	if frag, ok := credencialMin(s, i, "AIza", true, 20, 64, esAlnumGuio); ok {
		return frag, true
	}
	// GitLab PAT: "glpat-" + 20 caràcters. Mínim 16.
	if frag, ok := credencialMin(s, i, "glpat-", true, 16, 64, esAlnumGuio); ok {
		return frag, true
	}
	// npm: "npm_" + 36 alfanumèrics. Mínim 20.
	if frag, ok := credencialMin(s, i, "npm_", true, 20, 64, esAlnum); ok {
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
	if !tePrefix(s, i, prefix, true) {
		return "", false
	}
	j := i + len(prefix)
	const n = 16
	if j+n > len(s) {
		return "", false
	}
	maj := s[i:j] == prefix
	digits := 0
	for k := 0; k < n; k++ {
		c := s[j+k]
		if maj {
			if !esAZ09Maj(c) {
				return "", false
			}
		} else if !esAlnum(c) {
			return "", false
		}
		if c >= '0' && c <= '9' {
			digits++
		}
	}
	// Minúscules o caixa mixta: calen dos dígits perquè un nom no hi encaixi.
	if !maj && digits < 2 {
		return "", false
	}
	return s[i : j+n], true
}

func credencialMin(s string, i int, prefix string, fold bool, min, max int, alfabet func(byte) bool) (string, bool) {
	cos, fi, ok := llegeixCos(s, i, prefix, fold, max, alfabet)
	if !ok || len(cos) < min {
		return "", false
	}
	return s[i:fi], true
}

// credencialSK aplica la regla de sk- i xai-, sense distingir la caixa del prefix.
// Límit de paraula al davant: cos de 16 o més.
// Enganxat a lletra, dígit o '_': cos aleatori (vegeu cosAleatoriSK).
func credencialSK(s string, i int, prefix string) (string, bool) {
	cos, fi, ok := llegeixCos(s, i, prefix, true, 256, esAlnumGuio)
	if !ok {
		return "", false
	}
	if limitParaulaAbans(s, i) {
		if len(cos) < 16 {
			return "", false
		}
		return s[i:fi], true
	}
	// Prefix en una caixa no canònica (SK-, XAI-): el cos de 16 ja basta.
	if s[i:i+len(prefix)] != prefix && len(cos) >= 16 {
		return s[i:fi], true
	}
	if !cosAleatoriSK(cos) {
		return "", false
	}
	return s[i:fi], true
}

// cosAleatoriSK, per a sk-/xai- enganxats:
// - 20 o més amb dígit i caixa mixta, o
// - 32 o més amb caixa mixta encara que no hi hagi dígit, o
// - 32 o més en minúscules amb almenys 4 dígits i com a màxim 2 guions.
// Els slugs kebab-case són minúscules i porten més guions.
func cosAleatoriSK(cos string) bool {
	var digit, maj, min, guions int
	for i := 0; i < len(cos); i++ {
		c := cos[i]
		switch {
		case c >= '0' && c <= '9':
			digit++
		case c >= 'A' && c <= 'Z':
			maj++
		case c >= 'a' && c <= 'z':
			min++
		case c == '-':
			guions++
		}
	}
	if len(cos) >= 20 && digit > 0 && maj > 0 && min > 0 {
		return true
	}
	if len(cos) >= 32 && maj > 0 && min > 0 {
		return true
	}
	if len(cos) >= 32 && maj == 0 && digit >= 4 && guions <= 2 {
		return true
	}
	return false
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
	for i > 0 {
		c := s[i-1]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			i--
			continue
		}
		// Forma escapada de dos caràcters: \n o \r dins un JSON cru.
		if i >= 2 && s[i-2] == '\\' && (c == 'n' || c == 'r') {
			i -= 2
			continue
		}
		break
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
func trobaURLAmbCredencials(s string) (int, int, bool) {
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
			return inici, i + 3 + fi, true
		}
	}
	return 0, 0, false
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
