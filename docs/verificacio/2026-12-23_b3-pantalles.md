# Verificació · B3 · pantalles de l'alta

23/12/2026 · branca `claude/b3-pantalles` · Linux, Go 1.26.12, Node 22, Chromium de Playwright 1.62. Comptes SINTÈTICS. Detall a `docs/builder/47_b3_pantalles.md`.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l .`, `go vet ./...`, `node --check web/xen/beta.js` | Nets |
| passed | `go test -count=1 . ./identitat ./cmd/xen-id ./cmd/xen-local` | `ok` |
| passed | L'alta sencera en un mòbil emulat (Pixel 7), en català, contra l'API de `xen-id` de veritat: avís, errors del formulari, contrasenya massa coneguda, codi equivocat, un altre codi, app d'autenticació, 10 codis baixats, i l'app amb la sessió oberta | `TestAltaAlNavegador` (`XEN_E2E=1`) |
| passed | El mateix en un ordinador, en anglès, amb el QR i «Copy the key» | `TestAltaAlNavegador` |
| passed | Sense places, el tercer visitant veu B10 i no se li demana res (en castellà). Amb les altes aturades, B12 | `TestAltaAlNavegador` |
| passed | La contrasenya arriba al servidor només al cos de `/api/alta/codi`, mai a cap adreça ni capçalera. Res a `localStorage` ni a `sessionStorage`. Cap compte abans del segon factor | `TestAltaAlNavegador` |
| passed | Cap pantalla diu «Xen» ni «pilot» | `TestAltaAlNavegador`, a cada pantalla |
| passed | El QR coincideix mòdul per mòdul amb la biblioteca `qrcode` 8.3.1 de Python | 198 casos en local (22 textos, les 8 màscares i la que tria). `node web/xen/qr_check.mjs`: 22 vectors |
| passed | El servidor diu `tipus` en refusar una contrasenya | `TestAltaHTTP` |
| passed | Desfent cada decisió, una prova falla | 10 mutacions, totes 10 |
| not_run | Un mòbil de debò, i escanejar el QR amb una app d'autenticació de debò | Només emulat. El QR s'ha comparat amb una biblioteca, no llegit amb una càmera |
| not_run | L'enllaç `otpauth://` obrint una app en un iPhone o un Android | No es pot provar en un navegador emulat |
| not_run | El castellà sencer i les pantalles d'error en anglès i castellà | La prova fa el català sencer, l'anglès fins als codis i dues pantalles en castellà |
| not_run | Servit per Caddy al servidor | És de la B9 |

Captures a `docs/verificacio/captures/2026-12-23_alta_*.png` (mòbil emulat, i B5 en ordinador).

## Proves que ja hi eren i han canviat

- `cmd/xen-id/alta_test.go`, `TestAltaHTTP`: hi afegeix la comprovació de `tipus`. Res del que ja comprovava ha canviat.
