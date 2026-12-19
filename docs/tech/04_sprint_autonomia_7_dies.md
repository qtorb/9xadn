# 04 · Sprint d'autonomia de 7 dies

18/12/2026 · CTO (Claude) · Estat: **proposta**, pendent d'aprovació d'Albert.

## Objectiu

Al final de l'sprint, un Xen ha explorat **per si sol, durant dies realment transcorreguts**, a partir d'una curiositat ancorada, amb fonts públiques autoritzades. Evita repeticions, s'adapta al feedback, explica cada tria i distingeix «no he trobat res» de «una font ha fallat». La identitat i la trajectòria s'exporten en `.9x` i es reprodueixen en un altre equip amb el mateix resultat. Sense VPS, sense IA i sense tocar la UI.

És la fita que recull el context de l'Advisor (secció 6), concretada sobre el [motor](02_motor_exploracio.md).

## Dues mesures separades (D12)

| | Què mesura | Etiqueta obligatòria |
|---|---|---|
| **Capacitat (T)** | El motor fa passos amb criteri, divergeix per predisposició i és reproduïble | Dies *virtuals* (Lab) o *reproduïts* (gravació) |
| **Autonomia** | El runner funciona sol amb rellotge real, pressupost, pausa i represa | Dies *transcorreguts*, amb els cicles *recuperats* marcats a part |

Cap d'aquestes dues diu res del valor per a persones (V). Això ho diu l'estudi de recerca.

## Calendari

Els dies són dies de feina del Builder. Cada increment és **una PR contra main** que revisa el CTO i fusiona Albert. Si una decisió no està presa el dia que cal, l'increment es fa amb fixtures i l'element que en depèn queda `blocked` a VERIFICATION.md.

| Dia | Increment (PR) | Depèn de | Resultat comprovable |
|---|---|---|---|
| 1–2 | **B1 · Nucli `explore` sobre fixture sintètic** ([encàrrec 01](05_encarrec_builder_01.md)) | Aprovació de l'encàrrec | `go test ./explore/...` amb reproductibilitat, porta de qualitat, silenci honest, font fallida i fuzz |
| 2 | **B2 · Diari persistent i represa** (`cmd/xen-run` amb `adapter/fixture` i `adapter/journal` de fitxers, pausa/represa, sense duplicats) | B1, CTO4 | Interrompre al pas *k* i reprendre ⇒ diari idèntic a l'execució contínua |
| 3 | **B3 · Lab de graf** (`lab/graph`: motor contra atzar i divergència E3 sobre 30 llavors, informe HTML inert) | B1 | Taula de 30 parells etiquetada «virtual»; criteris del [02 §5.2](02_motor_exploracio.md#52-proves) |
| 3 | **B4 · Adaptador Wikidata amb gravació** (`adapter/wikidata`, `adapter/wikipedia` i `adapter/record`: `wbgetentities` en lots i entrants per cerca `haswbstatement` segons el [02 §3.7](02_motor_exploracio.md#37-enllaços-entrants), User-Agent, pressupost, límits de mida) | **CTO1, CTO2, CTO6** | Fixture real `wd-sample-v1` amb 3–5 àncores extret i versionat. Confirmat que l'OR amb `|` funciona a `list=search`. Sense CTO2, queda `blocked` i B5 corre sobre fixture |
| 4 | **B3b · Experiència pròpia** ([encàrrec 03](10_encarrec_builder_03.md), [CTO12](03_decisions_proposades.md#cto12)): perfil d'experiència, `ajust` i `restaura`, `rules` v2 i v2-control, prova bessona al Lab | B3, **CTO12** | Proves E1–E6 del [09 §5](09_evolucio_propia.md#5-prova-al-xen-lab-bessons). Si E2 o E4 fallen, B5 corre amb `rules` v2-control |
| 5 | **B5 · Runner de cicles** (rellotge real, 1 cicle diari, pressupost CTO9, feedback per CLI, informe diari local) | B2, B3b, B4, **CTO3 v2 (VPS, [14](14_vps_desplegament.md)), CTO9** | Primer cicle real, al VPS. Comença el comptador de 7 dies transcorreguts |
| 6 | **B6 · Còpia `.9x` v2** (`adapter/ninex`, vectors de prova compartits amb el navegador, blocs, migració de lectura `9X01`, exportació des del CLI) | B2, CTO4 | Exportar, importar en un altre directori o equip i reproduir ⇒ mateix diari |
| 7 | Correccions de revisió, VERIFICATION.md, documentació | — | — |

**Execució de 7 dies transcorreguts.** Comença el dia 5 i acaba el dia 12 (un dia més tard per la [CTO12](03_decisions_proposades.md#cto12), acceptat per Albert el 19/12/2026), és a dir, 5 dies després de tancar la feina de construcció. És inevitable: no es poden comptar 7 dies reals dins d'un sprint de 7 dies si el runner no existeix fins al dia 5. En paral·lel, el Lab dona 7 dies *virtuals* des del dia 3, i cada nit es pot *reproduir* el que el runner ha fet.

## Seguiment diari durant l'execució

Cada dia, el runner deixa un informe local (fora de Git) amb:

- Cicle executat a l'hora prevista, recuperat més tard, o no executat (i per què).
- Consultes fetes contra el pressupost.
- Passos, troballes, `sense_troballa` i `font_fallida`.
- Feedback rebut i com ha canviat el perfil.
- Hash del diari i resultat de reproduir-lo des de zero (ha de coincidir).

Albert (o qui designi) respon a cada troballa per CLI amb `segueix`, `guarda`, `per_aqui_no` o `ja_ho_sabia`. Això és el feedback real de l'sprint; no és dada de participants, és el propietari provant el seu propi Xen.

## Criteris d'èxit de l'sprint

1. **7 cicles amb dies transcorreguts** i cap cicle duplicat. Els recuperats, comptats a part.
2. **Reproductibilitat:** el diari de 7 dies es reprodueix offline des de la còpia `.9x` en un altre equip, byte a byte.
3. **Explicació:** cada pas i cada troballa tenen propietat, desglossament i camí.
4. **Errors honestos:** almenys una `font_fallida` provocada (p. ex. tallant la xarxa) apareix com a tal, i el cicle següent continua bé.
5. **Adaptació:** després d'un `per_aqui_no`, el tipus de relació penalitzat baixa en els cicles següents (verificable al diari).
6. **Capacitat (Lab):** motor millor que atzar en ≥ 25 de 30 llavors i divergència A/B més gran que la del control, tal com defineix el [02 §5.2](02_motor_exploracio.md#52-proves).
7. **Límits:** cap petició fora de `www.wikidata.org` i `*.wikipedia.org`; cap dada de la curiositat ni de l'historial enviada; pressupost mai superat.

Si fallen 6 o la cobertura de Wikidata per a les àncores de prova és pobra, ho porto a Albert abans de les sessions de recerca, perquè afecta la validació T.

## Riscos

| Risc | Probabilitat | Mitigació |
|---|---|---|
| CTO2 o CTO3 no aprovades el dia 3–4 | Mitjana | B1–B3 i B6 no en depenen. L'execució de 7 dies es desplaça |
| Wikidata pobra en temes quotidians | Alta | Escollir 3–5 àncores variades al fixture real i mesurar abans de la recerca. Si cal, CTO1 opció B com a font secundària |
| Hubs i camins genèrics («…→ ésser humà → …») | Alta | Porta de qualitat i llista de hubs a `rules`, provades al Lab |
| Canvis a la política d'accés de Wikimedia | Baixa-mitjana | Revisar-la abans de B4. Pressupost baix i User-Agent identificable |
| L'ordinador apagat en algun cicle | Mitjana | Cicle recuperat i etiquetat; no compta com a transcorregut |
| Llicència: textos CC BY-SA a les còpies | Baixa (ús privat) | Atribució a cada observació. Revisar abans de qualsevol distribució |
| Confondre capacitat amb valor | Mitjana | Etiquetes obligatòries a tots els informes; cap afirmació d'utilitat |

## Què no inclou

UI o canvis a la PWA, IA, VPS, sincronització, més fonts, participants externs i distribució pública.
