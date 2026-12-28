# v0.05.0: onboarding de tres passos i UI neta

- Branca: `cursor/v0050-ultra-clean-ui-69e1` (des de `main` `fd2add6`, v0.04.9)
- Abast: `versioApp` `0.05.0`; onboarding de tres passos sense barra lateral; Inici centrat i sense graella de tres caixes; barra de quatre ítems; Ajustos amb mètriques, IA, rèplica, activitat, pausa, idioma, guia i ajuda. Es conserven les API, les 8 eines MCP, workspaces, rèplica Ed25519, exploració programada, `web_launch_audit`, `wifi_posture`, `POST /api/relleu` i els 10 esdeveniments tancats d'Umami.

| Comprovació | Estat | Com |
|---|---|---|
| `versioApp`, User-Agent i winres `0.05.0` | passed | `TestVersioApp0050`, `TestVersionNumeric` |
| `GET /api/estat` exposa `versio: "0.05.0"` | passed | `TestVersioApp0050` |
| Onboarding fresc obre el pas `organisme`; Skip desa Multi-LLM Context | passed | `TestOnboardingTresPassosISkip`, `TestOnboardingAPI` |
| Crear Digital Defense Explorer i Google Ads sense domini | passed | `TestOnboardingCreaDefensaIAdsSenseDomini` |
| Usuari amb notes o onboarding completat/saltat no queda atrapat | passed | `TestOnboardingTriggerMatrix` |
| Panell: 4 ítems, textos EN/CA/ES, sense `Cursor` | passed | `TestPanellV0050UINeta`, `TestPanellNouOnboardingXSS` |
| 8 eines MCP, workspaces, rèplica, exploració, relleu | passed | proves existents de `cmd/xen-node` |
| Telemetria: 10 esdeveniments, `channel`, `last-telemetry.json`, opt-out | passed | `TestTelemetriaClosedListNode`, proves d'`adapter/telemetria` |
| `go test -race ./...` | passed | Linux, 549 s |
| `go vet ./...` | passed | |
| Panell local 1280x800 i 390 px: onboarding, Inici, Ajustos, EN/CA/ES | passed | Playwright Chromium contra `127.0.0.1:8790` |
| Reobrir la guia amb `dades_usades` mostra el pas 1 i Continue | passed | `TestReobreOnboardingAmbDadesUsades`; `e2e_v0050.py` |
| Pas 2 es queda i mostra lectura connectada; Continue va al pas 3 | passed | `TestPas2NoSurtQuanHiHaLectura`; `e2e_v0050.py` |
| Explore now en organisme fresc no fa 400 i obre Exploració | passed | `TestExploraOrganismeFrescSense400`; `e2e_v0050.py` |
| Selector EN · CA · ES durant l'onboarding; Ajustos sense duplicats | passed | `TestPanellOnboardingLlenguaIAjustosNets`; `e2e_v0050.py` |
| Revisió en un PC Windows i un Mac reals | not_run | compilat, no executat en aquests sistemes |
| Revisió de seguretat creuada Windows/macOS | not_run | la PR queda oberta per a aquesta revisió |
