# 9xADN · Lliurament 02 · Pla de recerca de la fase 1

18/12/2026 · Versió 0.1 · Preparat per Claude per a l’Albert Garcia Pujadas · Estat: pendent de revisió

Parteix de la D06 v2 (aprovada), D11, D12 i D13 del [registre](../../03_Registre_decisions.md). Cap sessió s’ha fet encara. Tot el que hi ha aquí és pla i material de prova.

| Fitxer | Què és |
|---|---|
| [README.md](README.md) | Aquest pla: preguntes, estudis, criteris i decisions |
| [guio.md](guio.md) | Guió de les dues sessions i full d’observació |
| [consentiment.md](consentiment.md) | Full informatiu i consentiment, en llenguatge planer |
| [materials.md](materials.md) | Especificació de targetes, comparativa cega i experiment de divergència |
| [materials.html](materials.html) | Els materials de prova, visuals, per obrir al navegador o imprimir |

## Primera pàgina

**Recomanació.** Un sol estudi amb 6 a 8 persones, dues sessions separades per una setmana, i tres peces: observació de comportaments reals, comparativa cega de quatre procedències i divergència entre dos Xens. Dues validacions amb mètriques i informes separats:

| | **V · Valor de les descobertes** | **T · Autonomia tecnològica** |
|---|---|---|
| Pregunta | Una troballa no demanada, amb el seu camí, aporta alguna cosa a la persona? | El nucli determinista sobre Wikipedia i Wikidata produeix troballes i trajectòries de qualitat? |
| Qui decideix | El comportament i les paraules de les participants | La comparació cega amb referències i les mesures de divergència |
| No es pot concloure | Que el sistema funciona | Que la gent ho valora |
| Material | Totes les troballes, sigui quina sigui la procedència | Només la procedència «Motor» comparada amb les altres |

**Per què separades.** Una troballa feta a mà pot demostrar que el *valor* existeix sense demostrar que la màquina el pot produir. Al revés, un motor tècnicament correcte pot no interessar ningú. Cada informe diu explícitament quina de les dues validacions toca.

**Risc principal.** La contaminació entre validacions. Per exemple, que la persona que tradueix la curiositat a una entitat de Wikidata faci una part de la feina «intel·ligent» i després s’atribueixi al motor. Per això aquest pas queda registrat com a intervenció humana i es fa igual per a totes les procedències.

**Evidència que falta.** Sortides reals del motor (Codex), qualitat de les relacions de Wikidata per a temes no tècnics i disponibilitat de participants.

**Decisió que demano.** Aprovar el pla, els llindars i les quatre procedències, i designar qui fa de facilitador i qui fa de curador (han de ser persones diferents).

## Preguntes de recerca

| ID | Pregunta | Validació | Hipòtesi del brief |
|---|---|---|---|
| R1 | Què fan avui les persones quan tenen una curiositat oberta, i què les fa abandonar-la? | V | Context |
| R2 | Una troballa que no haurien buscat genera una conseqüència concreta (la segueixen, la guarden, l’expliquen, canvien una idea)? | V | H1 |
| R3 | Veure el camí fins a la troballa augmenta la confiança o la comprensió? | V | H2 |
| R4 | Les troballes del motor determinista són comparables a les d’una curació humana amb les mateixes fonts i clarament millors que l’atzar? | T | H1, H4 |
| R5 | Dos Xens amb predisposicions diferents divergeixen més del que explica l’atzar, i de manera coherent amb la seva predisposició? | T | H3, H5 |
| R6 | Les persones perceben i valoren aquesta diferència de recorregut? | V | H3 |

## Estudis

**E1 · Observació de comportaments reals (V).** A la sessió 1, la persona mostra al seu mòbil com seguiria avui una curiositat, amb material de prova si prefereix no ensenyar el seu. Durant la setmana rep quatre troballes, una cada dos dies aproximadament, pel canal que triï. Un diari voluntari de 4 preguntes, en paper o missatge, registra què en va fer, sense telemetria. A la sessió 2 es contrasta el que diu amb el que va anotar.

**E2 · Comparativa cega entre procedències (V i T).** Cada persona rep quatre troballes sobre la seva curiositat, d’aquestes procedències:

| Codi intern | Procedència | Per a què serveix |
|---|---|---|
| P1 · Motor | Nucli determinista de Xen sobre relacions de Wikipedia i Wikidata | El que volem validar (T) |
| P2 · Curació | Una persona de l’equip segueix enllaços de les mateixes fonts, amb 20 minuts de límit | Sostre de referència humà |
| P3 · Atzar | Passeig aleatori sobre el mateix graf i a la mateixa distància | Terra: si P1 no supera P3, no hi ha criteri |
| P4 · Cerca | Primer resultat enciclopèdic d’una cerca convencional de la curiositat | «El que hauria trobat sola» |

Format idèntic, ordre contrabalançat (quadrat llatí a [materials.md](materials.md)) i codis opacs. Ni la participant ni la persona facilitadora saben quina procedència té cada targeta. Abans de començar es diu que les troballes vénen de procedències diferents, tant persones com programes, i al final es revela quina era cadascuna. No hi ha engany, només cegament temporal.

**E3 · Divergència entre dos Xens (T, i R6 per a V).** Dos Xens parteixen de la mateixa curiositat, amb les mateixes fonts, el mateix pressupost i el mateix nombre de passos (12), però amb predisposicions oposades: **Aprofundir** (queda a prop del tema i prioritza relacions directes) i **Desviar-se** (prioritza salts a àmbits llunyans). Hi afegim un control: dos Xens amb la *mateixa* predisposició i llavors diferents, per mesurar la divergència deguda només a l’atzar. La part tècnica la mesura Codex, i la part humana es mostra a la sessió 2 com «Recorregut 1» i «Recorregut 2».

## Criteris de decisió (proposats, per debatre)

**Validació V**, amb 6 participants:

- Almenys 4 de 6 trien una troballa que diuen que no haurien trobat i en descriuen una conseqüència concreta (E1 o E2).
- Almenys 5 de 6 expliquen sense ajuda per què els ha arribat una troballa a partir del seu camí.
- Es compta per separat qui va tornar a una troballa sense recordatori durant la setmana. Encara no hi ha llindar; és una línia de base.
- Si la majoria viu la troballa llunyana com a soroll o intrusió, cal revisar el grau de desviació abans de dissenyar res.

**Validació T:**

- P1 queda per sobre de P3 en «la seguiria o la guardaria» i en la puntuació de sentit del camí, en la majoria de participants.
- P1 no queda per sota de P2 en més d’una posició mitjana al rànquing.
- Menys de la meitat endevinen que P1 és un programa (indicador, no criteri).
- Prèvia (Codex, abans de les sessions): 0 enllaços trencats i 0 errors factuals detectats a les fitxes de P1 revisades.
- Divergència: el solapament d’entitats entre Aprofundir i Desviar-se és clarament menor que entre els dos controls de la mateixa predisposició. Almenys 4 de 6 persones descriuen la diferència entre els recorreguts de manera coherent amb la predisposició, sense conèixer-la.

Qualsevol persona que cregui que el Xen actua sense límits, o que s’ha fet servir IA generativa, compta com a error crític de comunicació.

## Responsables i dependències

| Pas | Responsable | Depèn de |
|---|---|---|
| Aprovar pla, llindars i procedències | Albert | Aquest document |
| Generar P1, P3 i les execucions de divergència segons [materials.md](materials.md) | Codex | Aprovació; curiositats de la sessió 1 |
| Preparar P2 i P4 | Curador (persona diferent del facilitador) | Curiositats de la sessió 1 |
| Codificar i barrejar targetes | Tercera persona o Codex amb llavor registrada | P1–P4 |
| Reclutar i conduir sessions | Facilitador designat per l’Albert | Consentiment revisat |
| Analitzar i informar V i T per separat | Claude | Notes sense noms |

Claude no contacta participants ni gestiona dades personals.
