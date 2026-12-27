package main

import (
	"testing"
	"time"
)

// Les notes d'un organisme que no és l'inicial es desen, s'editen i s'esborren
// en qualsevol dels dos ordinadors, sense tocar l'organisme, i arriben a
// l'altre. Abans només viatjaven les de l'ordinador que guanyava l'empat.
func TestNotesDOrganismeArribenEnTotsDosSentits(t *testing.T) {
	e, ca, cb := dosNodes(t)
	hora := time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)
	ca.n.ara = func() time.Time { return hora }
	cb.n.ara = func() time.Time { return hora }
	org, err := ca.n.creaOrganisme("Client B", "Missió", "")
	if err != nil {
		t.Fatal(err)
	}
	pols(t, e, ca, cb, ca, cb)
	desa := func(c *mcpClient, clau, valor string) {
		t.Helper()
		c.ok("9x_memoria_desa", map[string]any{"clau": clau, "valor": valor, "agent": "claude", "organisme": org})
	}
	vull := func(quan string, notes map[string]string) {
		t.Helper()
		pols(t, e, ca, cb, ca, cb)
		for nom, c := range map[string]*mcpClient{"A": ca, "B": cb} {
			m := memoriaDe(t, c.n, org)
			if len(m) != len(notes) {
				t.Errorf("%s: %s té %d notes, vull %d: %+v", quan, nom, len(m), len(notes), m)
			}
			for k, v := range notes {
				if m[k].Valor != v {
					t.Errorf("%s: %s té %q a %q, vull %q", quan, nom, m[k].Valor, k, v)
				}
			}
		}
	}
	esborra := func(c *mcpClient, clau string) {
		t.Helper()
		if err := c.n.activaOrganisme(org); err != nil {
			t.Fatal(err)
		}
		if err := c.n.canviaMemoriaPanell(peticioMemoria{Accio: "esborra", Clau: clau}); err != nil {
			t.Fatal(err)
		}
	}

	hora = hora.Add(time.Minute)
	desa(ca, "nota/a", "v1")
	desa(cb, "nota/b", "v1")
	vull("notes noves als dos costats alhora", map[string]string{"nota/a": "v1", "nota/b": "v1"})
	hora = hora.Add(time.Minute)
	desa(ca, "nota/a", "v2")
	desa(cb, "nota/b", "v2")
	vull("editades cadascuna al seu", map[string]string{"nota/a": "v2", "nota/b": "v2"})
	hora = hora.Add(time.Minute)
	desa(ca, "nota/b", "v3")
	vull("editada a l'altre", map[string]string{"nota/a": "v2", "nota/b": "v3"})
	hora = hora.Add(time.Minute)
	esborra(ca, "nota/a")
	vull("esborrada a A", map[string]string{"nota/b": "v3"})
	hora = hora.Add(time.Minute)
	desa(ca, "nota/c", "v1")
	esborra(cb, "nota/b")
	vull("esborrada a B amb una de nova a A", map[string]string{"nota/c": "v1"})
	hora = hora.Add(time.Minute)
	desa(cb, "nota/a", "torna")
	vull("tornada a crear", map[string]string{"nota/a": "torna", "nota/c": "v1"})
}
