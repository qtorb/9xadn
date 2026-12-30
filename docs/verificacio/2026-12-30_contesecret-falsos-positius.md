# ConteSecret: falsos positius de prefixos i fragment al panell

- Branca: `cursor/contesecret-falsos-positius-c8c8` (des de `main` `d07cad0`)
- Abast: `ConteSecret` deixa de fer `strings.Contains` en minúscules. Cada prefix exigeix límit de paraula i una forma creïble de credencial, sense expressions regulars. El panell local mostra el fragment; MCP, registres i telemetria no. `ClauSensible` no s'ha canviat.

| Comprovació | Estat | Com |
|---|---|---|
| `masia`, `Asia`, `fantasia`, `demasiado`, `desk-top`, `risk-based`, `basic plan` no es bloquegen | passed | `TestConteSecretNegatiusLlenguaNormal`, `TestMemoriaPanellFalsosPositiusIFragment` |
| Claus sintètiques per cada format, també al mig, entre cometes, rere `=` o `:`, i en diverses línies | passed | `TestConteSecretPositiusSintetics`, `TestTrobaSecretContextos` |
| URL amb usuari i contrasenya, també si no és el primer `://` | passed | `TestConteSecretURLSegonaOcurrencia`, `TestAillamentSecretsARTEX` |
| El panell torna el fragment; MCP no el torna ni el secret | passed | `TestMemoriaPanellFalsosPositiusIFragment` |
| `FuzzConteSecret` 5s | passed | `go test ./perimetre -fuzz FuzzConteSecret -fuzztime 5s` |
| `go vet ./...` | passed | local |
| `go test ./...` | passed | local |
| `CGO_ENABLED=0` windows/amd64, darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | local |
| Playwright `e2e_nou.js` | not_run | el CI de navegador no l'executa; el text CA conserva «sembla una contrasenya» |
