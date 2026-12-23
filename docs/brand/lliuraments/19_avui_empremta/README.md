# 9xADN · Lliurament 19 · Avui, direcció visual «Empremta»

23/12/2026 · Marca (Claude) per a l'Albert · Estat: **Empremta aprovada per l'Albert** (MARCA55 i MARCA56, 23/12/2026); B i C, descartades. No toca `web/` ni publica res.

L'Albert va escriure en veure l'app amb dades reals: «la UX/UI em segueix semblant simplona i vulgar» i «Quina part de UX/UI visual, instuitiva, fàcil ... i elegant, no entens? ha de ser la nostra diferenciació!!!!» (copiat pel servidor, al projecte de l'Advisor).

**Per veure-ho:** [llenç amb les pantalles a mida real, que es poden tocar](https://claude.ai/artifact/DYXMP8QvjYBTdDhhuLK3sq) (privat de l'Albert) o els fitxers de [pantalles/](pantalles/).

![Mòbil](mobil.png)
![Ordinador](ordinador.png)

## La direcció recomanada: A · Empremta

Avui és un sol dibuix i una sola pregunta. Sense targetes.

| Es veu | És |
|---|---|
| Una empremta | Un projecte |
| Una línia | Un commit. La vora de cada banda també en compta un |
| Una banda de color | Un dia, del centre cap a fora. Blanc: avui |
| El contorn | Els nou trets del criteri inicial. Sempre el mateix per a cada organisme, i diferent del dels altres |
| Un punt | Una comprovació automàtica. En blanc, la que falla |
| Empremta negra amb el centre blanc i una línia | El projecte amb la troballa, lligat a la pregunta |
| La taca que ho envolta tot | L'organisme. No representa cap dada |

El color del fons diu l'estat abans de llegir: turquesa si hi ha res per decidir, Boira si no, gris si està en pausa. Una font que falla deixa buit l'anell d'avui, amb una vora ambre de punts.

## v0.2 · Que s'entengui i es toqui sense explicació (proposada)

L'Albert, després de veure Empremta funcionant, dubta que s'acabi d'entendre la metàfora i pregunta com s'hi interactua (relat de l'Advisor, 23/12/2026). **El dubte és bo i una llegenda no el resol.** Una empremta diu «identitat», no «què ha passat». El canvi: la pantalla no demana entendre el dibuix. El text diu què passa, el dibuix ensenya on i quant, i el significat de cada línia arriba en tocar.

![v0.2, mòbil](v2_mobil.png)
![v0.2, ordinador](v2_ordinador.png)

**En cinc segons, sense llegenda**

1. Una frase de situació: «El teu organisme mira 3 projectes.»
2. Cada empremta porta una etiqueta amb el nom i què hi passa: «falla», «30+ canvis avui», «res avui». Es diu «canvis», no «commits».
3. Queden dues lectures visuals i prou: **més gran, més moviment** i **negre, aquí hi ha el problema**.
4. Surten d'Avui els punts de les comprovacions i la línia blanca. Eren codis per aprendre. Les comprovacions passen, amb paraules, a la pantalla del projecte.
5. «Cada línia és un canvi» només es diu en obrir un projecte, al costat del número.

**Què es pot tocar**

| Es toca | Passa | Com es veu que es pot tocar |
|---|---|---|
| Una empremta o la seva etiqueta | L'empremta creix fins a dalt i a sota surten el projecte, els dies i les comprovacions | Etiqueta blanca amb fletxa. Tota etiqueta blanca es toca |
| Un dia | Aquell dia queda marcat al dibuix, els altres s'apaguen i la frase canvia | Té vora. Els dies que no s'han llegit sencers no en tenen |
| Mira la prova | S'obre GitHub en una pestanya nova | Subratllat |
| Sí, obre GitHub | S'obre GitHub amb l'avís escrit | Botó negre |
| No | El negre passa a clar, l'etiqueta diu «has dit que no» i surt la pregunta següent o «Avui, res més per decidir» | Botó amb vora |

**Per tornar enrere.** Mòbil: «‹ Avui» a dalt a l'esquerra, o enrere del telèfon. Ordinador: «‹ Avui», enrere del navegador o Esc. Cada projecte té adreça pròpia. En tornar, l'empremta es fa petita fins al seu lloc i el focus torna a la seva etiqueta.

**A l'ordinador** el dibuix es queda a l'esquerra i el text a la dreta: tocar un projecte canvia tots dos, sense finestra a sobre. En passar-hi el cursor, l'etiqueta es torna negra i res no surt que no es vegi també sense cursor. Amb teclat, Tab va de la pregunta als projectes i Enter obre.

**Fora:** pessigar, arrossegar, girar, prémer llarg i tocar línies d'una en una. Fan uns 3 px i ningú no ho descobriria.

**La transició** dura 0,35 s. Amb «reduir moviment», canvi directe.

**Comprovar-ho.** Cinc persones que no coneixen 9xADN, cinc segons de pantalla, i tres preguntes: què mira això, on hi ha el problema i què tocaries. Proposta de llindar: quatre de cinc encerten totes tres. Si no hi arriben, el problema és el dibuix: les empremtes passen a ser la il·lustració d'una llista de projectes i no la pantalla.

**Al llenç** es pot tocar cada projecte, «No» i «Avui». Els botons dels dies i el «Sí» hi són dibuixats, no funcionen. No s'ha provat amb ningú.

## Les altres dues

![B i C, mòbil](altres.png)

- **B · Titular.** La troballa ocupa la pantalla com un cartell, amb les quatre últimes execucions a sota. Molt clara, però només viu els dies que hi ha troballa i no ensenya cap organisme.
- **C · Relleu.** Una serra per projecte, segons els commits de cada dia. Bonica i fàcil, però demana set dies complets. El motor sovint no els té: a rosmarops només en sap dos.

## Quines dades porta cada pantalla

- **Amb troballa, i «rosmarops»:** lectura real de rosmarops, rosmarops-web i masover, 23/12/2026.
- **Sense troballa:** lectura real de 9xadn-web, 23/12/2026.
- **Font fallida i pausa:** estats d'exemple, amb les dades de 9xadn-web.
- **Tres organismes:** commits reals de 9xadn-web; dos criteris són reals i el tercer és d'exemple.
- **C:** commits comptats amb git, no llegits pel motor.

Les dades vénen de l'esbós del fil de l'Advisor (commit `ed4d137`); [dades.json](dades.json) només en guarda el que es dibuixa.

## Regles per afluixar (MARCA55, aprovada)

1. **MARCA32**, «el Xen es representa amb el seu registre, mai amb una figura». Proposta: **el registre es pot dibuixar**, i el contorn pot sortir del criteri inicial. Continua prohibit: cara, ulls, extremitats, gestos, estats d'ànim i creixement com a premi. La MARCA32 ja va descartar una signatura visual perquè podia acabar sent una cara. Aquí cada traç és una dada i res no mira ni reacciona.
2. **Turquesa només com a accent** (a `xen.css`: marca, troballa i focus). Proposta: a pantalla completa quan hi ha res per decidir, amb text negre (6,28:1).
3. **Títols de 24 px.** Proposta: 38–42 al mòbil i 76 a l'ordinador.

No cal afluixar res més: sense mascota, naixement, ritual, companyia ni videojoc.

## Text del «Sí» (MARCA56, aprovada; canvia part de la MARCA36)

«Sí, obre l'issue» fa pensar que l'organisme l'envia.

| | Botó | A sota |
|---|---|---|
| ca | Sí, obre GitHub | L'avís ja és escrit. L'envies tu. |
| es | Sí, abre GitHub | El aviso ya está escrito. Lo envías tú. |
| en | Yes, open GitHub | The issue is already written. You send it. |

Traduccions de Claude, sense revisar.

## Per a qui ho construeixi

- [organisme.js](organisme.js) és el dibuix: funcions pures, sense dependències. `anell` fa una línia, `membrana` fa la taca i `radis` diu on cau cada dia. Els colors són a `PAL`, a [base.js](base.js). `node b_c.js` ho torna a generar tot.
- **CSP.** `xen.css` no pot portar estils en línia: els colors i les mides van a classes. Falta `font-src 'self'` i servir Inter Tight. Avui l'app surt amb la lletra del sistema, i és una part de per què es veu plana.
- **Escala.** El mateix nombre de píxels per commit a tots els projectes d'una pantalla. L'empremta més gran mana.
- **Posició.** El projecte amb la troballa, el més a prop de la pregunta. Si n'hi ha més d'una, se'n mostra una i, en respondre, la següent.
- **El que no se sap no es dibuixa.** El motor llegeix fins a 30 commits per projecte. Un dia sense lectura completa no surt com a zero: la descripció diu «o més». Un projecte amb més commits necessitaria llegir-ne més; és decisió del CTO.
- **Sense cap commit:** es dibuixa el centre i prou.
- **Moviment.** Les línies creixen del centre cap a fora un sol cop, en 0,8 s. Res no respira ni batega després, perquè simularia activitat. Amb «reduir moviment», quiet.
- **Accessibilitat.** El dibuix és una imatge amb descripció (projectes, commits, comprovacions). La pregunta i els botons són text. L'ordre de lectura comença per la pregunta. Cada empremta es toca i porta al projecte: cal una zona de 44 px, també a les petites.
- **Fosc.** Les pantalles sense troballa tenen versió fosca. La de la troballa és turquesa en tots dos modes.

## Recomanació, risc, evidència i decisió

- **Recomanació:** A · Empremta, amb la pantalla de la troballa i la de sense troballa primer.
- **Risc principal:** que es vegi bonic però no s'entengui què vol dir cada línia. Per això la pregunta es llegeix sola, sense entendre el dibuix.
- **Evidència que falta:** cap persona ho ha vist. Cal provar amb cinc si diuen quin projecte té el problema i què passa en tocar «Sí». No s'ha mirat en telèfons reals, ni amb zero commits o projectes amb noms llargs. Els contrastos dels textos petits sobre el dibuix no s'han mesurat.
- **Decisió:** l'Albert va triar Empremta el 23/12/2026 a la targeta amb les tres direccions. No autoritza a publicar l'app.
