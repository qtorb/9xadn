# Builder · Encàrrec 01 · Nucli `explore` sobre fixture sintètic

19/12/2026 · 9xADN_Builder1 · Encàrrec aprovat: [docs/tech/05](../tech/05_encarrec_builder_01.md). Disseny: [02](../tech/02_motor_exploracio.md) §2–5 i [06 · Arquitectura hexagonal](../tech/06_arquitectura_hexagonal.md). PR: qtorb/9xadn#16.

Decisions aplicades: **CTO1** (Wikidata com a graf), **CTO5** (`core` v1 congelat i `explore` nou al costat) i **CTO10** (arquitectura hexagonal). Numeració per rols, confirmada per Albert el 19/12/2026: les decisions del CTO són CTOn (les antigues D15–D23 són CTO1–CTO9) i les del Builder són BUILDERn.

Totes les xifres d'aquest document són **sintètiques**. Demostren capacitat tècnica sobre un graf fet a mà, no valor per a persones.

## Segona versió, després de la revisió del CTO

La primera versió de la PR implementava l'encàrrec anterior a la PR 15. Aquesta versió hi fa un merge de `main` i segueix l'encàrrec aprovat:

| Peça | Fitxer | Paper |
|---|---|---|
| Contracte `Trajectory` v1 (amb `Seed`, `Observation.In` i `Store`) | `explore/types.go` | Domini |
| Regles v1 segons el 02 §3.6, `Derive(dna)`, `RulesHash()` i `DefaultSeed()` | `explore/rules.go` | Domini (dades) |
| Port `Graph` i `ObserveError` | `explore/ports.go` | Port de sortida |
| `Need(state)`, `Step(state, obs)`, `Failure` i `OutOfBudget`, totes pures | `explore/engine.go` | Domini |
| `New`, `Parse(raw, store)`, `Replay(t, store)`, `Begin` i `apply` | `explore/replay.go` | Domini |
| Validació i hash d'observacions | `explore/observation.go` | Domini |
| `ExecutarCicle(t, store, g, day, cycle, budget)` | `app/cycle.go` | Cas d'ús |
| Adaptador `Graph` sobre JSON | `adapter/fixture/` | Adaptador de sortida |
| Regla de dependències | `arch_test.go` | Prova |
| Graf sintètic i el seu generador | `explore/testdata/graph/` | Dades de prova |

`explore` no crida mai cap port. El bucle `Need → Graph.Observe → Step`, el pressupost en peticions i la conversió d'errors en `font_fallida` són a `app`. No s'ha tocat `core/`, `lab/`, `discovery/` ni la PWA, i no hi ha xarxa ni UI.

## Decisions del Builder

| ID | Estat | Decisió | Motiu |
|---|---|---|---|
| BUILDER1 | Substituïda per l'encàrrec aprovat | L'adaptador vivia a `source/fixture` | Ara és a `adapter/fixture`, tal com diu el 06 §6 |
| BUILDER2 | Acceptada pel CTO amb un ajust (ja aplicat) | `Event.Path` i `Event.Reason`. `Sitelinks` és un mapa `cawiki → títol` limitat a `Engine.Langs` | La troballa s'explica sola i `Replay` la valida. **Ajust:** l'adaptador filtra les llengües i `ValidateObservation` rebutja qualsevol llengua de fora |
| BUILDER3 | Vigent | `Score` desa els factors bruts i els pesos, i `Total = Σ / 100`, com al 02 §3.3 | `Replay` comprova que els pesos corresponen a l'ADN i que la suma és correcta |
| BUILDER4 | Vigent | Un cicle es tanca en arribar a la primera troballa (`MaxFound = 1`) | Proposta de la CTO9 |
| BUILDER5 | Substituïda | `torna` anava al pare | Ara va a l'avantpassat amb més destins sense explorar (en cas d'empat, el més profund), com diu el 02 §3.4. Es calcula amb observacions que ja es coneixen, sense fer cap petició |
| BUILDER6 | No acceptada pel CTO, i substituïda | La novetat era local a cada cicle | Ara la novetat és `100 − relació màxima amb tots els visitats` de la trajectòria. `Replay(t, store)` reconstrueix `Known` a partir de les observacions referenciades a `Event.Obs` |
| BUILDER7 | Absorbida pel 02 §3.3 | Relació amb classes directes | Ara és el Jaccard de classes directes, tal com fixa el CTO |
| BUILDER8 | Substituïda | La llavor es derivava del `XenID` | Ara és `Trajectory.Seed`. `DefaultSeed()` només el fa servir el runner, i el desempat és `NewPCG(t.Seed, seq)` |
| BUILDER9 | **Retirada** | `RelUnit` 34 i `NovPenalty` 30, provisionals | Han desaparegut amb la taula del 02 §3.6. A9 passa amb la taula del CTO sense cap ajust. Vegeu els riscos sobre el fixture |
| BUILDER10 | Vigent | El graf el genera un script determinista amb regles escrites a mà. Els QID són ficticis i el CI comprova que es regenera idèntic | Amb ~300 nodes, editar-lo a mà provocaria errors |
| BUILDER11 | Vigent | Al CI, el fuzz fa servir `-fuzzminimizetime 50x` | Amb el valor per defecte, la minimització deixava `FuzzParse` en ~200 execucions |
| BUILDER12 | Proposada | `ExecutarCicle` rep i retorna un `explore.Store` (observacions per hash): `ExecutarCicle(t, store, g, day, cycle, budget) (Trajectory, Store, error)` | L'encàrrec no tenia on desar observacions, i el CTO no accepta BUILDER6. El magatzem persistent és l'encàrrec 02; aquí el `Store` és un mapa en memòria. Un `store` nil vol dir «cap observació» |
| BUILDER13 | Proposada | `Parse(raw, store)`. Amb `store` nil, només es valida el diari i `State.Complete = false`, i `Begin` es nega a continuar | Permet validar un diari sense les seves observacions sense que una represa sigui silenciosament no determinista |
| BUILDER14 | Proposada | Pressupost en peticions: `app` només crida `Observe` si `usades + CallMax ≤ budget` i envia com a molt `BatchMax = 50` QID per crida. El contracte del port diu que una crida declara com a molt `CallMax = 2` peticions (una lectura per lots i una cerca d'entrants). Si en declara més, es tracta com a `font_fallida` | `Observe` declara el cost després de la crida. Sense una cota prèvia, A8 («mai supera») no es podria garantir. `CallMax` és a `rules` i el CTO el pot revisar. L'adaptador de fixture declara una petició per cada lot de 50 |
| BUILDER15 | Proposada | Les observacions ja conegudes no es tornen a demanar en cicles posteriors (`Need` només demana el que falta a `Known`) | Estalvia pressupost i fa la represa exacta. Amb Wikidata real vol dir que una entitat no es refresca. Cal decidir-ho a l'encàrrec 02 (memòria cau per revisió) |
| BUILDER16 | Proposada | A més de `Sitelinks`, també `Label` i `Desc` es limiten a `Engine.Langs` | És la mateixa minimització del 02 §4. El node «sense etiqueta» del fixture té l'etiqueta en `de`, i el filtre la treu |
| BUILDER17 | Proposada | Els candidats són per aresta (QID, PID, Dir) i s'ordenen per `(score desc, número de QID, número de PID, Dir)`. Només els empatats en `score` passen per PCG | El 02 §3.3 diu «QID asc» i aquí s'interpreta com a ordre numèric, que és el mateix que fa servir `In` |
| BUILDER18 | Proposada | `Event.Obs` porta els hashes de les observacions lliurades des de l'esdeveniment anterior (també a `font_fallida` i `sense_troballa`). Cada observació es referencia una sola vegada | `Replay` necessita exactament les observacions que han entrat al domini. Així, la represa és byte a byte |

## Taula de regles v1

`RulesHash` = `ad16ba7c05573b7f94dc9b633596eaeda0f3dff52e4cc9d551b175efa3810aa3`

Pesos i llindars, copiats del 02 §3.6 sense cap canvi:

| Paràmetre | Fórmula |
|---|---|
| `w_nov` / `w_rel` | `20 + 60·Cur/100` / `20 + 60·Esp/100` |
| `w_str` / `w_pref` / `w_cont` | `30` / `10 + 40·Pla/100` / `30·Per/100` |
| `w_rep` / `w_hub` | `10 + 30·Cur/100` / `10 + 50·Pru/100` |
| `LlindarPas` / `LlindarTroballa` | `10 + 20·Pru/100` / `40 + 30·Pru/100` |
| `NovetatMin` / `RelacióMin` | `50` / `5 + 25·Esp/100` |
| `PassosMax` / `TornadesMax` / `Oblit` | `8 + 4·Efi/100` / `1 + Aut/50` / `(100 − Con)/25` |

- **Constants:** `CapGrau = 5000`, `DistMin = 2`, `EntrantsMax = 20`, llengües `ca, es, en`, repetició de 25 en els darrers 4 passos.
- **Constants del Builder (BUILDER14):** `BatchMax = 50`, `CallMax = 2` i un sostre de 200 peticions per cicle.
- **Llista blanca i vetos:** sense canvis respecte a la primera versió.

## Resultats (sintètics)

| Criteri | Prova | Resultat |
|---|---|---|
| A2 | `TestDeterminism` | 3 `Seed` × 3 ADN × 5 cicles, idèntic byte a byte (diari i observacions). Amb `Seed` 1–30, 5 diaris diferents i 38 decisions amb empat |
| A3 | `TestResume` | 3 `Seed` × 3 ADN: 3 cicles = 1 + `Parse(raw, store)` + 2 |
| A4 | `TestGate` | `Seed` 1–1.000, mateix `XenID`: 3.757 passos, 952 troballes, cap violació. A més, `TestGateAllAnchors`: totes les àncores × 3 ADN, 7.020 passos |
| A5 | `TestExplanation` | 328 troballes amb el camí reconstruït |
| A6 | `TestSilence` | Zona Z, 30 `Seed` × 3 ADN: sempre `sense_troballa` |
| A7 | `TestGraphFailure` | Fallada a cada crida del port en els cicles 1–3 (16 punts). També una entitat equivocada, un cost fora de contracte i un error genèric: sempre `font_fallida` |
| A8 | `TestBudget` | Pressupostos 1–80: peticions ≤ pressupost. A més, un port que sempre declara `CallMax` no el supera mai |
| A9 | `TestPredisposition` | Àncora fixa, `Seed` 1–30, ADN del §3.6: 30/30 (BFS mitjana ~1,85 contra ~3,0) |
| A10 | `TestReject` | 26 casos rebutjats, incloses observacions absents o alterades al `Store`. Exactament 20.000 esdeveniments s'accepten |
| A11 | `FuzzParse`, `FuzzObservation` | 5 s: 264.140 i 304.344 execucions, sense pànic |
| A12 | `TestNoMagicNumbers` | `engine.go` no conté cap número que no sigui 0 o 1 |
| A13 | `TestDNAMapping` | Tot 0, tot 100 i els tres ADN de referència. Aprofundir: `w_rel = 74`, `w_nov = 32`, `w_cont = 24` |
| A14 | `TestStaleIncoming`, `TestIncoming` | 268 passos per enllaç entrant. L'entrant obsolet B33 → A10 es descarta sense error |
| A15 | `TestArchitecture` | Passa. Falla, com cal, si s'afegeix temporalment `net/http`, `os` o `time` a `explore/`, o si `adapter/fixture` importa `app` o un altre adaptador (provat i desfet) |
| Punt 5 | `TestDeterminismAST` | Falla, com cal, amb `rand.IntN` global, una sentència `go` o una `var` de paquet mutable (provat i desfet). `v1` ara és una funció |

## Riscos i límits

- **Fixture i A9:** a la primera ronda, quan A9 fallava, vaig fer més densos els ponts entre regions del fixture (de cada 10 nodes a cada 4). Aquell canvi es manté. Les regles ara són les del CTO sense tocar, però el graf l'he fet jo i el vaig retocar mentre mirava A9: el 30/30 continua sent una prova de sanitat sobre dades pròpies, no l'E3. El calibratge real és la CTO11.
- **Empats:** amb una àncora fixa n'hi ha pocs. Per tenir-ne, el fixture conté quatre nodes simètrics al costat de A1. Amb `Seed` 1–30 surten 5 diaris diferents.
- **Cost real:** el fixture compta una petició per lot. Les xifres de pressupost no representen el cost de Wikidata (lectura més cerca d'entrants). Ho tracta el CTO a la CTO9.
- **govulncheck** no es pot executar aquí (l'entorn no permet `vuln.go.dev`). S'executa al CI.
