//go:build !js

package main

// Cifrado de extremo a extremo de la réplica v0.06.5.
// Primitivas: X25519 (crypto/ecdh), HKDF-SHA-256 (crypto/hkdf),
// XChaCha20-Poly1305 (golang.org/x/crypto) y Ed25519 (ya usado para firmar).
// Orden: cifrar y después firmar. El destinatario verifica la firma sobre
// el sobre cifrado antes de intentar descifrar.

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"golang.org/x/crypto/chacha20poly1305"
)

const (
	fitxerReplicaX     = "replica-x25519.clau"
	formatReplicaX     = "9xadn-replica-x1"
	versioInstantaniaX = 2
	infoEmbolcall      = "9xadn/replica/embolcall-v2"
	contextParellX     = "9xadn/replica/parell-v2"
	midaClauContingut  = 32
	midaX25519         = 32
)

var (
	errReplicaXifrada = errors.New("replica xifrada")
	errLegacyClar     = errors.New("replica en clar")
	errParellAntic    = errors.New("parell antic")
)

type embolcallDest struct {
	ID     string `json:"id"`
	Efimer string `json:"efimer"`
	Nonce  string `json:"nonce"`
	Clau   string `json:"clau"`
}

type instantaniaXifrada struct {
	Versio       int             `json:"versio"`
	Format       string          `json:"format"`
	DeviceID     string          `json:"device_id"`
	Revisio      int             `json:"revisio"`
	CreatEl      string          `json:"creat_el"`
	Destinataris []string        `json:"destinataris"`
	Embolcalls   []embolcallDest `json:"embolcalls"`
	Nonce        string          `json:"nonce"`
	Xifrat       string          `json:"xifrat"`
	Signatura    string          `json:"signatura"`
}

type interiorXifrat struct {
	DeviceName string          `json:"device_name"`
	SHA256     string          `json:"sha256"`
	Payload    json.RawMessage `json:"payload"`
}

type destinatariXifrat struct {
	DeviceID string
	Pub      []byte
}

func (n *node) carregaClauXReplica() (*ecdh.PrivateKey, error) {
	raw, err := llegeixPrivat(n.casa, fitxerReplicaX)
	if err != nil {
		return nil, err
	}
	b, err := hex.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(b) != midaX25519 {
		return nil, ErrFitxerNoSegur
	}
	k, err := ecdh.X25519().NewPrivateKey(b)
	if err != nil {
		return nil, ErrFitxerNoSegur
	}
	return k, nil
}

func (n *node) asseguraClauXReplica() (*ecdh.PrivateKey, error) {
	k, err := n.carregaClauXReplica()
	if err == nil {
		return k, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	k, err = ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	if err := escriuPrivat(n.casa, fitxerReplicaX, []byte(hex.EncodeToString(k.Bytes())+"\n")); err != nil {
		return nil, err
	}
	return k, nil
}

func clauPublicaXDe(k *ecdh.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(k.PublicKey().Bytes())
}

func parseClauPublicaX(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != midaX25519 {
		b, err = hex.DecodeString(s)
		if err != nil || len(b) != midaX25519 {
			return nil, errOrgPeticio
		}
	}
	if _, err := ecdh.X25519().NewPublicKey(b); err != nil {
		return nil, errOrgPeticio
	}
	return b, nil
}

func missatgeLligamParell(deviceID string, xPub []byte) []byte {
	var b strings.Builder
	b.WriteString(contextParellX)
	b.WriteByte('\n')
	b.WriteString(deviceID)
	b.WriteByte('\n')
	b.Write(xPub)
	return []byte(b.String())
}

func signaLligamParell(priv ed25519.PrivateKey, deviceID string, xPub []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(priv, missatgeLligamParell(deviceID, xPub)))
}

func verificaLligamParell(pub ed25519.PublicKey, deviceID string, xPub []byte, sigB64 string) bool {
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(pub, missatgeLligamParell(deviceID, xPub), sig)
}

func textParellDispositiuX(id, edPub, xPub, lligam string) string {
	return id + " " + edPub + " " + xPub + " " + lligam
}

func parseParellReplica(s string) (id, edPub, xPub, lligam string, err error) {
	parts := strings.Fields(strings.TrimSpace(s))
	switch len(parts) {
	case 2:
		return "", "", "", "", errParellAntic
	case 4:
		return parts[0], parts[1], parts[2], parts[3], nil
	default:
		return "", "", "", "", errOrgPeticio
	}
}

func adContingut(deviceID string, destinataris []string, revisio int, creatEl string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%d\n%s\n%d\n%s\n", formatReplicaX, versioInstantaniaX, deviceID, revisio, creatEl)
	for _, id := range destinataris {
		b.WriteString(id)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

func adEmbolcall(deviceID, destID string, revisio int) []byte {
	return []byte(fmt.Sprintf("%s\n%s\n%s\n%d\n", formatReplicaX, deviceID, destID, revisio))
}

func embolcallaClau(contingut, destPub []byte, deviceID, destID string, revisio int) (embolcallDest, error) {
	dest, err := ecdh.X25519().NewPublicKey(destPub)
	if err != nil {
		return embolcallDest{}, err
	}
	eph, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return embolcallDest{}, err
	}
	shared, err := eph.ECDH(dest)
	if err != nil {
		return embolcallDest{}, err
	}
	salt := append(append([]byte{}, eph.PublicKey().Bytes()...), destPub...)
	wk, err := hkdf.Key(sha256.New, shared, salt, infoEmbolcall, midaClauContingut)
	if err != nil {
		return embolcallDest{}, err
	}
	aead, err := chacha20poly1305.NewX(wk)
	if err != nil {
		return embolcallDest{}, err
	}
	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	if _, err := rand.Read(nonce); err != nil {
		return embolcallDest{}, err
	}
	wrapped := aead.Seal(nil, nonce, contingut, adEmbolcall(deviceID, destID, revisio))
	b64 := base64.StdEncoding.EncodeToString
	return embolcallDest{
		ID: destID, Efimer: b64(eph.PublicKey().Bytes()),
		Nonce: b64(nonce), Clau: b64(wrapped),
	}, nil
}

func desembolaClau(priv *ecdh.PrivateKey, e embolcallDest, deviceID, destID string, revisio int) ([]byte, error) {
	ephRaw, err := base64.StdEncoding.DecodeString(e.Efimer)
	if err != nil || len(ephRaw) != midaX25519 {
		return nil, errReplicaXifrada
	}
	eph, err := ecdh.X25519().NewPublicKey(ephRaw)
	if err != nil {
		return nil, errReplicaXifrada
	}
	nonce, err := base64.StdEncoding.DecodeString(e.Nonce)
	if err != nil || len(nonce) != chacha20poly1305.NonceSizeX {
		return nil, errReplicaXifrada
	}
	wrapped, err := base64.StdEncoding.DecodeString(e.Clau)
	if err != nil {
		return nil, errReplicaXifrada
	}
	shared, err := priv.ECDH(eph)
	if err != nil {
		return nil, errReplicaXifrada
	}
	salt := append(append([]byte{}, ephRaw...), priv.PublicKey().Bytes()...)
	wk, err := hkdf.Key(sha256.New, shared, salt, infoEmbolcall, midaClauContingut)
	if err != nil {
		return nil, errReplicaXifrada
	}
	aead, err := chacha20poly1305.NewX(wk)
	if err != nil {
		return nil, errReplicaXifrada
	}
	clau, err := aead.Open(nil, nonce, wrapped, adEmbolcall(deviceID, destID, revisio))
	if err != nil || len(clau) != midaClauContingut {
		return nil, errReplicaXifrada
	}
	return clau, nil
}

func destinatarisOrdenats(in []destinatariXifrat) []destinatariXifrat {
	out := append([]destinatariXifrat{}, in...)
	sort.Slice(out, func(i, j int) bool { return out[i].DeviceID < out[j].DeviceID })
	return out
}

func idsDestinataris(in []destinatariXifrat) []string {
	ids := make([]string, len(in))
	for i, d := range in {
		ids[i] = d.DeviceID
	}
	return ids
}

func xifraInstantania(privEd ed25519.PrivateKey, deviceID, deviceName string, revisio int, creatEl string, payload []byte, dests []destinatariXifrat) (*instantaniaXifrada, error) {
	if len(dests) == 0 {
		return nil, errOrgPeticio
	}
	dests = destinatarisOrdenats(dests)
	ids := idsDestinataris(dests)
	can, err := jsonCanonic(payload)
	if err != nil {
		can = payload
	}
	interior := interiorXifrat{DeviceName: deviceName, SHA256: hashPayload(can), Payload: can}
	clar, err := json.Marshal(interior)
	if err != nil {
		return nil, err
	}
	contingut := make([]byte, midaClauContingut)
	if _, err := rand.Read(contingut); err != nil {
		return nil, err
	}
	aead, err := chacha20poly1305.NewX(contingut)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	xifrat := aead.Seal(nil, nonce, clar, adContingut(deviceID, ids, revisio, creatEl))
	embolcalls := make([]embolcallDest, 0, len(dests))
	for _, d := range dests {
		e, err := embolcallaClau(contingut, d.Pub, deviceID, d.DeviceID, revisio)
		if err != nil {
			return nil, err
		}
		embolcalls = append(embolcalls, e)
	}
	snap := &instantaniaXifrada{
		Versio: versioInstantaniaX, Format: formatReplicaX,
		DeviceID: deviceID, Revisio: revisio, CreatEl: creatEl,
		Destinataris: ids, Embolcalls: embolcalls,
		Nonce:  base64.StdEncoding.EncodeToString(nonce),
		Xifrat: base64.StdEncoding.EncodeToString(xifrat),
	}
	msg, err := missatgeSignaturaX(snap)
	if err != nil {
		return nil, err
	}
	snap.Signatura = base64.StdEncoding.EncodeToString(ed25519.Sign(privEd, msg))
	return snap, nil
}

func missatgeSignaturaX(snap *instantaniaXifrada) ([]byte, error) {
	copia := *snap
	copia.Signatura = ""
	raw, err := json.Marshal(copia)
	if err != nil {
		return nil, err
	}
	can, err := jsonCanonic(raw)
	if err != nil {
		return raw, nil
	}
	return can, nil
}

func verificaSignaturaX(pub ed25519.PublicKey, snap *instantaniaXifrada) bool {
	sig, err := base64.StdEncoding.DecodeString(snap.Signatura)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return false
	}
	msg, err := missatgeSignaturaX(snap)
	if err != nil {
		return false
	}
	return ed25519.Verify(pub, msg, sig)
}

func desxifraInstantania(privX *ecdh.PrivateKey, joID string, snap *instantaniaXifrada) (*instantaniaReplica, error) {
	if snap.Versio != versioInstantaniaX || snap.Format != formatReplicaX {
		return nil, errReplicaXifrada
	}
	if snap.DeviceID == "" || snap.Signatura == "" || snap.Xifrat == "" || snap.Nonce == "" {
		return nil, ErrFitxerNoSegur
	}
	if len(snap.Destinataris) == 0 || len(snap.Destinataris) != len(snap.Embolcalls) {
		return nil, errReplicaXifrada
	}
	for i, id := range snap.Destinataris {
		if snap.Embolcalls[i].ID != id {
			return nil, errReplicaXifrada
		}
		if i > 0 && snap.Destinataris[i-1] >= id {
			return nil, errReplicaXifrada
		}
	}
	var embolcall *embolcallDest
	for i := range snap.Embolcalls {
		if snap.Embolcalls[i].ID == joID {
			embolcall = &snap.Embolcalls[i]
			break
		}
	}
	if embolcall == nil {
		return nil, errReplicaXifrada
	}
	clau, err := desembolaClau(privX, *embolcall, snap.DeviceID, joID, snap.Revisio)
	if err != nil {
		return nil, err
	}
	nonce, err := base64.StdEncoding.DecodeString(snap.Nonce)
	if err != nil || len(nonce) != chacha20poly1305.NonceSizeX {
		return nil, errReplicaXifrada
	}
	xifrat, err := base64.StdEncoding.DecodeString(snap.Xifrat)
	if err != nil {
		return nil, errReplicaXifrada
	}
	aead, err := chacha20poly1305.NewX(clau)
	if err != nil {
		return nil, errReplicaXifrada
	}
	clar, err := aead.Open(nil, nonce, xifrat, adContingut(snap.DeviceID, snap.Destinataris, snap.Revisio, snap.CreatEl))
	if err != nil {
		return nil, errReplicaXifrada
	}
	var interior interiorXifrat
	if err := json.Unmarshal(clar, &interior); err != nil {
		return nil, errReplicaXifrada
	}
	can, err := jsonCanonic(interior.Payload)
	if err != nil {
		can = interior.Payload
	}
	if subtle.ConstantTimeCompare([]byte(hashPayload(can)), []byte(interior.SHA256)) != 1 {
		return nil, errors.New("checksum")
	}
	return &instantaniaReplica{
		Versio: snap.Versio, DeviceID: snap.DeviceID, DeviceName: interior.DeviceName,
		Revisio: snap.Revisio, CreatEl: snap.CreatEl, SHA256: interior.SHA256,
		Signatura: snap.Signatura, Payload: can,
	}, nil
}

func llegeixCapcaleraInstantania(raw []byte) (versio int, format string, err error) {
	var cap struct {
		Versio int    `json:"versio"`
		Format string `json:"format"`
	}
	if err := json.Unmarshal(raw, &cap); err != nil {
		return 0, "", err
	}
	return cap.Versio, cap.Format, nil
}
