# ConteSecret: falsos positius de prefixos i fragment al panell

- Branca: `cursor/contesecret-falsos-positius-c8c8` (des de `main` `d07cad0`)
- Abast: detecció determinista sense expressions regulars. Prefixos sense distingir majúscules. El panell local rep el fragment emmascarat i la posició UTF-16. `app.js` i `i18n.js` queden com a `main`. `ClauSensible` no s'ha canviat.

| Comprovació | Estat | Com |
|---|---|---|
| Negatius de prosa, slugs i `sk-prova` | passed | `TestConteSecretNegatiusLlenguaNormal` |
| AWS seguida d'una altra lletra o dígit, `akia` en minúscules amb dígits, prefixos en majúscules, Authorization amb salt de línia | passed | `TestConteSecretRevisioAWSAuthorizationISK` |
| Claus enganxades en caixa original, alta i baixa | passed | `FuzzConteSecretClauEnganxada` 8s |
| Fragment emmascarat, sense contrasenya d'URL, amb posició UTF-16; MCP sense fragment | passed | `TestMemoriaPanellFalsosPositiusIFragment` |
| `go vet ./...` | passed | local |
| `go test -race ./perimetre ./cmd/xen-node` | passed | local |
| `go test ./...` | passed | local |
| `CGO_ENABLED=0` windows/amd64, darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | local |
| Playwright `e2e_nou.js` | not_run | restaurat a `main`; el CI de navegador no l'executa |
