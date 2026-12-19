# 03 · Decisions tècniques proposades

18/12/2026 · CTO (Claude) · Estat a 19/12/2026: **CTO1, CTO2, CTO3 v2 (VPS), CTO4 v2 (diari al VPS; `.9x` v2 pendent), CTO5, CTO9, CTO12 i CTO13 aprovades, CTO10 directriu** (vegeu el [registre](../brand/03_Registre_decisions.md)); la resta, **proposades**. Cap no és vigent fins que Albert ho digui. Una PR fusionada no les aprova. Quan Albert en decideixi una, es copia al [registre](../brand/03_Registre_decisions.md) amb la formulació literal; aquest fitxer només en conserva la discussió.

Cada rol numera les seves decisions amb el seu prefix; les del CTO són CTO1, CTO2…

Resum per decidir ràpid:

| ID | Pregunta | Recomanació | Bloqueja |
|---|---|---|---|
| [CTO1](#cto1) · **aprovada** | Quin graf fa servir el motor? | Wikidata per saltar, Wikipedia per mostrar | Encàrrec 01 no; sprint sí |
| [CTO2](#cto2) · **aprovada** | Com accedeix a les fonts? | Fixture ara; directe amb gravació per a l'sprint | Sprint dia 3 |
| [CTO3](#cto3) · **aprovada (v2)** | On s'executa el Xen durant els 7 dies? | Decidit per Albert: en un VPS (v1 era l'ordinador d'Albert) | Sprint dia 5 |
| [CTO4](#cto4) · **v2 aprovada** (diari al VPS; `.9x` v2 pendent) | Com es guarda i s'exporta la trajectòria? | Diari + observacions, `.9x` v2 amb blocs | Sprint dia 2 |
| [CTO5](#cto5) · **aprovada** | Què passa amb la PWA i el contracte v1? | Conviuen; v1 congelat | No |
| [CTO6](#cto6) | Qui converteix la curiositat en entitat? | La persona tria entre candidats; queda registrat | Sprint dia 3 |
| [CTO7](#cto7) | Quin paper té la IA? | Cap a l'sprint; després només redacció | No |
| [CTO8](#cto8) | Què fem amb el material del sistema immunitari? | Arxivar-lo i actualitzar README i AGENTS | No |
| [CTO9](#cto9) · **aprovada** | Ritme i pressupost del Xen | 1 cicle al dia, ≤ 60 peticions, ≤ 1 troballa | Sprint dia 4 |
| [CTO10](#cto10) · **directriu** | Com s'organitza el codi? | Hexagonal: el nucli és el domini, les fonts, la IA, l'emmagatzematge i el `.9x` són adaptadors | Encàrrec 01 |
| [CTO11](#cto11) | Com es calibren les regles amb dades reals? | Àncores reservades i fixades abans de veure les dades; només el CTO canvia `rules` | Sprint dia 3 (B4) |
| [CTO12](#cto12) · **aprovada** | Com evoluciona el Xen per la seva pròpia experiència? | Perfil d'experiència (obertura i tenacitat) calculat del diari, amb sostre i retorn; ADN i `rules` intactes | Sprint dia 4 (B3b) |
| [CTO13](#cto13) · **aprovada** | Quan es congela el contracte `Trajectory` v1? | Després de B3b i B4, abans del primer cicle real de B5, amb un vector de prova; després, qualsevol canvi és v2 | Sprint dia 4 (B5) |
| [CTO17](15_pack_pollinitzacio_creuada.md#7-cto17--decisions) | Com fa el Xen ponts entre els projectes d'Albert? | Resum sense text fet a l'ordinador d'Albert i empès al VPS; ponts per elements rars compartits; cap xarxa nova; defenses contra l'eco | No (després de PK2) |

---

<a id="cto1"></a>
## CTO1 · Graf del motor d'exploració

**Context.** El motor necessita saltar entre temes amb un motiu explicable. D11 parla de Wikipedia i Wikidata.

| Opció | Pros | Contres |
|---|---|---|
| A · Wikidata com a graf, Wikipedia com a pàgina | Relacions tipades, cada salt té un nom («forma part de»). CC0. Fàcil de filtrar i reproduir | Cobertura desigual en temes no tècnics. Algunes relacions són pobres o errònies |
| B · Enllaços de Wikipedia com a graf | Cobertura enorme, segueix com navega una persona | Enllaços sense tipus: el camí no s'explica sol. Molt soroll (dates, països). Text CC BY-SA |
| C · Tots dos al mateix nivell | Més candidats | Complexitat doble a la v1 i puntuacions difícils de comparar |

**Recomanació: A.** La promesa és un camí que s'entén. Afegir B més endavant com a font secundària si la cobertura falla en les proves amb temes de la recerca.

**Risc obert.** Qualitat de Wikidata en temes quotidians (cuina, ocells de ciutat). Es mesura amb el fixture real abans de les sessions de recerca.

---

<a id="cto2"></a>
## CTO2 · Accés a les fonts (primera xarxa del prototip)

**Aprovada per Albert el 19/12/2026:** només Wikidata i Wikipedia, des del VPS (CTO3 v2), amb `User-Agent` que porta el contacte https://qtorb.com i cap correu personal.

**Context.** AGENTS.md prohibeix introduir xarxa sense disseny aprovat. El [disseny](02_motor_exploracio.md#6-fronteres-de-confiança-i-límits) és al document 02.

| Opció | Pros | Contres |
|---|---|---|
| A · Només fixtures locals versionats | Zero xarxa, reproduïble, ideal per a proves | No és exploració real. Un graf petit esgota la novetat |
| B · Consulta en directe amb gravació (record-replay) | Exploració real i reproductibilitat. Només surten QID | Primera xarxa del projecte: cal User-Agent, límits i revisió de la política d'ús de Wikimedia vigent |
| C · Abocament (dump) complet de Wikidata | Sense dependència d'API | >100 GB. Impossible en mòbil i desproporcionat per a l'sprint |

**Recomanació: A per a l'encàrrec 01, B per a l'sprint.** Concretament: aprovar que `adapter/wikidata` i `adapter/wikipedia` facin peticions de lectura anònimes, en sèrie, amb pressupost (CTO9), només a `www.wikidata.org` (`wbgetentities` i la cerca `haswbstatement` per als enllaços entrants, [02 §3.7](02_motor_exploracio.md#37-enllaços-entrants)) i `*.wikipedia.org`, executades al CLI local (CTO3). Cap altre host; el servei SPARQL (`query.wikidata.org`) queda fora.

**Condició per revisar.** Si Wikimedia exigeix autenticació o canvia els límits, tornem a A amb fixtures més grans.

---

<a id="cto3"></a>
## CTO3 · On s'executa el Xen durant l'sprint de 7 dies

**Decisió d'Albert, v2 (19/12/2026): opció C, VPS.** La v1 (opció A, el seu ordinador) va quedar substituïda el mateix dia perquè el portàtil va massa carregat. Especificació i pla: [14](14_vps_desplegament.md). Efectes sobre la CTO4, la CTO2 i el principi de memòria local: [14 §5](14_vps_desplegament.md#5-què-canvia-en-altres-decisions).

**Context.** Una PWA no explora amb el mòbil adormit (el sincronitzat periòdic en segon pla no és fiable i iOS no el suporta). El context de l'Advisor demana començar sense VPS.

| Opció | Pros | Contres |
|---|---|---|
| A · CLI Go local (`cmd/xen-run`) al teu ordinador, cicle diari programat | Dies realment transcorreguts. Mateix nucli que la PWA. Sense servidor | No és mòbil. Depèn que l'ordinador estigui encès; si no, el cicle s'executa en tornar i queda marcat com a recuperat |
| B · PWA que recupera cicles en obrir-la | Mòbil primer | No hi ha exploració mentre està tancada. Requereix tocar la UI (pausada, D13) |
| C · VPS | Continuïtat real | Infraestructura prematura, contradiu AGENTS.md i el context de l'Advisor. Dades fora del dispositiu |

**Recomanació: A.** Demostra autonomia amb dies transcorreguts sense tocar la UI. B es dissenya quan es reprengui la UI. C, no ara.

---

<a id="cto4"></a>
## CTO4 · Emmagatzematge i còpia de la trajectòria

**Aprovada per Albert, v2 (19/12/2026):** el diari i les observacions viuen al VPS, amb una còpia diària a l'ordinador d'Albert. És una excepció al principi de memòria local només per a aquesta prova. El format `.9x` v2 continua pendent (B6).

**Context.** El `.9x` actual (`9X01`) porta un sol JSON de fins a 1 MB. Una trajectòria d'un any amb observacions pot fer 10–25 MB.

| Opció | Pros | Contres |
|---|---|---|
| A · Diari + magatzem d'observacions per hash; `.9x` v2 amb blocs (identitat, trajectòria, observacions opcionals) | Reproducció garantida amb la còpia completa. Còpia lleugera possible. Migració explícita des de v1 | Format nou a mantenir. Còpies grans |
| B · Només diari, sense observacions | Còpies petites | La reproducció depèn de Wikidata d'avui: perd el determinisme i l'explicació antiga pot canviar |
| C · Guardar només l'estat final | Molt petit | Perd la trajectòria, que és la hipòtesi de permanència (D06 v2) |

**Recomanació: A.** Mateix xifrat que v1 (AES-256-GCM, PBKDF2-SHA-256 600.000). `9X01` es continua llegint.

---

<a id="cto5"></a>
## CTO5 · Convivència amb la PWA i el contracte Life v1

| Opció | Pros | Contres |
|---|---|---|
| A · Conviuen: `core` v1 congelat, `explore` nou al costat | Zero risc per a la PWA que ja funciona. Migració quan hi hagi UI | Dos models durant un temps |
| B · Substituir el catàleg ara | Un sol model | Obliga a tocar la UI (D13) i trenca les còpies existents |

**Recomanació: A.**

---

<a id="cto6"></a>
## CTO6 · De la curiositat literal a l'entitat inicial

**Context.** El pla de recerca adverteix que qui tradueix la curiositat a una entitat pot fer la part «intel·ligent» i inflar el mèrit del motor.

| Opció | Pros | Contres |
|---|---|---|
| A · Cerca determinista (`wbsearchentities`) i la persona tria entre 3–5 candidats | Sense IA. La intervenció és de la persona i queda registrada (`Anchor.By = person`) | Demana un pas d'interacció (al CLI és un paràmetre; a la PWA caldrà UI) |
| B · El curador tria l'entitat | És el que preveu E2 | No escala fora de la recerca |
| C · IA interpreta el text | Més natural | Contradiu D11 a la primera prova |

**Recomanació: A per a l'sprint, B per a les sessions E2** (ja previst al pla de recerca). Totes dues queden registrades al diari.

---

<a id="cto7"></a>
## CTO7 · Paper de la IA

| Opció | Pros | Contres |
|---|---|---|
| A · Cap IA a l'sprint; reservar un port `Writer` només per redactar el text d'una troballa a partir del camí | Respecta D11. Si s'apaga el model no canvia cap decisió | Les targetes són més seques |
| B · IA per puntuar candidats | Potser més criteri | Trenca el determinisme i la substituïbilitat |

**Recomanació: A.** La IA mai tria; com a molt redacta, i la redacció no entra al diari com a fet.

---

<a id="cto8"></a>
## CTO8 · Restes del «sistema immunitari»

Detall a l'[auditoria](01_auditoria_main.md#sobra-o-sha-darxivar-restes-del-sistema-immunitari).

| Opció | Pros | Contres |
|---|---|---|
| A · Moure a `docs/antecedents/`, reescriure el README i el primer paràgraf d'AGENTS.md conservant-ne els límits generals | Qui entri al repo (persona o agent) llegeix el producte actual | Una PR petita fora de `docs/tech/` |
| B · Deixar-ho com està | Cap feina | Els agents llegeixen AGENTS.md i hi troben un altre producte. Ja passa |
| C · Esborrar-ho | Repositori net | Es perd traçabilitat (l'historial de Git la conserva, però menys visible) |

**Recomanació: A**, en una PR a part, després d'aquesta. El text del README toca posicionament: el redacta qui decideixis tu.

---

<a id="cto9"></a>
## CTO9 · Ritme, pressupost i límits del Xen a l'sprint

**Aprovada per Albert el 19/12/2026:** un cicle al dia, 60 peticions HTTP per cicle.

| Opció | Pros | Contres |
|---|---|---|
| A · 1 cicle al dia, ≤ 60 peticions HTTP per cicle (unes 4 per pas, comptant els enllaços entrants), ≤ 12 passos, ≤ 1 troballa per cicle, silenci permès | Poques troballes i bones, coherent amb el lliurament 01. Càrrega mínima a Wikimedia | Pocs punts de dades en 7 dies (≤ 7 troballes) |
| B · 3 cicles al dia | Més dades | Més soroll i més càrrega; la persona del pilot no ho voldria |
| C · Configurable sense límit | Flexible | Sense límit no hi ha autonomia acotada (AGENTS.md) |

**Recomanació: A, amb els valors com a paràmetres del runner** i un sostre dur al codi (p. ex. 200 consultes/dia). Per tenir més dades, el Lab fa centenars de cicles virtuals sobre la gravació.

**Evidència (19/12/2026, sintètica, [PR 16](https://github.com/qtorb/9xadn/pull/16)).** En 900 cicles sobre el fixture, les consultes per cicle tenen mediana 19, p90 52 i màxim 59. Compten **lectures d'entitat** una a una, no peticions HTTP, i el graf (282 nodes) és molt més petit que Wikidata. Per tant, mostren que el sostre és coherent amb el motor, però no el demostren:

- Si es comptessin entitats, el màxim (59) quedaria tocant el límit (60) i un graf real el superaria.
- Si es compten peticions, amb lots de fins a 50 entitats per `wbgetentities` i una cerca d'entrants per node, el cost és d'unes 2 o 3 peticions per pas, és a dir, ≤ 40 per cicle de 12 passos. Hi ha marge.

**Recomanació per tancar-la: A**, amb aquests valors:

- 1 cicle al dia, ≤ 12 passos i ≤ 1 troballa per cicle.
- **≤ 60 peticions HTTP per cicle**, comptades pel port `Graph` (i `Pages`), no per entitats.
- Un sostre dur al codi de 200 peticions al dia.

**Condició per revisar:** a B4, sobre la gravació real `wd-sample-v1`, el p90 de peticions per cicle ha de ser ≤ 45. Si no ho és, torna a Albert abans de començar l'execució de 7 dies.

---

<a id="cto10"></a>
## CTO10 · Arquitectura hexagonal (ports i adaptadors)

**Context.** Albert vol arquitectura hexagonal explícita. AGENTS.md ja ho demana («arquitectura hexagonal, domini independent»), però el codi actual no té ports: `core` és pur, i l'IndexedDB i el `.9x` viuen directament a `storage.ts`. Disseny complet a [06](06_arquitectura_hexagonal.md).

| Opció | Pros | Contres |
|---|---|---|
| A · Hexagonal amb domini pur (`Need`/`Step`), casos d'ús a `app/` que criden els ports, i sis ports de sortida (`Graph`, `Pages`, `Writer`, `Journal`, `Archive`, `Clock`) | Fonts, IA i emmagatzematge substituïbles sense tocar el domini. La reproducció no necessita simular ports. Funciona igual en natiu i en WASM. Regla de dependències comprovada per un test | Més paquets. `Journal` i `Archive` tenen adaptador en Go i en TypeScript, i cal mantenir-los alineats amb vectors de prova |
| B · Hexagonal clàssica: el domini crida els ports dins del cicle | Més familiar | El domini queda lligat a l'asincronia del navegador. La reproducció obliga a simular ports. Els errors i el pressupost s'escampen pel domini |
| C · Sense ports formals, només «nucli pur i shell» | Menys codi | Res no impedeix que un adaptador s'infiltri al nucli. Contradiu AGENTS.md |

**Recomanació: A.** L'encàrrec 01 ja s'hi ajusta: domini a `explore/`, cas d'ús `ExecutarCicle` a `app/`, adaptador `fixture` a `adapter/fixture/` i test de dependències.

**Condició per revisar.** Si algun port no té cap ús real al cap de dos increments, s'elimina en lloc de mantenir-lo.

---

<a id="cto11"></a>
## CTO11 · Calibratge de les regles amb dades reals

**Context.** A la PR 16, el Builder va ajustar dos valors de les regles (BUILDER9) fins que la prova A9 va passar, i ho va fer sobre un graf sintètic que també havia fet ell. És un calibratge circular: el 30/30 no diu res de fora d'aquell graf. El mateix risc tornarà quan hi hagi dades reals de Wikidata (B4), perquè és temptador ajustar les regles fins que les proves del Lab passin.

| Opció | Pros | Contres |
|---|---|---|
| A · Àncores reservades. El CTO fixa per escrit, **abans de gravar** `wd-sample-v1`, 5 àncores variades: 3 per calibrar i 2 reservades. Els criteris (A9, motor contra atzar, divergència E3, amb `Seed` 1–30 i ≥ 25 de 30) també es fixen abans. Es calibra amb les 3, es valida amb les 2 reservades i es publiquen tots els resultats, també els que fallen | El resultat amb les reservades no és circular. Barat: és el mateix fixture real que ja preveu B4 | Només 5 àncores: no és representatiu de tots els temes. Pot obligar a una `rules` v2 abans de començar l'execució de 7 dies |
| B · Calibrar i validar sobre totes les àncores | Més dades per ajustar | Torna a ser circular |
| C · No calibrar: fer servir la taula del 02 §3.6 tal com és i mesurar | Zero risc de sobreajust | Si la taula no funciona amb dades reals, ho descobrim durant l'execució de 7 dies |

**Recomanació: A.** Cal tenir les àncores reservades fixades abans de B4 (dia 3). Qualsevol canvi de regles genera una `rules` v2 amb un `RulesHash` nou, el fa el CTO (no el Builder) i es comunica a Albert. Si amb les àncores reservades no s'arriba a 25 de 30, l'execució de 7 dies no comença amb aquelles regles i la decisió torna a Albert.

**Condició per revisar.** Quan hi hagi persones a l'estudi, la validació de valor (V) substitueix aquest criteri de capacitat (T).

---

<a id="cto12"></a>
## CTO12 · Evolució pròpia del Xen

**Aprovada per Albert el 19/12/2026**, tal com està (opció C, increment B3b el dia 4). Literal: «CTO12 aprovada tal com està a la PR 21. Registra-la com a decisió meva. Accepto que la prova de 7 dies acabi el dia 12. Passa-li al Builder quan toqui segons l'sprint.» Encàrrec: [10](10_encarrec_builder_03.md).

**Context.** Albert vol que el Xen evolucioni sense que la persona el configuri ni li ordeni res. Avui el criteri només canvia per la memòria del recorregut i pel feedback; l'ADN és fix. Disseny complet, senyals, prova al Lab i encaix a l'sprint a [09](09_evolucio_propia.md).

| Opció | Pros | Contres |
|---|---|---|
| A · L'ADN deriva amb l'experiència | Un sol lloc, fàcil de dir | Toca la identitat congelada del Life v1 (CTO5). Un tret mou molts pesos alhora. Es perd la predisposició de partida de l'E3. Desfer-ho és confús |
| B · Pesos de `rules` propis de cada Xen | Directe | Trenca el sentit del `RulesHash` i el calibratge amb àncores reservades (CTO11) |
| C · Perfil d'experiència nou: dues tendències enteres (obertura i tenacitat) recalculades del diari, que retoquen `w_nov`, `w_rel` i `LlindarPas` dins dels rangs de l'ADN, amb sostre segons Plasticitat i retorn a zero segons Conservació. Cada canvi és un esdeveniment `ajust` amb motiu; es desfà amb `restaura` | ADN i `rules` intactes, regla igual per a tots amb hash. Reproduïble i verificable amb `verify`. Explicable al desglossament. Viatja amb el diari al `.9x` sense bloc nou | Concepte nou al domini. `rules` v2 i dos tipus d'esdeveniment nous. Prova bessona nova al Lab |
| D · Sense evolució | Zero cost | No respon a l'encàrrec. Queda com a control del Lab |

Senyals que compten: cicle sense troballa, troballa en zona repetida, troballa massa lluny de l'àncora, atzucac (arribar al límit de tornades). No compten: fonts fallides, pressupost esgotat, feedback (ja té canal propi), troballes ignorades, hora, infraestructura i atzar.

**Recomanació: C**, implementada com a increment B3b el dia 4 de l'sprint (endarrereix l'inici dels 7 dies transcorreguts un dia, del dia 4 al 5). Si les proves bessones (E2, E4) fallen al Lab, el runner comença sense experiència i no s'endarrereix res més.

**Condició per revisar.** Si a l'execució real les tendències toquen el sostre més de la meitat dels cicles, els marges o els senyals estan mal calibrats i torna a Albert abans de tocar `rules`.

---

<a id="cto13"></a>
## CTO13 · Congelació del contracte `Trajectory` v1

**Aprovada per Albert el 19/12/2026:** «CTO13 aprovada: congela el format del diari abans del primer dia real.»

**Context.** B2 va afegir camps obligatoris (`Budget`, `Req`) sense canviar de `Version: 1`, B3b hi afegirà esdeveniments (CTO12) i B4 en tornarà a canviar el significat (BUILDER14). Encara no hi ha cap diari real. Detall a [11 §3](11_revisio_b2_builder_19_32.md#3-versió-del-contracte).

| Opció | Pros | Contres |
|---|---|---|
| A · Mantenir la v1 oberta fins a B3b i B4 i congelar-la abans del primer cicle real de B5, amb un vector de prova | Cap codi de migració inútil. L'execució de 7 dies queda escrita amb un contracte fix | Fins a B5, un diari sintètic desat en local pot deixar de llegir-se |
| B · Passar ara a la v2 | Les versions queden netes des del principi | Calen una migració i un lector de la v1 per a diaris que no existeixen. Probablement caldria una v3 després de B4 |
| C · No congelar-la | Més flexible | Un diari de l'sprint es podria tornar il·legible i trencaria la reproducció des del `.9x` |

**Recomanació: A.** El CTO revisa el vector de prova a la PR de B5.
