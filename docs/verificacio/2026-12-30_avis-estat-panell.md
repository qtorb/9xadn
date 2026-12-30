# Avís d’estat a Inici i Memòria

- Branca: `cursor/avis-estat-panell-bcc5` (base `cursor/v0067-windows-app-5a53`, PR #332)
- Abast: un avís compacte a dalt d’Inici i Memòria (pantalles A–H). Lectura MCP per id d’organisme. Textos Workspace. Sense fusió, sense canvi de versió, sense web pública.

| Prova | Estat | Notes |
|---|---|---|
| `go vet ./...` | passed | local, Linux |
| `go test ./cmd/xen-node` | passed | inclou `TestLectura*` i `TestAvisLecturaAPISenseContingut` |
| `CGO_ENABLED=0` windows/amd64, darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | local |
| Playwright `e2e_avis.py` A–H, 3→4, altre organisme, edició nova, EN/CA/ES, 390 px | passed | local, binari real; C de finestra simulada amb `finestra_propia` |
| `e2e_execucio.py` i `e2e_nou.js` | not_run | fallades prèvies conegudes |
| `git merge-tree` amb #333 | passed | conflictes només a `app.js` i `i18n.js`; aquesta PR es queda la UI de D |
| D amb fragment de #333 | passed | fusió local amb el Go de #333; el fragment es mostra com a text |
| `revisio-seguretat` | blocked | cal l’etiqueta `seguretat-revisada`; aquesta PR no la posa |
