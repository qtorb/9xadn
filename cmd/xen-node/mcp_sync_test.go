//go:build !js

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/perimetre"
)

func TestMCPColoniaSyncE2E(t *testing.T) {
	e := nouEntorn(t)
	e.dos()

	// Rellotge controlat compartit entre node A i node B.
	ara := time.Date(2026, 12, 24, 6, 0, 0, 0, time.UTC)
	ca := e.porta("a", true)
	cb := e.porta("b", true)
	ca.n.ara = func() time.Time { return ara }
	cb.n.ara = func() time.Time { return ara }

	// Pols inicial perquè la bústia tingui els dos shards.
	if _, err := ca.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}
	if _, err := cb.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}

	// 1. Node A desa memòria compartida i reclama un lease d'intent (30 min).
	d := ca.ok("9x_memoria_desa", map[string]any{
		"clau":  "arquitectura/decisio",
		"valor": "sincronitzacio E2E via .9x",
		"agent": "claude",
	})
	if ent := d["entrada"].(map[string]any); ent["node_origen"] != "nuvol:vps" {
		t.Fatalf("node_origen esperat nuvol:vps, tinc %v", ent["node_origen"])
	}

	rLease := ca.ok("9x_intent_reclama", map[string]any{
		"recurs":     "docs/pla.md",
		"agent":      "claude",
		"proposit":   "actualitza el pla",
		"ttl_minuts": 30,
	})
	if rLease["concedit"] != true {
		t.Fatalf("lease no concedit: %v", rLease)
	}
	tokA, _ := rLease["token"].(string)
	if len(tokA) < 16 {
		t.Fatalf("token invàlid: %q", tokA)
	}

	// 2. Node A fa pols: publica memòria i resum del lease (sense token) al seu shard .9x.
	pa, err := ca.n.pols(context.Background(), e.bustia, opcions{Bateria: 90})
	if err != nil {
		t.Fatal(err)
	}
	if pa.LeasesPublicats != 1 {
		t.Fatalf("esperava 1 lease publicat, tinc %+v", pa)
	}

	// 3. Node B fa pols: importa la memòria compartida i detecta el lease remot.
	pb, err := cb.n.pols(context.Background(), e.bustia, opcions{Bateria: 90})
	if err != nil {
		t.Fatal(err)
	}
	if pb.MemoriaSincronitzada != 1 || pb.LeasesRemots != 1 {
		t.Fatalf("sync esperat (mem=1, remots=1), tinc %+v", pb)
	}

	// 4. Node B llegeix la memòria compartida i veu l'entrada de Node A.
	memB := cb.ok("9x_memoria_llegeix", map[string]any{"prefix": "arquitectura/"})
	entrades := memB["entrades"].([]any)
	if len(entrades) != 1 {
		t.Fatalf("esperava 1 entrada a Node B, tinc %v", memB)
	}
	entB := entrades[0].(map[string]any)
	if entB["valor"] != "sincronitzacio E2E via .9x" || entB["node_origen"] != "nuvol:vps" {
		t.Fatalf("entrada inesperada a Node B: %v", entB)
	}

	// 5. Node B veu el lease remot a 9x_estat, sense token.
	stB := cb.ok("9x_estat", nil)
	stBRaw, _ := json.Marshal(stB)
	if strings.Contains(string(stBRaw), tokA) {
		t.Fatal("9x_estat de Node B filtra el token del lease de Node A")
	}
	leasesB := stB["leases_actius"].([]any)
	if len(leasesB) != 1 {
		t.Fatalf("esperava 1 lease actiu a 9x_estat de Node B, tinc %v", leasesB)
	}
	lb := leasesB[0].(map[string]any)
	if lb["recurs"] != "docs/pla.md" || lb["agent"] != "claude" || lb["node"] != "nuvol:vps" || lb["remot"] != true {
		t.Fatalf("lease remot inesperat a 9x_estat: %v", lb)
	}

	// 6. Node B veu el lease remot i la memòria sincronitzada a /api/estat (Empremta), sense token ni valor.
	resB, err := cb.n.estat(context.Background(), e.bustia)
	if err != nil {
		t.Fatal(err)
	}
	if resB.Versio != versioApp {
		t.Fatalf("versió esperada %q, tinc %q", versioApp, resB.Versio)
	}
	resBRaw, _ := json.Marshal(resB)
	if strings.Contains(string(resBRaw), tokA) {
		t.Fatal("/api/estat filtra el token del lease")
	}
	if strings.Contains(string(resBRaw), "sincronitzacio E2E via .9x") {
		t.Fatal("/api/estat filtra el valor de la memòria compartida")
	}
	if resB.MCP == nil || len(resB.MCP.Leases) != 1 || !resB.MCP.Leases[0].Remot || resB.MCP.Leases[0].Node != "nuvol:vps" {
		t.Fatalf("vista MCP inesperada a Node B: %+v", resB.MCP)
	}
	if resB.MCP.MemoriaEntrades != 1 || len(resB.MCP.MemoriaRecent) != 1 || resB.MCP.MemoriaRecent[0].NodeOrigen != "nuvol:vps" {
		t.Fatalf("memòria recent inesperada a Node B: %+v", resB.MCP)
	}

	// 7. Zero token a cap fitxer de la bústia ni a la carpeta privada de Node B.
	for _, rootDir := range []string{e.bustia, e.casa("b")} {
		err := filepath.WalkDir(rootDir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if bytes.Contains(raw, []byte(tokA)) {
				t.Fatalf("el token del lease apareix a %s", p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// I tampoc dins del JSON desencriptat de la bústia (carrega estat).
	bOpen, estObert, err := cb.n.obreBustia(context.Background(), e.bustia)
	if err != nil {
		t.Fatal(err)
	}
	bOpen.Tanca()
	estRaw, _ := json.Marshal(estObert)
	if strings.Contains(string(estRaw), tokA) {
		t.Fatal("el token del lease viatja dins l'EstatColonia desencriptat")
	}

	// 8. Node B no pot robar el lease actiu (ni amb un altre agent ni amb el mateix nom "claude").
	for _, ag := range []string{"cursor", "claude"} {
		conf := cb.ok("9x_intent_reclama", map[string]any{
			"recurs":   "docs/pla.md",
			"agent":    ag,
			"proposit": "intent de robatori",
		})
		if conf["concedit"] != false || conf["conflicte"] != true || conf["remot"] != true || conf["node"] != "nuvol:vps" {
			t.Fatalf("Node B (%s) hauria de rebre conflicte remot: %v", ag, conf)
		}
	}

	// 9. Node B tampoc no pot alliberar un lease d'un altre node.
	if codi := cb.codi("9x_intent_allibera", map[string]any{"recurs": "docs/pla.md", "agent": "claude", "token": tokA}); codi != errNoTitular {
		t.Fatalf("alliberar lease remot: esperava %s, tinc %s", errNoTitular, codi)
	}

	// 10. Quan el lease caduca (>30 min), Node B ja el pot reclamar.
	ara = ara.Add(31 * time.Minute)
	okB := cb.ok("9x_intent_reclama", map[string]any{
		"recurs":   "docs/pla.md",
		"agent":    "cursor",
		"proposit": "ara ja puc",
	})
	if okB["concedit"] != true || okB["conflicte"] != false {
		t.Fatalf("després de caducar, Node B hauria de poder reclamar: %v", okB)
	}
}

func TestMCPColoniaAlliberamentPropaga(t *testing.T) {
	e := nouEntorn(t)
	e.dos()

	ara := time.Date(2026, 12, 24, 6, 0, 0, 0, time.UTC)
	ca := e.porta("a", true)
	cb := e.porta("b", true)
	ca.n.ara = func() time.Time { return ara }
	cb.n.ara = func() time.Time { return ara }

	r := ca.ok("9x_intent_reclama", map[string]any{"recurs": "codi/a.go", "agent": "claude", "proposit": "refactor"})
	tok := r["token"].(string)
	if _, err := ca.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}
	if _, err := cb.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}

	// Conflicte abans d'alliberar.
	c1 := cb.ok("9x_intent_reclama", map[string]any{"recurs": "codi/a.go", "agent": "grok", "proposit": "prova"})
	if c1["conflicte"] != true {
		t.Fatalf("esperava conflicte abans d'alliberar: %v", c1)
	}

	// Node A allibera amb el seu token i fa pols.
	ca.ok("9x_intent_allibera", map[string]any{"recurs": "codi/a.go", "agent": "claude", "token": tok})
	if _, err := ca.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}
	if _, err := cb.n.pols(context.Background(), e.bustia, opcions{Bateria: 90}); err != nil {
		t.Fatal(err)
	}

	// Node B ja pot reclamar immediatament (el seu shard mai no ha fet eco del lease de Node A).
	c2 := cb.ok("9x_intent_reclama", map[string]any{"recurs": "codi/a.go", "agent": "grok", "proposit": "lliure"})
	if c2["concedit"] != true {
		t.Fatalf("després d'alliberar, Node B hauria de poder reclamar: %v", c2)
	}
}

func TestMCPVersioServidor(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	var out bytes.Buffer
	in := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}` + "\n")
	n, err := obreNode(e.casa("a"), "", &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if code := n.mcpCmd(context.Background(), e.bustia, "", in, &out, &bytes.Buffer{}); code != 0 {
		t.Fatalf("mcpCmd exit %d", code)
	}
	if !strings.Contains(out.String(), `"version":"`+versioApp+`"`) {
		t.Fatalf("esperava versió %s a initialize, tinc: %s", versioApp, out.String())
	}
	if strings.Contains(out.String(), "0.1.2") {
		t.Fatalf("encara apareix 0.1.2: %s", out.String())
	}
}

func TestMCPSyncRebutjaSecretAImport(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	ca := e.porta("a", true)
	est, err := perimetre.NouEstat(ca.n.cfg.Propietari, perimetre.Pressupost{})
	if err != nil {
		t.Fatal(err)
	}
	est.MemoriaMCP = map[string]perimetre.MemoriaMCP{
		"bona":   {Clau: "bona", Valor: "neta", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-24T06:00:00Z", Versio: 1},
		"dolent": {Clau: "dolent", Valor: "xai_"[:3] + "-prova_secreta" + strings.Repeat("C3", 4), Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-24T06:00:00Z", Versio: 1},
	}
	if _, _, _, err := ca.n.sincronitzaMCP(est); err != nil {
		t.Fatal(err)
	}
	m, err := ca.p.carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m.Entrades["dolent"]; ok {
		t.Fatal("sincronitzaMCP ha importat un secret a memoria.json")
	}
	if m.Entrades["bona"].Valor != "neta" {
		t.Fatalf("l'entrada bona no s'ha importat: %+v", m.Entrades)
	}
}
