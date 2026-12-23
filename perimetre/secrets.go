package perimetre

import "strings"

// prefixosSecrets cobreix els formats habituals de tokens i claus que mai no
// poden viatjar dins l'estat ni les metadades d'un cuc (lliçó de l'auditoria
// d'ARTEX de Café Security Research).
var prefixosSecrets = []string{
	"ghp_",
	"gho_",
	"ghu_",
	"ghs_",
	"ghr_",
	"github_pat_",
	"sk-",
	"xai-",
	"akia",
	"asia",
	"xoxb-",
	"xoxp-",
	"xoxa-",
	"aiza",
	"glpat-",
	"npm_",
	"bearer ",
	"basic ",
	"-----begin ",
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

// ConteSecret comprova de manera determinista i sense expressions regulars
// (zero risc de backtracking) si un text sembla contenir una clau o token.
func ConteSecret(s string) bool {
	if s == "" {
		return false
	}
	low := strings.ToLower(strings.TrimSpace(s))
	for _, p := range prefixosSecrets {
		if strings.Contains(low, p) {
			return true
		}
	}
	// Detecta URLs amb credencials incrustades (scheme://user:pass@host).
	if idx := strings.Index(low, "://"); idx >= 0 {
		rest := low[idx+3:]
		if slash := strings.IndexByte(rest, '/'); slash >= 0 {
			rest = rest[:slash]
		}
		if strings.Contains(rest, "@") {
			return true
		}
	}
	return false
}

// ClauSensible retorna true si el nom d'un camp suggereix una credencial.
func ClauSensible(k string) bool {
	low := strings.ToLower(strings.TrimSpace(k))
	for _, bad := range clausSensibles {
		if strings.Contains(low, bad) {
			return true
		}
	}
	return false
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
