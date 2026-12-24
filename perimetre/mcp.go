package perimetre

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	MaxMemoriaMCP      = 1000
	MaxBytesMemoriaMCP = 1 << 20 // 1 MiB màxim entre claus i valors sincronitzats
	MaxLeasesMCP       = 500
	MaxClauMemoriaMCP  = 128
	MaxValorMemoriaMCP = 16 << 10
	MaxRecursLeaseMCP  = 256
	MaxTextLeaseMCP    = 200
)

// MemoriaMCP és una entrada de memòria compartida entre agents i nodes de la
// colònia, sincronitzada dins l'estat segellat .9x. Mai no conté secrets.
type MemoriaMCP struct {
	Clau        string `json:"clau"`
	Valor       string `json:"valor"`
	Autor       string `json:"autor"`
	NodeOrigen  string `json:"node_origen,omitempty"`
	Actualitzat string `json:"actualitzat"`
	Versio      int    `json:"versio,omitempty"`
	SHA256      string `json:"sha256,omitempty"`
}

// ResumLeaseMCP és el resum no secret d'un lease d'intent actiu d'un agent en
// un node de la colònia. No té camp de token: el token només viu al node
// titular i mai no viatja ni es fusiona per la bústia.
type ResumLeaseMCP struct {
	Recurs      string `json:"recurs"`
	Agent       string `json:"agent"`
	Node        string `json:"node"`
	Proposit    string `json:"proposit,omitempty"`
	Reclamat    string `json:"reclamat,omitempty"`
	Caduca      string `json:"caduca"`
	Actualitzat string `json:"actualitzat"`
}

// normalitzaRFC3339UTC normalitza una marca RFC3339/RFC3339Nano en UTC
// (YYYY-MM-DDTHH:MM:SS[.frac]Z) a 9 dígits decimals fixos perquè la comparació
// lexicogràfica sigui exacta sense importar el paquet time al domini pur.
func normalitzaRFC3339UTC(s string) (string, bool) {
	if len(s) < 20 || s[len(s)-1] != 'Z' {
		return "", false
	}
	if s[4] != '-' || s[7] != '-' || s[10] != 'T' || s[13] != ':' || s[16] != ':' {
		return "", false
	}
	base := s[:19]
	for i := 0; i < 19; i++ {
		if i == 4 || i == 7 || i == 10 || i == 13 || i == 16 {
			continue
		}
		if base[i] < '0' || base[i] > '9' {
			return "", false
		}
	}
	rest := s[19 : len(s)-1]
	if rest == "" {
		return base + ".000000000Z", true
	}
	if rest[0] != '.' || len(rest) < 2 || len(rest) > 10 {
		return "", false
	}
	frac := rest[1:]
	for i := 0; i < len(frac); i++ {
		if frac[i] < '0' || frac[i] > '9' {
			return "", false
		}
	}
	return base + "." + frac + strings.Repeat("0", 9-len(frac)) + "Z", true
}

// ComparaInstantsRFC3339 compara deterministament dues marques temporals
// RFC3339/RFC3339Nano en UTC. Torna -1 si a < b, 0 si són iguals, +1 si a > b.
func ComparaInstantsRFC3339(a, b string) int {
	na, oka := normalitzaRFC3339UTC(a)
	nb, okb := normalitzaRFC3339UTC(b)
	if oka && okb {
		return cmp.Compare(na, nb)
	}
	return cmp.Compare(a, b)
}

// MemoriaSegura comprova que una entrada de memòria compartida és vàlida i
// lliure de secrets o credencials.
func MemoriaSegura(m MemoriaMCP) bool {
	clau := strings.TrimSpace(m.Clau)
	if clau == "" || len(clau) > MaxClauMemoriaMCP || len(m.Valor) > MaxValorMemoriaMCP {
		return false
	}
	if !utf8.ValidString(m.Clau) || !utf8.ValidString(m.Valor) || !utf8.ValidString(m.Autor) || !utf8.ValidString(m.NodeOrigen) {
		return false
	}
	if ConteSecret(m.Clau) || ClauSensible(m.Clau) || ConteSecret(m.Valor) || ClauSensible(m.Valor) {
		return false
	}
	if ConteSecret(m.Autor) || ConteSecret(m.NodeOrigen) {
		return false
	}
	return true
}

// LeaseSegur comprova que un resum de lease és vàlid i lliure de secrets.
func LeaseSegur(l ResumLeaseMCP) bool {
	rec := strings.TrimSpace(l.Recurs)
	if rec == "" || len(rec) > MaxRecursLeaseMCP || strings.TrimSpace(l.Agent) == "" || strings.TrimSpace(l.Caduca) == "" || len(l.Proposit) > MaxTextLeaseMCP {
		return false
	}
	if !utf8.ValidString(l.Recurs) || !utf8.ValidString(l.Agent) || !utf8.ValidString(l.Node) || !utf8.ValidString(l.Proposit) {
		return false
	}
	if ConteSecret(l.Recurs) || ClauSensible(l.Recurs) || ConteSecret(l.Proposit) || ClauSensible(l.Proposit) {
		return false
	}
	if ConteSecret(l.Agent) || ConteSecret(l.Node) {
		return false
	}
	return true
}

// comparaMemoriaMCP defineix un ordre total determinista: >0 vol dir que a
// guanya sobre b (actualitzat més recent, i empat trencat de manera estable).
func comparaMemoriaMCP(a, b MemoriaMCP) int {
	return cmp.Or(
		ComparaInstantsRFC3339(a.Actualitzat, b.Actualitzat),
		cmp.Compare(a.Versio, b.Versio),
		cmp.Compare(a.NodeOrigen, b.NodeOrigen),
		cmp.Compare(a.Autor, b.Autor),
		cmp.Compare(a.SHA256, b.SHA256),
		cmp.Compare(a.Valor, b.Valor),
	)
}

func comparaLeaseMCP(a, b ResumLeaseMCP) int {
	return cmp.Or(
		ComparaInstantsRFC3339(a.Actualitzat, b.Actualitzat),
		ComparaInstantsRFC3339(a.Caduca, b.Caduca),
		ComparaInstantsRFC3339(a.Reclamat, b.Reclamat),
		cmp.Compare(a.Node, b.Node),
		cmp.Compare(a.Agent, b.Agent),
		cmp.Compare(a.Proposit, b.Proposit),
	)
}

// FiltraMemoriaMCP descarta entrades no vàlides o amb secrets i aplica els
// límits de nombre d'entrades i bytes de manera determinista.
func FiltraMemoriaMCP(in map[string]MemoriaMCP) map[string]MemoriaMCP {
	return FusionaMemoriaMCP(in)
}

// FusionaMemoriaMCP combina deterministament, commutativament, associativament
// i idempotentment mapes de memòria compartida, rebutjant qualsevol secret i
// limitant el nombre d'entrades i bytes totals.
func FusionaMemoriaMCP(fonts ...map[string]MemoriaMCP) map[string]MemoriaMCP {
	merged := map[string]MemoriaMCP{}
	for _, f := range fonts {
		for k, m := range f {
			if m.Clau == "" {
				m.Clau = k
			}
			m.Clau = strings.TrimSpace(m.Clau)
			if !MemoriaSegura(m) {
				continue
			}
			cur, ok := merged[m.Clau]
			if !ok || comparaMemoriaMCP(m, cur) > 0 {
				merged[m.Clau] = m
			}
		}
	}
	if len(merged) == 0 {
		return nil
	}
	// Aplica els límits màxims conservant les entrades més recents.
	ents := make([]MemoriaMCP, 0, len(merged))
	for _, m := range merged {
		ents = append(ents, m)
	}
	slices.SortFunc(ents, func(a, b MemoriaMCP) int {
		if c := ComparaInstantsRFC3339(b.Actualitzat, a.Actualitzat); c != 0 {
			return c
		}
		return cmp.Compare(a.Clau, b.Clau)
	})
	out := make(map[string]MemoriaMCP, min(len(ents), MaxMemoriaMCP))
	bytesTotal := 0
	for _, m := range ents {
		if len(out) >= MaxMemoriaMCP {
			break
		}
		mida := len(m.Clau) + len(m.Valor)
		if bytesTotal+mida > MaxBytesMemoriaMCP {
			continue
		}
		bytesTotal += mida
		out[m.Clau] = m
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// PodaLeasesMCP descarta leases no vàlids, amb secrets o ja caducats respecte
// d'araRFC3339 (si no és buit), i aplica el límit màxim de leases.
func PodaLeasesMCP(in map[string]ResumLeaseMCP, araRFC3339 string) map[string]ResumLeaseMCP {
	if len(in) == 0 {
		return nil
	}
	filtrat := map[string]ResumLeaseMCP{}
	for k, l := range in {
		if l.Recurs == "" {
			l.Recurs = k
		}
		l.Recurs = strings.TrimSpace(l.Recurs)
		if !LeaseSegur(l) {
			continue
		}
		if araRFC3339 != "" && ComparaInstantsRFC3339(l.Caduca, araRFC3339) <= 0 {
			continue
		}
		filtrat[l.Recurs] = l
	}
	return FusionaLeasesMCP(filtrat)
}

// FusionaLeasesMCP combina deterministament, commutativament, associativament
// i idempotentment mapes de resums de leases no secrets.
func FusionaLeasesMCP(fonts ...map[string]ResumLeaseMCP) map[string]ResumLeaseMCP {
	merged := map[string]ResumLeaseMCP{}
	for _, f := range fonts {
		for k, l := range f {
			if l.Recurs == "" {
				l.Recurs = k
			}
			l.Recurs = strings.TrimSpace(l.Recurs)
			if !LeaseSegur(l) {
				continue
			}
			cur, ok := merged[l.Recurs]
			if !ok || comparaLeaseMCP(l, cur) > 0 {
				merged[l.Recurs] = l
			}
		}
	}
	if len(merged) == 0 {
		return nil
	}
	if len(merged) <= MaxLeasesMCP {
		return merged
	}
	ents := make([]ResumLeaseMCP, 0, len(merged))
	for _, l := range merged {
		ents = append(ents, l)
	}
	slices.SortFunc(ents, func(a, b ResumLeaseMCP) int {
		if c := ComparaInstantsRFC3339(b.Caduca, a.Caduca); c != 0 {
			return c
		}
		if c := ComparaInstantsRFC3339(b.Actualitzat, a.Actualitzat); c != 0 {
			return c
		}
		return cmp.Compare(a.Recurs, b.Recurs)
	})
	out := make(map[string]ResumLeaseMCP, MaxLeasesMCP)
	for _, l := range ents[:MaxLeasesMCP] {
		out[l.Recurs] = l
	}
	return out
}
