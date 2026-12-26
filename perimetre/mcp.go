package perimetre

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"unicode"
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
	MaxMetaMCP         = 128 // Autor, NodeOrigen, Agent i Node
	MaxTTLLeaseMCP     = 120 // minuts: topall local de ttl_minuts
	MargeRellotgeMCP   = 5   // minuts de tolerància de rellotge entre nodes
	MaxFuturMemoriaMCP = 5   // minuts: una entrada remota més al futur es rebutja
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
	// v0.03.2: el bloc «només lectura» del propietari, el projecte i els
	// camps bi-temporals viatgen amb l'entrada. Opcionals: un node antic
	// no els escriu i es conserven els locals si el valor no canvia.
	NomesLectura bool   `json:"nomes_lectura,omitempty"`
	Projecte     string `json:"projecte,omitempty"`
	ValidFrom    string `json:"valid_from,omitempty"`
	ValidUntil   string `json:"valid_until,omitempty"`
	SupersededBy string `json:"superseded_by,omitempty"`
	// v0.04.0: nivell de memòria "archive" (buit o "core" = core).
	Tier string `json:"tier,omitempty"`
}

// OrganismeSyncMCP és l'estat sincronitzable d'un organisme digital entre
// els dispositius del mateix propietari (v0.03.2): metadades, regles
// humanes, memòria pròpia (els organismes que no són l'inicial) i, si
// Esborrat, la làpida d'un organisme esborrat.
type OrganismeSyncMCP struct {
	ID              string                `json:"id"`
	Nom             string                `json:"nom,omitempty"`
	Missio          string                `json:"missio,omitempty"`
	Estat           string                `json:"estat,omitempty"`
	PlantillaOrigen string                `json:"plantilla_origen,omitempty"`
	Estil           string                `json:"estil,omitempty"`
	Temes           []string              `json:"temes,omitempty"`
	Trets           []string              `json:"trets,omitempty"`
	ReglesHumanes   []ReglaSyncMCP        `json:"regles_humanes,omitempty"`
	CreatEl         string                `json:"creat_el,omitempty"`
	ActualitzatEl   string                `json:"actualitzat_el,omitempty"`
	NodeOrigen      string                `json:"node_origen,omitempty"`
	Memoria         map[string]MemoriaMCP `json:"memoria,omitempty"`
	Esborrades      map[string]string     `json:"esborrades,omitempty"`
	Esborrat        bool                  `json:"esborrat,omitempty"`
	EsborratEl      string                `json:"esborrat_el,omitempty"`
}

// ReglaSyncMCP és una regla humana sincronitzada (només dades).
type ReglaSyncMCP struct {
	ID            string `json:"id"`
	Titol         string `json:"titol,omitempty"`
	Regla         string `json:"regla"`
	Excepcio      string `json:"excepcio,omitempty"`
	ActualitzatEl string `json:"actualitzat_el,omitempty"`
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
	any4 := int(base[0]-'0')*1000 + int(base[1]-'0')*100 + int(base[2]-'0')*10 + int(base[3]-'0')
	mes := int(base[5]-'0')*10 + int(base[6]-'0')
	dia := int(base[8]-'0')*10 + int(base[9]-'0')
	hora := int(base[11]-'0')*10 + int(base[12]-'0')
	minut := int(base[14]-'0')*10 + int(base[15]-'0')
	segon := int(base[17]-'0')*10 + int(base[18]-'0')
	if mes < 1 || mes > 12 || dia < 1 || dia > diesDelMes(any4, mes) || hora > 23 || minut > 59 || segon > 59 {
		return "", false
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

func diesDelMes(any4, mes int) int {
	switch mes {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if any4%4 == 0 && (any4%100 != 0 || any4%400 == 0) {
			return 29
		}
		return 28
	}
	return 0
}

// InstantUTCValid diu si s és una marca RFC3339/RFC3339Nano estricta en UTC
// (YYYY-MM-DDTHH:MM:SS[.frac]Z) amb una data i hora reals.
func InstantUTCValid(s string) bool {
	_, ok := normalitzaRFC3339UTC(s)
	return ok
}

func dosD(n int) string {
	return string([]byte{byte('0' + n/10), byte('0' + n%10)})
}

func quatreD(n int) string {
	return string([]byte{byte('0' + n/1000), byte('0' + n/100%10), byte('0' + n/10%10), byte('0' + n%10)})
}

// AfegeixMinutsRFC3339UTC suma (o resta) minuts a una marca UTC vàlida i en
// torna la forma normalitzada, sense importar el paquet time (domini pur).
func AfegeixMinutsRFC3339UTC(s string, minuts int) (string, bool) {
	n, ok := normalitzaRFC3339UTC(s)
	if !ok {
		return "", false
	}
	any4 := int(n[0]-'0')*1000 + int(n[1]-'0')*100 + int(n[2]-'0')*10 + int(n[3]-'0')
	mes := int(n[5]-'0')*10 + int(n[6]-'0')
	dia := int(n[8]-'0')*10 + int(n[9]-'0')
	total := int(n[11]-'0')*10*60 + int(n[12]-'0')*60 + int(n[14]-'0')*10 + int(n[15]-'0') + minuts
	seg := n[17:]
	for total >= 24*60 {
		total -= 24 * 60
		dia++
		if dia > diesDelMes(any4, mes) {
			dia = 1
			mes++
			if mes > 12 {
				mes = 1
				any4++
			}
		}
	}
	for total < 0 {
		total += 24 * 60
		dia--
		if dia < 1 {
			mes--
			if mes < 1 {
				mes = 12
				any4--
			}
			dia = diesDelMes(any4, mes)
		}
	}
	if any4 < 0 || any4 > 9999 {
		return "", false
	}
	return quatreD(any4) + "-" + dosD(mes) + "-" + dosD(dia) + "T" + dosD(total/60) + ":" + dosD(total%60) + ":" + seg, true
}

// InstantPosteriorA diu si a és posterior a b + minuts. Si alguna marca no és
// vàlida torna false.
func InstantPosteriorA(a, b string, minuts int) bool {
	lim, ok := AfegeixMinutsRFC3339UTC(b, minuts)
	if !ok {
		return false
	}
	na, ok := normalitzaRFC3339UTC(a)
	if !ok {
		return false
	}
	return na > lim
}

// teControl diu si s conté caràcters de control.
func teControl(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

// metaSegura comprova un camp de metadades curt (autor, node, agent): UTF-8,
// sense controls, dins el límit i sense secrets ni noms sensibles.
func metaSegura(s string, max int) bool {
	return len(s) <= max && utf8.ValidString(s) && !teControl(s) && !ConteSecret(s) && !ClauSensible(s)
}

// sha256Valid: buit o exactament 64 caràcters hexadecimals en minúscules.
func sha256Valid(s string) bool {
	if s == "" {
		return true
	}
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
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
// lliure de secrets o credencials: marques temporals UTC estrictes, SHA-256
// ben format, metadades acotades i sense controls, i cap secret en cap camp.
func MemoriaSegura(m MemoriaMCP) bool {
	clau := strings.TrimSpace(m.Clau)
	if clau == "" || len(clau) > MaxClauMemoriaMCP || len(m.Valor) > MaxValorMemoriaMCP {
		return false
	}
	if !utf8.ValidString(m.Clau) || !utf8.ValidString(m.Valor) || teControl(m.Clau) {
		return false
	}
	if ConteSecret(m.Clau) || ClauSensible(m.Clau) || ConteSecret(m.Valor) || ClauSensible(m.Valor) {
		return false
	}
	if !metaSegura(m.Autor, MaxMetaMCP) || !metaSegura(m.NodeOrigen, MaxMetaMCP) {
		return false
	}
	if !InstantUTCValid(m.Actualitzat) {
		return false
	}
	if !sha256Valid(m.SHA256) {
		return false
	}
	return true
}

// LeaseSegur comprova que un resum de lease és vàlid i lliure de secrets:
// Caduca ha de ser una marca UTC estricta i vàlida, i Reclamat/Actualitzat
// també quan no són buits.
func LeaseSegur(l ResumLeaseMCP) bool {
	rec := strings.TrimSpace(l.Recurs)
	if rec == "" || len(rec) > MaxRecursLeaseMCP || strings.TrimSpace(l.Agent) == "" || strings.TrimSpace(l.Caduca) == "" || len(l.Proposit) > MaxTextLeaseMCP {
		return false
	}
	if !utf8.ValidString(l.Recurs) || teControl(l.Recurs) || teControl(l.Proposit) || !utf8.ValidString(l.Proposit) {
		return false
	}
	if ConteSecret(l.Recurs) || ClauSensible(l.Recurs) || ConteSecret(l.Proposit) || ClauSensible(l.Proposit) {
		return false
	}
	if !metaSegura(l.Agent, MaxMetaMCP) || !metaSegura(l.Node, MaxMetaMCP) {
		return false
	}
	if !InstantUTCValid(l.Caduca) {
		return false
	}
	if l.Reclamat != "" && !InstantUTCValid(l.Reclamat) {
		return false
	}
	if l.Actualitzat != "" && !InstantUTCValid(l.Actualitzat) {
		return false
	}
	return true
}

// LeaseDinsTTL diu si un lease no caduca més enllà del topall de
// MaxTTLLeaseMCP minuts (més el marge de rellotge) respecte d'araRFC3339:
// cap parell no pot bloquejar un recurs indefinidament. Si Reclamat és vàlid,
// també s'exigeix Caduca <= Reclamat + 120 min + marge, però un lease renovat
// conserva el Reclamat original, així que la garantia forta és el límit
// respecte d'ara.
func LeaseDinsTTL(l ResumLeaseMCP, araRFC3339 string) bool {
	if araRFC3339 == "" {
		return true
	}
	if !InstantUTCValid(araRFC3339) || !InstantUTCValid(l.Caduca) {
		return false
	}
	if InstantPosteriorA(l.Caduca, araRFC3339, MaxTTLLeaseMCP+MargeRellotgeMCP) {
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
// d'araRFC3339 (si no és buit), descarta els que superen el topall de TTL
// respecte d'ara, i aplica el límit màxim de leases. Recorre les claus en
// ordre determinista i, si dues claus comparteixen el mateix Recurs, es queda
// amb el guanyador determinista.
func PodaLeasesMCP(in map[string]ResumLeaseMCP, araRFC3339 string) map[string]ResumLeaseMCP {
	if len(in) == 0 {
		return nil
	}
	filtrat := map[string]ResumLeaseMCP{}
	for _, k := range slices.Sorted(maps.Keys(in)) {
		l := in[k]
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
		if !LeaseDinsTTL(l, araRFC3339) {
			continue
		}
		if prev, ok := filtrat[l.Recurs]; ok {
			if c := comparaLeaseMCP(l, prev); c < 0 || (c == 0 && comparaLeaseResum(l, prev) >= 0) {
				continue
			}
		}
		filtrat[l.Recurs] = l
	}
	return FusionaLeasesMCP(filtrat)
}

// comparaLeaseResum trenca empats totals entre dos resums del mateix recurs
// perquè el guanyador no depengui de l'ordre d'iteració.
func comparaLeaseResum(a, b ResumLeaseMCP) int {
	return cmp.Or(cmp.Compare(a.Recurs, b.Recurs), cmp.Compare(a.Agent, b.Agent), cmp.Compare(a.Node, b.Node))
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
