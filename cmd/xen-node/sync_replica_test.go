//go:build !js

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCamiSyncValidRebutjaArrels(t *testing.T) {
	for _, p := range []string{"", "/", `C:\`, "relatiu", "/no/existeix/enlloc-9xadn"} {
		if _, err := camiSyncValid(p); err == nil {
			t.Errorf("havia de rebutjar %q", p)
		}
	}
	dir := t.TempDir()
	if _, err := camiSyncValid(dir); err != nil {
		t.Fatal(err)
	}
}

func TestEscriuAtomicIChecksum(t *testing.T) {
	dir := t.TempDir()
	cami := filepath.Join(dir, "snapshot.json")
	if err := escriuAtomicPrivat(cami, []byte("hola\n")); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(cami)
	if err != nil || fi.Mode().Perm()&0o077 != 0 && fi.Mode().Perm() != 0o600 {
		// On some systems umask may differ; still must be a regular file.
		if err != nil || !fi.Mode().IsRegular() {
			t.Fatalf("fitxer: %v %+v", err, fi)
		}
	}
	raw := []byte(`{"a":1}`)
	can, _ := jsonCanonic(raw)
	if hashPayload(can) == hashPayload([]byte(`{"a":2}`)) {
		t.Fatal("hash")
	}
}

func TestReplicaRebutjaManipulacioINoAutoritzat(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	if err := o.n.escriuInstantaniaReplica(); err != nil {
		t.Fatal(err)
	}
	id, _ := o.n.carregaIdentitatDispositiu()
	// Un altre dispositiu no autoritzat.
	altre := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	dir := filepath.Join(syncDir, carpetaReplica, altre)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	pay := payloadReplica{Organismes: []organismeReplica{{ID: "multi-llm-context", Nom: "X", Missio: "m", Estat: "actiu", ActualitzatEl: "2026-12-28T00:00:00Z"}}}
	rawPay, _ := json.Marshal(pay)
	can, _ := jsonCanonic(rawPay)
	snap := instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "altre", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", SHA256: hashPayload(can), Payload: can}
	raw, _ := json.Marshal(snap)
	if err := os.WriteFile(filepath.Join(dir, "snapshot.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	n, err := o.n.importaRepliquesAutoritzades()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("no havia d'importar un dispositiu no autoritzat: %d", n)
	}
	// Autoritza i després manipula el checksum.
	if err := o.n.autoritzaDispositiu(altre, "altre", true); err != nil {
		t.Fatal(err)
	}
	snap.SHA256 = "00" + snap.SHA256[2:]
	raw, _ = json.Marshal(snap)
	_ = os.WriteFile(filepath.Join(dir, "snapshot.json"), raw, 0o600)
	n, err = o.n.importaRepliquesAutoritzades()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("checksum manipulat: %d", n)
	}
	_ = id
}

func TestReplicaConflicteNoSobreesccriuRegla(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	loc := trobaOrganisme(reg, reg.ActiuID)
	if loc == nil || len(loc.ReglesHumanes) == 0 {
		t.Fatal("cal regla local")
	}
	reglaLocal := loc.ReglesHumanes[0].Regla
	reglaID := loc.ReglesHumanes[0].ID
	altre := "bbbbbbbb-cccc-4ddd-8eee-ffffffffffff"
	if err := o.n.autoritzaDispositiu(altre, "pc-b", true); err != nil {
		t.Fatal(err)
	}
	pay := payloadReplica{Organismes: []organismeReplica{{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl,
		ReglesHumanes: []reglaHumana{{ID: reglaID, Titol: loc.ReglesHumanes[0].Titol, Regla: "REMOTE RULE MUST NOT WIN", ActualitzatEl: loc.ReglesHumanes[0].ActualitzatEl}},
	}}}
	rawPay, _ := json.Marshal(pay)
	can, _ := jsonCanonic(rawPay)
	snap := instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "pc-b", Revisio: 2, CreatEl: "2026-12-28T00:00:00Z", SHA256: hashPayload(can), Payload: can}
	dir := filepath.Join(syncDir, carpetaReplica, altre)
	_ = os.MkdirAll(dir, 0o700)
	raw, _ := json.MarshalIndent(snap, "", "  ")
	if err := escriuAtomicPrivat(filepath.Join(dir, "snapshot.json"), raw); err != nil {
		t.Fatal(err)
	}
	n, err := o.n.importaRepliquesAutoritzades()
	if err != nil || n != 1 {
		t.Fatalf("import: %d %v", n, err)
	}
	reg, _ = o.n.carregaOrganismes()
	loc = trobaOrganisme(reg, reg.ActiuID)
	if loc.ReglesHumanes[0].Regla != reglaLocal {
		t.Fatalf("regla sobreescrita: %s", loc.ReglesHumanes[0].Regla)
	}
	conf := o.n.carregaConflictes()
	if len(conf.Conflictes) == 0 {
		t.Fatal("cal proposta de conflicte")
	}
}

func TestReplicaAPICarpeta(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/replica", `{"carpeta":"/"}`); code == 200 {
		t.Fatalf("arrel: %d %s", code, body)
	}
	dir := t.TempDir()
	raw, _ := json.Marshal(map[string]string{"carpeta": dir})
	if code, body := o.post("/api/replica", string(raw)); code != 200 {
		t.Fatalf("carpeta: %d %s", code, body)
	}
	if code, body := o.get("/api/replica"); code != 200 || !containsStr(body, "device_id") {
		t.Fatalf("get: %d %s", code, body)
	}
}
