# v0.04.4 PR 3: panell d'activació i targeta Tier B

- Branca: `cursor/execucio-panell-ui-c081` (des de `main` @ `41f1bcb`)
- Abast: carta d'activació a Inici, interruptor a Configuració → Organisme, diff/preview del motor a la targeta de decisió, `versioApp` `0.04.4`. Sense webhooks ni `exec.Command`.

| Comprovació | Estat | Com |
|---|---|---|
| Sense `execucio`, onboarding i Inici com v0.04.3 | passed | `e2e_nou.js`, `TestActivacioExecucioPanell` |
| Carta Activate / Not now i `POST /api/organismes/execucio` | passed | `e2e_execucio.py`, `TestActivacioExecucioPanell` |
| Settings mostra dominis, comprovacions i accions | passed | `e2e_execucio.py` |
| Diff Now/After de `aplica_nota` des de `execucions.json` i la nota actual | passed | `TestPanellDiffIPreview`, `TestPanellDiffObsoletaSiNotaCanvia` |
| Preview de 5 files, recompte i format de `exporta_artefacte` | passed | `TestPanellDiffIPreview`, `e2e_execucio.py` |
| `9x_accio_estat` sense diff ni valor nou | passed | `TestPanellDiffIPreview` |
| HTML de notes i paràmetres com a text | passed | `e2e_execucio.py`, `TestPanellEscapaAlMotorNoAlHTML`, `TestPanellNouSenseHTMLNiRecursosExterns` |
| Resultat `feta` i Copy path | passed | `e2e_execucio.py` |
| `versioApp`, User-Agent i winres `0.04.4` | passed | `TestVersioApp0044`, `TestVersionNumeric` |
| `go test ./cmd/xen-node` | passed | Linux, 24.6 s |
| `go test -race ./cmd/xen-node` | passed | Linux, 39.3 s |
| `go vet ./cmd/xen-node` | passed | |
| `CGO_ENABLED=0` Windows/macOS/Linux | passed | `GOOS=windows GOARCH=amd64`, `GOOS=darwin`, `GOOS=linux` |
| `go test ./...` | passed | Linux; `cmd/xen-node` 24.6 s; `lab/graph` 575.0 s |
| `e2e_nou.js` | passed | recorregut v0.04.3, 45 pantalles |
| `e2e_execucio.py` | passed | activació, diff, preview, EN/CA/ES |
