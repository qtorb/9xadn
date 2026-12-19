# 16 · Encàrrec 05 per al Builder · On comença el cicle, novetat i món de validació

19/12/2026 · CTO (Claude) · Estat: **aprovat per Albert el 19/12/2026** (CTO18, CTO19 i CTO20: «CTO18, CTO19 i CTO20 aprovades tal com estan a la PR 28.»; calendari: «Accepto que el primer dia real passi al dia 6 (7 dies reals del 6 al 13) si la correcció no és a main abans d'acabar el dia 3.»). **Va abans de B3b**: les proves bessones de B3b fan servir aquest Lab i aquesta regla d'inici de cicle.

Prové de la [revisió de la PR 27](https://github.com/qtorb/9xadn/pull/27#pullrequestreview-6422905226) (Lab de graf, encàrrec 04). Al Lab, T va fallar (9/30) i R5 també (19/30), tots dos sense cap ajust. **No hi ha xarxa.** La PR 27 ja és a `main` (19/12). S'ha de fer **abans de B3b** ([encàrrec 03](10_encarrec_builder_03.md)).

## 1. Diagnosi (resum)

He fet dos experiments locals sobre la branca de la PR 27, que no he pujat:

| Variant | T (cal 25 de 30) | Troballes: motor guanya / empat | R5 (cal 25 de 30) |
|---|---|---|---|
| Motor v1 (PR 27) | 9 | 15 / 12 | 19 |
| Cada cicle comença a l'àncora | 7 | 8 / 10 | **30** |
| Igual i, a més, novetat contra l'àncora i les troballes | 3 | 3 / **27** | **30** |

- **El camí no torna mai a l'àncora.** El cicle 3 continua des d'on va acabar el 2. Per això el motor s'allunya, i un desempat diferent al cicle 1 fa que Desviar-se divergeixi d'ell mateix tant com d'Aprofundir. El doc 02 no deia on comença un cicle: aquest buit és del CTO.
- **La novetat es gasta en nodes de pas.** Es mesura contra tots els nodes visitats, a nivell de classe. Travessar un node sense quedar-s'hi ja fa que tots els seus germans deixin de ser nous. Si cada cicle torna a l'àncora i la novetat no canvia, el motor troba menys que l'atzar (142‰ contra 190‰ a la llavor 1).
- **El fixture v1 té un sostre.** Té 4 subclasses per regió i, per tant, 3 troballes possibles per àncora en 7 cicles (428‰), per a qualsevol explorador. Amb les dues correccions, el motor arriba al sostre a les 30 llavors i l'atzar a 27: tot són empats, i T no pot passar. `gen.go` el va dissenyar per a proves unitàries, no per mesurar capacitat.
- **La CTO12 ho empitjoraria.** L'obertura puja amb la sequera i empeny més lluny de l'àncora, i afegeix una altra font de diferència entre execucions. B3b ha de començar quan hi hagi aquesta correcció.

<a id="cto18"></a>
## 2. CTO18 · On comença cada cicle

| Opció | Pros | Contres |
|---|---|---|
| A · On va acabar l'anterior (motor v1) | Sense canvis | S'allunya de l'àncora i amplifica qualsevol desempat. R5 falla (19/30) |
| B · Sempre a l'àncora activa | R5 30/30 al Lab. Cada cicle és una sortida nova des de la curiositat de la persona. El diari ja guarda l'àncora | La profunditat màxima de cada cicle és `PassosMax` |
| C · A la darrera troballa | Una certa continuïtat | Torna a encadenar cicles. Sense cap prova |

**Aprovada per Albert (19/12/2026): B.** El motor i la línia base d'atzar fan servir la mateixa regla.

<a id="cto19"></a>
## 3. CTO19 · Contra què es mesura la novetat

| Opció | Pros | Contres |
|---|---|---|
| A · Tots els nodes visitats (v1) | Sense canvis | Els nodes de pas gasten la novetat. Amb la CTO18, el motor troba menys que l'atzar |
| B · L'àncora (o àncores) i les troballes | «Nou» vol dir nou respecte del que el Xen ja ha trobat, no respecte del que ha travessat. Amb la CTO18, el motor arriba al sostre de troballes en totes les llavors | Pot tornar a passar pels mateixos nodes de pas (és normal si sempre surt de l'àncora) |
| C · Finestra dels darrers N visitats | Flexible | Un paràmetre nou per calibrar, sense dades netes per fer-ho (CTO11) |

**Aprovada per Albert (19/12/2026): B.** Un node ja visitat continua tenint novetat 0, com ara.

**Avís (CTO11).** La B és una correcció de principi, però l'he provat al fixture v1, que per tant ja no és net. Per això la validació es fa en un món nou (CTO20), i els pesos i llindars no es toquen.

<a id="cto20"></a>
## 4. CTO20 · Món de validació

| Opció | Pros | Contres |
|---|---|---|
| A · Només el fixture v1 | Res de nou | T no pot passar mai, per construcció. A més, ja n'hem vist els resultats |
| B · Món sintètic v2 generat amb una recepta fixada en aquest document abans de veure'n cap resultat. El v1 queda com a dades de desenvolupament | Mateix Lab i mateixos criteris sobre dades que ningú ha vist. La capacitat es comprova sense executar el motor | Un generador nou, que cal ajustar fins que compleixi la recepta (mig dia o un dia) |
| C · Anar directament a `wd-sample-v1` (B4) | Dades reals | Depèn de B4 i de la xarxa. Si falla, no sabríem si és el motor o la mostra |

**Aprovada per Albert (19/12/2026): B.** Després, `wd-sample-v1` amb àncores reservades, com ja preveia la CTO11.

**Recepta del món v2 (fixada ara; no es canvia en veure resultats):**

1. Un generador nou al costat de `gen.go` (que no es toca), que escriu `synthetic-v2.json`. Ha de ser determinista, amb la llavor `20261219`, i fer servir QID fictius d'un rang que no se solapi amb el v1.
2. Els mateixos tipus de nodes trampa que el v1, perquè la porta es posi a prova igual: hubs, llistes, desambiguacions, nodes sense article, nodes sense etiqueta i una zona sense articles.
3. Tres regions. Cada regió té almenys **12 subclasses específiques**, i hi ha enllaços entre regions.
4. **Requisits de capacitat.** Una prova del generador els comprova sense executar el motor:
   - **C-a.** Cada àncora té almenys **10 conjunts de classes diferents** a distància 2 o més i a menys de `PassosMax` passos. Han de tenir descripció, article i `Rel ≥ RelacióMin` (ADN Equilibrada), i un Jaccard de classes ≤ 50 entre ells i amb l'àncora. Són més troballes possibles que els 7 cicles.
   - **C-b · Marge per sobre de l'atzar.** La línia base d'atzar del Lab (BUILDER37, amb la CTO18), executada sola amb les llavors **501–530** (no les 1–30 de T), troba com a **màxim en el 40 % dels cicles** sobre cada àncora. Si l'atzar ja troba gairebé sempre, motor i atzar empaten a dalt i T no mesura res.
   - **C-c · Rarera.** Entre els nodes a menys de `PassosMax` passos d'una àncora, els que compleixen la condició estàtica de C-a són **com a màxim el 10 %**.
   - **C-d.** Almenys el 10 % dels nodes són trampes de la porta.

   Amb C-a, un explorador amb criteri pot trobar en tots 7 cicles (1000‰). Amb C-b, l'atzar no passa de 400‰. Hi ha marge perquè T distingeixi el criteri de la sort, i aquest marge **no** depèn del motor.
5. **Àncores.** En cada regió, el node de QID més baix que té descripció, article i com a mínim 3 arestes de la llista blanca. Es desen a `anchors-synthetic-v2.json`.
6. **Mida i ajust.** La mida (nodes per regió, subclasses, densitat d'arestes i proporció de nodes que compleixen) és lliure mentre es compleixin C-a, C-b, C-c i C-d. Es pot ajustar el generador fins que les compleixi, mirant **només** aquestes proves i l'atzar amb les llavors 501–530. **Mai el motor.** El registre d'intents va a la PR.
7. **Ordre.** El generador, la prova de capacitat i el fitxer d'àncores entren en un commit **anterior** a la primera execució del motor sobre el v2. Després, el món ja no es toca. Si les quatre condicions no es poden complir alhora, s'atura i es consulta el CTO.

## 5. Abast de l'encàrrec

**Dins:**

1. **CTO18.** En obrir un cicle, el camí es redueix a l'àncora activa. `Replay` ho aplica igual, i un primer `pas` d'un cicle que no surti de l'àncora és invàlid.
2. **CTO19.** La novetat es calcula contra les àncores i les troballes. Un node visitat continua tenint novetat 0.
3. Les regles canvien d'identitat (`RulesHash` nou, amb una versió que digui que és una revisió de la v1). Un diari escrit amb el hash anterior falla a `Replay` de manera explícita. No cal migrar res, perquè encara no hi ha cap diari real (CTO13: el format no canvia, només el comportament).
4. **Lab.** El `tracker` i la línia base d'atzar apliquen la CTO18 i la CTO19 (BUILDER36 i BUILDER37). La distància passa a ser la profunditat dins del cicle (BUILDER34).
5. **BUILDER40 (canvi).** Ja és a `main` (commit 7116ad9, `ErrPhaseChanged`). Només cal que continuï en verd amb les regles noves.
6. **CTO20.** El món v2 i les seves àncores segons la recepta del §4, i el v2 passa a ser el fixture per defecte de `cmd/xen-lab-graph`.
7. Resultats de T i R5 sobre el v2. Es tornen a executar també sobre el v1, etiquetats «desenvolupament».

**Fora:** canviar pesos, llindars o la porta, els criteris T i R5 (llavors 1–30, 7 cicles, ≥ 25 de 30, empat ≠ victòria), la CTO12 i B3b, la xarxa, `wd-sample-v1`, i `gen.go` i el fixture v1.

**Si un criteri falla, no s'ajusta res**, com a l'encàrrec 04. El resultat queda escrit com a `failed` i decideix el CTO.

### 5.1 Què passa amb la B3b que ja està començada

El Builder té la B3b aturada a la branca `claude/b3b-experiencia`. És feina en curs, sense PR, i la F3 hi falla a petita escala.

- **No es toca fins que aquest encàrrec sigui a `main`.** Després, la branca s'actualitza a sobre: les `rules` v2 i la v2-control parteixen de les regles noves (CTO18 i CTO19), no de la v1.
- **La F3 no es diagnostica ara.** La prova bessona compara dos Xen a la fase 2. Amb el camí persistent, cada bessó comença la fase 2 on va acabar la fase 1, és a dir, en un subarbre diferent. La divergència queda dominada per on és cada un, no per l'experiència, i el control també divergeix. És el mateix problema que R5. Per això la F3 es torna a mesurar després de la CTO18, i no s'hi ajusta cap constant (encàrrec 03).
- **Els mons dels bessons** (`twins-v1` i la variant erma) ja tenen resultats vistos. Es regeneren amb la mateixa disciplina que el v2: condicions C-a–C-d, llavor fixada, i en un commit anterior a la primera execució del motor.
- **La F6** (T i R5 amb `rules` v2) es mesura sobre el món v2, no sobre el v1, on T no pot passar.
- La branca té el binari `xen-run` desat al repositori. No ha d'entrar a cap PR.

## 6. Criteris d'acceptació

| # | Criteri |
|---|---|
| K1 | `go vet ./...`, `go test -race ./...` i `govulncheck ./...` passen. Cap dependència nova |
| K2 | Prova: el primer `pas` de cada cicle surt de l'àncora, i `Replay` rebutja un diari que no ho compleix |
| K3 | Prova: la novetat d'un node no visitat no canvia pels nodes de pas, sinó només per les àncores i les troballes |
| K4 | `TestTrackerMatchesEngine` en verd amb les regles noves, i les 450 trajectòries del Lab passen L3 |
| K5 | Un diari amb el `RulesHash` anterior falla a `Replay` amb un error que ho diu |
| K6 | Prova de capacitat del v2 (C-a, C-b, C-c i C-d) en verd, en un commit anterior a la primera execució del motor sobre el v2 |
| K7 | Prova: un `Spec` de dues fases on el segon món canvia una entitat ja llegida falla amb un error explícit |
| K8 | T i R5 sobre el v2, amb les taules completes, `passed` o `failed`. També v1 (desenvolupament). Tot etiquetat «virtual · sintètic» |
| K9 | El determinisme (L2) i l'informe inert (L8) es mantenen |

## 7. Calendari

S'intercala entre B3 (fet, PR 27) i B3b. Els dos canvis al motor són petits, però el generador del v2 s'ha d'ajustar fins que compleixi la recepta: entre un dia i un dia i mig de feina que no hi era.

- **Regla acceptada per Albert: el dia 5 es mou al dia 6**, i els 7 dies reals passen a ser del 6 al 13. Motiu: la cadena fins al primer dia real (B3b, B4, B5 i la congelació del diari de la CTO13) ja anava justa, i ara hi entra aquest encàrrec al davant. Si el Builder el té a `main` abans d'acabar el dia 3, el dia 5 es manté.
- **Si R5 falla sobre el v2:** el primer dia real no comença. Sense R5 no es pot dir que la predisposició importi, i això és el cor de l'E3. Torna al CTO.
- **Si només falla T:** decideix Albert entre esperar o començar igualment, amb el motor etiquetat «sense criteri demostrat contra l'atzar».

La CTO13 (congelar el diari abans del primer dia real) no canvia: aquest encàrrec no toca el format.

## 8. Lliurament

- Una PR contra `main` des d'una branca nova creada a partir de `main`, amb decisions numerades des de BUILDER43.
- VERIFICATION.md amb els resultats sobre el v2 i el v1.
- Sense distribució pública.
