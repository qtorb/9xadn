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

## Explore v1 · encàrrec 01 (segona versió, després de la revisió del CTO) · Linux x86_64, Go 1.26.12 · resultats SINTÈTICS

Graf fet a mà `explore/testdata/graph/synthetic-v1.json` (286 nodes, QID ficticis). Regles del 02 §3.6 sense cap canvi. Detall i decisions BUILDER1–BUILDER18 a [docs/builder/01_explore_core.md](docs/builder/01_explore_core.md).

- passed · `go vet ./...` i `GOOS=js GOARCH=wasm go vet ./cmd/web ./explore ./app`.
- passed · `go test -race ./...`:
  - explore: A10, A12, A13, A14 (domini), puresa d'imports i AST.
  - app: A2–A9 i A14 (port).
  - adapter/fixture: càrrega, filtre de llengües i cost per lots.
  - arrel: A15 `TestArchitecture`.
- passed · A15 i el punt 5 comprovats a la inversa. `TestArchitecture` i `TestDeterminismAST` fallen si s'hi injecta temporalment `net/http`, `os`, `time`, un import d'`app` o d'un altre adaptador, `rand.IntN` global, una sentència `go` o una `var` mutable. Injeccions desfetes; no s'ha desat cap fitxer.
- passed · `FuzzParse` (264.140 execucions) i `FuzzObservation` (304.344), 5 s cadascun amb `-fuzzminimizetime 50x`.
- passed · `go run explore/testdata/graph/gen.go | cmp - explore/testdata/graph/synthetic-v1.json`.
- passed · A9 30/30 amb la taula del CTO, sense ajustar cap regla. BUILDER9 queda retirada. El fixture conserva els ponts més densos que es van afegir a la primera ronda mentre A9 fallava: és una prova de sanitat sobre dades pròpies.
- blocked · `govulncheck ./...` en local (l'entorn no permet `vuln.go.dev`). Al CI de la primera versió, «No vulnerabilities found». Cap dependència nova fora de la biblioteca estàndard.
- not_run · xarxa, Wikidata real, cost real de peticions, runner, Lab, WASM en execució, dies transcorreguts. Fora de l'abast.

## Diari persistent i represa · encàrrec 02 (B2) · Linux x86_64, Go 1.26.12 · resultats SINTÈTICS

Graf sintètic `explore/testdata/graph/synthetic-v1.json`, QID ficticis, sense xarxa. Emmagatzematge en fitxers locals segons la CTO4 (decidida el 19/12/2026). El detall, els criteris C1–C10 i les decisions BUILDER19–BUILDER32 són a [docs/builder/02_diari_persistent.md](docs/builder/02_diari_persistent.md).

- passed · `go vet ./...` i `GOOS=js GOARCH=wasm go vet ./cmd/web ./explore ./app`.
- passed · `go test -race ./...`:
  - C2 · 5 processos = 1 procés: 69 fitxers idèntics.
  - C3 · 12 execucions interrompudes: el diari no canvia i no apareix cap `font_fallida`.
  - C4 · un cicle per dia; amb dos processos alhora, un surt amb `busy`; un bloqueig orfe no es trenca.
  - C5 · `ErrStale` sense escriure res.
  - C6 · pausa.
  - C7 · verificació de 5 cicles, 34 esdeveniments i 52 observacions sense cap font, amb 5 alteracions detectades.
  - C8 · 13 fitxers hostils i una fallada simulada abans del `rename`.
  - C9 · permisos 0600/0700, res fora de `--data` i registres només amb codis.
  - Tota la suite de l'encàrrec 01 continua passant amb les regles sense canvis.
- passed · C10 comprovat a la inversa. `TestArchitecture` falla si s'hi injecta temporalment `net/http` a `cmd/xen-run`, `net` a `adapter/clock/fixed` (detectat perquè `cmd/xen-run` l'importa), `adapter/journal/files` important `memory`, o `app` important `adapter/fixture`. Injeccions desfetes; no s'ha desat cap fitxer.
- passed · `FuzzParse` (248.733 execucions) i `FuzzObservation` (317.127), 5 s cadascun, amb el contracte ampliat (`Budget` i `Req`).
- passed · `go run explore/testdata/graph/gen.go | cmp - explore/testdata/graph/synthetic-v1.json`.
- blocked · `govulncheck ./...` en local (l'entorn no permet `vuln.go.dev`): corre al CI. Cap dependència nova fora de la biblioteca estàndard.
- not_run · Windows i macOS (`fsync` de carpetes i permisos), xarxa, costos reals de peticions, rellotge del sistema, runner diari, `.9x` v2 i dies reals transcorreguts. Fora de l'abast o pendents de B4–B6.
