# v0.04.6: Windows, onboarding i mètriques opt-in

- Branca: `cursor/v0046-windows-onboarding-0db8` (des de `main` @ `a335472`, v0.04.5)
- Abast: arrencada Windows sense consola, safata, instància única a 8790, onboarding sense argot, 7 bugs d'estat, plantilles Google Ads de 20 regles, mètriques apagades per defecte, `versioApp` `0.04.6`.
- Plataforma de les proves automàtiques: Linux amd64. Compilació creuada Windows/macOS. El binari Windows no s'ha executat en un PC Windows real en aquesta PR.

| Estat | Prova | Evidència |
|---|---|---|
| passed | `go test ./...` | tots els paquets ok, inclòs `lab/graph` |
| passed | `go test -race ./cmd/xen-node` | ok |
| passed | `go vet ./cmd/xen-node` | ok |
| passed | `CGO_ENABLED=0` Windows `-H=windowsgui`, macOS amd64/arm64, Linux amd64 | binaris generats |
| passed | Plantilles Google Ads v0044 EN/CA/ES byte-idèntiques als fitxers adjunts, 20 regles | `cmp` + `TestPlantillaAds20Regles` |
| passed | Mètriques per defecte OFF + opt-in | `TestPerDefecteActivaOptOut`, `TestTelemetriaAPIEstatIToggle`, `TestTelemetriaDefecteOff` |
| passed | `Cache-Control: no-store, max-age=0` a HTML/JS/CSS | `TestCacheControlNoStorePanell` |
| passed | Testimoni de tancament d'instància: 0600, refusat amb Origin / testimoni dolent / cross-site | `TestInstanciaTancaTestimoni` |
| passed | Back idempotent: un sol organisme | `TestOnboardingBackIdempotent` |
| passed | Normalització de domini | `TestNormalitzaDominiOnboarding` |
| passed | IA persistida al pas 3 | `TestOnboardingIAPersistida` |
| passed | Skip/Import sense Multi-LLM Context visible | `TestSkipIImportSenseMultiLLM`, `TestOnboardingNoDeixaLlavorSiSembraAbans` |
| passed | MCP stdio amb pipes | `TestMCPStdioAmbPipes` |
| not_run | MCP stdio d'un exe `-H=windowsgui` en Windows real | `TestWindowsGUIBuildIStdio` només corre a `GOOS=windows`; aquesta màquina és Linux |
| not_run | Icona de safata i doble clic sense consola en Windows 11 real | compilat; no executat aquí |
| not_run | Reinici real de Claude Desktop (`Claude.exe`) en Windows | detecció `/proc` provada a Linux (`TestProcesClaudeAPI`); Windows no executat |
| passed | Panell local 1280×720 i 1024×460: pas 1, domini, idioma, Connect, Home sense llavor, Privacy | captures a `/opt/cursor/artifacts/r2/` |
