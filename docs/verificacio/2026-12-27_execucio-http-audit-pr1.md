# v0.04.4 PR 1: esquema execucio, http_audit SSRF i 9x_comprova_executa

- Branca: `cursor/execucio-http-audit-3534` (des de `main`; `versioApp` es manté a `0.04.3`)
- Abast: bloc opcional `organism.execucio`, runner `http_audit` de només lectura amb guarda SSRF, eina MCP `9x_comprova_executa`. Sense Tier B ni webhooks.

| Comprovació | Estat | Com |
|---|---|---|
| Plantilla i paquet v0.04.3 sense `execucio` | passed | `TestPlantillaV0043SenseExecucio`, `TestPaquetV0043Compatible` |
| Importació desa `execucio` inactiva; l'exportació no porta `actives` | passed | `TestImportExecucioInactiva`, `TestExecActivesNoEsAlRegistre` |
| Validació fail-closed (versió, localhost, camps desconeguts, tipus fora de llista) | passed | `TestImportExecucioInactiva`, `TestDominiIURLExecucio` |
| SSRF: loopback, RFC1918, 169.254.169.254, IPv4-mapped, NAT64, DNS rebinding, redirect privat, redirect no autoritzat | passed | `TestIPPublicaBloquejaPrivades`, `TestHTTPAuditSSRFAmbResolvedorFals` |
| SSRF: 192.0.0.0/24, IPv4-compatible, IPv4-translated, 6to4, Teredo, 100::/64, fec0::/10, 3fff::/20 | passed | `TestIPPublicaBloquejaPrivades` |
| Auditoria correcta, timeout, sostre de 2 MiB, bomba gzip, màxim de redireccions | passed | `TestHTTPAuditOKILimits` |
| MCP: inactiva, pausa, Atura tot, `eines_permeses`, redacció, límit 30/h, ledger sense cos | passed | `TestComprovaExecutaHarness` |
| `go test ./cmd/xen-node` | passed | Linux, 12 s el subconjunt nou |
| `go test ./...` | passed | Linux; `cmd/xen-node` 22.6 s; `lab/graph` 440.9 s |
| Compilació creuada Windows/macOS/Linux `CGO_ENABLED=0` | passed | `GOOS=windows GOARCH=amd64`, `GOOS=darwin`, `GOOS=linux`; `go vet ./cmd/xen-node` |
| Límit de 2 execucions concurrents | passed | `TestLimitConcurrentExecucio` |
