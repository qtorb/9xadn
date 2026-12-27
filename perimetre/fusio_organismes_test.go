package perimetre

import (
	"reflect"
	"testing"
)

func estatOrg(o OrganismeSyncMCP) *EstatColonia {
	return &EstatColonia{Perimetre: Perimetre{Propietari: "p"}, OrganismesMCP: map[string]OrganismeSyncMCP{"o": o}}
}

func notaOrg(clau, valor, quan, node string) MemoriaMCP {
	return MemoriaMCP{Clau: clau, Valor: valor, Autor: "claude", NodeOrigen: node, Actualitzat: quan, Versio: 1}
}

func fusionaOrg(t *testing.T, estats ...*EstatColonia) OrganismeSyncMCP {
	t.Helper()
	m, err := FusionaEstats(estats...)
	if err != nil {
		t.Fatal(err)
	}
	return m.OrganismesMCP["o"]
}

func TestFusionaOrganismesNotaPerNota(t *testing.T) {
	const t1, t2, t3 = "2026-12-27T08:01:00Z", "2026-12-27T08:02:00Z", "2026-12-27T08:03:00Z"
	a := estatOrg(OrganismeSyncMCP{ID: "o", Nom: "Vell", ActualitzatEl: t1, NodeOrigen: "a",
		Memoria:    map[string]MemoriaMCP{"x": notaOrg("x", "nova", t3, "a"), "sols-a": notaOrg("sols-a", "1", t1, "a")},
		Esborrades: map[string]string{"z": t2, "dolenta": "demà"}})
	b := estatOrg(OrganismeSyncMCP{ID: "o", Nom: "Nou", ActualitzatEl: t2, NodeOrigen: "b",
		Memoria:    map[string]MemoriaMCP{"x": notaOrg("x", "vella", t1, "b"), "sols-b": notaOrg("sols-b", "1", t1, "b")},
		Esborrades: map[string]string{"z": t1}})
	ab := fusionaOrg(t, a, b)
	if ab.Nom != "Nou" || ab.Memoria["x"].Valor != "nova" || len(ab.Memoria) != 3 || !reflect.DeepEqual(ab.Esborrades, map[string]string{"z": t2}) {
		t.Fatalf("fusió: %+v", ab)
	}
	if ba := fusionaOrg(t, b, a); !reflect.DeepEqual(ab, ba) {
		t.Fatalf("no commutativa:\n%+v\n%+v", ab, ba)
	}
	if altra := fusionaOrg(t, estatOrg(ab), a, b); !reflect.DeepEqual(ab, altra) {
		t.Fatalf("no idempotent: %+v", altra)
	}
	if len(b.OrganismesMCP["o"].Memoria) != 2 || len(b.OrganismesMCP["o"].Esborrades) != 1 {
		t.Fatal("la fusió ha modificat un estat d'entrada")
	}

	// Una làpida posterior guanya; i si l'organisme es torna a crear, les notes
	// d'un shard anterior a la làpida no ressusciten.
	lapida := estatOrg(OrganismeSyncMCP{ID: "o", Esborrat: true, EsborratEl: t2, NodeOrigen: "c"})
	if x := fusionaOrg(t, a, b, lapida); !x.Esborrat || len(x.Memoria) != 0 {
		t.Fatalf("la làpida havia de guanyar: %+v", x)
	}
	recreat := estatOrg(OrganismeSyncMCP{ID: "o", Nom: "Recreat", ActualitzatEl: t3, NodeOrigen: "c", Memoria: map[string]MemoriaMCP{"n": notaOrg("n", "1", t3, "c")}})
	if x := fusionaOrg(t, a, b, lapida, recreat); x.Nom != "Recreat" || len(x.Memoria) != 1 || x.Esborrades != nil {
		t.Fatalf("han tornat notes de l'organisme esborrat: %+v", x)
	}
}
