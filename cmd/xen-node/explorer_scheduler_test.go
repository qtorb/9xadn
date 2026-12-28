//go:build !js

package main

import (
	"context"
	"strconv"
	"testing"
	"time"
)

func TestHashWebAuditIgnoraTTFB(t *testing.T) {
	mk := func(ms int) map[string]any {
		return map[string]any{"web": map[string]any{
			"punts": []any{map[string]any{"id": "speed", "estat": "pass", "detall": "ttfb_ms=" + strconv.Itoa(ms) + " html_kb=1.2 status=200"}},
		}}
	}
	h1, _, err := hashTroballes(mk(12))
	if err != nil {
		t.Fatal(err)
	}
	h2, _, _ := hashTroballes(mk(840))
	if h1 != h2 {
		t.Fatalf("ttfb_ms no havia d'alterar el hash: %s %s", h1, h2)
	}
}

func TestHashTroballesIgnoraDurada(t *testing.T) {
	mk := func(ms int) map[string]any {
		return map[string]any{"wifi": map[string]any{"nivell": "ok", "ssid": "Casa", "durada_ms": ms}}
	}
	h1, _, err := hashTroballes(mk(10))
	if err != nil {
		t.Fatal(err)
	}
	h2, _, _ := hashTroballes(mk(99))
	h3, _, _ := hashTroballes(mk(3))
	if h1 != h2 || h2 != h3 {
		t.Fatalf("durada_ms no havia d'alterar el hash: %s %s %s", h1, h2, h3)
	}
}

func TestAturaTotAturaBucles(t *testing.T) {
	o := nouEntornOrg(t)
	o.n.bustiaFons = o.e.bustia
	if o.n.aturaTotActiu() {
		t.Fatal("no hauria d'estar aturat")
	}
	if code, body := o.post("/api/atura-tot", `{}`); code != 200 {
		t.Fatalf("atura-tot: %d %s", code, body)
	}
	if !o.n.aturaTotActiu() {
		t.Fatal("Atura tot havia d'activar-se")
	}
	if _, err := o.n.exploraOrganisme(context.Background(), "multi-llm-context", nouMotorExplora(o.n)); err == nil {
		t.Fatal("exploració havia d'aturar-se")
	}
	if err := o.n.configuraCarpetaReplica(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := o.n.sincronitzaReplica(); err == nil {
		t.Fatal("rèplica havia d'aturar-se")
	}
}

func TestHashTroballesDedup(t *testing.T) {
	a := map[string]any{"b": 1, "a": "x"}
	b := map[string]any{"a": "x", "b": 1}
	ha, _, err := hashTroballes(a)
	if err != nil {
		t.Fatal(err)
	}
	hb, _, err := hashTroballes(b)
	if err != nil {
		t.Fatal(err)
	}
	if ha != hb || len(ha) != 64 {
		t.Fatalf("hash %s %s", ha, hb)
	}
	hc, _, _ := hashTroballes(map[string]any{"a": "y"})
	if hc == ha {
		t.Fatal("hash havia de canviar")
	}
}

func TestClampIntervalExplora(t *testing.T) {
	if clampIntervalExplora(0) != 60 || clampIntervalExplora(1) != 5 || clampIntervalExplora(2000) != 1440 {
		t.Fatal("clamp")
	}
}

func TestExploraNoSolapaICanvi(t *testing.T) {
	o := nouEntornOrg(t)
	raw := `{
	  "format":"9xadn-organism-template","schema_version":1,
	  "organism":{"nom":"Def","missio":"m","plantilla_origen":"imported","regles_humanes":[{"regla":"Keep local rules."}],
	  "execucio":{"versio":1,"dominis_autoritzats":[],
	    "comprovacions":[{"id":"wifi-local","tipus":"wifi_posture","desa_evidencia":true}],
	    "exploracio":{"activa":false,"interval_minuts":60,"comprovacions":["wifi-local"],"canvis_pendents":0}}}}`
	code, body := o.post("/api/organismes/importa", raw)
	if code != 200 {
		t.Fatalf("import: %d %s", code, body)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	id := reg.ActiuID
	org := trobaOrganisme(reg, id)
	if org.Execucio == nil || org.Execucio.Exploracio == nil || org.Execucio.Exploracio.Activa {
		t.Fatal("exploracio importada havia de restar apagada")
	}
	if code, body := o.post("/api/organismes/execucio", `{"id":"`+id+`","actives":true}`); code != 200 {
		t.Fatalf("activar: %d %s", code, body)
	}
	motor := nouMotorExplora(o.n)
	if !motor.provaBloqueig(id) {
		t.Fatal("lock")
	}
	if _, err := o.n.exploraOrganisme(context.Background(), id, motor); err == nil {
		t.Fatal("havia de rebutjar un run solapat")
	}
	motor.allibera(id)

	res, err := o.n.exploraOrganisme(context.Background(), id, motor)
	if err != nil {
		t.Fatal(err)
	}
	if res.Hash == "" || !res.Canvi {
		t.Fatalf("primera baseline: %+v", res)
	}
	res2, err := o.n.exploraOrganisme(context.Background(), id, motor)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Canvi && res2.Hash == res.Hash {
		t.Fatal("el mateix hash no havia de marcar canvi")
	}
	if res2.Hash == res.Hash && res2.Canvi {
		t.Fatal("dedup")
	}
	reg, _ = o.n.carregaOrganismes()
	org = trobaOrganisme(reg, id)
	if org.ReglesHumanes[0].Regla != "Keep local rules." {
		t.Fatal("l'exploracio no pot alterar regles humanes")
	}
	if org.Execucio.Exploracio.CanvisPendents < 1 {
		t.Fatal("cal indicador de canvis")
	}
}

func TestExploracioAPIConfig(t *testing.T) {
	o := nouEntornOrg(t)
	raw := `{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"Def","missio":"m","plantilla_origen":"imported","regles_humanes":[],"execucio":{"versio":1,"dominis_autoritzats":[],"comprovacions":[{"id":"wifi-local","tipus":"wifi_posture","desa_evidencia":true}],"exploracio":{"activa":true,"interval_minuts":60,"comprovacions":["wifi-local"],"canvis_pendents":0}}}}`
	if code, body := o.post("/api/organismes/importa", raw); code != 200 {
		t.Fatalf("import: %d %s", code, body)
	}
	code, body := o.get("/api/explora")
	if code != 200 {
		t.Fatalf("get: %d %s", code, body)
	}
	if !containsAll(body, `"activa":false`) { // import forces off
		t.Fatalf("havia d'estar apagada: %s", body)
	}
	if code, body := o.post("/api/explora/config", `{"activa":true,"interval_minuts":15}`); code != 200 {
		t.Fatalf("config: %d %s", code, body)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !containsStr(s, p) {
			return false
		}
	}
	return true
}

func containsStr(s, p string) bool {
	return len(s) >= len(p) && (s == p || len(p) == 0 || (func() bool {
		for i := 0; i+len(p) <= len(s); i++ {
			if s[i:i+len(p)] == p {
				return true
			}
		}
		return false
	})())
}

func TestOrganismesPerExplorarRespectaInterval(t *testing.T) {
	o := nouEntornOrg(t)
	raw := `{"format":"9xadn-organism-template","schema_version":1,"organism":{"nom":"Def","missio":"m","plantilla_origen":"imported","regles_humanes":[],"execucio":{"versio":1,"dominis_autoritzats":[],"comprovacions":[{"id":"wifi-local","tipus":"wifi_posture","desa_evidencia":true}],"exploracio":{"activa":false,"interval_minuts":60,"comprovacions":["wifi-local"],"canvis_pendents":0}}}}`
	if code, _ := o.post("/api/organismes/importa", raw); code != 200 {
		t.Fatal("import")
	}
	reg, _ := o.n.carregaOrganismes()
	id := reg.ActiuID
	_, _ = o.post("/api/organismes/execucio", `{"id":"`+id+`","actives":true}`)
	act := true
	if err := o.n.canviaExploracio(id, &act, nil, nil); err != nil {
		t.Fatal(err)
	}
	ids := o.n.organismesPerExplorar()
	if len(ids) != 1 {
		t.Fatalf("havia d'explorar: %v", ids)
	}
	_, err := o.n.exploraOrganisme(context.Background(), id, nouMotorExplora(o.n))
	if err != nil {
		t.Fatal(err)
	}
	if ids := o.n.organismesPerExplorar(); len(ids) != 0 {
		t.Fatalf("interval encara no ha passat: %v", ids)
	}
	_ = time.Second
}
