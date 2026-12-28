//go:build !js

package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clauProva(t *testing.T) (ed25519.PrivateKey, string) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv, clauPublicaDe(priv)
}

func desaSnapSignat(t *testing.T, priv ed25519.PrivateKey, syncDir, folderID string, snap instantaniaReplica) {
	t.Helper()
	can, err := jsonCanonic(snap.Payload)
	if err != nil {
		can = snap.Payload
	}
	snap.Payload = can
	snap.SHA256 = hashPayload(can)
	if snap.Signatura == "" {
		snap.Signatura = signaInstantania(priv, snap.DeviceID, snap.Revisio, snap.CreatEl, can)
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
	priv, pub := clauProva(t)
	altre := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	pay := payloadReplica{Organismes: []organismeReplica{{ID: "multi-llm-context", Nom: "X", Missio: "m", Estat: "actiu", ActualitzatEl: "2026-12-28T00:00:00Z"}}}
	rawPay, _ := json.Marshal(pay)
	snap := instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "altre", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay}
	desaSnapSignat(t, priv, syncDir, altre, snap)
	n, err := o.n.importaRepliquesAutoritzades()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("no havia d'importar un dispositiu no autoritzat: %d", n)
	}
	if err := o.n.autoritzaDispositiu(altre, "altre", pub, true); err != nil {
		t.Fatal(err)
	}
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
	priv, pub := clauProva(t)
	altre := "bbbbbbbb-cccc-4ddd-8eee-ffffffffffff"
	if err := o.n.autoritzaDispositiu(altre, "pc-b", pub, true); err != nil {
		t.Fatal(err)
	}
	pay := payloadReplica{Organismes: []organismeReplica{{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl,
		ReglesHumanes: []reglaHumana{{ID: reglaID, Titol: loc.ReglesHumanes[0].Titol, Regla: "REMOTE RULE MUST NOT WIN", ActualitzatEl: loc.ReglesHumanes[0].ActualitzatEl}},
	}}}
	rawPay, _ := json.Marshal(pay)
	snap := instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "pc-b", Revisio: 2, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay}
	desaSnapSignat(t, priv, syncDir, altre, snap)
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
	snap.Revisio = 3
	snap.Signatura = ""
	desaSnapSignat(t, priv, syncDir, altre, snap)
	_, _ = o.n.importaRepliquesAutoritzades()
	conf2 := o.n.carregaConflictes()
	if len(conf2.Conflictes) != len(conf.Conflictes) {
		t.Fatalf("conflicte duplicat: %d -> %d", len(conf.Conflictes), len(conf2.Conflictes))
	}
	if err := o.n.resolConflicteReplica(conf.Conflictes[0].ID, "local"); err != nil {
		t.Fatal(err)
	}
	reg, _ = o.n.carregaOrganismes()
	loc = trobaOrganisme(reg, reg.ActiuID)
	if loc.ReglesHumanes[0].Regla != reglaLocal {
		t.Fatal("keep local havia de conservar la regla")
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
	if code != 200 || !containsStr(body, "device_id") || !containsStr(body, "clau_publica") || !containsStr(body, "parell") {
		t.Fatalf("get: %d %s", code, body)
	}
	if strings.Contains(body, "ed25519") && strings.Contains(body, "private") {
		t.Fatalf("la vista no pot exposar la clau privada: %s", body)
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
	priv, pub := clauProva(t)
	altre := "cccccccc-dddd-4eee-8fff-000000000001"
	if err := o.n.autoritzaDispositiu(altre, "pc-c", pub, true); err != nil {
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
	desaSnapSignat(t, priv, syncDir, altre, snap)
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

func TestReplicaSignaturaIReplay(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	if err := o.n.escriuInstantaniaReplica(); err != nil {
		t.Fatal(err)
	}
	ents, err := os.ReadDir(filepath.Join(syncDir, carpetaReplica))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		nom := strings.ToLower(e.Name())
		if strings.Contains(nom, "hmac") || strings.Contains(nom, "clau") || strings.Contains(nom, "ed25519") || strings.HasSuffix(nom, ".clau") {
			t.Fatalf("cap secret a la carpeta de sync: %s", e.Name())
		}
	}
	if _, err := os.Stat(filepath.Join(syncDir, carpetaReplica, "hmac-grup")); err == nil {
		t.Fatal("hmac-grup no pot existir")
	}
	reg, _ := o.n.carregaOrganismes()
	loc := trobaOrganisme(reg, reg.ActiuID)
	priv, pub := clauProva(t)
	altre := "dddddddd-eeee-4fff-8000-000000000002"
	if err := o.n.autoritzaDispositiu(altre, "pc-d", pub, true); err != nil {
		t.Fatal(err)
	}
	pay := payloadReplica{Organismes: []organismeReplica{{ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl}}}
	rawPay, _ := json.Marshal(pay)
	snap := instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "pc-d", Revisio: 4, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay, Signatura: "Zm9yZ2Vk"}
	dir := filepath.Join(syncDir, carpetaReplica, altre)
	_ = os.MkdirAll(dir, 0o700)
	raw, _ := json.Marshal(snap)
	_ = os.WriteFile(filepath.Join(dir, "snapshot.json"), raw, 0o600)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("signatura falsa havia de fallar: %d %v", n, err)
	}
	altraPriv, _ := clauProva(t)
	snap.Signatura = ""
	desaSnapSignat(t, altraPriv, syncDir, altre, snap)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("clau incorrecta havia de fallar: %d %v", n, err)
	}
	snap.Signatura = ""
	desaSnapSignat(t, priv, syncDir, altre, snap)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 1 {
		t.Fatalf("signatura vàlida: %d %v", n, err)
	}
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("replay havia de fallar: %d %v", n, err)
	}
	snap.DeviceID = "eeeeeeee-ffff-4000-8000-000000000003"
	snap.Revisio = 9
	snap.Signatura = ""
	desaSnapSignat(t, priv, syncDir, altre, snap)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("device_id spoof: %d %v", n, err)
	}
}

func TestLlistaDispositiusSaltaSnapshotSimbolic(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	fora := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	altre := "99999999-aaaa-4bbb-8ccc-ddddeeeeffff"
	dir := filepath.Join(syncDir, carpetaReplica, altre)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	extern := filepath.Join(fora, "snapshot.json")
	if err := os.WriteFile(extern, []byte(`{"device_name":"NOM-FORA"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(extern, filepath.Join(dir, "snapshot.json")); err != nil {
		t.Fatal(err)
	}
	for _, d := range o.n.llistaDispositiusVistos() {
		if d.DeviceName == "NOM-FORA" {
			t.Fatal("un snapshot.json simbòlic no pot llegir un nom de fora")
		}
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
	ents, _ := os.ReadDir(fora)
	if len(ents) != 0 {
		t.Fatalf("s'ha escrit fora: %v", ents)
	}
}

func TestReplicaAcceptaConflicteNota(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	reg, _ := o.n.carregaOrganismes()
	loc := trobaOrganisme(reg, reg.ActiuID)
	p := &portaMCP{n: o.n, ambit: loc.ID}
	mem, _ := p.carregaMemoria()
	mem.Entrades["nota-local"] = entradaMemoria{Clau: "nota-local", Valor: "local", Autor: autorHuma, Actualitzat: "2026-12-28T00:00:00Z", Versio: 1, SHA256: hashPayload([]byte("local"))}
	_ = desaJSON(o.n.casa, fitxerMemoriaDe(loc.ID, "memoria"), mem)
	priv, pub := clauProva(t)
	altre := "ffffffff-0000-4000-8000-000000000004"
	if err := o.n.autoritzaDispositiu(altre, "pc-e", pub, true); err != nil {
		t.Fatal(err)
	}
	pay := payloadReplica{Organismes: []organismeReplica{{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl,
		Notes: []entradaMemoria{{Clau: "nota-local", Valor: "remot", Autor: "replica"}},
	}}}
	rawPay, _ := json.Marshal(pay)
	desaSnapSignat(t, priv, syncDir, altre, instantaniaReplica{Versio: 1, DeviceID: altre, DeviceName: "pc-e", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay})
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 1 {
		t.Fatalf("import: %d %v", n, err)
	}
	conf := o.n.carregaConflictes()
	if len(conf.Conflictes) == 0 {
		t.Fatal("cal conflicte")
	}
	if code, body := o.post("/api/replica/conflicte", `{"id":"`+conf.Conflictes[0].ID+`","decisio":"replica"}`); code != 200 {
		t.Fatalf("accept: %d %s", code, body)
	}
	mem, _ = p.carregaMemoria()
	if mem.Entrades["nota-local"].Valor != "remot" {
		t.Fatalf("havia d'acceptar la rèplica: %+v", mem.Entrades["nota-local"])
	}
}
