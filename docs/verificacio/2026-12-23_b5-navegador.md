# Verificació · B5 (2 de 2) · baixar l'organisme des de l'app

23/12/2026 · branca `claude/b5-navegador` · Linux, Go 1.26.12, Chromium amb Playwright 1.62.0 (Python), emulant un Pixel 7. Organisme SINTÈTIC.

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l .`, `go vet ./...` | Nets |
| passed | `go test -race -count=1 . ./cmd/xen-local` | `ok` |
| passed | `node adapter/ninex/web/check.mjs` | Vectors `.9x` sense canvis |
| passed | Baixar en un navegador de mòbil emulat, importar en una carpeta buida i `verify`, amb el mateix SHA-256 de la trajectòria. Un cop actiu i un cop en pausa | `TestBaixaAlNavegador`: amb el lector de Go i amb `xen-run importa` i `xen-run verify` de veritat |
| passed | La frase no surt a cap petició | La prova mira URL, capçaleres i cos de totes les peticions, al navegador i al servidor |
| passed | La frase no es queda a la pàgina | Camps buits, absent del document, `localStorage` i `sessionStorage` buits |
| passed | Amb la frase equivocada, `importa` no escriu res | `TestBaixaAlNavegador` |
| passed | Frase curta i frases diferents: el seu missatge i cap petició | `TestBaixaAlNavegador` |
| passed | Ocupat, límit de l'hora, fallada i resposta sense organisme: el seu missatge, cap fitxer i cap reintent | `TestBaixaAlNavegador` |
| passed | «Torna'l a baixar» dona el mateix fitxer sense demanar res al servidor | `TestBaixaAlNavegador` |
| passed | La còpia de `ninex.mjs` de l'app és igual que la dels vectors | `TestNinexDeLApp` |
| passed | Textos del lliurament 13 presents; l'app no coneix cap ruta més que `exporta` | `TestAppXen` |
| passed | Mutacions sobre `xen.js` | 12 de 13 fan fallar alguna prova. La que queda és equivalent: sense la comprovació de «hi ha trajectòria», una resposta buida falla igualment en xifrar, amb el mateix missatge |
| passed | Captures de E1 i E2 | `docs/verificacio/captures/2026-12-23_b5_e1.png` i `…_e2.png` |
| not_run | En un mòbil de debò (Safari d'iOS, Chrome d'Android) | Només Chromium emulat |
| not_run | Contra `xen-api` i el motor de veritat, amb Caddy | B9. La prova serveix l'app amb un servidor de prova que respon com el motor |
| not_run | Criteris d'accessibilitat del lliurament 13, amb lector de pantalla | Hi ha rols, etiquetes i focus; no s'ha passat cap lector |

## Proves que ja hi eren i s'han canviat

- `app_xen_test.go`, `TestAppXen`: la llista de rutes que l'app coneix inclou `/api/xen/exporta`, i hi ha els textos nous.
- `cmd/xen-local/app_test.go`, `TestApp`: `xen-local` amaga «Compte» en lloc de «Surt».
- `.github/workflows/check.yml`: un pas nou executa `TestBaixaAlNavegador` després d'instal·lar Playwright. Sense Playwright la prova se salta; al CI, amb `XEN_E2E=1`, ha de córrer.
