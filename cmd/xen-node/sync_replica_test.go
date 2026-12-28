//go:build !js

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func desaSnapSignat(t *testing.T, n *node, syncDir, folderID string, snap instantaniaReplica) {
	t.Helper()
	clau, err := n.carregaClauReplica()
	if err != nil {
		t.Fatal(err)
	}
	can, err := jsonCanonic(snap.Payload)
	if err != nil {
		can = snap.Payload
	}
	snap.Payload = can
	snap.SHA256 = hashPayload(can)
	if snap.HMAC == "" {
		snap.HMAC = hmacInstantania(clau, snap.DeviceID, snap.Revisio, snap.CreatEl, can)
	}
	dir := filepath.Join(syncDir, carpetaReplica, folderID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.MarshalIndent(snap, "", "  ")
	if err := escriuAtomicPrivat(filepath.Join(dir, "snapshot.json"), raw); err != nil {
		t.Fatal(err)
	}
}

func TestCamiSyncValidRebutjaArrels(t *testing.T) {
	for _, p := range []string{"", "/", `C:\`, "relatiu", "/no/existeix/enlloc-9xadn", "/etc", "/usr", "/bin"} {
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
	if err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("fitxer: %v %+v", err, fi)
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
	altre := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	pay := payloadReplica{Organismes: []organismeReplica{{ID: "multi-llm-context", Nom: "X", Missio: "m", Estat: "actiu", ActualitzatEl: "2026-12-28T00:00:00Z"}}}
	rawPay, _ := json.Marshal(pay)
	can, _ := jsonCanonic(rawPay)
	snap := instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "altre", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: can}
	desaSnapSignat(t, o.n, syncDir, altre, snap)
	n, err := o.n.importaRepliquesAutoritzades()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("no havia d'importar un dispositiu no autoritzat: %d", n)
	}
	if err := o.n.autoritzaDispositiu(altre, "altre", true); err != nil {
		t.Fatal(err)
	}
	snap.SHA256 = "00" + strings.Repeat("a", 62)
	snap.HMAC = ""
	desaSnapSignat(t, o.n, syncDir, altre, snap)
	// desaSnapSignat recalcula SHA256; manipulem després.
	cami := filepath.Join(syncDir, carpetaReplica, altre, "snapshot.json")
	raw, _ := os.ReadFile(cami)
	var escrit instantaniaReplica
	_ = json.Unmarshal(raw, &escrit)
	escrit.SHA256 = "00" + escrit.SHA256[2:]
	raw, _ = json.Marshal(escrit)
	_ = os.WriteFile(cami, raw, 0o600)
	n, err = o.n.importaRepliquesAutoritzades()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("checksum manipulat: %d", n)
	}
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
	snap := instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "pc-b", Revisio: 2, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay}
	desaSnapSignat(t, o.n, syncDir, altre, snap)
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
	// P2: el mateix conflicte no es duplica.
	snap.Revisio = 3
	desaSnapSignat(t, o.n, syncDir, altre, snap)
	_, _ = o.n.importaRepliquesAutoritzades()
	conf2 := o.n.carregaConflictes()
	if len(conf2.Conflictes) != len(conf.Conflictes) {
		t.Fatalf("conflicte duplicat: %d -> %d", len(conf.Conflictes), len(conf2.Conflictes))
	}
}

func TestReplicaAPICarpeta(t *testing.T) {
	o := nouEntornOrg(t)
	if code, body := o.post("/api/replica", `{"carpeta":"/"}`); code == 200 {
		t.Fatalf("arrel: %d %s", code, body)
	}
	if code, body := o.post("/api/replica", `{"carpeta":"/etc"}`); code == 200 {
		t.Fatalf("/etc: %d %s", code, body)
	}
	dir := t.TempDir()
	raw, _ := json.Marshal(map[string]string{"carpeta": dir})
	if code, body := o.post("/api/replica", string(raw)); code != 200 {
		t.Fatalf("carpeta: %d %s", code, body)
	}
	code, body := o.get("/api/replica")
	if code != 200 || !containsStr(body, "device_id") {
		t.Fatalf("get: %d %s", code, body)
	}
	if strings.Contains(body, "hmac") || strings.Contains(strings.ToLower(body), "clau") {
		t.Fatalf("la vista no pot exposar la clau: %s", body)
	}
}

func TestReplicaNotaInvalidaRebutjada(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	reg, _ := o.n.carregaOrganismes()
	loc := trobaOrganisme(reg, reg.ActiuID)
	altre := "cccccccc-dddd-4eee-8fff-000000000001"
	if err := o.n.autoritzaDispositiu(altre, "pc-c", true); err != nil {
		t.Fatal(err)
	}
	notes := []entradaMemoria{
		{Clau: "mala\nclau", Valor: "x", Autor: "replica"},
		{Clau: "massa-gran", Valor: strings.Repeat("a", 200<<10), Autor: "replica"},
		{Clau: "secret", Valor: "ghp_" + strings.Repeat("a", 36), Autor: "replica"},
		{Clau: "humana", Valor: "no", Autor: autorHuma, NomesLectura: true},
	}
	pay := payloadReplica{Organismes: []organismeReplica{{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl,
		Notes: notes,
	}}}
	rawPay, _ := json.Marshal(pay)
	snap := instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "pc-c", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay}
	desaSnapSignat(t, o.n, syncDir, altre, snap)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 1 {
		t.Fatalf("import: %d %v", n, err)
	}
	p := &portaMCP{n: o.n, ambit: loc.ID}
	mem, err := p.carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"mala\nclau", "massa-gran", "secret", "humana"} {
		if _, ok := mem.Entrades[k]; ok {
			t.Errorf("nota rebutjada escrita: %q", k)
		}
	}
}

func TestReplicaHMACFalsIReplay(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	reg, _ := o.n.carregaOrganismes()
	loc := trobaOrganisme(reg, reg.ActiuID)
	altre := "dddddddd-eeee-4fff-8000-000000000002"
	if err := o.n.autoritzaDispositiu(altre, "pc-d", true); err != nil {
		t.Fatal(err)
	}
	pay := payloadReplica{Organismes: []organismeReplica{{ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl}}}
	rawPay, _ := json.Marshal(pay)
	snap := instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "pc-d", Revisio: 4, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay, HMAC: strings.Repeat("ab", 32)}
	dir := filepath.Join(syncDir, carpetaReplica, altre)
	_ = os.MkdirAll(dir, 0o700)
	raw, _ := json.Marshal(snap)
	_ = os.WriteFile(filepath.Join(dir, "snapshot.json"), raw, 0o600)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("HMAC fals havia de fallar: %d %v", n, err)
	}
	snap.HMAC = ""
	desaSnapSignat(t, o.n, syncDir, altre, snap)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 1 {
		t.Fatalf("primera importació: %d %v", n, err)
	}
	// Replay de la mateixa revisió.
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("replay havia de fallar: %d %v", n, err)
	}
	// Spoof: carpeta autoritzada però device_id diferent.
	snap.DeviceID = "eeeeeeee-ffff-4000-8000-000000000003"
	snap.Revisio = 9
	snap.HMAC = ""
	desaSnapSignat(t, o.n, syncDir, altre, snap)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("device_id spoof: %d %v", n, err)
	}
}

func TestReplicaSymlinkFora(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	fora := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(syncDir, carpetaReplica)
	_ = os.RemoveAll(base)
	if err := os.Symlink(fora, base); err != nil {
		t.Fatal(err)
	}
	if err := o.n.escriuInstantaniaReplica(); err == nil {
		t.Fatal("havia de rebutjar 9xadn-replica com a symlink")
	}
	if _, err := os.Stat(filepath.Join(fora, "snapshot.json")); err == nil {
		t.Fatal("no s'havia d'escriure fora")
	}
	ents, _ := os.ReadDir(fora)
	if len(ents) != 0 {
		t.Fatalf("s'ha escrit fora: %v", ents)
	}
}
