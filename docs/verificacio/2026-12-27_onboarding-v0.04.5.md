# v0.04.5: onboarding, Inici i barra lateral

- Branca: `cursor/onboarding-v0045-8839` (des de `main`)
- Abast: onboarding progressiu de 3 passos, plantilles v0044 reals (SEO/GEO/Google Ads × EN/CA/ES), detecció de `Reconnect` quan el camí del binari ha canviat, Inici i barra lateral per a 720p, `versioApp` `0.04.5`. Sense `exec.Command` nou ni dependències externes.

| Comprovació | Estat | Com |
|---|---|---|
| Càrrega de les 9 plantilles v0044 i substitució de `example.com` | passed | `TestPlantillesV0044CarregaISubstitucio` |
| Matriu d'engegada (primera vegada, dades sense usar, a mitges, acabat, saltat, notes, regles pròpies) | passed | `TestOnboardingTriggerMatrix` |
| `Repeat the setup` crea un organisme nou i no toca els existents | passed | `TestOnboardingCreaNoTrepitja` |
| `Reconnect` quan `claude_desktop_config.json` apunta a un altre binari | passed | `TestReconnectDetectaCamiDesfasat` |
| `onboarding.json` 0600 i `DisallowUnknownFields` | passed | `TestOnboardingFitxerDesconegutIPermisos` |
| XSS: el panell nou no fa servir `innerHTML` | passed | `TestPanellNouOnboardingXSS`, `TestPanellNouSenseHTMLNiRecursosExterns` |
| `versioApp`, User-Agent i winres `0.04.5` | passed | `TestVersioApp0045`, `TestVersionNumeric` |
| `go test ./cmd/xen-node` | passed | Linux, 22.1 s |
| `go test -race ./cmd/xen-node` | passed | Linux, 38.4 s |
| `go vet ./cmd/xen-node` | passed | |
| `CGO_ENABLED=0` Windows/macOS/Linux | passed | `GOOS=windows GOARCH=amd64`, `GOOS=darwin`, `GOOS=linux` |
| `go test ./...` | passed | Linux; `lab/graph` 444.1 s |
| Onboarding al panell (Choose, Web, Permís, Allow, Home) | passed | Chromium 1280×720 i 1093×614; Allow al primer clic |
| Onboarding a Windows amb Claude Desktop i Grok Build reals | not_run | no hi ha aquests clients en aquest entorn |
