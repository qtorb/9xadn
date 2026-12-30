package perimetre

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func estatBase(t *testing.T) *EstatColonia {
	t.Helper()
	e, err := NouEstat("propietari-prova-1234", Pressupost{})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestComparaInstantsRFC3339(t *testing.T) {
	// Fracció decimal vs segon exacte: .1Z és posterior a Z (en ASCII '.' < 'Z'!).
	if c := ComparaInstantsRFC3339("2026-12-24T06:00:00.1Z", "2026-12-24T06:00:00Z"); c <= 0 {
		t.Fatalf("esperava .1Z > Z, tinc %d", c)
	}
	if c := ComparaInstantsRFC3339("2026-12-24T06:00:00Z", "2026-12-24T06:00:00.000000000Z"); c != 0 {
		t.Fatalf("esperava igualtat, tinc %d", c)
	}
	if c := ComparaInstantsRFC3339("2026-12-24T06:00:00.05Z", "2026-12-24T06:00:00.1Z"); c >= 0 {
		t.Fatalf("esperava .05Z < .1Z, tinc %d", c)
	}
}

func TestFusionaMemoriaMCPDeterministaISecrets(t *testing.T) {
	a := estatBase(t)
	b := estatBase(t)

	a.MemoriaMCP = map[string]MemoriaMCP{
		"proj/estat": {Clau: "proj/estat", Valor: "v1", Autor: "claude", NodeOrigen: "dispositiu:pc", Actualitzat: "2026-12-24T06:00:00Z", Versio: 1},
		"empat":      {Clau: "empat", Valor: "valor-a", Autor: "claude", NodeOrigen: "dispositiu:a", Actualitzat: "2026-12-24T06:05:00Z", Versio: 1},
		"secret/val": {Clau: "secret/val", Valor: "ghp_" + "prova_secreta" + strings.Repeat("A1", 4), Autor: "claude", NodeOrigen: "dispositiu:pc", Actualitzat: "2026-12-24T06:05:00Z", Versio: 1},
		"api_key":    {Clau: "api_key", Valor: "innocent", Autor: "claude", NodeOrigen: "dispositiu:pc", Actualitzat: "2026-12-24T06:05:00Z", Versio: 1},
	}
	b.MemoriaMCP = map[string]MemoriaMCP{
		"proj/estat": {Clau: "proj/estat", Valor: "v2", Autor: "grok", NodeOrigen: "nuvol:vps", Actualitzat: "2026-12-24T06:00:00.1Z", Versio: 2},
		"empat":      {Clau: "empat", Valor: "valor-b", Autor: "grok", NodeOrigen: "nuvol:b", Actualitzat: "2026-12-24T06:05:00Z", Versio: 1},
		"nomes-b":    {Clau: "nomes-b", Valor: "hola", Autor: "cursor", NodeOrigen: "nuvol:vps", Actualitzat: "2026-12-24T06:01:00Z", Versio: 1},
		"url/cred":   {Clau: "url/cred", Valor: "https://user:pass@example.com/db", Autor: "grok", NodeOrigen: "nuvol:vps", Actualitzat: "2026-12-24T06:06:00Z", Versio: 1},
	}

	ab, err := FusionaEstats(a, b)
	if err != nil {
		t.Fatal(err)
	}
	ba, err := FusionaEstats(b, a)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ab.MemoriaMCP, ba.MemoriaMCP) {
		t.Fatalf("fusió no commutativa:\nab=%+v\nba=%+v", ab.MemoriaMCP, ba.MemoriaMCP)
	}
	// Idempotència.
	abab, err := FusionaEstats(ab, a, b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ab.MemoriaMCP, abab.MemoriaMCP) {
		t.Fatalf("fusió no idempotent")
	}

	if ab.MemoriaMCP["proj/estat"].Valor != "v2" {
		t.Fatalf("esperava v2 (més recent .1Z > Z), tinc %+v", ab.MemoriaMCP["proj/estat"])
	}
	if ab.MemoriaMCP["nomes-b"].Valor != "hola" {
		t.Fatalf("falta nomes-b")
	}
	// Secrets rebutjats a l'import/fusió.
	for _, k := range []string{"secret/val", "api_key", "url/cred"} {
		if _, ok := ab.MemoriaMCP[k]; ok {
			t.Fatalf("ha deixat passar un secret: %s", k)
		}
	}
	// Secrets rebutjats a l'export.
	exp := FiltraMemoriaMCP(a.MemoriaMCP)
	if _, ok := exp["secret/val"]; ok {
		t.Fatal("FiltraMemoriaMCP ha deixat passar secret/val")
	}
	if _, ok := exp["api_key"]; ok {
		t.Fatal("FiltraMemoriaMCP ha deixat passar api_key")
	}
}

func TestFusionaMemoriaMCPLimits(t *testing.T) {
	in := map[string]MemoriaMCP{}
	for i := 0; i < MaxMemoriaMCP+25; i++ {
		k := fmt.Sprintf("k/%04d", i)
		in[k] = MemoriaMCP{
			Clau:        k,
			Valor:       "v",
			Autor:       "claude",
			NodeOrigen:  "dispositiu:pc",
			Actualitzat: fmt.Sprintf("2026-12-24T06:%02d:%02dZ", (i/60)%60, i%60),
			Versio:      1,
		}
	}
	out := FiltraMemoriaMCP(in)
	if len(out) != MaxMemoriaMCP {
		t.Fatalf("esperava %d entrades, tinc %d", MaxMemoriaMCP, len(out))
	}

	// Límit de bytes totals.
	grans := map[string]MemoriaMCP{}
	bloc := strings.Repeat("a", MaxValorMemoriaMCP)
	for i := 0; i < (MaxBytesMemoriaMCP/MaxValorMemoriaMCP)+10; i++ {
		k := fmt.Sprintf("g/%03d", i)
		grans[k] = MemoriaMCP{
			Clau:        k,
			Valor:       bloc,
			Autor:       "claude",
			Actualitzat: fmt.Sprintf("2026-12-24T07:00:%02dZ", i%60),
		}
	}
	outG := FiltraMemoriaMCP(grans)
	total := 0
	for _, m := range outG {
		total += len(m.Clau) + len(m.Valor)
	}
	if total > MaxBytesMemoriaMCP || len(outG) == 0 {
		t.Fatalf("bytes totals %d fora del límit %d (entrades %d)", total, MaxBytesMemoriaMCP, len(outG))
	}
}

func TestFusionaIPodaLeasesMCP(t *testing.T) {
	a := estatBase(t)
	b := estatBase(t)

	a.LeasesMCP = map[string]ResumLeaseMCP{
		"docs/a.md": {Recurs: "docs/a.md", Agent: "claude", Node: "dispositiu:pc", Proposit: "edita", Caduca: "2026-12-24T07:00:00Z", Actualitzat: "2026-12-24T06:30:00Z"},
		"bad/sec":   {Recurs: "bad/sec", Agent: "claude", Node: "dispositiu:pc", Proposit: "sk-" + "prova_secreta" + strings.Repeat("B2", 4), Caduca: "2026-12-24T07:00:00Z", Actualitzat: "2026-12-24T06:30:00Z"},
		"caducat":   {Recurs: "caducat", Agent: "claude", Node: "dispositiu:pc", Proposit: "vell", Caduca: "2026-12-24T05:00:00Z", Actualitzat: "2026-12-24T04:30:00Z"},
	}
	b.LeasesMCP = map[string]ResumLeaseMCP{
		"docs/b.md": {Recurs: "docs/b.md", Agent: "grok", Node: "nuvol:vps", Proposit: "revisa", Caduca: "2026-12-24T07:30:00Z", Actualitzat: "2026-12-24T06:35:00Z"},
	}

	ab, err := FusionaEstats(a, b)
	if err != nil {
		t.Fatal(err)
	}
	ba, err := FusionaEstats(b, a)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ab.LeasesMCP, ba.LeasesMCP) {
		t.Fatalf("fusió de leases no commutativa")
	}
	if _, ok := ab.LeasesMCP["bad/sec"]; ok {
		t.Fatal("ha deixat passar un lease amb secret")
	}
	if ab.LeasesMCP["docs/a.md"].Node != "dispositiu:pc" || ab.LeasesMCP["docs/b.md"].Node != "nuvol:vps" {
		t.Fatalf("leases fusionats incorrectes: %+v", ab.LeasesMCP)
	}

	// Poda caducats.
	vigents := PodaLeasesMCP(ab.LeasesMCP, "2026-12-24T06:45:00Z")
	if _, ok := vigents["caducat"]; ok {
		t.Fatal("el lease caducat no s'ha podat")
	}
	if len(vigents) != 2 {
		t.Fatalf("esperava 2 leases vigents, tinc %d", len(vigents))
	}
}

func TestRetrocompatibilitatEstatV021(t *testing.T) {
	// Payload JSON exacte sense memoria_mcp ni leases_mcp (v0.2.0 / v0.2.1).
	raw := []byte(`{
		"perimetre": {"propietari": "propietari-prova-1234", "pressupost": {}, "aturat": false},
		"instancies": {},
		"coneixement": {},
		"intents": null,
		"pendents": {},
		"aprovacions_consumides": {},
		"registre": null
	}`)
	var antic EstatColonia
	if err := json.Unmarshal(raw, &antic); err != nil {
		t.Fatalf("unmarshal v0.2.1: %v", err)
	}
	if len(antic.MemoriaMCP) != 0 || len(antic.LeasesMCP) != 0 {
		t.Fatalf("esperava camps MCP buits: %+v %+v", antic.MemoriaMCP, antic.LeasesMCP)
	}
	nou := estatBase(t)
	nou.MemoriaMCP = map[string]MemoriaMCP{
		"clau": {Clau: "clau", Valor: "ok", Autor: "claude", NodeOrigen: "nuvol:vps", Actualitzat: "2026-12-24T06:00:00Z", Versio: 1},
	}
	fus, err := FusionaEstats(&antic, nou)
	if err != nil {
		t.Fatalf("fusió amb v0.2.1: %v", err)
	}
	if fus.MemoriaMCP["clau"].Valor != "ok" {
		t.Fatalf("memòria perduda en fusionar amb v0.2.1")
	}
}
