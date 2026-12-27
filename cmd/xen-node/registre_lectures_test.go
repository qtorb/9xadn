//go:build !js

package main

import (
	"context"
	"encoding/json"
	"testing"
)

// Una lectura correcta deixa una sola anotació al registre, i moltes lectures
// no en fan fora les decisions.
func TestLecturesNoFanForaLesDecisions(t *testing.T) {
	o := nouEntornOrg(t)
	c := o.e.porta("b", true)
	c.ok("9x_memoria_desa", map[string]any{"clau": "nota-privada", "valor": "text", "agent": "claude"})
	claude := &portaObservada{p: c.p}
	claude.MCPInicialitzat(json.RawMessage(`{"name":"claude-ai"}`))
	llegeix := func(vegades int, args string) {
		t.Helper()
		for i := 0; i < vegades; i++ {
			if r := claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(args)); r.Error {
				t.Fatalf("llegeix: %+v", r)
			}
		}
	}
	registre := func() (lectures []decisioHarness, altres int) {
		t.Helper()
		f, err := c.n.carregaHarness()
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decisions {
			if d.Eina == "9x_memoria_llegeix" {
				lectures = append(lectures, d)
			} else {
				altres++
			}
		}
		return lectures, altres
	}

	llegeix(maxHarnessEntr+10, `{"clau":"nota-privada"}`)
	l, altres := registre()
	if altres != 1 {
		t.Fatalf("les lectures han fet fora la decisió de desar: %d", altres)
	}
	if len(l) != 1 || l[0].Agent != "claude" || l[0].Regla != reglaLecturaSenseLimits || l[0].Detall != "" {
		t.Fatalf("lectures sense límits: %+v", l)
	}

	// Amb límits que no treuen res, també queda anotat qui ha llegit, un cop.
	if code, body := desaAcces(t, o, organismeInicial, map[string]any{assistentClaude: map[string]any{"amaga_correus": true}}); code != 200 {
		t.Fatalf("edita: %d %s", code, body)
	}
	llegeix(5, `{}`)
	if l, _ = registre(); len(l) != 2 || l[1].Agent != "claude" || l[1].Regla != reglaOK || l[1].Detall != "" {
		t.Fatalf("lectures amb límits sense efecte: %+v", l)
	}

	// Una lectura denegada continua sent una decisió.
	if r := claude.Call(context.Background(), "9x_memoria_llegeix", json.RawMessage(`{"prefix":7}`)); !r.Error {
		t.Fatal("esperava error d'arguments")
	}
	if l, _ = registre(); len(l) != 3 || l[2].Resultat != resDenegat {
		t.Fatalf("lectura denegada: %+v", l)
	}
}
