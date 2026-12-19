# 17 · Encàrrec 06 per al Builder · Relació saturada, diversitat per moviment i món v3

19/12/2026 · CTO (Claude) · Estat: **proposta**. Albert ha de decidir la CTO21, la CTO22 i la CTO23 i aprovar l'encàrrec. Va després de l'[encàrrec 05](16_encarrec_builder_05_correccio_lab.md) (PR 29) i **abans de B3b**.

Ve de la [revisió de la PR 29](https://github.com/qtorb/9xadn/pull/29#pullrequestreview-6423307619). Al món v2, R5 passa 30/30 i T falla 19/30, sense cap ajust. **No hi ha xarxa.** El llindar de 25/30 i la regla «guanya les tres mètriques» no canvien.

## 1. Diagnosi

Troballes per cicle sobre el v2, en 90 execucions (30 llavors × 3 àncores):

| Cicle | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|
| Motor | 12 | 25 | 7 | 30 | 43 | 38 | 45 |
| Atzar | 21 | 19 | 21 | 25 | 21 | 19 | 11 |

- **Al principi, el motor és cec.** La relació és el Jaccard de classes amb l'àncora. La novetat és 100 menys el Jaccard màxim amb la base. Mentre el node de la base més proper és l'àncora, **Rel + Nov = 100**: es compleix en 589 de 589 `pas` dels cicles 1 i 2. Amb `w_rel = w_nov` (ADN Equilibrada), els dos termes s'anul·len i el motor tria per pes de propietat. No té cap senyal cap a la franja de troballa (`Rel ≥ RelacióMin` i `Nov ≥ 50`). Als cicles 1 i 3 troba menys que l'atzar. Amb altres ADN, els dos termes es redueixen a un sol eix (més a prop o més lluny), que no pot apuntar a una franja del mig. El buit és del 02 §3.3 (CTO), no del Builder.
- **El llindar no n'és la causa.** El motor perd l'atzar en els mateixos cicles que importen més per a la persona: els primers.
- **Una segona trava, a la mètrica.** He provat la correcció del §2 en local sobre el v2, sense pujar res i amb un sostre fix de 34:
  - troballes: guanya 30 de 30 (509 ‰ contra 218 ‰);
  - relació: guanya 30 de 30;
  - diversitat: guanya només 9 de 30 (4,88 grups per cicle contra 4,99), i T queda en 9/30.

  La diversitat es compta per cicle. Un cicle que s'atura abans perquè ha trobat té menys moviments i, per tant, menys grups. La mètrica castiga trobar.
- **El v2 ja no és net.** L'he mirat per diagnosticar (CTO11), i a partir d'ara és de desenvolupament.

<a id="cto21"></a>
## 2. CTO21 · La relació compta fins a «prou relacionat»

| Opció | Pros | Contres |
|---|---|---|
| A · Relació saturada a la puntuació: `RelEf = min(100, 100·Rel / RelSat)`, amb `RelSat = 2·RelacióMin` (34 amb l'ADN Equilibrada). Més relació que «prou» no suma | Trenca la identitat Rel + Nov = 100 i dona al motor un senyal cap a la franja de troballa. En local: troballes 30/30. L'Especialització continua movent `w_rel` i `RelacióMin`. És un canvi d'una línia de fórmula | Concepte nou al desglossament (relació efectiva). Provat sobre el v2, que ja no és net |
| B · Mesurar la relació d'una altra manera (per exemple, superclasses P279) | Relació i novetat serien realment diferents | Calen peticions extra a Wikidata, i el pressupost no hi arriba (CTO9). Més feina |
| C · Una bonificació per «seria una troballa» | Directe | El motor perseguiria la condició, no el criteri. Difícil d'explicar a la persona |
| D · No fer res | Res | Als primers cicles, el motor no supera l'atzar |

**Recomanació: A.** El `Rel` cru continua servint per a la condició de troballa i per a les mètriques. Només canvia el pes que té a la puntuació.

<a id="cto22"></a>
## 3. CTO22 · Diversitat per moviment

Aquest és un **canvi de definició d'una mètrica de T**, no del llindar. Per això el decideix Albert, abans de mesurar sobre el v3.

| Opció | Pros | Contres |
|---|---|---|
| A · Mantenir-la per cicle (BUILDER34) | Res a canviar | Castiga el motor per trobar abans. T pot fallar per això encara que el motor trobi el doble |
| B · Grups diferents dividit pel nombre de moviments del cicle (‰), de mitjana | No depèn de la llargada del cicle. Mesura la varietat de camins, que és el que es volia | Un cicle d'un sol moviment hi té diversitat màxima: compta igualment, però és un límit conegut |
| C · Treure la diversitat de T | Simple | Un motor que només fes servir una aresta passaria T |

**Recomanació: B.** No l'he mesurada abans de proposar-la. Ha de ser el v3 qui digui si el motor guanya.

<a id="cto23"></a>
## 4. CTO23 · Món de validació v3

**Recomanació:** el mateix generador i la mateixa recepta de la CTO20 (BUILDER48), amb la llavor **20261220**, i àncores triades amb la mateixa regla. La prova de capacitat (C-a–C-d) ha d'estar en un commit anterior a la primera execució del motor.

El v2 passa a ser de desenvolupament. **Regla nova per al CTO:** cap diagnosi ni prova local sobre el món de validació, només sobre els de desenvolupament.

## 5. Abast

**Dins:**

1. La CTO21 al motor i al `tracker`. Regles v1 revisió 2, amb `RulesHash` nou. Un diari de la revisió 1 falla a `Replay` amb un error que ho diu.
2. La CTO22 a `lab/graph` i a l'informe.
3. La CTO23: `synthetic-v3.json`, `anchors-synthetic-v3.json`, `TestCapacityV3`, i el v3 per defecte a `xen-lab-graph`.
4. T i R5 sobre el v3 (validació) i sobre el v2 i el v1 (desenvolupament).

**Fora:** pesos, llindars, porta, `RelacióMin`, el llindar de 25/30 i la regla «guanya les tres», la CTO12 i B3b, la xarxa i `wd-sample-v1`. **Si un criteri falla, no s'ajusta res.**

## 6. Criteris d'acceptació

| # | Criteri |
|---|---|
| M1 | `go vet ./...`, `go test -race ./...` i `govulncheck ./...` passen. Cap dependència nova |
| M2 | Prova: dos candidats amb `Rel` 40 i 100 i la mateixa novetat tenen la mateixa contribució de relació (sostre). Amb `Rel` < `RelSat`, la contribució és proporcional |
| M3 | El desglossament de cada `pas` permet reconstruir la relació efectiva, i `Replay`/`Verificar` el comproven |
| M4 | `TestTrackerMatchesEngine` en verd, i totes les trajectòries del Lab passen L3 |
| M5 | Un diari de la revisió 1 falla a `Replay` amb un error explícit |
| M6 | `TestCapacityV3` (C-a–C-d) en un commit anterior a la primera execució del motor sobre el v3 |
| M7 | T i R5 sobre el v3, amb taules completes i `passed` o `failed`. Taula de troballes per cicle (1–7), motor contra atzar |
| M8 | Determinisme (L2) i informe inert (L8) |

## 7. Calendari i dies reals

- Albert no vol començar els dies reals amb un motor que no superi l'atzar. **Recomanació del CTO: no començar fins que T passi sobre el v3.** A la PR 29, el motor perd contra l'atzar precisament el primer dia, i començar així no tindria cap motiu clar.
- La feina és petita: una fórmula, una mètrica i una llavor nova (mig dia). Previsió: **el primer dia real al dia 6**, si aquest encàrrec és a `main` abans d'acabar el dia 4 i T passa sobre el v3. Si no passa, el CTO torna a Albert amb la diagnosi abans de tocar res, i el dia real es mou.
- R5 ha de continuar passant. Si falla, s'atura igual que a l'encàrrec 05.

## 8. Lliurament

- Una PR contra `main` des d'una branca nova creada a partir de `main` (amb la PR 29 fusionada), amb decisions des de BUILDER51 (les candidates de B3b passen a continuació).
- VERIFICATION.md amb els resultats sobre el v3, el v2 i el v1.
- Sense distribució pública.
