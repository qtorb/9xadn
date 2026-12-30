# Avís d’estat a Inici i Memòria

- Branca: `cursor/avis-estat-panell-bcc5` (base `cursor/v0067-windows-app-5a53`, PR #332)
- Abast: un avís compacte a dalt d’Inici i Memòria (pantalles A–H). Lectura MCP per id d’organisme. Textos Workspace. Sense fusió, sense canvi de versió, sense web pública.

| Prova | Estat | Notes |
|---|---|---|
| `go vet ./...` | passed | local, Linux |
| `go test ./cmd/xen-node` | passed | inclou `TestLectura*` i `TestAvisLecturaAPISenseContingut` |
| `CGO_ENABLED=0` windows/amd64, darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | local |
| Playwright `e2e_avis.py` A–H, 3→4, altre organisme, edició nova, EN/CA/ES, 390 px | passed | local, binari real; C de finestra simulada amb `finestra_propia`. Sense #333, D queda en el missatge genèric i enfoca el camp |
| `e2e_execucio.py` i `e2e_nou.js` | not_run | fallades prèvies conegudes |
| Fusió local amb #333 `e78ff82` | passed | sense conflicte; no s’ha pujat |
| D amb fragment de #333 | passed | fragment emmascarat com a text; selecció UTF-16 amb accents, emoji, títol, cos i URL amb credencial; l’espai inicial es compensa |
| `+ Nova nota` a 390 px | passed | el botó no es parteix |
| `revisio-seguretat` | blocked | cal l’etiqueta `seguretat-revisada`; aquesta PR no la posa |
