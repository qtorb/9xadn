# v0.04.6: Windows, onboarding i plantilles Google Ads de 20 regles

- Branca: `cursor/v0046-windows-onboarding-37bd` (des de `main`)
- Abast: arrencada Windows sense consola, safata, instància única a 8790, onboarding sense argot, 7 errors d'estat, plantilles Google Ads v0044 de 20 regles, `versioApp` `0.04.6`. Les mètriques anònimes es mantenen actives per defecte (opt-out).

| Comprovació | Estat | Com |
|---|---|---|
| `Cache-Control: no-store, max-age=0` a HTML/JS/CSS | passed | `TestCacheControlNoStorePanell` |
| Testimoni d'aturada d'instància: 0600, 403 sense token, absent de `/api/estat` | passed | `TestInstanciaTancaToken` |
| Tornar enrere 5 vegades deixa un sol organisme | passed | `TestOnboardingBackIdempotent` |
| Normalització `https://www.acme.com/path` → `acme.com` | passed | `TestNormalitzaDominiViu` |
| IA persistida en recarregar el pas 3 | passed | `TestOnboardingIAPersistida` |
| Home no diu «Reads your rules» si encara no hi ha lectura | passed | `TestHomeEtiquetaNoVerificada` |
| Mètriques anònimes actives per defecte | passed | `TestTelemetriaPerDefecteOn` |
| Plantilles Google Ads EN/CA/ES amb 20 regles i fitxers byte-idèntics | passed | `TestPlantillaAds20Regles`, `cmp` amb els fitxers adjunts |
| Importar en net no deixa Multi-LLM Context | passed | `TestImportSenseLlavor` |
| API de processos de Claude (només lectura) | passed | `TestProcesClaudeAPI` |
| `versioApp`, User-Agent i winres `0.04.6` | passed | `TestVersioApp0046`, `TestVersionNumeric` |
| `go test ./...` | passed | Linux, 451.7 s |
| `go test ./cmd/xen-node` | passed | Linux, 22.6 s |
| `go test -race ./cmd/xen-node` | passed | Linux, 42.8 s |
| `go vet ./cmd/xen-node` | passed | |
| `CGO_ENABLED=0` Windows GUI (`-H=windowsgui`, subsystem 2), macOS amd64/arm64, Linux amd64 | passed | |
| MCP stdio `initialize` amb pipes | passed | binari Linux |
| Onboarding a Windows amb Claude Desktop i Grok Build reals | not_run | no hi ha aquests clients en aquest entorn |
| Safata de Windows en un PC real | not_run | compilat, no executat en Windows |
| `panell.url` d'una versió antiga no reobre el panell vell; intenta el handoff i avisa | passed | `TestModeAppPanellURLVersioAntigaNoReobre` |
| Importar un `.9x` desa `organisme_id` i Back no duplica | passed | `TestImportDesaOrganismeID` |
