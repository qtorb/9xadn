//go:build !js

package main

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"testing"
)

func TestXifratRodonaIDestinatariIncorrecte(t *testing.T) {
	_, privA, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	xA, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	xB, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	xC, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pay, _ := json.Marshal(payloadReplica{Organismes: []organismeReplica{{
		ID: "multi-llm-context", Nom: "NomSecret", Missio: "MissioSecreta", Estat: "actiu",
		ReglesHumanes: []reglaHumana{{ID: "r1", Regla: "regla-secreta"}},
		Notes:         []entradaMemoria{{Clau: "n1", Valor: "nota-secreta"}},
	}}})
	dests := []destinatariXifrat{
		{DeviceID: "dev-a", Pub: xA.PublicKey().Bytes()},
		{DeviceID: "dev-b", Pub: xB.PublicKey().Bytes()},
	}
	snap, err := xifraInstantania(privA, "dev-a", "pc-a", 3, "2026-12-29T00:00:00Z", pay, dests)
	if err != nil {
		t.Fatal(err)
	}
	clar, err := desxifraInstantania(xB, "dev-b", snap)
	if err != nil {
		t.Fatal(err)
	}
	if clar.DeviceName != "pc-a" || clar.Revisio != 3 {
		t.Fatalf("interior: %+v", clar)
	}
	var pay2 payloadReplica
	if err := json.Unmarshal(clar.Payload, &pay2); err != nil {
		t.Fatal(err)
	}
	if pay2.Organismes[0].Nom != "NomSecret" || pay2.Organismes[0].Notes[0].Valor != "nota-secreta" {
		t.Fatalf("payload: %+v", pay2)
	}
	if _, err := desxifraInstantania(xC, "dev-c", snap); err == nil {
		t.Fatal("un destinatari incorrecte havia de fallar")
	}
	if _, err := desxifraInstantania(xC, "dev-b", snap); err == nil {
		t.Fatal("una clau privada aliena no pot obrir l'embolcall")
	}
}

func TestXifratManipulacioIDowngradeAD(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	x, _ := ecdh.X25519().GenerateKey(rand.Reader)
	pay := []byte(`{"organismes":[]}`)
	snap, err := xifraInstantania(priv, "dev-a", "pc", 1, "2026-12-29T00:00:00Z", pay, []destinatariXifrat{{DeviceID: "dev-a", Pub: x.PublicKey().Bytes()}})
	if err != nil {
		t.Fatal(err)
	}
	if !verificaSignaturaX(priv.Public().(ed25519.PublicKey), snap) {
		t.Fatal("signatura propia")
	}
	tamper := *snap
	tamper.Xifrat = snap.Xifrat[:len(snap.Xifrat)-2] + "AA"
	if verificaSignaturaX(priv.Public().(ed25519.PublicKey), &tamper) {
		t.Fatal("la manipulacio havia de trencar la signatura")
	}
	if _, err := desxifraInstantania(x, "dev-a", &tamper); err == nil {
		t.Fatal("xifrat manipulat")
	}
	baix := *snap
	baix.Versio = 1
	baix.Format = formatReplicaX
	if _, err := desxifraInstantania(x, "dev-a", &baix); err == nil {
		t.Fatal("downgrade de versio")
	}
	canviDest := *snap
	canviDest.Destinataris = []string{"dev-z"}
	if _, err := desxifraInstantania(x, "dev-a", &canviDest); err == nil {
		t.Fatal("canvi de destinataris")
	}
}

func TestXifratDesaparellatNoDesxifraNou(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	xA, _ := ecdh.X25519().GenerateKey(rand.Reader)
	xB, _ := ecdh.X25519().GenerateKey(rand.Reader)
	pay := []byte(`{"organismes":[{"id":"x","nom":"n","missio":"m","estat":"actiu"}]}`)
	abans, err := xifraInstantania(priv, "dev-a", "pc", 1, "2026-12-29T00:00:00Z", pay, []destinatariXifrat{
		{DeviceID: "dev-a", Pub: xA.PublicKey().Bytes()},
		{DeviceID: "dev-b", Pub: xB.PublicKey().Bytes()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := desxifraInstantania(xB, "dev-b", abans); err != nil {
		t.Fatal(err)
	}
	despres, err := xifraInstantania(priv, "dev-a", "pc", 2, "2026-12-29T00:01:00Z", pay, []destinatariXifrat{
		{DeviceID: "dev-a", Pub: xA.PublicKey().Bytes()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := desxifraInstantania(xB, "dev-b", despres); err == nil {
		t.Fatal("un dispositiu desaparellat no pot desxifrar instantanies noves")
	}
}

func TestParellLligamX25519(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	x, _ := ecdh.X25519().GenerateKey(rand.Reader)
	sig := signaLligamParell(priv, "dev-a", x.PublicKey().Bytes())
	if !verificaLligamParell(priv.Public().(ed25519.PublicKey), "dev-a", x.PublicKey().Bytes(), sig) {
		t.Fatal("lligam valid")
	}
	altra, _ := ecdh.X25519().GenerateKey(rand.Reader)
	if verificaLligamParell(priv.Public().(ed25519.PublicKey), "dev-a", altra.PublicKey().Bytes(), sig) {
		t.Fatal("un fitxer no pot injectar una altra clau X25519")
	}
	if _, _, _, _, err := parseParellReplica("id pub"); err != errParellAntic {
		t.Fatalf("parell antic: %v", err)
	}
}

func TestDeviceIDReplicaValidRebutjaCaractersPerillosos(t *testing.T) {
	for _, dolent := range []string{"", "a\nb", "a b", "../peer", "a/b", "a\\b", "a\rb", "a\x00b"} {
		if deviceIDReplicaValid(dolent) {
			t.Errorf("hauria de rebutjar %q", dolent)
		}
	}
	if !deviceIDReplicaValid("5094c6a1-f9fc-4fba-99fa-e4e03c4aa71c") {
		t.Error("hauria d'acceptar un UUID vàlid")
	}
}
