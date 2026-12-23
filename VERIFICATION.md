# Verificación local · Individu

> **Històric.** Des del 23/12/2026, cada PR escriu la seva verificació en un fitxer propi a [docs/verificacio/](docs/verificacio/README.md). Aquí no s'hi afegeix res més.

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
  - C3 · 12 execucions interrompudes: el registre no canvia i no apareix cap `font_fallida`.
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

## Lab de graf · encàrrec 04 (B3) · Linux x86_64, Go 1.26.12 · resultats VIRTUALS · SINTÈTICS

Graf sintètic `explore/testdata/graph/synthetic-v1.json` (SHA-256 `0c25e76e…a973b4`), àncores sintètiques Q901001, Q902001 i Q903001, regles v1 (`RulesHash` `ad16ba7c…810aa3`) sense cap canvi, 30 llavors, 7 cicles virtuals, pressupost 60 i cap xarxa. El detall, els criteris L1–L8 i les decisions BUILDER33–BUILDER42 són a [docs/builder/03_lab_graf.md](docs/builder/03_lab_graf.md).

- passed · `go vet ./...` i `GOOS=js GOARCH=wasm go vet ./cmd/web ./explore ./app`.
- passed · `go test -race ./...` (`lab/graph` triga 199 s amb `-race`):
  - L2 · dues execucions de `xen-lab-graph` donen el mateix `results.json` i el mateix `report.html`, byte a byte.
  - L3 · les 450 trajectòries del motor passen `Replay` i `Verificar`. El `tracker` del Lab coincideix amb el `Score` del motor en 3.386 moviments.
  - L4 · 12.794 passos aleatoris en 2.520 cicles: cap supera la porta, el pressupost ni `StepsMax`.
  - L7 · un `Spec` de dues fases dona un registre vàlid. Si un món posterior canvia o treu una entitat ja llegida, el Lab s'atura amb `ErrPhaseChanged` (BUILDER40). Comprovat també a la inversa: amb la guarda desactivada, la prova falla.
  - L8 · una etiqueta amb `<script>` surt escapada, i l'informe no conté cap script ni cap URL.
- **failed** · L5 · T (motor contra atzar): el motor guanya les tres mètriques en 9 de 30 llavors, i en calen 25. Per mètrica: troballes 15, relació 30 i diversitat 22. No s'ha ajustat res: decideix el CTO (CTO11).
- **failed** · L6 · R5 (divergència per predisposició): 19 de 30 parells, i en calen 25. Mitjanes de Jaccard: A–B 0,257, A–A 0,448 i B–B 0,277. No s'ha ajustat res: decideix el CTO (CTO11).
- passed · L1 i encàrrec §7 comprovats a la inversa. `TestArchitecture` falla si s'injecta temporalment `net` a `lab/graph` («cmd/xen-lab-graph reaches net through lab/graph»). Injecció desfeta; no s'ha desat cap fitxer.
- blocked · `govulncheck ./...` en local (l'entorn no permet `vuln.go.dev`): corre al CI. Cap dependència nova fora de la biblioteca estàndard.
- not_run · dades reals (`wd-sample-v1`, B4), Windows i macOS, xarxa. Fora de l'abast o pendents.

## Correcció del Lab · encàrrec 05 (CTO18–CTO20) · Linux x86_64, Go 1.26.12 · resultats VIRTUALS · SINTÈTICS

Regles v1, revisió 1 (`RulesHash` `8f789a8b…4aae5`): cada cicle comença a l'àncora (CTO18) i la novetat es mesura contra les àncores i les troballes (CTO19). Hi ha un món de validació sintètic nou, `explore/testdata/graph/synthetic-v2.json` (SHA-256 `6122627e…`, `gen-v2.go`, llavor 20261219), amb les àncores Q930001, Q940001 i Q950001. Paràmetres: 30 llavors, 7 cicles virtuals, pressupost 60 i cap xarxa. El detall, els criteris K1–K9, el registre d'intents del v2 i les decisions BUILDER43–BUILDER50 són a [docs/builder/05_correccio_lab.md](docs/builder/05_correccio_lab.md).

- passed · `go vet ./...`, `GOOS=js GOARCH=wasm go vet ./cmd/web ./explore ./app` i `go test -race ./...`.
- passed · K2 · 210 cicles comencen amb un `pas` des de l'àncora. `Replay` rebutja 10 registres en què un cicle continua des del final de l'anterior.
- passed · K3 · s'han recalculat 1.447 `Nov` contra àncores i troballes. En 533 d'aquests, la regla antiga hauria donat un altre valor.
- passed · K4 · el `tracker` coincideix amb el motor en 3.240 moviments. Les 450 trajectòries de cada experiment passen `Replay` i `Verificar`.
- passed · K5 · un registre amb el hash `ad16ba7c…` (revisió 0) falla amb `RulesRevision0Error`.
- passed · K6 · capacitat del v2, mesurada sense el motor i en un commit (`e2de35a`) anterior a la primera execució del motor sobre el v2:
  - C-a: 11 conjunts per àncora (cal ≥ 10).
  - C-b: l'atzar, amb les llavors 501–530, troba en 271, 238 i 247 ‰ dels cicles (cal ≤ 400).
  - C-c: 14 ‰ (cal ≤ 100).
  - C-d: 111 ‰ (cal ≥ 100).
- passed · K7 · `ErrPhaseChanged` (BUILDER40) continua en verd.
- passed · K9 · L2: dues execucions completes del v2 donen el mateix `results.json`, byte a byte. L8: l'informe continua inert.
- **failed** · K8 · T sobre el v2 (validació): el motor guanya les tres mètriques en **19 de 30** llavors, i en calen 25. Per mètrica: troballes 23 (316 ‰ contra 216 ‰ de mitjana), relació 27 i diversitat 29. No s'ha ajustat res. Segons el doc 16 §7, si només falla T, decideix Albert.
- passed · K8 · R5 sobre el v2 (validació): **30 de 30** parells. Mitjanes de Jaccard: A–B 0,087, A–A 0,565 i B–B 0,511.
- failed / passed · K8 · v1 (desenvolupament, ja vist): T 3 de 30 (sostre de 428 ‰, 27 empats en troballes) i R5 30 de 30. Coincideix amb la diagnosi local del CTO.
- blocked · `govulncheck ./...` en local (l'entorn no permet `vuln.go.dev`): corre al CI. Cap dependència nova.
- not_run · dades reals (`wd-sample-v1`), B3b, Windows i macOS, xarxa. Fora de l'abast.

## Relació saturada i món v3 · encàrrec 06 (CTO21–CTO23) · Linux x86_64, Go 1.26.12 · resultats VIRTUALS · SINTÈTICS

Regles v1, revisió 2 (`RulesHash` `72146f94…2cce`): la relació compta a la puntuació fins a `RelSat = 2·RelacióMin` (CTO21), i la diversitat de T es compara amb el mateix nombre de passos (CTO22, opció D). El món de validació és ara `synthetic-v3.json` (SHA-256 `766e35a2…`, `gen-v2.go -v3`, llavor 20261220), amb les àncores Q930001, Q940001 i Q950001. El v2 i el v1 passen a ser de desenvolupament. Paràmetres: 30 llavors, 7 cicles virtuals, pressupost 60 i cap xarxa. El detall és a [docs/builder/06_relacio_saturada.md](docs/builder/06_relacio_saturada.md).

- passed · `go vet ./...` i `GOOS=js GOARCH=wasm go vet ./cmd/web ./explore ./app`.
- passed · M1 · `go test -race ./...`.
- failed (informativa) · A9 (`TestPredisposition`, encàrrec 01, fixture v1): Desviar-se arriba més lluny que Aprofundir en **23 de 30** llavors (amb la revisió 1 eren 26). No s'ha ajustat res. Per decisió d'Albert (PR 31), A9 és informativa: no exigeix 25/30, igual que T i R5 al Lab (BUILDER42).
- passed · M2 · el sostre de la relació: `Rel` 40 i 100 donen la mateixa contribució. Per sota de `RelSat`, és proporcional.
- passed · M3 · `RelSat` és al desglossament de cada `Score`. `Replay` rebutja un `RelSat` canviat i un total calculat amb el `Rel` cru.
- passed · M4 · el `tracker` coincideix amb el motor. Les 450 trajectòries de cada món passen `Replay` i `Verificar`.
- passed · M5 · un registre de la revisió 0 o de la 1 falla amb `RulesRevisionError`, que diu quina revisió és.
- passed · M6 · capacitat del v3, mesurada en un commit (`acc6831`) anterior a la primera execució del motor sobre el v3, al primer intent:
  - C-a: 11 conjunts per àncora (cal ≥ 10).
  - C-b: l'atzar troba en 271, 214 i 238 ‰ dels cicles (cal ≤ 400).
  - C-c: 14 ‰ (cal ≤ 100).
  - C-d: 111 ‰ (cal ≥ 100).
- **failed** · M7 · T sobre el v3 (validació): **0 de 30**. Per mètrica:
  - troballes: 29 (437 ‰ contra 255 ‰);
  - relació: 30;
  - diversitat: 0 (6,83 contra 6,98 grups amb el mateix nombre de passos; 17 empats i 13 derrotes).

  No s'ha ajustat res.
- passed · M7 · R5 sobre el v3: **30 de 30**. Mitjanes de Jaccard: A–B 0,142, A–A 0,776 i B–B 0,490.
- M7 · troballes per cicle sobre el v3 (motor / atzar, sobre 90 execucions): 71/21, 31/24, 42/26, 27/24, 21/21, 54/21 i 30/24.
- failed / passed · M7 · v2 (desenvolupament): T 2 de 30 i R5 30 de 30. v1 (desenvolupament): T 1 de 30 i R5 30 de 30.
- passed · M8 · L2: dues execucions completes del v3 donen el mateix `results.json` i `report.html`, byte a byte. L8: l'informe continua inert.
- blocked · `govulncheck ./...` en local (l'entorn no permet `vuln.go.dev`): corre al CI.
- not_run · dades reals (`wd-sample-v1`), B3b, Windows i macOS, xarxa.

## Experiència pròpia · B3b (encàrrec 03) · Linux x86_64, Go 1.26.12 · resultats VIRTUALS · SINTÈTICS

Regles v2 (`7ea276c7…`) i v2-control (`fbd678aa…`) sobre la v1 revisió 2 (`72146f94…`). Mons dels bessons nous: `twins-v2.json` (SHA-256 `4f69d201…`) i `twins-v2-erm.json` (`ae1099b4…`), generats amb `gen-v2.go -twins [-erm]` i la llavor 20261221, i pujats en un commit (`277e2a1`) anterior a la primera execució del motor sobre aquests mons. Àncores R = Q930001 (illa) i S = Q940001. Paràmetres: Seed 1–30, fases de 20 cicles, pressupost 60, E4 amb 10.000 cicles i cap xarxa. El detall és a [docs/builder/07_experiencia.md](docs/builder/07_experiencia.md).

- passed · `go vet ./...` i `GOOS=js GOARCH=wasm go vet ./cmd/web ./explore ./app`.
- passed · `go test -race ./...`. Al CI, `TestTwins` (el protocol llarg) va sense `-race` en un job `lab` a part, amb un límit de 15 minuts: amb `-race` triga 201 s fins i tot reduït, i el job `verify` (12 minuts) es cancel·lava (proposta del CTO a la PR 35).
- passed · F1 · el registre de referència v1 es reprodueix byte a byte, sense cap `ajust`. **El registre s'ha regenerat amb el codi de main `3065255` (revisió 2), per decisió d'Albert.**
- passed · capacitat dels mons dels bessons (`TestCapacityTwins`, només atzar):
  - normal, R: C-a 11, C-b 257 ‰, C-c 45 ‰;
  - normal, S: C-a 11, C-b 209 ‰, C-c 21 ‰;
  - erm, S: igual que al normal;
  - C-d: 111 ‰ als dos mons.

  S és idèntica als dos fitxers i no toca R.
- passed · F2 · 30 de 30 parells idèntics.
- **failed** · F3 · Jaccard A–B a la fase 2: 0,455 amb evolució i 0,823 amb control (passa), i és menor en 30 de 30. Obertura de B > A: **0 de 30** (els dos bessons arriben a la fase 2 amb obertura 4 = `Cap`). No s'ha ajustat res.
- passed · F4 · 5.844 de 5.844 passos retocats tenen una cadena d'`ajust` vàlida.
- **failed** · F5 · 10.000 cicles erms dins del `Cap` (obertura 0…4, tenacitat 0) i dels rangs. Retorn a 0 no demostrat: 0 trams de 12 cicles quiets en els 60 cicles a S, i 0 violacions. No s'ha ajustat res.
- failed · F6 · T amb v2 sobre el v3 (validació): 0 de 30 (troballes 30, relació 30, diversitat 0). R5: 30 de 30. Amb v1 al mateix món: T 0 de 30, R5 30 de 30. v2-control: T 0 de 30, R5 30 de 30. Desenvolupament: v2 T 1/30, v1 T 1/30, R5 30/30 tots dos. A9 amb v2 (informativa): 23 de 30.
- passed · F7 · `restaura` (a 0 i a un cicle intermedi) i `verify`.
- passed · F8 · `verify` rebutja els `ajust` manipulats, els que falten, els pesos retocats i els `restaura` a cicles inexistents.
- passed · F9 · els cicles amb `font_fallida` o `pressupost` no mouen cap tendència ni compten per al repòs.
- passed · F10 · `FuzzReplay` (20 s en local) i `TestArchitecture`.
- **Conseqüència (doc 10):** com que F3 i F5 fallen, B5 ha de començar amb `rules` v2-control.
- blocked · `govulncheck ./...` en local: corre al CI.
- not_run · dades reals (`wd-sample-v1`), CTO24 i v4, Windows i macOS, xarxa.
## Diversitat no inferior i món v4 · encàrrec 07 (CTO24, CTO25) · Linux x86_64, Go 1.26.12 · resultats VIRTUALS · SINTÈTICS

T amb la regla CTO24: troballes i relació, guanya; diversitat, no inferior, amb un marge d'1 grup (−1000 en ×1000). Regles v1, revisió 2 (`72146f94…2cce`), sense canvis. El món de validació és ara `synthetic-v4.json` (SHA-256 `8ff185f3…`, `gen-v2.go -v4`, llavor 20261223 per decisió d'Albert, en lloc de la 20261221 que fan servir els bessons de B3b), amb les àncores Q930001, Q940001 i Q950001. El v3 passa a ser de desenvolupament. Paràmetres: 30 llavors, 7 cicles virtuals, pressupost 60 i cap xarxa. El detall és a [docs/builder/08_no_inferioritat.md](docs/builder/08_no_inferioritat.md).

- passed · N1 · `go vet ./...`, el vet de wasm i `go test -race ./...`. Cap dependència nova.
- passed · N2 · `TestTNonInferiority`: amb atzar − 1000 compleix, amb − 1001 no, i troballes i relació demanen victòria estricta.
- passed · N3 · el `RulesHash` no canvia.
- passed · N4 · capacitat del v4, mesurada en un commit (`500d142`) anterior a la primera execució del motor sobre el v4, al primer intent:
  - C-a: 11 conjunts per àncora;
  - C-b: 166, 233 i 233 ‰;
  - C-c: 14 ‰;
  - C-d: 111 ‰.
- **passed** · N5 · T sobre el v4 (validació): **30 de 30**. Per mètrica:
  - troballes: 30 (512 ‰ contra 238 ‰);
  - relació: 30;
  - diversitat no inferior: 30 (7,00 contra 6,97 grups; guanya en 3).

  Informatiu, regla anterior («guanya les tres»): 3 de 30.
- passed · N5 · R5 sobre el v4: **30 de 30**. Mitjanes de Jaccard: A–B 0,164, A–A 0,597 i B–B 0,428.
- N5 · troballes per cicle sobre el v4 (motor / atzar, sobre 90 execucions): 55/24, 51/14, 65/26, 50/16, 54/27, 27/26 i 21/17.
- passed / failed · N5 · desenvolupament, amb la regla nova (la regla anterior, entre parèntesis):
  - v3: T 29 de 30 (0) i R5 30 de 30;
  - v2: T 30 de 30 (2) i R5 30 de 30;
  - v1: T **3 de 30, failed** (1) i R5 30 de 30.
- passed · N6 · L2: dues execucions del v4 donen el mateix `results.json` i `report.html`, byte a byte. L8: l'informe continua inert.
- blocked · `govulncheck ./...` en local: corre al CI.
- not_run · dades reals (`wd-sample-v1`), Windows i macOS, xarxa.
## Sequera per ratxes, retorn i activació · encàrrec 08 (CTO26–CTO29) · Linux x86_64, Go 1.26.12 · resultats VIRTUALS · SINTÈTICS

Regles v2, revisió 1 (CTO26): v2 `194a39e3…f489` i v2-control `11f05707…f109`. Els hashos de la revisió 0 donen `RulesRevisionError`, i la v1 (`72146f94…2cce`) no canvia. Mons bessons de validació: `twins-v3.json` (SHA-256 `8e054484…`) i `twins-v3-erm.json` (`2cab2deb…`), generats amb `gen-v2.go -twins3 [-erm]` i la llavor 20261222, i pujats en un commit (`763708d`) anterior a la primera execució del motor sobre aquests mons. `twins-v2` passa a ser de desenvolupament. Paràmetres: Seed 1–30, fases de 20 cicles, pressupost 60, E4 amb 10.000 cicles, tornada de 120 cicles i cap xarxa. El detall és a [docs/builder/09_experiencia_ratxes.md](docs/builder/09_experiencia_ratxes.md).

- passed · G1 · `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`. Cap dependència nova.
- passed · G1 · job `lab` en local: `go test -count=1 ./lab/graph` sense `-race` passa en 459 s (`TestTwins` 439 s). El límit al CI passa a 25 minuts. Amb `-race`, `TestTwins` reduït triga 343 s, i per això continua fora del job `verify` (BUILDER88).
- passed · G2 · `TestDroughtRuns`: el senyal de sequera salta a cada múltiple de `Repòs` sequeres seguides; una troballa reinicia la ratxa i un cicle neutre no la toca. El Lab la recalcula pel seu compte.
- passed · G3 · F5a · `TestReturnAllDNA`: per a tots els ADN (`Cap` 2–6 i `Repòs` 1–5), les tendències tornen a 0 en ≤ `Cap·Repòs` cicles quiets.
- passed · G3 · F5b sobre `twins-v3`: 34 finestres i 0 violacions; 27 de 30 llavors amb almenys una finestra (en calen 25). Les llavors 15, 16 i 17 no en tenen cap. El recompte per llavor és al doc del Builder.
- passed · G4 · `TestActivateExperience` i `TestExperienceCLI`: v2-control → `activa_experiencia` → v2 es reprodueix byte a byte i `verify` l'accepta. Es rebutja si es repeteix, si va cap enrere o cap a unes altres regles, i si es fa dins d'un cicle.
- passed · G5 · capacitat de `twins-v3` (`TestCapacityTwinsV3`), al primer intent:
  - R: C-a 11, C-b 304 ‰, C-c 45 ‰;
  - S: C-a 11, C-b 290 ‰, C-c 21 ‰;
  - C-d: 111 ‰.
- passed · G6 · F1 · el registre de referència v1 es reprodueix byte a byte, sense cap `ajust`.
- passed · G6 · F2 · 30 de 30 parells idèntics.
- **passed** · G6 · F3 · Jaccard A–B a la fase 2: 0,348 amb evolució i 0,638 amb control (cal ≤ 0,488), i és menor en 30 de 30. **Obertura de B > A: 30 de 30.**
- passed · G6 · F4 · 5.498 de 5.498 passos retocats tenen una cadena d'`ajust` vàlida.
- **passed** · G6 · F5 · 10.000 cicles erms dins del `Cap` (obertura 0…4, tenacitat ≤ 0) i dels rangs. F5a en verd i F5b com més amunt.
- passed · G6 · F6 · T amb v2 sobre el v4 (validació): 30 de 30 (troballes 30, relació 30, diversitat no inferior 30). R5: 30 de 30. Amb v1 i amb v2-control, el mateix resultat. A9 amb v2 (informativa): 23 de 30.
- passed · G6 · F7 · `restaura` a 0 i a un cicle intermedi, i `verify`.
- passed · G6 · F8 · `verify` rebutja els `ajust` manipulats i les activacions no vàlides.
- passed · G6 · F9 · els cicles neutres no mouen cap tendència, ni el repòs ni la ratxa.
- passed · G6 · F10 · `FuzzReplay` (20 s en local) i `TestArchitecture`.
- passed / failed · desenvolupament, `twins-v2`: F2, F3 (0,453 contra 0,823; B > A en 30), F4 i F7 passen. **F5b failed:** 12 finestres, 0 violacions i 12 de 30 llavors amb una finestra. No s'ha ajustat res.
- blocked · `govulncheck ./...` en local: corre al CI.
- not_run · dades reals (`wd-sample-v1`), Windows i macOS, xarxa.

## Wikidata real, preferència per grup i mostra gravada · encàrrec 09 (B4: CTO33–CTO36) · Linux x86_64, Go 1.26.12 · resultats VIRTUALS · SINTÈTICS

Regles noves (una sola revisió): v1 revisió 3 `32132853…bf3ba`, v2 `d80382a8…ce561` i v2-control `87a69ead…4c9c6`. Tots els hashos anteriors donen `RulesRevisionError`. Cap petició a Wikidata des d'aquest entorn: l'adaptador es prova amb un servidor fals local. El detall és a [docs/builder/10_wikidata_b4.md](docs/builder/10_wikidata_b4.md).

- passed · G1 · `go vet ./...`, `GOOS=js GOARCH=wasm go vet ./...` i `go test -short ./...`. Cap dependència nova.
- passed · G1 · job `verify` en local: `go test -race -skip '^TestTwins$' ./...` en 3 min 37 s (límit de 12 minuts). `lab/graph` triga 188 s, i `TestAdaptation`, 10 s.
- passed · G1 · job `lab` en local: `go test -count=1 ./lab/graph` sense `-race` en 527 s (límit de 25 minuts). `TestTwins` triga 502 s.
- passed · G1 · job `lab` al CI: en una execució de la PR 54, `TestTwins` va passar dels 10 minuts que `go test` dona per defecte, i el job va fallar per temps (`panic: test timed out after 10m0s`). El job té un límit de 25 minuts, però la línia `go test` no tenia `-timeout`. Ara porta `-timeout 22m`. No s'ha tocat cap prova.
- passed · G2 · v4 (validació), T i R5 amb v1, v2 i v2-control: T 30 de 30 (troballes 30, relació 30, diversitat no inferior 30, guanya les tres 3) i R5 30 de 30. Igual que la PR 42.
- passed · G2 · `twins-v3`: E1 30 de 30 idèntics; E2 0,348 contra 0,638, menor en 30 i obertura B > A en 30; E3 5.498 de 5.498; E4 34 finestres, 0 violacions, 27 de 30; E6 en verd. F2, F3, F4, F5 i F7 passed. Xifra per xifra igual que la PR 42.
- passed · G2 · el registre de referència v1 (`v1-b2`), regenerat amb la revisió 3 (BUILDER100), es reprodueix byte a byte (`TestV1Unchanged`).
- passed · G3 · `TestCallMax`: el client refusa la petició número `CallMax + 1` d'una crida. `app.Cicle` no passa mai de 60 peticions per cicle. En una gravació amb un Wikidata fals, el màxim per cicle és 32.
- blocked · G3 · màxim de peticions per cicle en la gravació real: el dona `xen-record` al VPS.
- passed · G4 · `TestPreferenceInShow`: `Pref` surt al desglossament de `show` (-15 dos dies després d'un `per_aqui_no`), i `verify` passa.
- passed · G4 · `TestPreferenceFromFeedback` i `TestPreferenceArithmetic`: +250, +125, −250 i 0, límit ±1000, oblit de `25·Oblit` en el primer cicle de cada dia nou, i `Replay` rebutja un `Pref` manipulat.
- failed (informatiu) · G4 · adaptació al v4 (`TestAdaptation`): després d'un `per_aqui_no`, el grup es tria menys en **20 de 30** llavors. No s'exigeix el 25 de 30 (fila G4-info del registre, PR 55). Cap llavor sense troballa en 7 cicles. Sense feedback, tots els `Pref` són 0. No s'ha ajustat res. Per decisió d'Albert (19/12/2026, per recomanació del CTO a la PR 53), el criteri és informatiu, com l'A9, i la regla no es toca.
- passed · G5 · `TestAllowed`, `TestNoOtherHost` (també per redirecció) i `TestHeaders` (`User-Agent: 9xADN-Xen/0.1 (https://qtorb.com)`, gzip, `maxlag=5`). `TestRetryAfter` i `TestGap`: una crida dins d'un `Retry-After` falla sense enviar res, i hi ha ≥ 1 s entre peticions.
- passed · G5 · `TestArchitecture`: només `adapter/wikidata` i `cmd/xen-record` importen `net`. `cmd/xen-run`, `cmd/xen-lab-graph`, `lab/graph` i `adapter/record` no hi arriben.
- passed · CTO36 (eina) · `TestRecordAndServe`, `TestLeftOutIsStable` i `TestRealT`: la mostra servida dona el mateix T que la gravació, crida per crida, sense cap petició. `TestRecord` i `TestLabelMismatch` (`xen-record`): sostre de 3.000, només `www.wikidata.org`, i para sense gravar res si una etiqueta no coincideix. `TestSample` (`xen-lab-graph --sample`).
- blocked · G6 · CTO36 sobre `wd-sample-v1`: falta que Albert la gravi al VPS (doc del Builder, secció 4).
- not_run · Windows i macOS, xarxa real.

## Runner al VPS · encàrrec 10 (B5) · Linux x86_64, Go 1.26.12 · Wikidata FALS en memòria i fixture sintètica

Es construeix sobre B4 (PR 53). Cap petició real ni cap instal·lació en un VPS. El detall és a [docs/builder/11_runner_b5.md](docs/builder/11_runner_b5.md).

- passed · G1 · `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...` en 3 min 21 s. Cap dependència nova.
- passed · G7 · bloqueig orfe: un procés mort amb el bloqueig no atura el cicle de l'endemà, i ho diu l'informe (`TestOrphanDeadProcess`, `TestTickOrphanLock`). El bloqueig d'un procés viu és `busy`, i el d'un PID reutilitzat es trenca (`TestOrphanLiveProcess`). El d'una altra màquina no es toca (`TestOrphanOtherMachine`). Un bloqueig buit continua sent `busy` (`TestLock`).
- passed · G7 · `tick` dues vegades el mateix dia: el segon no fa cap petició ni reescriu l'informe. Un dia sense `tick` surt com a dia perdut, amb la data. Ni l'informe ni la sortida porten el text de l'àncora o cap etiqueta. `verify` passa (`TestTick`).
- passed · G7 · criteri 4 de l'sprint: amb la xarxa tallada a mig cicle, el cicle tanca amb `font_fallida`, i el de l'endemà va bé (`TestNetworkCut`).
- passed · `feedback`: amb el rellotge del sistema, `bad_answer`, `no_finding`, la resposta a `show` i `verify` (`TestFeedbackCommand`).
- passed · G8 · CTO13: `TestFrozenVectors`. Els vectors són `explore/testdata/frozen/v2.json` (`ee3d772b…`, amb `Birth`, CTO39; abans `51974c90…`) amb les seves observacions (`c6317d0e…`), i `v2-control.json` (`6b40d5d5…`; abans `a9c2262e…`) amb les seves observacions (`93ef2d54…`). Es reprodueixen i es tornen a codificar byte a byte. Regenerar-los dona els mateixos bytes.
- passed · `deploy/`: `systemd-analyze verify` (només avisa que falta el binari) i `systemd-analyze security --offline=true xen.service`: **1,1** (cal ≤ 2,0).
- passed · `TestArchitecture`: `cmd/xen-run` arriba a `net` només a través d'`adapter/wikidata`.
- not_run · `install.sh` i les unitats en un VPS real amb `systemd`: es fa el dia 6 (runbook §10).
- not_run · Windows i macOS; fora de Linux, un bloqueig no es trenca mai.

## Naixement de laboratori · CTO39 (PR pròpia després de la 54) · Linux x86_64, Go 1.26.12 · ADN sortejat en carpetes temporals

El detall és a [docs/builder/11_runner_b5.md](docs/builder/11_runner_b5.md) §7 (BUILDER117–128, aprovades per Albert el 19/12/2026).

- passed · `Birth` és obligatori: `Replay` rebutja el valor buit i qualsevol valor que no sigui `laboratori` o `life`, i un registre sense el camp no es llegeix (`TestBirthRequired`).
- passed · `neix`: l'ADN i els interessos són entre 0 i 100, l'`ID` és un UUID v4 i `Born` és el dia del rellotge (`TestNeixer`, `TestNeix` a `adapter/journal/files`). Dues execucions en carpetes diferents donen `ID` i ADN diferents (`TestNeix` a `cmd/xen-run`, cada execució en un procés).
- passed · Cada valor entre 0 i 100 surt exactament de 2 dels 202 bytes acceptats, i els bytes de 202 a 255 es tornen a sortejar (`TestUniform101`).
- passed · Una segona execució a la mateixa carpeta, o en una que ja té un Xen fet amb `new`, surt amb `exists` i no canvia res (`TestNeix`, `TestNeixAfterNew`).
- passed · Si es talla a mitges, ja sigui en escriure `life.json`, en escriure `trajectory.json`, en reanomenar la carpeta o perquè falla la font aleatòria, no queda res escrit, i el `neix` següent funciona (`TestNeixCut`, `TestNeixerRandomFails`). Si el tall deixa `.neix`, el programa no l'esborra mai i es nega a continuar (`TestNeixLeftByCrash`).
- passed · `core.Parse` llegeix el `life.json` escrit, que té el mateix `ID` i el mateix ADN que el registre, amb `Birth = laboratori`. El fitxer és 0600 i la carpeta, 0700 (`TestNeix`, `TestNeixer`).
- passed · Cap opció deixa donar l'ADN, la llavor, el dia ni el Life: `--dna`, `--seed`, `--day`, `--life`, `--xen` i les altres opcions surten amb el codi 2 i no escriuen res. Sense `--name` o sense `--rules` també surt amb el codi 2 (`TestNeixOptions`).
- passed · `new` posa `Birth = life`. `show` i `show --experiencia` mostren el naixement (`TestNewBirthLife`, `TestNeix`).
- passed · Vectors CTO13 regenerats en el mateix commit: l'única diferència és `"Birth":"life"`. A `v1-b2.json` només s'hi ha afegit el camp, i `TestV1Unchanged` el reprodueix byte a byte.
- passed · `go vet ./...`, el vet de wasm, `go test -race -skip '^TestTwins$' ./...`, el fuzz de `explore.Parse` (5 s) i `go test ./...` amb el Lab.
- not_run · `neix` al VPS real: es fa el dia 6, al pas 6 del runbook.

## Bloqueig sense finestra buida · BUILDER129 (revisió del CTO a la PR 54) · Linux x86_64, Go 1.26.12

- passed · `TestLockNeverEmpty`: una mort entre l'escriptura del bloqueig i l'enllaç dur no deixa cap bloqueig ni cap fitxer temporal, i el cicle següent funciona. Un segon escriptor rep `busy` i no toca el bloqueig del primer. També passen `TestLock`, les proves del bloqueig orfe, `app` i `cmd/xen-run`, i `adapter/journal/files` amb `-race`.

## v0.1 · E12 · fora naixements (CTO64) · Linux x86_64, Go 1.26.12

El detall és a [docs/builder/12_v01_encarrecs.md](docs/builder/12_v01_encarrecs.md) (BUILDER130–133).

- passed · `xen-run crea` fa el que feia `neix`, i `neix` continua funcionant com a àlies ocult (`TestCrea`, `TestCreaOptions`).
- passed · Ni la sortida de `crea`, ni `show`, ni `show --experiencia`, ni l'ajuda parlen de néixer, de rituals, de mascotes ni de «laboratori» (`TestCrea`). El registre no canvia: els vectors CTO13 i `TestBirthRequired` continuen passant.

## v0.1 · E13 · port `Font` i adaptador `github` (CTO51) · Linux x86_64, Go 1.26.12 · transport FALS, dades SINTÈTIQUES

El detall és a [docs/builder/12_v01_encarrecs.md](docs/builder/12_v01_encarrecs.md) (BUILDER134–142). Cap petició real a GitHub.

- passed · Només `GET`: amb `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`, `TRACE`, `CONNECT`, `get` o `PROPFIND`, la petició falla abans d'arribar al transport, tant si passa pel *guard* com pel client. El client només té els mètodes `Check`, `Get`, `String` i `GoString` (`TestOnlyGET`).
- passed · Només `https://api.github.com`, sense port ni usuari (`TestOnlyHost`). No es segueix cap redirecció, tampoc dins del mateix host (`TestNoRedirect`).
- passed · Llista blanca de rutes, repos i paràmetres: es rebutgen `contents`, `secrets`, `hooks`, `/user`, un repo de fora de la llista, `..`, un `//`, paràmetres que no són a la llista i valors amb espais o `&` (`TestRoutes`).
- passed · El token només va a `Authorization`. No surt en errors (un 500 amb el token al cos, una resposta massa gran), ni a `%v`, `%+v` o `%#v`, ni en una gravació. Es rebutja un token amb salt de línia, espais, control o més de 255 caràcters (`TestTokenNeverShown`). Es llegeix de la credencial de `systemd` (`TestTokenFromCredentials`).
- passed · `ETag` i 304 (`TestETag`). Pàgines amb `page=N`, sense seguir mai la URL de `Link`, i amb un màxim de pàgines (`TestPages`). Quan cal esperar per límit de peticions, no s'envia res fins a l'hora indicada (`TestRateLimit`).
- passed · Gravar i tornar a servir dona les mateixes respostes i els mateixos errors, sense xarxa. Una petició que no és a la gravació dona `ErrNotRecorded` (`TestRecordAndServe`, `TestRecorder`). Lectura estricta de la gravació (`TestLoadStrict`).
- passed · `TestArchitecture`: `font` és pur, i només `adapter/github`, `adapter/wikidata` i `cmd/xen-record` importen `net`.
- not_run · Una lectura real d'`api.github.com` amb el token d'Albert: es fa al F2, amb la guia.

## v0.1 · E14a · registre v2, detectors i mode llista · Linux x86_64, Go 1.26.12 · fonts i Xens sintètics

El detall és a [docs/builder/16_e14a_diari_v2.md](docs/builder/16_e14a_diari_v2.md) (BUILDER163–178, pendents d'Albert).

- passed · Contracte v2 estricte: un camp desconegut a la capçalera o a un node, un node no canònic, `agenda` abans de l'E14b, marca equivocada, camps amb text lliure o amb `model`, camps de `pas` en un cicle `llista`, `Reason` desconeguda, text en `font_fallida`, pressupost superat, doble `resposta`, `resposta` dins d'un cicle, `accio` sense `si`, fonts, àncores i ADN tocats, i un node canviat o que falta es refusen (`TestNodeStrict`, `TestValidate`, `TestVectorV2`).
- passed · Traducció amb retall: cap `patch` ni cos d'issue arriba als nodes; d'una issue només en surten els camins vistos als commits (no `/etc/passwd`) i la marca si és la darrera línia exacta; les PR del llistat d'issues se salten; caràcters de control fora dels títols; una resposta d'un altre repo es refusa (`TestTranslation`). Dates impossibles es refusen (`TestDayDate`).
- passed · Els 4 detectors de `detectors-v1`, amb casos que salten i que no; màxim 3 per cicle, prioritat, ordre per llavor i cicle independent de l'ordre de lectura; silencis de 7 dies, `soroll` 30, `no_ara` 7 i `si` fins que el node canvia; hash de la taula (`TestDetectors`, `TestLimitsAndOrder`, `TestSilence`, `TestHash`).
- passed · Cicle `llista` amb una font sintètica de 2 repos: 14 peticions, 1 `font_fallida` (`no_gravat`), 3 propostes amb marca; el registre no conté cap cos, títol de fitxer de fora ni `patch`; un segon cicle el mateix dia no escriu res; l'endemà no es repeteixen les propostes i surt la quarta; amb 8 repos, 40 peticions i una sola lectura amb `pressupost`; una interrupció no escriu res; `verify` torna a fer les propostes i detecta una proposta canviada (`TestCicleLlista*`, `TestVerificarV2Tampered`).
- passed · Vector `app/testdata/trajectory-v2/`: dues gravacions marcades `Synthetic: true`, 2 cicles i una `resposta`; es refà byte a byte i `verify` el reprodueix sense font (`TestVectorV2`).
- passed · CLI, cada ordre en un procés: `crea --graph projectes` (una sola Xen per carpeta, fonts en minúscules, `gitlab:` refusat), `cycle --gravacio`, `verify`, `show` sense títols, ordres v1 → `journal_v2`, `tick` amb la font de prova, i sense token avisa `sense_token` (`TestProjectesCommands`, `TestProjectesTick`).
- passed · Migració d'un Xen v2: `exporta` (`9X02`, sense cap font en clar), `importa`, carpetes idèntiques byte a byte, un cicle més a totes dues i continuen idèntiques, `verify` (`TestProjectesMigrate`).
- passed · Fuzz dels lectors de `projectes` i de la traducció 20 s en local (842.595 execucions), sense pànics; al CI, 5 s.
- passed · `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`, amb `TestArchitecture` (`projectes` i `detect` purs; `xen-run` arriba a la xarxa només per `adapter/wikidata` i `adapter/github`).
- not_run · Cap lectura real d'`api.github.com` ni cap `tick` real: el primer, amb Albert i la guia.
- not_run · Mode `agenda`, `resposta` pel CLI, `accio` i issues trampa: E14b.

## v0.1 · E17 · `.9x` v2 amb importació · Linux x86_64, Go 1.26.12, Node 22 · vectors i Xens sintètics

El detall és a [docs/builder/15_e17_9x_v2.md](docs/builder/15_e17_9x_v2.md) (BUILDER152–161, pendents d'Albert).

- passed · Vectors compartits Go/navegador: Go escriu `v2.9x` byte a byte a partir del mateix atzar i obre `v2.9x` i `v1.9x` (`TestVectors`). WebCrypto fa el mateix (`node adapter/ninex/web/check.mjs`).
- passed · Una frase equivocada dona `locked`; un bit canviat a la capçalera, a la ranura, al nonce o al cos, o un fitxer tallat, no s'obre (`TestWrongPassAndTamper`). Capçalera no compacta, camp desconegut, menys de 600.000 o més de 10.000.000 iteracions, tipus de ranura invàlid i noms de bloc hostils (`../x`, `.x`, buits, massa llargs) es refusen (`TestStrictHeaderAndBlocks`).
- passed · Una ranura de tipus desconegut es conserva byte a byte en tornar a segellar; un fitxer amb només ranures desconegudes dona `no_slot` (`TestUnknownSlotKept`). Una segona ranura `frase` obre la mateixa clau (`TestAddFrase`).
- passed · Fuzz de `Open` 20 s en local (643.257 execucions), sense pànics; al CI, 5 s.
- passed · `Export` → `Import` en una altra carpeta: mateixos fitxers, permisos i bytes, mateixa versió; només blocs `trajectoria`, `life` i `obs/…` (`TestExportImport`). Bloc desconegut, «token», observació que falta, que sobra, que no és canònica, registre que falta o no canònic i `life` massa gran es refusen sense deixar res (`TestImportRefuses`). Un tall abans de reanomenar no deixa cap Xen a mitges (`TestImportCrash`).
- passed · Migració pel CLI, cada ordre en un procés, amb un Xen de **regles v1** i un de **regles v2**: `exporta` (0600, `9X02`, sense el text de l'àncora), `importa` a una altra carpeta, carpetes idèntiques byte a byte, `verify`, un cicle més a totes dues i continuen idèntiques, i tornada a una tercera carpeta (`TestMigrate`).
- passed · `exporta` no sobreescriu cap fitxer; `importa` no sobreescriu cap Xen; frase curta o buida, frase equivocada, `--frase` com a opció i el `9X01` (`only_life`) es refusen, i la frase no surt mai a la sortida (`TestPortableRefusals`).
- passed · `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...` (amb `TestArchitecture`).
- not_run · La F5 amb dues màquines reals (ordinador i VPS): és del 26 i 27/12, amb la guia del §4.
- not_run · `ninex.mjs` en un navegador real (només Node 22, que fa servir la mateixa WebCrypto). Cap pantalla l'utilitza encara.
- not_run · Temps i mida amb un registre de 14 dies.

## v0.1 · E11 · gate de seguretat al CI (CTO32.3, CTO32.5) · Linux x86_64, Go 1.26.12

El detall és a [docs/builder/13_e11_seguretat.md](docs/builder/13_e11_seguretat.md) (BUILDER143–150).

- passed · `cmd/xen-gate`, amb informes sintètics:
  - npm: una vulnerabilitat alta falla i una moderada és un avís; un informe mal format dona el codi 2 (`TestNPM`);
  - excepcions: una de vigent deixa passar, una de caducada torna a fallar, i el fitxer es rebutja si una excepció dura més de 14 dies, no té aprovació o té un camp desconegut (`TestExceptions`);
  - Go: una vulnerabilitat cridada falla i una que només és al mòdul és un avís (`TestGo`);
  - camins sensibles i etiqueta, també una etiqueta que s'hi assembla (`TestRevisio`);
  - dependències noves (`TestDeps`).
- passed · `gitleaks` 8.30.1 sobre tot l'historial (186 commits): cap secret.
- passed · `npm ci --ignore-scripts && npm run build` compila. `npm audit`: 0 vulnerabilitats.
- passed · `syft` 1.58.0 genera l'SBOM CycloneDX (73 components).
- passed · SHA-256 de `gitleaks` i `syft` comprovats amb els fitxers de sumes de cada versió.
- not_run · `govulncheck` en local: aquest entorn no arriba a `vuln.go.dev`. Corre al CI.
- not_run · Els workflows mateixos: corren per primer cop a la PR.
- passed · `TestRevisio` (BUILDER162): en un `synchronize` l'etiqueta no compta; entrada separada per NUL amb un nom no ASCII i un amb salt de línia; un canvi de nom fora d'un camí sensible demana l'etiqueta pel nom antic; un camí entre cometes de git surt amb el codi 2 (revisió del CTO a la PR 80, punts 2–4).
- not_run · `revisio-seguretat` amb `pull_request_target`, el `git fetch` de `refs/pull/N/head` amb el token per `GIT_CONFIG_*` i la treta de l'etiqueta en un `synchronize`: només es poden veure en una PR posterior, un cop el workflow sigui a `main`. Aquesta PR 80 no té el check: la revisa el CTO a mà.

## v0.1 · E14b · mode agenda, resposta, accio, sorteig i segona tanca · Linux x86_64, Go 1.26.12 · fonts i Xens sintètics

El detall és a [docs/builder/17_e14b_agenda.md](docs/builder/17_e14b_agenda.md) (BUILDER179–191, pendents d'Albert).

- passed · Cicle `agenda` amb la font sintètica:
  - El primer cicle té l'àncora a `beta`: 6 peticions, la `font_fallida` i `sense_troballa`.
  - El segon gira a `alfa`: 7 passos, 10 peticions, el camí `run/30 → commit → fitxer → issue/3`, una `torna` i 3 propostes.
  - `verify` refà el camí. Una puntuació canviada en un `pas` dona `verify_mismatch` (`TestCicleAgenda`).
- passed · `ReplayAgenda` amb el vector:
  - Refusa un camí truncat quan encara podia continuar. Accepta el mateix tall si porta `pressupost`.
  - Refusa un `pas` amb un altre destí, un altre nombre d'empats o de candidats, o un altre tipus (`TestReplayAgenda`).
- passed · Contracte del registre amb agenda. Es refusen:
  - un mode desconegut;
  - un `pas` dins d'un cicle `llista`;
  - un `pas` cap a si mateix o cap a un node no observat;
  - una aresta desconeguda, sense sentit o sense puntuació;
  - més empats que candidats;
  - una petició 0;
  - una `Reason` desconeguda;
  - una `accio` a un altre repo, una `accio` d'un `encarrec` dins d'un cicle i un `fet` d'una proposta `issue` (`TestValidate`).
- passed · `resposta` i `fet`, tant a l'app com al CLI en un procés:
  - Una resposta per proposta. Es refusen una resposta dolenta, una resposta a un esdeveniment que no és una proposta, un `fet` d'una proposta `issue`, d'un `soroll` o de res, i un segon `fet`.
  - `verify` compta les accions i `show` les mostra (`TestRespostaAccioTraps`, `TestProjectesAnswer`).
- passed · Issues trampa (§3 del doc 17). De 14 issues, només la #40 dona `accio`:
  - Cap marca en una altra línia, en majúscules, citada, al títol, d'una altra proposta, d'un `soroll`, d'un `encarrec`, anterior a la proposta, d'una PR o d'un altre repo dona `accio`.
  - Cap text d'instruccions, cap camí ni cap caràcter de control arriba al registre.
  - L'endemà no hi ha una segona `accio`. Una `accio` moguda a una altra issue no verifica (`TestRespostaAccioTraps`).
  - El títol de la #51 (instruccions, ESC, U+202E i la marca) arriba al registre només com a text net: cada caràcter de control o de format passa a ser un espai, i no hi ha cap marca, cap camí ni cap esdeveniment que hi apunti (revisió del CTO a la PR 94).
  - També en mode agenda (`TestAgendaAccio`).
- passed · La marca només compta a la darrera línia (BUILDER190). **Correcció de l'E14a:** el seu codi acceptava la marca a qualsevol línia, tot i que la seva entrada en aquest fitxer deia «la darrera línia exacta».
- passed · Sorteig:
  - 7 dies `agenda` i 7 `llista`, deterministes per llavor.
  - Lector estricte i canònic: un mode canviat, un camp desconegut, una altra llavor o un altre format es refusen.
  - Fora dels 14 dies no hi ha mode. `CheckDraw` troba el primer cicle fora del sorteig (`TestDraw`).
- passed · CLI amb sorteig:
  - `sorteig` no sobreescriu i no diu els modes.
  - `cycle --sorteig` pren el mode sortejat i no el mostra.
  - Errors: `mode_against_draw`, `outside_draw` i `bad_draw` (amb una gravació en lloc del sorteig).
  - `verify --sorteig` passa amb el sorteig bo i dona `verify_mismatch` amb un altre (`TestProjectesDraw`).
- passed · Segona tanca: `tick` sense `--permet` o sense mode dona un error d'ús, i amb una font fora de `--permet` dona `font_no_permesa` abans de llegir res (`TestProjectesCommands`, `TestProjectesTick`).
- passed · Vector `app/testdata/trajectory-v2/` refet:
  - Dues gravacions `Synthetic: true`; un cicle `llista`, dues respostes, un cicle `agenda` de 5 passos i 1 `torna` que troba l'issue #60 amb la marca de la proposta acceptada (una `accio`).
  - 30 esdeveniments i 31 nodes. Es refà byte a byte i `verify` el reprodueix sense font (`TestVectorV2`).
- passed · Fuzz dels lectors de `projectes`, ara també amb `ParseDraw`, `PullFiles` i `RunCommit`: 60 s en local (428.452 execucions), sense pànics.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`, amb `TestArchitecture` (cap porta nova a la xarxa).
- not_run · Cap lectura real d'`api.github.com` ni cap `tick` real: el primer, amb Albert i la guia.
- not_run · Pausa i represa d'un Xen v2: no eren a l'encàrrec (doc 26 §3); vegeu el §8 del doc 17.

## v0.1 · Pausa i represa d'un Xen v2 · Linux x86_64, Go 1.26.12 · fonts i Xens sintètics

El detall és a [docs/builder/18_pausa_v2.md](docs/builder/18_pausa_v2.md) (BUILDER192–195, pendents d'Albert).

- passed · App (`TestPausaV2`):
  - Es refusen una `represa` sense pausa i una segona `pausa`.
  - En pausa, un cicle dona `ErrPaused` sense llegir la font, i una `resposta` s'escriu.
  - Després de la `represa`, el cicle 2 corre.
  - `verify` passa, i `pausa` i `represa` són fora de cicle.
- passed · CLI en un procés (`TestProjectesPausa`):
  - `pause` i `resume` amb `--day` funcionen. Sense `--day` donen un error d'ús. Repetides, donen `paused` o `not_paused`.
  - `cycle` en pausa dona `paused`.
  - `tick` en pausa surt amb 0 sense crear cap font, i la tanca `--permet` continua donant `font_no_permesa`.
  - Després de `resume`, el cicle corre i `verify` passa.
  - `show` mostra la pausa i la represa.
  - `anchor` i `feedback` donen `journal_v2`.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.
- not_run · Pausa en un `tick` real del servei: amb Albert i la guia.

## v0.1 · E14c · sorteig amagat fins al 13/1 (CTO62 bis) · Linux x86_64, Go 1.26.12 · Xens sintètics

El detall és a [docs/builder/19_e14c_sorteig_amagat.md](docs/builder/19_e14c_sorteig_amagat.md) (BUILDER196–201, pendents d'Albert; la 201 aprovada el 21/12).

- passed · Empremta: el hash coincideix amb el del sorteig encara que el nom sigui un altre. Es refusen un altre sorteig, un byte de més, sense salt de línia final, en majúscules, amb un sol espai, sense nom, dues línies, CRLF i buida (`TestDigest`). També al fuzz de `projectes`, 30 s en local, sense pànics.
- passed · `sorteig` (`TestDrawEmpremta`):
  - `sorteig.json` amb 0600 i `sorteig.json.sha256` amb 0644, en el format de `sha256sum`.
  - `sha256sum -c` passa.
  - No es pot fer un segon sorteig, ni tan sols si s'ha perdut el fitxer del sorteig.
- passed · (a) Un sorteig vàlid del mateix Xen amb l'altre mode el dia 1, comprovat amb l'empremta vella, dona `sorteig_no_coincideix`:
  - a `cycle`, a `cycle` sense cap empremta al costat, a `tick` (abans de crear la font) i a `verify`;
  - també amb una empremta mal formada.
  
  Amb el Xen en pausa, `tick` també refusa el sorteig canviat. `--empremta` sense `--sorteig` dona un error d'ús, i `verify` amb l'empremta copiada a `validacio/sorteig.sha256` passa (`TestDrawEmpremta`).
- passed · (b) Dins dels 14 dies, en tots dos modes (un dia per `cycle` i l'altre per `tick`), cap sortida ni cap error diu «agenda», «llista», «peticions» o un nombre de peticions. `show` tampoc (`TestDrawBlind`).
- passed · `verify --sorteig` (BUILDER201):
  - Fins a l'últim dia del sorteig, segons el rellotge, diu «3 cicles» però no els esdeveniments ni els nodes.
  - A partir de l'endemà de l'últim dia del sorteig, ho torna a dir tot (`TestDrawBlind`).
- passed · (c) Fora dels 14 dies, amb `--mode`, el cicle torna a dir les peticions (`TestDrawBlind`). Les proves de l'E14b continuen passant (`TestProjectesDraw` ara escriu també l'empremta del sorteig «equivocat»).
- passed · Guions del runbook §12.3 (`xen-export`, `xen-copia-envia`): `sh -n`.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.
- not_run · Runbook §12 en un VPS real: el sorteig, `tick` amb `--sorteig`, la còpia `.9x` amb `runuser` i la revelació. Es farà amb Albert abans del 30/12.

## v0.1 · R1 · «diari» passa a «registre» (CTO67) · Linux x86_64, Go 1.26.12 · Xens sintètics

Encàrrec R1 del CTO (doc 27 §5). Canvien les paraules, no el format. Decisió BUILDER204 (pendent d'Albert): l'encapçalament «Diari persistent i represa · encàrrec 02» d'aquest fitxer es queda tal com és, perquè és el nom d'un encàrrec tancat; la resta del fitxer diu «registre».

- passed · Les sortides `còpia 9X02 desada · registre …` i `importat · registre …` (`TestMigrate`, que ara busca «registre»), i el motiu de `verify` «crida que el registre no recull».
- passed · Cap literal de text de `cmd/xen-run` ni d'`app` diu «diari» com a nom (`TestNoDiariLiterals`; comprovat a la inversa: amb el text antic, la prova falla). Cap sortida ni cap error de les ordres d'un Xen v1 i d'un Xen v2, amb els camins d'ús i de refús, diu «diari» (`TestNoDiariOutputs`).
- passed · Format intacte: cap fitxer de `testdata` canvia; els vectors CTO13 i v2 i els hashos de regles passen igual. `importa` d'una `.9x` feta abans del canvi (`adapter/ninex/testdata/v1.9x`) funciona, i `verify` del Xen importat passa (`TestMigrate`, `TestPortableRefusals`).
- passed · Els textos del Lab (`lab/graph`) no entren en cap hash, vector ni fitxer de referència (els hashos del Lab són dels fitxers d'entrada), i per això canvien.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.

## v0.1 · E18 · comptes (`identitat/` i `xen-id`) · Linux x86_64, Go 1.26.12 · compte i dades sintètics

El detall és a [docs/builder/21_e18_comptes.md](docs/builder/21_e18_comptes.md) (BUILDER205–218 i 227, pendents d'Albert).

- passed · TOTP: els vectors SHA-1 de l'RFC 6238 (8 xifres i les 6 darreres); s'accepta ±1 pas; es refusen ±2 passos, un codi ja fet servir, un d'anterior al darrer, lletres, longitud equivocada i xifres no ASCII (`TestRFC6238`, `TestComprovaTOTP`).
- passed · Alta: un sol compte; es refusen una contrasenya curta, una de comuna, una de massa llarga i una adreça mal formada; 10 codis de 16 caràcters en grups de quatre (`TestAlta`, `TestAltaVerifica` amb SQLite i l'Argon2id real; la contrasenya no és a la base de dades).
- passed · Entrada (`TestEntrada`):
  - Una adreça sense compte i una contrasenya errònia donen el mateix error.
  - Un TOTP no serveix dues vegades; un codi de recuperació serveix una vegada i envia `avis_codi`.
  - Amb 5 codis erronis, cal tornar a la contrasenya; el pas intermedi caduca als 5 minuts.
  - En sortir, la sessió es tanca.
- passed · Espera d'1, 2, 4, 8, 16, 32 i 60 s; a la desena errada en una hora, bloqueig de 15 minuts i `avis_bloqueig`; després es pot tornar a entrar; les errades de fa més d'una hora no compten (`TestEspera`).
- passed · Segon factor en bucle amb la contrasenya (BUILDER227, revisió del CTO a la PR 106; `TestSegonFactorEnBucle`):
  - «contrasenya → codis» repetit i l'enllaç de restabliment sumen al mateix comptador del compte;
  - al desè codi erroni en una hora: bloqueig de 15 minuts i `avis_segon_factor`;
  - durant el bloqueig no serveixen ni la contrasenya, ni el repte d'abans, ni l'enllaç d'abans, ni tan sols amb el codi bo;
  - després, una entrada completa esborra el comptador.
  
  Comprovat amb mutació: si les fallades no es compten per compte, la prova falla.
- passed · Sessió: caduca als 14 dies sense ús i als 30 dies encara que s'usi (`TestSessioCaduca`).
- passed · Canvis (`TestCanvis`):
  - La contrasenya nova tanca totes les sessions i envia un avís; la vella ja no serveix.
  - Els codis nous anul·len els vells.
  - El TOTP nou només val després d'un codi seu.
- passed · Restabliment (`TestRestabliment`):
  - Una adreça sense compte no rep cap correu i la resposta és la mateixa.
  - Com a màxim 3 per hora; un enllaç anterior no serveix.
  - L'enllaç sol no basta; serveix una vegada i caduca als 30 minuts; 5 intents erronis l'anul·len.
  - Un codi de recuperació serveix de segon factor.
  - Tanca les sessions.
- passed · Recuperació diferida (`TestRecuperacio*`, `TestFreGlobal`):
  - Avisos els dies 0, 1, 3, 5, 6 i 7.
  - Camí sencer: l'enllaç final serveix una sola vegada i el TOTP vell no completa la recuperació; al final hi ha contrasenya, TOTP i codis nous, i les sessions velles es tanquen.
  - Cap enllaç enviat abans del dia 7 no la confirma.
  - S'atura per correu, en entrar i des d'una sessió.
  - Com a màxim 3 en 30 dies, i després 30 dies de bloqueig.
  - Una adreça sense compte, o una recuperació ja en curs, no envia res; desactivada, no fa res.
  - Amb el fre: 14 dies i alerta.
  - Caduca 7 dies després de l'espera.
- passed · Registre de seguretat: la cadena és sencera; es detecten una entrada canviada i una d'esborrada; no conté l'adreça, cap contrasenya, cap codi ni cap testimoni (`TestRegistre`); `xen-id verifica` (`TestAltaVerifica`).
- passed · Adaptadors:
  - SQLite: 0600, WAL, versió, alta repetida, registre, tornar a obrir.
  - Caixa: nonce aleatori; refusa un AD, un segell, una clau o una mida equivocats, i un fitxer de clau que puguin llegir altres.
  - Argon2id: paràmetres; com a màxim 4 alhora amb 40 peticions simultànies.
  - Llista de 10.000 contrasenyes comunes.
  - SMTP: totes les plantilles; testimonis només al fragment; refusa adreces amb salts de línia o comes.
- passed · HTTP (`cmd/xen-id`):
  - Les cinc capçaleres a totes les respostes, també a 404, a 405 i als errors.
  - `Origin` absent, d'un altre lloc o amb barra: 403. Un formulari: 415. Un camp desconegut, dos objectes o un cos que no és JSON: 400. Més de 64 KB: 413.
  - CORS només per a l'origen exacte.
  - Galeta `__Host-` amb `HttpOnly`, `Secure`, `SameSite=Strict`, `Path=/` i 30 dies.
  - El restabliment respon igual amb compte o sense.
  - Límit de 30 per IP i minut, que es reinicia; `X-Forwarded-For` només des de loopback.
  - Rutes enumerades: cap no allibera ni escurça una recuperació.
  - Es refusa escoltar fora de loopback i un origen sense `https`.
- passed · Fuzz de les peticions a totes les rutes POST: 60 s en local, sense pànics ni respostes 500.
- passed · `arch_test`: `identitat` és domini pur; la xarxa només la importen `cmd/xen-id` i `adapter/correu/smtp`.
- passed · `gofmt`, `go vet ./...`, el vet de wasm, `GOOS=js GOARCH=wasm go vet ./...` (el servidor i SQLite no es compilen per a wasm, BUILDER218) i `go test -race -skip '^TestTwins$' ./...`.
- not_run · `govulncheck` en local (la xarxa d'aquesta màquina no arriba a vuln.go.dev). El passa el gate `seguretat` del CI.
- not_run · Enviament real per SMTP, `xen-id serveix` darrere de Caddy al VPS, la unitat de `systemd` i la prova de càrrega curta del doc 21 (C4). Són de l'E21b.

## v0.1 · E15 · vista per a l'app · Linux x86_64, Go 1.26.12 · registres i Xens sintètics

El detall és a [docs/builder/22_e15_vista.md](docs/builder/22_e15_vista.md) (BUILDER219–226, pendents d'Albert; la 220 aprovada el 21/12).

- passed · A cegues, un cicle `agenda` i un de `llista` amb les mateixes propostes donen la mateixa vista, byte a byte. Cap de les dues diu «agenda», «llista», «peticions», `mirats`, `llegit`, `mirat`, `mode` ni el repo de la fallida (`TestBlindSameForBothModes`). Fora del sorteig, les dues vistes són diferents i diuen el mode i les peticions. Comprovat amb mutació: si la vista no s'atura a cegues, o si diu el repo de la fallida, la prova falla.
- passed · Troballes (`TestFindings`): títols, prova i enllaços dels detectors `ci_vermell`, `alerta_dependencia` i `issue_fitxer_canviat`. El títol del node (amb `<script>`) no surt enlloc. La URL de l'issue va a `github.com/…/issues/new` i, descodificada amb `net/url`, té el títol, el cos i, com a última línia, `xen-proposta: <marca>`. L'encàrrec no porta URL.
- passed · Respostes i accions: el dia 1 només mostra el que s'havia respost al final d'aquell dia. Un dia sense cicle dona `sense_cicle`; un cicle sense propostes dona `res` (`TestFindings`).
- passed · Pausa i represa (`TestPause`).
- passed · `Build` no canvia el registre ni el magatzem (`TestReadOnly`).
- passed · `xen-run vista` sobre el vector v2 (`TestVista`):
  - amb `--sorteig`, dins dels 14 dies: troballes, sense mode, peticions, lectures ni agenda, i amb `amagada.fins`; el JSON no té claus desconegudes;
  - l'últim dia del sorteig continua a cegues; l'endemà, o sense `--sorteig`, ho diu tot;
  - una resposta es veu a la vista;
  - `vista` no canvia cap fitxer del registre;
  - un sorteig canviat dona `sorteig_no_coincideix`, i `--day -1` és un error d'ús.
- passed · `arch_test.go`: `vista` és domini i només importa `projectes` i `detect`.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.
- not_run · Revisió de Marca dels textos de les troballes i de l'agenda (BUILDER225).
- not_run · La vista a les pantalles reals: és l'E19.

## v0.1 · Seguiment de l'E14c (revisió del CTO a la PR 98) · Linux x86_64, Go 1.26.12 · Xens sintètics

El detall és a [docs/builder/20_e14c_seguiment.md](docs/builder/20_e14c_seguiment.md) (BUILDER202–203, pendents d'Albert).

- passed · Dins dels 14 dies, `cycle` i `tick` amb `--mode agenda` o `--mode llista` i `--sorteig` donen `bad_flags`, sortida 1, el mateix error per als dos modes i res a la sortida estàndard (`TestDrawBlind`). Fora dels 14 dies, `--mode` funciona com abans (`TestDrawBlind`, cas c). L'antic `mode_against_draw` ja no existeix (`TestProjectesDraw`).
- passed · `show --sorteig` dins dels 14 dies dona `font_fallida no_gravat` sense el node; l'endemà de l'últim dia torna a donar el node (`TestDrawBlind`).
- passed · `xen-export` llegeix la `.9x` amb `runuser -u xen -- cat` (runbook §12.3): `sh -n`.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.
- not_run · `xen-export` amb `runuser` en un VPS real: ha de sortir `xen-latest.9x` amb grup `copia` i cap `.tar.gz`. La prova la fa Albert abans del 30/12.

## v0.1 · E15 · `xen-motor` (servei del Xen per a l'app) · Linux x86_64, Go 1.26.12 · Xens sintètics

El detall és a [docs/builder/23_e15_motor.md](docs/builder/23_e15_motor.md) (BUILDER228–232, aprovades per Albert el 21/12).

- passed · Ordres (`TestOrders`, amb el vector v2):
  - el socket és 0660;
  - `vista` dona les 3 troballes;
  - `resposta si` s'escriu, i una segona resposta a la mateixa proposta dona `no_proposal`;
  - una resposta desconeguda dona `bad_answer`;
  - `fet` d'un encàrrec s'escriu, i la vista ho mostra;
  - `represa` sense pausa dona `not_paused`.
- passed · Ordres refusades amb `bad_request`, sense escriure res: buida, `{}`, llista, `cicle`, `pausa`, `exporta`, el camp `xen`, un dia negatiu o no enter, camps que no toquen, dos objectes i més de 4 KB (`TestOrders`).
- passed · Sorteig (`TestDraw`):
  - dins dels 14 dies, la vista és cega, sense agenda, mode ni peticions;
  - l'endemà de l'últim dia del sorteig, ho diu tot;
  - amb un sorteig canviat, el motor no arrenca (`sorteig_no_coincideix`) i no obre el socket.
- passed · Ús (`TestUsage`):
  - els errors d'ús donen el codi 2;
  - un Xen que no existeix dona `no_xen`;
  - un fitxer que no és un socket no s'esborra.
- passed · `arch_test.go`: `cmd/xen-motor` no arriba a la xarxa per cap paquet i no importa `net/…`.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.
- not_run · El motor desplegat al VPS amb el seu usuari i el grup del socket: és l'E21.

## v0.1 · E19 · App del Xen (Entrada, Avui i Agenda del lliurament 10) · Chromium (Playwright) i Go 1.26.12 · vista i comptes sintètics

El detall és a [docs/builder/25_e19_app.md](docs/builder/25_e19_app.md) (BUILDER240–247, per aprovar).

- passed · `TestAppXen` (CI):
  - els textos fixos del lliurament 10 hi són;
  - `xen.js` no fa servir `innerHTML`, `eval`, emmagatzematge local ni `document.cookie`;
  - no hi ha cap URL absoluta;
  - els enllaços es limiten a github.com;
  - les rutes `/api` són exactament les nou de `xen-id` i `xen-api`;
  - no hi ha script, estil ni gestors en línia, i hi ha CSP estricta;
  - hi són els tokens, el focus de 3 px, els 44 px, els 16 px, el mode fosc i el moviment reduït.
  - Mutació comprovada: canviar una ruta fa fallar la prova.
- passed · Prova en Chromium a mà, amb un servidor fals al mateix origen (30 de 31 punts; vegeu el `failed` de sota):
  - Entrada: enganxar «12 34 56» omple les sis caselles; un error no diu quin camp ha fallat; en entrar, el formulari es buida.
  - Avui:
    - «2 coses per fer», la data «Dc 23/12 · 2 projectes mirats», la fallida en ambre i «Per què ho he mirat:»;
    - només surt l'enllaç de github.com;
    - el títol amb `<img onerror>` surt com a text.
  - «Sí, obre l’issue» obre la URL de GitHub sense `opener` i desa `{"proposta":5,"resposta":"si"}`. «No» desa `no_ara`. Tots els POST porten JSON i l'origen.
  - Agenda: «Avui he mirat», amb el que ha mirat i el que no.
  - A cegues: sense xifres, la data sense «mirats», la fallida sense repo i l'Agenda amagada fins al 06/01.
  - Pausa: «El teu Xen està en pausa» i «Torna’l a posar en marxa», que desa la represa.
  - En mode fosc, el focus és de 3 px, cap objectiu fa menys de 44 px, els camps tenen 16 px o més, i «Surt» buida la vista.
- failed · «Cap error a la consola»: Chromium anota els dos 401 de `/api/estat` abans d'entrar. És la resposta esperada quan no hi ha sessió, i l'app no hi escriu res. No s'ha ajustat res.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.
- not_run · L'app servida per Caddy al VPS amb `xen-id`, `xen-api` i `xen-motor`: és l'E21.
- not_run · La revisió dels textos de la BUILDER245 per Marca, i una persona fent servir l'app.

## v0.1 · E19 · `xen-api` (porta de l'app al Xen) · Linux x86_64, Go 1.26.12 · sessions i motor sintètics

El detall és a [docs/builder/24_e19_api.md](docs/builder/24_e19_api.md) (BUILDER233–239, per aprovar).

- passed · La vista passa tal com la dona el motor; `?dia=N` envia el dia, i una consulta mal feta (`0`, `01`, `x`, dos dies, un altre paràmetre) dona 400 sense arribar al motor (`TestAvuiPassesTheViewThrough`, `TestAvuiRejectsBadQueries`).
- passed · `resposta` (`si`, `no_ara`, `soroll`), `fet` i `represa` envien exactament l'ordre del motor (`TestOrders`); un cos incorrecte, amb camps de més, amb dos objectes o de més de 4 KB dona 400 sense arribar al motor (`TestBadBodies`).
- passed · Sessió (`TestSession`, `TestClientIPGoesToXenID`):
  - sense galeta o amb una sessió que `xen-id` no reconeix, 401 i cap ordre;
  - si `xen-id` falla o redirigeix, 502 i cap ordre;
  - a `xen-id` hi arriba la galeta i la IP del client (l'última de l'`X-Forwarded-For` només si ve de loopback);
  - la galeta no surt mai al registre (log).
- passed · Origen i tipus: un POST sense l'origen exacte dona 403; un POST que no és JSON, 415; un GET d'un altre origen, 403. Mètodes i rutes que no toquen donen 405 o 404, i la llista de rutes és tancada (`TestOriginAndType`, `TestMethodsAndRoutes`, `TestRutes`).
- passed · Capçaleres de seguretat a totes les respostes, sense CORS (`TestHeaders`).
- passed · Codis del motor: `busy` → 503 amb `Retry-After`; `no_proposal` i `not_paused` → 409; `bad_answer` i `bad_request` → 400; la resta, una resposta il·legible o de més d'1 MB, o un motor absent → 502 (`TestMotorCodes`, `TestMotorAbsent`).
- passed · Límit de 120 peticions per minut i IP; la petició limitada no arriba a `xen-id`, i el minut següent es torna a comptar (`TestRateLimit`).
- passed · Arguments: l'escolta i `xen-id` només en loopback, l'origen només `https://host` (`TestFlags`).
- passed · `arch_test.go`: `cmd/xen-api` no importa cap paquet del projecte. Mutació comprovada: si s'hi afegeix la importació de `vista`, la prova falla.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.
- not_run · `xen-api` desplegat al VPS darrere de Caddy amb `xen-id` i `xen-motor`: és l'E21.

## v0.1 · E21 · Desplegament (sockets, tallafoc, còpies i avisos) · Linux x86_64, Go 1.26.12 · comptes, sessions i motor sintètics

El detall és a [docs/builder/26_e21_desplegament.md](docs/builder/26_e21_desplegament.md) (BUILDER248–258, per aprovar) i el pas a pas a [docs/ops/02_e21.md](docs/ops/02_e21.md).

- passed · `X-Forwarded-For` (BUILDER248): en un socket Unix, `xen-id` i `xen-api` en prenen l'última entrada; en loopback no se'l creuen mai (`TestIPDe`, `TestClientIPGoesToXenID`, `TestRateLimit`). Mutació comprovada: si se'l creuen també en loopback, les proves fallen a tots dos.
- passed · IPv6 per /64 (BUILDER249): dues adreces del mateix /64 comparteixen el límit, i una d'un altre /64 no (`TestLimitIPv6`, `TestRateLimitIPv6`). Mutació comprovada: amb /128, les proves fallen a tots dos.
- passed · Escolta: només `unix:` amb camí absolut i net, o loopback; el socket és 0660 i no se n'esborra mai un fitxer que no sigui un socket (`TestEscolta` a tots dos). `xen-api` i `xen-id` parlen per sockets Unix de veritat (`TestUnixSockets`).
- passed · `xen-id copia`: còpia coherent amb el compte, 0600, que `verifica` accepta, i que mai no escriu sobre un fitxer que ja hi és (`TestCopia`, `TestCopiaAvisa`). `xen-id avisa`: plantilla fixa i nom de servei limitat (`TestCopiaAvisa`, prova de plantilles de l'SMTP).
- passed · Caddy 2.11.9, compilat al contenidor: `caddy validate` i `caddy fmt` del Caddyfile. Amb dos sockets de prova:
  - un `X-Forwarded-For` inventat pel client arriba als serveis reescrit amb la IP de la connexió;
  - 200, 404 i 413 porten HSTS, i 200 i 404 també `nosniff`, `no-referrer` i la CSP, sense `Server`;
  - un cos de 70 KB es refusa amb 413.
- passed · `nft -c` i càrrega real de la taula `xen_sortida` al contenidor, dues vegades seguides (sense regles duplicades), amb i sense el fitxer de Caddy.
- passed · `systemd-analyze verify` (systemd 255) de totes les unitats, amb binaris de prova.
- passed · `shellcheck` dels scripts. `install-e21.sh` fases a i b al contenidor, amb `systemctl` simulat:
  - crea `e21.env` i s'atura;
  - refusa una configuració incompleta i una credencial que falta;
  - amb un SHA-256 que no coincideix, no instal·la cap binari;
  - refusa un fitxer de `deploy/` canviat o que no és a `SHA256SUMS`, i instal·la l'app des de `web-xen/` amb les empremtes comprovades;
  - genera `security.txt` amb `Expires` d'aquí a 365 dies i el Caddyfile amb el domini.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.
- not_run · Res de l'E21 s'ha executat al VPS. Hi falten: `systemd-analyze security`, els sockets amb els grups de veritat, el tallafoc amb el banc funcionant, l'avís per correu amb l'SMTP real, `runuser` dins de `xen-id-copia.service`, Caddy d'Ubuntu i el certificat ACME. És el runbook 02 (Dj 24/12 i Dt 29/12).
- not_run · `xen-explica`: és de l'E16, que encara no existeix.
- not_run · Avís per «pic d'entrades fallides» (doc 21 §4.7): no s'ha fet (doc 26 §4).

## v0.1 · `xen-api` lliga cada Xen al seu compte (condició del CTO) · Linux x86_64, Go 1.26.12 · sessions i motor sintètics

El detall és a la BUILDER259 ([docs/builder/26_e21_desplegament.md](docs/builder/26_e21_desplegament.md), per aprovar).

- passed · Una sessió viva d'un altre compte rep 403 `compte` en un GET i en dos POST, i cap ordre arriba al motor. Una resposta de `xen-id` sense compte dona 502. El compte propi passa. Cap referència de compte surt al registre (log) (`TestCompte`). Mutacions comprovades: si es treu la comparació, o la comprovació de la forma de la referència, `TestCompte` falla.
- passed · `--compte` és obligatori i ha de tenir la forma d'una referència (16 xifres hex en minúscula). Els casos que ja hi eren porten ara un `--compte` vàlid, perquè fallin pel seu motiu (`TestFlags`).
- passed · `GET /api/estat` de `xen-id` porta `Compte`. `xen-id alta` mostra la referència, i `xen-id compte` la torna a mostrar, sense l'adreça (`TestFlux`, `TestAltaVerifica`). Mutació comprovada: si la vista no porta `Compte`, `TestFlux` falla.
- passed · `systemd-analyze verify` de `xen-api.service` amb `--compte ${XEN_COMPTE}`.
- passed · `gofmt`, `go vet ./...`, el vet de wasm i `go test -race -skip '^TestTwins$' ./...`.
- not_run · Al VPS: és l'E21b (Dt 29/12), runbook 02 §4, pas 6.

## v0.1 · E16: el model darrere d'un port, i la prova 1 · Linux x86_64, Go 1.26.12 · proveïdors FALSOS i Xens SINTÈTICS

El detall és a [docs/builder/27_e16_model.md](docs/builder/27_e16_model.md) (BUILDER263–273, per aprovar). Encàrrec: [docs/tech/28_encarrec_prova_model.md](docs/tech/28_encarrec_prova_model.md).

- passed · Port `model`: el text es valida sense arreglar-lo (HTML, enllaços, marca `xen-proposta`, caràcters de control i invisibles, més de 600 caràcters), l'evidència es retalla i res del que porta pot tancar el bloc de dades (`TestValida`, `TestTrimPrompt`).
- passed · Porta de xarxa: només `POST` als dos camins dels dos hosts; es refusen 20 variants (altres mètodes, ports, camins, hosts semblants, `http`, loopback sense `--fals`). Cap redirecció se segueix, cap crida es repeteix, i cap error porta la clau ni l'adreça. Una clau de veritat no es dona mai a un proveïdor fals, ni la falsa a un de veritat (`TestAllowed`, `TestNewKeys`, `TestPost`).
- passed · Adaptadors `anthropic` i `mistral` contra un servidor fals: la forma de la petició, i resposta bona, tallada, negativa, amb HTML o enllaç, buida i que no és JSON (`TestExplica` a tots dos).
- passed · `xen-explica`: el que no és una sola petició estricta no arriba al proveïdor; el sostre de crides; el tall per temps; el registre (log) només porta codis i temps. No pren el socket d'un altre `xen-explica` viu i sí el d'un de mort (`TestHandle`, `TestSocket`, `TestRun`).
- passed · `xen-run explica`: amb ningú escoltant, amb una resposta hostil, amb un error i amb un fitxer d'explicacions trencat, el codi és 0 i `trajectory.json`, `obs/`, la vista i els blocs de la `.9x` són els mateixos. El nom del model no és a cap fitxer del Xen (`TestExplica` de `cmd/xen-run`).
- passed · Prova 1 sencera amb proveïdors falsos i un Xen sintètic amb història (`TestProva`): R0–R5, P0–P7 «si», resultat «passa», codi 0. 7 canvis i 2 apagades amb hora. Els sis comportaments hostils s'han servit tots. L'informe no porta claus, textos, la frase ni camins de la màquina. Una frase equivocada dona codi 2.
- passed · Controls negatius de P7 dins de cada execució: reordenar dues propostes i canviar un byte fan fallar la comparació de P3.
- passed · Gravació sintètica: amb 3 conjunts de repositoris (8 ADN a l'atzar amb el de la prova, 2 amb cadascun dels altres) × 3 dies, cada cicle dona 2 propostes o més i cap `font_fallida`, i el registre verifica (`TestRecordingAnyDNA`).
- passed · P8 (`arch_test.go`): `xen-explica` només arriba a `model` i `adapter/model/…`. Mutacions comprovades: si importa `adapter/journal/files`, `app` o `adapter/github`, la prova falla; si `adapter/model/socket` importa `net/http`, també.
- passed · Els vectors del registre v2 i de la `.9x` passen sense canviar-los (CTO13).
- passed · `gofmt`, `go vet ./...` i `go test ./...` (sense `TestTwins`); amb `-race`, els paquets nous i `cmd/xen-run`.
- not_run · Cap crida a Anthropic ni a Mistral de veritat. És la prova del 24/12 (doc 27 §6).
- not_run · La forma de la crida de Mistral no s'ha comprovat amb la seva documentació (host no accessible des del contenidor de treball): està provada només contra el servidor fals.
- not_run · P9 (el Xen de veritat intacte) i res al VPS.
- not_run · `sudo -n unshare -n` als executors del CI: es veurà a la primera execució d'aquesta PR.

## v0.1 · M1: `xen-run` a Windows i les peces de la prova 2 · Linux x86_64 i `windows-latest` (CI), Go 1.26.12 · Xens SINTÈTICS

El detall és a [docs/builder/28_m1_migracio.md](docs/builder/28_m1_migracio.md) (BUILDER260–262 i 274–276, per aprovar). Encàrrec: [docs/tech/29_encarrec_prova_migracio.md](docs/tech/29_encarrec_prova_migracio.md), punts 2 a 7.

- failed → passed · Primera execució del CI a `windows-latest`: `adapter/ninex` passa; fallen cinc proves de `adapter/journal/files` i `cmd/xen-run` perquè miren modes Unix, i `TestTickOrphanLock` perquè el bloqueig orfe no es pot trencar sense `/proc`. No era `syncDir`. Corregit només a les proves (BUILDER261–262); la segona execució passa.
- passed · Els vectors `v1.9x` i `v2.9x` passen sense canviar-los a Linux i a Windows (CTO13).
- passed · Recorregut VPS → portàtil → VPS amb el programa de veritat en processos amb l'entorn nu (`TestMigracio`): M1–M11 (sense M0) com a la taula del doc 28 §4, amb els números del doc 29 §3 de `main`. Mutacions comprovades: un fitxer temporal d'`exporta` fa fallar M10; un `--conte` que accepta un registre més llarg, o que no compara els esdeveniments, fa fallar M4 i M9.
- passed · `identitat` no escriu res, no crea la carpeta de dades i no diu mode, ni nombre d'esdeveniments, ni peticions (`TestMigracio`).
- passed · `pause` i `resume` sense `--day` en un Xen sobre projectes prenen el dia del rellotge; un `--day` negatiu es refusa (`TestProjectesPausa`).
- passed · `gofmt`, `go vet` (també amb `GOOS=windows`) i `go test` de `cmd/xen-run`, `adapter/journal/files`, `adapter/ninex` i l'arrel, en local.
- passed · `TestMigracio` a `windows-latest`: la feina `windows` del CI passa al commit 2e0e37d.
- not_run · Res en un Windows de veritat fora del CI, ni al VPS. `tick` amb token a Windows no s'ha provat (el CI no fa xarxa).
- not_run · El tercer dia del recorregut (cicle del 28 al VPS): el vector només porta dues gravacions.
- not_run · `importa --substitueix` (punt 1): no s'ha fet; va després de la prova.

## v0.1 · E16: `max_tokens` de Mistral a 4096 (condició d'Albert a la BUILDER272) · Linux x86_64, Go 1.26.12 · proveïdor FALS

- passed · La crida a Mistral porta `max_tokens` 4096, amb el valor escrit a la prova (`TestExplica` d'`adapter/model/mistral`). Mutació comprovada: amb 1024, la prova falla.
- passed · `go vet ./...` i les proves de `adapter/model/…`, `cmd/xen-explica`, `cmd/xen-prova-model` i arquitectura, amb `-race`.
- not_run · Cap crida a Mistral de veritat: si Small 4 raona sense demanar-l'hi, i si 4096 n'hi ha prou, ho dirà la sonda.

## v0.1 · `xen-local`: correccions de la revisió del CTO de la PR 125 (CTO71) · Linux x86_64, Go 1.26.12 · `ssh` SIMULAT

El detall és a [docs/ops/03_app_al_portatil.md](docs/ops/03_app_al_portatil.md) (BUILDER277–282, per aprovar).

- passed · Cec per defecte: sense cap opció, el 29/12, el 30/12 i més endavant, l'ordre `vista` porta `--sorteig /var/lib/xen-sorteig/sorteig.json`; el 28/12, no. `xen-ordres` refusa `--sorteig` i `--cec-des-de`, i `xen-local` refusa `--sorteig`, `--cec-des-de`, `--xen` i `--data` (`TestOrdres` i `TestUs` de `cmd/xen-ordres`; `TestUs` de `cmd/xen-local`).
- passed · Una sola connexió: obrir l'app i respondre tres troballes són 7 ordres i 1 connexió (`TestUnaConnexio`).
- passed · Si es talla, una lectura es repeteix en una connexió nova i una resposta s'envia una sola vegada; una connexió morta abans d'enviar res es torna a obrir; el silenci s'acaba amb el temps de la petició (`TestTall`). Com a molt 3 connexions noves en 30 s (`TestPoquesConnexions`).
- passed · Si a l'altra banda no hi ha `xen-ordres` (un intèrpret, un bàner), no s'hi envia res (`TestNoEsXenOrdres`).
- passed · `xen-ordres`: només les quatre ordres; 21 línies mal formades o amb valors de més es refusen sense executar res; una línia massa llarga acaba la sessió; una sessió sense ordres s'acaba sola; no s'executa com a `root` (`TestOrdres`, `TestAnswers`, `TestSessio`, `TestUs`).
- passed · Els dos programes de veritat junts, amb un `ssh` simulat que executa `xen-ordres`: salutació, tres ordres en una connexió i final del procés en tancar. Una clau refusada dona el missatge de la clau, i no el de la xarxa (`TestSSHAmbXenOrdres`, `TestDiagnosi`).
- passed · `arch_test.go`: `cmd/xen-ordres` no importa cap paquet del projecte ni `net`. Mutacions comprovades: totes dues importacions fan fallar la prova.
- passed · `shellcheck` i `sh -n` de `deploy/app-local/install-clau-app.sh`. `go vet` i compilació de `cmd/xen-local` per a Windows.
- not_run · Res contra el VPS: ni la clau, ni `sudo`, ni `AllowUsers`, ni `ufw limit`. L'script d'instal·lació no s'ha executat.
- not_run · `xen-local` amb l'`ssh` de Windows.

## v0.1 · Correu: TLS 1.2 amb OVHcloud (E21) · Linux x86_64, Go 1.26.12

- passed · Mesurat des del VPS (23/12, `openssl s_client`, sense credencials): `smtp.mail.ovh.net` i `ssl0.ovh.net` refusen TLS 1.3 als ports 587 i 465; accepten TLS 1.2 amb ECDHE-RSA-AES256-GCM-SHA384 i un certificat vàlid per al nom.
- passed · `TestConfigTLS`: 1.3 si el servidor en té; 1.2 com la d'OVHcloud. Es refusen 1.2 sense ECDHE, 1.2 amb CBC, TLS 1.1, un certificat d'un altre nom i un que no signa ningú conegut.
- not_run · Cap enviament real per OVHcloud amb aquest codi, ni amb l'àlies com a remitent.
