# 9xADN · Lliurament 01 · Enquadrament i descobriment

18/12/2026 · Versió 0.1 · Preparat per Claude per a l’Albert Garcia Pujadas · Estat: rebutjada

## Primera pàgina per a l’Albert

**Recomanació.** Centrar el descobriment en una sola situació: una persona que torna a mirar, una vegada i una altra, si ha canviat alguna cosa pràctica que li importa (una convocatòria, un ajut, un termini, una norma). El primer valor que provaríem és «saber què ha canviat, d’on surt i que no he de tornar a mirar». La sorpresa i la descoberta inesperada (H1, H4) passen a una segona etapa.

**Per què.** És l’única de les tres situacions on el retorn té un motiu observable, on la font i la data generen confiança i on els estats «res nou» i «font fallada» són part del valor, no un defecte. És també on 9xadn es distingeix més d’un lector de notícies, d’un joc o d’un xat.

**Discrepància que faig explícita.** Aquesta recomanació s’allunya de la proposta de «descoberta inesperada» del brief. Crec que la sorpresa només és creïble quan la persona ja confia en el Xen per a una cosa senzilla. Si per a tu la sorpresa és irrenunciable des del primer dia, cal triar una altra situació (vegeu la secció 2).

**Risc principal.** Que es percebi com un servei d’alertes més, i que vigilar coses amb termini generi una expectativa de responsabilitat si una font falla i la persona fa tard.

**Evidència que falta.** Cap entrevista feta. Cap font no tecnològica provada: avui el sistema només llegeix arXiv, una pàgina de Wikipedia i una entitat de Wikidata. He contrastat l’annex amb el repositori en lectura (18/12/2026): els PR 2, 3 i 4 són oberts amb els commits citats, i la verificació del PR 4 confirma les 504 entrades i els 485 identificadors. La branca de Xen Live no és al repositori, de manera que la lectura de Wikipedia i Wikidata només la veig a la captura, no al codi.

**Decisió que et demano (D06).** Aprovar, canviar o rebutjar la situació recomanada com a focus del descobriment, i autoritzar que prepari el guió i els materials de la prova de la secció 4.

*Llegenda de tot el document:* **Comprovat** = consta a l’annex tècnic, en prova local, no desplegat. **Proposat** = recomanació meva. **Hipòtesi** = cal provar-ho. **Desconegut** = no hi ha dades.

## 1. Un dia normal amb un Xen

Un Xen és algú que mira per tu, un cop al dia, els llocs que li has deixat mirar, i et diu què hi ha de nou, d’on surt i quan ho ha mirat. Si no hi ha res, t’ho diu. Si un lloc no respon, també.

*Escenari proposat, fictici:* al matí obres el mòbil i llegeixes «Ahir vaig mirar 3 llocs. 1 novetat sobre el que segueixes: s’ha publicat la resolució. Original aquí. La web de l’ajuntament no ha respost; l’última lectura bona és de dimarts.» Tu decideixes si la segueixes, la descartes o atures el Xen.

| Què faria el Xen | Estat avui |
| --- | --- |
| Consultar fonts que has autoritzat, com a màxim un cop cada 24 hores per font, i aturar-se quan poses pausa | **Comprovat** a Xen Live, en local. Cap desplegament ni setmana real verificada |
| Saber què és nou per a ell i conservar l’enllaç original | **Comprovat** per a arXiv (2 llistes), 1 pàgina de Wikipedia i 1 entitat de Wikidata. De Wikipedia només detecta que hi ha una revisió, no què ha canviat |
| Guardar el teu Xen i recuperar-lo d’una còpia | **Comprovat** al navegador (PR 2). No passa al Xen Live ni entre dispositius |
| Seguir un tema en paraules teves, amb fonts quotidianes (webs oficials, butlletins) | **Proposat.** Cal construir-ho |
| Treballar amb el mòbil tancat, en un servidor | **Proposat.** Depèn de la residència, no desplegada |
| Explicar per què una novetat t’importa | **Proposat.** Avui només hi ha regles i coincidències de paraules, no comprensió |
| Avisar-te sense que obris l’app | **Proposat.** No hi ha avisos |

## 2. Tres situacions d’ús comparades

Recomano la situació B. Les tres són hipòtesis de reclutament, no perfils d’usuaris reals.

|  | A · Seguir un tema de recerca | B · Vigilar una cosa pràctica que canvia | C · Descobrir dins d’una afició |
| --- | --- | --- | --- |
| **Exemple** | Algú segueix articles sobre agents d’IA | Algú espera que surti un ajut, una convocatòria o un canvi de norma | Algú segueix la història del seu barri, un esport o la jardineria |
| **Què fa avui** | Alertes, butlletins, xarxes, arXiv | Torna a obrir la web oficial, pregunta a conegudes, se subscriu a butlletins | Xarxes, vídeos recomanats, amistats |
| **Què li costa** | Soroll i duplicats; no sap què és nou | Tornar a mirar sense saber si ha canviat; por de fer tard | Rep sempre el mateix; costa sortir de la bombolla |
| **Quan tornaria** | Quan surt un treball rellevant | Quan alguna cosa ha canviat, o per confirmar que no | Quan hi ha una troballa que no esperava |
| **Què li faria confiar** | Enllaç a l’original i per què l’ha triat | Font oficial, data de publicació, hora de la lectura, el canvi assenyalat | Entendre el camí que ha portat a la troballa |
| **Encaix amb el que funciona avui** | Alt (les fonts ja hi són) | Baix: cal afegir fonts web | Molt baix: cal iniciativa fora dels interessos (H4) |
| **Risc de confusió** | Lector de notícies; públic tècnic | Servei d’alertes; responsabilitat si falla | Recomanador o xarxa social |

**Per què B.** El valor es pot observar (ha canviat o no), el retorn té un motiu clar i la confiança depèn exactament del que 9xadn vol fer visible: fonts, dates i límits. A més, posa a prova des del primer dia els estats difícils (res nou, font fallada, pausa).

**Què descarto de moment.** C, perquè la sorpresa sense confiança prèvia s’assembla a un recomanador i no tenim cap peça tècnica que la sostingui. A no el descarto del tot: el faria servir com a banc de proves tècnic, perquè les fonts ja funcionen, però no com a públic de consum.

**Què em faria canviar d’opinió.** Que les entrevistes mostrin que la gent no torna a comprovar coses pràctiques sovint, o que ja ho té resolt amb avisos que la satisfan. Que Codex indiqui que llegir webs oficials no és viable a curt termini. O que, sense preguntar-ho, les persones parlin més de troballes inesperades que de canvis que esperaven.

## 3. El moment de valor i com evitar confusions

La persona percep valor quan, en obrir l’app, pot dir en cinc segons «això ha canviat, ve d’aquí, i no cal que torni a mirar», i pot arribar a l’original amb un toc. Hi ha un segon moment de valor, igual d’important: «no hi ha res nou, i ho sé perquè ha mirat a les 8.02». Tots dos són hipòtesis (H1, H2).

| Es pot confondre amb | Què ho provocaria | Què ho evita (proposat) |
| --- | --- | --- |
| Lector de notícies | Una llista cronològica com a pantalla inicial | Una pregunta, el seu estat i el canvi; mai un flux infinit |
| Videojoc | Forma que respira, nom obligatori, «el teu Xen està content» | Estat operatiu literal: ha mirat, està en pausa, ha fallat |
| Xat | Una caixa de text buida per començar; respostes redactades | La iniciativa és vigilar, no conversar; separar el que diu la font del que interpreta el Xen |

**Quan no ha trobat res.** Ha de dir què ha mirat, a quina hora i quan tornarà a mirar. No ha d’omplir el buit amb activitat inventada ni amb contingut de farciment. Aquí és on un agregador genèric falla i on 9xadn pot guanyar confiança.

**Què mostren les captures.** La interfície provisional de Xen Live (captura a 360 px, PR 5) titula «Descobertes» una llista dels 50 registres més recents. És exactament el patró de lector de notícies que cal evitar. Els esbossos W1–W4 ja apunten bé cap a la font i el «per què», però donen nom propi al Xen («Darwin»), una decisió que el brief encara té oberta.

**Quan ha fallat una font.** Ha de dir quina, l’última lectura bona i que *això no vol dir que no hi hagi res nou*. L’acció segura és obrir la font directament. Dependència tècnica: l’annex indica que pot caldre un camp d’«últim èxit» per font. No sé si Live ja el té: ho hauria de confirmar Codex.

## 4. Una prova breu amb persones reals

Proposo 6 converses de 30 minuts, abans de dissenyar cap pantalla. Encara no s’ha fet cap sessió; això és el pla.

**Qui.** Persones que fan servir el mòbil com a dispositiu principal, no especialistes, d’edats i hàbits digitals diversos. Filtre únic: en les darreres quatre setmanes han tornat a comprovar més d’un cop si alguna cosa havia canviat (un tràmit, un preu, una convocatòria, un tema).

**Com.** 15 minuts sobre el que van fer de veritat. 10 minuts amb tres targetes de text, no pantalles, amb el mateix exemple fictici: una novetat, res nou i una font fallada. 5 minuts perquè expliquin el concepte amb les seves paraules.

**Preguntes, sense induir respostes.**

1. Explica’m l’última vegada que vas tornar a mirar si alguna cosa havia canviat. Què miraves i on?
2. Com vas saber que ja ho havies mirat prou?
3. Recordes alguna vegada que te n’assabentessis tard? Què va passar després?
4. (Targeta) Què et diu això? Què faries ara?
5. (Targeta de font fallada) Amb això, què saps i què no saps?
6. Com explicaries això a una amiga? Què et sembla poc creïble?

**Criteri de decisió (llindars per debatre amb tu).** Continuar amb B si almenys 4 de 6 persones expliquen un episodi real i recent de tornar a comprovar amb un cost clar (temps, oblit o termini), i almenys 5 de 6 distingeixen sense ajuda «res nou» de «font fallada». Revisar si la majoria ja ho resol amb avisos que les satisfan. Qualsevol confusió sobre què s’ha autoritzat s’investiga encara que sigui única.

**Abans de reclutar.** Consentiment, dades mínimes, sense noms als informes, enregistrament només amb permís específic i data d’eliminació. Jo no contacto ningú: el reclutament el fas tu o qui autoritzis.

## 5. Següents passos, decisió i preguntes

Em quedo aturat aquí fins que decideixis l’enquadrament. Després, la seqüència seria:

1. **Tu decideixes D06** (situació prioritzada). Jo preparo el guió complet, el consentiment i les tres targetes.
2. **Tu autoritzes i fas el reclutament**; les converses les pot conduir qui triïs. Jo analitzo les notes sense noms.
3. **Codex confirma** si pot llegir webs públiques no tècniques i si té el camp d’última lectura bona. Pot anar en paral·lel.
4. **Tanquem la fase 1** amb el públic inicial i la necessitat principal. Només llavors passo a estratègia de marca i servei.

**Decisió que et demano.** D06: aprovar la situació B, triar-ne una altra o rebutjar l’enquadrament.

**Preguntes que el brief no resol.**

1. La descoberta inesperada ha de ser-hi des de la primera versió, o acceptes que el primer valor sigui «saber què ha canviat en una cosa que ja t’importa»?
2. Qui pot conduir les sis converses i amb quins mitjans (temps, gratificació per participar)? D’això depèn el calendari.
3. Pots demanar a Codex si llegir i comparar una pàgina web pública qualsevol (per exemple, una convocatòria oficial) és viable a curt termini? Si no ho és, la meva recomanació canvia.

### Registre de decisions · v0.1

| ID | Data | Decisió o proposta | Responsable | Evidència | Estat |
| --- | --- | --- | --- | --- | --- |
| D06 | 18/12/2026 | Proposta: prioritzar «vigilar una cosa pràctica que canvia» (B) | Proposa Claude, decideix Albert | Brief, annex, repositori i captures; cap entrevista | Rebutjada per l’Albert el 18/12/2026. Vegeu la v0.2 |
| N01 | 18/12/2026 | Annex contrastat amb el repositori (PR 2–5): coincideix. Xen Live no és al repositori | Claude | Lectura del codi, VERIFICATION.md i captures del PR 5 | Tancat |
