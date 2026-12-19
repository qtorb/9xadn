# 08 · Diversitat no inferior i món v4 · lliurament del Builder

19/12/2026 · Builder (Claude). Encàrrec 07: [docs/tech/18](../tech/18_encarrec_builder_07_no_inferioritat.md) (CTO24 i CTO25), a la PR 33, aprovat per Albert. **Totes les xifres són virtuals i sintètiques:** grafs generats amb QID ficticis, cicles virtuals i cap xarxa. No diuen res de Wikidata ni del valor per a persones.

## Què fa

- **CTO24 · A T, la diversitat ha de ser no inferior.**
  - Una llavor compleix si el motor **guanya** les troballes i la relació (estrictament) i la seva diversitat **no és inferior** a la de l'atzar en més d'1 grup: `diversitat_motor ≥ diversitat_atzar − 1000` (×1000, la mateixa definició D).
  - Cal que compleixin ≥ 25 de 30 llavors, com fins ara.
  - La regla anterior («guanya les tres») continua al `results.json` (`WinsAll`, `TRow.All`) i a l'informe, com a columna informativa.
  - La regla és a la taula de T de l'informe.
  - El `RulesHash` no canvia: és un canvi del Lab, no del motor (N3).
- **CTO25 · Món v4.**
  - `gen-v2.go -v4`: la mateixa recepta (BUILDER48 i BUILDER57), amb la llavor **20261223**.
  - Les àncores, triades amb la mateixa regla, són Q930001, Q940001 i Q950001.
  - `TestCapacityV4` i el pas `cmp` del CI.
  - El v4 és el fixture per defecte i el de validació. El v3 passa a ser de desenvolupament.
  - **Ordre:** primer el criteri (commit `279ce71`) i després el món. El commit `500d142` (món, àncores i capacitat) es va pujar abans de la primera execució del motor sobre el v4.

## Decisió d'Albert sobre la llavor

El doc 18 proposava la llavor 20261221, però és la mateixa que fan servir els mons dels bessons de B3b (`twins-v2`, PR 35). Com que el mode bessons consumeix l'atzar igual que el mode normal, un v4 amb aquesta llavor coincidiria amb `twins-v2` a les regions B i C. Ho vaig comprovar en un directori temporal, sense executar-hi el motor, i després el vaig esborrar: el 100 % de les classes i un 85 % dels nodes eren idèntics. A més, la prova dels bessons ja ha fet passar el motor per la regió B, des de Q940001. **Albert va triar la llavor 20261223**, que no s'havia fet servir mai (la 20261222 la reserva l'encàrrec 08 per a `twins-v3`).

## Què no fa

No canvia les regles del motor (pesos, llindars, porta, `RelSat`), el llindar de 25/30 ni la definició D de diversitat. Tampoc toca B3b, la xarxa ni `wd-sample-v1`.

## Criteris N1–N6 · virtual · sintètic

| # | Estat | Resultat |
|---|---|---|
| N1 | passed (govulncheck al CI) | `go vet` i `go test -race ./...`. Cap dependència nova |
| N2 | passed | `TestTNonInferiority`: a −1000 compleix i a −1001 no. Un empat a troballes o a relació no compleix |
| N3 | passed | El `RulesHash` continua sent `72146f94…2cce`: l'encàrrec no toca `explore` |
| N4 | passed | `TestCapacityV4`, al primer intent: C-a 11 conjunts per àncora; C-b 166, 233 i 233 ‰; C-c 14 ‰; C-d 111 ‰ |
| N5 | **passed** | T sobre el v4: **30 de 30**. R5: **30 de 30** |
| N6 | passed | L2: dues execucions del v4 donen el mateix `results.json` i `report.html`. L8: l'informe continua inert |

**T sobre el v4 (validació), per mètrica:**
- Troballes: guanya en 30 llavors (512 ‰ contra 238 ‰ de mitjana).
- Relació: guanya en 30.
- Diversitat no inferior: 30 (7,00 contra 6,97 grups de mitjana; guanya en 3).
- Informatiu, amb la regla anterior: 3 de 30.

**Troballes per cicle (motor / atzar, sobre 90 execucions):** 55/24, 51/14, 65/26, 50/16, 54/27, 27/26 i 21/17.

**R5 sobre el v4:** les mitjanes de Jaccard són A–B 0,164, A–A 0,597 i B–B 0,428.

**Desenvolupament** (amb la regla nova; la regla anterior, entre parèntesis):
- v3: T 29 de 30 (0) i R5 30 de 30.
- v2: T 30 de 30 (2) i R5 30 de 30.
- v1: T 3 de 30 (1) i R5 30 de 30. El v1 ja fallava a les troballes (3 de 30) i no se'n diu res de nou.

## Decisions BUILDER74–BUILDER76

Les decideix Albert; fusionar la PR no n'aprova cap. Les de l'encàrrec 08 continuaran a partir de BUILDER77, perquè tots dos encàrrecs deien «des de BUILDER74».

| ID | Decisió | Motiu |
|---|---|---|
| BUILDER74 | Una sola funció (`judge`) aplica la regla de T a cada llavor. A `results.json`: `Count` (llavors que compleixen), `DivNotInferior` (llavors amb diversitat no inferior) i, com a informació, `WinsAll` i `TRow.All` amb la regla anterior. `Passed = Count ≥ Need` | Prova N2 directa sobre la regla. La columna antiga conserva el seu nom, perquè es pugui comparar amb els resultats anteriors |
| BUILDER75 | `gen-v2.go -v4`, que exclou `-v3`. El propòsit «validació» s'assigna automàticament només a `synthetic-v4.json` | Mateix generador i mateixa recepta (CTO25), com el v3 a la BUILDER57 |
| BUILDER76 | `TestPurpose` comprova que el v4 és de validació i que el v3, el v2 i el v1 són de desenvolupament, i fa el determinisme sobre el v4 | N6 i CTO25 |

## Riscos

- **El criteri nou l'ha proposat el CTO sense mirar el v4,** i el v4 s'ha generat després de fixar-lo. Amb el criteri nou, T passa a tots els mons de desenvolupament excepte al v1, que falla per les troballes.
- **El marge d'1 grup accepta un motor una mica menys variat que l'atzar.** Al v4, el motor queda per sobre de l'atzar de mitjana.
- **Els mons els ha dissenyat el Builder.** No diuen res de Wikidata. El pas següent previst és `wd-sample-v1` (B4).
