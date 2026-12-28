# v0.04.8: Inici centrat en l'organisme, versió visible, Exploració/Rèplica i relleu d'instància

- Branca: `cursor/v0048-home-handoff-ux-2ddf` (des de `main` `7b1b321`, v0.04.7)
- Abast: `versioApp` `0.04.8`; versió al peu de la barra; Exploració i Rèplica com a ítems de primer nivell; Inici centrat en l'organisme; recompte real de notes; estat «Needs reconnect»; `POST /api/relleu` amb testimoni loopback; self-heal del camí MCP. Les mètriques anònimes es mantenen actives per defecte (opt-out).

| Comprovació | Estat | Com |
|---|---|---|
| `versioApp`, User-Agent i winres `0.04.8` | passed | `TestVersioApp0048`, `TestVersionNumeric` |
| `GET /api/estat` exposa `versio: "0.04.8"` | passed | `TestVersioEstat0048` |
| Peu de barra `9xADN v0.04.8` i nav Exploració/Rèplica | passed | `TestPanellV0048NavIVersio`; panell local 1280x720 |
| Recompte de notes coherent amb la memòria de l'organisme actiu | passed | `TestNotesIReconnectSenseContradiccio` |
| Camí MCP antic → `cal_reconnectar` / Needs reconnect | passed | `TestNotesIReconnectSenseContradiccio`; `GET /api/mcp/clients` |
| `POST /api/relleu` sense testimoni o testimoni incorrecte → 403 | passed | `TestRelleuTokenIHandoff` |
| Handoff amb testimoni vàlid tanca la instància | passed | `TestRelleuTokenIHandoff` |
| Self-heal atòmic: actualitza `9xadn` i conserva altres servidors | passed | `TestAutoReparaCamiMCP` |
| Self-heal no toca configuracions sense `9xadn` | passed | `TestAutoReparaCamiMCP` |
| Self-heal no reescriu un embolcall que no és un binari `xen-node` | passed | `TestAutoReparaNoTocaEmbolcall` |
| La targeta d'aprovació torna a mostrar valor actual, recurs, evidència i petició completa | passed | `TestCampDecideixPendentDetall` |
| Instància pre-v0.04.8 (404) mostra avís de safata | passed | `TestModeAppPanellURLVersioAntigaNoReobre` |
| `go test ./cmd/xen-node` | passed | Linux, 21.8 s |
| `go test -race ./cmd/xen-node` | passed | Linux, 38.3 s |
| `go test -race ./...` | passed | Linux, 670 s (després, xen-node reexecutat) |
| `go vet ./...` | passed | |
| `xen-node` Windows GUI (`-H=windowsgui`), macOS amd64/arm64, Linux amd64 | passed | `file` confirma PE GUI |
| `GOOS=windows GOARCH=amd64 go build ./...` | failed | paquets aliens (`xen-api`, `xen-id`, `xen-motor`) usen `syscall.Umask` / `O_NOFOLLOW`; `cmd/xen-node` sí compila |
| `GOOS=darwin` i `GOOS=linux` `go build ./...` | passed | |
| Panell local: onboarding de 3 passos en un usuari nou | not_run | la sessió de prova ja tenia dades; el recorregut no s'ha tornat a obrir en aquest entorn |
| Revisió en un PC Windows i un Mac reals | not_run | compilat, no executat en aquests sistemes |
| Revisió de seguretat creuada Windows/macOS | not_run | la PR queda oberta per a aquesta revisió |
