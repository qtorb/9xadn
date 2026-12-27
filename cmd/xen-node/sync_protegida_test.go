package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/qtorb/9xadn/perimetre"
)

// historialDe llegeix l'historial de memòria d'un organisme concret.
func historialDe(t *testing.T, n *node, id string) []versioMemoria {
	t.Helper()
	abans := n.ambitHist
	n.ambitHist = id
	defer func() { n.ambitHist = abans }()
	f, err := n.carregaHistorial()
	if err != nil {
		t.Fatal(err)
	}
	return f.Entrades
}

// Una nota protegida que ja és a tots dos ordinadors rep els canvis que la
// persona fa des del panell de l'altre, i cap altre canvi.
func TestNotaProtegidaEntreDosOrdinadors(t *testing.T) {
	for _, cas := range []struct {
		nom     string
		inicial bool
	}{{"organisme inicial", true}, {"un altre organisme", false}} {
		t.Run(cas.nom, func(t *testing.T) {
			e, ca, cb := dosNodes(t)
			hora := time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)
			ca.n.ara = func() time.Time { return hora }
			cb.n.ara = func() time.Time { return hora }
			org := organismeInicial
			if !cas.inicial {
				var err error
				if org, err = ca.n.creaOrganisme("Client B", "Missió", ""); err != nil {
					t.Fatal(err)
				}
				// L'actiu de B continua sent un altre: l'historial ha d'anar
				// al de l'organisme de la nota.
			}
			sincronitza := func() { t.Helper(); pols(t, e, ca, cb, ca, cb) }
			panell := func(c *mcpClient, p peticioMemoria) {
				t.Helper()
				if err := c.n.activaOrganisme(org); err != nil {
					t.Fatal(err)
				}
				if err := c.n.canviaMemoriaPanell(p); err != nil {
					t.Fatal(err)
				}
				if err := c.n.activaOrganisme(organismeInicial); err != nil {
					t.Fatal(err)
				}
			}
			// Fora de l'organisme inicial, la còpia que viatja és la de l'ordinador
			// que ha canviat l'organisme per última vegada: es toca la missió
			// perquè la prova sigui sobre la nota i no sobre aquesta tria.
			toca := func(c *mcpClient) {
				t.Helper()
				if cas.inicial {
					return
				}
				if err := c.n.editaOrganisme(canvisOrganisme{ID: org, Missio: ptr("Missió " + ara(hora))}); err != nil {
					t.Fatal(err)
				}
			}
			comprova := func(quan string, c *mcpClient, valor string) {
				t.Helper()
				if x := memoriaDe(t, c.n, org)["regles/to"]; x.Valor != valor || !x.NomesLectura || x.Autor != autorHuma {
					t.Fatalf("%s: vull %q protegida i de la persona, tinc %+v", quan, valor, x)
				}
			}

			panell(ca, peticioMemoria{Accio: "crea", Clau: "regles/to", Valor: ptr("v1")})
			sincronitza()
			comprova("nota nova a B", cb, "v1")

			// La persona l'edita a A: arriba a B, i B en guarda la versió anterior.
			hora = hora.Add(time.Minute)
			panell(ca, peticioMemoria{Accio: "edita", Clau: "regles/to", Valor: ptr("v2")})
			toca(ca)
			sincronitza()
			comprova("editada a A, vista a B", cb, "v2")
			h := historialDe(t, cb.n, org)
			if len(h) != 1 || h[0].Valor != "v1" || !h[0].NomesLectura {
				t.Fatalf("B no ha guardat una sola vegada la versió anterior: %+v", h)
			}
			if !cas.inicial && len(historialDe(t, cb.n, organismeInicial)) != 0 {
				t.Fatal("la versió anterior ha anat a l'historial d'un altre organisme")
			}

			// I en l'altre sentit.
			hora = hora.Add(time.Minute)
			panell(cb, peticioMemoria{Accio: "edita", Clau: "regles/to", Valor: ptr("v3")})
			toca(cb)
			sincronitza()
			comprova("editada a B, vista a A", ca, "v3")

			// Un assistent de B no la pot canviar, digui el nom que digui.
			for _, agent := range []string{"claude", autorHuma} {
				hora = hora.Add(time.Minute)
				if codi := cb.codi("9x_memoria_desa", map[string]any{"clau": "regles/to", "valor": "de la IA", "agent": agent, "organisme": org}); codi != errNomesLectura {
					t.Fatalf("agent %q: codi %q", agent, codi)
				}
			}
			sincronitza()
			comprova("després dels intents de la IA", ca, "v3")

			// Si a B la nota no és protegida, un assistent hi pot escriure
			// (també fent-se dir «huma»), però no arriba a la protegida d'A.
			hora = hora.Add(time.Minute)
			panell(cb, peticioMemoria{Accio: "edita", Clau: "regles/to", NomesLectura: ptr(false)})
			cb.ok("9x_memoria_desa", map[string]any{"clau": "regles/to", "valor": "de la IA", "agent": autorHuma, "organisme": org})
			toca(cb)
			sincronitza()
			comprova("versió de la IA sense protecció", ca, "v3")
		})
	}
}

func TestVersioDelPropietari(t *testing.T) {
	local := entradaMemoria{Clau: "k", Valor: "local", Autor: autorHuma, NomesLectura: true, Actualitzat: "2026-12-27T08:00:00Z"}
	bona := perimetre.MemoriaMCP{Clau: "k", Valor: "nova", Autor: autorHuma, NomesLectura: true, Actualitzat: "2026-12-27T08:01:00Z"}
	if !versioDelPropietari(local, bona) {
		t.Fatal("la versió nova de la persona s'ha d'acceptar")
	}
	for nom, canvia := range map[string]func(*perimetre.MemoriaMCP){
		"sense protecció":      func(x *perimetre.MemoriaMCP) { x.NomesLectura = false },
		"escrita per una IA":   func(x *perimetre.MemoriaMCP) { x.Autor = "claude" },
		"sense autor":          func(x *perimetre.MemoriaMCP) { x.Autor = "" },
		"igual d'antiga":       func(x *perimetre.MemoriaMCP) { x.Actualitzat = local.Actualitzat },
		"més antiga":           func(x *perimetre.MemoriaMCP) { x.Actualitzat = "2026-12-27T07:59:00Z" },
		"amb hora no vàlida":   func(x *perimetre.MemoriaMCP) { x.Actualitzat = "demà" },
		"igual, un altre node": func(x *perimetre.MemoriaMCP) { x.Actualitzat, x.NodeOrigen = local.Actualitzat, "zzz" },
	} {
		x := bona
		canvia(&x)
		if versioDelPropietari(local, x) {
			t.Errorf("%s: no s'havia d'acceptar", nom)
		}
	}
}

// Si la versió anterior no es pot guardar, la nota protegida no es toca, i un
// parell no la pot tapar amb una marca futura.
func TestNotaProtegidaNoEsTocaSenseHistorialNiAmbFutur(t *testing.T) {
	_, _, cb := dosNodes(t)
	if err := cb.n.canviaMemoriaPanell(peticioMemoria{Accio: "crea", Clau: "regles/to", Valor: ptr("v1")}); err != nil {
		t.Fatal(err)
	}
	remota := memoriaSyncDe(memoriaDe(t, cb.n, organismeInicial)["regles/to"])
	remota.Valor, remota.SHA256 = "remota", ""
	rep := func(actualitzat string) string {
		t.Helper()
		x := remota
		x.Actualitzat = actualitzat
		e := &perimetre.EstatColonia{MemoriaMCP: map[string]perimetre.MemoriaMCP{x.Clau: x}}
		if _, _, _, err := cb.n.sincronitzaMCP(e); err != nil {
			t.Fatal(err)
		}
		return memoriaDe(t, cb.n, organismeInicial)["regles/to"].Valor
	}
	ara1 := ara(cb.n.ara().Add(time.Minute))
	if v := rep(ara(cb.n.ara().Add(24 * time.Hour))); v != "v1" {
		t.Fatalf("acceptada una versió del futur: %q", v)
	}
	cami := filepath.Join(cb.n.casa, fitxerHistorial)
	if err := os.WriteFile(cami, []byte("malmès"), 0o600); err != nil {
		t.Fatal(err)
	}
	if v := rep(ara1); v != "v1" {
		t.Fatalf("substituïda sense poder guardar la versió anterior: %q", v)
	}
	if err := os.Remove(cami); err != nil {
		t.Fatal(err)
	}
	if v := rep(ara1); v != "remota" {
		t.Fatalf("amb l'historial bo s'havia d'acceptar: %q", v)
	}
}
