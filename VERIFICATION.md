# Verificación local · Individu

Linux amd64, Go 1.25.5, Node 24.22.3, npm 11.19.1, Python 3.12, Playwright 1.62.0, Chromium 156.0.8078.79. Fixtures sintéticos.

| Estado | Comando o prueba | Evidencia |
|---|---|---|
| passed | npm ci && npm audit && npm run build | 0 avisos de vulnerabilidad npm, compilación WASM, TypeScript estricto y bundle |
| passed | go vet ./... y GOOS=js GOARCH=wasm go vet ./cmd/web | Sin diagnósticos |
| passed | go test -race ./... | TestReplay, TestReject y semillas de fuzz, sin carreras detectadas en núcleo |
| passed | go test ./core -fuzz FuzzParse -fuzztime 3s -parallel 2 | 101526 ejecuciones |
| passed | GOOS=js GOARCH=wasm govulncheck ./... | v1.11.0, 0 vulnerabilidades alcanzables detectadas. 4 avisos en paquetes importados y 49 en módulos, sin llamadas detectadas a los símbolos afectados |
| passed | CHROMIUM=/usr/bin/chromium python3 e2e.py | 360 y 1366 px, nacimiento, guardar, afinidad 70 → 73, recarga offline, copia, borrado, rechazo de frase errónea y recuperación de UUID y afinidad sin red externa |
| not_run | Dispositivos físicos, instalación nativa, Safari, piloto y medición energética | Sin evidencia disponible |

Para ejecutar E2E instala playwright==1.62.0 y Chromium. Alternativamente usa python3 -m playwright install chromium y omite CHROMIUM. La prueba sirve dist en loopback temporal.

Fallos iniciales corregidos y repetidos: extracción de metadatos Git en el worktree (buildvcs desactivado), JSX clásico sin React global (runtime automático) y selector incompleto de afinidad en E2E. El estado remoto de CI se consulta en el PR. Protección de rama no modificada.

## Iteración de explicabilidad

- passed · go test -race ./... con TestExplanation para puntuación, empate, cambio de tema y salida del séptimo día sin pérdida de historial.
- passed · go vet de núcleo y adaptador WASM y fuzzing de 3 segundos con dos procesos (83.316 ejecuciones).
- passed · npm run build y CHROMIUM=/usr/bin/chromium python3 e2e.py en 360 y 1366 px. La primera ficha guardada produce 120 puntos en la siguiente propuesta y una decisión de naturaleza en la semana. Recarga sin conexión y restauración correctas.

## Xen Lab v1 · Linux amd64, Go 1.25.5, Chromium

- passed · go test -v ./cmd/xen. TestResume reproduce 180 + 185 días y rechaza historial alterado. TestCohort verifica saldos, elección máxima y conservación de pistas en 30 pares, semillas 1–30.
- Resultados adaptativo / fijo: 21.937 / 17.047 hallazgos, 21.885 / 15.623 procesados, 936.676 / 922.777 créditos. 30 de 30 pares favorables en procesados. Exploratorio tras corregir desempate sesgado y ajustar la regla de abandono, sin conjunto de validación independiente.
- passed · CHROMIUM=/usr/bin/chromium python3 cmd/xen/browser.py any.html con informe de 365 días servido en memoria offline a 360 y 1366 px. Reproducción, pausa, cambio de brazo, final y diez opciones. Corregida colisión JS con window.top.
- passed · govulncheck ./... v1.11.0. Primer intento con html/template dio siete alertas. Eliminado el motor de plantillas, ahora JSON canónico en bloque inerte. Cero símbolos afectados en el reanálisis, cuatro avisos en paquetes y 49 en módulos.
- not_run · dispositivos físicos y actividad en tiempo real. Los ensayos son enteramente sintéticos.

## Digest · Linux amd64, Go 1.26.12

- failed → passed · govulncheck v1.11.0 ./... detectó GO-2026-6088 en encoding/xml con Go 1.25.5. Tras elevar la versión mínima y recompilar, sin vulnerabilidades detectadas.
- passed · go vet ./..., go test -race ./... y go test ./discovery -fuzz FuzzRSS -fuzztime 3s -parallel 2 (73.409 ejecuciones). TestDiff y TestReject usan datos sintéticos.
- passed · cmd/digest con las dos fuentes del 18-12-2026, 504 entradas, 485 IDs y 19 repeticiones. Relectura idéntica con -previous, 485 conocidos sin incorporaciones ni títulos cambiados. HTML idéntico tras actualización de Go. SHA-256 de las entradas públicas (fuera de Git):
  - cs.MA 19a73d902b7e995afa70253a5623710447e3220efd8ce6f62f1c5d65ce20700d
  - cs.AI eac5e1af78670cde2253c0147a5e0f5a1025e641c95b248167dfd50510d5f36c
- passed · Chromium offline, 360 y 1366 px, filtro Cooperació (10), búsqueda por título y comprobación del enlace de una publicación presente en ambas categorías. Las fuentes rotan. Revisar docs/DIGEST.md.
- not_run · observación durante días distintos, evaluación de relevancia humana, actividad autónoma en servidor.

## Explore v1 · encàrrec 01 · Linux x86_64, Go 1.26.12 · resultats SINTÈTICS

Graf fet a mà `explore/testdata/graph/synthetic-v1.json` (282 nodes, QID ficticis). Detall i regles a [docs/builder/01_explore_core.md](docs/builder/01_explore_core.md).

- passed · `go vet ./...` i `GOOS=js GOARCH=wasm go vet ./cmd/web ./explore`.
- passed · `go test -race ./...`. explore: A2 determinisme, A3 represa, A4 porta (1.000 cicles, 6.084 passos, 0 violacions), A5 explicació (481 troballes), A6 silenci, A7 font fallida a cada crida, A8 pressupost 1–80, A9 predisposició 30/30, A10 rebuig, A12 cap número màgic, puresa d'imports. source/fixture: càrrega i rebuig de fixtures no etiquetats.
- passed · `go test ./explore -run '^$' -fuzz FuzzParse -fuzztime 5s -fuzzminimizetime 50x` (374.791 execucions) i `FuzzObservation` (396.226). Sense pànic.
- passed · `go run explore/testdata/graph/gen.go | cmp - explore/testdata/graph/synthetic-v1.json`.
- failed → passed · A9 donava 19/30 amb `RelUnit` 50. Ajustat a 34 i `NovPenalty` 30 (BUILDER9, provisional). Calibratge circular sobre fixture propi: cal revalidar-ho amb dades reals.
- blocked → passed · `govulncheck ./...` v1.11.0: bloquejat en local (l'entorn no permet `vuln.go.dev`), passat al CI de la PR 16 (https://github.com/qtorb/9xadn/actions/runs/50412705597/job/155542915627) juntament amb la resta de passos. Cap dependència nova fora de la biblioteca estàndard.
- not_run · xarxa, Wikidata real, runner, Lab, WASM, dies transcorreguts. Fora de l'abast.
