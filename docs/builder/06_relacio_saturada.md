# 06 · Relació saturada, diversitat en igualtat i món v3 · lliurament del Builder

19/12/2026 · Builder (Claude). Encàrrec: [docs/tech/17](../tech/17_encarrec_builder_06_relacio_saturada.md) (CTO21, CTO22 i CTO23), aprovat per Albert. El doc 17 és a la PR 30. Va abans de B3b. **Totes les xifres són virtuals i sintètiques:** grafs generats amb QID ficticis, cicles virtuals i cap xarxa. No diuen res de Wikidata ni del valor per a persones.

## Què fa

- **CTO21 · Relació saturada.**
  - Regles v1, revisió 2: `RelSatMul` = 2 a la taula, i `RelSat = 2·RelacióMin` (34 amb l'ADN Equilibrada).
  - La puntuació fa servir `RelEf = min(100, 100·Rel / RelSat)`.
  - El `Rel` cru continua decidint la condició de troballa i les mètriques.
  - El desglossament (`Score`) porta `RelSat`. `checkScore` comprova que coincideix amb l'ADN i que el total està calculat amb `RelEf` (M3).
  - `RulesHash`: `72146f9407cbbd75c6e55d88361ba154c94b222b9f2b1d61a8bbdd77635e2cce`.
  - Un diari de la revisió 0 o de la 1 falla amb `RulesRevisionError{Revision}` (M5).
  - El `tracker` i la línia base d'atzar fan servir la mateixa puntuació.
- **CTO22 · Diversitat amb el mateix nombre de passos (opció D).**
  - Per a cada àncora i llavor, es prenen els moviments de la setmana en l'ordre del diari (un pas enrere no compta), amb *k* = el menor dels dos totals.
  - Es compten els grups de relació diferents dins dels primers *k* moviments del motor i dels de l'atzar, i es fa la mitjana sobre les àncores amb *k* ≥ 7.
  - Les àncores que en queden fora es reporten.
  - La definició és escrita a la taula de T de l'informe, que és l'única que mostra la diversitat.
- **Troballes per cicle (M7):** taula nova a l'informe i al `results.json`. Per a cada cicle de l'1 al 7, quantes execucions (llavor × àncora) troben, al motor i a l'atzar.
- **CTO23 · Món v3.**
  - Generació amb `gen-v2.go -v3`: la mateixa recepta (BUILDER48) amb la llavor 20261220. Sense `-v3`, el v2 surt idèntic byte a byte.
  - `anchors-synthetic-v3.json`, amb la mateixa regla.
  - `TestCapacityV3`, i el pas de CI corresponent.
  - El v3 és el fixture per defecte i el de validació. El v2 passa a ser de desenvolupament.
  - **Ordre:** el commit `acc6831` (món, àncores i capacitat) es va pujar abans de la primera execució del motor sobre el v3.

## Què no fa

No canvia pesos, llindars, la porta, `RelacióMin`, el llindar de 25/30 ni la regla «guanya les tres». Tampoc toca la CTO12, B3b, la xarxa ni `wd-sample-v1`. No migra diaris.

## Nota sobre la CTO22

A la capçalera del doc 17, la cita literal d'Albert diu «Diversitat: opció A (mateix nombre de passos)». A la taula del §3, en canvi, l'opció A és «grups per cicle» i la D és «mateix nombre de passos». El doc (§3 i §5.2) i el missatge del CTO fixen la **D**, que és la que coincideix amb la descripció d'Albert. És la que he aplicat.

## Decisions BUILDER51–BUILDER57

Les decideix Albert; fusionar la PR no n'aprova cap. Les candidates de B3b es renumeraran a continuació.

| ID | Decisió | Motiu |
|---|---|---|
| BUILDER51 | **`RelSat` com a multiplicador a la taula** (`RelSatMul` = 2), no com una fórmula pròpia. El desglossament de cada `Score` porta `RelSat`, igual que els pesos | Una fórmula independent (`10 + 50·Esp/100`) dona 35 amb l'ADN Equilibrada, i no 34 = 2·17, per l'arrodoniment enter. Desar `RelSat` al desglossament fa que `RelEf` i el total es puguin reconstruir sense les regles (M3). Afegeix un camp al format del diari, que encara no està congelat (CTO13) |
| BUILDER52 | **`RulesRevisionError{Revision}`** substitueix `RulesRevision0Error` (BUILDER43) i reconeix les revisions 0 i 1 | Un sol error per a totes les revisions anteriors, que diu quina és |
| BUILDER53 | **La condició de troballa de l'atzar també fa servir el total saturat.** És la mateixa fórmula que el motor, i el Lab la comprova (`TestTrackerMatchesEngine`) | BUILDER36 i 37: el Lab mesura tots dos amb la mateixa fórmula. Conseqüència: la C-b del v2 es mou una mica (266, 252 i 247 ‰) i continua complint |
| BUILDER54 | **Detalls de la diversitat D:**<br>· els moviments són els `pas` de cada `CycleRec`, en ordre i amb els 7 cicles seguits;<br>· *k* es reporta per àncora;<br>· si totes les àncores d'una llavor queden fora, motor i atzar valen 0 i és un empat;<br>· el valor és la mitjana ×1000 | Doc 17 §3. Determinista i exacte al JSON |
| BUILDER55 | **Troballes per cicle:** recompte d'execucions (llavor × àncora) que acaben el cicle *c* amb troballa | Doc 17 §6, M7 |
| BUILDER56 | **Proves d'`app` adaptades sense canviar-ne el criteri:**<br>· `TestInterrupt` interromp el primer cicle, després del primer, que fa almenys dues crides;<br>· `varied` falla a la primera crida del cicle 2 (`FailOnCall: 1`), perquè amb la CTO21 el cicle 2 només en fa una | Com la BUILDER46: el que es comprova (interrupció sense escriure res i `font_fallida`) és el mateix |
| BUILDER57 | **`gen-v2.go -v3`** per generar el v3. La nota del v2 no canvia (el fitxer és idèntic). El propòsit «validació» s'assigna automàticament només a `synthetic-v3.json` | CTO23: el mateix generador i una altra llavor. El v2 ja no és net |

## Criteris d'acceptació (resultats virtuals · sintètics)

| # | Estat | Prova i resultat |
|---|---|---|
| M1 | **failed (A9)** / CI | `go vet ./...` (també wasm) passa. A `go test -race ./...` tot passa **excepte A9** (`TestPredisposition`, vegeu més avall). `govulncheck` està blocat en local i corre al CI. Cap dependència nova |
| M2 | passed | `TestRelationSaturates`: amb `Rel` 40 i 100, `RelEf` = 100 i el mateix total; amb `Rel` 17, 50; per sota de `RelSat`, proporcional |
| M3 | passed | `TestRelationBreakdown`: cada `Score` del diari porta `RelSat` = 34 i `Total = Sum()` amb `RelEf`. `Replay` rebutja un `RelSat` canviat i un total calculat amb el `Rel` cru |
| M4 | passed | `TestTrackerMatchesEngine` en verd. Les 450 trajectòries de cada experiment (v3, v2 i v1) passen `Replay` i `Verificar` |
| M5 | passed | `TestRulesRevisionRejected`: els hashs de les revisions 0 i 1 donen `RulesRevisionError` amb el número de revisió, a `Replay` i a `Parse` |
| M6 | passed | `TestCapacityV3` (commit `acc6831`, anterior al motor): C-a 11, 11 i 11 · C-b 271, 214 i 238 ‰ · C-c 14 ‰ · C-d 111 ‰. Primer intent, cap ajust |
| M7 | **T failed** · R5 passed | Vegeu les taules de sota. No s'ha ajustat res |
| M8 | passed | Dues execucions completes del v3 donen el mateix `results.json` i `report.html`, byte a byte (`TestPurpose` per a la CLI). L'informe continua inert (`TestHostileLabel`, `TestReportInert`) |

### M7 · T i R5 (30 llavors · 7 cicles · pressupost 60 · `RulesHash` `72146f94…`)

| Món | Propòsit | T (cal 25) | Troballes | Relació | Diversitat | R5 (cal 25) | A–B / A–A / B–B |
|---|---|---|---|---|---|---|---|
| v3 (`766e35a2…`) | validació | **0 · failed** | 29 (motor 437 ‰, atzar 255 ‰, 1 empat) | 30 | **0** (6,83 contra 6,98 grups; 17 empats; *k* 49–64) | **30 · passed** | 0,142 / 0,776 / 0,490 |
| v2 (`6122627e…`) | desenvolupament | 2 · failed | 30 (509 ‰ i 218 ‰) | 30 | 2 (6,78 i 6,94; 11 empats) | 30 · passed | 0,234 / 0,610 / 0,539 |
| v1 (`0c25e76e…`) | desenvolupament | 1 · failed | 3 (428 ‰ i 423 ‰, 27 empats) | 30 | 11 (6,98 i 6,86; 18 empats) | 30 · passed | 0,162 / 0,704 / 0,404 |

Cap àncora no ha quedat fora de la diversitat en cap món (*k* ≥ 44 a tot arreu).

**Troballes per cicle sobre el v3** (90 execucions per cicle):

| Cicle | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|
| Motor | 71 | 31 | 42 | 27 | 21 | 54 | 30 |
| Atzar | 21 | 24 | 26 | 24 | 21 | 21 | 24 |

**Lectura, sense cap correcció:**

- La CTO21 fa el que havia de fer: el motor troba més que l'atzar des del primer cicle (71 contra 21) i guanya les troballes en 29 de 30 llavors i la relació en 30 de 30.
- Amb el mateix nombre de passos, **l'atzar fa servir més grups de relació que el motor** (6,98 contra 6,83). El motor no guanya la diversitat en cap llavor: 17 empats i 13 derrotes. Ara és aquesta mètrica la que bloca T.
- Al cicle 5, motor i atzar empaten (21 i 21).
- Segons el doc 17 §7, si T no passa, el CTO torna a Albert amb la diagnosi abans de tocar res, i el dia real es mou. R5 passa, i per tant no hi ha cap aturada per R5.

## Punt obert: A9 (`TestPredisposition`) falla amb la CTO21

A9 és la prova de sanitat de l'encàrrec 01: àncora fixa, llavors 1–30 i fixture v1. Comprova que Desviar-se arriba més lluny que Aprofundir en almenys 25 de 30 llavors.

- Amb la revisió 1 (encàrrec 05) donava 26/30. Amb la CTO21 dona **23/30** i falla.
- **No he ajustat res** (CTO11): ni el llindar, ni el fixture, ni la prova.
- El CI de la PR quedarà en vermell per aquesta prova fins que es decideixi.

Opcions, que ha de decidir Albert amb el CTO:

1. Mantenir A9 tal com és. El CI queda vermell i la CTO21 no es pot fusionar.
2. Convertir A9 en una prova que informa del resultat sense exigir el 25/30, com la BUILDER42. Té sentit perquè el fixture v1 ja és de desenvolupament, i l'E3 es mesura amb R5 al Lab, que passa 30/30 sobre el v3.
3. Una altra definició o un altre món per a A9, decidida abans de mesurar.

## Riscos

- **El v3 és sintètic i el va dissenyar el Builder.** No diu res de Wikidata.
- **El marge de C-a** continua sent petit (11 conjunts, per a un mínim de 10).
- **BUILDER45** (els nodes morts persisteixen entre cicles) continua aprovada només de moment.
