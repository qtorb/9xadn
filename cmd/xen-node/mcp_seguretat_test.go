//go:build !js

package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/qtorb/9xadn/perimetre"
)

func TestMCPSyncPreservaMemoriaLocalIFutur(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	ca := e.porta("a", true)
	araT := time.Date(2026, 12, 24, 6, 0, 0, 0, time.UTC)
	ca.n.ara = func() time.Time { return araT }

	// 1000 entrades locals antigues.
	local := &fitxerMemoriaJSON{Versio: versioMCP, Entrades: map[string]entradaMemoria{}}
	for i := 0; i < perimetre.MaxMemoriaMCP; i++ {
		k := fmt.Sprintf("local/%04d", i)
		local.Entrades[k] = entradaMemoria{Clau: k, Valor: "meu", Autor: "claude", NodeOrigen: ca.n.cfg.Node, Actualitzat: "2026-12-20T06:00:00Z", Versio: 1}
	}
	// Una entrada local amb secret: sí que s'ha de descartar.
	local.Entrades["local/secret"] = entradaMemoria{Clau: "local/secret", Valor: "ghp_" + "prova_secreta" + strings.Repeat("A1", 4), Autor: "claude", Actualitzat: "2026-12-20T06:00:00Z", Versio: 1}
	if err := desaJSON(ca.n.casa, fitxerMemoria, local); err != nil {
		t.Fatal(err)
	}

	est, err := perimetre.NouEstat(ca.n.cfg.Propietari, perimetre.Pressupost{})
	if err != nil {
		t.Fatal(err)
	}
	est.MemoriaMCP = map[string]perimetre.MemoriaMCP{}
	// 50 entrades remotes recents que omplirien el límit, i una al futur.
	for i := 0; i < 50; i++ {
		k := fmt.Sprintf("remot/%04d", i)
		est.MemoriaMCP[k] = perimetre.MemoriaMCP{Clau: k, Valor: "seu", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-24T05:59:00Z", Versio: 1}
	}
	est.MemoriaMCP["remot/futur"] = perimetre.MemoriaMCP{Clau: "remot/futur", Valor: "futur", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2099-01-01T00:00:00Z", Versio: 1}
	est.MemoriaMCP["local/0000"] = perimetre.MemoriaMCP{Clau: "local/0000", Valor: "segrestat", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "9999-01-01T00:00:00Z", Versio: 9}

	if _, _, _, err := ca.n.sincronitzaMCP(est); err != nil {
		t.Fatal(err)
	}
	m, err := ca.p.carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < perimetre.MaxMemoriaMCP; i++ {
		k := fmt.Sprintf("local/%04d", i)
		if _, ok := m.Entrades[k]; !ok {
			t.Fatalf("entrada local %s esborrada de memoria.json", k)
		}
	}
	if m.Entrades["local/0000"].Valor != "meu" {
		t.Fatalf("una entrada remota al futur ha sobreescrit la local: %+v", m.Entrades["local/0000"])
	}
	if _, ok := m.Entrades["local/secret"]; ok {
		t.Fatal("l'entrada local amb secret no s'ha descartat")
	}
	if _, ok := m.Entrades["remot/futur"]; ok {
		t.Fatal("entrada remota al futur importada")
	}
	for k := range m.Entrades {
		if strings.HasPrefix(k, "remot/") {
			t.Fatalf("entrada remota %s importada tot i que la memòria local ja és plena", k)
		}
	}
}

func TestMCPSyncImportaRemotDinsMarge(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	ca := e.porta("a", true)
	araT := time.Date(2026, 12, 24, 6, 0, 0, 0, time.UTC)
	ca.n.ara = func() time.Time { return araT }
	est, _ := perimetre.NouEstat(ca.n.cfg.Propietari, perimetre.Pressupost{})
	est.MemoriaMCP = map[string]perimetre.MemoriaMCP{
		"marge":  {Clau: "marge", Valor: "ok", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-24T06:04:00Z", Versio: 1},
		"futur":  {Clau: "futur", Valor: "no", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-24T06:06:00Z", Versio: 1},
		"sha":    {Clau: "sha", Valor: "no", Autor: "grok", NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-24T06:00:00Z", Versio: 1, SHA256: "ghp_" + strings.Repeat("a", 60)},
		"autorS": {Clau: "autorS", Valor: "no", Autor: "sk-" + "prova" + strings.Repeat("A1", 8), NodeOrigen: "dispositiu:mac", Actualitzat: "2026-12-24T06:00:00Z", Versio: 1},
	}
	if _, _, _, err := ca.n.sincronitzaMCP(est); err != nil {
		t.Fatal(err)
	}
	m, err := ca.p.carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	if m.Entrades["marge"].Valor != "ok" {
		t.Fatalf("entrada dins del marge no importada: %+v", m.Entrades)
	}
	for _, k := range []string{"futur", "sha", "autorS"} {
		if _, ok := m.Entrades[k]; ok {
			t.Fatalf("entrada remota no vàlida %s importada", k)
		}
	}
}

func TestMCPLeaseRemotEternNoBloqueja(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	araT := time.Date(2026, 12, 24, 6, 0, 0, 0, time.UTC)
	cb := e.porta("b", true)
	cb.n.ara = func() time.Time { return araT }
	for _, cad := range []string{"mai", "9999-12-31T23:59:59Z", "2026-12-24T12:00:00Z"} {
		est, _ := perimetre.NouEstat(cb.n.cfg.Propietari, perimetre.Pressupost{})
		est.LeasesMCP = map[string]perimetre.ResumLeaseMCP{
			"docs/pla.md": {Recurs: "docs/pla.md", Agent: "claude", Node: "nuvol:vps", Proposit: "x", Caduca: cad, Actualitzat: "2026-12-24T06:00:00Z"},
		}
		if remots := perimetre.PodaLeasesMCP(est.LeasesMCP, ara(araT)); len(remots) != 0 {
			t.Fatalf("lease remot amb caduca %q no podat: %+v", cad, remots)
		}
	}
}
