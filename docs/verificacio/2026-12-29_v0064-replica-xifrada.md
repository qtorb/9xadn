# v0.06.4: rèplica xifrada d’extrem a extrem

- Branca: `cursor/replica-xifrada-e2e-cd0b` (rebasada sobre `main` `78fb49a`, v0.06.3)
- Abast: `versioApp` `0.06.4`; instantànies de rèplica xifrades (X25519 + HKDF-SHA-256 + XChaCha20-Poly1305) i signades amb Ed25519 (xifrar i després signar); claus X25519 locals 0600; codi d’emparellament amb les dues claus públiques lligades; rebuig de text clar, manipulació, replay i baixada de versió; avís si l’altre ordinador encara és v0.06.x. Dades només, sense executables. Ports, activació i `POST /api/organismes` sense canvis.

| Comprovació | Estat | Com |
|---|---|---|
| `versioApp`, User-Agent `0.06.4` | passed | `TestVersioApp0064`, `GET /api/estat` |
| Ida i tornada xifrar/desxifrar | passed | `TestXifratRodonaIDestinatariIncorrecte` |
| Destinatari incorrecte no desxifra | passed | `TestXifratRodonaIDestinatariIncorrecte` |
| Manipulació del text xifrat falla | passed | `TestXifratManipulacioIDowngradeAD`, `TestReplicaRebutjaManipulacioINoAutoritzat` |
| Replay falla | passed | `TestReplicaSignaturaIReplay` |
| Baixada a text clar rebutjada | passed | `TestReplicaLegacyClarAvisINoImporta`, `TestXifratManipulacioIDowngradeAD` |
| Dispositiu desaparellat no desxifra instantànies noves | passed | `TestXifratDesaparellatNoDesxifraNou` |
| Avís de text clar antic, sense importació silenciosa | passed | `TestReplicaLegacyClarAvisINoImporta` (només si la signatura Ed25519 del snapshot antic és vàlida) |
| Claus X25519 i Ed25519 locals amb mode 0600 | passed | `TestReplicaSignaturaIReplay` |
| Carpeta de sync sense noms, missions, regles ni notes en clar | passed | `TestReplicaNoEscriuTextClar`, `TestReplicaDosOrdinadorsSenseTextClar` |
| Dos ordinadors simulats amb carpeta compartida | passed | `TestReplicaDosOrdinadorsSenseTextClar` |
| Esborrat del snapshot propi en clar; l’organisme local es queda | passed | `TestReplicaEsborraClarPropiDespresDeXifrar` |
| Codi d’emparellament antic rebutjat; lligam Ed25519/X25519 | passed | `TestReplicaParellAnticRebutjat`, `TestParellLligamX25519` |
| Panell EN/CA/ES: frase de xifrat d’extrem a extrem | passed | `TestPanellV0064ReplicaXifrada`, `e2e_v0064.py` |
| Playwright v0.05.0, v0.05.1, v0.05.2, v0.06.1, v0.06.2 i v0.06.4 | passed | scripts `e2e_v00*.py` contra `xen-node` real |
| `go test ./cmd/xen-node` | passed | Linux |
| `go test -race ./cmd/xen-node` | passed | Linux; el paquet de rèplica viu a `cmd/xen-node` |
| `go test ./...` | passed | Linux |
| Compilació `CGO_ENABLED=0` windows/amd64 (`-H=windowsgui`, símbols conservats), darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | binaris a `/tmp/xn-builds` |
| Revisió en un PC Windows i un Mac reals | not_run | compilat, no executat en aquests sistemes |
| Revisió de seguretat creuada | not_run | la PR queda oberta; el propietari revisa abans de fusionar |
