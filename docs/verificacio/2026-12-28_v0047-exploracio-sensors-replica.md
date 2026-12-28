# v0.04.7: exploració programada, sensors wifi_posture i web_launch_audit, rèplica local

- Branca: `cursor/v0047-exploracio-sensors-replica-8a23` (des de `main`)
- Abast: `versioApp` `0.04.7`; sensors Level-A de només lectura `wifi_posture` i `web_launch_audit`; exploració programada apagada per defecte; rèplica per carpeta triada pel propietari, només dispositius autoritzats. Les mètriques anònimes es mantenen actives per defecte (opt-out).

| Comprovació | Estat | Com |
|---|---|---|
| Parsers wifi (netsh, nmcli, resolv, /proc/net/tcp, netstat) i fallback Ethernet | passed | `TestParseNetshWLAN`, `TestParseNmcliIResolv`, `TestParseProcNetTCP`, `TestParseNetstatListen` |
| wifi_posture només local, evidència `[EVIDENCE]`, sense text prohibit | passed | `TestWifiPostureLocalSenseEscaneig` |
| web_launch_audit 20 punts contra `httptest.Server` | passed | `TestWebLaunchAuditAmbServidor` |
| web_launch_audit bloqueja loopback i metadata (SSRF) | passed | `TestWebLaunchAuditSSRF` |
| Hash canònic i deduplicació de troballes | passed | `TestHashTroballesDedup` |
| Exploració: sense solapament, no altera regles humanes, import apagat | passed | `TestExploraNoSolapaICanvi`, `TestExploracioAPIConfig` |
| Rèplica: arrels rebutjades, checksum, dispositiu no autoritzat, conflicte de regla | passed | `TestCamiSyncValidRebutjaArrels`, `TestReplicaRebutjaManipulacioINoAutoritzat`, `TestReplicaConflicteNoSobreesccriuRegla` |
| Plantilla Digital Defense Explorer EN/CA/ES, exploració apagada | passed | `TestPlantillaDefensaV0047` |
| `versioApp`, User-Agent i winres `0.04.7` | passed | `TestVersioApp0047`, `TestVersionNumeric` |
| `go test ./cmd/xen-node` | passed | Linux, 21.7 s |
| `go test -race ./cmd/xen-node` | passed | Linux, 40.6 s |
| `go test -race ./...` | passed | Linux, 662 s |
| `go vet ./...` | passed | |
| `xen-node` Windows GUI (`-H=windowsgui`), macOS amd64/arm64, Linux amd64 | passed | `file` confirma PE GUI |
| `go build ./...` a Windows | failed | paquets aliens (`xen-api`, `xen-id`, `xen-motor`) usen `syscall.Umask` / `O_NOFOLLOW`; `cmd/xen-node` sí compila |
| Sensors i rèplica en un PC Windows i un Mac reals | not_run | compilat, no executat en aquests sistemes |
| Revisió de seguretat creuada Windows/macOS | not_run | la PR queda oberta per a aquesta revisió |
| Rèplica: notes invàlides, secrets i `read_only` remots rebutjats | passed | `TestReplicaNotaInvalidaRebutjada` |
| Rèplica: HMAC fals, `device_id` spoof i replay de revisió | passed | `TestReplicaHMACFalsIReplay` |
| Rèplica: symlink de `9xadn-replica` fora de l'arrel | passed | `TestReplicaSymlinkFora` |
| Atura tot atura exploració i rèplica | passed | `TestAturaTotAturaBucles` |
| Hash d'exploració ignora `durada_ms` | passed | `TestHashTroballesIgnoraDurada` |
| Conflictes de rèplica no es dupliquen | passed | `TestReplicaConflicteNoSobreesccriuRegla` |
| Carpetes de sistema (`/etc`, `/usr`, `/bin`) rebutjades | passed | `TestCamiSyncValidRebutjaArrels`, `TestReplicaAPICarpeta` |
| Imatges > 2 MB marcades a web_launch_audit | passed | `TestWebLaunchAuditImatgeMassaGran` |
| Parsers wifi localitzats i SSID nmcli amb `:` | passed | `TestParseNetshWLAN`, `TestParseNmcliIResolv` |
| `go test ./cmd/xen-node` (després dels pedaços P1/P2) | passed | Linux, 21.9 s |
| `go test -race ./cmd/xen-node` (després dels pedaços P1/P2) | passed | Linux, 38.3 s |
| `go test -race ./...` (després dels pedaços P1/P2) | passed | Linux, 608 s |
| `go vet ./...` (després dels pedaços P1/P2) | passed | |
| `xen-node` Windows GUI / macOS / Linux (després dels pedaços P1/P2) | passed | |
| Rèplica Ed25519: signatura vàlida, clau incorrecta, replay, cap secret a la carpeta | passed | `TestReplicaSignaturaIReplay` |
| Hash web_launch_audit ignora `ttfb_ms` | passed | `TestHashWebAuditIgnoraTTFB` |
| Conflicte de rèplica: Keep local / Accept replica | passed | `TestReplicaConflicteNoSobreesccriuRegla`, `TestReplicaAcceptaConflicteNota` |
| `llistaDispositiusVistos` ignora un `snapshot.json` simbòlic | passed | `TestLlistaDispositiusSaltaSnapshotSimbolic` |
