# 18 · Encàrrec 07 per al Builder · Diversitat no inferior i món v4

19/12/2026 · CTO (Claude) · Estat: **proposta**. Albert ha de decidir la CTO24 i la CTO25 i aprovar l'encàrrec. Va després de l'[encàrrec 06](17_encarrec_builder_06_relacio_saturada.md) (PR 31) i **abans de B3b**.

Prové de la [revisió de la PR 31](https://github.com/qtorb/9xadn/pull/31#pullrequestreview-6423459320). Al v3, T falla 0/30 i R5 passa 30/30. **No hi ha xarxa.** El llindar de 25/30 no canvia.

## 1. Diagnosi: és el criteri, no el motor

| Mètrica (v3) | Motor guanya | Lectura |
|---|---|---|
| Troballes | 29 de 30 (437 ‰ contra 255 ‰; cicle 1: 71 contra 21 de 90) | La CTO21 funciona |
| Relació | 30 de 30 | — |
| Diversitat, amb els mateixos passos | 0 de 30 (6,83 contra 6,98 grups; 17 empats i 13 derrotes) | Bloca T |

- La línia base d'atzar tria cada aresta **a l'atzar uniforme** entre les disponibles. Per construcció, és gairebé el màxim de varietat de tipus de camí que es pot fer. Que un motor amb criteri la **superi** en varietat vol dir demanar-li que sigui més aleatori que l'atzar. No és el que vol dir «tenir criteri».
- El motor queda a un 2 % de l'atzar: la penalització per repetició fa la seva feina.
- Per a què serveix la diversitat a T: per detectar un motor **degenerat**, que només fa servir un o dos tipus de camí. Per a això, cal **no-inferioritat**, no victòria.
- El buit és del criteri que vaig escriure (02 §5.2 i encàrrec 04). No s'ha fet cap prova sobre el v3 per escriure aquesta proposta.

<a id="cto24"></a>
## 2. CTO24 · A T, la diversitat ha de ser no inferior

| Opció | Pros | Contres |
|---|---|---|
| A · Mantenir «guanya» | Res a canviar | Demana que el motor sigui més variat que l'atzar uniforme. T no passarà mai amb un motor que tingui criteri |
| B · **No inferior, amb un marge absolut d'1 grup.** En una llavor, el motor compleix si `diversitat_motor ≥ diversitat_atzar − 1 grup` (mateixa definició D, en ×1000: −1000) | Detecta un motor degenerat. Marge fàcil d'explicar: «perdre com a molt un tipus de camí» | Un motor lleugerament menys variat que l'atzar passa |
| C · No inferior, amb un marge relatiu (p. ex. 10 %) | Escala amb el món | El marge depèn del valor de l'atzar, i és més difícil de justificar sense mirar dades |
| D · Treure la diversitat de T | Simple | Un motor que només fes servir una aresta passaria T |

**Recomanació: B.** Una llavor compta a T si el motor **guanya** les troballes i la relació (estrictament, com ara) i **no és inferior** en diversitat. Cal que passin ≥ 25 de 30 llavors, com ara.

**Per què 1 grup, sense mirar el v3:**
- **És la unitat mínima.** La diversitat compta tipus de relació sencers dins dels mateixos *k* passos. Una diferència de menys d'un grup és, com a molt, una aresta diferent en tota la setmana: no és un canvi de comportament.
- **Encara detecta un motor degenerat.** Un motor que es queda amb un o dos tipus de camí perd per diversos grups contra un atzar que, amb les ~50 passes de la setmana, en veu molts més. Un marge d'1 grup l'atura igualment.
- **És fix i absolut.** No depèn del valor de l'atzar en cap món, i per tant no s'ha pogut ajustar a cap resultat.

<a id="cto25"></a>
## 3. CTO25 · Món de validació v4

**Recomanació:** el mateix generador i la mateixa recepta de la CTO20 (BUILDER48 i BUILDER57), amb la llavor **20261221** i les àncores triades amb la mateixa regla. La capacitat (C-a–C-d) s'ha de comprovar en un commit anterior a la primera execució del motor. El v3 passa a ser de desenvolupament. Com sempre, el CTO no fa cap prova sobre el món de validació.

**Ordre que demana Albert: primer el criteri, després el món.** La CTO24 s'ha de fixar abans de generar el v4. El v4 només es genera si el Builder ha rebut la CTO24 ja aprovada.

## 4. A9

Albert ha decidit que l'A9 (`TestPredisposition`) sigui informativa: registra el resultat, però no exigeix el 25/30. Això canvia un criteri de l'encàrrec 01, i per això consta com a decisió seva al registre. S'aplica a la PR 31, perquè el CI quedi verd. La predisposició (E3) la mesura R5.

## 5. Abast

**Dins:**

1. **CTO24** a `lab/graph` (criteri de T), a `results.json` i a l'informe. La regla s'escriu a la taula de T: «troballes i relació: guanya; diversitat: no inferior, marge 1 grup». També es reporta, per a cada llavor, el resultat de la regla antiga («guanya les tres»), com a informació.
2. **CTO25:** `synthetic-v4.json`, `anchors-synthetic-v4.json` i `TestCapacityV4`. El v4 és per defecte i és el de validació.
3. T i R5 sobre el v4 (validació) i sobre el v3, el v2 i el v1 (desenvolupament). Taula de troballes per cicle.

**Fora:** les regles del motor (pesos, llindars, porta, `RelSat`), el llindar de 25/30, la definició D de diversitat, B3b, la xarxa i `wd-sample-v1`. **Si un criteri falla, no s'ajusta res.**

## 6. Criteris d'acceptació

| # | Criteri |
|---|---|
| N1 | `go vet ./...`, `go test -race ./...` i `govulncheck ./...` passen. Cap dependència nova |
| N2 | Prova: una llavor amb diversitat motor = atzar − 1000 compleix; amb atzar − 1001, no. Troballes i relació continuen exigint victòria estricta |
| N3 | El `RulesHash` no canvia: és un canvi de criteri del Lab, no del motor |
| N4 | `TestCapacityV4` (C-a–C-d) en un commit anterior a la primera execució del motor sobre el v4 |
| N5 | T i R5 sobre el v4, amb les taules completes i `passed` o `failed`, i també la columna informativa de la regla antiga |
| N6 | Determinisme (L2) i informe inert (L8) |

## 7. Calendari

- La feina és petita: canviar una comparació, una llavor nova i la generació. Unes hores.
- **Previsió del CTO: el primer dia real al dia 6** (7 dies reals del 6 al 13), si T passa sobre el v4. Al davant hi ha encara B3b, B4 (mostra real i xarxa), B5 (runner al VPS) i la congelació del diari (CTO13).
- **Si T falla sobre el v4:** el CTO torna a Albert amb la diagnosi abans de tocar res, i el dia real es mou.
- Si R5 falla, s'atura igual que fins ara.

## 8. Lliurament

- Una PR contra `main` des d'una branca nova creada a partir de `main` (amb la PR 31 fusionada), amb decisions des de BUILDER58.
- VERIFICATION.md amb els resultats.
- Sense distribució pública.
