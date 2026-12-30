# ConteSecret: falsos positius de prefixos i fragment al panell

- Branca: `cursor/contesecret-falsos-positius-c8c8` (des de `main` `d07cad0`)
- Abast: `ConteSecret` deixa de fer `strings.Contains` en minúscules. Prefixos distintius sense límit esquerre; `sk-`/`xai-` amb límit de paraula o cos aleatori si van enganxats. Sense expressions regulars. El panell local mostra el fragment; MCP, registres i telemetria no. `ClauSensible` no s'ha canviat.

| Comprovació | Estat | Com |
|---|---|---|
| `masia`, `Asia`, `fantasia`, `demasiado`, `desk-top`, slugs kebab-case i paràgrafs CA/ES/EN no es bloquegen | passed | `TestConteSecretNegatiusLlenguaNormal` |
| Cada format en context: sol, `=`, `:`, cometes, lletra, `é`, dígit, `_`, `\n` escapat, i sufixos `,` `"` `_` `.` | passed | `TestConteSecretContextosTotsElsFormats` |
| Claus enganxades que la revisió de `4a8219f` deixava passar | passed | reproducció local i `TestTrobaSecretContextos` |
| Bearer/Basic amb espai, tabulador o salt de línia | passed | `TestConteSecretBearerSeparadors` |
| Prosa «basic understanding», «Basic configuration», «bearer responsibilities» i variants de títol o punt final no es bloquegen; Authorization: Basic amb lletres sí | passed | `TestConteSecretNegatiusLlenguaNormal`, `TestConteSecretBasicBearerParaulaPlana` |
| Claus incrustades en text aleatori sempre detectades | passed | `TestConteSecretDiferencialIncrustat`, `FuzzConteSecretClauIncrustada` 5s |
| `FuzzConteSecret` 5s | passed | local |
| El panell torna el fragment; MCP no el torna ni el secret | passed | `TestMemoriaPanellFalsosPositiusIFragment` |
| `go vet ./...` | passed | local |
| `go test ./...` | passed | local, després d'aquest canvi |
| `CGO_ENABLED=0` windows/amd64, darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 | passed | local |
| Playwright `e2e_nou.js` | not_run | el CI de navegador no l'executa |
