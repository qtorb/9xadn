# 05 · Correcció del Lab: on comença el cicle, novetat i món v2 · lliurament del Builder

19/12/2026 · Builder (Claude). Encàrrec: [docs/tech/16](../tech/16_encarrec_builder_05_correccio_lab.md) (CTO18, CTO19 i CTO20). Albert me l'ha passat i l'he fet abans de B3b. El doc 16 és a la PR 28, que encara no és a `main`. **Totes les xifres són virtuals i sintètiques:** grafs fets per generador amb QID ficticis, cicles virtuals i cap xarxa. Mostren capacitat tècnica sobre grafs propis, no valor per a persones ni res sobre Wikidata.

## Què fa

- **CTO18 · Cada cicle comença a l'àncora.** En obrir un cicle, el camí es redueix a l'àncora activa (`openCycle`, que comparteixen el motor i `Replay`). Un primer `pas` que no surti de l'àncora no compleix `From = top` i `Replay` el rebutja.
- **CTO19 · Novetat contra àncores i troballes.** `Nov = 100 − max Jaccard(classes, àncores activades fins ara ∪ troballes)`. Un node ja visitat continua tenint novetat 0. Les troballes es desen a l'estat com a QID (`found`, intern i reconstruït del diari).
- **Regles v1, revisió 1.** Nou camp `Rules.Revision = 1` dins de la taula. Hash nou: `RulesHash` `8f789a8bf96b742fdbe812e23a38dcb28ece3e15b182bfca21272bee80e4aae5`. Un diari amb el hash de la revisió 0 (`ad16ba7c…810aa3`) falla a `Replay` amb `RulesRevision0Error`, que ho diu. El format del diari no canvia (CTO13).
- **Lab.** El `tracker` i la línia base d'atzar apliquen les mateixes dues regles (`startCycle`, `nearest`). La distància és la profunditat dins del cicle.
- **Món v2 (CTO20).**
  - `explore/testdata/graph/gen-v2.go` → `synthetic-v2.json`. Llavor 20261219, QID Q920000–Q969999, tres regions de 600 entitats amb 12 subclasses, enllaços entre regions, zona Z sense articles i les trampes del v1.
  - `anchors-synthetic-v2.json`: Q930001, Q940001 i Q950001, segons la regla del §4.5.
  - `lab/graph.Capacity` i `TestCapacityV2` comproven C-a–C-d sense executar mai el motor.
  - El CI comprova `gen-v2.go | cmp`.
  - **Ordre:** el commit `e2de35a` (generador, prova de capacitat i àncores) és anterior a la primera execució del motor sobre el v2, i està pujat a GitHub abans d'aquesta execució.
- **`xen-lab-graph`.** El v2 és el fixture per defecte. Nova opció `--purpose validacio|desenvolupament`: per defecte és «validació» només per a `synthetic-v2.json`. El propòsit surt al `results.json`, a l'informe i a la sortida.

## Què no fa

- No canvia pesos, llindars, la porta, els criteris T i R5, `gen.go` ni el fixture v1.
- No toca la CTO12 ni B3b, la xarxa ni `wd-sample-v1`.
- No migra diaris: no n'hi ha cap de real.
- No canvia `EngineVersion` (`explore/1`). La revisió és part de la taula de regles, i per tant del hash (BUILDER43).

## Decisions BUILDER43–BUILDER50

Les decideix Albert; fusionar la PR no n'aprova cap. *Nota:* la B3b aturada (sense PR) té candidates numerades també des de BUILDER43. Quan es reprengui, les renumeraré a continuació d'aquestes.

| ID | Decisió | Motiu |
|---|---|---|
| BUILDER43 | **Identitat de les regles.** Camp `Revision` dins de `Rules` (1), amb `Version` 1 i `EngineVersion` `explore/1` sense canvis. El hash de la revisió 0 es reconeix i dona `RulesRevision0Error` («rules hash ad16ba7c… is v1 revision 0 …»). Qualsevol altre hash desconegut dona l'error genèric d'abans | Doc 16 §5.3: «una versió que digui que és una revisió de la v1». Amb la revisió dins de la taula, el hash canvia sol i no cal tocar el format del diari (CTO13). El domini no admet variables de paquet (prova de determinisme), i per això l'error és un tipus i no un `var` |
| BUILDER44 | **Base de la novetat:** totes les àncores activades fins ara (no només l'activa) i totes les troballes, en ordre. Sense observació coneguda, una base no aporta classes | CTO19 diu «l'àncora (o àncores)». Una àncora anterior és part del que el Xen ja ha trobat |
| BUILDER45 | **Els nodes abandonats amb `torna` continuen morts entre cicles**, com al v1. Ni la CTO18 ni la CTO19 en parlen, i no ho he canviat | **Risc per al CTO:** ara que cada cicle torna a l'àncora, un node abandonat en un cicle no torna a ser candidat en cap altre. Al voltant de l'àncora la zona viva es redueix amb el temps. No ho he mesurat |
| BUILDER46 | **Proves d'`app` adaptades al comportament nou, sense canviar-ne el criteri.** `checkGate` reinicia el camí a cada cicle i comprova que el primer `pas` surt de l'àncora. El cicle de pressupost de `varied` fa servir pressupost 1 en lloc de 3: tornant a l'àncora, que ja es coneix, el cicle 3 ja no esgota 3 peticions. La manipulació de pressupost passa de 3→4 a 1→2 | Les proves feien el model antic (camí persistent). El que comproven (porta, pressupost i manipulació) no canvia |
| BUILDER47 | **Distància del Lab (canvi de la BUILDER34):** cada cicle és una sèrie que comença a l'àncora. La corba és la profunditat mitjana al pas k dins del cicle, sobre tots els cicles i execucions que hi arriben | Doc 16 §5.4. Amb el camí persistent, la profunditat encadenava cicles; ara cada cicle torna a 0 |
| BUILDER48 | **Recepta concreta del v2** (dins dels marges del §4):<br>· **Classes:** per regió, una classe de regió i 12 subclasses (hubs, com al v1), i 20 classes genèriques compartides.<br>· **Tipus de node en una regió:**<br>– *cap*: l'entitat 1, `{sub 1, regió}`, amb article;<br>– *gemma*: 2 per subclasse, `{sub k, regió}`, amb descripció i article;<br>– *tema*: 30 % de la resta, `{sub k, regió}`, sense article;<br>– *genèric*: amb una classe genèrica i article;<br>– *trampa*: 12 % de la resta (llista, desambiguació, sense etiqueta o hub artificial, per torns).<br>· **Arestes:** 3 arestes de la llista blanca a l'atzar per entitat, un 4 % cap a una altra regió, una de cada 50 cap a la zona Z, i propietats excloses i hubs vetats com al v1 | L'entitat 1 de cada regió és el tema principal de la regió. Sense això, la regla d'àncores podia triar un node genèric, sense cap relació amb la regió, i C-a no tindria sentit. La regla d'àncores no s'ha tocat |
| BUILDER49 | **Com es mesura la capacitat:**<br>· **Distància:** recorregut en amplada per les arestes de la llista blanca servides (sortints i índex d'entrants), només a través de nodes que passen la porta, fins a `PassosMax − 1` = 9.<br>· **C-a:** recompte voraç de conjunts de classes amb Jaccard ≤ 50 entre ells i amb l'àncora, a distància 2–9. És una cota inferior.<br>· **C-c:** sobre tots els nodes a 1–9 passos (sense l'àncora); la condició estàtica és descripció, article i `Rel ≥ RelacióMin`.<br>· **C-d:** sobre les entitats (sense els nodes de classe), les que la porta rebutja.<br>· **C-b:** `RandomRun` amb l'ADN Equilibrada, les llavors 501–530, 7 cicles i pressupost 60.<br>· **Regla d'àncores:** compta les arestes sortints de la llista blanca, P31 inclosa | Llegir el §4.4 tal com l'aplica el motor (porta, propietats i índex d'entrants). Comptar C-d sense les classes fa la condició més exigent |
| BUILDER50 | **Propòsit de cada execució:** «validació» per al v2 i «desenvolupament» per a la resta, automàticament pel nom del fitxer, o amb `--purpose`. Surt a cada taula de l'informe | Doc 16 §5.7: el v1 ja s'ha vist i queda «etiquetat desenvolupament» |

## Registre d'intents del món v2 (només proves de capacitat i atzar)

| # | Canvi | C-a | C-b (atzar, ‰) | C-c (‰) | C-d (‰) | Resultat |
|---|---|---|---|---|---|---|
| 1 | Paràmetres inicials, però amb el rang de QID mal calculat (la regió A a Q94…) | — | — | — | — | La prova d'àncores falla abans de mesurar res |
| 2 | Rang corregit (A Q93…, B Q94…, C Q95…, Z Q96…), cap altre canvi | 11 / 11 / 11 | 271 / 238 / 247 | 14 / 14 / 14 | 111 | **Passa.** No ha calgut ajustar la mida |

Després de l'intent 2, el món no s'ha tocat.

## Criteris d'acceptació (resultats virtuals · sintètics)

| # | Estat | Prova i resultat |
|---|---|---|
| K1 | passed / CI | `go vet ./...`, `GOOS=js GOARCH=wasm go vet ./cmd/web ./explore ./app` i `go test -race ./...` passen en local. `govulncheck` està blocat en local (no hi ha accés a `vuln.go.dev`) i corre al CI. Cap dependència nova |
| K2 | passed | `TestCycleStartsAtAnchor`: 210 cicles (3 àncores × 10 llavors × 7 cicles); tots comencen amb un `pas` des de l'àncora. 10 diaris amb el cicle 2 continuat des del final del cicle 1 són rebutjats per `Replay` |
| K3 | passed | `TestNoveltyBase`: es recalcula el `Nov` dels 1.447 `pas` registrats contra àncores i troballes. En 533 d'aquests, els nodes de pas haurien rebaixat la novetat amb la regla antiga |
| K4 | passed | `TestTrackerMatchesEngine`: el `tracker` coincideix amb el motor en 60 execucions i 3.240 moviments. Les 450 trajectòries de cada experiment (v2 i v1) passen `Replay` i `Verificar` (L3) |
| K5 | passed | `TestRulesRevision0Rejected`: amb el hash `ad16ba7c…`, `Replay` i `Parse` donen `RulesRevision0Error`. Un hash desconegut qualsevol dona l'error genèric |
| K6 | passed | `TestCapacityV2` (commit `e2de35a`, anterior a la primera execució del motor sobre el v2): C-a 11 conjunts a cada àncora; C-b l'atzar troba en 271, 238 i 247 ‰ dels cicles; C-c 24 de 1.652 nodes propers (14 ‰); C-d 207 de 1.860 entitats (111 ‰). El fitxer d'àncores coincideix amb la regla |
| K7 | passed | `TestPhases` (BUILDER40) continua en verd amb les regles noves: un món posterior que canvia o treu una entitat ja llegida s'atura amb `ErrPhaseChanged` |
| K8 | **T failed** · R5 passed | Vegeu la taula següent. No s'ha ajustat res |
| K9 | passed | `TestDeterministic` i `TestPurpose` (v1 i v2, CLI). Dues execucions completes del v2 donen el mateix `results.json`, byte a byte. `TestHostileLabel` i `TestReportInert` (L8) continuen en verd |

### K8 · T i R5 (virtual · sintètic · 30 llavors · 7 cicles · pressupost 60 · `RulesHash` `8f789a8b…`)

| Món | Propòsit | T: guanya les 3 (cal 25) | Troballes | Relació | Diversitat | R5 (cal 25) | Jaccard A–B / A–A / B–B |
|---|---|---|---|---|---|---|---|
| `synthetic-v2.json` (SHA-256 `6122627e…`) | validació | **19 · failed** | 23 (motor 316 ‰, atzar 216 ‰, 5 empats) | 27 | 29 | **30 · passed** | 0,087 / 0,565 / 0,511 |
| `synthetic-v1.json` (SHA-256 `0c25e76e…`) | desenvolupament | 3 · failed | 3 (428 ‰ i 428 ‰, 27 empats) | 30 | 27 | 30 · passed | 0,152 / 0,843 / 0,411 |

**Lectura, sense cap correcció:**

- Al v1, el resultat coincideix amb el que el CTO va mesurar en local amb les dues correccions (T 3, R5 30), i el sostre de 428 ‰ hi continua.
- Al v2 ja no hi ha sostre: el motor troba més que l'atzar en 23 llavors de 30, però en 11 llavors no guanya les tres mètriques alhora. Cada una d'aquestes 11 falla en una sola mètrica: 7 en troballes (5 empats i 2 derrotes; llavors 3, 8, 13, 16, 20, 25 i 29), 3 en relació (llavors 2, 15 i 24) i 1 en diversitat (llavor 19).
- Segons el doc 16 §7, **si només falla T, decideix Albert** (esperar, o començar amb el motor etiquetat «sense criteri demostrat contra l'atzar»). R5 passa, i per tant el primer dia real no queda blocat per R5.

## Riscos i coses obertes

- **BUILDER45:** els nodes morts persisteixen entre cicles i, amb la CTO18, la zona viva al voltant de l'àncora es redueix.
- **El v2 és sintètic i el va dissenyar el Builder.** Té marge mesurable (C-b), però no diu res de Wikidata. El pas següent previst és `wd-sample-v1` amb àncores reservades (CTO11).
- **C-a és una cota inferior voraç** (11 a cada àncora, amb un mínim de 10): marge petit. Si es volgués més marge, caldria una regeneració nova, i ja no seria neta perquè els resultats ja s'han vist.
- **B3b:** continua aturada a `claude/b3b-experiencia`, ja sense el binari `xen-run` (historial reescrit a petició d'Albert). Quan aquest encàrrec sigui a `main`, la reprendré a sobre de les regles noves, amb els mons dels bessons regenerats segons C-a–C-d i la F6 sobre el v2 (doc 16 §5.1).
