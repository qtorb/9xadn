# 13 · Encàrrec 04 per al Builder · Lab de graf (B3)

19/12/2026 · CTO (Claude) · Estat: **proposat**. Albert va demanar que es preparés («B3: sí, prepara l'encàrrec del Lab amb graf»). L'encàrrec s'ha d'aprovar abans de passar-lo al Builder. És l'increment B3 de l'[sprint](04_sprint_autonomia_7_dies.md) (dia 3) i el necessita l'[encàrrec 03](10_encarrec_builder_03.md) (B3b, dia 4).

**No hi ha xarxa.** Només depèn de B1 i B2, que ja són a `main`.

Disseny de referència: [02 §5](02_motor_exploracio.md#5-proves-amb-el-xen-lab) (proves), [09 §5](09_evolucio_propia.md#5-prova-al-xen-lab-bessons) (bessons, que faran servir aquest Lab) i [CTO11](03_decisions_proposades.md#cto11) (no calibrar sobre el mateix graf amb què es valida).

## Objectiu

Un Lab que faci córrer el motor real sobre un graf fixture durant molts cicles virtuals, amb moltes llavors i ADN diferents, i que en mesuri la **capacitat**: si té criteri (motor contra atzar) i si la predisposició importa (divergència, E3). Ha de ser determinista, ha de poder reprendre i el seu informe ha de ser inert. Les xifres són **virtuals i sintètiques**, i només mostren capacitat tècnica (T), no valor per a persones.

## Abast

**Dins:**

1. **`lab/graph/`** (capa de composició, com `cmd/` segons el 06 §2: pot importar `app`, `explore` i els adaptadors).
   - `Spec`: fixture (o un fixture per fase), ADN, `Seed`, calendari d'àncores (cicle → QID), nombre de cicles i pressupost per cicle.
   - `Run(ctx, Spec) (Trajectory, Store, error)`: fa servir `app.Cicle` en memòria (BUILDER27) amb el dia virtual = número de cicle. Un `Spec` igual dona el mateix resultat, byte a byte.
   - Suport de **fases** (canvi de món i d'àncora en un cicle donat). És el que necessiten els bessons de B3b. A B3 només cal que existeixi i tingui una prova.
2. **Línia base d'atzar** a `lab/graph`, no a `explore`: un passeig aleatori uniforme per les mateixes arestes de la llista blanca, amb la mateixa porta de qualitat, la mateixa distància màxima, el mateix pressupost de peticions i PCG amb `Seed`. Ha de produir esdeveniments comparables (camí i troballa si es compleix la condició de troballa de la `rules`), però **no** escriu cap diari de `Trajectory`, perquè no és el motor.
3. **Mètriques** (02 §5.2), definides al codi i a l'informe:
   - percentatge de nodes finals que compleixen la condició de troballa;
   - relació mitjana amb l'àncora (Jaccard de classes, el mateix que el motor);
   - diversitat de tipus de relació (nombre de grups diferents per cicle);
   - Jaccard d'entitats visitades entre dues execucions;
   - corba pas a pas de la distància a l'àncora.
4. **Experiments:**
   - **T · Motor contra atzar:** `Seed` 1–30, ADN Equilibrada, 3 àncores fixes de regions diferents i 7 cicles virtuals. Criteri: el motor guanya les tres mètriques en ≥ 25 de 30 llavors.
   - **R5 · Divergència per predisposició (E3):** Aprofundir contra Desviar-se amb el mateix `Seed`, i controls A1–A2 i B1–B2 amb `Seed` i `Seed + 1000`, sobre 30 parells i 7 cicles. Criteri: el Jaccard A–B és més petit que el de cada control en ≥ 25 de 30 parells. També la corba pas a pas.
5. **`cmd/xen-lab-graph`**: executa els experiments i escriu en una carpeta local de sortida (fora de Git): `results.json` (canònic) i `report.html`.
   - L'informe és **inert**: `html/template`, sense JavaScript, sense recursos externs i amb tot el text escapat.
   - Cada taula porta l'etiqueta «virtual · sintètic» i el `RulesHash`.
6. **Entrada per a dades reals.** `--fixture` ha d'acceptar qualsevol fixture vàlid (també el futur `wd-sample-v1` de B4) sense canvis de codi. Les àncores es llegeixen d'un fitxer separat, perquè el CTO les fixi abans de veure resultats (CTO11).
7. `arch_test.go`: `lab/graph` no importa `net` ni `net/http`, i `explore` continua sense importar `lab`.

**Fora:** xarxa, `rules` v2 i experiència (B3b), canvis a `rules` v1 o al fixture per fer passar un criteri, PWA, `.9x`, i el Lab antic (`lab/year.go`, `cmd/xen`), que no es toca.

**Si un criteri falla, no s'ajusta res.** Ni regles, ni fixture, ni àncores: el resultat es deixa escrit a la PR i a VERIFICATION.md com a `failed`, i el CTO decideix (CTO11). Un criteri que passa sobre el graf sintètic tampoc no demostra res sobre Wikidata.

## Criteris d'acceptació

| # | Criteri |
|---|---|
| L1 | `go vet ./...`, `go test -race ./...` i `govulncheck ./...` passen. Cap dependència nova |
| L2 | **Determinisme:** dues execucions de `cmd/xen-lab-graph` amb els mateixos paràmetres donen el mateix `results.json`, byte a byte |
| L3 | **És el motor real:** cada `Trajectory` que produeix el Lab passa `explore.Replay` i el `Verificar` de B2 amb el seu `Store` |
| L4 | **L'atzar és atzar:** amb dues llavors diferents, els recorreguts aleatoris difereixen. També respecta la porta i el pressupost (cap pas cap a un hub, una llista o una desambiguació, i cap cicle per sobre del pressupost) |
| L5 | Resultat de **T** (motor contra atzar), amb la taula de 30 llavors. `passed` o `failed`, sense ajustos |
| L6 | Resultat de **R5** (divergència), amb la taula de 30 parells i la corba. `passed` o `failed`, sense ajustos |
| L7 | **Fases:** un `Spec` de dues fases canvia de fixture i d'àncora al cicle indicat, i el diari resultant és vàlid |
| L8 | **Informe inert:** una etiqueta del fixture amb `<script>` surt escapada a l'HTML (cal una prova). L'informe no conté cap `<script>` ni cap URL externa |

## Lliurament

- Una PR contra `main` des d'una branca nova creada a partir de `main`, amb la descripció habitual i les decisions numerades des de BUILDER33.
- VERIFICATION.md amb els resultats etiquetats «virtual · sintètic».
- Sense distribució pública.
