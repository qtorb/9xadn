# v0.04.4 PR 2: accions Tier B amb aprovació (aplica_nota, exporta_artefacte)

- Branca: `cursor/execucio-tier-b-b20d` (des de `main` @ `8bc9590`; `versioApp` es manté a `0.04.3`)
- Abast: `execucio` opcional a `9x_accio_proposa`, `execucions.json`, execució idempotent només a `POST /api/aprova`. Sense webhooks ni UI de diff (PR 3).

| Comprovació | Estat | Com |
|---|---|---|
| Sense `execucio`, comportament v0.04.3; `mcp-porta.json` intacte | passed | `TestProposaSenseExecucioCompatible` |
| Capacitats inactives, pausa i Atura tot en proposar | passed | `TestProposaExecucioRefusos` |
| Capacitats inactives, pausa, SHA-256 alterat i Atura tot en aprovar | passed | `TestAprovaRefusosITamper` |
| `aplica_nota` sobre `nomes_lectura`, historial, `autor: huma`, `regles_humanes` intactes, doble aprovació | passed | `TestAplicaNotaNomesLecturaIHistorial` |
| `versio_base`/`sha256_base` obsolets → `obsoleta`; Guardian i secret en execució | passed | `TestAplicaNotaObsoletaSecretIGuardian` |
| `en_curs` → `fallida_interrompuda` en arrencar; no es reintenta | passed | `TestRecuperaEnCursInterrompuda` |
| Quatre formats d'exportació, BOM+CRLF, fórmula CSV refusada | passed | `TestExportaQuatreFormatsIFormula`, `TestRedirectStatusInvalid` |
| Noms reservats de Windows i confinament `os.Root` | passed | `TestSanitzaIConfinamentExport` |
| Cursa de doble aprovació | passed | `TestDobleAprovaConcurrent` |
| JSON canònic determinista | passed | `TestJSONCanonicDeterminista` |
| `go test ./cmd/xen-node` | passed | Linux, 25.0 s |
| `go test -race ./cmd/xen-node` | passed | Linux, 43.5 s |
| `go test ./...` | passed | Linux; `cmd/xen-node` 25.2 s; `lab/graph` 577.6 s |
| `go vet ./cmd/xen-node` | passed | |
| `CGO_ENABLED=0` Windows/macOS/Linux | passed | `GOOS=windows GOARCH=amd64`, `GOOS=darwin`, `GOOS=linux` |
