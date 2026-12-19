# 03 · Lab de graf (B3) · lliurament del Builder

19/12/2026 · Builder (Claude). Encàrrec: [docs/tech/13](../tech/13_encarrec_builder_04_lab_graf.md), aprovat per Albert (CTO-E04). **Totes les xifres són virtuals i sintètiques**: graf fet a mà `explore/testdata/graph/synthetic-v1.json` (QID ficticis), cicles virtuals i cap xarxa. Mostren capacitat tècnica (T) sobre un graf propi, no valor per a persones ni res sobre Wikidata.

## Què fa

- **`lab/graph/`**, capa de composició (com `cmd/`, segons el 06 §2):
  - `Spec` (ADN, `Seed`, mons per fase, calendari d'àncores, cicles i pressupost) i `Run(ctx, Spec) (Trajectory, Store, error)`. `Run` fa servir `app.Cicle` en memòria, amb el dia virtual igual al número de cicle.
  - **Fases:** `Spec.Worlds` canvia de fixture a partir d'un cicle i `Spec.Anchors` canvia d'àncora.
  - `Verify(t, store)`: reconstrueix el diari en un `Journal` en memòria i hi passa `app.Verificar` (B2).
  - **Línia base d'atzar** (`RandomRun`): no escriu cap `Trajectory`.
  - **Mètriques** (`Measure`) i experiments **T** i **R5** (`Experiments`).
  - **Informe** (`Report`, `html/template`).
  - Lectura estricta del **fitxer d'àncores** (`ParseAnchors`).
- **`cmd/xen-lab-graph`**: `--out` és obligatori. `--fixture`, `--anchors`, `--seeds` (30), `--cycles` (7) i `--budget` (60) tenen valor per defecte. Escriu `results.json` i `report.html` amb permisos 0600, en una carpeta 0700. Els errors surten com a codis.
- **`explore/testdata/graph/anchors-synthetic-v1.json`**: tres àncores sintètiques de regions diferents (Q901001, Q902001 i Q903001).
- **`arch_test.go`**:
  - `lab/graph` i `cmd/xen-lab-graph` han d'existir.
  - Res del que arriba des de `cmd/xen-lab-graph` dins del projecte pot importar `net` ni `net/…`.
  - `explore` continua sense importar res del projecte, i per tant tampoc `lab`.

## Què no fa

- No hi ha xarxa, ni `rules` v2, ni experiència (B3b), ni `.9x`, ni PWA.
- No toca `explore/`, `app/`, els adaptadors, `core/`, `discovery/`, el Lab antic (`lab/year.go`, `cmd/xen`), la marca ni el GTM.
- No canvia ni les regles v1 ni el fixture.
- **No es pot reprendre a mig experiment.** La revisió del CTO a la PR 27 diu que no cal: l'execució és determinista i triga uns 25 s, de manera que, si s'interromp, es torna a executar sencera.

## Decisions BUILDER33–BUILDER42

Les decideix Albert; fusionar la PR no n'aprova cap. **Revisió del CTO a la PR 27:** aprovades la BUILDER33–35, la 37–39, la 41 i la 42; la BUILDER36 s'aprova amb una condició (qualsevol canvi de regles s'ha de fer al motor i al `tracker`, i `TestTrackerMatchesEngine` ha de continuar en verd); la BUILDER40 s'aprova amb un canvi, ja incorporat.

| ID | Decisió | Motiu |
|---|---|---|
| BUILDER33 | **Criteri T.** Per a cada llavor, el motor i l'atzar fan 3 àncores × 7 cicles = 21 cicles. «Guanyar» una mètrica vol dir tenir un valor **estrictament més gran**, i un empat no és una victòria. Una llavor compta si el motor guanya les tres mètriques alhora. També es reporta el recompte per mètrica | Literal de l'encàrrec («guanya les tres mètriques»). Comptar els empats com a victòries faria passar el criteri sense criteri |
| BUILDER34 | **Definicions de les mètriques** (també a l'informe): **troballes** = ‰ de cicles en què el darrer moviment compleix la condició de troballa de les regles; **relació** = mitjana del `Rel` del motor (Jaccard de classes amb l'àncora) sobre tots els moviments; **diversitat** = mitjana del nombre de grups de relació diferents per cicle; **distància** = profunditat del camí (`len(path) − 1`) després de cada moviment o pas enrere, amb els 7 cicles encadenats. Si cap execució arriba a un pas, la corba hi posa `—` (−1 al JSON), no 0 | El camí persisteix entre cicles (motor v1), i per això la distància és la profunditat del camí i no la distància mínima al graf. **Límit:** la mitjana de cada pas només inclou les execucions que hi arriben |
| BUILDER35 | **Criteri R5.** Per a cada llavor: Aprofundir(`s`) contra Desviar-se(`s`), i els controls Aprofundir(`s`) contra Aprofundir(`s + 1000`) i Desviar-se(`s`) contra Desviar-se(`s + 1000`). El Jaccard es calcula sobre les entitats visitades (l'àncora i els nodes on s'arriba) després dels 7 cicles, i se'n fa la mitjana sobre les 3 àncores. Un parell passa si A–B < A–A i A–B < B–B, totes dues desigualtats estrictes. La corba és la mateixa mitjana després de k moviments | 02 §5.2 i encàrrec §4. La mitjana sobre les àncores fa servir les mateixes àncores que T |
| BUILDER36 | **El Lab replica la selecció del motor sense tocar el domini.** `lab/graph` té un `tracker` que, a partir del diari i de la taula exportada `RulesV1()`, reconstrueix els candidats, el grup i el `Rel` de cada moviment. A cada pas comprova que la seva puntuació és exactament el `Score` que va desar el motor, i que cada troballa compleix la condició; si no és així, falla | Les mètriques necessiten el grup i el `Rel`, que el diari no guarda per separat. Exportar-los des d'`explore` hauria canviat el domini. **Risc:** és lògica duplicada. Si el motor canvia, `TestTrackerMatchesEngine` (60 execucions, 3.386 moviments) i cada execució del Lab fallen de manera explícita |
| BUILDER37 | **Línia base d'atzar.** Fa servir els mateixos filtres que el motor (prefiltre, llista blanca d'arestes, porta de qualitat i candidats vius) i tria a l'atzar amb distribució uniforme entre els candidats, ordenats de forma estable. Té el mateix `StepsMax` per cicle i, quan no hi ha cap candidat, torna un pas enrere, fins a `BacksMax`. S'atura a l'àncora i en trobar una troballa. Té el mateix pressupost (`usades + CallMax ≤ pressupost`, BUILDER14), el mateix cost per lots i la BUILDER15 (una entitat coneguda no es torna a demanar). El camí persisteix entre cicles, com al motor. El generador és PCG(`Seed`, `0x6c6162`). No aplica `StepMin` ni cap puntuació | «Les mateixes arestes, porta, distància i pressupost» (encàrrec §2). El que la distingeix del motor és només l'elecció del pas |
| BUILDER38 | **Fitxer d'àncores** (`version` 1, `fixture`, `note` i entre 1 i 20 àncores amb `qid` i `note`). Es llegeix de manera estricta: camps desconeguts, dades al final del fitxer, QID invàlids o més de 64 KiB donen error. Les àncores sintètiques les he triat jo (una per regió: A, B i C). **Per a dades reals les ha de fixar el CTO abans de veure resultats** (CTO11) | Encàrrec §6. Que les àncores estiguin separades del fixture permet fixar-les abans de veure cap resultat |
| BUILDER39 | **Identitat de les execucions.** Tots els Xen del Lab tenen el mateix `XenID` fix (`…00b`). L'àncora es desa amb el text «àncora del Lab (sintètica)» i `By: "curator"`, a la `Seq` del primer esdeveniment del cicle on comença | El `results.json` no depèn de cap identificador aleatori (L2). Les trajectòries no surten del procés |
| BUILDER40 | **Fases:** un `World{From, Data}` s'aplica des del cicle `From` fins al següent. El primer `From` ha de ser 1 i els següents han de ser estrictament creixents. Les entitats ja conegudes no es tornen a llegir (BUILDER15). **Canvi demanat pel CTO:** quan comença un món posterior, si canvia o treu una entitat que el Xen ja ha llegit, `Run` i `RandomRun` s'aturen amb `ErrPhaseChanged`, en lloc de continuar en silenci amb les dades velles. Per tant, un món posterior només pot afegir nodes i arestes nous | Bessons de B3b. Amb la BUILDER15, el motor serviria les dades velles sense avisar. B3b ha de dissenyar els bessons amb nodes i arestes nous |
| BUILDER41 | **`xen-lab-graph`.** `results.json` és el `json.Marshal` d'estructures sense mapes, amb un ordre fix: és canònic. Conté el `RulesHash`, el SHA-256 del fixture, les àncores i els paràmetres. `report.html` no té JavaScript, ni enllaços, ni recursos externs. La seva CSP és `default-src 'none'; style-src 'unsafe-inline'`. Cada taula porta l'etiqueta «virtual · sintètic» i el `RulesHash`. La carpeta de sortida que se suggereix és `/lab-out/`, a `.gitignore` | L2, L8 i encàrrec §5 |
| BUILDER42 | **Execució de les proves.** `TestExperiments` executa T i R5 complets (30 llavors) i en registra els resultats, però no n'exigeix el `passed`. Sí que exigeix que totes les trajectòries del motor (450) passin L3 | Un criteri que falla és un resultat, no una prova trencada (CTO11). La suite ha de continuar en verd sense ajustar res |

## Criteris d'acceptació (resultats virtuals · sintètics)

| # | Estat | Prova i resultat |
|---|---|---|
| L1 | passed / CI | `go vet ./...`, `GOOS=js GOARCH=wasm go vet ./cmd/web ./explore ./app` i `go test -race ./...` passen en local. `govulncheck` corre al CI. Cap dependència fora de la biblioteca estàndard |
| L2 | passed | `TestDeterministic` (CLI): dues execucions donen el mateix `results.json` i el mateix `report.html`, byte a byte. `TestRandomWalk` comprova que la mateixa llavor dona el mateix recorregut aleatori |
| L3 | passed | Cada trajectòria del motor que produeix el Lab (450 a l'experiment complet) passa `explore.Replay` i `app.Verificar` amb el seu `Store` (`TestVerify`, `TestExperiments`) |
| L4 | passed | `TestRandomWalk`: les llavors 1 i 2 donen recorreguts diferents. En 2.520 cicles i 12.794 moviments (30 llavors, 4 àncores i pressupostos de 3, 10 i 60), cap pas va a un node que no passi la porta (hub, llista o desambiguació) i cap cicle supera el pressupost ni `StepsMax` |
| L5 | **failed** | **T:** el motor guanya les tres mètriques en **9 de 30** llavors, i en calen 25. Per mètrica: troballes 15/30, relació 30/30 i diversitat 22/30. No s'ha ajustat res |
| L6 | **failed** | **R5:** **19 de 30** parells, i en calen 25. Mitjanes: A–B 0,257, A–A 0,448 i B–B 0,277. També hi ha la corba de 70 passos. No s'ha ajustat res |
| L7 | passed | `TestPhases`: un `Spec` de dues fases canvia de món i d'àncora al cicle 3. El segon món és el primer més una cadena nova, Q906001–Q906008. El diari resultant passa `Replay` i `Verificar`. Si el segon món canvia l'etiqueta de l'àncora ja llegida o treu el primer món, el motor i l'atzar s'aturen amb `ErrPhaseChanged` (BUILDER40), comprovat també a la inversa |
| L8 | passed | `TestReportInert` (paquet) i `TestHostileLabel` (CLI, de punta a punta): una etiqueta del fixture amb `<script>alert(1)</script>` surt com a `&lt;script&gt;…` a l'informe. L'informe no conté `<script`, `<img`, `<a `, `<link`, `<iframe`, `http://`, `https://`, `src=`, `href=`, `javascript:`, `url(` ni `@import` |

### Lectura dels resultats (no és una correcció)

- **T.** El motor troba en els cicles 1 i 2 de cada àncora, i després acaba per `passos`. Com que el camí persisteix entre cicles, s'allunya de l'àncora i ja no compleix la condició de troballa. La taxa de troballes és de 285‰ (6 de 21 cicles) a totes les llavors. L'atzar fa entre 190‰ i 285‰. Per això hi ha molts empats, i un empat no compta com a victòria (BUILDER33). En relació, el motor guanya sempre (mitjana aproximada de 37,7 contra 18,3 a la llavor 1).
- **R5.** A–B és més petit que A–A en 28 de 30 parells, però només és més petit que B–B en 20 (mitjanes: 0,257, 0,448 i 0,277): Desviar-se divergeix gairebé tant amb ell mateix com amb Aprofundir. La corba mostra que A–B és mínim cap al pas 18 (0,055) i que puja quan els camins tornen a les mateixes regions.
- Tant el `tracker` com la verificació confirmen que el que es mesura és el motor real.
- **Diagnosi del CTO (revisió de la PR 27):** el problema és el camí que persisteix entre cicles (R5), la definició de novetat i la capacitat del fixture (T). Amb 4 subclasses per regió, el sostre és de 3 troballes per àncora en 7 cicles (428‰) per a qualsevol explorador, i per això T no pot passar amb aquest fixture. La correcció va en un encàrrec nou i es validarà amb aquest Lab sobre un món sintètic nou. El fixture v1 queda com a dades de desenvolupament. Un `passed` sobre el graf sintètic tampoc no demostraria res sobre Wikidata.

## Riscos i coses obertes

- **`adapter/fixture` exigeix `Synthetic: true`.** Segons el CTO, aquesta guarda no s'ha de relaxar. B4 hi afegirà una via separada per a la mostra real congelada (per exemple, `--sample`), amb una etiqueta pròpia a cada sortida i àncores reservades que fixa el CTO abans de l'execució.
- **Lògica duplicada al `tracker`** (BUILDER36), vigilada per proves que fallen de manera explícita.
- **BUILDER15 i fases** (BUILDER40): resolt amb una aturada explícita (`ErrPhaseChanged`).
- **Represa** del Lab: segons el CTO, no cal.
- **Temps:** l'experiment complet triga uns 25 s; amb `-race`, `lab/graph` triga uns quants minuts al CI (vegeu VERIFICATION.md).
