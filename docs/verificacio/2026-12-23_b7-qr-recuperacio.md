# Verificació · B7 · El QR a la pantalla R4

23/12/2026 · branca `claude/project-thread-pozfh4`, sobre `main` a `ccb489a` · Linux, Go 1.27.5, Chromium amb Playwright 1.62.0 (Python). Compte SINTÈTIC.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | A l'ordinador, R4 ensenya el QR de la mateixa clau, i la recuperació s'acaba | `TestEnllacosAlNavegador`, contra l'API de `xen-id` |
| passed | Al mòbil no hi ha QR | `TestEnllacosAlNavegador` (Pixel 7 emulat) |
| passed | Si `qr.mjs` no carrega, queda la clau i la recuperació s'acaba | `TestEnllacosAlNavegador` |
| passed | El QR no es queda a la pàgina en acabar, ni si arriba tard | `TestEnllacosAlNavegador` |
| passed | R4 amb el QR no es desplaça de costat a 320 i 1280 px | `TestEnllacosAlNavegador` |
| passed | Un lector independent (`zxing-cpp`) llegeix l'adreça `otpauth://` de la captura | A mà, sobre `captures/2026-12-23_b7_r4_qr.png` |
| passed | 7 mutacions sobre `xen.js` | Les 7 fan fallar `TestEnllacosAlNavegador` |
| passed | `gofmt -l`, `go vet ./...`, `go test -race -count=1 . ./cmd/xen-id ./cmd/xen-local` | Nets, `ok` |
| not_run | Escanejar-lo amb un mòbil i una app d'autenticació de veritat | Cal un mòbil |
| not_run | Darrere de Caddy | B9: ha de servir `qr.mjs` com a `text/javascript` |
