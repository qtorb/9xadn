# Avís d’estat a Inici i Memòria

- Branca: `cursor/avis-estat-panell-bcc5` (base `cursor/v0067-windows-app-5a53`, PR #332)
- Abast: un avís compacte a dalt d’Inici i Memòria (pantalles A–H). Lectura MCP per id d’organisme. Textos Workspace. Sense fusió, sense canvi de versió, sense web pública.

| Prova | Estat | Notes |
|---|---|---|
| `go vet ./...` | passed | local, Linux |
| `go test -race ./cmd/xen-node` | passed | inclou filtres, arxiu, esborrat, sync, temps desconegut i hora d’escriptura |
| `CGO_ENABLED=0` windows/amd64, darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | local |
| Playwright `e2e_avis.py` A–H, C de projecte i C d’arxiu, EN/CA/ES, 390 px | passed | local, binari real |
| Fusió local amb #333 `e78ff82` | pending | cal refer-la després del commit; no es puja |
| D amb fragment de #333 | pending | la fusió anterior va quedar sense el Go de #333 perquè es van copiar fitxers a sobre |
| L1 | not_run | es deixa com estava, tal com demana la revisió |
| L2 | not_run | es deixa com estava, tal com demana la revisió |
| `e2e_execucio.py` i `e2e_nou.js` | not_run | fallades prèvies conegudes |
| `revisio-seguretat` | blocked | cal l’etiqueta `seguretat-revisada`; aquesta PR no la posa |
