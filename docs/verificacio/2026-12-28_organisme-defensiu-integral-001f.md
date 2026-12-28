# v0.06.0: Organisme Defensiu Integral (fase 1) i port 18790

- Branca: `cursor/organisme-defensiu-integral-001f` (des de `main` `1025ae7`, v0.05.2)
- Abast: `versioApp` `0.06.0`; panell per defecte a `127.0.0.1:18790`; rebuig explícit dels ports 8787, 8788 i 8790; plantilla `integral-defense` EN/CA/ES; sensors de només lectura `ai_processes`, `ai_ports` i `ai_connections`; llista local `ai-approved-apps` (0600, sense exportació ni sincronització); panell amb cartes defensives sense JSON cru. La PR no es fusiona: queda pendent la revisió de seguretat creuada.

| Comprovació | Estat | Com |
|---|---|---|
| `versioApp`, User-Agent `0.06.0` | passed | `TestVersioApp0060`, `GET /api/estat` |
| Port per defecte `18790`; 8787/8788/8790 rebutjats | passed | `TestPortPerDefecte18790IReservats`; `panell --addr 127.0.0.1:8790` |
| Plantilla `integral-defense` EN/CA/ES, schema 1, exploració apagada | passed | `TestPlantillaIntegralV0060`, `TestPlantillesV0044CarregaISubstitucio` |
| `ai_processes` / `ai_ports` / `ai_connections` sense `url` ni `inclou` | passed | `TestTipusDefensaValidacio` |
| Tipus desconegut a MCP: fail closed, sense caure a `http_audit` | passed | `TestMCPDesconegutFailClosed` |
| Secrets de prova no surten; configs només amb `Lstat` | passed | `TestSecretsConfigNoSurten` |
| Aprovar/revocar apps, fitxer 0600, l'alerta d'exposició es manté | passed | `TestAppsAprovadesLocalIAlertes` |
| Format del panell sense JSON cru, `[EVIDENCE]` ni hashes | passed | `TestPanellFormatDefensaSenseRaw` |
| `go test ./...` | passed | Linux, 418 s (xen-node 23 s; lab/graph 378 s) |
| `go vet ./cmd/xen-node` | passed | |
| `CGO_ENABLED=0` `linux/amd64` `linux/arm64` `darwin/amd64` `darwin/arm64` `windows/amd64` | passed | `go build ./cmd/xen-node` |
| Panell local: onboarding Integral Defense, Exploració, Inici, EN/CA/ES | passed | Playwright Chromium contra `127.0.0.1:18790` |
| Host/Origin a `/api/defensa` | passed | Host estrany 403; Origin estrany 403 |
| Execució real en un PC Windows i un Mac | not_run | compilat, no executat en aquests sistemes |
| Revisió de seguretat creuada Windows/macOS | not_run | la PR queda oberta per a aquesta revisió |
| MCP HTTP rebutja 8787/8788/8790 | passed | `TestEscoltaPortsReservats`, `TestPortPerDefecte18790IReservats` |
| Aprovar una app no silencia l'alerta LAN a `ai_connections` | passed | `TestAppsAprovadesLocalIAlertes` |
| Fils del nucli Linux no marquen cobertura parcial | passed | `TestLinuxFilsKernelNoMarquenParcial` |
| Notes defensives fora de `OrganismesMCP` | passed | `TestNotesDefensaNoSincronitzenColonia` |
| Motius de port i18n, recompte real i toast Autoritzada | passed | `TestPanellCopiaDefensaI18n` |
