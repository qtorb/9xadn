# 9xADN · Lliurament 08 · 04 · Graus d’autonomia, wireframes, portada i sistema visual

20/12/2026 · Claude (marca, UX i UI) · Estat: **aprovat per l’Albert el 20/12/2026** («Aprovo MARCA25–MARCA32 tal com són a la PR 75»). Els wireframes O1–O8 i la direcció de portada **es dibuixen després de l’OK** (encàrrec 08 §5): aquí només fixo què ha de contenir cada pantalla.

## MARCA29 · Com es guanya un grau d’autonomia

La MARCA24 fixa l’ordre (decideix què mirar → canvia el criteri → es millora → es replica). Falta dir com es passa d’un grau a l’altre, perquè surt a O5 i a la pantalla nova de permisos.

| Grau | Què pot fer | Què ha de demostrar abans |
|---|---|---|
| 0 · Llegeix | Llegeix el que li dones, quan tu ho demanes | — |
| 1 · Decideix què mirar | Agenda pròpia i cicle diari sol | Punt de partida de la v0.1 |
| 2 · Canvia el seu criteri | Ajusta com mira, amb motiu i «desfés» (CTO12) | Dies de cicle sense errors i troballes que has guardat |
| 3 · Es millora | Proposa canvis a les seves regles; tu els aproves un a un | Història de canvis de criteri que has mantingut |
| 4 · Es replica | Fa una còpia per a un altre projecte, dins del teu entorn | Hipòtesi. Res fora del teu entorn ni dels teus comptes |

| | Qui decideix el pas | A favor | En contra |
|---|---|---|---|
| **A · recomanada** | **El Xen ho demana amb la prova; la persona ho concedeix.** Es pot tornar enrere en qualsevol moment | «Amb permís» és literal a la plataforma. La petició amb prova és una troballa més | Una petició de més és soroll: com a màxim una al mes |
| B | Automàtic quan arriba al llindar | Més autònom | Trenca «amb permís» (MARCA24) |
| C | La persona tria el grau d’entrada | Simple | Ningú no veu per què el Xen ho mereix |

Els llindars concrets (quants dies, quines troballes) són del CTO. A la interfície, mai barres de progrés, nivells ni medalles (D02): una llista de permisos amb la prova al costat.

## MARCA30 · Inventari dels wireframes 05, sense naixement

| Pantalla | Abans (lliurament 05) | Ara |
|---|---|---|
| O1 | Abans de néixer | **Posada en marxa · què és.** Tres coses: no espera ordres, només llegeix, és teu |
| O2 | Punt de partida | **Hàbitat.** Quins projectes pot mirar, en només lectura. Si encara no en connectes cap: «prova’l al banc de proves (Wikidata)» |
| O3 | Per on comença | **Què no pot tocar.** Llista explícita del que no farà mai: escriure, enviar, executar, sortir del teu entorn |
| O4 | Naixement (ADN) | **Criteri inicial.** Surt a l’atzar i ningú no el tria (MARCA26); es mostra sense ritual, com una dada |
| O5 | Fins on pot anar | **Fins on pot anar i amb quin model.** Grau d’autonomia d’entrada (MARCA29), pressupost, pausa; model: cap (per defecte) o el que tu triïs, amb «es pot canviar quan vulguis» |
| O6 | Primer cicle en directe | **Es manté (MARCA2).** Pas a pas, amb el motiu dels descartats |
| O7 | Primera troballa | **Troballa amb la prova i l’acció preparada,** i «per què he mirat això» |
| O8 | Demà torna a sortir | **Demà torna sol.** Hora del cicle; avisos opcionals, mai a l’entrada |
| Nova A1 | — | **Agenda pròpia:** què mirarà avui i per què |
| Nova C1 | R4 ADN i experiència | **Com ha canviat el criteri:** cada canvi amb data, motiu i «desfés» |
| Nova G1 | — | **Permisos i graus d’autonomia guanyats** (MARCA29) |
| Nova E1 | — | **Exportar i migrar el Xen:** el fitxer, què hi ha dins i la prova que la migració ha anat bé |
| P4, P5 | Xen públic i invitació amb descendència | Fora la descendència i «néixer com a descendent» |
| R5 | Poders | Passa a G1: un poder és un permís, no un pack |

| | Ordre | A favor | En contra |
|---|---|---|---|
| **A · recomanada** | O1–O8 i les quatre noves en el mateix lliurament, mòbil primer | La posada en marxa (O5) i els permisos (G1) parlen de les mateixes coses; dibuixar-les juntes evita contradiccions | Més feina abans de la revisió |
| B | O1–O8 primer, les noves després | Revisió més ràpida | O5 queda sense la pantalla on es veu el que concedeix |

Canvis de text que comporta, sense canviar cap decisió: la MARCA2 i la MARCA10 diuen «naixement»; passen a dir «posada en marxa».

## MARCA31 · Direcció de la portada de 9xadn.com i la PR 72

### Ordre proposat de la portada

1. **La tesi (MARCA14), com a h1:** «No donem vida als agents: construïm l’organisme que sobreviu als models.» A sota, el lema i el descriptor: «No espera ordres. Vida artificial que és teva.»
2. **La prova de la tesi:** el mateix Xen abans i després d’un canvi de model, o funcionant sense model, amb data. Després, la promesa en quatre línies: El teu Xen. No espera ordres. Ho demostra tot. El model és un recanvi, no l’amo.
3. **Avui, de debò:** el registre del Xen de l’Albert amb data, o «avui no hi ha res». Si encara no és real, l’exemple marcat com a il·lustratiu (com fa la PR 72).
4. **Quatre pilars amb la prova** (MARCA18), cadascun amb l’estat real al costat.
5. **Dues capes:** el Xen és teu; 9xADN és el laboratori obert. La regla de la MARCA17.
6. **Signals com a prova pública:** el darrer senyal i cada canvi de model.
7. **El contrari d’un cuc:** què no farà mai.
8. **Llista d’espera.**

### Revisió de la PR 72

La PR 72 ja treu el to Tamagotchi i té peces bones: l’informe d’exemple marcat com a il·lustratiu, «Mira, no toca», «Masover: res de nou. Ho ha comprovat i ho diu», Signals i «Tu tens el control». Però es va escriure abans d’aquesta plataforma.

| Text de la PR 72 | Problema | Proposta |
|---|---|---|
| «Agents que no esperen ordres» | «Agent» com a nom del Xen (MARCA27) | «Agent» només per contrast, com a la tesi |
| «Primer ús: vigilar els teus projectes» | Fa de vigilar la identitat; és l’hàbitat (encàrrec 08 §3.6) | «On viu: els teus projectes» |
| «No és un Tamagotxi» a la definició | Paraula evitada, també en negatiu | Treure-la |
| «Nou trets, el seu ADN» | L’ADN surt del missatge (MARCA26) | «Té criteri propi, i canvia amb el que viu» |
| Títol GTM15 «De camí a la vida artificial amb autonomia» | Substituït per la MARCA16; la portada ha de sortir de la tesi (MARCA14) | La tesi com a h1 (MARCA25) |
| «De la primera a la segona generació» | Ús correcte per contrast, però com a títol fa de categoria | Mantenir la taula; títol «Un agent espera ordres. Un Xen, no.» |
| Falten la tesi, la promesa i les dues capes | MARCA14, MARCA16 i MARCA17 | Afegir-les (punts 1, 2 i 5) |

| | Què fem amb la PR 72 | A favor | En contra |
|---|---|---|---|
| **A · recomanada** | **No es fusiona tal com està.** Qui porta la web l’actualitza amb la taula de dalt després de l’OK d’aquesta plataforma | La web no publica un posicionament que ja ha canviat | La web actual («de camí…») queda uns dies més |
| B | Fusionar-la ara i corregir després | Treu el Tamagotchi ja | Publica «vigilar» com a identitat i «agents» com a nom |

Publicar a `qtorb/9xadn-web` continua necessitant el «publica» de l’Albert.

## MARCA32 · Sistema visual

Ruta A, monograma «9x» a 700, turquesa #00A39A i el 9 de la MARCA8: **es manté**. He revisat el lliurament 04 (`sistema.html`): ja prohibeix personatges, mascotes, cervells, ADN, robots i formes que respiren. No hi he trobat res que suggereixi un personatge.

| | Proposta | A favor | En contra |
|---|---|---|---|
| **A · recomanada** | Es manté tal com està, amb una regla nova: **el Xen es representa amb el seu registre** (dates, camins, fonts), mai amb una figura, una cara, uns ulls o un avatar. Les icones de l’hàbitat són les dels projectes, no les del Xen. Fora la doble hèlix i qualsevol imatge d’ADN | Res a refer. Coherent amb «Ho demostra tot» | — |
| B | Afegir una signatura visual generada per a cada Xen (a partir del criteri inicial) | Fa cada Xen recognoscible | Es converteix en una cara: torna al personatge (D02) |
