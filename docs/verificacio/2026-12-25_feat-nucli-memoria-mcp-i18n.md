# Verificació — nucli xen-node: memòria editable, MCP en 1 clic i panell CA/ES/EN

- Branca: `feat-nucli-memoria-mcp-i18n` (des de `2361e1e`)
- Data: 25/12/2026 · Plataforma: Linux (box), Go estable

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `go test ./...` | tots els paquets ok |
| passed | `go test -race ./cmd/xen-node/...` | ok |
| passed | `go test . -run TestArchitecture` | ok |
| passed | `go vet ./...`, `GOOS=windows go vet ./cmd/xen-node`, `GOOS=darwin go build ./cmd/xen-node` | sense avisos |
| passed | `TestMemoriaPanellEditableINomesLectura` | crear/editar/marcar/esborrar des del panell; MCP no pot sobreescriure un bloc només lectura; lectura amb `nomes_lectura`; secrets refusats; proteccions Host/Origin/Sec-Fetch-Site |
| passed | `TestMemoriaNomesLecturaIEsborradaAmbSincronitzacio` | la sincronització no trepitja un bloc només lectura ni fa reaparèixer una nota esborrada |
| passed | `TestRutaConfigClient`, `TestConnectaMCPFitxerNou`, `TestConnectaMCPFusionaIFaCopia`, `TestConnectaMCPRefusaJSONMalmes`, `TestPanellConnectaMCPEndpoints` | rutes per SO, fitxer nou, fusió sense perdre servidors, còpia amb data, refús de JSON malmès; HOME temporal |
| passed | Captures amb Chromium headless del panell real amb dades MCP sembrades | `/workspace/ux-9xadn/v025-*.png` |
| not_run | Connexió en 1 clic a Claude Desktop/Cursor reals a Windows/macOS | pendent de la prova de diumenge 27/12 |
