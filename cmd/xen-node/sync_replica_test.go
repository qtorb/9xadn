//go:build !js

package main

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type peerProva struct {
	ID     string
	Priv   ed25519.PrivateKey
	Pub    string
	X      *ecdh.PrivateKey
	PubX   string
	Lligam string
}

func clauProva(t *testing.T) (ed25519.PrivateKey, string) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv, clauPublicaDe(priv)
}

func nouPeerProva(t *testing.T, id string) peerProva {
	t.Helper()
	priv, pub := clauProva(t)
	x, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return peerProva{
		ID: id, Priv: priv, Pub: pub, X: x, PubX: clauPublicaXDe(x),
		Lligam: signaLligamParell(priv, id, x.PublicKey().Bytes()),
	}
}

func (p peerProva) autoritza(t *testing.T, n *node, nom string) {
	t.Helper()
	if err := n.autoritzaDispositiu(p.ID, nom, p.Pub, p.PubX, p.Lligam, true); err != nil {
		t.Fatal(err)
	}
}

func destLocal(t *testing.T, n *node) destinatariXifrat {
	t.Helper()
	id, err := n.carregaIdentitatDispositiu()
	if err != nil {
		t.Fatal(err)
	}
	x, err := n.asseguraClauXReplica()
	if err != nil {
		t.Fatal(err)
	}
	return destinatariXifrat{DeviceID: id.DeviceID, Pub: x.PublicKey().Bytes()}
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

func desaSnapXifrat(t *testing.T, peer peerProva, n *node, syncDir string, snap instantaniaReplica) {
	t.Helper()
	can, err := jsonCanonic(snap.Payload)
	if err != nil {
		can = snap.Payload
	}
	dests := []destinatariXifrat{
		destLocal(t, n),
		{DeviceID: peer.ID, Pub: peer.X.PublicKey().Bytes()},
	}
	xif, err := xifraInstantania(peer.Priv, snap.DeviceID, snap.DeviceName, snap.Revisio, snap.CreatEl, can, dests)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(syncDir, carpetaReplica, snap.DeviceID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.MarshalIndent(xif, "", "  ")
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
	peer := nouPeerProva(t, "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee")
	pay := payloadReplica{Organismes: []organismeReplica{{ID: "multi-llm-context", Nom: "X", Missio: "m", Estat: "actiu", ActualitzatEl: "2026-12-28T00:00:00Z"}}}
	rawPay, _ := json.Marshal(pay)
	snap := instantaniaReplica{Versio: 1, DeviceID: peer.ID, DeviceName: "altre", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay}
	desaSnapXifrat(t, peer, o.n, syncDir, snap)
	n, err := o.n.importaRepliquesAutoritzades()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("no havia d'importar un dispositiu no autoritzat: %d", n)
	}
	peer.autoritza(t, o.n, "altre")
	cami := filepath.Join(syncDir, carpetaReplica, peer.ID, "snapshot.json")
	raw, _ := os.ReadFile(cami)
	var escrit instantaniaXifrada
	_ = json.Unmarshal(raw, &escrit)
	if len(escrit.Xifrat) < 4 {
		t.Fatal("xifrat massa curt")
	}
	escrit.Xifrat = "AAAA" + escrit.Xifrat[4:]
	raw, _ = json.Marshal(escrit)
	_ = os.WriteFile(cami, raw, 0o600)
	n, err = o.n.importaRepliquesAutoritzades()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("xifrat manipulat: %d", n)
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
	peer := nouPeerProva(t, "bbbbbbbb-cccc-4ddd-8eee-ffffffffffff")
	peer.autoritza(t, o.n, "pc-b")
	pay := payloadReplica{Organismes: []organismeReplica{{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl,
		ReglesHumanes: []reglaHumana{{ID: reglaID, Titol: loc.ReglesHumanes[0].Titol, Regla: "REMOTE RULE MUST NOT WIN", ActualitzatEl: loc.ReglesHumanes[0].ActualitzatEl}},
	}}}
	rawPay, _ := json.Marshal(pay)
	snap := instantaniaReplica{Versio: 1, DeviceID: peer.ID, DeviceName: "pc-b", Revisio: 2, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay}
	desaSnapXifrat(t, peer, o.n, syncDir, snap)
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
	desaSnapXifrat(t, peer, o.n, syncDir, snap)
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
	if !containsStr(body, "clau_x25519") || !containsStr(body, `"xifrat":true`) {
		t.Fatalf("vista sense xifrat: %s", body)
	}
	if strings.Contains(body, "ed25519") && strings.Contains(body, "private") {
		t.Fatalf("la vista no pot exposar la clau privada: %s", body)
	}
	if strings.Contains(body, "replica-x25519") || strings.Contains(body, "replica-ed25519") {
		t.Fatalf("la vista no pot exposar fitxers de clau: %s", body)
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
	peer := nouPeerProva(t, "cccccccc-dddd-4eee-8fff-000000000001")
	peer.autoritza(t, o.n, "pc-c")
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
	snap := instantaniaReplica{Versio: 1, DeviceID: peer.ID, DeviceName: "pc-c", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay}
	desaSnapXifrat(t, peer, o.n, syncDir, snap)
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
		if strings.Contains(nom, "hmac") || strings.Contains(nom, "clau") || strings.Contains(nom, "ed25519") || strings.Contains(nom, "x25519") || strings.HasSuffix(nom, ".clau") {
			t.Fatalf("cap secret a la carpeta de sync: %s", e.Name())
		}
	}
	if _, err := os.Stat(filepath.Join(syncDir, carpetaReplica, "hmac-grup")); err == nil {
		t.Fatal("hmac-grup no pot existir")
	}
	fiX, err := os.Lstat(filepath.Join(o.n.casa, fitxerReplicaX))
	if err != nil || fiX.Mode().Perm() != 0o600 {
		t.Fatalf("clau X25519 ha de ser 0600: %v %+v", err, fiX)
	}
	fiEd, err := os.Lstat(filepath.Join(o.n.casa, fitxerReplicaClau))
	if err != nil || fiEd.Mode().Perm() != 0o600 {
		t.Fatalf("clau Ed25519 ha de ser 0600: %v %+v", err, fiEd)
	}
	reg, _ := o.n.carregaOrganismes()
	loc := trobaOrganisme(reg, reg.ActiuID)
	peer := nouPeerProva(t, "dddddddd-eeee-4fff-8000-000000000002")
	peer.autoritza(t, o.n, "pc-d")
	pay := payloadReplica{Organismes: []organismeReplica{{ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl}}}
	rawPay, _ := json.Marshal(pay)
	snap := instantaniaReplica{Versio: 1, DeviceID: peer.ID, DeviceName: "pc-d", Revisio: 4, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay}
	desaSnapXifrat(t, peer, o.n, syncDir, snap)
	cami := filepath.Join(syncDir, carpetaReplica, peer.ID, "snapshot.json")
	raw, _ := os.ReadFile(cami)
	var escrit instantaniaXifrada
	_ = json.Unmarshal(raw, &escrit)
	escrit.Signatura = "Zm9yZ2Vk"
	raw, _ = json.Marshal(escrit)
	_ = os.WriteFile(cami, raw, 0o600)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("signatura falsa havia de fallar: %d %v", n, err)
	}
	altra := nouPeerProva(t, peer.ID)
	desaSnapXifrat(t, altra, o.n, syncDir, snap)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("clau incorrecta havia de fallar: %d %v", n, err)
	}
	desaSnapXifrat(t, peer, o.n, syncDir, snap)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 1 {
		t.Fatalf("signatura vàlida: %d %v", n, err)
	}
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("replay havia de fallar: %d %v", n, err)
	}
	snap.DeviceID = "eeeeeeee-ffff-4000-8000-000000000003"
	snap.Revisio = 9
	desaSnapXifrat(t, peer, o.n, syncDir, snap)
	// El fitxer queda a la carpeta del peer autoritzat, però el device_id intern no coincideix.
	dirPeer := filepath.Join(syncDir, carpetaReplica, peer.ID)
	_ = os.MkdirAll(dirPeer, 0o700)
	spoof := filepath.Join(syncDir, carpetaReplica, snap.DeviceID, "snapshot.json")
	rawSpoof, _ := os.ReadFile(spoof)
	_ = os.WriteFile(filepath.Join(dirPeer, "snapshot.json"), rawSpoof, 0o600)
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
	peer := nouPeerProva(t, "ffffffff-0000-4000-8000-000000000004")
	peer.autoritza(t, o.n, "pc-e")
	pay := payloadReplica{Organismes: []organismeReplica{{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl,
		Notes: []entradaMemoria{{Clau: "nota-local", Valor: "remot", Autor: "replica"}},
	}}}
	rawPay, _ := json.Marshal(pay)
	desaSnapXifrat(t, peer, o.n, syncDir, instantaniaReplica{Versio: 1, DeviceID: peer.ID, DeviceName: "pc-e", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay})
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

func TestReplicaNoEscriuTextClar(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	if err := o.n.escriuInstantaniaReplica(); err != nil {
		t.Fatal(err)
	}
	var trobat []string
	_ = filepath.Walk(syncDir, func(cami string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		raw, err := os.ReadFile(cami)
		if err != nil {
			return err
		}
		s := string(raw)
		for _, clar := range []string{"Multi-LLM Context", "Change your AI, not your mind", "\"payload\"", "\"nom\""} {
			if strings.Contains(s, clar) {
				trobat = append(trobat, clar+" a "+cami)
			}
		}
		return nil
	})
	if len(trobat) != 0 {
		t.Fatalf("text clar a la carpeta: %v", trobat)
	}
	id, _ := o.n.carregaIdentitatDispositiu()
	raw, err := os.ReadFile(filepath.Join(syncDir, carpetaReplica, id.DeviceID, "snapshot.json"))
	if err != nil {
		t.Fatal(err)
	}
	versio, format, err := llegeixCapcaleraInstantania(raw)
	if err != nil || versio != 2 || format != formatReplicaX {
		t.Fatalf("format: %d %s %v", versio, format, err)
	}
}

func TestReplicaLegacyClarAvisINoImporta(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	reg, _ := o.n.carregaOrganismes()
	loc := trobaOrganisme(reg, reg.ActiuID)
	peer := nouPeerProva(t, "abababab-cccc-4ddd-8eee-ffffffffffff")
	peer.autoritza(t, o.n, "legacy")
	pay := payloadReplica{Organismes: []organismeReplica{{
		ID: loc.ID, Nom: loc.Nom, Missio: loc.Missio, Estat: loc.Estat, ActualitzatEl: loc.ActualitzatEl,
		Notes: []entradaMemoria{{Clau: "nota-legacy", Valor: "NO-IMPORTAR-LEGACY", Autor: "replica"}},
	}}}
	rawPay, _ := json.Marshal(pay)
	desaSnapSignat(t, peer.Priv, syncDir, peer.ID, instantaniaReplica{
		Versio: 1, DeviceID: peer.ID, DeviceName: "legacy", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay,
	})
	n, err := o.n.importaRepliquesAutoritzades()
	if err != nil || n != 0 {
		t.Fatalf("legacy no s'havia d'importar: %d %v", n, err)
	}
	// Un text clar sense signatura vàlida no ha de disparar l'avís d'actualització.
	camiLegacy := filepath.Join(syncDir, carpetaReplica, peer.ID, "snapshot.json")
	rawLegacy, _ := os.ReadFile(camiLegacy)
	var clar instantaniaReplica
	_ = json.Unmarshal(rawLegacy, &clar)
	clar.Signatura = "Zm9yZ2Vk"
	rawForged, _ := json.Marshal(clar)
	_ = os.WriteFile(camiLegacy, rawForged, 0o600)
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("legacy no signat: %d %v", n, err)
	}
	cfgForged, _ := o.n.carregaConfigReplica()
	if cfgForged.AvisLegacy {
		t.Fatal("un snapshot en clar no signat no pot mostrar l'avís d'actualització")
	}
	desaSnapSignat(t, peer.Priv, syncDir, peer.ID, instantaniaReplica{
		Versio: 1, DeviceID: peer.ID, DeviceName: "legacy", Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay,
	})
	if n, err := o.n.importaRepliquesAutoritzades(); err != nil || n != 0 {
		t.Fatalf("legacy signat: %d %v", n, err)
	}
	cfg, err := o.n.carregaConfigReplica()
	if err != nil || !cfg.AvisLegacy {
		t.Fatalf("cal avís legacy: %+v %v", cfg, err)
	}
	p := &portaMCP{n: o.n, ambit: loc.ID}
	mem, _ := p.carregaMemoria()
	if _, ok := mem.Entrades["nota-legacy"]; ok {
		t.Fatal("la nota legacy no pot entrar en silenci")
	}
	vista, err := o.n.vistaReplica()
	if err != nil {
		t.Fatal(err)
	}
	if vista["avis_legacy"] != true {
		t.Fatalf("vista sense avís: %+v", vista)
	}
}

func TestReplicaEsborraClarPropiDespresDeXifrar(t *testing.T) {
	o := nouEntornOrg(t)
	syncDir := t.TempDir()
	if err := o.n.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	id, err := o.n.carregaIdentitatDispositiu()
	if err != nil {
		t.Fatal(err)
	}
	priv, err := o.n.asseguraClauPrivadaReplica()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(syncDir, carpetaReplica, id.DeviceID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	pay := payloadReplica{Organismes: []organismeReplica{{ID: "multi-llm-context", Nom: "Multi-LLM Context", Missio: "SECRET-PLAINTEXT-MISSION", Estat: "actiu"}}}
	rawPay, _ := json.Marshal(pay)
	desaSnapSignat(t, priv, syncDir, id.DeviceID, instantaniaReplica{
		Versio: 1, DeviceID: id.DeviceID, DeviceName: id.DeviceName, Revisio: 1, CreatEl: "2026-12-28T00:00:00Z", Payload: rawPay,
	})
	if err := o.n.escriuInstantaniaReplica(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "snapshot.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "SECRET-PLAINTEXT-MISSION") || strings.Contains(string(raw), "Multi-LLM Context") {
		t.Fatal("el snapshot propi encara té text clar")
	}
	versio, _, _ := llegeixCapcaleraInstantania(raw)
	if versio != 2 {
		t.Fatalf("havia de quedar xifrat: %d", versio)
	}
	reg, err := o.n.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	if trobaOrganisme(reg, "multi-llm-context") == nil && trobaOrganisme(reg, reg.ActiuID) == nil {
		t.Fatal("no es pot esborrar l'organisme local")
	}
}

func TestReplicaDosOrdinadorsSenseTextClar(t *testing.T) {
	e := nouEntorn(t)
	e.dos()
	a, err := obreNode(e.casa("a"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := obreNode(e.casa("b"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	syncDir := t.TempDir()
	if err := a.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	if err := b.configuraCarpetaReplica(syncDir); err != nil {
		t.Fatal(err)
	}
	reglaMarca := "REGLA-SECRETA-SYNC-FOLDER-XYZ"
	notaMarca := "NOTA-SECRETA-SYNC-FOLDER-XYZ"
	reg, err := a.carregaOrganismes()
	if err != nil {
		t.Fatal(err)
	}
	if len(reg.Organismes) == 0 {
		if deixa, err := a.pany(); err == nil {
			if r2, err := a.carregaOrganismes(); err == nil {
				_ = a.desaOrganismes(r2)
			}
			deixa()
		}
		reg, _ = a.carregaOrganismes()
	}
	loc := trobaOrganisme(reg, reg.ActiuID)
	if loc == nil {
		t.Fatal("cal organisme a A")
	}
	if deixa, err := a.pany(); err == nil {
		reg, _ = a.carregaOrganismes()
		loc = trobaOrganisme(reg, loc.ID)
		if len(loc.ReglesHumanes) == 0 {
			loc.ReglesHumanes = append(loc.ReglesHumanes, reglaHumana{ID: "r-marca", Titol: "marca", Regla: reglaMarca, ActualitzatEl: "2026-12-29T00:00:00Z"})
		} else {
			loc.ReglesHumanes[0].Regla = reglaMarca
		}
		_ = a.desaOrganismes(reg)
		deixa()
	}
	p := &portaMCP{n: a, ambit: loc.ID}
	mem, err := p.carregaMemoria()
	if err != nil {
		t.Fatal(err)
	}
	mem.Entrades["marca-sync"] = entradaMemoria{Clau: "marca-sync", Valor: notaMarca, Autor: autorHuma, Actualitzat: "2026-12-29T00:00:00Z", Versio: 1, SHA256: hashPayload([]byte(notaMarca))}
	_ = desaJSON(a.casa, fitxerMemoriaDe(loc.ID, "memoria"), mem)

	va, err := a.vistaReplica()
	if err != nil {
		t.Fatal(err)
	}
	vb, err := b.vistaReplica()
	if err != nil {
		t.Fatal(err)
	}
	if err := a.autoritzaDispositiu(vb["device_id"].(string), "b", vb["clau_publica"].(string), vb["clau_x25519"].(string), strings.Fields(vb["parell"].(string))[3], true); err != nil {
		t.Fatal(err)
	}
	if err := b.autoritzaDispositiu(va["device_id"].(string), "a", va["clau_publica"].(string), va["clau_x25519"].(string), strings.Fields(va["parell"].(string))[3], true); err != nil {
		t.Fatal(err)
	}
	// B necessita el mateix organisme per actualitzar-lo, no crear-lo.
	if deixa, err := b.pany(); err == nil {
		regB, err := b.carregaOrganismes()
		if err != nil {
			deixa()
			t.Fatal(err)
		}
		if trobaOrganisme(regB, loc.ID) == nil {
			regB.Organismes = append(regB.Organismes, *loc)
			regB.ActiuID = loc.ID
			_ = b.desaOrganismes(regB)
		}
		deixa()
	}
	if _, err := a.sincronitzaReplicaManual(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.sincronitzaReplicaManual(); err != nil {
		t.Fatal(err)
	}
	_ = filepath.Walk(syncDir, func(cami string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		raw, _ := os.ReadFile(cami)
		s := string(raw)
		for _, clar := range []string{reglaMarca, notaMarca, loc.Nom, loc.Missio, "Multi-LLM Context"} {
			if clar != "" && strings.Contains(s, clar) {
				t.Errorf("text clar %q a %s", clar, cami)
			}
		}
		return nil
	})
	conf := b.carregaConflictes()
	pB := &portaMCP{n: b, ambit: loc.ID}
	memB, _ := pB.carregaMemoria()
	_, teNota := memB.Entrades["marca-sync"]
	if !teNota && len(conf.Conflictes) == 0 {
		// La nota humana nova es desa com a conflicte, no s'escriu en silenci.
		t.Fatalf("B no ha vist la rèplica: notes=%v conflictes=%d", memB.Entrades, len(conf.Conflictes))
	}
}

func TestReplicaParellAnticRebutjat(t *testing.T) {
	o := nouEntornOrg(t)
	dir := t.TempDir()
	raw, _ := json.Marshal(map[string]string{"carpeta": dir})
	if code, body := o.post("/api/replica", string(raw)); code != 200 {
		t.Fatalf("carpeta: %d %s", code, body)
	}
	if code, _ := o.post("/api/replica/dispositiu", `{"parell":"aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee AAAA","autoritza":true}`); code == 200 {
		t.Fatal("un parell antic sense X25519 no pot autoritzar")
	}
}
