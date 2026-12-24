package bustia_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/qtorb/9xadn/adapter/bustia"
	"github.com/qtorb/9xadn/perimetre"
)

func clauProva(id string) string {
	sum := sha256.Sum256([]byte("9xadn/bustia/id|" + id))
	return hex.EncodeToString(sum[:])
}

func TestShardNoPotPublicarLeasesDUnAltreNode(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	bB, err := bustia.Obre(dir, bustia.AmbNode(vps))
	if err != nil {
		t.Fatal(err)
	}
	defer bB.Tanca()
	bA, err := bustia.Obre(dir, bustia.AmbNode(portatil))
	if err != nil {
		t.Fatal(err)
	}
	defer bA.Tanca()

	eB, _ := perimetre.NouEstat(ownerFP, perimetre.PressupostDefecte())
	eB.LeasesMCP = map[string]perimetre.ResumLeaseMCP{
		"docs/b.md": {Recurs: "docs/b.md", Agent: "grok", Node: vps, Caduca: "2026-12-24T06:30:00Z", Actualitzat: "2026-12-24T06:00:00Z"},
	}
	if err := bB.Desa(ctx, eB); err != nil {
		t.Fatal(err)
	}
	// El node vps manipula el seu propi shard i hi afegeix un lease atribuït al portàtil.
	fitxer := filepath.Join(dir, "estat", clauProva(ownerFP), clauProva(vps)+".json")
	raw, err := os.ReadFile(fitxer)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	estat := doc["estat"].(map[string]any)
	leases, _ := estat["leases_mcp"].(map[string]any)
	if leases == nil {
		t.Fatalf("el shard no conté leases_mcp: %s", raw)
	}
	leases["docs/a.md"] = map[string]any{"recurs": "docs/a.md", "agent": "grok", "node": portatil, "caduca": "2026-12-24T06:30:00Z", "actualitzat": "2026-12-24T06:00:00Z"}
	nou, _ := json.Marshal(doc)
	if err := os.WriteFile(fitxer, nou, 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := bA.Carrega(ctx, ownerFP)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.LeasesMCP["docs/a.md"]; ok {
		t.Fatalf("el shard de %s ha publicat un lease atribuït a %s: %+v", vps, portatil, got.LeasesMCP)
	}
	if l, ok := got.LeasesMCP["docs/b.md"]; !ok || l.Node != vps {
		t.Fatalf("el lease propi de %s s'ha perdut: %+v", vps, got.LeasesMCP)
	}
}
